# spell-checker: ignore ldflags trixie
FROM golang:1.26.4-trixie AS build
WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . ./
# Build
RUN CGO_ENABLED=0 GOOS=linux go build -a -ldflags="-s -w" -o ./door-notifier

FROM scratch
WORKDIR /app
COPY --from=build /build/door-notifier .
USER 65534:65534
ENTRYPOINT ["/app/door-notifier"]