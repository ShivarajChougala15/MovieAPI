package services

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/shivarajchougala/movieapi/internal/config"
	"github.com/shivarajchougala/movieapi/internal/models"
)

type TMDBSearchResult struct {
	Page         int                `json:"page"`
	Results      []TMDBMoviePartial `json:"results"`
	TotalPages   int                `json:"total_pages"`
	TotalResults int                `json:"total_results"`
}

type TMDBMoviePartial struct {
	ID           int     `json:"id"`
	Title        string  `json:"title"`
	Overview     string  `json:"overview"`
	PosterPath   string  `json:"poster_path"`
	BackdropPath string  `json:"backdrop_path"`
	ReleaseDate  string  `json:"release_date"`
	GenreIDs     []int   `json:"genre_ids"`
	VoteAverage  float64 `json:"vote_average"`
	VoteCount    int     `json:"vote_count"`
	Popularity   float64 `json:"popularity"`
	Language     string  `json:"original_language"`
}

type TMDBMovieDetail struct {
	ID           int            `json:"id"`
	Title        string         `json:"title"`
	Overview     string         `json:"overview"`
	PosterPath   string         `json:"poster_path"`
	BackdropPath string         `json:"backdrop_path"`
	ReleaseDate  string         `json:"release_date"`
	Genres       []models.Genre `json:"genres"`
	VoteAverage  float64        `json:"vote_average"`
	VoteCount    int            `json:"vote_count"`
	Popularity   float64        `json:"popularity"`
	Runtime      int            `json:"runtime"`
	Language     string         `json:"original_language"`
}

type TMDBGenreList struct {
	Genres []models.Genre `json:"genres"`
}

func tmdbGet(path string, params url.Values) (*http.Response, error) {
	baseURL := config.AppConfig.TMDBBaseURL
	params.Set("api_key", config.AppConfig.TMDBAPIKey)
	fullURL := fmt.Sprintf("%s%s?%s", baseURL, path, params.Encode())

	resp, err := http.Get(fullURL)
	if err != nil {
		return nil, fmt.Errorf("TMDB request failed: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("TMDB returned status %d for %s", resp.StatusCode, path)
	}
	return resp, nil
}

func SearchMovies(query string, page int) (*TMDBSearchResult, error) {
	params := url.Values{}
	params.Set("query", query)
	params.Set("page", fmt.Sprintf("%d", page))
	params.Set("include_adult", "false")

	resp, err := tmdbGet("/search/movie", params)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result TMDBSearchResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result, nil
}

func GetMovieDetails(tmdbID int) (*TMDBMovieDetail, error) {
	params := url.Values{}
	resp, err := tmdbGet(fmt.Sprintf("/movie/%d", tmdbID), params)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var detail TMDBMovieDetail
	if err := json.NewDecoder(resp.Body).Decode(&detail); err != nil {
		return nil, err
	}
	return &detail, nil
}

func GetMoviesByGenres(genreIDs []int, page int) (*TMDBSearchResult, error) {
	genreStr := ""
	for i, id := range genreIDs {
		if i > 0 {
			genreStr += ","
		}
		genreStr += fmt.Sprintf("%d", id)
	}

	params := url.Values{}
	params.Set("with_genres", genreStr)
	params.Set("sort_by", "vote_average.desc")
	params.Set("vote_count.gte", "100")
	params.Set("page", fmt.Sprintf("%d", page))

	resp, err := tmdbGet("/discover/movie", params)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var result TMDBSearchResult
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	return &result, nil
}

func GetGenreList() ([]models.Genre, error) {
	resp, err := tmdbGet("/genre/movie/list", url.Values{})
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	var gl TMDBGenreList
	if err := json.NewDecoder(resp.Body).Decode(&gl); err != nil {
		return nil, err
	}
	return gl.Genres, nil
}
