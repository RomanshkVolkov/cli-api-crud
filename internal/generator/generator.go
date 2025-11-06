package generator

import (
	"api-crud-generator/pkg/utils"
	"fmt"
	"os"
	"strings"
)

const (
	httpFilename       = "./internal/adapters/http/entity.go"
	handlerFilename    = "./internal/adapters/handler/entity.go"
	serviceFilename    = "./internal/core/service/entity.go"
	repositoryFilename = "./internal/core/repository/entity.go"
)

type Files struct {
	Filename string
	Content  string
}

func GenerateCrud(singularEntityName string, pluralEntityName string, projectName string) error {

	singularFirstUpper := utils.ToUpperFirst(singularEntityName) // replace Entity
	singularFirstLower := utils.ToLowerFirst(singularEntityName) // replace entity
	singularLower := utils.ToLower(singularEntityName)           // replace entity

	pluralFirstUpper := utils.ToUpperFirst(pluralEntityName) // replace Entities
	pluralFirstLower := utils.ToLowerFirst(pluralEntityName) // replace entities
	pluralLower := utils.ToLower(pluralEntityName)           // replace entities

	replacer := strings.NewReplacer(
		"Entity", singularFirstUpper,
		"entity", singularFirstLower,
		"entity", singularLower,
		"Entities", pluralFirstUpper,
		"entities", pluralFirstLower,
		"entities", pluralLower,
		"project-name", projectName,
	)

	createdFiles := []Files{
		{
			Filename: strings.Replace(httpFilename, "entity", singularLower, 1),
			Content:  httpTemplate,
		},
		{
			Filename: strings.Replace(handlerFilename, "entity", singularLower, 1),
			Content:  handlerTemplate,
		},
		{
			Filename: strings.Replace(serviceFilename, "entity", singularLower, 1),
			Content:  serviceTemplate,
		},
		{
			Filename: strings.Replace(repositoryFilename, "entity", singularLower, 1),
			Content:  repositoryTemplate,
		},
	}

	for _, file := range createdFiles {
		if _, err := os.Stat(file.Filename); err == nil {
			return fmt.Errorf("file already exists %s", file.Filename)
		} else if !os.IsNotExist(err) {
			return fmt.Errorf("error verificando archivo %s: %w", file.Filename, err)
		}

		createdFile, err := os.Create(file.Filename)
		if err != nil {
			return err
		}

		processedContent := replacer.Replace(file.Content)

		_, err = createdFile.WriteString(processedContent)
		if err != nil {
			return err
		}
	}

	return nil

}

const httpTemplate = `package http

import (
	"github.com/go-chi/chi/v5"
	"gorm.io/gorm"
	"project-name/internal/adapters/handler"
	"project-name/internal/core/domain"
	"project-name/internal/core/repository"
	"project-name/internal/core/service"
)

func InitEntityRoutes(db *gorm.DB, r chi.Router) {
	entityRepository := repository.NewEntityRepository(db)
	entityService := service.NewEntityService(entityRepository)
	entityHandler := handler.NewEntityHandler(entityService)

	r.Route("/entity", func(r chi.Router) {
		r.Get("/", entityHandler.GetEntities)
		r.Post("/", entityHandler.CreateEntity)
		r.Put("/", entityHandler.UpdateEntity)
		r.Delete("/", entityHandler.DeleteEntity)
	})
}

func GetEntityRoutes() []domain.RouteInfo {
	return []domain.RouteInfo{
		{
			Method:      "GET",
			Path:        "/entity",
			Description: "Retrieve all entities",
			Handler:     "GetEntities",
		},
		{
			Method:      "Post",
			Path:        "/entity",
			Description: "Create a new entity",
			Handler:     "CreateEntity",
		},
		{
			Method:      "PUT",
			Path:        "/entity",
			Description: "Update entity",
			Handler:     "UpdateEntity",
		},
		{
			Method:      "Delete",
			Path:        "/entity",
			Description: "Delete entity",
			Handler:     "DeleteEntity",
		},
	}
}
`

const handlerTemplate = `package handler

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
`

