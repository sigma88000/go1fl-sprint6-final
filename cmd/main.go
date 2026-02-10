package main

import (
	"log"
	"os"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/handlers"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/server"
	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags)

	svc := service.New()
	h := handlers.New(svc)

	srv := server.New(logger, h)

	logger.Println("listening on http://localhost:8080")
	if err := srv.ListenAndServe(); err != nil {
		logger.Fatal(err)
	}
}
