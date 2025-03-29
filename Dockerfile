FROM mcr.microsoft.com/devcontainers/go:1-1.23-bookworm AS base
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download

FROM base AS build
COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -a -o ./door-notifier

FROM scratch
WORKDIR /app
COPY --from=build /build/door-notifier .
ENTRYPOINT ["/app/door-notifier"]