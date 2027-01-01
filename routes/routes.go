package routes

import (
	"example.com/rest-api/middleware"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	server.GET("/events", getEvents)
	server.GET("/events/:id", getEvent)

	aunthenticated := server.Group("/")
	aunthenticated.Use(middleware.Authenticate)
	aunthenticated.POST("/events", createEvent)
	aunthenticated.PUT("/events/:id", updateEvent)
	aunthenticated.DELETE("/events/:id", deleteEvent)
	aunthenticated.POST("/events/:id/register", RegisterForEvent)
	aunthenticated.DELETE("/events/:id/register", CancelRegistration)

	server.POST("/signup", signup)
	server.POST("/login", login)
}
