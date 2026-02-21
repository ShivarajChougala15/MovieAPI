package database

import (
	"context"
	"log"
	"time"

	"github.com/shivarajchougala/movieapi/internal/config"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var Client *mongo.Client
var DB *mongo.Database

func Connect() {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(options.Client().ApplyURI(config.AppConfig.MongoURI))
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}

	if err := client.Ping(ctx, nil); err != nil {
		log.Fatalf("Failed to ping MongoDB: %v", err)
	}

	Client = client
	DB = client.Database(config.AppConfig.DBName)
	log.Printf("MongoDB connected: %s", config.AppConfig.DBName)

	createIndexes()
}

func Disconnect() {
	if err := Client.Disconnect(context.Background()); err != nil {
		log.Printf("Error disconnecting MongoDB: %v", err)
	}
}

func GetCollection(name string) *mongo.Collection {
	return DB.Collection(name)
}

func createIndexes() {
	ctx := context.Background()

	ttlSeconds := int32(config.AppConfig.CacheTTLHours * 3600)
	moviesCol := GetCollection("movies")
	_, err := moviesCol.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "cachedAt", Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(ttlSeconds).SetName("idx_movies_ttl"),
	})
	if err != nil {
		log.Printf("Warning: could not create movies TTL index: %v", err)
	}

	_, err = moviesCol.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "tmdbId", Value: 1}},
		Options: options.Index().SetUnique(true).SetName("idx_movies_tmdbId"),
	})
	if err != nil {
		log.Printf("Warning: could not create movies tmdbId index: %v", err)
	}

	usersCol := GetCollection("users")
	_, err = usersCol.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "email", Value: 1}},
		Options: options.Index().SetUnique(true).SetName("idx_users_email"),
	})
	if err != nil {
		log.Printf("Warning: could not create users email index: %v", err)
	}
	_, err = usersCol.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "username", Value: 1}},
		Options: options.Index().SetUnique(true).SetName("idx_users_username"),
	})
	if err != nil {
		log.Printf("Warning: could not create users username index: %v", err)
	}

	watchlistCol := GetCollection("watchlist")
	_, err = watchlistCol.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "userId", Value: 1}, {Key: "tmdbId", Value: 1}},
		Options: options.Index().SetUnique(true).SetName("idx_watchlist_user_movie"),
	})
	if err != nil {
		log.Printf("Warning: could not create watchlist unique index: %v", err)
	}

	ratingsCol := GetCollection("ratings")
	_, err = ratingsCol.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "userId", Value: 1}, {Key: "tmdbId", Value: 1}},
		Options: options.Index().SetUnique(true).SetName("idx_ratings_user_movie"),
	})
	if err != nil {
		log.Printf("Warning: could not create ratings unique index: %v", err)
	}

	log.Println("MongoDB indexes created/verified successfully")
}
