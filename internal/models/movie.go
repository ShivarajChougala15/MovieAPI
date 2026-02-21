package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Genre struct {
	ID   int    `bson:"id"   json:"id"`
	Name string `bson:"name" json:"name"`
}

type Movie struct {
	ID           bson.ObjectID `bson:"_id,omitempty" json:"id"`
	TmdbID       int           `bson:"tmdbId"        json:"tmdbId"`
	Title        string        `bson:"title"         json:"title"`
	Overview     string        `bson:"overview"      json:"overview"`
	PosterPath   string        `bson:"posterPath"    json:"posterPath"`
	BackdropPath string        `bson:"backdropPath"  json:"backdropPath"`
	ReleaseDate  string        `bson:"releaseDate"   json:"releaseDate"`
	Genres       []Genre       `bson:"genres"        json:"genres"`
	VoteAverage  float64       `bson:"voteAverage"   json:"voteAverage"`
	VoteCount    int           `bson:"voteCount"     json:"voteCount"`
	Popularity   float64       `bson:"popularity"    json:"popularity"`
	Runtime      int           `bson:"runtime"       json:"runtime"`
	Language     string        `bson:"language"      json:"language"`
	CachedAt     time.Time     `bson:"cachedAt"      json:"cachedAt"`
}
