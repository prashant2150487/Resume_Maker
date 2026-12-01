Switching to **Go + MongoDB** changes the backend's shape more than it might seem. With PostgreSQL and Prisma, you had foreign keys and cascade deletes; MongoDB has neither. Your Go code must own referential integrity, transactional deletion, and schema validation explicitly. The good news: MongoDB's document model is a natural fit for resumes (structured JSON), and Go's concurrency model makes the API lean and fast.

Here is the backend plan rebuilt for Go + MongoDB, keeping client-side PDF rendering in Next.js.

---

## 🏛️ Architecture: Go as the API, Next.js as the UI

```
┌─────────────────────────────────────────────────────────────┐
│                  NEXT.JS (TypeScript)                        │
│  ┌─────────────┐  ┌─────────────┐  ┌─────────────────────┐  │
│  │ Resume Editor│  │ Live Preview│  │ @react-pdf/renderer │  │
│  │ (forms/state)│  │ (HTML/CSS)  │  │ → PDF Blob → download│  │
│  └──────┬──────┘  └─────────────┘  └─────────────────────┘  │
│         │ fetch (JSON, JWT Bearer)                           │
└─────────┼───────────────────────────────────────────────────┘
          │
┌─────────▼───────────────────────────────────────────────────┐
│                    GO API SERVER                             │
│  ┌──────────┐  ┌──────────┐  ┌──────────┐  ┌────────────┐  │
│  │ Auth     │  │ Resume   │  │ AI Proxy │  │ Billing    │  │
│  │ Middleware│  │ Handlers │  │ Handlers │  │ Webhooks   │  │
│  │ (JWT)    │  │ + share  │  │ (keys    │  │ (Stripe    │  │
│  │          │  │          │  │  hidden) │  │  verified) │  │
│  └────┬─────┘  └────┬─────┘  └────┬─────┘  └─────┬──────┘  │
│       │             │             │              │          │
│  ┌────▼─────────────▼─────────────▼──────────────▼──────┐   │
│  │         MongoDB (go.mongodb.org/mongo-driver/v2)     │   │
│  │  users · resumes · usage_events · subscriptions ·    │   │
│  │  templates · deletion_requests · share_tokens        │   │
│  └───────────────────────────────────────────────────────┘   │
│  ┌───────────────────────────────────────────────────────┐   │
│  │         Redis (rate limiting, AI response cache)      │   │
│  └───────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────┘
```

The division of responsibility is identical to the PostgreSQL plan: **the backend stores structured resume JSON and enforces security; the client renders the PDF**. What changes is *how* the backend persists and protects that data. MongoDB's official Go driver manages connection pooling automatically—create **one `mongo.Client` per process** and reuse it across all requests.

---

## 🗄️ MongoDB Data Model and Go Structs

MongoDB does not enforce a schema at the database level unless you configure a JSON Schema validator. Define the shape in **Go structs with `bson` tags**, and optionally add a MongoDB schema validator as a second line of defense for critical fields.

### Collection Design

| Collection            | Purpose                                      | Key Indexes                                                      |
| --------------------- | -------------------------------------------- | ---------------------------------------------------------------- |
| `users`             | Accounts, plan, Stripe customer ID           | `{ email: 1 }` unique, `{ stripeCustomerId: 1 }` unique      |
| `resumes`           | Full resume documents (embedded sections)    | `{ userId: 1, updatedAt: -1 }`, `{ slug: 1 }` unique sparse  |
| `usage_events`      | Append-only metering log                     | `{ userId: 1, type: 1, createdAt: -1 }`                        |
| `subscriptions`     | Stripe subscription state                    | `{ userId: 1 }` unique, `{ stripeSubscriptionId: 1 }` unique |
| `templates`         | Template metadata (rendering is client-side) | `{ key: 1 }` unique, `{ isActive: 1 }`                       |
| `deletion_requests` | GDPR erasure audit trail                     | `{ userId: 1 }`, `{ status: 1 }`                             |
| `share_tokens`      | Password-protected share verification        | `{ slug: 1 }` unique, TTL on `expiresAt`                     |

