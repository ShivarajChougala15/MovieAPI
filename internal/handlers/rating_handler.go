package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/shivarajchougala/movieapi/internal/database"
	"github.com/shivarajchougala/movieapi/internal/models"
	"github.com/shivarajchougala/movieapi/internal/services"
	"go.mongodb.org/mongo-driver/v2/bson"
)

type createRatingRequest struct {
	TmdbID int    `json:"tmdbId"  binding:"required"`
	Score  int    `json:"score"   binding:"required,min=1,max=10"`
	Review string `json:"review"`
}

type updateRatingRequest struct {
	Score  int    `json:"score"  binding:"required,min=1,max=10"`
	Review string `json:"review"`
}

func GetRatings(c *gin.Context) {
	userID, err := getUserObjectID(c)
	if err != nil {
		return
	}

	col := database.GetCollection("ratings")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := col.Find(ctx, bson.M{"userId": userID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch ratings"})
		return
	}
	defer cursor.Close(ctx)

	var ratings []models.Rating
	if err := cursor.All(ctx, &ratings); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode ratings"})
		return
	}

	for i, r := range ratings {
		movie, _ := services.GetCachedMovie(r.TmdbID)
		ratings[i].Movie = movie
	}

	c.JSON(http.StatusOK, gin.H{"ratings": ratings, "count": len(ratings)})
}

func CreateRating(c *gin.Context) {
	userID, err := getUserObjectID(c)
	if err != nil {
		return
	}

	var req createRatingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	movie, _, err := services.GetOrFetchMovie(req.TmdbID)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Failed to find movie: " + err.Error()})
		return
	}

	col := database.GetCollection("ratings")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	count, _ := col.CountDocuments(ctx, bson.M{"userId": userID, "tmdbId": req.TmdbID})
	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "You have already rated this movie. Use PUT to update."})
		return
	}

	rating := models.Rating{
		UserID:    userID,
		MovieID:   movie.ID,
		TmdbID:    req.TmdbID,
		Score:     req.Score,
		Review:    req.Review,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	result, err := col.InsertOne(ctx, rating)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save rating"})
		return
	}

	rating.ID = result.InsertedID.(bson.ObjectID)
	rating.Movie = movie

	go services.UpdateUserPreferredGenres(userID)

	c.JSON(http.StatusCreated, gin.H{"message": "Rating saved", "rating": rating})
}

func UpdateRating(c *gin.Context) {
	userID, err := getUserObjectID(c)
	if err != nil {
		return
	}

	ratingID, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid rating ID"})
		return
	}

	var req updateRatingRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	col := database.GetCollection("ratings")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"_id": ratingID, "userId": userID}
	update := bson.M{
		"$set": bson.M{
			"score":     req.Score,
			"review":    req.Review,
			"updatedAt": time.Now(),
		},
	}

	result, err := col.UpdateOne(ctx, filter, update)
	if err != nil || result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Rating not found"})
		return
	}

	go services.UpdateUserPreferredGenres(userID)

	c.JSON(http.StatusOK, gin.H{"message": "Rating updated"})
}

func DeleteRating(c *gin.Context) {
	userID, err := getUserObjectID(c)
	if err != nil {
		return
	}

	ratingID, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid rating ID"})
		return
	}

	col := database.GetCollection("ratings")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := col.DeleteOne(ctx, bson.M{"_id": ratingID, "userId": userID})
	if err != nil || result.DeletedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Rating not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Rating deleted"})
}
