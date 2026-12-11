# Event Management & Ticket Booking API

Assessment 4: Go, Gin, PostgreSQL and Ent ORM.

A REST API for managing venues and events, registering attendees and booking tickets. Bookings run in database transactions with row locking, so an event can never be overbooked, even when many users book at the same moment.

| | |
|---|---|
| Language | Go 1.22+ |
| HTTP framework | Gin |
| ORM | Ent (`entgo.io/ent`), code generation and auto-migration |
| Database | PostgreSQL 14+ (tested on 16) |
| Architecture | Handler → Service → Repository → Model, connected through interfaces |

---

## 1. Architecture

```
 Client (Postman / curl)
        │  JSON over HTTP
        ▼
 ┌──────────────┐  internal/router    routes, middleware, 404/405, panic recovery
 │   Handler    │  internal/handler   bind + validate JSON, call service, write status code
 └──────┬───────┘                     (no business rules, never touches Ent)
        │ service.EventService, service.BookingService ... (interfaces)
        ▼
 ┌──────────────┐  internal/service   ALL business rules: capacity checks, availability,
 │   Service    │                     date rules, duplicate email, transactions
 └──────┬───────┘                     (never imports Gin or Ent)
        │ repository.Store, repository.EventRepository ... (interfaces)
        ▼
 ┌──────────────┐  internal/repository/entrepo   ALL database access with Ent:
 │  Repository  │                     predicates, eager loading, FOR UPDATE, aggregates
 └──────┬───────┘
        ▼
   PostgreSQL

 Model (internal/model): Venue, Event, Attendee, Booking, filters and pages,
 shared by every layer. Domain errors (internal/apperr) also cross every layer.
```

The four rules from the training are followed:

1. **Each layer has one job.** Handlers speak HTTP, services decide, repositories store.
2. **Calls only go down.** Handler → Service → Repository.
3. **Lower layers never import upper ones.** `service` has no Gin import; `handler` has no Ent import.
4. **Layers talk through interfaces.** Handlers depend on `service.XxxService`; services depend on `repository.Store`. Because of this, the service layer is unit-tested with an in-memory store (`internal/repository/memory`) instead of PostgreSQL.

### Errors flow up, and are mapped to HTTP in one place

```
Repository: ent.IsNotFound / pq unique_violation ...  →  apperr.NotFound / apperr.Conflict
Service:    business rule broken                       →  apperr.Conflict("SOLD_OUT", ...)
Handler:    writeError()  →  400 / 404 / 409 / 500 + one JSON error format
```

SQL text and stack traces are logged on the server and never sent to the client.

### Project layout

```
event-booking/
├── cmd/
│   ├── server/main.go          # starts the API (auto-migrates on start)
│   └── migrate/main.go         # applies migrations, or prints the SQL (-dry-run)
├── ent/
│   ├── generate.go             # go:generate directive (feature: sql/lock)
│   └── schema/                 # ← the only Ent files written by hand
│       ├── mixin.go            # created_at / updated_at mixin
│       ├── venue.go  event.go  attendee.go  booking.go
├── internal/
│   ├── config/                 # environment variables
│   ├── database/               # Ent client on PostgreSQL + migrations
│   ├── model/                  # shared structs (Model layer)
│   ├── apperr/                 # domain error type
│   ├── repository/
│   │   ├── repository.go       # interfaces (Store, VenueRepository, ...)
│   │   ├── entrepo/            # Ent implementation (PostgreSQL)
│   │   └── memory/             # in-memory implementation used by tests
│   ├── service/                # business logic + unit tests
│   ├── handler/                # Gin handlers, request DTOs, validation, errors
│   └── router/                 # route table
├── db/                         # plain-SQL version of the schema, seed data, required queries
├── docs/                       # ER diagram (Graphviz png/svg/dot + Mermaid .mmd/png), sql-verification.txt
├── postman/                    # Postman collection (68 requests)
├── scripts/demo.sh             # curl walkthrough for screenshots
├── screenshots/                # put your API screenshots here
├── Makefile  .env.example
```

---

## 2. Setup

### Prerequisites

- Go 1.22 or newer
- PostgreSQL 14+ (local install; pgAdmin optional for viewing data)

