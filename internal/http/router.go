package http

import (
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"users-subscriptions/internal/usecase"
	"users-subscriptions/logger"

	_ "users-subscriptions/docs"
)

func NewRouter(handler *gin.Engine, l logger.Interface, t usecase.UserSubscriptionUseCase) {
	handler.Use(gin.Logger())
	handler.Use(gin.Recovery())

	h := handler.Group("/")
	{
		newUserRoutes(h, t, l)
	}
	h.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))
}
