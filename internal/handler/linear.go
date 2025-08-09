package handler

import (
	"context"
	"encoding/json"
	"log"
	"net/http"
	"slices"
	"time"

	"github.com/DebitCardz/linear-webhook/internal/constants"
	"github.com/DebitCardz/linear-webhook/internal/services"
)

type Linear struct {
	Dispatcher *services.EventDispatcher
}

func (l *Linear) PostLinear(w http.ResponseWriter, r *http.Request) {
	forwardedIp := getForwardedIp(r)
	if forwardedIp == "" {
		http.Error(w, "forwarded ip is required from linear", http.StatusBadRequest)
		return
	}

	wasFromLinear := slices.Contains(constants.LinearIps, forwardedIp)
	if !wasFromLinear {
		http.Error(w, "request was not from linear", http.StatusBadRequest)
		return
	}

	linearEvent := r.Header.Get("Linear-Event")
	if linearEvent == "" {
		http.Error(w, "linear event header was not sent", http.StatusBadRequest)
		return
	}

	// prevent massive payloads from being processed.
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	defer r.Body.Close()

	var payload map[string]any

	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&payload); err != nil {
		http.Error(w, "invalid body", http.StatusBadRequest)
		return
	}

	action := payload["action"].(string)
	if action == "" {
		http.Error(w, "invalid action provided", http.StatusBadRequest)
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	e := services.Event{
		Action:  action,
		Type:    linearEvent,
		Payload: payload,
	}

	if err := l.Dispatcher.Dispatch(ctx, e); err != nil {
		log.Println("could not dispatch event " + err.Error())
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func getForwardedIp(r *http.Request) string {
	var forwardedHeaders = []string{"x-vercel-forwarded-for", "Cf-Connecting-Ip"}

	for _, k := range forwardedHeaders {
		if h := r.Header.Get(k); h != "" {
			return h
		}
	}

	return ""
}
