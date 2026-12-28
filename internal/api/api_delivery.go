package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/shivanshumangal007-dev/gohook/internal/domain"
)

type createDeliveryRequest struct {
	EventId    string `json:"event_id"`
	EndpointId string `json:"endpoint_id"`
}

type updateDeliveryRequest struct {
	Status   *domain.StatusEnum `json:"status"`
	Attempts *int               `json:"attempts"`
}

func (a *Api) CreateDelivery(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var request createDeliveryRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	delivery, err := domain.NewDelivery(request.EventId, request.EndpointId)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := a.Db.CreateDelivery(r.Context(), delivery); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create delivery")
		return
	}

	writeJSON(w, http.StatusCreated, delivery)
}

func (a *Api) UpdateDelivery(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("delivery_id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "delivery id is required")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var request updateDeliveryRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if request.Status == nil && request.Attempts == nil {
		writeError(w, http.StatusBadRequest, "provide status or attempts to update")
		return
	}
	if request.Attempts != nil && (*request.Attempts < 0 || *request.Attempts > 5) {
		writeError(w, http.StatusBadRequest, "attempts must be between 0 and 5")
		return
	}

	existing, err := a.Db.GetDeliveryByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "delivery not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not get delivery")
		return
	}

	if request.Status != nil && *request.Status != existing.Status {
		if _, err := existing.TransitionTo(*request.Status); err != nil {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
	}
	if request.Attempts != nil {
		existing.Attempts = *request.Attempts
	}

	if err := a.Db.UpdateDelivery(r.Context(), existing); err != nil {
		writeError(w, http.StatusInternalServerError, "could not update delivery")
		return
	}
	writeJSON(w, http.StatusOK, existing)
}

func (a *Api) GetDeliveryByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("delivery_id")
	if id == "" {
		writeError(w, http.StatusBadRequest, "delivery id is required")
		return
	}

	delivery, err := a.Db.GetDeliveryByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "delivery not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not get delivery")
		return
	}
	writeJSON(w, http.StatusOK, delivery)
}
