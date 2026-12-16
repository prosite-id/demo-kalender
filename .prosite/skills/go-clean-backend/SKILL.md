---
name: go-clean-backend
description: Use whenever you add or change Go code under backend/ in the demo-kalender repo. Follows the layers of evrone/go-clean-template, adapted to this repo (standard library only, in-memory store, one file per entity).
---

# Go backend after go-clean-template

Reference: https://github.com/evrone/go-clean-template (layer names and package roles). This repo adapts it:
- standard library only: `net/http` routing, no gin, no mockgen, no third-party modules
- storage in memory (`internal/repo/memory`) until a database is added
- one file per entity in each layer (`usecase/event.go`), not one subfolder per entity as in the reference

## Layer map

| Layer | Location | Holds | Rule |
|---|---|---|---|
| entity | `backend/internal/entity/` | structs, constants, `Validate*`, sentinel errors | imports only the standard library |
| usecase | `backend/internal/usecase/` | interfaces in `contracts.go`, one implementation file per entity | depends on `repo` interfaces only, never on `memory` |
| repo | `backend/internal/repo/` | storage interfaces in `contracts.go` | implementations live in subpackages: `memory/` now, `persistent/<entity>/` later |
| controller | `backend/internal/controller/restapi/` | router, handlers, JSON responses | no business rules here; map errors with `writeFailure` |
| app | `backend/internal/app/` | wiring of implementations and the server | the only place that knows every implementation |
| config | `backend/config/` | environment settings | |
| cmd | `backend/cmd/app/` | `main` only | |

Shared infrastructure that is not tied to one entity (a logger, an HTTP server helper) goes in `backend/pkg/`, as in the reference.

## Adding an entity

1. `internal/entity/<name>.go`: the struct and `Validate...` functions. A rule violation returns `InvalidError{Message: "..."}` with an Indonesian sentence.
2. `internal/repo/contracts.go`: add the interface. `internal/repo/memory/<name>.go`: the implementation, with `var _ repo.<Iface> = (*<Type>)(nil)`.
3. `internal/usecase/contracts.go`: add the interface. `internal/usecase/<name>.go`: the implementation, with `var _ <Iface> = (*<Type>)(nil)`. Take time and ids from the constructor (inject `now func() time.Time`), never call `time.Now` inside a use case.
4. `internal/controller/restapi/<name>.go`: the handlers. Register the routes in `router.go` with Go 1.22 patterns such as `"GET /v1/<names>"`.
5. `internal/app/app.go`: wire the new implementation into the use case and the router.
6. Tests next to each layer you touched: `entity`, `usecase`, and `restapi` (using `httptest`). They must not need the network or the real clock.

## Rules that are already in the code

- Errors: `entity.ErrNotFound` and `entity.ErrInvalid`. Handlers map them with `writeFailure`: `InvalidError` becomes 400 with its message, `ErrNotFound` becomes 404, anything else becomes 500 with no detail (the detail goes to the log).
- Request bodies: decode with `DisallowUnknownFields` and cap the size with `maxBodyBytes`.
- Text for the client is Indonesian. Identifiers, comments, file names, and log text are English.
- Fakes in tests are hand-written in-memory implementations (see `memory`). Do not add mockgen unless a human asks for it.

## When a database is added

Put the implementation in `internal/repo/persistent/<name>/`, as the reference does, and choose it in `internal/app/app.go`. Do not change a `repo` interface just for one implementation; if the interface must change, change every implementation in the same commit.

## Do not, without a human approval stated in the pull request

- add a module to `backend/go.mod`, including gin, pgx, zerolog, swag, or mockgen
- change the module path or the `go` version
- change `.prosite/ci.json`

## Check before you finish

```bash
cd backend && gofmt -l . | (! grep .) && go vet ./... && go test ./...
```