### Step 1: Create the database

Using pgAdmin: right-click **Databases → Create → Database**, name it `event_booking`.

Or using psql:

```bash
psql -U postgres -f db/01_create_database.sql
```

### Step 2: Generate Ent code and download modules

If the repository already contains the generated Ent code (folders such as `ent/event/`, `ent/migrate/` and the file `ent/client.go`), you can skip `go generate` and just run `go mod download`. Otherwise:

```bash
go generate ./ent        # creates ent/client.go, ent/event/, ent/migrate/ ... from ent/schema
go mod tidy              # downloads gin, ent, lib/pq and writes go.sum
```

Run `go generate ./ent` again whenever you change a file in `ent/schema/`.

> **Troubleshooting:** if `go generate ./ent` fails with
> `golang.org/x/tools/internal/tokeninternal ... invalid array length -delta * delta`,
> your Go version is newer than the `golang.org/x/tools` that Ent pulled in. Update both and retry:
>
> ```bash
> go get entgo.io/ent@latest
> go get golang.org/x/tools@latest
> go generate ./ent
> go mod tidy
> ```

The generated files in `ent/` (everything except `ent/schema/` and `ent/generate.go`) are part of the submission: commit them, don't ignore them.

### Step 3: Configure (optional)

Defaults assume user `postgres` with password `postgres`. If yours differ, set `DATABASE_URL` in the terminal before running the app (replace `YOUR_PASSWORD`):

Windows PowerShell:

```powershell
$env:DATABASE_URL="host=localhost port=5432 user=postgres password=YOUR_PASSWORD dbname=event_booking sslmode=disable timezone=UTC"
```

Linux / macOS:

```bash
export DATABASE_URL="host=localhost port=5432 user=postgres password=YOUR_PASSWORD dbname=event_booking sslmode=disable timezone=UTC"
```

The variable lasts only for that terminal window; set it again in a new one. All settings (see `.env.example`):

| Variable | Default | Meaning |
|---|---|---|
| `PORT` | `8080` | HTTP port |
| `DATABASE_URL` | `host=localhost port=5432 user=postgres password=postgres dbname=event_booking sslmode=disable timezone=UTC` | PostgreSQL DSN |
| `APP_TIMEZONE` | `Asia/Kolkata` | Time zone in which `start_time` / `end_time` (HH:MM) are given |
| `AUTO_MIGRATE` | `true` | Run Ent migrations on server start |
| `GIN_MODE` | `debug` | `debug` or `release` |

### Step 4: Migrate and run

```bash
go run ./cmd/migrate -dry-run   # optional: shows the SQL Ent would run (only the changes;
                                #  on an empty database this is the full CREATE TABLE SQL)
go run ./cmd/migrate            # creates tables, FKs, indexes, CHECK constraints
go run ./cmd/server             # http://localhost:8080  (also migrates on start)
```

The server is ready when it prints `listening on :8080`. Open `http://localhost:8080/health` in a browser: it should show `{"status":"ok"}`. Then refresh **event_booking → Schemas → public → Tables** in pgAdmin to see the 4 tables.

### Step 5: Test

```bash
go test ./internal/...          # service-layer unit tests (no database needed)
./scripts/demo.sh               # optional curl walkthrough (bash: Linux, macOS or Git Bash on Windows)
```

Then import `postman/EventBooking.postman_collection.json` into Postman and run it with the **Collection Runner**. Requests run top to bottom, capture IDs into collection variables, and assert the expected status codes. Requests named `FAIL - ...` demonstrate error handling.

---

### PostgreSQL database setup

| File | Purpose |
|---|---|
| `db/01_create_database.sql` | Creates the `event_booking` database |
| `db/02_schema.sql` | The full schema as plain SQL: tables, primary and foreign keys, NOT NULL, UNIQUE, CHECK and DEFAULT constraints, indexes |
| `db/03_seed.sql` | Optional sample data for trying the SQL queries in psql/pgAdmin |
| `db/04_book_ticket.sql` | The booking transaction written as plain SQL |
| `db/05_required_queries.sql` | The 7 required queries (section 11 of the assessment) as SQL |
| `internal/database/database.go` | Connects the app to PostgreSQL (`Open`) |
| `internal/config/config.go` | Reads `DATABASE_URL` and the other settings |

