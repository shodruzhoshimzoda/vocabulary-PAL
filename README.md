# vocabulary-PAL

**PAL** (Personal Assistant for Learning) is an application for learning English vocabulary. Save words from movies, TV shows, books, and games, review them using flashcards and quizzes, and explore unfamiliar words with the help of AI.

## Features

- **Personal vocabulary:** words, translations, descriptions, CEFR levels (A1–C2), and favorites. When adding a duplicate word, the app asks for confirmation.
- **Collections by source:** organize words by movies, TV shows, books, and games, with filtering by source type.
- **Flashcards and Quizzes:** practice vocabulary with flashcards and quizzes. The hard mode uses answer choices with similar meanings.
- **AI Explain (Google Gemini):** translations, explanations, usage nuances, synonyms, examples, and word difficulty levels.
- **JSON Import and Export:** import and export vocabulary in JSON format.
- **User authentication:** sign up and log in with email. Each user has their own words and collections.

## Tech Stack

- **Backend:** Go, Gin, pgx, golang-migrate
- **Database:** PostgreSQL 16
- **Frontend:** React, Vite
- **Deployment:** Docker Compose, Nginx

## Quick Start (Docker)

Docker with Docker Compose is required.

```bash
git clone https://github.com/shodruzhoshimzoda/vocabulary-PAL.git
cd vocabulary-PAL
cp .env.example .env
docker compose up --build
```

Open http://localhost:8080 and create an account using the **Sign up** tab. The first registered account receives all words that already existed in the database.

**Password requirements:** 8–64 characters, including at least one uppercase letter, one digit, and one special character. Only English letters are allowed (no spaces or Cyrillic characters).

To disable registration for other users, set `REGISTRATION_ENABLED=false` in `.env` and run:

```bash
docker compose up -d
```

Useful commands:

```bash
docker compose up -d --build   # rebuild and start in the background
docker compose logs -f backend # view backend logs
docker compose down            # stop containers (data is preserved)
docker compose down -v         # stop containers and delete database data
```

### Configuration (`.env` file in the project root)

| Variable | Default | Description |
|---|---|---|
| `WEB_PORT` | `8080` | Port used to access the web application |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | `vocab` | Database credentials (the password must not contain `@ : / ? # %`) |
| `REGISTRATION_ENABLED` | `true` | Set to `false` to disable new registrations (except for the first user) |
| `COOKIE_SECURE` | `false` | Set to `true` when accessing the website over HTTPS |
| `GEMINI_API_KEY` | empty | Google AI Studio API key. Required for Generate and AI Explain features |
| `GEMINI_MODEL` | `gemini-3.5-flash` | Gemini model to use |

## Development Setup

Requirements: Go (the version specified in `backend-vocabulary/go.mod`), Node.js LTS, Docker (for PostgreSQL), and the `migrate` CLI:

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

### Backend

```bash
cd backend-vocabulary
cp .env.example .env
docker compose up -d db   # start PostgreSQL
make migrate-up           # apply database migrations
make server-run           # start the server at http://localhost:8080
```

### Frontend

Run in a separate terminal:

```bash
cd frontend-vocabulary
cp .env.example .env
npm install
npm run dev               # start the frontend at http://localhost:5173
```

Vite automatically proxies `/api` requests to the backend (see `vite.config.js`), so `VITE_API_URL` in `.env` should be left empty.

## Project Structure

```text
backend-vocabulary/       Go backend
  cmd/api/                Application entry point
  internal/domain/        Domain entities and business rules
  internal/service/       Business logic
  internal/repository/    PostgreSQL data access
  internal/transport/     HTTP handlers (Gin)
  migrations/             Database migrations

frontend-vocabulary/      React web application
docker-compose.yml        Application orchestration
```

## Roadmap

- Mobile application built with Flutter
- Browser extension
- Offline synchronization
- Google Sign-In
