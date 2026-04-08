# ═══════════════════════════════════════════════════════════════
# STANDALONE BUILD — Ce Dockerfile se construit depuis la racine
# du service UNIQUEMENT une fois github.com/yacoubakone/go-ms-shared
# publié sur GitHub (make release-shared).
#
# LOCAL DOCKER (avant publication) :
#   docker compose up --build  (build context = racine monorepo)
# ═══════════════════════════════════════════════════════════════
FROM golang:1.25-alpine AS builder

# GOWORK=off : on utilise go.mod seul (pas go.work) — comportement multi-repo
ENV GOWORK=off

WORKDIR /app

COPY go.mod go.sum ./

# go mod download télécharge github.com/yacoubakone/go-ms-shared depuis GitHub
# (le replace ../shared dans go.mod est ignoré car GOWORK=off et pas de replace en CI)
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /bin/service ./cmd/...

# ── Run stage ────────────────────────────────────────────────
FROM gcr.io/distroless/static-debian12
COPY --from=builder /bin/service /service
ENTRYPOINT ["/service"]
