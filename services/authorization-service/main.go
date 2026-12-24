package main

import (
	"context"
	"log"
	"net"
	"os"

	"example.com/banking-authorization-platform/proto"
	"google.golang.org/grpc"

	fgaclient "github.com/openfga/go-sdk/client"
)

func main() {
	authorizationAddress := os.Getenv("BANKING_AUTHORIZATION_ADDR")
	if authorizationAddress == "" {
		authorizationAddress = "localhost:50051"
	}

	listener, err := net.Listen("tcp", authorizationAddress)
	if err != nil {
		log.Fatal(err)
	}

	grpcServer := grpc.NewServer()
	//===============================
	verifierCtx, cancelVerifier := context.WithCancel(context.Background())
	defer cancelVerifier()

	verifier, err := newTokenVerifier(verifierCtx)
	if err != nil {
		log.Fatal(err)
	}

	fgaURL := os.Getenv("BANKING_FGA_URL")
	if fgaURL == "" {
		fgaURL = "http://127.0.0.1:8085"
	}

	fgaClient, err := fgaclient.NewSdkClient(&fgaclient.ClientConfiguration{
		ApiUrl:               fgaURL,
		StoreId:              os.Getenv("BANKING_FGA_STORE_ID"),
		AuthorizationModelId: os.Getenv("BANKING_FGA_MODEL_ID"),
	})
	if err != nil {
		log.Fatal(err)
	}

	proto.RegisterAuthorizationServiceServer(grpcServer, authorizationServer{
		verifier:         verifier,
		fga:              fgaClient,
		blockedAccountID: os.Getenv("BANKING_BLOCKED_ACCOUNT_ID"),
	})
	//===============================
	log.Println("Authorization Service слухає", authorizationAddress)
	err = grpcServer.Serve(listener)
	if err != nil {
		log.Fatal(err)
	}
}
