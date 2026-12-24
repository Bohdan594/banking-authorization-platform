FROM golang:1.27.4 AS build
WORKDIR /src
COPY go.mod go.sum ./
COPY services/payment-service/ ./services/payment-service/
RUN CGO_ENABLED=0 go build -o /payment-service ./services/payment-service

FROM alpine:3.22
COPY --from=build /payment-service /payment-service
USER 10001:10001
CMD ["/payment-service"]