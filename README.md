# Go gRPC + JWT — Volume Service

A learning project that builds a gRPC service step-by-step across five phases, ending with JWT authentication and SQLite persistence.

---

## Project Structure

```
.
├── cmd/
│   ├── server/main.go       # Entry point — wires everything together
│   └── client/main.go       # Demo client — login → CRUD
│
├── internal/
│   ├── auth/
│   │   └── jwt.go           # GenerateToken / ValidateToken (HS256)
│   ├── db/
│   │   └── model.go         # GORM model + SQLite Connect()
│   ├── repository/
│   │   └── volume.go        # Data access — in-memory map + SQLite
│   ├── middleware/
│   │   └── auth.go          # JWTInterceptor (gRPC middleware)
│   └── handlers/
│       ├── auth.go          # Login, Ping RPCs
│       └── volume.go        # CreateVolume, Get, List, Update, Delete RPCs
│
└── proto/
    ├── volume.proto          # Service + message definitions
    └── gen/volume/           # Auto-generated Go code (do not edit)
```

---

## How the Pieces Connect

```
Client
  │
  │  gRPC call (+ "Authorization: Bearer <token>" header)
  ▼
middleware/auth.go  ← JWTInterceptor runs FIRST on every call
  │  public route (Login/Ping)?  → skip to handler
  │  protected route?            → validate JWT → reject or continue
  ▼
handlers/auth.go        handlers/volume.go
  │  Login / Ping            │  Create / Get / List / Update / Delete
  │                          ▼
  │                    repository/volume.go
  │                          │  in-memory map (fast reads)
  │                          │  + SQLite via GORM (persistence)
  ▼                          ▼
              volumes.db  (SQLite file on disk)
```

**Request flow in plain words:**

1. Client calls any RPC.
2. `JWTInterceptor` checks the `authorization` metadata header.
   - `Login` and `Ping` are public — no token needed.
   - All other RPCs require a valid `Bearer` token.
3. If auth passes, the call reaches the handler.
4. Volume handlers delegate reads/writes to the repository.
5. The repository updates both the in-memory map and the SQLite database.

---

## Phases Overview

| Phase | What was built |
|-------|---------------|
| 1 | Basic gRPC connection — server + client using a minimal proto |
| 2 | Full proto with CRUD messages + Login/Ping RPCs |
| 3 | In-memory CRUD handlers on the server |
| 4 | JWT auth (`internal/auth`) + gRPC interceptor (middleware) |
| 5 | Full client: login → get token → call all CRUD RPCs |
| 6 | Restructure into handlers / middleware / repository layers + SQLite |

---

## Running the Project

### Prerequisites

```bash
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
```

You also need `protoc` (the protobuf compiler). On macOS:

```bash
brew install protobuf
```

### Start the server

```bash
go run ./cmd/server/main.go
# gRPC server listening on :50051
```

SQLite creates `volumes.db` in the current directory on first run.

### Run the client (in a second terminal)

```bash
go run ./cmd/client/main.go
```

Expected output:

```
Logged in. Token: eyJhbGciOiJIUzI1NiI...

Created: ID=vol-... Name=my-first-volume Size=100GB Status=available
Got: id:"vol-..." name:"my-first-volume" ...
Total volumes: 1
Updated: id:"vol-..." name:"renamed-volume" size_gb:200 ...
Deleted: deleted vol-...
Expected error (no auth): rpc error: code = Unauthenticated ...
```

---

## Key Concepts

### Proto → Go code

The `.proto` file defines the service contract. Run this whenever you change it:

```bash
protoc --go_out=proto/gen --go-grpc_out=proto/gen \
       --go_opt=paths=source_relative \
       --go-grpc_opt=paths=source_relative \
       proto/volume.proto
```

### JWT flow

```
Client                         Server
  │─── Login(user, pass) ────▶│
  │◀── LoginResponse{token} ──│  (token valid for 1 hour)
  │                            │
  │─── CreateVolume ─────────▶│  header: authorization: Bearer <token>
  │     (+ token in header)    │  JWTInterceptor validates token
  │◀── CreateVolumeResponse ──│
```

### Layer responsibilities

| Layer | Package | Responsibility |
|-------|---------|----------------|
| Entry point | `cmd/server` | Wire deps, start gRPC server |
| Middleware | `internal/middleware` | JWT validation before every RPC |
| Handlers | `internal/handlers` | Implement RPC logic, return proto responses |
| Repository | `internal/repository` | Read/write data (map + SQLite) |
| DB model | `internal/db` | GORM struct + SQLite connection |
| Auth | `internal/auth` | Sign and verify JWT tokens |

---

## Dependencies

```
google.golang.org/grpc      — gRPC runtime
google.golang.org/protobuf  — protobuf serialisation
github.com/golang-jwt/jwt/v5 — JWT sign/verify
gorm.io/gorm                — ORM
gorm.io/driver/sqlite       — SQLite driver
```
