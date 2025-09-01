package routes

import (
	"example.com/rest-api/Models"
	"github.com/gin-gonic/gin"
	"net/http"
	"strconv"
)

func GetEvents(context *gin.Context) {
	events, err := Models.GetAllEvents()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": err.Error()})
		return
	}
	context.JSON(http.StatusOK, events)

}
func GetEvent(context *gin.Context) {
	id, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Could not parse request data."})
	}
	var event Models.Event
	event, err = Models.FindById(id)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": err})
	}
	context.JSON(http.StatusOK, event)
}
func AddEvent(context *gin.Context) {
	var event Models.Event
	err := context.ShouldBindJSON(&event)

	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Could not parse request data."})
		return
	}

	var val interface{}
	event.ID = 1
	val, _ = context.Get("userId")
	event.UserID = int(val.(int64))
	err = event.Save()

	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": err})
		return
	}

	context.JSON(http.StatusCreated, gin.H{"message": "Event created!", "event": event})
}
func UpdateEvent(context *gin.Context) {
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Could not parse request data."})
	}
	var event Models.Event
	event, err = Models.FindById(eventId)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": err})
	}
	err = context.ShouldBindJSON(&event)
	err = event.Update()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": err})
	}
	context.JSON(http.StatusOK, gin.H{"message": "Event updated!", "event": event})
}

func DeleteEvent(context *gin.Context) {
	eventId, err := strconv.ParseInt(context.Param("id"), 10, 64)
	if err != nil {
		context.JSON(http.StatusBadRequest, gin.H{"error": "Could not parse request data."})
	}
	var event Models.Event
	event, err = Models.FindById(eventId)
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Event Not Found"})
	}
	err = event.Delete()
	if err != nil {
		context.JSON(http.StatusInternalServerError, gin.H{"message": "Operation Failed"})
	}
	context.JSON(http.StatusOK, gin.H{"message": "Event deleted!", "event": event})
}
