package main

import (
	"log"

	todo "github.com/w1lay/Simple-URL-Shortener"
	"github.com/w1lay/Simple-URL-Shortener/pkg/handler"
	"github.com/w1lay/Simple-URL-Shortener/pkg/repository"
	"github.com/w1lay/Simple-URL-Shortener/pkg/service"
)

func main() {
	repos := repository.NewRepository()
	services := service.NewService(repos)
	handlers := handler.NewHandler(services)

	srv := new(todo.Server)
	if err := srv.Run("8080", handlers.InitRoutes()); err != nil {
		log.Fatalf("error occured while running http server: %s", err.Error())
	}
}
