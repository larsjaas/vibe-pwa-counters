# LLM-Agentic Development Refactoring Recommendations

> **Goal**: Restructure this codebase to maximize LLM coding agent performance.
> Smaller files, single-responsibility modules, and reduced duplication mean fewer
> tokens in context windows, faster search, more targeted edits, and fewer hallucinations.

---

## Executive Summary

The codebase is well-organized by domain but contains several large files and duplicated
patterns that increase context-window cost and risk for LLM agents. The highest-impact
changes are:

| Priority | Area | Impact | Effort |
|----------|------|--------|--------|
| P0 | Split `src/pages/CounterListPage.tsx` (387 lines) | High | Medium |
| P0 | Extract OAuth provider files into `http/oauth/` with shared base | High | Medium |
| P0 | Split `backend/internal/db/invites.go` (535 lines) | High | Medium |
| P1 | Extract tag logic from `CounterDetail.tsx` (363 lines) | Medium | Low |
| P1 | Split `src/hooks/useStats.ts` (304 lines) | Medium | Low |
| P1 | Extract response serialization from HTTP handlers | Medium | Low |
| P1 | Split `src/services/api.ts` (239 lines) into domain modules | Medium | Low |
| P2 | Consolidate `src/counters.ts` filter logic | Medium | Low |
| P2 | Extract form logic from `CounterCreate.tsx` / `CounterDetail.tsx` | Low | Low |
| P2 | Add barrel exports (`index.ts`) for import clarity | Low | Trivial |

---

## Analysis Methodology

LLM coding agents are constrained by:

1. **Context window cost** — every file read consumes tokens. Smaller files = more files fit
   in context = better precision.
2. **Edit target precision** — large files increase the chance of LLM mis-locating the
   region to edit or introducing side effects.
3. **Search noise** — duplicated patterns across files waste agent tokens searching.
4. **Reasoning depth** — single-responsibility modules let the LLM reason about one
   concern at a time.

Target: no file should exceed **250 lines** for TypeScript/TSX and **300 lines** for Go.

---

## P0: Critical Refactors

### 1. Split `src/pages/CounterListPage.tsx` (387 lines)

**Problem**: This is the largest frontend file. It mixes data loading, filtering/sorting
logic, JSX rendering, and multiple sub-components (search bar, tag pills, counter table,
expansion rows) into one file. An LLM modifying the search behavior, the tag filter, or
the table rendering all requires loading this full file.

**Proposed split**:

```
src/pages/CounterListPage.tsx          (~120 lines — orchestrator + data loading)
src/components/CounterSearchBar.tsx     (~60 lines — search input + tag sharing button)
src/components/CounterTagFilter.tsx     (~50 lines — visible tag pills + focus mode)
src/components/CounterRow.tsx           (~80 lines — single counter row + expansion)
src/components/CounterTable.tsx         (~60 lines — table shell + sort headers)
src/components/ViewModeToggle.tsx       (~30 lines — counters/tasks toggle buttons)
```

**Why it helps**: Each new feature or bugfix targets at most one 50-80 line file instead
of reading 387 lines. The filter/sorting logic in `counters.ts` is already extracted; the
remaining work is pure UI extraction.

---

### 2. Consolidate OAuth Providers into `http/oauth/`

**Problem**: Six OAuth provider files (`auth_google.go`, `auth_github.go`, `auth_gitlab.go`,
`auth_linkedin.go`, `auth_microsoft.go`, `auth_facebook.go`) each contain:
- A login redirect handler
- A callback handler
- Provider-specific token exchange logic
- Provider-specific user info fetching

The `handleAuthSuccess` and `parseUserInfoFromIDToken` functions in `auth.go` are shared,
but each provider file duplicates the same pattern. Adding a new provider means the LLM
must scan all 6 files to learn the pattern.

**Proposed structure**:

```
backend/internal/http/oauth/
├── provider.go        (~100 lines — abstract Provider interface, common login/callback)
├── google.go          (~60 lines — Google-specific token exchange + user info)
├── github.go          (~100 lines — GitHub-specific token exchange + user/email fetch)
├── microsoft.go       (~50 lines — Microsoft-specific logic)
├── facebook.go        (~60 lines — Facebook-specific logic)
├── gitlab.go          (~60 lines — GitLab-specific logic)
├── linkedin.go        (~60 lines — LinkedIn-specific logic)
└── registry.go        (~40 lines — provider registration + AuthProvidersHandler)
```

The `provider.go` base file would define:

```go
type Provider interface {
    ID() string
    Name() string
    LoginURL() string
    ExchangeCode(code string) (accessToken string, err error)
    FetchUserInfo(accessToken string) (email, name string, err error)
}
```

The common login/callback logic lives in `provider.go`. Each provider only implements
its unique token/user-fetching steps. `registry.go` replaces the current env-var checks
in `auth.go`'s `AuthProvidersHandler`.

**Why it helps**: Adding a new OAuth provider becomes a single new file implementing
`Provider`. The LLM only needs to read `provider.go` (the contract) and one example
implementation. Current state: 6 files with overlapping patterns, total ~700 lines
across auth files including the base `auth.go` (333 lines).

---

### 3. Split `backend/internal/db/invites.go` (535 lines)

**Problem**: This is the largest backend file. It contains invite CRUD, email processing
for initial notifications, email processing for reminders, and helper functions — all in
one file. The two `Process*Invites` functions are nearly identical (same email template
building pattern, different SQL queries).

**Proposed split**:

```
backend/internal/db/invites.go         (~200 lines — invite CRUD: Create, Accept, Reject, Retract, Get)
backend/internal/db/invite_emails.go   (~250 lines — ProcessInitialInvites, ProcessReminderInvites)
backend/internal/db/invite_helpers.go  (~80 lines — MarkInviteNotified, email template builders)
```

The email template building logic (salutation, body construction, `SERVER_FQHN` handling)
is duplicated between `ProcessInitialInvites` and `ProcessReminderInvites`. Extract it
into a `buildInviteEmail(recipient, sender, tag, isReminder)` helper.

**Why it helps**: LLM editing invite CRUD never needs to scan email processing logic,
and vice versa. The duplicated email template code becomes a single helper.

---

## P1: High-Value Refactors

### 4. Extract Tag Management from `CounterDetail.tsx` (363 lines)

**Problem**: `CounterDetail.tsx` contains inline tag association logic
(`executeSaveTags`) that fetches all tags, checks each tag's counters, and manages
associations. This is ~80 lines of business logic embedded in a UI component.

**Proposed**: Extract to `src/services/tags.ts`:

```typescript
export async function syncCounterTags(
    counterId: number,
    desiredTagNames: string[]
): Promise<void>
```

**Result**: `CounterDetail.tsx` drops to ~280 lines.

---

### 5. Split `src/hooks/useStats.ts` (304 lines)

**Problem**: This hook contains the bucketing computation (`getBuckets` ~100 lines),
state management for UI preferences, localStorage sync effects, and derived stats
computation. The `getBuckets` function is pure computation with no React dependency.

**Proposed split**:

```
src/hooks/useStats.ts          (~150 lines — React hook, state, localStorage sync)
src/utils/stats-buckets.ts     (~100 lines — getBuckets pure function)
```

**Why it helps**: The bucketing logic is testable in isolation and can be imported by
future server-side chart generation without pulling in React.

---

### 6. Extract Response Serialization from HTTP Handlers

**Problem**: Every HTTP handler that returns a list (e.g., `ListCounters` in
`http/counters.go`, `GetTags` in `http/tags.go`) defines an inline response struct and
manually maps DB rows to the response format. This pattern repeats in 8+ handlers:

```go
// Pattern in http/counters.go, http/tags.go, http/counts.go, etc.
type counterResponse struct { ... }
resp := make([]counterResponse, 0, len(counters))
for _, c := range counters { ... }
w.Header().Set("Content-Type", "application/json")
json.NewEncoder(w).Encode(resp)
```

**Proposed**: Create `backend/internal/http/response.go`:

```go
func WriteJSON(w http.ResponseWriter, data any)
func WriteList[T any](w http.ResponseWriter, items []*T, mapper func(*T) any)
func WriteNotFound(w http.ResponseWriter, message string)
```

Each handler shrinks by 10-20 lines. The LLM only needs to read `response.go` to
understand the response pattern.

---

### 7. Split `src/services/api.ts` (239 lines) into Domain Modules

**Problem**: The monolithic `api` object contains 30+ methods across 6 domains (account,
counters, counts, tags, invites, settings). An LLM searching for `createTag` must scan
through account, counter, and settings methods.

**Proposed split**:

```
src/services/
├── api.ts           (~40 lines — re-export + handleResponse + BASE_URL)
├── account.ts       (~50 lines — account, settings, api keys)
├── counters.ts      (~60 lines — counters + counts)
├── tags.ts          (~50 lines — tags, tag counters, tag settings)
├── invites.ts       (~30 lines — invites CRUD)
└── index.ts         (~10 lines — barrel export)
```

The `api` object in `api.ts` re-exports all methods via object spread:

```typescript
export const api = {
    ...accountAPI,
    ...countersAPI,
    ...tagsAPI,
    ...invitesAPI,
};
```

**Why it helps**: Each domain module is 30-60 lines. LLM editing tag logic reads only
`tags.ts` (50 lines) instead of scanning 239 lines.

---

## P2: Moderate-Value Refactors

### 8. Consolidate Filter/Sort Logic in `src/counters.ts`

**Current**: `counters.ts` contains `isOverdue` and `filterAndSortCounters` (~130 lines).
The sorting logic for counters and tasks is nearly duplicated — both check `nameSort`,
`valueSort`, then fall back to a domain-specific secondary sort.

**Proposed**: Extract a generic `sortByPriority(items, primaryFn, secondaryFn)` helper.
Reduces the file to ~90 lines and removes duplicated sort logic.

---

### 9. Extract Form Logic from `CounterCreate.tsx` / `CounterDetail.tsx`

**Problem**: Both files duplicate:
- `FREQUENCY_MAP` constant
- `handleFrequencyChange` function
- Duration parsing/validation logic
- Tag management flow

**Proposed**: Extract to `src/hooks/useCounterForm.ts`:

```typescript
export function useCounterForm(initial?: Partial<CounterFormState>) {
    return {
        state,
        setState,
        validate,
        toPayload,
        frequencyMap,
        handleFrequencyChange,
    };
}
```

Both forms become thinner render-only components.

---

### 10. Add Barrel Exports

**Problem**: Import paths are verbose and inconsistent:
```typescript
import { Counter, Tag } from '../types';
import { api } from '../services/api';
```

**Proposed**: Add `src/types/index.ts` and `src/services/index.ts` as barrel exports.
This doesn't change line counts but gives the LLM a single known entry point per domain.

---

## File Size Targets

After P0+P1 refactors:

| File (before) | Lines | File (after) | Lines |
|---|---|---|---|
| `src/pages/CounterListPage.tsx` | 387 | Split into 6 files | 30-120 each |
| `backend/internal/db/invites.go` | 535 | Split into 3 files | 80-250 each |
| `backend/internal/http/auth.go` | 333 | `auth.go` + `oauth/` | ~150 + ~40-100 each |
| `src/hooks/useStats.ts` | 304 | `useStats.ts` + `stats-buckets.ts` | ~150 + ~100 |
| `src/services/api.ts` | 239 | Split into 5 files | ~30-60 each |
| `src/CounterDetail.tsx` | 363 | Extract tag service | ~280 |

**Current max**: 535 lines (`invites.go`)
**Target max**: 150 lines (after refactors)

---

## Risk Assessment

| Risk | Mitigation |
|------|-----------|
| OAuth refactor changes provider behavior | Each provider keeps its own file; only extract shared logic |
| API split breaks imports | Barrel re-export maintains `import { api } from '../services/api'` |
| Frontend component split changes rendering | Extract sub-components incrementally; run `npm run build` after each |
| Go response helpers change JSON output | Write tests for each handler before/after extraction |

---

## Implementation Order

1. **P0-3**: Split `db/invites.go` (most lines, lowest risk — pure DB layer)
2. **P0-2**: Extract `http/oauth/` directory (medium risk — test with each OAuth provider)
3. **P0-1**: Split `CounterListPage.tsx` into sub-components (test with visual review)
4. **P1-6**: Create `response.go` helpers (low risk, quick win, benefits all handlers)
5. **P1-7**: Split `api.ts` into domain modules (low risk — barrel re-export)
6. **P1-5**: Split `useStats.ts` (low risk — pure function extraction)
7. **P1-4**: Extract tag service (low risk)
8. **P2 items**: Incremental cleanup as other work touches those files

---

## Metrics

| Metric | Before | After (estimated) | Improvement |
|--------|--------|-------------------|-------------|
| Largest file (lines) | 535 | ~150 | 72% smaller |
| Files > 250 lines (frontend) | 4 | 0 | eliminated |
| Files > 300 lines (backend) | 4 | 0 | eliminated |
| Avg. file size (frontend TSX) | ~145 | ~90 | 38% smaller |
| Avg. file size (backend Go) | ~155 | ~100 | 35% smaller |
| Duplicated patterns (OAuth login/callback) | 6 copies | 1 abstract + 6 implementations | 83% less pattern noise |
| Duplicated patterns (response serialization) | 8+ copies | 1 helper | 87% less pattern noise |
| Duplicated patterns (email template building) | 2 copies | 1 helper | 50% less pattern noise |
