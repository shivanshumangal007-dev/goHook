package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"

	"github.com/shivanshumangal007-dev/gohook/internal/domain"
)

type createDeliveryRequest struct {
	EventId    string            `json:"event_id"`
	EndpointId string            `json:"endpoint_id"`
	Status     domain.StatusEnum `json:"Status"`
	Attempts   int               `json:"attempts"`
}
type updateDeliveryRequest struct {
	DeliveryId string             `json:"delivery_id"`
	Status     *domain.StatusEnum `json:"Status"`   // nil if not sent
	Attempts   *int               `json:"attempts"` // nil if not sent
}

func (a *Api) CreateDelivery(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1048576)
	var request createDeliveryRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	delivery := domain.NewDelivery(request.EventId, request.EndpointId, request.Status, request.Attempts)

	err := a.Db.CreateDelivery(r.Context(), delivery)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not create delivery")
		return
	}

	writeJSON(w, http.StatusCreated, delivery)
}

func (a *Api) UpdateDelivery(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	var request updateDeliveryRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}

	existing, err := a.Db.GetDeliveryByID(r.Context(), request.DeliveryId)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not get endpoint")
		return
	}

	if request.Status != nil {
		if existing.Status != *request.Status  && existing.CanTransitionTo(*request.Status) {
			existing.Status = *request.Status
		}else{
			writeError(w, http.StatusBadRequest, fmt.Sprintf("cannot transition to %s", *request.Status))
			return
		}
	}
	if request.Attempts != nil {
		if *request.Attempts > 5{
			writeError(w, http.StatusBadRequest, "attempts cannot be more than 5")
		}
		existing.Attempts = *request.Attempts
	}
	err = a.Db.UpdateDelivery(r.Context(), existing)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not update delivery")
		return
	}

	writeJSON(w, http.StatusOK, existing)
}

func (a *Api) GetDeliveryByID(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("delivery_id")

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