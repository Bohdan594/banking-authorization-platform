FROM golang:1.27.4 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY proto/ ./proto/
COPY services/postgres-datasource/ ./services/postgres-datasource/
RUN CGO_ENABLED=0 go build -o /postgres-datasource ./services/postgres-datasource

FROM alpine:3.22
COPY --from=build /postgres-datasource /postgres-datasource
USER 10001:10001
CMD ["/postgres-datasource"]