# FrameLog

**Discover your next movie. Share your opinion. Save what comes next.**

FrameLog is a full-stack movie discovery and review platform built with Vue, TypeScript, Go, and PostgreSQL. Browse the TMDB catalog, explore movie details and trailers, write reviews, and keep a personal watchlist.

I built FrameLog as a personal project to develop my skills in frontend development, backend APIs, authentication, database design, and containerized deployment.

**[Explore FrameLog →](https://framelog-2j6j.onrender.com/)**

The application interface is in Spanish. Source code and technical documentation are in English.

## Features

### Movie discovery

- Browse a paginated movie catalog powered by TMDB.
- Search for movies by title.
- Filter the catalog by genre.
- Sort by popularity, rating, or recent releases.
- Explore movie details, including synopsis, genres, runtime, and TMDB rating.
- Watch trailers when available.
- Check streaming, rental, and purchase options through TMDB provider data.

### Accounts and personal collections

- Register, sign in, and sign out.
- Recover an account through an email password reset.
- Write, edit, and delete your own movie reviews.
- Rate movies using a five-star interface.
- Read reviews from other FrameLog users.
- Add movies to a personal watchlist and remove them later.

### Interface

- Responsive layouts for desktop and mobile.
- Cinema-inspired dark theme.
- Featured movies and curated catalog sections.
- Loading, empty, and error states.

## Technology stack

| Area | Technologies |
| --- | --- |
| Frontend | Vue 3, TypeScript, Vue Router |
| Build tooling | Vite |
| Backend | Go, standard-library `net/http` |
| Database | PostgreSQL, pgx |
| Authentication | Cookie-based sessions, Argon2id password hashing |
| Movie data | TMDB API |
| Password recovery | Brevo transactional email API |
| Containers | Docker, Docker Compose |
| Web server | Caddy for the Compose deployment |
| Hosting | Render |
| Test tooling | Vitest, Playwright, Go testing |

## How it works

The Vue frontend communicates with the Go API through `/api/v1`.

The backend retrieves movie information from TMDB and stores application data in PostgreSQL. User accounts, sessions, reviews, password reset tokens, and watchlist entries are managed separately from TMDB movie data.

The TMDB access token remains on the server.

During local development, Vite proxies `/api` requests to the Go backend. The repository also provides two container workflows:

- **Docker Compose:** Caddy serves the frontend and forwards API requests to a separate Go container.
- **Render:** a multi-stage Docker build packages the frontend and backend into one image, with Go serving both the API and the compiled frontend.

## Project structure

| Path | Purpose |
| --- | --- |
| `frontend/src/views/` | Catalog, movie details, and watchlist pages |
| `frontend/src/components/` | Account forms, reviews, trailers, providers, and reusable UI |
| `frontend/src/services/` | Frontend API clients |
| `backend/cmd/api/` | Application entry point and route registration |
| `backend/internal/auth/` | Registration, sessions, and password recovery |
| `backend/internal/catalog/` | Movie catalog HTTP handlers |
| `backend/internal/tmdb/` | TMDB API integration |
| `backend/internal/reviews/` | Movie review operations |
| `backend/internal/watchlist/` | Personal watchlist operations |
| `backend/internal/database/` | PostgreSQL connection pool |
| `backend/internal/webui/` | Compiled frontend serving |
| `backend/migrations/` | Database schema migrations |
| `compose.yaml` | Local container deployment |
| `Dockerfile.render` | Combined frontend and backend image |

## Running locally

### Requirements

- Git.
- Go matching the version declared in `backend/go.mod`.
- Node.js matching `frontend/package.json`, with npm.
- A PostgreSQL database.
- A TMDB API Read Access Token.
- A Brevo API key and verified sender email.

The current backend validates the email configuration during startup, so Brevo settings are required even when you only want to browse the catalog locally.

### 1. Clone the repository

```bash
git clone https://github.com/bCharry15/FrameLog.git
cd FrameLog
```

### 2. Configure the backend

Create `backend/.env` with:

```dotenv
TMDB_READ_ACCESS_TOKEN=your_tmdb_read_access_token
DATABASE_URL=postgresql://username:password@localhost:5432/framelog?sslmode=disable

HTTP_ADDR=127.0.0.1:8080
APP_BASE_URL=http://localhost:5173
COOKIE_SECURE=false

BREVO_API_KEY=your_brevo_api_key
MAIL_FROM=your_verified_sender@example.com
```

Use the full TMDB **API Read Access Token**, without the `Bearer` prefix.

The database URL above is an example for a local PostgreSQL instance. For a hosted database, use its supplied connection string and SSL settings.

The current `.env.example` only contains the TMDB variable; add the remaining variables shown above. Keep real credentials out of version control.

### 3. Prepare the database

Create the database referenced by `DATABASE_URL`, then apply these SQL files in order:

1. `backend/migrations/000001_create_users.sql`
2. `backend/migrations/000002_create_sessions.sql`
3. `backend/migrations/000003_create_reviews.sql`
4. `backend/migrations/000004_create_password_reset_tokens.sql`
5. `backend/migrations/000005_create_watchlist.sql`

Run them using `psql` or your database provider's SQL editor. Migrations are not applied automatically when the application starts.

### 4. Start the backend

From the repository root:

```bash
cd backend
go mod download
go run ./cmd/api
```

Start Go from the `backend` directory so it can load `.env`.

The API listens on `http://127.0.0.1:8080`.

### 5. Start the frontend

In a second terminal, from the repository root:

```bash
cd frontend
npm ci
npm run dev
```

Open `http://localhost:5173`, or the address printed by Vite.

If Vite selects a different port, update `APP_BASE_URL` and restart the backend so password reset links use the correct address.

## Running with Docker Compose

Configure `backend/.env` and apply the database migrations first.

Then run:

```bash
docker compose up -d --build
```

Open:

**http://localhost:8088**

The Compose configuration sets the local application URL and cookie settings automatically.

PostgreSQL is not included in the Compose stack. `DATABASE_URL` must point to a database reachable from the API container. On Docker Desktop, a database running on the host can typically be reached through `host.docker.internal`.

Stop the containers with:

```bash
docker compose down
```

## API overview

All routes use the `/api/v1` prefix.

| Area | Endpoints |
| --- | --- |
| Health | `GET /health/live` |
| Catalog | `GET /movies`, `GET /genres` |
| Search | `GET /movies/search` |
| Movie details | `GET /movies/{id}` |
| Trailers | `GET /movies/{id}/trailer` |
| Providers | `GET /movies/{id}/providers` |
| Accounts | `POST /auth/register`, `POST /auth/login`, `POST /auth/logout` |
| Current user | `GET /auth/me` |
| Password recovery | `POST /auth/forgot-password`, `POST /auth/reset-password` |
| Public reviews | `GET /movies/{id}/reviews` |
| Personal review | `GET`, `PUT`, `DELETE /movies/{id}/reviews/me` |
| Watchlist | `GET /watchlist` |
| Movie watchlist entry | `GET`, `PUT`, `DELETE /movies/{id}/watchlist/me` |

Personal reviews and watchlist operations require an authenticated session.

## Authentication

Passwords are hashed with Argon2id. Sessions use random tokens sent through an HttpOnly cookie, while PostgreSQL stores their SHA-256 hashes.

Password reset links expire after 15 minutes. Completing a password reset consumes the token and revokes the user's existing sessions.

Set `COOKIE_SECURE=true` when deploying behind HTTPS.

## Deployment on Render

The repository includes `Dockerfile.render`, which builds the Vue frontend and Go backend and runs the application as a non-root user.

Configure the following environment variables:

| Variable | Purpose |
| --- | --- |
| `TMDB_READ_ACCESS_TOKEN` | Server-side TMDB access |
| `DATABASE_URL` | PostgreSQL connection string |
| `BREVO_API_KEY` | Password recovery email delivery |
| `MAIL_FROM` | Verified sender email |
| `APP_BASE_URL` | Public application origin |

If `APP_BASE_URL` is omitted, the Render image uses `RENDER_EXTERNAL_URL`.

Apply database migrations before using account, review, or watchlist features.

**Live application:** https://framelog-2j6j.onrender.com/

## Development checks

Frontend build and type checking:

```bash
cd frontend
npm ci
npm run build
```

Backend checks:

```bash
cd backend
go test ./...
```

Vitest and Playwright are included in the frontend setup. Some tests still reference the original Vue starter application and need to be updated before they provide meaningful coverage of FrameLog's main flows.

## Movie data and attribution

Movie metadata, posters, backdrops, trailers, and TMDB ratings are provided by [TMDB](https://www.themoviedb.org/).

TMDB ratings and reviews written by FrameLog users are separate data sources. Scores are displayed on a five-star scale in the interface.

Watch-provider information is supplied through TMDB and attributed to [JustWatch](https://www.justwatch.com/). Availability depends on the selected market and may change.

This product uses the TMDB API but is not endorsed or certified by TMDB.

## Author

**Brayan Stiven Charry Vela**

[GitHub](https://github.com/bCharry15)
