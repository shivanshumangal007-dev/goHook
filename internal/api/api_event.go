package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/shivanshumangal007-dev/gohook/internal/domain"
)

type createEventRequest struct {
	EventType string `json:"event_type"`
	Payload   any    `json:"payload"`
}

func (a *Api) CreateEvent(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var request createEventRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	event := domain.NewEvent(request.EventType, request.Payload)
	err := a.Db.CreateEvent(r.Context(), event)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusCreated, event)
}

func (a *Api) GetEventById(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")

	if id == "" {
		writeError(w, http.StatusBadRequest, "Event id is required")
		return
	}

	event, err := a.Db.GetEventByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "event not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not get event")
		return
	}
	writeJSON(w, http.StatusOK, event)
}
