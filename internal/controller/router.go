package controller

import (
	"veil/internal/service"
	"github.com/gin-gonic/gin"
)


type Router struct {
	userService *service.UserService
	authService *service.AuthService
}

func NewRouter(userService *service.UserService) *Router {
	return &Router{userService: userService}
}

func (r *Router) SetupRoutes() (engine *gin.Engine){
	engine = gin.New()
	v1 := engine.Group("/api/v1")

	//Публичные маршруты
	v1.POST("/auth/register")

	//Приватные маршруты

	return engine
}