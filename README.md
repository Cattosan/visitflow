# Visit Flow

Visit Flow is a web prototype for field sales teams to plan, filter, and record customer visits across B2G and B2B entities. All data in this repository is fictional seed data created for the technical test.

## Tech stack and library choices

### Backend (`backend/`)
- Go 1.27 and Gin (`github.com/gin-gonic/gin`): compiled binary, fast request handling, straightforward route grouping and middleware chaining.
- Pure-Go SQLite (`modernc.org/sqlite`) with WAL mode: zero external database setup (no Docker or Postgres install required to run locally), while still supporting real SQL filtering, foreign keys, and persistence across restarts.
- `github.com/golang-jwt/jwt/v5` and `golang.org/x/crypto/bcrypt`: HS256 JWT signing with explicit algorithm allow-listing (`jwt.WithValidMethods`), bcrypt password verification, and server-side SHA-256 session tracking in `user_sessions` so logged-out tokens are immediately revoked.
- `github.com/joho/godotenv` and `gopkg.in/natefinch/lumberjack.v2`: local `.env` loading and rotating log files.

### Frontend (`frontend/`)
- React 19, TypeScript, and Vite 6: fast local dev server with built-in `/api` proxy to the Go backend and strict compile-time typing.
- Tailwind CSS v4 (`@tailwindcss/vite`): utility styling compiled directly inside Vite without extra PostCSS config.
- `@phosphor-icons/react`: consistent vector icons for status indicators and controls.
- Vitest: unit tests for input validation, inclusive date-range checks, query building, and duplicate entity name disambiguation.

## Demo accounts and authentication

All `/api/v1/*` endpoints require a valid JWT token whose SHA-256 hash exists and is unexpired in `user_sessions`. Calling `/api/v1/activities`, `/api/v1/entities`, or `/api/v1/sales` directly in the browser without logging in returns `401 Unauthorized`.

| Role | Username | Password | Access scope |
| --- | --- | --- | --- |
| Admin / Supervisor | `admin` | `admin123` | View, filter, create, and update visits for all sales reps |
| Sales | `budi.sales` | `sales123` | View, create, and update only Budi Santoso's visits |
| Sales | `siti.sales` | `sales123` | View, create, and update only Siti Rahma's visits |
| Sales | `andi.sales` | `sales123` | View, create, and update only Andi Pratama's visits |

### Protection against URL manipulation
- Strict query validation rejects unknown `segment`, unknown `status`, malformed dates, or inverted date ranges (`from > to`) with `400 Bad Request`.
- When logged in as a `SALES` user, the backend ignores any `?sales=` URL override and scopes queries strictly to `sales_user_id` from the verified JWT.
- If a `SALES` user tries to `PATCH` another sales rep's activity ID, the backend returns `404 Not Found` so activity IDs cannot be enumerated.
- When a `SALES` user creates a visit, the backend forces `salesName` from the authenticated user record instead of trusting the request body.

## How to run locally

### Prerequisites
- Go 1.22+ (tested on Go 1.27)
- Node.js 20+ and npm (tested on Node 24)

### 1. Start the backend

```bash
cd backend
cp .env.example .env
```

Edit `backend/.env` if you want to change `PORT` or `JWT_SECRET`.

A pre-seeded SQLite database is already included at `backend/mockdata/main.db`. To reset and re-seed fresh fictional data at any time:

```bash
go run ./cmd/seed
```

Run the API server:

```bash
go run .
```

The backend listens on `http://localhost:8080` by default (or `PORT` from `.env`).

Optional local HTTPS: set `TLS_CERT_FILE` and `TLS_KEY_FILE` in `backend/.env`, and start the frontend with `VITE_API_TARGET=https://localhost:8080`. HTTP is the default so the prototype runs locally without self-signed certificate warnings.

### 2. Start the frontend

In a second terminal:

```bash
cd frontend
npm install
npm run dev
```

Open `http://localhost:5173` in your browser. Vite proxies `/api/*` requests to `http://localhost:8080` automatically (override with `VITE_API_TARGET` if you changed the backend port).

## Running tests

Backend unit and API tests (auth lifecycle, session revocation, combined inclusive filters, validation, IDOR protection, entity master disambiguation, and history fallback deduplication):

```bash
cd backend
go test -v ./...
```

Frontend unit tests and production build check:

```bash
cd frontend
npm test
npm run build
```

## Implemented features and API endpoints

