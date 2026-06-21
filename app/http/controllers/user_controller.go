package controllers

import (
	apphttp "load-balancer-backend/app/http"
	"load-balancer-backend/app/models"
	"load-balancer-backend/app/models/dto"

	contractsorm "github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/contracts/http"
	"golang.org/x/crypto/bcrypt"
)

type UserController struct {
	orm contractsorm.Orm
}

func NewUserController(orm contractsorm.Orm) *UserController {
	return &UserController{orm: orm}
}

func (r *UserController) Index(ctx http.Context) http.Response {
	var users []models.User
	if err := r.orm.Query().Find(&users); err != nil {
		return apphttp.Error(ctx, 500, err.Error())
	}

	response := make([]dto.UserResponse, len(users))
	for i, u := range users {
		response[i] = toUserResponse(u)
	}

	return apphttp.Success(ctx, response)
}

func (r *UserController) Store(ctx http.Context) http.Response {
	var req dto.CreateUserRequest
	if err := ctx.Request().Bind(&req); err != nil {
		return apphttp.Error(ctx, 422, err.Error())
	}

	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return apphttp.Error(ctx, 500, "could not hash password")
	}

	user := models.User{
		Username: req.Username,
		Email:    req.Email,
		Password: string(hashed),
	}

	if err := r.orm.Query().Create(&user); err != nil {
		return apphttp.Error(ctx, 500, err.Error())
	}

	return apphttp.Created(ctx, toUserResponse(user))
}

func (r *UserController) Show(ctx http.Context) http.Response {
	var user models.User
	if err := r.orm.Query().Where("id", ctx.Request().Route("id")).First(&user); err != nil {
		return apphttp.Error(ctx, 404, "user not found")
	}

	return apphttp.Success(ctx, toUserResponse(user))
}

func (r *UserController) Update(ctx http.Context) http.Response {
	var user models.User
	if err := r.orm.Query().Where("id", ctx.Request().Route("id")).First(&user); err != nil {
		return apphttp.Error(ctx, 404, "user not found")
	}

	var req dto.UpdateUserRequest
	if err := ctx.Request().Bind(&req); err != nil {
		return apphttp.Error(ctx, 422, err.Error())
	}

	user.Username = req.Username
	user.Email = req.Email

	if err := r.orm.Query().Save(&user); err != nil {
		return apphttp.Error(ctx, 500, err.Error())
	}

	return apphttp.Success(ctx, toUserResponse(user))
}

func toUserResponse(u models.User) dto.UserResponse {
	return dto.UserResponse{
		ID:        u.ID,
		Username:  u.Username,
		Email:     u.Email,
		CreatedAt: u.CreatedAt,
		UpdatedAt: u.UpdatedAt,
	}
}
