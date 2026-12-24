#збираємо програму
FROM golang:1.27.4 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY proto/ ./proto/
COPY services/authorization-sidecar/ ./services/authorization-sidecar/
RUN CGO_ENABLED=0 go build -o /authorization-sidecar ./services/authorization-sidecar

#готуємо образ
FROM alpine:3.22
COPY --from=build /authorization-sidecar /authorization-sidecar
#ід користувача лінукс і ід його групи
USER 10001:10001
CMD ["/authorization-sidecar"]