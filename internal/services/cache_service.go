package services

import (
	"context"
	"fmt"
	"time"

	"github.com/shivarajchougala/movieapi/internal/database"
	"github.com/shivarajchougala/movieapi/internal/models"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func NormalizeTMDBDetail(d *TMDBMovieDetail) *models.Movie {
	return &models.Movie{
		TmdbID:       d.ID,
		Title:        d.Title,
		Overview:     d.Overview,
		PosterPath:   d.PosterPath,
		BackdropPath: d.BackdropPath,
		ReleaseDate:  d.ReleaseDate,
		Genres:       d.Genres,
		VoteAverage:  d.VoteAverage,
		VoteCount:    d.VoteCount,
		Popularity:   d.Popularity,
		Runtime:      d.Runtime,
		Language:     d.Language,
		CachedAt:     time.Now(),
	}
}

func NormalizeTMDBPartial(p *TMDBMoviePartial) *models.Movie {
	return &models.Movie{
		TmdbID:       p.ID,
		Title:        p.Title,
		Overview:     p.Overview,
		PosterPath:   p.PosterPath,
		BackdropPath: p.BackdropPath,
		ReleaseDate:  p.ReleaseDate,
		Genres:       []models.Genre{},
		VoteAverage:  p.VoteAverage,
		VoteCount:    p.VoteCount,
		Popularity:   p.Popularity,
		Language:     p.Language,
		CachedAt:     time.Now(),
	}
}

func GetCachedMovie(tmdbID int) (*models.Movie, error) {
	col := database.GetCollection("movies")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var movie models.Movie
	err := col.FindOne(ctx, bson.M{"tmdbId": tmdbID}).Decode(&movie)
	if err != nil {
		return nil, nil
	}
	return &movie, nil
}

func CacheMovie(movie *models.Movie) (*models.Movie, error) {
	col := database.GetCollection("movies")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	movie.CachedAt = time.Now()
	filter := bson.M{"tmdbId": movie.TmdbID}
	update := bson.M{"$set": movie}
	opts := options.FindOneAndUpdate().
		SetUpsert(true).
		SetReturnDocument(options.After)

	var result models.Movie
	err := col.FindOneAndUpdate(ctx, filter, update, opts).Decode(&result)
	if err != nil {
		return nil, fmt.Errorf("failed to cache movie: %w", err)
	}
	return &result, nil
}

func GetOrFetchMovie(tmdbID int) (*models.Movie, bool, error) {
	cached, err := GetCachedMovie(tmdbID)
	if err != nil {
		return nil, false, err
	}
	if cached != nil {
		return cached, true, nil
	}

	detail, err := GetMovieDetails(tmdbID)
	if err != nil {
		return nil, false, err
	}

	movie := NormalizeTMDBDetail(detail)
	saved, err := CacheMovie(movie)
	if err != nil {
		return nil, false, err
	}
	return saved, false, nil
}
