package main

import (
	"chat/config"
	_ "chat/docs"
	"chat/internal/broker"
	"chat/internal/handler"
	"chat/internal/repository"
	"chat/internal/service"
	"chat/internal/websocket"
	"chat/middleware"
	"chat/migrations"
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi"
	chiMiddleware "github.com/go-chi/chi/v5/middleware"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"github.com/redis/go-redis/v9"
	httpSwagger "github.com/swaggo/http-swagger"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)

	err := run(ctx)
	stop()
	if err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("Ошибка конфигурации: %w", err)
	}

	if err := migrations.RunMigrations(cfg.DatabaseURL); err != nil {
		return fmt.Errorf("Ошибка при выполнении миграций: %w", err)
	}

	dbPool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("Не удалось подключиться к БД: %w", err)
	}
	defer dbPool.Close()

	if err := dbPool.Ping(ctx); err != nil {
		return fmt.Errorf("База данных не отвечает: %w", err)
	}
	log.Println("Успешное подключение к PostgreSQL!")

	rdb := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})
	defer rdb.Close()

	wsManager := websocket.NewManager(rdb)
	defer wsManager.Close() 

	chatRepository := repository.NewChatRepository(dbPool)

	kafkaBrokers := cfg.KafkaBrokers
	wsTopic := cfg.KafkaWSTopic

	kafkaProducer := broker.NewProducer(kafkaBrokers)
	defer kafkaProducer.Close()

	kafkaConsumer := broker.NewConsumer(kafkaBrokers, wsTopic, wsManager)
	consumerCtx, cancelConsumer := context.WithCancel(context.Background())
	consumerDone := make(chan struct{})

	go func() {
		defer close(consumerDone)
		kafkaConsumer.Start(consumerCtx)
	}()

	defer func() {
		cancelConsumer()
		<-consumerDone
		kafkaConsumer.Close()
	}()

	chatService := service.NewChatService(kafkaProducer, chatRepository, rdb)
	chatHandler := handler.NewChatHandler(chatService, kafkaProducer)

	r := chi.NewRouter()

	r.Use(chiMiddleware.Recoverer)

	r.Route("/api/chat", func(r chi.Router) {
		r.Use(middleware.AuthMiddleware)

		r.Post("/", middleware.REDMetricsMiddleware("/api/chat", chatHandler.CreateChat))
		r.Get("/", middleware.REDMetricsMiddleware("/api/chat", chatHandler.GetUserChats))
		r.Get("/{chat_id}", middleware.REDMetricsMiddleware("/api/chat/{chat_id}", chatHandler.GetChat))

		r.Post("/{chat_id}/messages", middleware.REDMetricsMiddleware("/api/chat/{chat_id}/messages", chatHandler.PostMessage))
		r.Get("/{chat_id}/messages", middleware.REDMetricsMiddleware("/api/chat/{chat_id}/messages", chatHandler.GetChatMessages))

		r.Post("/{chat_id}/read", middleware.REDMetricsMiddleware("/api/chat/{chat_id}/read", chatHandler.MarkAsRead))

		r.Get("/sync/messages",  middleware.REDMetricsMiddleware("/api/chat/sync/messages", chatHandler.SyncMessages))

		r.Post("/public-keys", middleware.REDMetricsMiddleware("/api/chat/public-keys", chatHandler.SaveKey))
		r.Get("/public-keys/{user_id}", middleware.REDMetricsMiddleware("/api/chat/public-keys/{user_id}", chatHandler.GetLatestKey))
		
		r.Get("/ws", wsManager.ServeWS)
	})

	r.Handle("/metrics", promhttp.Handler())

	r.Get("/swagger/*", httpSwagger.WrapHandler)

	port := cfg.HTTPPort

	srv := &http.Server{
		Addr:    ":" + port,
		Handler: r,
	}

	serverErr := make(chan error, 1)
	go func() {
		log.Printf("HTTP-сервер слушает %s", srv.Addr)
		serverErr <- srv.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		return fmt.Errorf("HTTP-сервер: %w", err)
	case <-ctx.Done():
		log.Println("Получен сигнал, останавливаем HTTP-сервер")
	}

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		return fmt.Errorf("остановка HTTP-сервера: %w", errors.Join(err, srv.Close()))
	}

	if err := <-serverErr; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("HTTP-сервер: %w", err)
	}

	return nil
}
