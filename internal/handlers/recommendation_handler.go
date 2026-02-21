package handlers

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shivarajchougala/movieapi/internal/services"
	"go.mongodb.org/mongo-driver/v2/bson"
)

func GetRecommendations(c *gin.Context) {
	userID, err := getUserObjectID(c)
	if err != nil {
		return
	}

	movies, err := services.GetRecommendations(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate recommendations: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"recommendations": movies,
		"count":           len(movies),
	})
}

func getUserObjectID(c *gin.Context) (bson.ObjectID, error) {
	userIDStr := c.GetString("userID")
	id, err := parseObjectID(userIDStr)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid user session"})
	}
	return id, err
}

func parseObjectID(hex string) (bson.ObjectID, error) {
	return bson.ObjectIDFromHex(hex)
}
