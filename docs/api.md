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

| Field             | Type | Required | Description                                  |
| ----------------- | ---- | -------- | -------------------------------------------- |
| `file`            | file | yes      | PDF resume, ≤ 5 MiB                          |
| `job_description` | text | yes      | Full job posting, at least 500 characters    |

### Success

```http
201 Created
Content-Type: application/json
```

```json
{
  "filename": "resume.pdf",
  "size": 248193,
  "resume_url": "https://<project-ref>.storage.supabase.co/storage/v1/s3/resumes/<uuid>.pdf?X-Amz-..."
}
```

`resume_url` is a presigned GET URL valid for `S3_PRESIGN_EXPIRY` (default one
hour).

### Errors

| Status | Reason                                                    |
| ------ | --------------------------------------------------------- |
| 400    | Missing file, non-PDF content, invalid filename           |
| 400    | Missing job description, or fewer than 500 characters     |
| 400    | Not multipart, missing boundary, malformed form           |
| 413    | File exceeds `MAX_UPLOAD_SIZE`                            |
| 500    | Storage or Kafka publish failure                          |

Error bodies are plain text.

## Kafka events

The API validates the PDF, uploads it to the Supabase Storage bucket
(`S3_BUCKET`) under a generated UUID key, and then publishes it to `KAFKA_TOPIC`
(`resume-uploaded`). The worker consumes the message and extracts the PDF text.

- **Message value:** the raw PDF bytes (no base64/JSON wrapper).
- **Message key:** the sanitized filename, so one resume always lands on the
  same partition.
- **Headers:**

  | Header             | Value                                  |
  | ------------------ | -------------------------------------- |
  | `filename`         | Sanitized original file name           |
  | `location`         | `s3://<bucket>/<uuid>.pdf`             |
  | `job_description`  | The submitted job description          |
  | `uploaded_at`      | RFC 3339 timestamp (UTC)               |
  | `content_type`     | Always `application/pdf`               |

The broker and topic allow messages up to 10 MiB, comfortably above the 5 MiB
upload limit. If storing or publishing fails, the upload fails with `500` so
the client knows to retry.
