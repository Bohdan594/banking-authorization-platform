FROM golang:1.27.4 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY proto/ ./proto/
COPY services/authorization-service/ ./services/authorization-service/
RUN CGO_ENABLED=0 go build -o /authorization-service ./services/authorization-service

FROM alpine:3.22
COPY --from=build /authorization-service /authorization-service
USER 10001:10001
CMD ["/authorization-service"]