**Why embed sections inside `resumes`?** A resume is read and written as a **single document** by the editor. Embedding `basics`, `work`, `education`, and `skills` as subdocuments means one read fetches the entire resume, and one `ReplaceOne` saves it. This matches the access pattern exactly. Do **not** split sections into separate collections unless you need to query across resumes by section content—which a resume builder does not.

### Go Struct Example

```go
// models/resume.go
package models

import "time"

type Resume struct {
    ID            string    `bson:"_id,omitempty" json:"id"`
    UserID        string    `bson:"userId" json:"userId"`
    Title         string    `bson:"title" json:"title"`
    Slug          string    `bson:"slug,omitempty" json:"slug,omitempty"`
    IsPublic      bool      `bson:"isPublic" json:"isPublic"`
    TemplateID    string    `bson:"templateId" json:"templateId"`
    ThemeSettings Theme     `bson:"themeSettings" json:"themeSettings"`
    Locale        string    `bson:"locale" json:"locale"`

    // Embedded sections — mirrors JSON Resume
    Basics         Basics      `bson:"basics" json:"basics"`
    Work           []WorkItem  `bson:"work" json:"work"`
    Education      []Education `bson:"education" json:"education"`
    Skills         []Skill     `bson:"skills" json:"skills"`
    Projects       []Project   `bson:"projects" json:"projects"`
    Awards         []Award     `bson:"awards,omitempty" json:"awards,omitempty"`
    Certificates   []Certificate `bson:"certificates,omitempty" json:"certificates,omitempty"`
    Languages      []Language  `bson:"languages,omitempty" json:"languages,omitempty"`
    CustomSections []CustomSection `bson:"customSections,omitempty" json:"customSections,omitempty"`

    // Concurrency + metadata
    Version        int       `bson:"version" json:"version"`
    LastExportedAt *time.Time `bson:"lastExportedAt,omitempty" json:"lastExportedAt,omitempty"`
    CreatedAt      time.Time `bson:"createdAt" json:"createdAt"`
    UpdatedAt      time.Time `bson:"updatedAt" json:"updatedAt"`
}

type Basics struct {
    Name     string    `bson:"name" json:"name"`
    Label    string    `bson:"label,omitempty" json:"label,omitempty"`
    Email    string    `bson:"email" json:"email"`
    Phone    string    `bson:"phone,omitempty" json:"phone,omitempty"`
    URL      string    `bson:"url,omitempty" json:"url,omitempty"`
    Summary  string    `bson:"summary,omitempty" json:"summary,omitempty"`
    Location Location  `bson:"location,omitempty" json:"location,omitempty"`
    Profiles []Profile `bson:"profiles,omitempty" json:"profiles,omitempty"`
}

type WorkItem struct {
    ID          string   `bson:"id" json:"id"` // stable client-generated UUID
    Name        string   `bson:"name" json:"name"`
    Position    string   `bson:"position" json:"position"`
    StartDate   string   `bson:"startDate" json:"startDate"`
    EndDate     string   `bson:"endDate,omitempty" json:"endDate,omitempty"`
    Highlights  []string `bson:"highlights,omitempty" json:"highlights,omitempty"`
    URL         string   `bson:"url,omitempty" json:"url,omitempty"`
}
```

**Critical detail:** Every array item gets a **stable client-generated `id`** (UUID). MongoDB `_id` is per-document, not per-subdocument. Without stable item IDs, the Next.js editor cannot track which work bullet is being edited or enhanced by AI across autosaves.

### MongoDB Schema Validator (Optional but Recommended)

Add a `$jsonSchema` validator on the `resumes` collection to reject malformed top-level documents at the database layer:

```javascript
db.createCollection("resumes", {
  validator: {
    $jsonSchema: {
      bsonType: "object",
      required: ["userId", "title", "templateId", "version", "createdAt"],
      properties: {
        userId: { bsonType: "string" },
        title:  { bsonType: "string", maxLength: 200 },
        templateId: { bsonType: "string" },
        version: { bsonType: "int", minimum: 1 }
      }
    }
  }
})
```

This prevents a bug in the Go handler from writing a resume without an owner—but the **primary validation belongs in Go**, where you can return structured error messages to the client.

---

