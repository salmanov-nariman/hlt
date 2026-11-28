package openapi

// @title 		   				 HLT chat service API
// @version 	  				 1.0
// @description    				 API server for chat service
// @host           				 localhost:8080
// @BasePath       				 /
// @securityDefinitions.apikey   UserIdAuth
// @in 							 header
// @name 						 X-User-Id
func main() {}

// PostMessage godoc
// @Summary      Отправить сообщение
// @Description  Отправляет новое сообщение в указанный чат
// @Tags         messages
// @Accept       json
// @Produce      json
// @Security     UserIdAuth
// @Param        chat_id  path string                       true  "ID чата"
// @Param        request  body      dto.PostMessageRequest  true  "Данные сообщения"
// @Success      201      {object}  dto.MessageResponse
// @Success      200      {object}  dto.MessageResponse "Сообщение уже существует"
// @Failure      400      {string}  string "Invalid JSON"
// @Failure      409      {string}  string `{"code":"CLIENT_MESSAGE_ID_CONFLICT"}`
// @Failure      500      {string}  string "Internal server error"
// @Router       /api/chat/{chat_id}/messages [post]
func PostMessage() {}

// CreateChat godoc
// @Summary      Создать чат
// @Description  Создает новый direct-чат с пользователем или возвращает существующий
// @Tags         chats
// @Accept       json
// @Produce      json
// @Security     UserIdAuth
// @Param        request  body      dto.CreateChatRequest true  "ID партнера"
// @Success      201      {object}  dto.ChatSummaryResponse "Чат создан"
// @Success      200      {object}  dto.ChatSummaryResponse "Чат уже существует"
// @Failure      400      {string}  string `{"code": "INVALID_PARTNER", "message": "Cannot create chat with yourself"}`
// @Failure      404      {string}  string `{"code": "USER_NOT_FOUND", "message": "Partner user does not exist"}`
// @Failure      500      {string}  string `{"code": "INTERNAL_ERROR", "message": "Internal server error"}`
// @Failure      502      {string}  string `{"code": "VALIDATION_ERROR", "message": "partner_id is required"}`
// @Router       /api/chat [post]
func CreateChat() {}

// SyncMessages godoc
// @Summary      Получить историю сообщений
// @Description  Возвращает список сообщений чата с фильтрацией по sequence
// @Tags         messages
// @Produce      json
// @Security     UserIdAuth
// @Param        chat_id         query  string  true   "ID чата"
// @Param        after_sequence  query  int     false  "Sequence сообщения, после которого нужно получить новые"
// @Param        limit           query  int     false  "Лимит сообщений (по умолчанию 50)"
// @Success      200             {array}   dto.MessageResponse
// @Failure      400             {string}  string "missing chat_id or invalid parameters"
// @Failure      403             {string}  string "is not member of chat"
// @Failure      500             {string}  string "internal server error"
// @Router       /api/chat/sync/messages [get]
func SyncMessages() {}

// MarkAsRead godoc
// @Summary      Прочитать сообщения
// @Description  Обновляет статус прочитанных сообщений (last_read_sequence) для текущего пользователя
// @Tags         chats
// @Accept       json
// @Produce      json
// @Security     UserIdAuth
// @Param        chat_id  path string                    true  "ID чата"
// @Param        request  body      dto.MarkReadRequest  true  "Данные для отметки о прочтении"
// @Success      200      {string}  string "OK"
// @Failure      400      {string}  string "invalid request body or missing parameters"
// @Failure      403      {string}  string "is not member of chat"
// @Failure      500      {string}  string "internal server error"
// @Router       /api/chat/{chat_id}/read [post]
func MarkAsRead() {}

// GetUserChats godoc
// @Summary      Получить список чатов
// @Description  Возвращает пагинированный список чатов текущего пользователя
// @Tags         chats
// @Produce      json
// @Security     UserIdAuth
// @Param        limit   query     int     false  "Лимит чатов (от 1 до 50, по умолчанию 20)"
// @Param        cursor  query     string  false  "Курсор для пагинации"
// @Success      200     {object}  dto.PaginatedChatsResponse
// @Failure      400     {string}  string `{"code": "INVALID_CURSOR"}`
// @Failure      500     {string}  string "Internal server error"
// @Router       /api/chat [get]
func GetUserChats() {}

// GetChat godoc
// @Summary      Получить чат
// @Tags         chats
// @Produce      json
// @Security     UserIdAuth
// @Param        chat_id path string true "ID чата"
// @Success      200 {object} dto.ChatSummaryResponse
// @Failure      401 {object} dto.ErrorResponse "Требуется авторизация"
// @Failure      404 {object} dto.ErrorResponse "Чат не найден или пользователь в нём не состоит"
// @Failure      500 {object} dto.ErrorResponse "Внутренняя ошибка сервера"
// @Router       /api/chat/{chat_id} [get]
func GetChat() {}

// GetChatMessages godoc
// @Summary      Получить страницу сообщений чата
// @Tags         messages
// @Produce      json
// @Security     UserIdAuth
// @Param        chat_id path  string true  "ID чата"
// @Param        cursor  query int64  false "Курсор из next_cursor предыдущей страницы"
// @Param        limit   query int    false "Размер страницы: по умолчанию 50, максимум 100"
// @Success      200 {object} dto.PaginatedChatMessagesResponse
// @Failure      400 {object} dto.ErrorResponse "Некорректный URL или курсор"
// @Failure      401 {object} dto.ErrorResponse "Требуется авторизация"
// @Failure      403 {object} dto.ErrorResponse "Нет доступа к чату"
// @Failure      500 {object} dto.ErrorResponse "Внутренняя ошибка сервера"
// @Router       /api/chat/{chat_id}/messages [get]
func GetChatMessages() {}

// SaveKey godoc
// @Summary      Сохранить публичный ключ текущего пользователя
// @Description  Поле public_key содержит 32 байта, закодированных в Base64.
// @Tags         public-keys
// @Accept       json
// @Produce      json
// @Security     UserIdAuth
// @Param        request body dto.SaveKeyRequest true "Публичный ключ"
// @Success      204 "Ключ сохранён"
// @Failure      400 {object} dto.ErrorResponse "Некорректное тело запроса или публичный ключ"
// @Failure      401 {object} dto.ErrorResponse "Требуется авторизация"
// @Failure      500 {object} dto.ErrorResponse "Внутренняя ошибка сервера"
// @Router       /api/chat/public-keys [post]
func SaveKey() {}

// GetLatestKey godoc
// @Summary      Получить последний публичный ключ пользователя
// @Description  Запрашивающий и владелец ключа должны состоять в указанном чате.
// @Tags         public-keys
// @Produce      json
// @Security     UserIdAuth
// @Param        user_id path  string true "ID владельца ключа"
// @Param        chat_id query string true "ID общего чата"
// @Success      200 {object} dto.UserPublicKeyResponse
// @Failure      400 {object} dto.ErrorResponse "Некорректный URL или отсутствует chat_id"
// @Failure      401 {object} dto.ErrorResponse "Требуется авторизация"
// @Failure      403 {object} dto.ErrorResponse "Нет доступа к ключу пользователя"
// @Failure      404 {object} dto.ErrorResponse "Публичный ключ не найден"
// @Failure      500 {object} dto.ErrorResponse "Внутренняя ошибка сервера"
// @Router       /api/chat/public-keys/{user_id} [get]
func GetLatestKey() {}
