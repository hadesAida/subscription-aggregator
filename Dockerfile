FROM golang:1.23 AS build
WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/app ./cmd/app

FROM gcr.io/distroless/base-debian12
WORKDIR /

COPY --from=build /bin/app /app
COPY migrations /migrations

EXPOSE 8080
ENTRYPOINT ["/app"]
