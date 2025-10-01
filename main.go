package main

import (
	"github.com/SamandarMadaliev/booking-system/database"
	"github.com/SamandarMadaliev/booking-system/routes"
	"github.com/gin-gonic/gin"
)

func main() {
	database.InitDB()
	server := gin.Default()
	routes.RegisterRoutes(server)
	err := server.Run()
	if err != nil {
		return
	}
}
