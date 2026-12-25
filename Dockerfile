# syntax=docker/dockerfile:1
#
# Multi-stage build for shellrc.
#   Stage 1 (build) — the full Go toolchain compiles a static, pure-Go binary.
#   Stage 2 (final) — a tiny image containing ONLY that binary + ssh client.
#
# NOTE: day-to-day development does NOT use this file. For the dev loop we run the
# stock golang:1.23 image with the repo mounted (see docker-compose.yml). This
# Dockerfile is for producing a release image / self-contained binary.

# ---- Stage 1: build ----
FROM golang:1.23 AS build
WORKDIR /src

# Copy the module files first and download dependencies. Because these change
# rarely, Docker caches this layer and skips re-downloading on every code edit.
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the source and compile. CGO_ENABLED=0 produces a fully static
# binary (no libc dependency) — possible only because shellrc is pure Go.
# -ldflags "-s -w" strips debug info to shrink the binary.
COPY . .
RUN CGO_ENABLED=0 go build -ldflags "-s -w" -o /out/shellrc .

# ---- Stage 2: final ----
FROM alpine:3.20
# ssh-client: shellrc operates alongside ssh/scp (Phase 2).
# ca-certificates: for any future TLS use.
RUN apk add --no-cache ca-certificates openssh-client
COPY --from=build /out/shellrc /usr/local/bin/shellrc
ENTRYPOINT ["shellrc"]
