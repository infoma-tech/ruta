# The showcase as a container: every component on one page, for the public demo.
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /showcase ./cmd/showcase

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /showcase /showcase
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/showcase", "-addr", ":8080"]