You do **not** need to run `02_schema.sql` for the app: the Ent migration below creates the same tables. The SQL files are there to review the design and to run the required queries directly.

### Database migration implementation

Migrations are generated from the Ent schemas in `ent/schema/`. Ent compares the schemas with the live database and creates or alters tables, columns, indexes, foreign keys and CHECK constraints so they match.

| Where | What it does |
|---|---|
| `internal/database/database.go` → `Migrate()` | Calls `client.Schema.Create(ctx, migrate.WithDropIndex(true), migrate.WithForeignKeys(true))` |
| `internal/database/database.go` → `WriteMigrationSQL()` | Calls `client.Schema.WriteTo(...)` to print the SQL without running it |
| `cmd/migrate/main.go` | Command-line tool for migrations |
| `cmd/server/main.go` | Runs `Migrate()` automatically on start-up (turn off with `AUTO_MIGRATE=false`) |

```bash
go run ./cmd/migrate             # apply migrations
go run ./cmd/migrate -dry-run    # print the SQL only
```

`-dry-run` prints only what still needs to change. On a database that is already up to date it prints nothing; on an empty database it prints every `CREATE TABLE`.

To change the database: edit a file in `ent/schema/`, run `go generate ./ent`, then `go run ./cmd/migrate`.

---

## 3. API documentation

Base URL: `http://localhost:8080/api/v1`. All bodies are JSON (`Content-Type: application/json`).
Dates use `YYYY-MM-DD`. Event `start_time` / `end_time` use `HH:MM` (24h, in `APP_TIMEZONE`) in both requests and responses; each event also returns its `timezone`. Audit timestamps (`created_at`, `booking_date`, ...) are ISO 8601 in UTC.

### Venues

| Method | Path | Description | Success |
|---|---|---|---|
| POST | `/venues` | Create a venue | 201 |
| GET | `/venues?search=&page=&limit=` | List venues (search by name) | 200 |
| GET | `/venues/:id` | Venue details | 200 |
| PUT | `/venues/:id` | Update a venue | 200 |
| DELETE | `/venues/:id` | Delete a venue (only if it has no events) | 204 |

```json
POST /api/v1/venues
{ "name": "Grand Hall", "address": "MG Road, Kochi", "max_capacity": 500 }
```

### Events

| Method | Path | Description | Success |
|---|---|---|---|
| POST | `/events` | Create an event | 201 |
| GET | `/events` | List, search and filter events (see query params) | 200 |
| GET | `/events/:id` | Event details, with the venue eager-loaded | 200 |
| PUT | `/events/:id` | Update an event | 200 |
| DELETE | `/events/:id` | Delete an event (only if no confirmed bookings) | 204 |
| GET | `/events/:id/bookings?status=&page=&limit=` | All bookings for this event | 200 |

Query parameters for `GET /events`:

| Param | Example | Meaning |
|---|---|---|
| `search` | `golang` | Name contains (case-insensitive) |
| `date` | `2026-12-20` | Exact event date |
| `from`, `to` | `2026-12-01` | Date range (inclusive) |
| `status` | `scheduled` | `scheduled`, `cancelled` or `completed` |
| `venue_id` | `3` | Events at one venue |
| `available` | `true` | Only events with tickets left |
| `sort` | `-event_date,name` | Sort by `event_date`, `start_time`, `name`, `available_tickets`, `total_tickets`, `created_at`; prefix `-` for descending. Unknown fields → 400 |
| `page`, `limit` | `1`, `10` | Pagination (limit at most 100) |

```json
POST /api/v1/events
{
  "name": "GoLang Kochi Meetup",
  "description": "Monthly Go community meetup",
  "event_date": "2026-12-20",
  "start_time": "18:00",
  "end_time": "21:00",
  "venue_id": 1,
  "total_tickets": 100
}
```

