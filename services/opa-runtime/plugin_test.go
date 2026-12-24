package main

import (
	"context"
	"errors"
	"reflect"
	"testing"

	"example.com/banking-authorization-platform/proto"
	"github.com/open-policy-agent/opa/v1/storage"
	"github.com/open-policy-agent/opa/v1/storage/inmem"
	"google.golang.org/grpc"
)

type testDatasourceClient struct {
	memberships []*proto.UserGroupMembership
	err         error
}

func (c *testDatasourceClient) ListUserGroups(
	_ context.Context,
	_ *proto.ListUserGroupsRequest,
	_ ...grpc.CallOption,
) (*proto.ListUserGroupsResponse, error) {
	if c.err != nil {
		return nil, c.err
	}
	return &proto.ListUserGroupsResponse{
		Memberships: c.memberships,
	}, nil
}

func TestUpdateUserGroups(t *testing.T) {
	p := &plugin{store: inmem.New()}

	membership := &proto.UserGroupMembership{
		UserId:    "alice-test",
		GroupName: "payments",
	}
	client := &testDatasourceClient{
		memberships: []*proto.UserGroupMembership{membership},
	}

	err := p.updateUserGroups(t.Context(), client)
	if err != nil {
		t.Fatal(err)
	}

	actual, err := storage.ReadOne(
		t.Context(),
		p.store,
		storage.Path{"authorization_data", "user_groups"},
	)
	if err != nil {
		t.Fatal(err)
	}

	expected := map[string]any{
		"alice-test": []any{"payments"},
	}

	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("очікували %v, отримали %v", expected, actual)
	}
}

func TestUpdateUserGroupsReturnsDatasourceError(t *testing.T) {
	store := inmem.NewFromObject(map[string]any{
		"authorization_data": map[string]any{
			"user_groups": map[string]any{
				"alice-test": []any{"payments"},
			},
		},
	})
	p := &plugin{store: store}

	datasourceErr := errors.New("datasource unavailable")
	client := &testDatasourceClient{err: datasourceErr}

	err := p.updateUserGroups(t.Context(), client)
	if !errors.Is(err, datasourceErr) {
		t.Fatalf("очікували помилку %v, отримали %v", datasourceErr, err)
	}

	actual, err := storage.ReadOne(
		t.Context(),
		p.store,
		storage.Path{"authorization_data", "user_groups"},
	)
	if err != nil {
		t.Fatal(err)
	}

	expected := map[string]any{"alice-test": []any{"payments"}}
	if !reflect.DeepEqual(actual, expected) {
		t.Fatalf("очікували, що групи залишаться %v, отримали %v", expected, actual)
	}
}
