package main

import (
	"context"
	"database/sql"
	"log"
	"time"

	"example.com/banking-authorization-platform/proto"
	"github.com/redis/go-redis/v9"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type datasourceServer struct {
	proto.UnimplementedDatasourceServiceServer
	db    *sql.DB
	cache *redis.Client
}

func (s *datasourceServer) ListUserGroups(
	ctx context.Context,
	r *proto.ListUserGroupsRequest,
) (*proto.ListUserGroupsResponse, error) {
	datasourceRequests.Inc()

	startedAt := time.Now()
	defer func() {
		duration := time.Since(startedAt)
		datasourceRequestDuration.Observe(duration.Seconds())
	}()
	memberships, err := s.listCachedUserGroups(ctx)
	if err != nil {
		datasourceErrors.Inc()
		log.Printf("Помилка читання груп із PostgreSQL: %v", err)
		return nil, status.Error(codes.Internal, "Не вдалося прочитати групи")
	}

	return &proto.ListUserGroupsResponse{Memberships: memberships}, nil
}
