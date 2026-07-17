# Counters — Project Overview

## Summary

**Counters** is a Progressive Web App (PWA) for tracking counters and repeating tasks. It consists of:

1. A **Go REST API backend** with PostgreSQL and Redis
2. A **TypeScript/React PWA frontend** served by nginx
3. An early-stage **Go CLI companion tool** (`cmdline/`)

The application is a reimagining of the [vibe-cmdline-counters](https://github.com/larsjaas/vibe-cmdline-counters) project, with a mobile-first web interface. A demo is hosted at https://counters.crudbytes.com.

---

## Architecture

```
┌─────────────────────────────────────────────────────────┐
│  Client (Mobile/Desktop Browser)                        │
│  ┌─────────────┐  ┌──────────┐  ┌───────────────────┐  │
│  │ React SPA   │  │ Service  │  │ Local Storage     │  │
│  │ (PWA)       │  │ Worker   │  │ (view prefs)      │  │
│  └──────┬──────┘  └──────────┘  └───────────────────┘  │
│         │                                               │
│         │  AJAX + SSE                                   │
└─────────┼───────────────────────────────────────────────┘
          │
┌─────────▼───────────────────────────────────────────────┐
│  nginx (reverse proxy)                                  │
│  - Serves static frontend assets                        │
│  - Proxies /api/* to Go backend                         │
│  - Proxies /api/events for SSE streaming                │
│  - auth_request for session validation                  │
└─────────┬───────────────────────────────────────────────┘
          │
┌─────────▼───────────────────────────────────────────────┐
│  Go Backend (port 8081)                                 │
│  ┌────────────────┐  ┌────────────┐  ┌──────────────┐  │
│  │ HTTP Handlers  │  │ DB Layer   │  │ Email Worker │  │
│  │ (REST + SSE)   │  │ (queries)  │  │ (cron jobs)  │  │
│  └──────┬─────────┘  └─────┬──────┘  └──────────────┘  │
│         │                  │                            │
│         │  Session Cache   │                            │
│  ┌──────▼───────┐  ┌───────▼──────┐                    │
│  │   Redis      │  │  PostgreSQL  │                    │
│  │  (sessions)  │  │  (data)      │                    │
│  └──────────────┘  └──────────────┘                    │
└─────────────────────────────────────────────────────────┘
```

---

## Component 1: Backend

### Technology Stack
- **Language**: Go 1.25
- **Module**: `github.com/larsa/pwa-counter/backend`
- **Database**: PostgreSQL (via `lib/pq`)
- **Cache/Session Store**: Redis (via `github.com/redis/go-redis/v9`)
- **Migrations**: `golang-migrate/migrate/v4` (file-based)
- **Metrics**: Prometheus (`prometheus/client_golang`)
- **Email**: `gopkg.in/gomail.v2`

### Directory Structure
```
backend/
├── cmd/server/server.go        # Entry point: main()
├── internal/
│   ├── db/                     # Database layer
│   │   ├── db.go               # Global DB handle (SetDB/GetDB)
│   │   ├── migrations.go       # Migration runner
│   │   ├── users.go            # User CRUD + anonymization
│   │   ├── counters.go         # Counter CRUD + sharing logic
│   │   ├── counts.go           # Count records (event log)
│   │   ├── tags.go             # Tags, tag_shares, counter_tags
│   │   ├── invites.go          # Tag invitation management
│   │   ├── apikeys.go          # API key management
│   │   ├── user_settings.go    # Per-user key/value settings
│   │   └── tag_settings.go     # Per-tag key/value settings
│   ├── http/                   # HTTP handlers & middleware
│   │   ├── router.go           # Route registry (~60 endpoints)
│   │   ├── router_utils.go     # HTTP helper functions
│   │   ├── auth.go             # Auth middleware + session mgmt
│   │   ├── auth_google.go      # Google OAuth
│   │   ├── auth_github.go      # GitHub OAuth
│   │   ├── auth_microsoft.go   # Microsoft OAuth
│   │   ├── auth_facebook.go    # Facebook OAuth
│   │   ├── auth_gitlab.go      # GitLab OAuth
│   │   ├── auth_linkedin.go    # LinkedIn OAuth
│   │   ├── counters.go         # Counter REST endpoints
│   │   ├── counts.go           # Count REST endpoints
│   │   ├── tags.go             # Tag REST endpoints
│   │   ├── tags_sharing.go     # Tag sharing endpoints
│   │   ├── invites.go          # Invite endpoints
│   │   ├── account.go          # Account management
│   │   ├── apikeys.go          # API key endpoints
│   │   ├── user_settings.go    # User settings endpoints
│   │   ├── events.go           # SSE event stream
│   │   ├── cache.go            # Two-tier cache (memory + Redis)
│   │   ├── metrics.go          # Prometheus metrics
│   │   └── info.go             # Version/info endpoint
│   ├── email/
│   │   └── email.go            # Email sending via SMTP
│   ├── logging/
│   │   ├── slack.go            # Slack Incoming Webhook error logger
│   │   └── logging.go          # Global logger accessor
│   └── version/
│       └── version.go          # Backend version constant
├── migrations/                 # 19 migration pairs (up/down)
└── Dockerfile
```

### Database Schema (PostgreSQL)

| Table | Purpose |
|---|---|
| `users` | User accounts (id, email, name, createtime, deletetime, lastlogin) |
| `counters` | Counters/tasks (id, user, name, step, initial_value, type, frequency, alert_window, overdue, last_performed_at, archivetime, deletetime) |
| `counts` | Count event log (id, counter, user_id, delta, operation, when, deletetime) |
| `tags` | Tags/categories (id, user_id, name, createtime, deletetime) |
| `counter_tags` | Many-to-many: counters ↔ tags |
| `tag_shares` | Tag sharing (tag_id, user_id, access_level) |
| `tag_invites` | Pending tag share invitations |
| `apikeys` | API keys (id, user_id, apikey, createtime, lastused, deletetime) |
| `user_settings` | Per-user key-value settings |
| `tag_settings` | Per-tag key-value settings |

### Authentication
- **Multi-provider OAuth 2.0**: Google, GitHub, Microsoft, Facebook, GitLab, LinkedIn
- **Session management**: Secure httpOnly cookies backed by Redis (72-hour TTL, in-memory LRU cache fronting Redis)
- **API keys**: Bearer token authentication via `Authorization: Bearer {key}` header
- **Account anonymization**: Soft-delete with email hashing (SHA-256)

### Key Backend Features
- **SSE (Server-Sent Events)**: Real-time push to clients for counter updates, tag invites, and alerts
- **Background workers**: Periodic invite notification emails (5-min) and reminders (1-hour)
- **Prometheus metrics**: Active SSE clients, sessions, user/counter/count API key counters
- **Two-tier cache**: In-memory map with TTL + async Redis writeback
- **19 database migrations**: Applied automatically on startup via golang-migrate

### Environment Variables
| Variable | Purpose |
|---|---|
| `GOOGLE_CLIENT_ID` / `GOOGLE_REDIRECT_URI` | Google OAuth |
| `GITHUB_CLIENT_ID` | GitHub OAuth |
| `MICROSOFT_CLIENT_ID` / `MICROSOFT_REDIRECT_URI` | Microsoft OAuth |
| `FACEBOOK_APP_ID` / `FACEBOOK_REDIRECT_URI` | Facebook OAuth |
| `GITLAB_CLIENT_ID` / `GITLAB_REDIRECT_URI` | GitLab OAuth |
| `LINKEDIN_CLIENT_ID` / `LINKEDIN_REDIRECT_URI` | LinkedIn OAuth |
| `DATABASE_URL` | PostgreSQL connection string |
| `REDIS_ADDR` | Redis address (default: localhost:6379) |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS` | Email configuration |
| `SLACK_WEBHOOK_URL` | Slack Incoming Webhook URL for error alerts (optional — sourced from `secrets.sh`) |

---

## Component 2: Frontend (PWA)

### Technology Stack
- **Language**: TypeScript
- **Framework**: React 18
- **Router**: React Router v7
- **Build Tool**: Vite 5
- **PWA**: vite-plugin-pwa
- **Icons**: lucide-react
- **Component docs**: Histoire
- **API docs**: Swagger UI (bundled)

### Directory Structure
```
src/
├── index.html                  # App entry HTML
├── main.tsx                    # React root + service worker registration
├── App.tsx                     # Main app component with routing + modals
├── types.ts                    # TypeScript interfaces
├── counters.ts                 # Counter filtering/sorting utilities
├── version.ts                  # Frontend version
├── sw.ts                       # Service worker (Workbox-based, currently minimal)
├── services/
│   ├── api.ts                  # API client with auth error handling
│   └── auth.ts                 # Auth redirect helpers + provider memory
├── hooks/
│   ├── useAccount.ts           # Account data hook
│   ├── useCounterOperations.ts # CRUD operations for counters
│   ├── useLocalStorage.ts      # localStorage with type safety
│   ├── useSSE.ts               # SSE event source hook
│   └── useStats.ts             # Statistics charting logic
├── pages/
│   ├── CounterListPage.tsx     # Main counter/task list (primary view)
│   ├── CounterDetail.tsx       # Counter detail/edit modal
│   ├── CounterCreate.tsx       # Counter creation form
│   ├── AccountPage.tsx         # Account settings, API keys, sharing
│   ├── StatisticsPage.tsx      # Charts and analytics
│   └── VerifyEmailPage.tsx     # Notification email verification
├── components/
│   ├── NavBar.tsx              # Bottom navigation bar
│   ├── IconButton.tsx          # Reusable icon button
│   ├── AlertModal.tsx          # Alert dialog
│   ├── ConfirmationModal.tsx   # Confirmation dialog
│   ├── TagSharingModal.tsx     # Tag sharing UI
│   ├── TagSharingTable.tsx     # Tag shares list
│   ├── TagCounterSelector.tsx  # Tag-to-counter association
│   ├── InvitesTable.tsx        # Pending invites list
│   ├── APIKeyTable.tsx         # API key management
│   ├── AccountInfoSection.tsx  # Account display
│   ├── AccountSettingsSection.tsx # Account settings
│   ├── AccountActions.tsx      # Account actions (delete, etc.)
│   ├── RecentActivityTable.tsx # Recent count history
│   ├── StatsChart.tsx          # Statistics chart
│   ├── StatsControls.tsx       # Stats UI controls
│   └── StatsSummary.tsx        # Stats summary display
├── styles/
│   ├── variables.css           # CSS custom properties
│   ├── layout.css              # Layout styles
│   └── components.css          # Component styles
├── utils/
│   └── duration.ts             # Duration formatting utilities
└── public/
    ├── manifest.json           # PWA manifest
    ├── openapi.yaml            # OpenAPI 3.0.3 spec
    ├── icon-192.png, icon-512.png  # PWA icons
    ├── swagger-ui/             # Bundled Swagger UI
    ├── svg/lucide/             # SVG icon assets
    ├── landing_page/           # Login/signup pages
    ├── privacy_policy.html
    └── terms_of_service.html
```

### Frontend Features
- **Mobile-first responsive design**
- **Two counter types**:
  - **Standard counters**: Simple increment/decrement with configurable step
  - **Repeating tasks**: Frequency-based with alert windows, overdue tracking, priority scoring, and "punt" (defer) operation
- **Tag system**: Categorize counters with tags, share tags with other users (read/edit access levels)
- **Real-time updates**: SSE connection for live counter/tag updates across tabs/devices
- **Statistics page**: Frequency and timeline charts with multiple time scopes (Day, Week, Month, YTD, Year)
- **Account management**: Profile, settings, API keys, notification email, account deletion
- **Service worker**: Currently minimal (install/activate only); Workbox routing is commented out
- **localStorage persistence**: View preferences (show archived, search query, sort order, view mode)
- **Swagger UI**: Interactive API documentation at `/swagger-ui/`

### Build Output
- `npm run build` → outputs to `html/` directory
- Vite bundles React app into `html/assets/main-[hash].js` + `html/assets/main-[hash].css`
- Service worker built to `html/sw.js`
- Static assets (icons, manifest, swagger-ui, landing pages) copied to `html/`

---

## Component 3: CLI Companion (cmdline/)

Early-stage Go CLI tool intended to sync with the same backend API:

```
cmdline/
├── go.mod                      # Module: github.com/larsa/pwa-counter/cmdline
└── cmd/tally/tally.go          # Simple account info fetcher (TALLY_SERVER + TALLY_API_KEY)
```

The `tally` command authenticates via API key and fetches account information from the backend.

---

## Infrastructure

### Docker Compose Services
| Service | Image | Port | Purpose |
|---|---|---|---|
| `postgres` | postgres:15-alpine | 5432 | Primary database |
| `redis` | redis:7-alpine | 6379 | Session cache (256MB, no persistence, allkeys-lru) |
| `nginx` | nginx:stable-alpine | 80, 443 | Reverse proxy + static file server |

### nginx Configuration
- Proxies `/api/*` to Go backend at `host.docker.internal:8081`
- `/api/events` has special SSE streaming config (no buffering)
- `auth_request` validates sessions via `/api/validate-session`
- 401 responses redirect to `/landing_page/index.html`
- No-cache headers on all responses

### Monitoring
- **Prometheus metrics** exposed at `/api/metrics`
- **Grafana dashboard** available in `grafana/` directory (dashboard.json + prometheus.yml)

---

## Development Tools

### tools/ — Pi Coding Agent Tools
Custom tool implementations for the pi-coding-agent:
- `read_file.js`, `write_file.py`, `list_files.js`, `search.js`, `run_shell.js`, `apply_patch.js`
- `tools.ts` — Tool registration entry point

### scripts/
- `copy-swagger-ui.sh` — Copies swagger-ui-dist assets to src/public/

### postgres/init/
- `01-init.sql` — Custom PostgreSQL initialization

---

## Key Data Models

### Counter
```typescript
interface Counter {
    id: number;
    name: string;
    step: number;                    // Increment/decrement step
    initial_value: number;           // Value after reset
    count: number;                   // Current running total (computed)
    createtime: string;
    archivetime: string | null;
    user_email: string;
    type: 'standard' | 'repeating';
    priority_score: number;          // For sorting repeating tasks
    repeat_status: string;           // 'active' | 'sleeping' | 'n/a'
    frequency: number | null;        // Interval in seconds
    alert_window: number | null;     // Seconds before due date to show
    overdue: number | null;          // Seconds overdue
    last_performed_at: string | null;
}
```

### Count (Event Log)
```typescript
interface Count {
    id: number;
    counter: number;     // Counter ID
    delta: number;       // Change amount
    operation?: 'count' | 'reset' | 'punt' | 'init';
    user_email?: string;
    when?: string;
}
```

### Tag
```typescript
interface Tag {
    id: number;
    name: string;
    user_email: string;  // Owner
}
```

---

## API Surface

The backend exposes ~60 REST endpoints under `/api/`. Key groups:

| Endpoint Pattern | Methods | Purpose |
|---|---|---|
| `/api/counters` | GET, POST, PATCH | Counter CRUD |
| `/api/counters/{id}` | DELETE, PATCH, PUT | Delete/Archive counter |
| `/api/counts` | GET, POST | Count records |
| `/api/counts/{id}` | DELETE, PUT | Delete/update count |
| `/api/tags` | GET, POST | Tag CRUD |
| `/api/tags/{id}` | PUT, DELETE | Update/delete tag |
| `/api/tags/{id}/counters` | GET | Counters in tag |
| `/api/tags/{id}/counters/{cid}` | POST, DELETE | Tag-counter association |
| `/api/tags/{id}/shares` | GET, POST | Tag sharing |
| `/api/tags/{id}/shares/{email}` | DELETE | Remove share |
| `/api/tags/{id}/invites` | POST | Create invite |
| `/api/tags/{id}/settings` | GET, POST, DELETE | Tag settings |
| `/api/invites` | GET | List invites |
| `/api/invites/{id}` | DELETE | Retract invite |
| `/api/invites/{id}/accept` | POST | Accept invite |
| `/api/invites/{id}/reject` | POST | Reject invite |
| `/api/account` | GET, DELETE | Account info/delete |
| `/api/account/create` | POST | Confirm signup |
| `/api/apikeys` | GET, POST | API key management |
| `/api/apikeys/{id}` | DELETE | Delete API key |
| `/api/settings` | GET, POST, DELETE | User settings |
| `/api/events` | GET | SSE event stream |
| `/api/metrics` | GET | Prometheus metrics |
| `/api/health`, `/api/ping` | GET | Health checks |
| `/api/login` | GET | Initiate OAuth |
| `/api/auth/{provider}` | GET | OAuth redirect |
| `/api/auth/{provider}/callback` | GET | OAuth callback |
| `/api/logout` | POST | Logout |
| `/api/info` | GET | System info |
| `/api/routes` | GET | Route discovery |
| `/api/auth-providers` | GET | List available OAuth providers |

Full specification: `src/public/openapi.yaml`

---

## Version History

| Version | Date | Notes |
|---|---|---|
| 0.9.17 | 2026-06-01 | Bugfix: editing shared counters |
| 0.9.16 | 2026-05-31 | Edit initial value, punt repeating tasks, Go testing |
| 0.9.15 | 2026-05-21 | Notification email, GitHub OAuth, invite list fixes |
| 0.8.2 | 2026-04-29 | Soft-delete counter fix, API key lastused |
| 0.9.1 | 2026-04-27 | CSS adjustments, improved landing page |
| 0.8.1 | 2026-04-27 | API key Bearer auth, account deletion cascade |
| 0.8.0 | 2026-04-27 | Changelog started |

---

## Current Limitations / Future Work

- **Offline support**: Event-sourcing pattern for offline storage is described in goals but not yet implemented
- **Service worker**: Workbox routing is commented out; no offline caching strategy active
- **CLI tool**: `cmdline/` is a skeleton — only account info fetching implemented
- **Desktop UI**: Design is mobile-first; desktop experience not yet optimized
- **Aesthetics**: Acknowledged as secondary to functionality (planned facelift mentioned in README)
