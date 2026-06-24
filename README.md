# Group A — Lesson-Progress HTTP Service (Go)

## What This Is

A lightweight HTTP service written in Go that solves two core problems for a mobile-first learning platform:

- **P1. Lost position** — remembers the exact slide a learner is on per user and lesson, restores it on any device, and clears it cleanly when the lesson is marked complete.
- **P2. Reliable state under unreliable clients** — all writes are idempotent and safe under concurrent requests, so retries and replays from mobile clients never corrupt state or revoke a certificate.

---

## Project Structure

```
service/
├── main.go                     # Entry point, routing, environment config
├── go.mod                      # Module: github.com/tdnshah/mlacademy/service
├── courses/
│   └── loader.go               # Loads and indexes courses.json into a map
├── models/
│   └── requests.go             # Request/response structs (JSON tags)
├── store/
│   ├── store.go                # Store interface — the persistence boundary
│   ├── memory.go               # MemStore: thread-safe in-memory implementation
│   └── memory_test.go          # 8 unit tests for the store layer
└── handlers/
    ├── helpers.go              # writeJSON, writeError, decodeJSON
    ├── progress.go             # POST /progress/slide and POST /progress/complete
    ├── resume.go               # GET /resume/{userId}/{courseId}/{lessonNumber}
    ├── course.go               # GET /course/{userId}/{courseId}
    └── handlers_test.go        # Integration/acceptance tests for handlers
```

---

## Prerequisites

- Go 1.21 or later
- No external dependencies — standard library only

---

## Running the Service

```bash
cd service
go run .
```

The server starts on `http://localhost:8080` by default.

**Environment variables:**

| Variable      | Default                                   | Purpose                                |
|---------------|-------------------------------------------|----------------------------------------|
| `COURSES_FILE`| `../assignment-files/courses.json`        | Path to the courses JSON data file     |
| `ADDR`        | `:8080`                                   | Listen address                         |

**Example with custom path:**

```bash
COURSES_FILE=/absolute/path/courses.json go run .
```

---

## Running Tests

```bash
# All tests
go test ./...

# With race detector (required — all tests must pass with -race)
go test -race ./...
```

Both `store/memory_test.go` and `handlers/handlers_test.go` are included and pass cleanly with `-race`.

---

## API Reference

### POST /progress/slide

Persists the slide a learner is currently on. Idempotent: repeated delivery leaves the system in the same state. Ignored silently if the lesson is already completed.

**Request body:**
```json
{
  "userId": "u1",
  "courseId": "genai-101",
  "lessonNumber": 3,
  "slide": 14
}
```

**Responses:**

| Status | Condition |
|--------|-----------|
| `200 OK` | Slide saved (or silently ignored after completion) |
| `400 Bad Request` | Missing userId/courseId, unknown courseId, negative slide, lessonNumber < 1, malformed JSON |
| `405 Method Not Allowed` | Non-POST request |

---

### GET /resume/{userId}/{courseId}/{lessonNumber}

Returns the saved resume slide for the given user, course, and lesson.

**Example:**
```
GET /resume/u1/genai-101/3
```

**Response (200):**
```json
{ "slide": 14 }
```

**Responses:**

| Status | Condition |
|--------|-----------|
| `200 OK` | Slide found; body contains `{ "slide": N }` |
| `404 Not Found` | No slide saved — lesson not yet started, or already completed. Caller should begin from slide 0. |
| `400 Bad Request` | Unknown courseId, non-integer or non-positive lessonNumber, malformed path |
| `405 Method Not Allowed` | Non-GET request |

---

### POST /progress/complete

Marks a lesson as completed. Clears its saved slide so the lesson restarts from slide 0 on the next open. Idempotent: calling it multiple times for the same lesson is safe and counts as one completion.

**Request body:**
```json
{
  "userId": "u1",
  "courseId": "genai-101",
  "lessonNumber": 3
}
```

**Responses:**

| Status | Condition |
|--------|-----------|
| `200 OK` | Lesson marked complete (or already was complete — idempotent) |
| `400 Bad Request` | Missing userId/courseId, unknown courseId, lessonNumber < 1, malformed JSON |
| `405 Method Not Allowed` | Non-POST request |

---

### GET /course/{userId}/{courseId}

Returns overall progress and certificate status for a user+course pair.

**Example:**
```
GET /course/u1/genai-101
```

**Response (200):**
```json
{
  "completed": 7,
  "total": 10,
  "percent": 70.0,
  "certificate": false
}
```

`certificate` becomes `true` once every lesson in the course is completed. It is monotonic — once `true`, no sequence of retries or replays can set it back to `false`.

**Responses:**

| Status | Condition |
|--------|-----------|
| `200 OK` | Progress returned |
| `400 Bad Request` | Unknown courseId, malformed path |
| `405 Method Not Allowed` | Non-GET request |

---

## Error Response Shape

All `4xx` and `5xx` responses use a consistent JSON envelope:

```json
{ "error": "human-readable message" }
```

---