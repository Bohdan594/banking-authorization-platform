#збираємо програму
FROM golang:1.27.4 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY services/account-service/ ./services/account-service/
RUN CGO_ENABLED=0 go build -o /account-service ./services/account-service

#готуємо образ
FROM alpine:3.22
COPY --from=build /account-service /account-service
#ід користувача лінукс і ід його групи
USER 10001:10001
CMD ["/account-service"]