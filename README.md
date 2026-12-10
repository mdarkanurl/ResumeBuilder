# ResumeBuilder

Upload a PDF resume, and (eventually) get help turning it into a sharper one.

- **Web:** React 19 + TypeScript + Vite (`apps/web`)
- **API:** Go standard library (`apps/api`)
- **Infrastructure:** Kafka via Docker Compose

## Project layout

```
apps/
  web/                  React frontend
    src/
      assets/           Static assets imported by the app
      components/       Reusable UI components
      hooks/            React hooks
      pages/            Route-level pages
      services/         API calls
      types/            Shared TypeScript types
      utils/            Helpers
      App.tsx
      main.tsx
  api/                  Go backend
    cmd/server/         HTTP API entrypoint
    cmd/worker/         Kafka consumer (extracts PDF text)
    internal/
      config/           Environment configuration
      handler/          HTTP handlers
      middleware/       Logging, recovery, CORS
      kafka/            Producer and consumer
      extract/          PDF text extraction
      service/          Business logic
      storage/          S3 client for Supabase Storage
      database/         Reserved for database wiring
    migrations/         Reserved for SQL migrations
docs/                   Architecture and API notes
scripts/                Development scripts
```

`pkg/` is intentionally omitted: nothing in the API is reusable outside the
module yet. Add it when a package genuinely needs to be imported externally.

## Prerequisites

- Go 1.27+
- Node.js 20+ and npm
- Docker (optional, for Kafka)

## Setup

```bash
cp .env.example .env      # optional; defaults work for local development
./scripts/setup.sh
```

## Run

```bash
./scripts/dev.sh
```

This starts:

- API on <http://localhost:8080>
- Web on <http://localhost:5173>

The Vite dev server proxies `/api/*` to the API, stripping the `/api` prefix.

### Run apps separately

```bash
cd apps/api && go run ./cmd/server
cd apps/web && npm run dev
```

### Kafka

```bash
docker compose up -d
```

The compose file creates the `resume-uploaded` topic with a 10 MiB message
limit. After validating an upload the API stores the PDF in Supabase Storage
under a UUID key and then publishes the raw PDF bytes to `KAFKA_TOPIC` with
`filename`, `location`, `job_description`, `uploaded_at`, and `content_type`
headers. The worker consumes the message and extracts the text (logged for
now). See `apps/api/internal/kafka`, `apps/api/internal/storage`, and
`apps/api/internal/extract`.

Run the worker alongside the API. The API needs the `S3_*` variables below:

```bash
cd apps/api && go run ./cmd/worker
```

### Storage (Supabase)

The API uploads PDFs through Supabase's S3-compatible Storage API before
publishing them:

1. Create a bucket in **Storage** (for example `resumes`).
2. Open **Project Settings → Storage → S3 connection** and generate an access
   key pair.
3. Set `S3_ENDPOINT`
   (`https://<project-ref>.storage.supabase.co/storage/v1/s3`), `S3_REGION`
   (your project's region), `S3_BUCKET`, `S3_ACCESS_KEY_ID`, and
   `S3_SECRET_ACCESS_KEY` in `.env`.

Keep `S3_FORCE_PATH_STYLE=true`; Supabase expects path-style requests.

## Build

```bash
./scripts/build.sh
```

## API

| Method | Path       | Description                                       |
| ------ | ---------- | ------------------------------------------------- |
| GET    | `/healthz` | Health check                                      |
| POST   | `/upload`  | Multipart upload of a PDF + job description       |

```bash
curl -F "file=@resume.pdf" \
  -F "job_description=<the full job posting, at least 500 characters>" \
  http://localhost:8080/upload
```

Success returns the sanitized filename, size, and a presigned resume URL:

```json
{
  "filename": "resume.pdf",
  "size": 248193,
  "resume_url": "https://<project-ref>.storage.supabase.co/storage/v1/s3/resumes/<uuid>.pdf?X-Amz-..."
}
```

Limits and behaviour:

- `file` must be a PDF (verified from the file header, not the extension).
- `job_description` is required and must be at least 500 characters.
- Maximum upload size defaults to 5 MiB (`MAX_UPLOAD_SIZE`).
- The API does not write files locally: it uploads them to Supabase Storage
  under a generated UUID key, then publishes them to Kafka.
- `resume_url` is a presigned link; it expires after `S3_PRESIGN_EXPIRY`
  (default 1 hour).

## Configuration

| Variable              | Default                 | Used by |
| --------------------- | ----------------------- | ------- |
| `PORT`                | `8080`                  | API     |
| `MAX_UPLOAD_SIZE`     | `5242880`               | API     |
| `CORS_ALLOWED_ORIGIN` | `http://localhost:5173` | API     |
| `KAFKA_BROKERS`       | `localhost:9092`        | API, worker |
| `KAFKA_TOPIC`         | `resume-uploaded`       | API, worker |
| `KAFKA_GROUP_ID`      | `resume-worker`         | worker  |
| `S3_ENDPOINT`         | –                       | API     |
| `S3_REGION`           | `us-east-1`             | API     |
| `S3_BUCKET`           | `resumes`               | API     |
| `S3_ACCESS_KEY_ID`    | –                       | API     |
| `S3_SECRET_ACCESS_KEY`| –                       | API     |
| `S3_FORCE_PATH_STYLE` | `true`                  | API     |
| `S3_PRESIGN_EXPIRY`   | `1h`                    | API     |
| `VITE_API_BASE_URL`   | `/api`                  | Web     |

`S3_ENDPOINT` is your Supabase Storage S3 endpoint
(`https://<project-ref>.storage.supabase.co/storage/v1/s3`); keep path-style
enabled and set `S3_REGION` to your project's region. If the access key
variables are empty, the AWS SDK falls back to its default credential chain
(`AWS_ACCESS_KEY_ID`, shared config, instance role, …).

More detail: [docs/architecture.md](docs/architecture.md) and
[docs/api.md](docs/api.md).
