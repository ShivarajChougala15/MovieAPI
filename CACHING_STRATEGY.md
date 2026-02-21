# Caching Strategy

## Overview

This API uses **MongoDB as a cache store** for movie data fetched from TMDB, following the **cache-aside (lazy loading)** pattern. No separate caching layer (Redis, Memcached) is required — MongoDB's native TTL index provides automatic expiration.

---

## Pattern: Cache-Aside

```
Request for movie data
        │
        ▼
┌───────────────────┐
│  Check MongoDB    │  ← "movies" collection
│  (tmdbId lookup)  │
└───────────────────┘
     Hit │    Miss │
         │         ▼
         │   ┌─────────────────┐
         │   │  Fetch from TMDB │
         │   └─────────────────┘
         │         │
         │         ▼
         │   ┌─────────────────┐
         │   │ Upsert into DB  │  ← sets cachedAt = now()
         │   └─────────────────┘
         │         │
         └────┬────┘
              ▼
        Return movie data
```

**Implementation:** `internal/services/cache_service.go` — `GetOrFetchMovie()`

---

## TTL-Based Expiration

A **TTL index** on the `cachedAt` field in the `movies` collection automatically deletes stale documents:

```go
// internal/database/mongodb.go
moviesCol.Indexes().CreateOne(ctx, mongo.IndexModel{
    Keys:    bson.D{{Key: "cachedAt", Value: 1}},
    Options: options.Index().SetExpireAfterSeconds(ttlSeconds),
})
```

- Default TTL: **24 hours** (configurable via `CACHE_TTL_HOURS` in `.env`)
- MongoDB's background task checks every **60 seconds** for expired documents
- On cache expiration, the next request transparently re-fetches from TMDB and re-caches

**TTL clock reset:** Every cache write (upsert) resets `cachedAt = time.Now()`, restarting the expiry window.

---

## What Gets Cached

| Trigger | What is cached |
|---|---|
| `GET /api/movies/:tmdbId` | Full movie detail (with genres, runtime, etc.) |
| `GET /api/movies/search` | Partial movie data (background goroutine) |
| `POST /api/watchlist` | Full movie detail fetched to validate tmdbId |
| `POST /api/ratings` | Full movie detail fetched to validate tmdbId |
| `GET /api/recommendations` | Partial movie data from TMDB discover |

---

## Cache Hit vs Miss

The `/api/movies/:tmdbId` endpoint exposes a `fromCache` field in the response:

```json
// Cache hit (fast — served from MongoDB)
{ "fromCache": true, "movie": { ... } }

// Cache miss (slower — fetched from TMDB, then stored)
{ "fromCache": false, "movie": { ... } }
```

---

## Search Result Caching

Search results (`/api/movies/search`) are cached **asynchronously** in a background goroutine so the search response is returned immediately without waiting for cache writes:

```go
// movie_handler.go
go func() {
    for _, partial := range result.Results {
        movie := services.NormalizeTMDBPartial(&partial)
        services.CacheMovie(movie)
    }
}()
```

Note: Search results are cached as **partial** entries (no runtime, full genre names, etc.). Full details are populated on the next `GET /api/movies/:tmdbId` call.

---

## Why MongoDB (Not Redis)?

| Concern | Choice | Reason |
|---|---|---|
| Persistence | ✅ MongoDB | Movie data survives restarts |
| Query flexibility | ✅ MongoDB | Filter by genre, sort by rating, etc. |
| No extra infra | ✅ MongoDB | Same DB used for all app data |
| Auto-expiry | ✅ TTL index | Native, no manual cleanup needed |
| Sub-millisecond reads | ❌ Redis advantage | Acceptable tradeoff for simpler ops |

For a high-traffic production system, Redis could be layered on top of MongoDB for hot movie data (e.g., top 100 most-searched movies). At the current scale, MongoDB provides an excellent simple caching solution.

---

## Configuration

| Variable | Default | Description |
|---|---|---|
| `CACHE_TTL_HOURS` | `24` | Hours before cached movie data expires |
| `MONGO_URI` | `mongodb://localhost:27017/movieapi` | MongoDB connection string |

Change `CACHE_TTL_HOURS` to control the freshness vs. TMDB API call tradeoff.