```json
201 Created
{
  "id": 1,
  "name": "GoLang Kochi Meetup",
  "description": "Monthly Go community meetup",
  "event_date": "2026-12-20",
  "start_time": "18:00",
  "end_time": "21:00",
  "timezone": "Asia/Kolkata",
  "venue_id": 1,
  "venue": { "id": 1, "name": "Grand Hall", "address": "MG Road, Kochi", "max_capacity": 500, "...": "..." },
  "total_tickets": 100,
  "available_tickets": 100,
  "booked_tickets": 0,
  "status": "scheduled",
  "created_at": "...", "updated_at": "..."
}
```

`available_tickets` is set by the server (equal to `total_tickets` on create). On update, `available_tickets = new total_tickets - tickets already booked`. Setting `"status": "cancelled"` on an event cancels all of its confirmed bookings in the same transaction.

### Attendees

| Method | Path | Description | Success |
|---|---|---|---|
| POST | `/attendees` | Register an attendee | 201 |
| GET | `/attendees?search=&page=&limit=` | List attendees (search by name or email) | 200 |
| GET | `/attendees/:id` | Attendee details | 200 |
| PUT | `/attendees/:id` | Update an attendee | 200 |
| GET | `/attendees/:id/bookings?status=&page=&limit=` | All bookings made by this attendee | 200 |

```json
POST /api/v1/attendees
{ "name": "Asha Nair", "email": "asha@mail.com", "phone_number": "+919876543210" }
```

Emails are trimmed and lower-cased before saving, so `Asha@Mail.com` and `asha@mail.com` count as the same email.

### Bookings

| Method | Path | Description | Success |
|---|---|---|---|
| POST | `/bookings` | Book tickets | 201 |
| GET | `/bookings?event_id=&attendee_id=&status=&page=&limit=` | List bookings | 200 |
| GET | `/bookings/:id` | Booking details, with attendee and event eager-loaded | 200 |
| PATCH | `/bookings/:id` | Cancel a booking (body `{"status": "cancelled"}`) and restore the tickets | 200 |

```json
POST /api/v1/bookings
{ "attendee_id": 1, "event_id": 1, "number_of_tickets": 3 }

PATCH /api/v1/bookings/7
{ "status": "cancelled" }
```

The URL names the resource and the body says what changes, so the API has no verbs in its URLs. Only `"cancelled"` is accepted; a booking is confirmed by creating it.

### Required queries (section 11)

| Requirement | Endpoint |
|---|---|
| List all upcoming events | `GET /reports/upcoming-events` |
| Find events with available tickets | `GET /reports/events-with-available-tickets` |
| Find all bookings for a particular event | `GET /events/:id/bookings` |
| Find all bookings made by an attendee | `GET /attendees/:id/bookings` |
| Total tickets booked for each event | `GET /reports/tickets-per-event` |
| Events that have reached full capacity | `GET /reports/full-events` |
| Attendees who booked the maximum number of tickets | `GET /reports/top-attendees` (ties are all returned) |

The same queries are written as plain SQL in `db/05_required_queries.sql`.

### Paginated list format

```json
{
  "data": [ { "...": "..." } ],
  "pagination": { "page": 1, "limit": 10, "total": 42, "total_pages": 5 }
}
```

### Error format (every endpoint)

```json
{
  "error": {
    "code": "VALIDATION_FAILED",
    "message": "one or more fields are invalid",
    "fields": { "email": "email must be a valid email address" }
  }
}
```

### Status codes

| Code | When | Example `error.code` values |
|---|---|---|
| 200 OK | Read or update succeeded | |
| 201 Created | Resource created (`Location` header is set) | |
| 204 No Content | Deleted | |
| 400 Bad Request | Invalid input | `VALIDATION_FAILED`, `EMPTY_BODY`, `MALFORMED_JSON`, `INVALID_TYPE`, `UNKNOWN_FIELD`, `INVALID_ID`, `INVALID_QUERY`, `INVALID_REFERENCE` (venue, attendee or event id does not exist), and business rules: `CAPACITY_EXCEEDS_VENUE`, `CAPACITY_BELOW_BOOKED`, `CAPACITY_BELOW_EVENT_TICKETS`, `EVENT_IN_PAST` |
| 404 Not Found | Resource or route does not exist | `NOT_FOUND`, `ROUTE_NOT_FOUND` |
| 405 Method Not Allowed | Wrong method on a known path | `METHOD_NOT_ALLOWED` |
| 409 Conflict | Request conflicts with current state | `DUPLICATE_EMAIL`, `DUPLICATE_VENUE`, `SOLD_OUT`, `INSUFFICIENT_TICKETS`, `EVENT_NOT_OPEN`, `EVENT_ALREADY_STARTED`, `BOOKING_ALREADY_CANCELLED`, `VENUE_HAS_EVENTS`, `EVENT_HAS_BOOKINGS` |
| 500 Internal Server Error | Unexpected failure (details only in server log) | `INTERNAL_ERROR` |

