FROM golang:1.22-alpine AS build
WORKDIR /app
COPY go.* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /service .

FROM alpine:3.19
RUN apk add --no-cache ca-certificates
COPY --from=build /service /service
ENTRYPOINT ["/service"]
