package service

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
