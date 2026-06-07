# Backend

ContextAware Voice Home Hub backend skeleton.

## Stack

- Go
- Standard `net/http` router for Phase 0
- Thin service layer for Phase 1 home contracts
- SQLite schema prepared in `migrations/` and validated with the Phase 3 migration runner
- In-memory seed repository for demos, with SQLite persistence when `DATABASE_PATH` is set
- OpenAI Realtime client-secret provider for optional Push-to-Talk cloud fallback

## Commands

```bash
go test ./...
go run ./cmd/server
```

For local Realtime testing, copy `backend/.env.example` to `backend/.env.local`, put the real OpenAI key there, then export it before running the server:

```bash
cp .env.example .env.local
set -a
source .env.local
set +a
go run ./cmd/server
```

## Configuration

| Variable | Default | Description |
|---|---|---|
| `PORT` | `8080` | HTTP server port |
| `ALLOWED_ORIGINS` | `http://localhost:3000,http://localhost:3001,http://localhost:3002` | Comma-separated CORS allowlist for local Enact dev servers |
| `DATABASE_PATH` | empty | When set, the server uses the SQLite repository at this path instead of the in-memory repository |
| `MIGRATION_PATH` | `migrations/001_initial_schema.sql` | SQLite migration file used when `DATABASE_PATH` is set |
| `OPENAI_API_KEY` | empty | When set, `/voice/realtime/session` mints an OpenAI Realtime client secret; when empty, the API returns a safe local intent fallback |
| `OPENAI_REALTIME_BASE_URL` | `https://api.openai.com` | OpenAI API base URL, overridable for tests |
| `OPENAI_REALTIME_MODEL` | `gpt-realtime` | Realtime model used for optional cloud fallback |
| `OPENAI_REALTIME_VOICE` | `marin` | Realtime voice used for optional cloud fallback |

## Implemented Endpoints

- `GET /api/v1/health`
- `GET /api/v1/version`
- `POST /api/v1/auth/login`
- `GET /api/v1/profiles`
- `GET /api/v1/profiles/me/home?profileId=profile-student`
- `GET /api/v1/apps`
- `PATCH /api/v1/profiles/me/apps/order`
- `POST /api/v1/apps/{app_id}/launch`
- `GET /api/v1/home/cards`
- `GET /api/v1/devices`
- `GET /api/v1/devices/events`
- `POST /api/v1/devices/events`
- `PATCH /api/v1/devices/events/{event_id}/read`
- `GET /api/v1/recommendations`
- `GET /api/v1/ads/home`
- `GET /api/v1/routines`
- `POST /api/v1/routines/{routine_id}/run`
- `POST /api/v1/voice/commands`
- `POST /api/v1/voice/realtime/session`
- `GET /api/v1/senior/checkins`
- `POST /api/v1/senior/checkins/{checkin_id}/respond`
- `POST /api/v1/emergency/events`
- `POST /api/v1/emergency/events/{event_id}/cancel`
- `POST /api/v1/notifications/guardian/mock`