---

## 4. Validation

Validation runs in two places, as taught in the training:

1. **Handler (input shape):** Gin `binding` tags (`required`, `email`, `gt=0`, `max`, `oneof`, custom phone rule) plus precise JSON decoding errors: empty body, malformed JSON, wrong data types and unknown fields.
2. **Service (business rules):** dates and times are real and correctly ordered, the event is in the future, the venue exists and is large enough, the attendee and event exist, tickets are available, and the email is not already registered.

The database is the final safety net: NOT NULL, UNIQUE, CHECK and FOREIGN KEY constraints.

| Requirement | Where it is enforced |
|---|---|
| Required fields | `binding:"required"` + service `requireString` + NOT NULL |
| Invalid email | `binding:"email"` + service regex + Ent `Match()` |
| Invalid event dates | Service parses `YYYY-MM-DD` / `HH:MM` (rejects `2026-02-30`), `end_time > start_time` (also a CHECK), event must be in the future |
| Negative ticket quantities | `binding:"gt=0"` + service + Ent `Positive()` + CHECK `number_of_tickets > 0` |
| Invalid venue / attendee references | Service looks them up → 400 `INVALID_REFERENCE`; FK constraints |
| Booking more than available | Service check under row lock + guarded UPDATE + CHECK `available_tickets >= 0` |
| Duplicate attendee emails | Service check → 409, plus UNIQUE index (also catches two parallel requests) |
| Empty or malformed JSON | `EMPTY_BODY`, `MALFORMED_JSON` with the byte position |
| Incorrect data types | `INVALID_TYPE`, e.g. `total_tickets must be of type number, got string` |

---

## 5. Database design

![ER diagram](docs/er-diagram.png)

The same diagram in Mermaid (GitHub renders this block as a picture; the source is `docs/er-diagram.mmd`, and a rendered copy is `docs/er-diagram-mermaid.png`):

```mermaid
erDiagram
    VENUES ||--o{ EVENTS : hosts
    EVENTS ||--o{ BOOKINGS : has
    ATTENDEES ||--o{ BOOKINGS : makes

    VENUES {
        bigint id PK
        varchar name UK "NOT NULL"
        varchar address "NOT NULL"
        bigint max_capacity "CHECK > 0"
        timestamptz created_at
        timestamptz updated_at
    }
    EVENTS {
        bigint id PK
        varchar name "NOT NULL, indexed"
        text description
        date event_date "NOT NULL"
        timestamptz start_time "NOT NULL"
        timestamptz end_time "CHECK end > start"
        bigint venue_id FK "NOT NULL"
        bigint total_tickets "CHECK > 0"
        bigint available_tickets "CHECK 0..total"
        varchar status "scheduled/cancelled/completed"
        timestamptz created_at
        timestamptz updated_at
    }
    ATTENDEES {
        bigint id PK
        varchar name "NOT NULL"
        varchar email UK "NOT NULL"
        varchar phone_number "NOT NULL"
        timestamptz registered_at
        timestamptz created_at
        timestamptz updated_at
    }
    BOOKINGS {
        bigint id PK
        bigint attendee_id FK "NOT NULL"
        bigint event_id FK "NOT NULL"
        bigint number_of_tickets "CHECK > 0"
        timestamptz booking_date
        varchar status "confirmed/cancelled"
        timestamptz cancelled_at "NULL"
        timestamptz created_at
        timestamptz updated_at
    }
```

