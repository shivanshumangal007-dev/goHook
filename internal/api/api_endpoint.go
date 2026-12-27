package api

import (
	"encoding/json"
	"net/http"

	"github.com/shivanshumangal007-dev/gohook/internal/domain"
)

func (a *Api) CreateEndpoint(w http.ResponseWriter, r *http.Request) {
	var endpoint domain.Endpoint
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	if err := json.NewDecoder(r.Body).Decode(&endpoint); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON payload")
		return
	}
	err := a.db.CreateEndpoint(r.Context(), &endpoint)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
	}
	writeJSON(w, http.StatusCreated, endpoint)
}
func (a *Api) GetEndpoint(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	endpoint, err := a.db.GetEndpointByID(r.Context(), id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, endpoint)
}
