package websocket

import (
	"chat/internal/httputil"
	"chat/middleware"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
	"github.com/redis/go-redis/v9"
)

var (
	websocketUpgrader = websocket.Upgrader{
		ReadBufferSize:  1024,
		WriteBufferSize: 1024,
		CheckOrigin: func(r *http.Request) bool {
			return true
		},
	}
)

type Manager struct {
	clients map[string]*Client // мапа клиентов, которые в онлайне
	sync.RWMutex
	broadcast chan Event // почтовый ящик, который связывает бизнес-логику с миром вебсокетов
	redis     *redis.Client
	done      chan struct{}
	closeOnce sync.Once
	workers   sync.WaitGroup
}

func NewManager(rdb *redis.Client) *Manager {
	manager := &Manager{
		clients:   make(map[string]*Client),
		broadcast: make(chan Event),
		redis:     rdb,
		done:      make(chan struct{}),
	}

	manager.workers.Add(1)
	go func() {
		defer manager.workers.Done()
		manager.routeMessage()
	}()

	return manager
}

func (m *Manager) ServeWS(w http.ResponseWriter, r *http.Request) {
	log.Println("new connection")

	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		httputil.JSONError(w, http.StatusUnauthorized, "UNAUTHORIZED", "Требуется авторизация")
		return
	}

	conn, err := websocketUpgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println(err)
		return
	}

	client := NewClient(userID, conn, m)
	if !m.addClient(client) {
		client.stop()
		return
	}

	go func() {
		defer m.workers.Done()

		writerDone := make(chan struct{})
		go func() {
			defer close(writerDone)
			client.writeMessage()
		}()

		client.readMessage()
		<-writerDone
		m.removeClient(client)
	}()
}

func (m *Manager) addClient(client *Client) bool {
	m.Lock()
	defer m.Unlock()

	select {
	case <-m.done:
		return false
	default:
	}

	m.clients[client.ID] = client
	m.workers.Add(1)
	log.Printf("[WS Manager] Client added. UserID: %s, Total connections: %d\n", client.ID, len(m.clients))

	err := m.redis.Set(context.Background(), "online:"+client.ID, "true", 0).Err()
	if err != nil {
		log.Printf("[WS Manager] Error writting status to redis: %v", err)
	}

	return true
}

func (m *Manager) removeClient(client *Client) {
	m.Lock()
	if _, ok := m.clients[client.ID]; ok {
		if err := client.connection.Close(); err != nil {
			log.Println(err)
		}
		delete(m.clients, client.ID)
		log.Printf("Client removed. UserID: %s\n", client.ID)
	}
	m.Unlock()

	err := m.redis.Del(context.Background(), "online:"+client.ID).Err()
	if err != nil {
		log.Printf("[WS Manager] Failed to delete status in redis: ")
	}
}

func (m *Manager) routeMessage() {
	for {
		select {
		case <-m.done:
			return
		case event := <-m.broadcast:
			data, err := json.Marshal(event)
			if err != nil {
				log.Printf("[WS Manager] Error marshaling event to json: %v", err)
				continue
			}
			// Пробегаемся по списку получателей

			for _, targetID := range event.TargetUserIDs {
				m.RLock()
				// Если получатель сейчас в сети (есть в мапе)
				client := m.clients[targetID]
				m.RUnlock()

				if client == nil {
					continue
				}

				select {
				case <-m.done:
					return
				case <-client.done:
				case client.egress <- data:
				}
			}
		}
	}
}

func (m *Manager) BroadcastEvent(ctx context.Context, event Event) {
	select {
	case m.broadcast <- event:
		// все хорошо, событие улетело в канал
	case <-ctx.Done():
		// завершаем работу горутины если контекст отменился (например сервак отключился)
	}

}

func (m *Manager) Close() {
	m.closeOnce.Do(func() {
		close(m.done)

		m.Lock()
		clients := make([]*Client, 0, len(m.clients))
		for _, client := range m.clients {
			clients = append(clients, client)
		}
		m.Unlock()

		for _, client := range clients {
			client.stop()
		}

		m.workers.Wait()
	})
}
