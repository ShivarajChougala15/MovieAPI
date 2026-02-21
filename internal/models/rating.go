package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type Rating struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID    bson.ObjectID `bson:"userId"        json:"userId"`
	MovieID   bson.ObjectID `bson:"movieId"       json:"movieId"`
	TmdbID    int           `bson:"tmdbId"        json:"tmdbId"`
	Score     int           `bson:"score"         json:"score"`
	Review    string        `bson:"review"        json:"review"`
	CreatedAt time.Time     `bson:"createdAt"     json:"createdAt"`
	UpdatedAt time.Time     `bson:"updatedAt"     json:"updatedAt"`
	Movie     *Movie        `bson:"-"             json:"movie,omitempty"`
}
