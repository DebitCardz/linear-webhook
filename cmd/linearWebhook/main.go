package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/DebitCardz/linear-webhook/internal/config"
	"github.com/DebitCardz/linear-webhook/internal/core"
	"github.com/DebitCardz/linear-webhook/internal/notify"
	"github.com/DebitCardz/linear-webhook/internal/routes"
	"github.com/DebitCardz/linear-webhook/internal/services"
	"github.com/DebitCardz/linear-webhook/pkg/linear"
)

func main() {
	cfg := config.Load()

	dispatcher := services.NewEventDispatcher(
		services.NewLinearService(
			linear.New(cfg.LinearSecret),
			notify.NewDiscordNotificationDispatcher(cfg.DiscordWebhook),
		),
	)

	app := &core.App{
		Config:          cfg,
		EventDispatcher: dispatcher,
	}

	router := routes.NewRouter(app)

	port := app.Config.Port
	addr := fmt.Sprintf(":%d", port)

	go func() {
		err := http.ListenAndServe(addr, router)
		if err != nil {
			panic(err)
		}
	}()
	log.Println("Listening on " + addr)

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)
	<-stop

	_, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	log.Println("Shutting down server.")
}
