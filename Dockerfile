FROM golang:1.22-alpine AS build
WORKDIR /app
COPY app/go.mod .
COPY app/main.go .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o edge-api

FROM gcr.io/distroless/base-debian12
WORKDIR /app
COPY --from=build /app/edge-api .
USER nonroot:nonroot
EXPOSE 8080
CMD ["./edge-api"]


