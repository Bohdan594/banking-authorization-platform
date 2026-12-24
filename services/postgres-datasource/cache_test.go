package main

import (
	"testing"

	"example.com/banking-authorization-platform/proto"
	"github.com/DATA-DOG/go-sqlmock"
	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"
)

func TestListUserGroupsCacheHit(t *testing.T) {
	redisServer := miniredis.RunT(t)
	err := redisServer.Set(userGroupsCacheKey, `[{"user_id":"alice-test","group_name":"payments"}]`)
	if err != nil {
		t.Fatal(err)
	}

	client := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() { _ = client.Close() })
	server := &datasourceServer{cache: client}

	response, err := server.ListUserGroups(t.Context(), &proto.ListUserGroupsRequest{})
	if err != nil {
		t.Fatal(err)
	}

	memberships := response.GetMemberships()
	if len(memberships) != 1 || memberships[0].GetUserId() != "alice-test" || memberships[0].GetGroupName() != "payments" {
		t.Fatalf("очікували alice-test у групі payments, отримали %v", memberships)
	}
}

func TestListUserGroupsCacheMissSetsTTL(t *testing.T) {
	redisServer := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: redisServer.Addr()})
	t.Cleanup(func() { _ = client.Close() })

	db, mock, err := sqlmock.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	mock.ExpectQuery("SELECT user_id, group_name FROM user_groups").
		WillReturnRows(sqlmock.NewRows([]string{"user_id", "group_name"}).
			AddRow("alice-test", "payments"))

	server := &datasourceServer{db: db, cache: client}
	response, err := server.ListUserGroups(t.Context(), &proto.ListUserGroupsRequest{})
	if err != nil {
		t.Fatal(err)
	}

	memberships := response.GetMemberships()
	if len(memberships) != 1 || memberships[0].GetUserId() != "alice-test" || memberships[0].GetGroupName() != "payments" {
		t.Fatalf("очікували alice-test у групі payments, отримали %v", memberships)
	}

	err = mock.ExpectationsWereMet()
	if err != nil {
		t.Fatal(err)
	}

	ttl := redisServer.TTL(userGroupsCacheKey)
	if ttl != userGroupsCacheTTL {
		t.Fatalf("очікували TTL %s, отримали %s", userGroupsCacheTTL, ttl)
	}

	redisServer.FastForward(userGroupsCacheTTL)
	if redisServer.Exists(userGroupsCacheKey) {
		t.Fatal("ключ має зникнути після завершення TTL")
	}
}
