package main

import (
	"context"
	"database/sql"
	"log"
	"net"
	"net/http"
	"os"
	"time"

	"example.com/banking-authorization-platform/proto"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"google.golang.org/grpc"

	"github.com/redis/go-redis/v9"
)

func main() {
	metricsMux := http.NewServeMux()
	metricsMux.Handle("/metrics", promhttp.Handler())
	//------------------------------------------------
	databaseURL := os.Getenv("BANKING_DATABASE_URL")
	if databaseURL == "" {
		log.Fatal("Змінна BANKING_DATABASE_URL не задана")
	}

	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		log.Fatalf("Помилка налаштування PostgreSQL: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	err = db.PingContext(ctx)
	cancel()
	if err != nil {
		log.Fatalf("Не вдалося підключитися до PostgreSQL: %v", err)
	}

	address := os.Getenv("BANKING_DATASOURCE_ADDR")
	if address == "" {
		address = "localhost:50052"
	}

	listener, err := net.Listen("tcp", address)
	if err != nil {
		log.Fatalf("Не вдалося відкрити gRPC-порт: %v", err)
	}
	defer listener.Close()

	redisAddress := os.Getenv("BANKING_REDIS_ADDR")
	if redisAddress == "" {
		redisAddress = "localhost:6379"
	}

	redisClient := redis.NewClient(&redis.Options{Addr: redisAddress})
	defer redisClient.Close()

	server := grpc.NewServer()
	proto.RegisterDatasourceServiceServer(server, &datasourceServer{
		db:    db,
		cache: redisClient,
	})

	go func() {
		err := http.ListenAndServe(":9091", metricsMux)
		if err != nil {
			log.Printf("Помилка HTTP-сервера метрик: %v", err)
		}
	}()

	log.Println("PostgreSQL Datasource слухає", address)
	err = server.Serve(listener)

	if err != nil {
		log.Fatalf("Помилка gRPC-сервера: %v", err)
	}
}
