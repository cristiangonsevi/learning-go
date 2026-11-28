package router

import (
	"url-shortener/internal/handler"

	docs "url-shortener/cmd/docs"

	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

// @title           Swagger Example API
// @version         1.0
// @description     This is a sample server celler server.
// @termsOfService  http://swagger.io/terms/

// @contact.name   API Support
// @contact.url    http://www.swagger.io/support
// @contact.email  support@swagger.io

// @license.name  Apache 2.0
// @license.url   http://www.apache.org/licenses/LICENSE-2.0.html

// @host      localhost:8080
// @BasePath  /api

// @securityDefinitions.basic  BasicAuth

// @externalDocs.description  OpenAPI
// @externalDocs.url          https://swagger.io/resources/open-api/
func New(userHandler *handler.UserHandler, urlHandler *handler.URLHandlerStruct) *gin.Engine {
	r := gin.Default()
	docs.SwaggerInfo.BasePath = "/api/"
	auth := r.Group("/api/auth")

	{
		auth.POST("/register", userHandler.CreateUserHandler)
	}

	url := r.Group("/api/url")

	{
		url.POST("/", urlHandler.CreateURLHandler)
	}

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	return r
}
