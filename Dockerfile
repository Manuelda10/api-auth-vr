# Build stage
FROM golang:1.25 AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
# Build a static binary for lambda / linux
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o bin/server ./cmd/auth-service


# Lambda image (provided.al2 compatible)
FROM public.ecr.aws/lambda/provided:al2023
COPY --from=build /app/bin/server /var/task/bootstrap
# Lambda custom runtime expects /var/task/bootstrap executable
RUN chmod +x /var/task/bootstrap


# For local docker run, you can override CMD to start http
CMD ["/var/task/bootstrap"]