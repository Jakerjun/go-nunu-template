package server

import (
	"github.com/gin-gonic/gin"
	apiV1 "project/api/v1"
	"project/internal/middleware"
	"project/internal/router"
	"project/pkg/server/http"
)

func NewHTTPServer(
	deps router.RouterDeps,
) *http.Server {
	if deps.Config.GetString("env") == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}
	s := http.NewServer(
		gin.Default(),
		deps.Logger,
		http.WithServerHost(deps.Config.GetString("http.host")),
		http.WithServerPort(deps.Config.GetInt("http.port")),
	)

	s.Use(
		middleware.CORSMiddleware(),
		//middleware.ResponseLogMiddleware(deps.Logger),
		//middleware.RequestLogMiddleware(deps.Logger),
		//middleware.SignMiddleware(log),
	)

	// 测试页面
	s.GET("/", func(ctx *gin.Context) {
		deps.Logger.WithContext(ctx).Info("hello")
		apiV1.HandleSuccess(ctx, map[string]interface{}{
			":)": "Thank you for using nunu!",
		})
	})

	v1 := s.Group("/v1")
	router.InitUserRouter(deps, v1)

	return s
}
