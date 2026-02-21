package handlers

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/shivarajchougala/movieapi/internal/services"
)

func SearchMovies(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Query parameter 'q' is required"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	if page < 1 {
		page = 1
	}

	result, err := services.SearchMovies(query, page)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Failed to search movies: " + err.Error()})
		return
	}

	go func() {
		for _, partial := range result.Results {
			p := partial
			movie := services.NormalizeTMDBPartial(&p)
			_, _ = services.CacheMovie(movie)
		}
	}()

	c.JSON(http.StatusOK, gin.H{
		"page":         result.Page,
		"totalPages":   result.TotalPages,
		"totalResults": result.TotalResults,
		"results":      result.Results,
	})
}

func GetMovieDetails(c *gin.Context) {
	tmdbID, err := strconv.Atoi(c.Param("tmdbId"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid TMDB ID"})
		return
	}

	movie, fromCache, err := services.GetOrFetchMovie(tmdbID)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Failed to get movie details: " + err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"movie":     movie,
		"fromCache": fromCache,
	})
}

func GetGenres(c *gin.Context) {
	genres, err := services.GetGenreList()
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"error": "Failed to fetch genres: " + err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"genres": genres})
}
