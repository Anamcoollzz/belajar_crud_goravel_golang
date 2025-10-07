package controllers

import (
	"belajar_crud_api_golang/app/models"

	"github.com/goravel/framework/contracts/http"
	"github.com/goravel/framework/facades"
)

type UserController struct {
	// Dependent services
}

func NewUserController() *UserController {
	return &UserController{
		// Inject services
	}
}

func (r *UserController) Index(ctx http.Context) http.Response {
	var users []models.User
	var total int64
	page := ctx.Request().QueryInt("page", 1)
	perPage := 10
	err := facades.Orm().Query().Paginate(page, perPage, &users, &total)
	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{
			"error": err.Error(),
		})
	}

	return ctx.Response().Json(http.StatusOK, http.Json{
		"total":   total,
		"page":    page,
		"limit":   perPage,
		"pages":   (int(total) + perPage - 1) / perPage,
		"data":    users,
		"message": "Users retrieved successfully",
		"status":  "success",
	})
}

func (r *UserController) Show(ctx http.Context) http.Response {
	id := ctx.Request().Route("id")
	var user models.User
	err := facades.Orm().Query().Where("id", id).First(&user)
	if err != nil {
		return ctx.Response().Json(http.StatusNotFound, http.Json{
			"error": "User not found",
		})
	}

	return ctx.Response().Json(http.StatusOK, http.Json{
		"data":    user,
		"message": "User found",
		"status":  "success",
	})
}

func (r *UserController) Store(ctx http.Context) http.Response {

	validator, err := ctx.Request().Validate(map[string]string{
		"name":     "required|string",
		"email":    "required|email",
		"password": "required|string",
		"avatar":   "image",
	})

	if err != nil {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{
			"error": err.Error(),
		})
	}

	if validator.Fails() {
		return ctx.Response().Json(http.StatusUnprocessableEntity, http.Json{
			"errors":  validator.Errors().All(),
			"message": "Validation failed",
			"status":  "error",
		})
	}

	password, err := facades.Hash().Make(ctx.Request().Input("password"))

	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{
			"error": err.Error(),
		})
	}

	var path *string
	if avatar, errAvatar := ctx.Request().File("avatar"); errAvatar == nil {
		// Simpan file avatar
		pathAvatar, err := facades.Storage().Disk("public").PutFile("avatars", avatar)
		if err != nil {
			return ctx.Response().Json(http.StatusInternalServerError, http.Json{
				"error": err.Error(),
			})
		}

		if pathAvatar != "" {
			path = &pathAvatar
		}
	}

	// Create user
	user := models.User{
		Name:     ctx.Request().Input("name"),
		Email:    ctx.Request().Input("email"),
		Password: password,
		Avatar:   path,
	}

	err2 := facades.Orm().Query().Create(&user)
	if err2 != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{
			"error": err2.Error(),
		})
	}

	return ctx.Response().Json(http.StatusCreated, http.Json{
		"data":    user,
		"message": "User created successfully",
		"status":  "success",
	})
}

func (r *UserController) Update(ctx http.Context) http.Response {
	validator, err := ctx.Request().Validate(map[string]string{
		"name":     "required|string",
		"email":    "required|email",
		"password": "string",
	})

	if err != nil {
		return ctx.Response().Json(http.StatusBadRequest, http.Json{
			"error": err.Error(),
		})
	}

	if validator.Fails() {
		return ctx.Response().Json(http.StatusUnprocessableEntity, http.Json{
			"errors":  validator.Errors().All(),
			"message": "Validation failed",
			"status":  "error",
		})
	}

	var password *string
	if ctx.Request().Input("password") != "" {
		hashedPassword, err := facades.Hash().Make(ctx.Request().Input("password"))

		if err != nil {
			return ctx.Response().Json(http.StatusInternalServerError, http.Json{
				"error": err.Error(),
			})
		}
		password = &hashedPassword
	}

	var path *string
	if avatar, errAvatar := ctx.Request().File("avatar"); errAvatar == nil {
		// Simpan file avatar
		pathAvatar, err := facades.Storage().Disk("public").PutFile("avatars", avatar)
		if err != nil {
			return ctx.Response().Json(http.StatusInternalServerError, http.Json{
				"error": err.Error(),
			})
		}

		if pathAvatar != "" {
			path = &pathAvatar
		}
	}

	// Update user
	user := models.User{
		Name:  ctx.Request().Input("name"),
		Email: ctx.Request().Input("email"),
	}

	if password != nil {
		user.Password = *password
	}

	if path != nil {
		user.Avatar = path
	}

	_, err2 := facades.Orm().Query().Where("id", ctx.Request().Route("id")).Update(&user)
	if err2 != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{
			"error": err2.Error(),
		})
	}

	userFind := models.User{}
	facades.Orm().Query().Where("id", ctx.Request().Route("id")).First(&userFind)

	return ctx.Response().Json(http.StatusOK, http.Json{
		"data":    userFind,
		"message": "User updated successfully",
		"status":  "success",
	})
}

func (r *UserController) Destroy(ctx http.Context) http.Response {
	id := ctx.Request().Route("id")

	userFind := models.User{}
	facades.Orm().Query().Where("id", id).First(&userFind)

	// delete avatar
	if userFind.Avatar != nil {
		if facades.Storage().Disk("public").Exists(*userFind.Avatar) {
			facades.Storage().Disk("public").Delete(*userFind.Avatar)
		}
	}

	if userFind.ID == 0 {
		return ctx.Response().Json(http.StatusNotFound, http.Json{
			"error": "User not found",
		})
	}

	_, err := facades.Orm().Query().Where("id", id).Delete(&models.User{})

	if err != nil {
		return ctx.Response().Json(http.StatusInternalServerError, http.Json{
			"error": err.Error(),
		})
	}

	return ctx.Response().Json(http.StatusOK, http.Json{
		"message": "User deleted successfully",
		"status":  "success",
	})
}
