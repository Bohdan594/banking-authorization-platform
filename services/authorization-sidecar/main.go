package main

import (
	"context"
	"log"
	"os"

	"example.com/banking-authorization-platform/proto"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"net/http"
	"net/http/httputil"
	"net/url"
)

func main() {
	authorizationAddress := os.Getenv("BANKING_AUTHORIZATION_ADDR")
	if authorizationAddress == "" {
		authorizationAddress = "localhost:50051"
	}

	conn, err := grpc.NewClient(
		authorizationAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	if err != nil {
		log.Fatal(err)
	}
	defer conn.Close()

	client := proto.NewAuthorizationServiceClient(conn)

	accountURL := &url.URL{
		Scheme: "http",
		Host:   "localhost:8080",
	}

	accountProxy := httputil.NewSingleHostReverseProxy(accountURL)

	paymentURL := &url.URL{
		Scheme: "http",
		Host:   "localhost:8081",
	}

	paymentProxy := httputil.NewSingleHostReverseProxy(paymentURL)

	router := http.NewServeMux()
	router.HandleFunc("GET /accounts/{id}", func(w http.ResponseWriter, r *http.Request) {
		if !authorizeRequest(w, r, client, "read") {
			return
		}

		accountProxy.ServeHTTP(w, r)
	})

	router.HandleFunc("POST /accounts/{id}/transfers", func(w http.ResponseWriter, r *http.Request) {
		if !authorizeRequest(w, r, client, "transfer") {
			return
		}

		paymentProxy.ServeHTTP(w, r)
	})

	address := os.Getenv("BANKING_HTTP_ADDR")
	if address == "" {
		address = "localhost:8082"
	}

	log.Println("Sidecar слухає", address)
	err = http.ListenAndServe(address, router)
	if err != nil {
		log.Println("Помилка HTTP-сервера sidecar:", err)
	}
}

func checkAccess(
	ctx context.Context,
	client proto.AuthorizationServiceClient,
	userID, action, accountID string,
) (bool, error) {
	request := &proto.CheckPermissionRequest{
		UserId:    userID,
		Action:    action,
		AccountId: accountID,
	}

	reply, err := client.CheckPermission(ctx, request)
	if err != nil {
		return false, err
	}

	return reply.GetAllowed(), nil
}
