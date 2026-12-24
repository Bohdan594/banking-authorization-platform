package main

import (
	"context"
	"net/http"
	"time"

	"example.com/banking-authorization-platform/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
)

func authorizeRequest(
	w http.ResponseWriter,
	r *http.Request,
	client proto.AuthorizationServiceClient,
	action string,
) bool {
	userID := r.Header.Get("X-User-ID")
	accountID := r.PathValue("id")

	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	authorization := r.Header.Get("Authorization")
	ctx = metadata.AppendToOutgoingContext(ctx, "authorization", authorization)

	allowed, err := checkAccess(ctx, client, userID, action, accountID)
	if err != nil {
		if status.Code(err) == codes.Unauthenticated {
			w.Header().Set("WWW-Authenticate", "Bearer")
			http.Error(w, "Потрібен дійсний access token", http.StatusUnauthorized)
			return false
		}

		http.Error(w, "Перевірка доступу недоступна", http.StatusServiceUnavailable)
		return false
	}

	if !allowed {
		http.Error(w, "Доступ заборонено", http.StatusForbidden)
		return false
	}

	return true
}