| Relationship | Type | Foreign key | On delete |
|---|---|---|---|
| Venue hosts Events | 1 : N | `events.venue_id → venues.id` | RESTRICT |
| Event has Bookings | 1 : N | `bookings.event_id → events.id` | CASCADE (the service only allows deleting events without confirmed bookings) |
| Attendee makes Bookings | 1 : N | `bookings.attendee_id → attendees.id` | RESTRICT |

Attendee ↔ Event is a many-to-many relationship. **Booking** is the junction table, and it has its own data (ticket count, status, date).

**Constraints**

- PRIMARY KEY on every `id` (BIGINT identity)
- NOT NULL on all required columns
- UNIQUE: `attendees.email`, `venues.name`
- CHECK: `max_capacity > 0`, `total_tickets > 0`, `0 <= available_tickets <= total_tickets`, `end_time > start_time`, valid status values, `number_of_tickets > 0`, and `cancelled_at` is set if and only if the status is cancelled
- DEFAULT: `CURRENT_TIMESTAMP` on timestamps, `'scheduled'` / `'confirmed'` on status, `''` on description

**Data types:** `DATE` for the event date, `TIMESTAMPTZ` for times, `VARCHAR(n)` for bounded text, `TEXT` for the description, `BIGINT` for counts and ids.

**Indexes**

| Index | Used by |
|---|---|
| `events(event_date, status)` | Filter by date and status, upcoming events |
| `events(name)` | Search by name |
| `events(venue_id)`, `bookings(attendee_id)`, `bookings(event_id, status)` | FK joins, bookings per event / attendee, ticket totals |
| UNIQUE `attendees(email)`, `venues(name)` | Duplicate checks |

`db/02_schema.sql` contains the same schema as plain SQL. `go run ./cmd/migrate -dry-run` shows the exact SQL Ent produces.

---

## 6. Ent ORM: where each requirement is covered

| Requirement | Where |
|---|---|
| Schemas for all entities | `ent/schema/venue.go`, `event.go`, `attendee.go`, `booking.go` |
| Fields and validation | `NotEmpty()`, `MaxLen()`, `Positive()`, `NonNegative()`, `Match(regexp)`, `Unique()`, `Enum().Values()`, `Default()`, `Optional().Nillable()`, `Immutable()` |
| Mixins | `TimeMixin` adds `created_at` / `updated_at` to every table |
| SQL annotations | `entsql.Checks(...)` (CHECK), `entsql.DefaultExpr("CURRENT_TIMESTAMP")`, `entsql.OnDelete(...)`, `SchemaType` for `date` / `varchar(n)` |
| Generate code | `go generate ./ent` (with feature `sql/lock` for `ForUpdate()`) |
| Connect to PostgreSQL | `internal/database/database.go` (`sql.Open("postgres")` + `entsql.OpenDB`) |
| Migrations | `client.Schema.Create(...)` on start-up and in `cmd/migrate`; `Schema.WriteTo` for a dry run |
| CRUD | `internal/repository/entrepo/*_repo.go`: `Create()`, `Get()`, `Query()`, `UpdateOneID()`, `DeleteOneID()` |
| Edges | `edge.To("events")` / `edge.From("venue").Ref("events").Field("venue_id")`, and the same pattern for bookings |
| Predicates | `event.NameContainsFold`, `event.EventDateGTE`, `event.StatusEQ`, `event.AvailableTicketsGT`, `attendee.Or(...)`, `booking.EventID(...)` ... |
| Eager loading | `WithVenue()`, `WithAttendee()`, `WithEvent(func(q){ q.WithVenue() })` |
| Aggregation | `GroupBy(booking.FieldEventID).Aggregate(ent.Sum(...), ent.Count())` |
| Transactions | `client.Tx(ctx)` → `tx.Client()` in `entrepo.Store.WithTx` |

---

## 7. Transactions and overbooking prevention

`BookingService.Book` runs inside `store.WithTx(...)`:

