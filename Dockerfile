# ---------- build ----------
FROM golang:1.25-bookworm AS build

RUN apt-get update && apt-get install -y --no-install-recommends \
    curl ca-certificates tar && rm -rf /var/lib/apt/lists/*

WORKDIR /src

# Resolve dependencies first for better layer caching.
COPY go.mod ./
RUN go mod download || true

COPY . .

# Vendor the browser assets (fonts, KaTeX) so they get embedded into the binary.
RUN bash scripts/fetch-assets.sh

RUN go mod tidy && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags "-s -w" -o /out/clarior .

# ---------- runtime ----------
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /app
COPY --from=build /out/clarior /app/clarior
# Default content (overridden by the bind-mount in production).
COPY --from=build /src/content /content

ENV CONTENT_DIR=/content \
    ADDR=:8080 \
    BASE_URL=http://localhost:8080

EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/app/clarior"]
