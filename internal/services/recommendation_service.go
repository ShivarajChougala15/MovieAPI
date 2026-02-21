package services

import (
	"context"
	"sort"
	"time"

	"github.com/shivarajchougala/movieapi/internal/database"
	"github.com/shivarajchougala/movieapi/internal/models"
	"go.mongodb.org/mongo-driver/v2/bson"
)

const likedScoreThreshold = 6

type genreScore struct {
	ID    int
	Name  string
	Score int
}

func GetRecommendations(userID bson.ObjectID) ([]*models.Movie, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	ratingsCol := database.GetCollection("ratings")
	cursor, err := ratingsCol.Find(ctx, bson.M{
		"userId": userID,
		"score":  bson.M{"$gte": likedScoreThreshold},
	})
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	var likedRatings []models.Rating
	if err := cursor.All(ctx, &likedRatings); err != nil {
		return nil, err
	}

	genreFreq := map[int]*genreScore{}
	for _, r := range likedRatings {
		cached, _ := GetCachedMovie(r.TmdbID)
		if cached == nil {
			continue
		}
		for _, g := range cached.Genres {
			if existing, ok := genreFreq[g.ID]; ok {
				existing.Score += r.Score
			} else {
				genreFreq[g.ID] = &genreScore{ID: g.ID, Name: g.Name, Score: r.Score}
			}
		}
	}

	var sortedGenres []genreScore
	for _, gs := range genreFreq {
		sortedGenres = append(sortedGenres, *gs)
	}
	sort.Slice(sortedGenres, func(i, j int) bool {
		return sortedGenres[i].Score > sortedGenres[j].Score
	})

	var topGenreIDs []int
	for i, g := range sortedGenres {
		if i >= 3 {
			break
		}
		topGenreIDs = append(topGenreIDs, g.ID)
	}

	if len(topGenreIDs) == 0 {
		usersCol := database.GetCollection("users")
		var user models.User
		if err := usersCol.FindOne(ctx, bson.M{"_id": userID}).Decode(&user); err == nil {
			if len(user.PreferredGenres) > 0 {
				allGenres, err := GetGenreList()
				if err == nil {
					genreMap := map[string]int{}
					for _, g := range allGenres {
						genreMap[g.Name] = g.ID
					}
					for _, name := range user.PreferredGenres {
						if id, ok := genreMap[name]; ok {
							topGenreIDs = append(topGenreIDs, id)
							if len(topGenreIDs) >= 3 {
								break
							}
						}
					}
				}
			}
		}
	}

	if len(topGenreIDs) == 0 {
		topGenreIDs = []int{28, 12, 35}
	}

	watchlistCol := database.GetCollection("watchlist")
	wCursor, err := watchlistCol.Find(ctx, bson.M{"userId": userID})
	if err != nil {
		return nil, err
	}
	defer wCursor.Close(ctx)

	var watchlistItems []models.WatchlistItem
	_ = wCursor.All(ctx, &watchlistItems)

	watchlistedIDs := map[int]bool{}
	for _, w := range watchlistItems {
		watchlistedIDs[w.TmdbID] = true
	}

	tmdbResult, err := GetMoviesByGenres(topGenreIDs, 1)
	if err != nil {
		return nil, err
	}

	var recommendations []*models.Movie
	for _, partial := range tmdbResult.Results {
		if watchlistedIDs[partial.ID] {
			continue
		}
		movie := NormalizeTMDBPartial(&partial)
		saved, err := CacheMovie(movie)
		if err == nil {
			recommendations = append(recommendations, saved)
		}
		if len(recommendations) >= 20 {
			break
		}
	}

	return recommendations, nil
}

func UpdateUserPreferredGenres(userID bson.ObjectID) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	ratingsCol := database.GetCollection("ratings")
	cursor, err := ratingsCol.Find(ctx, bson.M{
		"userId": userID,
		"score":  bson.M{"$gte": likedScoreThreshold},
	})
	if err != nil {
		return
	}
	defer cursor.Close(ctx)

	var ratings []models.Rating
	_ = cursor.All(ctx, &ratings)

	genreFreq := map[string]int{}
	for _, r := range ratings {
		cached, _ := GetCachedMovie(r.TmdbID)
		if cached == nil {
			continue
		}
		for _, g := range cached.Genres {
			genreFreq[g.Name]++
		}
	}

	type nameScore struct {
		Name  string
		Score int
	}
	var sorted []nameScore
	for name, score := range genreFreq {
		sorted = append(sorted, nameScore{name, score})
	}
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Score > sorted[j].Score })

	top := []string{}
	for i, ns := range sorted {
		if i >= 5 {
			break
		}
		top = append(top, ns.Name)
	}

	usersCol := database.GetCollection("users")
	_, _ = usersCol.UpdateOne(ctx,
		bson.M{"_id": userID},
		bson.M{"$set": bson.M{"preferredGenres": top}},
	)
}
