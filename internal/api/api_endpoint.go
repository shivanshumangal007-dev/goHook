package api

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"time"

	"github.com/shivanshumangal007-dev/gohook/internal/domain"
)

type createEndpointRequest struct {
	URL          string   `json:"url"`
	EventTypes   []string `json:"secret"`
	Description  string   `json:"description"`
	RateLimitRPS int      `json:"rate_limit_rps"`
}
type CreateEndpointResponse struct {
	*domain.Endpoint
	Secret string `json:"secret"`
}
type UpdateEndpointRequest struct {
	URL          *string   `json:"url"`
	EventTypes   *[]string `json:"event_types"`
	Description  *string   `json:"description"`
	RateLimitRPS *int      `json:"rate_limit_rps"`
	IsActive     *bool     `json:"is_active"`
}
type UpdateEndpointResponse struct {
	*domain.Endpoint
}

func (a *Api) CreateEndpoint(w http.ResponseWriter, r *http.Request) {
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	var request createEndpointRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	in := &domain.NewEndpointInput{
		URL:          request.URL,
		Description:  request.Description,
		EventTypes:   request.EventTypes,
		RateLimitRPS: request.RateLimitRPS,
	}
	endpoint, err := domain.NewEndpoint(*in, time.Now())
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := a.Db.CreateEndpoint(r.Context(), endpoint); err != nil {
		writeError(w, http.StatusInternalServerError, "could not create endpoint")
		return
	}

	writeJSON(w, http.StatusCreated, CreateEndpointResponse{endpoint, endpoint.Secret})
}

func (a *Api) GetEndpoint(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	endpoint, err := a.Db.GetEndpointByID(r.Context(), id)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, http.StatusNotFound, "endpoint not found")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not get endpoint")
		return
	}

	writeJSON(w, http.StatusOK, endpoint)
}
func (a *Api) GetEndpoints(w http.ResponseWriter, r *http.Request) {
	endpoints, err := a.Db.GetEndpoints(r.Context())
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not get endpoints")
		return
	}
	if endpoints == nil {
		writeError(w, http.StatusNotFound, "no endpoints found")
		return
	}
	writeJSON(w, http.StatusOK, endpoints)
}
func (a *Api) UpdateEndpoint(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	endpoint, err := a.Db.GetEndpointByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not get endpoint")
		return
	}
	var request UpdateEndpointRequest
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	if request.URL != nil {
		endpoint.URL = *request.URL
	}
	if request.EventTypes != nil {
		endpoint.EventTypes = *request.EventTypes
	}
	if request.Description != nil {
		endpoint.Description = *request.Description
	}
	if request.RateLimitRPS != nil {
		endpoint.RateLimitRPS = *request.RateLimitRPS
	}
	if err := a.Db.UpdateEndpoint(r.Context(), endpoint); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, UpdateEndpointResponse{endpoint})

}
