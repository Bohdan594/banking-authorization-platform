package main

import (
	"context"
	"strings"

	"example.com/banking-authorization-platform/proto"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"

	fgaclient "github.com/openfga/go-sdk/client"
)

type authorizationServer struct {
	proto.UnimplementedAuthorizationServiceServer
	verifier         *tokenVerifier
	fga              *fgaclient.OpenFgaClient
	blockedAccountID string
}

func (s authorizationServer) CheckPermission(
	ctx context.Context,
	request *proto.CheckPermissionRequest,
) (*proto.CheckPermissionResponse, error) {
	rawToken, err := accessTokenFromContext(ctx)
	if err != nil {
		return nil, err
	}

	subject, err := s.verifier.verifyAccessToken(ctx, rawToken)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "Недійсний access token")
	}

	var relation, opaDecisionPath string

	switch request.GetAction() {
	case "read":
		relation = "can_read"
		opaDecisionPath = "/v1/data/banking/accounts/allow_read"
	case "transfer":
		relation = "can_transfer"
		opaDecisionPath = "/v1/data/banking/transfers/allow_transfer"
	default:
		return &proto.CheckPermissionResponse{Allowed: false}, nil
	}

	allowed, err := checkOpenFGA(ctx, s.fga, subject, relation, request.GetAccountId())
	if err != nil {
		return nil, status.Error(codes.Unavailable, "OpenFGA недоступний для перевірки")
	}

	if allowed {
		accountBlocked := s.blockedAccountID != "" &&
			s.blockedAccountID == request.GetAccountId()

		allowed, err = checkOPAAccountOperation(ctx, accountBlocked, subject, opaDecisionPath)
		if err != nil {
			return nil, status.Error(codes.Unavailable, "OPA недоступний для перевірки")
		}
	}

	return &proto.CheckPermissionResponse{Allowed: allowed}, nil
}

func accessTokenFromContext(ctx context.Context) (string, error) {
	values := metadata.ValueFromIncomingContext(ctx, "authorization")
	if len(values) != 1 {
		return "", status.Error(codes.Unauthenticated, "потрібне одне значення authorization")
	}

	parts := strings.Fields(values[0])
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
		return "", status.Error(codes.Unauthenticated, "очікується Bearer token")
	}

	return parts[1], nil
}
