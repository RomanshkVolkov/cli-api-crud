package http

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
