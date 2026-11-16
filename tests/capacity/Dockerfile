# Only the capacity harness builds this image. No synthetic adapter is added to
# the production Dockerfile or enabled through production environment variables.
FROM golang:1.26.5-bookworm AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY tests/fixtures/settlement-worker ./tests/fixtures/settlement-worker
RUN CGO_ENABLED=0 go build -trimpath -o /worker ./tests/fixtures/settlement-worker
RUN CGO_ENABLED=0 go build -trimpath -o /notipay ./cmd/notipay

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /worker /worker
COPY --from=build /notipay /notipay
ENTRYPOINT ["/worker"]
