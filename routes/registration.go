package routes

import (
	"net/http"
	"strconv"

	"github.com/SamandarMadaliev/booking-system/models"
	"github.com/gin-gonic/gin"
)

func registerForEvent(context *gin.Context) {
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid id parameter passed",
		})
		return
	}
	userId := context.GetInt64("userId")
	event, err := models.GetEventById(eventId)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Event with given parameter not found",
		})
		return
	}

	err = event.RegisterUser(userId)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Failed to register for an event",
		})
		return
	}
	context.JSON(http.StatusOK, gin.H{
		"message": "User successfully registered",
	})

}

func cancelRegistration(context *gin.Context) {
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Invalid id parameter passed",
		})
		return
	}
	userId := context.GetInt64("userId")
	event, err := models.GetEventById(eventId)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{
			"message": "Event with given parameter not found",
		})
		return
	}
	err = event.CancelRegistration(userId)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{
			"message": "Internal server error",
		})
		return
	}

	context.JSON(http.StatusOK, gin.H{
		"message": "Registration canceled successfully",
	})
}
