# 🎬 Movie Watchlist & Recommendation API

A REST API built in **Go** that integrates with [TMDB](https://www.themoviedb.org/) to help users manage watchlists, rate movies, and get personalized recommendations.

---

## Tech Stack

| | |
|---|---|
| Language | Go 1.21+ |
| HTTP Framework | Gin |
| Database | MongoDB |
| Auth | JWT + bcrypt |
| External API | TMDB |
| Caching | MongoDB TTL index |

---

## Setup

### Prerequisites
- Go ≥ 1.21
- MongoDB running locally or MongoDB Atlas URI
- TMDB API key (free at [themoviedb.org](https://www.themoviedb.org/settings/api))

### 1. Clone & install
```bash
git clone https://github.com/shivarajchougala/movieapi
cd MovieAPI
go mod download
```

### 2. Configure environment
```bash
cp .env.example .env
```
Edit `.env`:
```
PORT=3000
MONGO_URI=mongodb://localhost:27017/movieapi
JWT_SECRET=your_secret_key
TMDB_API_KEY=your_tmdb_api_key_here
CACHE_TTL_HOURS=24
```

### 3. Run the server
```bash
go run cmd/server/main.go
```
Or build a binary:
```bash
go build -o movieapi ./cmd/server
./movieapi
```

Server starts at: `http://localhost:3000`

---

## API Endpoints

### Authentication

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| POST | `/api/auth/register` | ❌ | Register a user |
| POST | `/api/auth/login` | ❌ | Login, returns JWT |
| GET | `/api/auth/me` | ✅ | Get current user |

#### Register
```bash
curl -X POST http://localhost:3000/api/auth/register \
  -H "Content-Type: application/json" \
  -d '{"username":"alice","email":"alice@example.com","password":"secret123"}'
```

**Response:**
```json
{ "message": "User registered successfully", "userId": "..." }
```

#### Login
```bash
curl -X POST http://localhost:3000/api/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"alice@example.com","password":"secret123"}'
```

**Response:**
```json
{
  "token": "eyJ...",
  "expiresAt": "2026-02-28T12:00:00Z",
  "user": { "id": "...", "username": "alice", "email": "alice@example.com" }
}
```

> All protected endpoints require: `Authorization: Bearer <token>`

---

### Movies

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| GET | `/api/movies/search?q=&page=` | ✅ | Search movies |
| GET | `/api/movies/genres` | ✅ | List all genres |
| GET | `/api/movies/:tmdbId` | ✅ | Movie details (cached) |

#### Search movies
```bash
curl "http://localhost:3000/api/movies/search?q=inception&page=1" \
  -H "Authorization: Bearer <token>"
```

#### Get movie details
```bash
curl http://localhost:3000/api/movies/27205 \
  -H "Authorization: Bearer <token>"
```

**Response:**
```json
{
  "fromCache": true,
  "movie": {
    "tmdbId": 27205,
    "title": "Inception",
    "overview": "...",
    "voteAverage": 8.3,
    "genres": [{"id": 28, "name": "Action"}],
    "cachedAt": "2026-02-21T12:00:00Z"
  }
}
```

---

### Watchlist

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| GET | `/api/watchlist` | ✅ | Get user's watchlist |
| POST | `/api/watchlist` | ✅ | Add movie |
| PATCH | `/api/watchlist/:id` | ✅ | Update status |
| DELETE | `/api/watchlist/:id` | ✅ | Remove movie |

#### Add to watchlist
```bash
curl -X POST http://localhost:3000/api/watchlist \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"tmdbId": 27205}'
```

#### Update status (`to_watch` → `watched`)
```bash
curl -X PATCH http://localhost:3000/api/watchlist/<item-id> \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"status": "watched"}'
```

---

### Ratings

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| GET | `/api/ratings` | ✅ | Get user's ratings |
| POST | `/api/ratings` | ✅ | Rate a movie (1–10) |
| PUT | `/api/ratings/:id` | ✅ | Update a rating |
| DELETE | `/api/ratings/:id` | ✅ | Delete a rating |

#### Rate a movie
```bash
curl -X POST http://localhost:3000/api/ratings \
  -H "Authorization: Bearer <token>" \
  -H "Content-Type: application/json" \
  -d '{"tmdbId": 27205, "score": 9, "review": "Masterpiece!"}'
```

---

### Recommendations

| Method | Endpoint | Auth | Description |
|---|---|---|---|
| GET | `/api/recommendations` | ✅ | Personalized movie recommendations |

```bash
curl http://localhost:3000/api/recommendations \
  -H "Authorization: Bearer <token>"
```

**Response:**
```json
{
  "count": 20,
  "recommendations": [
    { "tmdbId": 550, "title": "Fight Club", "voteAverage": 8.4, ... },
    ...
  ]
}
```

---

## Error Responses

All errors follow a consistent format:
```json
{ "error": "Descriptive error message" }
```

| Status | Meaning |
|---|---|
| 400 | Bad request / validation error |
| 401 | Missing or invalid JWT |
| 404 | Resource not found |
| 409 | Conflict (duplicate) |
| 502 | External TMDB API error |

---

## Health Check

```bash
curl http://localhost:3000/health
# {"status":"ok","service":"Movie Watchlist API"}
```

---

## Database Collections

| Collection | Description |
|---|---|
| `users` | User accounts & genre preferences |
| `movies` | Cached movie data from TMDB (TTL-indexed) |
| `watchlist` | User watchlist items with status |
| `ratings` | User movie ratings and reviews |
