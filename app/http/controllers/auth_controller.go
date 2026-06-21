package controllers

import (
	apphttp "load-balancer-backend/app/http"
	"load-balancer-backend/app/facades"
	"load-balancer-backend/app/models"
	"load-balancer-backend/app/models/dto"

	contractsorm "github.com/goravel/framework/contracts/database/orm"
	"github.com/goravel/framework/contracts/http"
	"golang.org/x/crypto/bcrypt"
)

type AuthController struct {
	orm contractsorm.Orm
}

func NewAuthController(orm contractsorm.Orm) *AuthController {
	return &AuthController{orm: orm}
}

func (a *AuthController) Login(ctx http.Context) http.Response {
	var req dto.LoginRequest
	if err := ctx.Request().Bind(&req); err != nil {
		return apphttp.Error(ctx, 422, err.Error())
	}

	var user models.User
	if err := a.orm.Query().Where("email", req.Email).First(&user); err != nil {
		return apphttp.Error(ctx, 401, "invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return apphttp.Error(ctx, 401, "invalid credentials")
	}

	token, err := facades.Auth(ctx).Login(&user)
	if err != nil {
		return apphttp.Error(ctx, 500, err.Error())
	}

	return apphttp.Success(ctx, http.Json{"token": token})
}

func (a *AuthController) Register(ctx http.Context) http.Response {
	var req dto.RegisterRequest
	if err := ctx.Request().Bind(&req); err != nil {
		return apphttp.Error(ctx, 422, err.Error())
	}

	var existing models.User
	if err := a.orm.Query().Where("email", req.Email).First(&existing); err == nil {
		return apphttp.Error(ctx, 409, "email already in use")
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

	if err := a.orm.Query().Create(&user); err != nil {
		return apphttp.Error(ctx, 500, err.Error())
	}

	return apphttp.Created(ctx, toUserResponse(user))
}