## 🔌 API Endpoints (Go Handler Groups)

Use **Chi** or the standard library's `ServeMux` (which gained method-based routing in Go 1.22). Group routes by auth requirement and apply middleware at the group level. The endpoint surface is the same as the PostgreSQL plan, but the Go implementation details differ.

### Middleware Order (Per Protected Group)

```go
r.Group(func(r chi.Router) {
    r.Use(AuthMiddleware(jwtSecret))       // JWT verification → userID in context
    r.Use(RateLimitMiddleware(redisClient)) // per-user rate limiting
    r.Use(RequestLogger)                    // structured logging with requestID
    r.Route("/resumes", func(r chi.Router) {
        r.Get("/", listResumes)
        r.Post("/", createResume)
        r.Route("/{resumeID}", func(r chi.Router) {
            r.Use(ResumeOwnershipMiddleware) // fetch resume, verify userId
            r.Get("/", getResume)
            r.Put("/", replaceResume)
            r.Patch("/", patchResume)
            r.Delete("/", deleteResume)
            r.Post("/duplicate", duplicateResume)
            r.Post("/export-event", recordExportEvent)
            // sharing sub-routes
            r.Route("/share", func(r chi.Router) {
                r.Post("/", createShare)
                r.Patch("/", updateShare)
                r.Delete("/", revokeShare)
            })
        })
    })
})
```

**The ownership middleware is non-negotiable.** It runs on every `/resumes/{resumeID}` request, fetches the resume from MongoDB, and compares `resume.UserID` against the authenticated user from the JWT context. If they do not match, return `404` (not `403`) to avoid leaking the existence of other users' resumes. In Go, this middleware stores the fetched resume in `r.Context()` so the handler does not query twice.

### Endpoint Table

| Method     | Path                                  | Handler                 | Notes                                                          |
| ---------- | ------------------------------------- | ----------------------- | -------------------------------------------------------------- |
| `POST`   | `/api/auth/register`                | `registerHandler`     | bcrypt hash; insert into `users`                             |
| `POST`   | `/api/auth/login`                   | `loginHandler`        | Verify password; issue JWT + refresh token                     |
| `POST`   | `/api/auth/refresh`                 | `refreshHandler`      | Rotate access token                                            |
| `GET`    | `/api/auth/me`                      | `meHandler`           | Return user + plan from context                                |
| `GET`    | `/api/resumes`                      | `listResumes`         | `Find({userId}).Sort({updatedAt:-1}).Limit(20)`              |
| `POST`   | `/api/resumes`                      | `createResume`        | Initialize empty sections; set `userId` from JWT             |
| `GET`    | `/api/resumes/{id}`                 | `getResume`           | Ownership middleware already fetched it                        |
| `PUT`    | `/api/resumes/{id}`                 | `replaceResume`       | Optimistic concurrency via `version` field                   |
| `PATCH`  | `/api/resumes/{id}`                 | `patchResume`         | `$set` only provided fields                                  |
| `DELETE` | `/api/resumes/{id}`                 | `deleteResume`        | Hard delete; also remove usage events for this resume          |
| `POST`   | `/api/resumes/{id}/export-event`    | `recordExportEvent`   | Insert `usage_events` document                               |
| `POST`   | `/api/resumes/{id}/share`           | `createShare`         | Generate slug; optionally hash password                        |
| `GET`    | `/api/public/resumes/{slug}`        | `getPublicResume`     | **No auth**; strip `userId`, `_id`, `passwordHash` |
| `POST`   | `/api/public/resumes/{slug}/verify` | `verifySharePassword` | bcrypt compare; return resume if correct                       |
| `POST`   | `/api/ai/enhance`                   | `enhanceField`        | Check usage limit → call provider → log event                |
| `POST`   | `/api/ai/generate`                  | `generateResume`      | Same metering pattern                                          |
| `POST`   | `/api/billing/checkout`             | `createCheckout`      | Stripe Checkout session                                        |
| `POST`   | `/api/billing/webhook`              | `stripeWebhook`       | **Raw body** signature verification                      |
| `DELETE` | `/api/account`                      | `deleteAccount`       | Transactional cascade deletion                                 |
| `GET`    | `/api/account/export`               | `exportAccount`       | Stream all user data as JSON                                   |
| `GET`    | `/api/health`                       | `healthHandler`       | Ping MongoDB + Redis                                           |