const serviceTemplate = `package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/nrednav/cuid2"
	"project-name/internal/core/domain"
	"project-name/internal/core/domain/schema"
	"project-name/internal/core/repository"
)

type EntityService interface {
	GetEntities(ctx context.Context) (domain.APIResponse[[]domain.Entities], error)
	CreateEntity(ctx context.Context, req *domain.CreateEntity) (domain.APIResponse[*domain.Entities], error)
	UpdateEntity(ctx context.Context, id string, req *domain.UpdateEntityRequest) (domain.APIResponse[*domain.Entities], error)
	DeleteEntity(ctx context.Context, id string) domain.APIResponse[*domain.Entities]
}

type entityService struct {
	entityRepository repository.EntityRepository
}

func NewEntityService(entityRepository repository.EntityRepository) EntityService {
	return &entityService{
		entityRepository: entityRepository,
	}
}

func (s *entityService) GetEntities(ctx context.Context) (domain.APIResponse[[]domain.Entities], error) {
	// Validaciones de negocio pueden ir aquí
	// Por ejemplo: verificar permisos, filtros, etc.

	entities, err := s.entityRepository.GetEntities(ctx)
	if err != nil {
		return domain.APIResponse[[]domain.Entities]{
			Message: domain.Message{
				Es: "Error al obtener usuarios",
				En: "Error retrieving entities",
			},
			Data: []domain.Entities{},
		}, fmt.Errorf("error retrieving entities: %w", err)
	}

	// Aquí puedes aplicar lógica de negocio adicional
	// Por ejemplo: filtrar usuarios inactivos, aplicar transformaciones, etc.

	return domain.APIResponse[[]domain.Entities]{
		Success: true,
		Message: domain.Message{
			Es: "Lista de usuarios",
			En: "Entities list",
		},
		Data: entities,
	}, nil
}

func (s *entityService) CreateEntity(ctx context.Context, req *domain.CreateEntity) (domain.APIResponse[*domain.Entities], error) {
	fields := schema.GenericForm[domain.CreateEntity]{Data: *req}
	failValidatedFields := schema.FormValidator(fields)

	if len(failValidatedFields) > 0 {
		return domain.APIResponse[*domain.Entities]{
			Success: false,
			Message: domain.Message{
				En: "Check the fields",
				Es: "Verifica los campos",
			},
			Data:        nil,
			SchemaError: failValidatedFields,
		}, nil
	}

	// Validar que el email no esté ya registrado
	existingEntity, err := s.entityRepository.GetEntityByUnique(ctx, req.Email)
	if err != nil {
		return domain.APIResponse[*domain.Entities]{
			Success: false,
			Message: domain.Message{
				En: "Error checking existing entity",
				Es: "Error verificando usuario existente",
			},
			Data: nil,
		}, nil
	}

	if existingEntity != nil {
		return domain.APIResponse[*domain.Entities]{
			Success: false,
			Message: domain.Message{
				En: "Entity with this email already exists",
				Es: "Usuario con este email ya existe",
			},
			Data: nil,
			SchemaError: map[string][]string{
				"email": {"Email already exists"},
			},
		}, nil
	}

	now := time.Now()
	entity := &domain.Entities{
		BaseModel: domain.BaseModel{
			ID:        cuid2.Generate(),
			CreatedAt: now,
			UpdatedAt: now,
		},
		Email: fields.Data.Email,
		Name:  fields.Data.Name,
	}

	createdEntity, createdIDerr := s.entityRepository.CreateEntity(ctx, entity)
	if createdIDerr != nil {
		return domain.APIResponse[*domain.Entities]{
			Success: false,
			Message: domain.Message{
				En: "Error creating entity",
				Es: "Error creando usuario",
			},
			Data: createdEntity,
		}, nil
	}

	return domain.APIResponse[*domain.Entities]{
		Success: true,
		Message: domain.Message{
			En: "Entity created successfully",
			Es: "Usuario creado exitosamente",
		},
		Data: entity,
	}, nil
}

func (s *entityService) UpdateEntity(ctx context.Context, id string, req *domain.UpdateEntityRequest) (domain.APIResponse[*domain.Entities], error) {
	if id == "" {
		return domain.APIResponse[*domain.Entities]{
			Success: false,
			Message: domain.Message{
				En: "Entity ID is required",
				Es: "ID de usuario es requerido",
			},
			Data: nil,
		}, errors.New("entity ID is required")
	}

	if req == nil {
		return domain.APIResponse[*domain.Entities]{
			Success: false,
			Message: domain.Message{
				En: "Update entity request is required",
				Es: "Solicitud de actualización de usuario es requerida",
			},
			Data: nil,
		}, errors.New("update entity request is required")
	}

	// Verificar que el usuario existe
	existingEntity, err := s.entityRepository.GetEntityByID(ctx, id)
	if err != nil {
		return domain.APIResponse[*domain.Entities]{
			Success: false,
			Message: domain.Message{
				En: "Entity not found",
				Es: "Usuario no encontrado",
			},
			Data: nil,
		}, err
	}

	// Si se está actualizando el email, verificar que no exista otro usuario con ese email
	if req.Email != "" && req.Email != existingEntity.Email {
		entityWithEmail, err := s.entityRepository.GetEntityByEmail(ctx, req.Email)
		if err != nil {
			return domain.APIResponse[*domain.Entities]{
				Success: false,
				Message: domain.Message{
					En: "Error checking email availability",
					Es: "Error al verificar disponibilidad del email",
				},
				Data: nil,
			}, fmt.Errorf("error checking email availability: %w", err)
		}
		if entityWithEmail != nil {
			return domain.APIResponse[*domain.Entities]{
				Success: false,
				Message: domain.Message{
					En: "Entity with this email already exists",
					Es: "Entity with this email already exists",
				},
				Data: nil,
			}, errors.New("email is already in use by another entity")
		}
	}

	// Actualizar campos
	assignIfNotEmpty(&existingEntity.Name, req.Name)
	assignIfNotEmpty(&existingEntity.Email, req.Email)
	assignIfNotEmpty(&existingEntity.RoleID, req.RoleID)
	assignIfNotEmpty(&existingEntity.Phone, req.Phone)
	assignIfNotNilNumber(&existingEntity.Commission, req.Commission)
	assignIfNotEmpty(&existingEntity.CountryID, req.CountryID)
	assignIfNotEmpty(&existingEntity.StateID, req.StateID)
	assignIfNotEmpty(&existingEntity.CityID, req.CityID)
	assignIfNotEmpty(&existingEntity.CompanyID, req.CompanyID)

	existingEntity.UpdatedAt = time.Now()

	entity, err := s.entityRepository.UpdateEntity(ctx, id, existingEntity)
	if err != nil {
		return domain.APIResponse[*domain.Entities]{
			Success: false,
			Message: domain.Message{
				En: "Error updating entity",
				Es: "Error al actualizar usuario",
			},
			Data: nil,
		}, fmt.Errorf("error updating entity: %w", err)
	}

	return domain.APIResponse[*domain.Entities]{
		Success: true,
		Message: domain.Message{
			Es: "Usuario actualizado correctamente",
			En: "Entity updated successfully",
		},
		Data: entity,
	}, nil
}

func (s *entityService) DeleteEntity(ctx context.Context, id string) domain.APIResponse[*domain.Entities] {
	if id == "" {
		return domain.APIResponse[*domain.Entities]{
			Success: false,
			Message: domain.Message{
				En: "please provide entity",
				Es: "por favor especifique un usuario",
			},
			Data: nil,
		}
	}

	// Verificar que el usuario existe antes de eliminarlo
	_, err := s.entityRepository.GetEntityByID(ctx, id)
	if err != nil {
		return domain.APIResponse[*domain.Entities]{
			Success: false,
			Message: domain.Message{
				Es: "entity not found",
				En: "usuario no encontrado",
			},
			Data: nil,
		}
	}

	err = s.entityRepository.DeleteEntity(ctx, id)
	if err == nil {
		return domain.APIResponse[*domain.Entities]{
			Success: true,
			Message: domain.Message{
				En: "entity deleted successfully",
				Es: "usuario eliminado correctamente",
			},
			Data: nil,
		}
	}

	return domain.APIResponse[*domain.Entities]{
		Success: false,
		Message: domain.Message{
			En: "internal server error",
			Es: "error interno de servidor",
		},
		Data: nil,
	}
}
`

