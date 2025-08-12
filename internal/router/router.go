package router

import (
	"github.com/gin-gonic/gin"
	"github.com/yearm/kratos-pkg-example/internal/controller"
	"github.com/yearm/kratos-pkg/xhttp/xgin"
)

func NewRouter(
	userController *controller.UserController,
) *gin.Engine {
	e := gin.New()
	e.Use(xgin.Middlewares(
		xgin.DefaultServerMiddlewares(),
	))
	v1 := e.Group("/v1")

	user := v1.Group("/user")
	user.GET("/", userController.GetUser)

	return e
}