---

## 🔄 Critical Flows (Go + MongoDB Specifics)

### Flow 1: Autosave with Optimistic Concurrency

PostgreSQL's `updatedAt` optimistic locking works, but MongoDB offers a cleaner primitive: the **`version` field**.

```
1. Client creates resume → backend sets version: 1
2. User edits → client debounces 2s → PUT /resumes/:id { ...resumeJson, version: 1 }
3. Go handler executes:
   filter := bson.M{"_id": resumeID, "userId": userID, "version": 1}
   update := bson.M{"$set": updatedFields, "$inc": bson.M{"version": 1}, "$currentDate": bson.M{"updatedAt": true}}
   result, _ := collection.UpdateOne(ctx, filter, update)
   if result.MatchedCount == 0 → 409 Conflict
4. On success, backend returns the new version (2)
5. Client stores version 2 for the next save
```

This is a single atomic document update—no transaction needed. If two tabs save simultaneously, only one `UpdateOne` matches `version: 1`; the other returns `MatchedCount: 0`, and the handler responds `409` with the current server state. The client shows a "reload to continue" prompt rather than silently overwriting.

### Flow 2: GDPR Account Deletion (Application-Level Cascade)

MongoDB has **no `ON DELETE CASCADE`**. You must delete across collections explicitly, preferably inside a **multi-document transaction** (requires a replica set, which is standard on MongoDB Atlas and recommended for production).

Following the transactional erasure pattern, the Go handler:

```
1. Insert a document into deletion_requests (status: "pending") — audit trail
2. Start a transaction
3. Delete all resumes where userId matches
4. Delete all usage_events where userId matches
5. Delete subscription where userId matches
6. Delete user where _id matches
7. Mark deletion_request as "completed"
8. Commit transaction; on any error, abort and mark request "failed"
```

```go
func (h *Handler) deleteAccount(w http.ResponseWriter, r *http.Request) {
    userID := auth.UserIDFromContext(r.Context())
    session, _ := h.client.StartSession()
    defer session.EndSession(r.Context())

    _, err := session.WithTransaction(r.Context(), func(sc mongo.SessionContext) (interface{}, error) {
        if _, err := h.resumes.DeleteMany(sc, bson.M{"userId": userID}); err != nil {
            return nil, err
        }
        if _, err := h.usage.DeleteMany(sc, bson.M{"userId": userID}); err != nil {
            return nil, err
        }
        if _, err := h.subs.DeleteOne(sc, bson.M{"userId": userID}); err != nil {
            return nil, err
        }
        if _, err := h.users.DeleteOne(sc, bson.M{"_id": userID}); err != nil {
            return nil, err
        }
        return nil, h.deletions.InsertOne(sc, bson.M{
            "userId": userID, "status": "completed", "completedAt": time.Now(),
        })
    })
    if err != nil {
        http.Error(w, "deletion failed", http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusNoContent)
}
```

**Backups are the hard part.** Deleting from the live database does not remove data from recent backups. Document a backup retention window (e.g., 30 days) and a scrubbing procedure that runs within that window. GDPR allows deletion to propagate to backups within a "reasonable timeframe," but you must state it explicitly in your privacy policy.

### Flow 3: AI Proxy with Usage Metering

The Go handler is the **only** place that holds the AI provider's API key.

```
1. Authenticate + authorize (resume belongs to user, via ownership middleware)
2. Count usage_events for this user in the current billing period:
   count := usage.CountDocuments(ctx, bson.M{
       "userId": userID, "type": "AI_ENHANCE",
       "createdAt": bson.M{"$gte": periodStart},
   })
3. If plan == FREE and count >= limit → 402 Payment Required
4. Build prompt, call provider with server-held API key
5. Insert usage_events document with token metadata
6. Return enhanced text to client
```

