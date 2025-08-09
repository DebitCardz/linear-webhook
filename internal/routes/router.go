package routes

import (
	"net/http"

	"github.com/DebitCardz/linear-webhook/internal/core"
	"github.com/DebitCardz/linear-webhook/internal/handler"
)

func NewRouter(app *core.App) *http.ServeMux {
	mux := http.NewServeMux()

	auth := authenticate{
		config: app.Config,
	}

	// Linear  Routing
	linear := &handler.Linear{
		Dispatcher: app.EventDispatcher,
	}

	mux.Handle("POST /linear", auth.middleware(http.HandlerFunc(linear.PostLinear)))

	return mux
}
