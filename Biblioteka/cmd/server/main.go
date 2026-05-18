package main

import (
	"Biblioteka/internal/auth"
	"Biblioteka/internal/config"
	"Biblioteka/internal/database"
	"Biblioteka/internal/handlers"
	"Biblioteka/internal/middleware"
	"Biblioteka/internal/repositories"
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/gorilla/mux"
)

func main() {
	// Настройка логирования
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	// Загрузка конфигурации
	cfg := config.Load()

	slog.Info("Starting Biblioteka API server", "port", cfg.Port)

	// Подключение к БД
	db, err := database.New(cfg.DBPath)
	if err != nil {
		slog.Error("Failed to connect to database", "error", err)
		os.Exit(1)
	}
	defer db.Close()

	// Инициализация репозиториев
	bookRepo := repositories.NewBookRepository(db.DB)
	userRepo := repositories.NewUserRepository(db.DB)
	issueRepo := repositories.NewIssueRepository(db.DB)

	// Инициализация JWT сервиса
	jwtService := auth.NewJWTService(cfg.JWTSecret)

	// Инициализация хендлеров
	authHandler := handlers.NewAuthHandler(userRepo, jwtService)
	bookHandler := handlers.NewBookHandler(bookRepo)
	userHandler := handlers.NewUserHandler(userRepo, issueRepo)
	issueHandler := handlers.NewIssueHandler(bookRepo, userRepo, issueRepo)

	// Инициализация middleware
	authMiddleware := middleware.NewAuthMiddleware(jwtService)

	// Настройка роутера
	router := mux.NewRouter()

	// Публичные маршруты (без аутентификации)
	router.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"status":"ok","service":"Biblioteka API"}`))
	}).Methods("GET")

	router.HandleFunc("/auth/register", authHandler.Register).Methods("POST")
	router.HandleFunc("/auth/login", authHandler.Login).Methods("POST")

	// Публичные маршруты для книг (только просмотр)
	router.HandleFunc("/books", bookHandler.GetBooks).Methods("GET")
	router.HandleFunc("/books/{id}", bookHandler.GetBookByID).Methods("GET")

	// Защищенные маршруты (требуют аутентификации)
	// Книги (только для админа)
	router.HandleFunc("/books", authMiddleware.Authenticate(authMiddleware.RequireAdmin(bookHandler.CreateBook))).Methods("POST")
	router.HandleFunc("/books/{id}", authMiddleware.Authenticate(authMiddleware.RequireAdmin(bookHandler.UpdateBook))).Methods("PUT")

	// Читатели
	router.HandleFunc("/users/{id}/books", authMiddleware.Authenticate(userHandler.GetUserBooks)).Methods("GET")

	// Операции выдачи/возврата (требуют аутентификации)
	router.HandleFunc("/issues", authMiddleware.Authenticate(issueHandler.IssueBook)).Methods("POST")
	router.HandleFunc("/returns", authMiddleware.Authenticate(issueHandler.ReturnBook)).Methods("POST")

	// Запуск сервера
	addr := fmt.Sprintf(":%s", cfg.Port)
	slog.Info("Server is running", "address", addr)

	if err := http.ListenAndServe(addr, router); err != nil {
		slog.Error("Server failed to start", "error", err)
		os.Exit(1)
	}
}
