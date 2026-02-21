package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type WatchlistItem struct {
	ID        bson.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID    bson.ObjectID `bson:"userId"        json:"userId"`
	MovieID   bson.ObjectID `bson:"movieId"       json:"movieId"`
	TmdbID    int           `bson:"tmdbId"        json:"tmdbId"`
	Status    string        `bson:"status"        json:"status"`
	CreatedAt time.Time     `bson:"createdAt"     json:"createdAt"`
	UpdatedAt time.Time     `bson:"updatedAt"     json:"updatedAt"`
	Movie     *Movie        `bson:"-"             json:"movie,omitempty"`
}