**Rate limiting** should run **before** this handler. Use a Redis-backed token-bucket limiter—libraries like `nccapo/rate-limiter` provide `net/http` and Gin middleware and use Redis Lua scripts for atomicity across instances. AI endpoints deserve a tighter limit (e.g., 10 req/min per user) than CRUD endpoints (e.g., 120 req/min).

### Flow 4: Public Sharing Without Leaking Internal IDs

MongoDB's `_id` is an `ObjectId`—if you return it on a public endpoint, you leak the document's primary key. **Always use a separate `slug` field** for sharing.

```
1. User enables sharing → generate nanoid slug → update resume: { slug, isPublic: true }
2. Public request → GET /api/public/resumes/{slug}
3. Go handler queries by slug, projects only resume content:
   projection := bson.M{"userId": 0, "_id": 0, "passwordHash": 0}
4. If resume has a passwordHash, return 401 with { requiresPassword: true }
5. Client calls POST /verify with password → bcrypt compare → return resume
```

The public handler must use an **explicit projection** that excludes `userId`, `_id`, and any security fields. Do not rely on the client to ignore them.

---

## ⚙️ Cross-Cutting Concerns in Go

### JWT Authentication Middleware

Go's middleware pattern is function composition: a middleware takes an `http.Handler` and returns a new one. The auth middleware verifies the JWT from the `Authorization` header, extracts claims, and stores the user ID in the request context—this is the idiomatic Go way to pass authenticated identity downstream.

```go
func AuthMiddleware(secret []byte) func(http.Handler) http.Handler {
    return func(next http.Handler) http.Handler {
        return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
            authHeader := r.Header.Get("Authorization")
            if !strings.HasPrefix(authHeader, "Bearer ") {
                http.Error(w, "unauthorized", http.StatusUnauthorized)
                return
            }
            tokenStr := strings.TrimPrefix(authHeader, "Bearer ")
            token, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
                if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
                    return nil, fmt.Errorf("unexpected signing method")
                }
                return secret, nil
            })
            if err != nil || !token.Valid {
                http.Error(w, "invalid token", http.StatusUnauthorized)
                return
            }
            claims := token.Claims.(jwt.MapClaims)
            ctx := context.WithValue(r.Context(), "userID", claims["sub"].(string))
            next.ServeHTTP(w, r.WithContext(ctx))
        })
    }
}
```

**Algorithm whitelisting matters**: explicitly reject tokens signed with `none` or unexpected algorithms. Keep access-token TTLs short (15 minutes) and use refresh tokens for rotation.

### MongoDB Connection Management

The official Go driver (`go.mongodb.org/mongo-driver/v2/mongo`) automatically manages a connection pool per `Client` instance. The rules:

- **Create one `Client` at startup** and share it. Never create a client per request—that increases latency.
- **Set `MaxPoolSize` and `MinPoolSize`** explicitly. Defaults are `100` and `0`; for a small API, `MaxPoolSize: 50` and `MinPoolSize: 5` are reasonable starting points.
- **Use `context.WithTimeout` on every operation** (e.g., 5 seconds) so a slow query cannot exhaust the pool.
- **Use `SetPoolMonitor`** to log connection pool events in production—this is how you detect pool saturation before it becomes a user-facing outage.

### Rate Limiting

Use a **Redis-backed token-bucket limiter** applied at the route-group level. The limiter must be shared across all API replicas—in-memory limiting breaks the moment you scale horizontally. Key by `userId` for authenticated routes and by IP for auth routes. Return `429 Too Many Requests` with a `Retry-After` header.

### Stripe Webhook Verification

Stripe signs webhooks with HMAC-SHA256 using the `Stripe-Signature` header. **Verify against the raw request body**, not a parsed struct—the signature covers the exact bytes Stripe sent. In Go, use the official Stripe SDK's `webhook.ConstructEvent` with the raw body. The SDK also enforces a timestamp tolerance (default 300 seconds) to prevent replay attacks. Persist the event ID to make processing **idempotent**—Stripe retries webhooks, and you must not double-apply a subscription upgrade.

### Validation in Go

MongoDB will accept almost anything. Enforce shape in Go before writing:

