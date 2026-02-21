package router

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/shivarajchougala/movieapi/internal/handlers"
	"github.com/shivarajchougala/movieapi/internal/middleware"
)

func Setup() *gin.Engine {
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok", "service": "Movie Watchlist API"})
	})

	api := r.Group("/api")

	auth := api.Group("/auth")
	{
		auth.POST("/register", handlers.Register)
		auth.POST("/login", handlers.Login)
		auth.GET("/me", middleware.AuthMiddleware(), handlers.GetMe)
	}

	movies := api.Group("/movies", middleware.AuthMiddleware())
	{
		movies.GET("/search", handlers.SearchMovies)
		movies.GET("/genres", handlers.GetGenres)
		movies.GET("/:tmdbId", handlers.GetMovieDetails)
	}

	watchlist := api.Group("/watchlist", middleware.AuthMiddleware())
	{
		watchlist.GET("", handlers.GetWatchlist)
		watchlist.POST("", handlers.AddToWatchlist)
		watchlist.PATCH("/:id", handlers.UpdateWatchlistItem)
		watchlist.DELETE("/:id", handlers.RemoveFromWatchlist)
	}

	ratings := api.Group("/ratings", middleware.AuthMiddleware())
	{
		ratings.GET("", handlers.GetRatings)
		ratings.POST("", handlers.CreateRating)
		ratings.PUT("/:id", handlers.UpdateRating)
		ratings.DELETE("/:id", handlers.DeleteRating)
	}

	api.GET("/recommendations", middleware.AuthMiddleware(), handlers.GetRecommendations)

	return r
}
