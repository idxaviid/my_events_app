package router

import (
	"net/http"
	"time"

	handler "rest-api-in-gin/internal/adapter/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func New(
	auth *handler.AuthHandler,
	user *handler.UserHandler,
	event *handler.EventHandler,
	mw *handler.Middleware,
) http.Handler {
	g := gin.Default()

	g.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"*"},
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "HEAD", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Length", "Content-Type", "Authorization"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	v1 := g.Group("/api/v1")
	{
		v1.POST("/auth/register", auth.Register)
		v1.POST("/auth/login", auth.Login)

		v1.GET("/events", event.GetAll)
		v1.GET("/events/:id", event.Get)
		v1.GET("/events/:id/attendees", event.GetAttendees)
		v1.GET("/attendees/:id/events", event.GetEventsByAttendee)
	}

	protected := v1.Group("/")
	protected.Use(mw.Auth())
	{
		protected.GET("/users", user.GetAll)

		protected.POST("/events", event.Create)
		protected.PUT("/events/:id", event.Update)
		protected.DELETE("/events/:id", event.Delete)
		protected.POST("/events/:id/attendees/:userId", event.AddAttendee)
		protected.DELETE("/events/:id/attendees/:userId", event.DeleteAttendee)
	}

	g.GET("/swagger/*any", func(c *gin.Context) {
		if c.Request.RequestURI == "/swagger/" {
			c.Redirect(302, "/swagger/index.html")
			return
		}
		ginSwagger.WrapHandler(swaggerFiles.Handler, ginSwagger.URL("http://localhost:8080/swagger/doc.json"))(c)
	})

	return g
}