- **Top-level resume fields:** required `userId`, `title`, `templateId`, `version`.
- **Section names:** whitelist against known JSON Resume sections.
- **Payload size:** reject resume bodies larger than **2 MB** using `http.MaxBytesReader`.
- **Item IDs:** validate that every array item has a non-empty `id` (UUID format).

Return structured validation errors (`{ "error": { "code": "INVALID_FIELD", "field": "title" } }`) so the Next.js editor can highlight the exact field.

---

## 📦 Recommended Go Stack (Concrete)

| Layer                    | Choice                                                             | Why                                                                                                          |
| ------------------------ | ------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------ |
| **Router**         | **Chi** or stdlib `ServeMux`                               | Chi gives route groups and middleware stacking with minimal abstraction; stdlib is sufficient for small APIs |
| **MongoDB Driver** | `go.mongodb.org/mongo-driver/v2/mongo`                           | Official driver with built-in pooling and transactions                                                       |
| **JWT**            | `github.com/golang-jwt/jwt/v5`                                   | Standard, actively maintained                                                                                |
| **Redis**          | `github.com/redis/go-redis/v9`                                   | Standard Go Redis client; compatible with rate-limiter libraries                                             |
| **Rate Limiting**  | `github.com/nccapo/rate-limiter` or `github.com/ulule/limiter` | Redis-backed token bucket with middleware                                                                    |
| **Payments**       | `github.com/stripe/stripe-go/v82`                                | Official SDK with webhook verification                                                                       |
| **Validation**     | `github.com/go-playground/validator/v10`                         | Struct-tag validation for request bodies                                                                     |
| **Config**         | `github.com/caarlos0/env/v11`                                    | Environment-based config (no `.env` files in production)                                                   |
| **Logging**        | `log/slog` (stdlib)                                              | Structured JSON logs with request IDs                                                                        |
| **Deployment**     | Docker on Fly.io / Render / a VPS                                  | Go compiles to a single binary; a 20 MB image is realistic                                                   |

**Project layout:**

```
/cmd/api/main.go          # entrypoint: config, Mongo client, Redis, router
/internal/auth/           # JWT middleware, register/login handlers
/internal/resume/         # resume handlers, repository, models
/internal/ai/             # AI proxy, provider adapters, metering
/internal/billing/        # Stripe checkout + webhook handler
/internal/account/        # GDPR export/delete
/internal/platform/       # Mongo client, Redis client, config, logger
```

---

## ✅ Go + MongoDB Production-Readiness Checklist

- [ ] **One `mongo.Client`** created at startup and shared across all handlers.
- [ ] **`MaxPoolSize` and `MinPoolSize`** explicitly configured; pool monitor logs saturation.
- [ ] **Every MongoDB operation** uses `context.WithTimeout` (e.g., 5 s).
- [ ] **Ownership middleware** runs on every `/resumes/{id}` route; returns `404` (not `403`) on mismatch.
- [ ] **Optimistic concurrency** via `version` field in `UpdateOne` filter; returns `409` on conflict.
- [ ] **GDPR deletion** uses a multi-document transaction and writes a `deletion_requests` audit record.
- [ ] **Backup retention** is documented; deletion propagates to backups within the stated window.
- [ ] **JWT middleware** whitelists signing algorithms; access tokens expire in ≤15 minutes.
- [ ] **Stripe webhook** verifies against the **raw body** and enforces timestamp tolerance.
- [ ] **Rate limiting** is Redis-backed and shared across replicas.
- [ ] **Public share endpoint** uses an explicit projection excluding `_id`, `userId`, and password hashes.
- [ ] **Resume payloads** are capped at 2 MB with `http.MaxBytesReader`.
- [ ] **Every array item** in sections has a stable client-generated `id`.
- [ ] **Structured logging** includes `requestID`, hashed `userID`, route, status, and latency.
- [ ] **Health endpoint** pings MongoDB (`client.Ping`) and Redis before returning `200`.

The Go + MongoDB combination removes the ORM layer entirely—you write the queries, and you own the integrity guarantees that Prisma previously gave you for free. That is more code, but it is also more predictable: every cascade, every concurrency check, and every projection is visible in your handlers rather than hidden in a migration file. For a resume builder where data integrity and privacy are the product, that visibility is an advantage.

git ppush