```
BEGIN
  1. SELECT attendee                                   → 400 INVALID_REFERENCE if missing
  2. SELECT * FROM events WHERE id = $1 FOR UPDATE     → row lock: parallel bookings for
                                                          this event wait here, one at a time
  3. status = scheduled? starts in the future? enough tickets?   → 409 with a clear reason
  4. UPDATE events SET available_tickets = available_tickets - n
       WHERE id = $1 AND available_tickets >= n        → guarded: 0 rows = conflict
  5. INSERT INTO bookings (...)
COMMIT     (any error in 1-5 → ROLLBACK; nothing is half-done)
```

There are three layers of protection against overbooking:

1. The **row lock** (`ForUpdate()`) makes concurrent bookings for the same event take turns.
2. The **guarded UPDATE** never decrements below the requested amount.
3. The **CHECK constraint** `available_tickets >= 0` rejects any write that would go negative.

**Cancellation** runs in one transaction too: lock the booking, reject it if already cancelled, lock the event, add the tickets back (CHECK `available_tickets <= total_tickets` guards this step), and set `status = cancelled` with `cancelled_at`.

**Transaction failures:** `WithTx` rolls back on any error or panic and reports a failed rollback or commit as a 500. Serialization failures and deadlocks (`40001`, `40P01`) become `409 CONCURRENT_UPDATE` so the client can retry. A service-layer test (`TestBookingRollsBackOnFailure`) makes the booking insert fail after the tickets were taken and checks that availability is unchanged.

**Verified on PostgreSQL 16:** 40 separate `psql` sessions running one-ticket booking transactions at the same time against an event with 10 tickets produced exactly 10 bookings and 0 remaining tickets (see `db/04_book_ticket.sql` for the SQL and `docs/sql-verification.txt` for the log).

---

## 8. Tests

Testing is done at three levels:

| Level | What | How to run |
|---|---|---|
| Unit tests | Service layer business logic, using an in-memory store (no database needed) | `go test ./internal/service/ -v` |
| API tests | All endpoints, success and error cases: 68 Postman requests, each with status-code checks | Postman: import `postman/EventBooking.postman_collection.json` and run the collection with the Collection Runner |
| Database checks | Constraints reject bad data; the booking transaction and the 7 required queries return correct results | Run the scripts in `db/` with psql or pgAdmin |

### Unit tests

```bash
go test ./internal/service/ -v
```

| Test | Checks |
|---|---|
| `TestEventCreateSetsAvailableAndTimes` | available = total; 18:00 IST is stored as 12:30 UTC |
| `TestEventValidation` | missing name, invalid date, invalid time, end before start, negative tickets, bad status, past date, unknown venue, capacity above venue |
| `TestAttendeeValidationAndDuplicateEmail` | email normalisation, duplicate email (case-insensitive), invalid email, all required fields |
| `TestBookingDecrementsAndCancelRestores` | booking reduces availability, cancel restores it, double cancel is rejected |
| `TestBookingRules` | more than available, negative quantity, invalid attendee or event, sold out, full-events report |
| `TestBookingRollsBackOnFailure` | a failed insert rolls back the ticket decrement |
| `TestEventUpdateKeepsBookedTickets` | capacity cannot drop below booked tickets; delete blocked by bookings |
| `TestVenueRules` | duplicate name, capacity below an event's tickets, delete blocked by events, 404 |
| `TestTopAttendeesReturnsTies` | maximum-tickets query returns every tied attendee |
| `TestBusinessRuleErrorsAre400` | business-rule failures map to 400, not 422 |
| `TestBookingResponseHasLocalTimes` | booking responses show event times as `HH:MM` |
| `TestCancellingEventCancelsBookings` | cancelling an event cancels its bookings, restores tickets, blocks new bookings |
| `TestEventSortValidation` | allowed sort fields work, unknown ones are rejected |

### How each layer is tested

| Layer | Tested by |
|---|---|
| Handler (HTTP endpoints, status codes, JSON errors) | Postman collection |
| Service (business logic) | Go unit tests |
| Repository and database (Ent, PostgreSQL, transactions) | Postman collection and the SQL scripts in `db/` |

---

## 9. Screenshots

All screenshots are in the `screenshots/` folder.

### Successful requests

