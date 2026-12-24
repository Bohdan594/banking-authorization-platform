package main

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"time"

	"example.com/banking-authorization-platform/proto"
	"github.com/redis/go-redis/v9"
)

const userGroupsCacheKey = "datasource:user-groups"
const userGroupsCacheTTL = 30 * time.Second

func (s *datasourceServer) listCachedUserGroups(ctx context.Context) ([]*proto.UserGroupMembership, error) {
	cached, err := s.cache.Get(ctx, userGroupsCacheKey).Bytes()

	switch {
	case err == nil:
		var memberships []*proto.UserGroupMembership
		decodeErr := json.Unmarshal(cached, &memberships)
		if decodeErr == nil {
			datasourceCacheHits.Inc()
			log.Println("Групи користувачів: cache hit")
			return memberships, nil
		} else {
			log.Printf("Не вдалося прочитати JSON із кешу: %v", decodeErr)
		}
	case errors.Is(err, redis.Nil):
		datasourceCacheMisses.Inc()
		log.Println("Групи користувачів: cache miss")
	default:
		log.Printf("Не вдалося прочитати кеш Redis: %v", err)
	}

	memberships, err := listUserGroups(ctx, s.db)
	if err != nil {
		return nil, err
	}

	encoded, err := json.Marshal(memberships)
	if err != nil {
		log.Printf("Не вдалося підготувати JSON для Redis: %v", err)
		return memberships, nil
	}

	err = s.cache.Set(ctx, userGroupsCacheKey, encoded, userGroupsCacheTTL).Err()
	if err != nil {
		log.Printf("Не вдалося записати групи в Redis: %v", err)
	}

	return memberships, nil
}
