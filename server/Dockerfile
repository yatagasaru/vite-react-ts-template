# syntax=docker/dockerfile:1
# Three exits from one runtime definition:
#   --target=source  (default) - fresh clone / compose / dev: compile inside Docker
#   --target=release - manual packaging of a build:release binary (context: server/bin)
#   --target=release-goreleaser - the release pipeline: goreleaser dockers_v2 injects
#     the stamped per-arch binary from its $TARGETPLATFORM/ context layout; the
#     source stages are skipped entirely by BuildKit
# The SPA is embedded via go:embed - the client build MUST run before go build.

FROM --platform=$BUILDPLATFORM oven/bun:1.4.2-alpine AS client
WORKDIR /src
# deps first: this layer survives source edits, like the server stage's go mod download
COPY client/package.json client/bun.lock ./
RUN bun install --frozen-lockfile
COPY client/ ./
RUN mkdir -p src/typings && \
  printf '// Dummy types for Docker build\nexport interface Collections {}\nexport type TypedPocketBase = unknown;\n' > src/typings/pocketbase.ts && \
  VITE_PB_URL=/ bun run build

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS server
WORKDIR /src
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
# embed snapshots the disk at compile time - SPA in place BEFORE build
COPY --from=client /src/build ./pb_public
ARG VERSION
ARG TARGETOS TARGETARCH
# empty VERSION -> no stamp -> "(untracked)"
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -ldflags "-s -w${VERSION:+ -X main.version=$VERSION}" -o /app .

# shared runtime definition - written once, all three exits inherit it
FROM alpine:3.24 AS base
WORKDIR /app
# Defaults live in ENV, never CMD flags: a CMD flag would silently beat
# compose `environment:` overrides (flag > env precedence).
ENV APP_HTTP=0.0.0.0:8090 \
    APP_DIR=/app/pb_data
VOLUME /app/pb_data
EXPOSE 8090
HEALTHCHECK CMD wget --quiet --tries=1 --timeout=5 http://localhost:8090/api/health -O /dev/null || exit 1
CMD ["/app/app", "serve"]

# release exit - manual packaging of a prebuilt binary built by build:release:
#   docker build -f server/Dockerfile --target release -t app server/bin
FROM base AS release
COPY app /app/app

# goreleaser exit - dockers_v2 drops the stamped per-arch binary into its own
# build context under $TARGETPLATFORM/, not at the context root like the
# manual `release` exit above (which matches build:release's server/bin layout)
FROM base AS release-goreleaser
ARG TARGETPLATFORM
COPY $TARGETPLATFORM/app /app/app

# source exit - LAST stage = plain `docker build` default (fresh clone works)
FROM base AS source
COPY --from=server /app /app/app
