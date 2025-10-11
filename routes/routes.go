package routes

import (
	"github.com/SamandarMadaliev/booking-system/middlewares"
	"github.com/gin-gonic/gin"
)

func RegisterRoutes(server *gin.Engine) {
	// Define a simple GET endpoint
	server.GET("/events", getEvents)
	server.GET("/events/:id", getEvent)
	server.POST("/signup", signup)
	server.POST("/login", login)

	privateRoutes := server.Group("/")
	privateRoutes.Use(middlewares.Authenticate)
	privateRoutes.POST("/events", createEvent)
	privateRoutes.PUT("/events/:id", updateEvent)
	privateRoutes.DELETE("/events/:id", deleteEvent)
	privateRoutes.POST("/events/:id/register", registerForEvent)
	privateRoutes.DELETE("/events/:id/register", cancelRegistration)

}