| File | Shows | Status |
|---|---|---|
| [01-create-venue-201.png](screenshots/01-create-venue-201.png) | Create a venue | 201 |
| [02-create-event-201.png](screenshots/02-create-event-201.png) | Create an event | 201 |
| [03-list-events-search-filter-200.png](screenshots/03-list-events-search-filter-200.png) | List events with search, filters and pagination | 200 |
| [04-register-attendee-201.png](screenshots/04-register-attendee-201.png) | Register an attendee | 201 |
| [05-book-tickets-201.png](screenshots/05-book-tickets-201.png) | Book tickets | 201 |
| [06-cancel-booking-200.png](screenshots/06-cancel-booking-200.png) | Cancel a booking (tickets restored) | 200 |
| [07-report-tickets-per-event-200.png](screenshots/07-report-tickets-per-event-200.png) | Report: total tickets booked per event | 200 |

### Failed requests

| File | Shows | Status |
|---|---|---|
| [08-duplicate-email-409.png](screenshots/08-duplicate-email-409.png) | Duplicate attendee email | 409 |
| [09-overbooking-409.png](screenshots/09-overbooking-409.png) | Booking more tickets than available | 409 |
| [10-invalid-email-400.png](screenshots/10-invalid-email-400.png) | Invalid email address | 400 |
| [11-missing-required-fields-400.png](screenshots/11-missing-required-fields-400.png) | Missing required fields | 400 |
| [12-malformed-json-400.png](screenshots/12-malformed-json-400.png) | Malformed JSON | 400 |
| [13-wrong-data-type-400.png](screenshots/13-wrong-data-type-400.png) | Incorrect data type | 400 |
| [14-capacity-exceeds-venue-400.png](screenshots/14-capacity-exceeds-venue-400.png) | Event tickets exceed venue capacity | 400 |

### Test runs and database

| File | Shows |
|---|---|
| [15a-postman-runner-summary.png](screenshots/15a-postman-runner-summary.png) | Postman Collection Runner results (part 1 of 5) |
| [15b-postman-runner-summary.png](screenshots/15b-postman-runner-summary.png) | Postman Collection Runner results (part 2 of 5) |
| [15c-postman-runner-summary.png](screenshots/15c-postman-runner-summary.png) | Postman Collection Runner results (part 3 of 5) |
| [15d-postman-runner-summary.png](screenshots/15d-postman-runner-summary.png) | Postman Collection Runner results (part 4 of 5) |
| [15e-postman-runner-summary.png](screenshots/15e-postman-runner-summary.png) | Postman Collection Runner results (part 5 of 5) |
| [16-pgadmin-tables.png](screenshots/16-pgadmin-tables.png) | The 4 tables in pgAdmin |
| [17-pgadmin-constraints.png](screenshots/17-pgadmin-constraints.png) | Keys and constraints of the events table |
| [18-migrate-dry-run-and-go-test.png](screenshots/18-migrate-dry-run-and-go-test.png) | Migration SQL and unit tests passing |

---

## 10. Design notes

- **Times:** clients send and receive `start_time` / `end_time` as `HH:MM` in `APP_TIMEZONE` (default Asia/Kolkata), and every event response includes `timezone`. Internally they are stored as full `TIMESTAMPTZ` values, so the database itself can enforce `end_time > start_time` and the service can tell whether an event has started. Events that cross midnight are not supported.
- **Status codes** stay within the set taught in training: 200, 201, 204, 400, 404, 409, 500 (plus 405 for a wrong method). Valid input that breaks a business rule (e.g. more tickets than the venue holds) is a 400 with a specific `error.code`, so the client still knows exactly which rule failed.
- **Booked tickets** are `total_tickets - available_tickets`. The tickets-per-event report also sums confirmed bookings, so you can check that both numbers agree.
- **Event status:** new events start as `scheduled`. Only scheduled events in the future accept bookings. Cancelled and completed events cannot be booked, and bookings cannot be cancelled after an event has started.
- **Deleting:** a venue with events and an event with confirmed bookings cannot be deleted (409). There is no delete endpoint for attendees, and the database also blocks deleting an attendee who has bookings (ON DELETE RESTRICT). This keeps the booking history consistent.
- **Goroutines and channels** are not used anywhere in the project, since they are outside this assessment. Safety when many users book at once comes from PostgreSQL itself: transactions, row locks and constraints.
