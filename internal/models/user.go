package models

import (
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
)

type User struct {
	ID              bson.ObjectID `bson:"_id,omitempty" json:"id"`
	Username        string        `bson:"username"      json:"username"`
	Email           string        `bson:"email"         json:"email"`
	Password        string        `bson:"password"      json:"-"`
	PreferredGenres []string      `bson:"preferredGenres" json:"preferredGenres"`
	CreatedAt       time.Time     `bson:"createdAt"     json:"createdAt"`
}

type UserResponse struct {
	ID              bson.ObjectID `json:"id"`
	Username        string        `json:"username"`
	Email           string        `json:"email"`
	PreferredGenres []string      `json:"preferredGenres"`
	CreatedAt       time.Time     `json:"createdAt"`
}

func (u *User) ToResponse() UserResponse {
	return UserResponse{
		ID:              u.ID,
		Username:        u.Username,
		Email:           u.Email,
		PreferredGenres: u.PreferredGenres,
		CreatedAt:       u.CreatedAt,
	}
}