const repositoryTemplate = `package repository

import (
	"context"

	"github.com/nrednav/cuid2"
	"gorm.io/gorm"
	"project-name/internal/core/domain"
)

type EntityRepository interface {
	GetEntities(ctx context.Context) ([]domain.Entities, error)
	CreateEntity(ctx context.Context, entity *domain.Entities) (*domain.Entities, error)
	UpdateEntity(ctx context.Context, id string, entity domain.Entities) (*domain.Entities, error)
	DeleteEntity(ctx context.Context, id string) error
}

type entityRepository struct {
	db *gorm.DB
}

func NewEntityRepository(db *gorm.DB) EntityRepository {
	return &entityRepository{
		db: db,
	}
}

func (r *entityRepository) GetEntities(ctx context.Context) ([]domain.Entities, error) {
	entitys := []domain.Entities{}

	err := r.db.Preload("Role").Preload("Company").Model(&domain.Entities{}).Find(&entitys).Error

	if err != nil {
		return nil, err
	}

	return entitys, nil
}

func (r *entityRepository) CreateEntity(ctx context.Context, entity *domain.Entities) (*domain.Entities, error) {
	err := r.db.Create(&entity).Error

	if err != nil {
		return entity, err
	}

	return entity, nil
}

func (r *entityRepository) UpdateEntity(ctx context.Context, id string, entity domain.Entities) (*domain.Entities, error) {

	if err := r.db.Model(&domain.Entities{}).Where("id = ?", id).Updates(entity).Error; err != nil {
		return nil, err
	}

	return &entity, nil
}

func (r *entityRepository) DeleteEntity(ctx context.Context, id string) error {
	entity := domain.Entities{}
	err := r.db.Delete(&entity, "id = ?", id).Error
	return err
}
`
