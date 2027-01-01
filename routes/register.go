package routes

import (
	"net/http"
	"strconv"

	"example.com/rest-api/db"
	"example.com/rest-api/models"
	"github.com/gin-gonic/gin"
)

type Registration struct {
	ID      int64 `json:"id"`
	EventID int64 `json:"eventId"`
	UserID  int64 `json:"userId"`
}

func (r Registration) Delete() error {
	stmt, err := db.DB.Prepare("DELETE FROM registrations WHERE event_id = ? AND user_id = ?")
	if err != nil {
		return err
	}
	defer stmt.Close()

	_, err = stmt.Exec(r.EventID, r.UserID)
	return err
}

func (r *Registration) Save() error {
	stmt, err := db.DB.Prepare("INSERT INTO registrations(event_id, user_id) VALUES (?, ?)")
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(r.EventID, r.UserID)
	if err != nil {
		return err
	}

	r.ID, err = result.LastInsertId()
	return err
}

func RegisterForEvent(c *gin.Context) {
	userId := c.GetInt64("userId")
	eventID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	event, err := models.GetEventByID(eventID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	registration := Registration{
		EventID: event.Id,
		UserID:  userId,
	}

	err = registration.Save()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, registration)
}

func CancelRegistration(c *gin.Context) {
	userId := c.GetInt64("userId")
	eventID, err := strconv.ParseInt(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	registration := Registration{
		EventID: eventID,
		UserID:  userId,
	}

	err = registration.Delete()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Registration cancelled successfully"})
}
