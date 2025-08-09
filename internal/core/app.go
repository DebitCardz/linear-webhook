package core

import (
	"github.com/DebitCardz/linear-webhook/internal/config"
	"github.com/DebitCardz/linear-webhook/internal/services"
)

type App struct {
	Config          *config.Config
	EventDispatcher *services.EventDispatcher
}
