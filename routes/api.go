package routes

import (
	"github.com/goravel/framework/facades"

	"belajar_crud_api_golang/app/http/controllers"
)

func Api() {
	userController := controllers.NewUserController()
	facades.Route().Get("/users/{id}", userController.Show)
	facades.Route().Get("/api/users", userController.Index)
	facades.Route().Post("/api/users", userController.Store)
	facades.Route().Get("/api/users/:id", userController.Show)
	facades.Route().Put("/api/users/:id", userController.Update)
	facades.Route().Delete("/api/users/:id", userController.Destroy)
}
