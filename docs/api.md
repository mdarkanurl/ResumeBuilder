# API

Base URL in development: `http://localhost:8080` (or `/api` through the Vite
proxy).

## Health check

```http
GET /healthz
```

```http
200 OK
ok
```

## Upload a resume

```http
POST /upload
Content-Type: multipart/form-data
```

| Field  | Type | Required | Description        |
| ------ | ---- | -------- | ------------------ |
| `file` | file | yes      | PDF resume, ≤ 5 MiB |

### Success

```http
201 Created
Content-Type: application/json
```

```json
{
  "filename": "resume.pdf",
  "size": 248193
}
```

### Errors

| Status | Reason                                                    |
| ------ | --------------------------------------------------------- |
| 400    | Missing file, non-PDF content, invalid filename           |
| 400    | Not multipart, missing boundary, malformed form           |
| 413    | File exceeds `MAX_UPLOAD_SIZE`                            |
| 500    | Kafka publish failure                                     |

Error bodies are plain text.

## Kafka events

After validating the PDF, the API publishes it to `KAFKA_TOPIC`
(`resume-uploaded`). The worker consumes the message and writes the PDF to
`UPLOAD_DIR`; the API itself does not store files.

- **Message value:** the raw PDF bytes (no base64/JSON wrapper).
- **Message key:** the sanitized filename, so one resume always lands on the
  same partition.
- **Headers:**

  | Header         | Value                                  |
  | -------------- | -------------------------------------- |
  | `filename`     | Sanitized file name                    |
  | `uploaded_at`  | RFC 3339 timestamp (UTC)               |
  | `content_type` | Always `application/pdf`               |

The broker and topic allow messages up to 10 MiB, comfortably above the 5 MiB
upload limit. Because the API keeps no local copy, a failed publish makes the
whole upload fail with `500` so the client knows to retry.
