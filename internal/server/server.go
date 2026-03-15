package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	Logger *log.Logger
	HTTP   *http.Server
}

// NewServer — функция создания нового сервера.
func NewServer(logger *log.Logger) *Server {

	// создаем новый HTTP-роутер
	mux := http.NewServeMux()

	// регистрируем обработчик для корневого эндпоинта "/"
	mux.HandleFunc("/", handlers.RootHandler)

	// регистрируем обработчик для эндпоинта "/upload"
	mux.HandleFunc("/upload", handlers.UploadHandler)

	// создаем HTTP-сервер
	httpServer := &http.Server{

		Addr:         ":8080",
		Handler:      mux,
		ErrorLog:     logger,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}

	// возвращаем структуру Server,
	return &Server{
		Logger: logger,
		HTTP:   httpServer,
	}
}
