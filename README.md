# Vocabulary PAL

Vocabulary PAL helps Russian speakers learn English with a personal dictionary. Save a phrase from a film, book or game, add a Russian translation and practice it later with flashcards and quizzes.

**[Open Vocabulary PAL in your browser](https://vocabularypal.duckdns.org/)** · [Run locally](#run-locally-with-docker) · [Android offline sync](#android-offline-sync)

> **Before you sign up**
>
> Email password reset is not available yet. Save your password in a password manager so you can sign in again on another device.

![Vocabulary PAL showing the word of the day, a searchable dictionary and Russian translations](docs/screenshots/vocabulary.png)

## Start with a word

1. Choose **Sign up** and create an account with your email and password.
2. In **Collections**, create a collection for a show you watch, such as *Suits*.
3. Select **Add word**, enter *to figure out* and *разобраться*, and choose your collection. Add a sentence to **Notes** to remember the context.
4. Open **Flashcards** to review the phrase. Once you have four different translations, try **Quiz**.

![Collections grouped by source, including Suits, Interstellar and Atomic Habits](docs/screenshots/collections.png)

## Practice your vocabulary

- **Dictionary.** Search in English or Russian, filter by CEFR level (A1–C2), star favorites and revisit the Word of the Day. PAL asks before adding a duplicate.
- **Pronunciation.** Listen to a word using an English voice available on your device.
- **AI Explain.** Get a Russian explanation, usage notes, synonyms and English examples from Google Gemini.
- **Flashcards and Quiz.** Flip and shuffle your cards, then choose the correct translation. Hard mode looks for similar answers in your dictionary.
- **Import and export.** Save your vocabulary as a JSON file or import words from one.

### Mobile web preview

| Flashcards | Quiz | AI Explain |
| :---: | :---: | :---: |
| ![Flashcard for the word resilient](docs/screenshots/flashcards.png) | ![Correct Russian translation of resilient highlighted in green](docs/screenshots/quiz.png) | ![Russian explanation and usage notes for serendipity](docs/screenshots/ai-explain.png) |

*All screenshots show the web app with sample data.*

## Android offline sync

The separate Kotlin app for Android 8.0 and later shares the web app's backend. Use the same account on both devices. This repository contains the Go API and the React web app.

1. **Before going offline**, sign in on Android, choose **Sync now** and wait for **Synced** in **Settings**.
2. **While offline**, add, edit, delete or star words, assign them to existing collections and practice with your saved vocabulary.
3. **When you reconnect**, the app sends pending changes and downloads updates. Choose **Sync now** to start manually.
4. **If you edited the same word on both devices**, open **Settings → Review changes** to compare versions and choose which one to keep.

Sign-in, AI Explain, importing words and editing collections require an internet connection. Offline editing is available in the native Android app.

## Run locally with Docker

Install Docker with Docker Compose. The following commands clone the repository, start PostgreSQL, apply migrations and launch the API and web app.

```bash
git clone https://github.com/shodruzhoshimzoda/vocabulary-PAL.git
cd vocabulary-PAL
cp .env.example .env
docker compose up -d --build
```

Open [localhost:8080](http://localhost:8080) and choose **Sign up**. Your local database is separate from the hosted website. On an upgraded database, the first registered user receives any previously unassigned words.

Passwords must contain 8–64 characters, including an uppercase letter, a digit and a special character. Use English letters, digits and symbols without spaces.

### Configuration

Edit the root `.env` file. Only **Generate** and **AI Explain** need a Gemini API key. Run `docker compose up -d` after changing the settings.

| Variable | Purpose |
| --- | --- |
| `WEB_PORT` | Host port for the web app. Defaults to `8080`. |
| `POSTGRES_USER`, `POSTGRES_PASSWORD`, `POSTGRES_DB` | Local database settings. Each defaults to `vocab`. Avoid `@ : / ? # %` in the password because Compose inserts it into the database URL. |
| `GEMINI_API_KEY` | Google AI Studio key for the backend. Keep it out of Git. |
| `GEMINI_MODEL` | Model ID available to your Google AI project. See `.env.example` for the default. |

<details>
<summary>Registration and HTTPS settings</summary>

The default Compose file sets `REGISTRATION_ENABLED` and `COOKIE_SECURE` on the database service. To make the API read them, merge the following settings into `docker-compose.override.yml` in the project root. Preserve any existing proxy or deployment settings.

```yaml
services:
  backend:
    environment:
      REGISTRATION_ENABLED: ${REGISTRATION_ENABLED:-true}
      COOKIE_SECURE: ${COOKIE_SECURE:-false}
```

Set `REGISTRATION_ENABLED=false` in `.env` to close registration after the first account. Set `COOKIE_SECURE=true` for HTTPS deployments. Apply changes with `docker compose up -d`.

</details>

### Useful commands

```bash
docker compose ps              # check service status
docker compose logs -f backend # follow API logs
docker compose down            # stop services and keep database volumes
```

## Development

PAL stands for *Personal Assistant for Learning*. The Go API uses Gin, pgx and golang-migrate with PostgreSQL 16. The web app uses React and Vite. Docker Compose runs the production web build behind Nginx.

For local development, stop the full Compose stack first to free port 8080. Install Go (see `backend-vocabulary/go.mod`), Node.js LTS, Make, Docker Compose and the migrate CLI. Make sure `migrate` is on your PATH.

```bash
go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest
```

### Backend

From the repository root, start the development database and API.

```bash
cd backend-vocabulary
test -f .env || cp .env.example .env
docker compose up -d --wait db
make migrate-up
make server-run
```

### Frontend

In a second terminal, start from the repository root.

```bash
cd frontend-vocabulary
test -f .env || cp .env.example .env
npm ci
npm run dev
```

Open [localhost:5173](http://localhost:5173). Leave `VITE_API_URL` empty so Vite forwards `/api` requests to the Go server on port 8080.

### Project structure

```text
backend-vocabulary/
  cmd/api/                API entry point
  internal/domain/        Domain entities and rules
  internal/service/       Business logic
  internal/repository/    PostgreSQL data access
  internal/transport/     Gin HTTP handlers
  migrations/             Database migrations
frontend-vocabulary/      React web app
docs/screenshots/         Web interface screenshots
docker-compose.yml        Local application stack
```

## Roadmap

- [ ] Email password reset
- [ ] Browser extension
- [ ] Google Sign-In
