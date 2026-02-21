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

type addWatchlistRequest struct {
	TmdbID int `json:"tmdbId" binding:"required"`
}

type updateWatchlistRequest struct {
	Status string `json:"status" binding:"required,oneof=to_watch watched"`
}

func GetWatchlist(c *gin.Context) {
	userID, err := getUserObjectID(c)
	if err != nil {
		return
	}

	col := database.GetCollection("watchlist")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := col.Find(ctx, bson.M{"userId": userID})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to fetch watchlist"})
		return
	}
	defer cursor.Close(ctx)

	var items []models.WatchlistItem
	if err := cursor.All(ctx, &items); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to decode watchlist"})
		return
	}

	for i, item := range items {
		movie, _ := services.GetCachedMovie(item.TmdbID)
		items[i].Movie = movie
	}

	c.JSON(http.StatusOK, gin.H{"watchlist": items, "count": len(items)})
}

func AddToWatchlist(c *gin.Context) {
	userID, err := getUserObjectID(c)
	if err != nil {
		return
	}

	var req addWatchlistRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	movie, _, err := services.GetOrFetchMovie(req.TmdbID)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Failed to find movie: " + err.Error()})
		return
	}

	col := database.GetCollection("watchlist")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	count, _ := col.CountDocuments(ctx, bson.M{"userId": userID, "tmdbId": req.TmdbID})
	if count > 0 {
		c.JSON(http.StatusConflict, gin.H{"error": "Movie already in watchlist"})
		return
	}

	item := models.WatchlistItem{
		UserID:    userID,
		MovieID:   movie.ID,
		TmdbID:    req.TmdbID,
		Status:    "to_watch",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	result, err := col.InsertOne(ctx, item)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to add to watchlist"})
		return
	}

	item.ID = result.InsertedID.(bson.ObjectID)
	item.Movie = movie
	c.JSON(http.StatusCreated, gin.H{"message": "Movie added to watchlist", "item": item})
}

func UpdateWatchlistItem(c *gin.Context) {
	userID, err := getUserObjectID(c)
	if err != nil {
		return
	}

	itemID, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid watchlist item ID"})
		return
	}

	var req updateWatchlistRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	col := database.GetCollection("watchlist")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	filter := bson.M{"_id": itemID, "userId": userID}
	update := bson.M{"$set": bson.M{"status": req.Status, "updatedAt": time.Now()}}

	result, err := col.UpdateOne(ctx, filter, update)
	if err != nil || result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Watchlist item not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Watchlist item updated", "status": req.Status})
}

func RemoveFromWatchlist(c *gin.Context) {
	userID, err := getUserObjectID(c)
	if err != nil {
		return
	}

	itemID, err := bson.ObjectIDFromHex(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid watchlist item ID"})
		return
	}

	col := database.GetCollection("watchlist")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := col.DeleteOne(ctx, bson.M{"_id": itemID, "userId": userID})
	if err != nil || result.DeletedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Watchlist item not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Movie removed from watchlist"})
}
