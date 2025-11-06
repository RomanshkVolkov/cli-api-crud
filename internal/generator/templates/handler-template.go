package handler

import (
	"net/http"
	"project-name/internal/core/domain"
	"project-name/internal/core/lg"
	"project-name/internal/core/service"
)

type EntityHandler interface {
	GetEntities(w http.ResponseWriter, r *http.Request)
	CreateEntity(w http.ResponseWriter, r *http.Request)
	UpdateEntity(w http.ResponseWriter, r *http.Request)
	DeleteEntity(w http.ResponseWriter, r *http.Request)
}

type entityHandler struct {
	entityService service.EntityService
}

func NewEntityHandler(entityService service.EntityService) EntityHandler {
	return &entityHandler{
		entityService: entityService,
	}
}

func (h *entityHandler) GetEntities(w http.ResponseWriter, r *http.Request) {
	// Obtener usuarios del servicio
	entities := h.entityService.GetEntities(r.Context())

	// Respuesta exitosa
	SendResult(w, http.StatusOK, entities)
}

// CreateEntity maneja la petición POST /entitys
func (h *entityHandler) CreateEntity(w http.ResponseWriter, r *http.Request) {
	req, err := ValidateRequest[domain.CreateEntity](r)
	if err != nil {
		SendErrorResponse(w, http.StatusBadRequest, "Validation failed", err.Error())
		return
	}

	entity := h.entityService.CreateEntity(r.Context(), req)

	SendResult(w, http.StatusCreated, entity)
}

func (h *entityHandler) UpdateEntity(w http.ResponseWriter, r *http.Request) {
	// Extraer ID del path
	id := r.PathValue("id")
	if id == "" {
		SendErrorResponse(w, http.StatusBadRequest, "Invalid entity ID", "Entity ID is required")
		return
	}

	req, err := ValidateRequest[domain.UpdateEntityRequest](r)
	if err != nil {
		SendErrorResponse(w, http.StatusBadRequest, "Invalid request", err.Error())
		return
	}

	entity := h.entityService.UpdateEntity(r.Context(), id, req)

	// Respuesta exitosa
	SendResult(w, http.StatusOK, entity)
}

func (h *entityHandler) DeleteEntity(w http.ResponseWriter, r *http.Request) {
	// Extraer ID del path
	id := r.PathValue("id")
	if id == "" {
		SendErrorResponse(w, http.StatusBadRequest, "Invalid entity ID", "Entity ID is required")
		return
	}

	// Eliminar usuario a través del servicio
	response := h.entityService.DeleteEntity(r.Context(), id)

	// respuesta procesada
	SendResult(w, http.StatusOK, "delete entity action processed", response)
}
