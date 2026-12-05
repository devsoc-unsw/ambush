package jerk

import (
	"backend/internal/httpx"
	"encoding/json"
	"net/http"

	"github.com/google/uuid"
)

type createRoleRequest struct {
	Name string `json:"name"`
}

type roleResponse struct {
	ID   uuid.UUID `json:"id"`
	Name string    `json:"name"`
}

func (h *Handler) createRole(w http.ResponseWriter, r *http.Request) {
	teamID, ok := httpx.PathUUID(r, "team_id")
	if !ok {
		httpx.WriteError(w, http.StatusBadRequest, "invalid team_id")
		return
	}

	var req createRoleRequest
	err := json.NewDecoder(r.Body).Decode(&req)
	if err != nil {
		httpx.WriteError(w, http.StatusBadRequest, "Invalid JSON body")
		return
	}

	role, err := h.roles.AddRole(r.Context(), teamID, req.Name)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	httpx.WriteJSON(w, http.StatusCreated, roleResponse{ID: role.ID, Name: role.Name})
}
