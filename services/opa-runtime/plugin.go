package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"example.com/banking-authorization-platform/proto"
	"github.com/open-policy-agent/opa/v1/plugins"
	"github.com/open-policy-agent/opa/v1/storage"
	"github.com/open-policy-agent/opa/v1/util"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
)

// ---------- Plugin ----------

type plugin struct {
	datasourceAddress string
	store             storage.Store
	refreshInterval   time.Duration
	cancelUpdates     context.CancelFunc
	updatesDone       chan struct{}
}

func (p *plugin) Start(ctx context.Context) error {
	conn, err := grpc.NewClient(
		p.datasourceAddress,
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)

	if err != nil {
		return err
	}

	client := proto.NewDatasourceServiceClient(conn)

	err = p.updateUserGroups(ctx, client)
	if err != nil {
		conn.Close()
		return err
	}

	p.updatesDone = make(chan struct{})

	updatesCtx, cancel := context.WithCancel(context.Background())
	p.cancelUpdates = cancel

	go func() {
		p.runUserGroupUpdates(updatesCtx, client)
		conn.Close()
		close(p.updatesDone)
	}()

	return nil
}

func (p *plugin) Stop(ctx context.Context) {
	if p.cancelUpdates != nil {
		p.cancelUpdates()

		select {
		case <-p.updatesDone:
		case <-ctx.Done():
		}
	}
}

func (*plugin) Reconfigure(_ context.Context, _ any) {}

func (p *plugin) runUserGroupUpdates(ctx context.Context, client proto.DatasourceServiceClient) {
	ticker := time.NewTicker(p.refreshInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			err := p.updateUserGroups(ctx, client)
			if err != nil {
				log.Printf("Не вдалося оновити групи: %v", err)
			}
		}
	}
}

func (p *plugin) updateUserGroups(ctx context.Context, client proto.DatasourceServiceClient) error {
	requestCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	response, err := client.ListUserGroups(requestCtx, &proto.ListUserGroupsRequest{})
	if err != nil {
		return err
	}

	memberships := response.GetMemberships()

	groupsByUser := make(map[string][]string)

	for _, membership := range memberships {
		userID := membership.GetUserId()
		groupName := membership.GetGroupName()
		groupsByUser[userID] = append(groupsByUser[userID], groupName)
	}

	var document any = groupsByUser

	err = util.RoundTrip(&document) //підготували наш список у тому форматі який підтримує сховище OPA
	if err != nil {
		return err
	}

	return storage.Txn(ctx, p.store, storage.WriteParams, func(txn storage.Transaction) error {
		err := storage.MakeDir(ctx, p.store, txn, storage.Path{"authorization_data"})
		if err != nil {
			return err
		}

		writeErr := p.store.Write(
			ctx,
			txn,
			storage.AddOp,
			storage.Path{"authorization_data", "user_groups"},
			document,
		)
		if writeErr != nil {
			return writeErr
		}

		validUntil := time.Now().UTC().Add(30 * time.Second).Format(time.RFC3339Nano)

		return p.store.Write(
			ctx,
			txn,
			storage.AddOp,
			storage.Path{"authorization_data", "groups_valid_until"},
			validUntil,
		)
	})
}

// ---------- Factory ----------

type factory struct{}

type pluginConfig struct {
	DatasourceAddress      string `json:"datasource_address"`
	RefreshIntervalSeconds int8   `json:"refresh_interval_seconds"`
}

func (factory) Validate(_ *plugins.Manager, raw []byte) (any, error) {
	var settings pluginConfig
	err := json.Unmarshal(raw, &settings)

	if err != nil {
		return nil, err
	}

	if settings.DatasourceAddress == "" {
		return nil, errors.New("потрібно вказати datasource_address")
	}

	return settings, nil
}

func (factory) New(manager *plugins.Manager, validated any) plugins.Plugin {
	settings := validated.(pluginConfig)
	return &plugin{
		datasourceAddress: settings.DatasourceAddress,
		refreshInterval:   time.Duration(settings.RefreshIntervalSeconds) * time.Second,
		store:             manager.Store,
	}
}
