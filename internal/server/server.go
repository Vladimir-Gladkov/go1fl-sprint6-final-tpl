package server

import (
	"log"
	"net/http"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
)

type Server struct {
	logger     *log.Logger
	httpServer *http.Server
}

func NewServer(logger *log.Logger) *Server {
	//создаем роутер
	mux := http.NewServeMux()
	//создаем хендлеры
	mux.HandleFunc("/", handlers.HomeHandler)
	mux.HandleFunc("/upload", handlers.UploadHandler)

	//создаем сервер
	httpServer := &http.Server{
		Addr:         ":8080", //порт
		Handler:      mux,     //роутер
		ErrorLog:     logger,  //место для ошибок роутера
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  15 * time.Second,
	}
	return &Server{
		logger:     logger,
		httpServer: httpServer,
	}
}

// запускает сервер. возвращает ошибку если запуск не удался
func (s *Server) ListenAndServe() error {
	return s.httpServer.ListenAndServe()
}