### Features
- Visit plan list displaying entity name, entity type, segment (`B2G`/`B2B`), region, sales name (bonus feature), visit date, and status (`NOT_VISITED`/`VISITED`).
- Combined backend filters: search by entity name, segment, status, sales rep (for Admin), and inclusive date range (`from <= visitDate <= to`).
- Summary counters (`total`, `visited`, `notVisited`) computed by the backend from the exact filtered result set.
- Add visit plan modal with segment-filtered entity lookup, `type` badges to disambiguate similar entity names (for example, `Kantor Layanan Melati` as `Instansi` vs `Klinik`), `Riwayat` indicator when served from visit-history fallback, date input, and sales assignment.
- One-click status update (`VISITED` / `NOT_VISITED`) persisted to SQLite and synced back to the list and summary cards.
- Loading skeletons, error banners with retry, and clear empty states.

### API summary
- `POST /api/auth/login` : Authenticate with `{ "username", "password" }`, returns `{ "token", "user" }`.
- `POST /api/auth/logout` : Revoke active database session (requires auth).
- `GET /api/v1/me` : Return current authenticated user profile.
- `GET /api/v1/sales` : Return active sales rep names for dropdowns and filters.
- `GET /api/v1/entities?segment=B2G&search=melati` : Search master `entities` first; if 0 matches, fall back to deduplicated entities from `activities` history (`source: "history"`). Try searching `cempaka` under `B2G` to verify history fallback and deduplication, or `melati` to verify disambiguation by `type`.
- `GET /api/v1/activities?segment=&status=&from=&to=&search=&sales=` : Return `{ "data": [...], "summary": { "total", "visited", "notVisited" } }`.
- `POST /api/v1/activities/add` : Create a visit plan with `{ "entityId", "segment", "visitDate", "salesName" }`.
- `PATCH /api/v1/activities/:aid` : Update visit status (`VISITED` or `NOT_VISITED`) and optional `salesName` (Admin only).

## Known limitations

- SQLite single-writer lock: SQLite with WAL mode works well for a local prototype and small traffic, but concurrent write bursts will queue behind SQLite's single writer. For production multi-user load, migrate the database layer to PostgreSQL.
- Local database file: Data lives in `backend/mockdata/main.db` on local disk; resetting with `go run ./cmd/seed` overwrites local changes.
- Token storage in browser: For zero-friction local HTTP testing, the frontend stores the JWT in `sessionStorage` and sends `Authorization: Bearer`. In production over HTTPS, move the JWT into an `HttpOnly; Secure; SameSite=Lax` cookie so JavaScript cannot read the token.
- No pagination: All filtered rows are returned in one response, which is fine for prototype seed volumes but should be paginated for larger datasets.

## AI usage disclosure

Per the test instructions, below is the transparent breakdown of AI assistance used in this project (estimated ~50% of total lines of code, primarily the React UI, activity handlers/tests, and seed generator):

### Written manually by candidate
- Project architecture (twin-folder `backend/` + `frontend/`), Go module setup, and stack selection.
- `backend/main.go` (route layout and CORS structure, later extended with optional `PORT`/`TLS` flags).
- `backend/handlers/auth.go` (`Login`, `Logout`, `storeUserSession`, `GetProfile`) and `backend/handlers/auth_test.go`.
- `backend/middleware/auth.go` (`AuthMiddleware`, `HashToken`, `Claims`).
- `backend/handlers/sales.go` (`GetSales`).
- `backend/handlers/entities.go` (`GetEntities` and `queryEntities` master-to-history SQL flow).
- `backend/handlers/logger.go` (`Flogger`), `backend/utils/logger.go`, `backend/utils/JWT.go`, `backend/models/user.go`, and `backend/models/entity.go`.

### Assisted by AI
- Frontend UI design and implementation in `frontend/`: `LoginView.tsx`, `VisitDashboard.tsx`, `AddVisitModal.tsx`, `App.tsx`, `src/lib/api.ts`, `src/lib/validation.ts`, and `src/lib/validation.test.ts`.
- SQLite seed script `backend/cmd/seed/main.go` (schema creation and fictional seed records).
- `backend/models/activity.go` and `backend/handlers/activities.go` (`GetActivities`, `CreateActivities`, `UpdateActivities`, plus date/segment/status validation helpers).
- Bug fixes and edge-case hardening: SQLite driver name (`sqlite` for `modernc.org/sqlite`) and WAL pragmas in `backend/database/sqlite.go`, segment validation and deduplication map in `backend/handlers/entities.go`, optional TLS/PORT startup in `backend/main.go`.
- Backend test suite `backend/handlers/activities_entities_test.go` and `README.md` documentation.
