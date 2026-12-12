package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
)

func main() {
	//создаем логгер
	logger := log.New(os.Stdout, "INFO: ", log.Ldate|log.Ltime)

	//создаем сервер
	srv := server.NewServer(logger)

	//запускаем сервер
	if err := srv.ListenAndServe(); err != nil {
		logger.Fatal(err)
	}

}
