package register

import (
	"slices"

	"github.com/gin-gonic/gin"
	"github.com/zjutjh/mygo/config"
	"github.com/zjutjh/mygo/middleware/cors"
	"github.com/zjutjh/mygo/swagger"

	"app/api"
	"app/api/admin"
	"app/api/dashboard"
	"app/api/gateway"
	"app/api/user"
)

func Route(router *gin.Engine) {
	router.Use(cors.Pick())

	r := router.Group(routePrefix())
	{
		routeBase(r, router)
	}
}

func routePrefix() string {
	return "/api"
}

func routeBase(r *gin.RouterGroup, router *gin.Engine) {
	if slices.Contains([]string{config.AppEnvDev, config.AppEnvTest}, config.AppEnv()) {
		r.GET("/swagger.json", swagger.DocumentHandler(router))
	}

	r.GET("/health", api.HealthHandler())
	r.GET("/dashboard", dashboard.ScoreHandler())

	r.GET("/problem/:id", user.ShowHandler())
	r.POST("/user/verify", user.VerifyHandler())
	r.POST("/user/info", user.InfoHandler())

	// 网关内部接口（gateway secret）
	g := r.Group("/gateway")
	{
		g.POST("/lookup", gateway.LookupHandler())
		g.POST("/register", gateway.RegisterHandler())
		g.POST("/login", gateway.LoginHandler())
		g.POST("/ensure-container", gateway.EnsureHandler())
		g.GET("/containers", gateway.ContainersHandler())
		g.POST("/session", gateway.SessionHandler())
	}

	// 管理接口（admin token）
	a := r.Group("/admin")
	{
		a.GET("/settings", admin.GetSettingsHandler())
		a.PUT("/settings", admin.UpdateSettingsHandler())
		a.GET("/containers", admin.ContainersHandler())
		a.POST("/containers/:id/reset", admin.ResetContainerHandler())
		a.POST("/containers/:id/start", admin.StartContainerHandler())
		a.POST("/containers/:id/stop", admin.StopContainerHandler())
		a.POST("/containers/:id/remove", admin.RemoveContainerHandler())
		a.POST("/containers/cleanup", admin.CleanupHandler())
		a.GET("/participants", admin.ParticipantsHandler())
		a.POST("/users/reset-passcode", admin.ResetPasscodeHandler())
		a.POST("/users/unlock", admin.UnlockUserHandler())
		a.GET("/stats", admin.StatsHandler())
	}
}
