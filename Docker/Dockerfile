FROM golang:1.27.5-alpine3.24@sha256:73ccbb50bd7aee45389a12248d61e76f144a841429551fd6208201b535b09868 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY controllers/ ./controllers/
COPY internal/ ./internal/
COPY models/ ./models/
COPY templates/ ./templates/
COPY views/ ./views/
ARG VERSION=dev
ARG REVISION=unknown
RUN go build -ldflags "-X main.version=${VERSION} -X main.revision=${REVISION}" -v -o ./bob ./cmd/bob/

FROM alpine:3.25.1@sha256:deacde40308b959536d03736c06b3d40e090189155a25fe244ec5c606cf9dc2e
ARG LOG_LEVEL=warn
ARG VERSION=dev
ARG REVISION=unknown
ARG SOURCE_URL=https://github.com/bitofbytes-io/bitofbytes
WORKDIR /bob
# The binary and static files stay owned by root, so the bob user can read
# them but not change them.
COPY ./static ./static
COPY --from=builder /app/bob ./bob
RUN addgroup -S bob \
    && adduser -S -G bob bob

LABEL org.opencontainers.image.source="${SOURCE_URL}" \
      org.opencontainers.image.revision="${REVISION}" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.title="bitofbytes" \
      org.opencontainers.image.description="BitOfBytes web application"

ENV SERVER_ADDRESS=:3000
ENV CSRF_SECURE=true
ENV LOG_LEVEL=${LOG_LEVEL}

USER bob

EXPOSE 3000
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s --retries=3 \
    CMD wget -qO- "http://localhost:${SERVER_ADDRESS##*:}/healthz" >/dev/null || exit 1
CMD ["./bob"]
