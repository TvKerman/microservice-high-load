package handlers

import (
	"encoding/json"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"

	"go-microservice/models"
	"go-microservice/services"
	"go-microservice/utils"
)

type UserHandler struct {
	svc         *services.UserService
	integration *services.IntegrationService
}

func NewUserHandler(svc *services.UserService, integration *services.IntegrationService) *UserHandler {
	return &UserHandler{svc: svc, integration: integration}
}

func (h *UserHandler) List(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, h.svc.List())
}

func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	user, ok := h.svc.Get(id)
	if !ok {
		http.Error(w, models.ErrNotFound.Error(), http.StatusNotFound)
		return
	}

	writeJSON(w, http.StatusOK, user)
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := user.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	saved := h.svc.Create(user)

	utils.LogUserActionAsync("CREATE", saved.ID)
	h.integration.LogAuditAsync("CREATE", saved.ID)

	writeJSON(w, http.StatusCreated, saved)
}

func (h *UserHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	var user models.User
	if err := json.NewDecoder(r.Body).Decode(&user); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if err := user.Validate(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	updated, ok := h.svc.Update(id, user)
	if !ok {
		http.Error(w, models.ErrNotFound.Error(), http.StatusNotFound)
		return
	}

	utils.LogUserActionAsync("UPDATE", id)
	h.integration.LogAuditAsync("UPDATE", id)

	writeJSON(w, http.StatusOK, updated)
}

func (h *UserHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := parseID(r)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	if !h.svc.Delete(id) {
		http.Error(w, models.ErrNotFound.Error(), http.StatusNotFound)
		return
	}

	utils.LogUserActionAsync("DELETE", id)
	h.integration.LogAuditAsync("DELETE", id)

	w.WriteHeader(http.StatusNoContent)
}

func parseID(r *http.Request) (int, error) {
	return strconv.Atoi(mux.Vars(r)["id"])
}

func writeJSON(w http.ResponseWriter, status int, v interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}
