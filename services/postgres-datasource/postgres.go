package main

import (
	"context"
	"database/sql"

	"example.com/banking-authorization-platform/proto"
)

func listUserGroups(ctx context.Context, db *sql.DB) ([]*proto.UserGroupMembership, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT user_id, group_name
		FROM user_groups
		ORDER BY user_id, group_name
	`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var memberships []*proto.UserGroupMembership
	for rows.Next() {
		membership := &proto.UserGroupMembership{}
		err := rows.Scan(&membership.UserId, &membership.GroupName)

		if err != nil {
			return nil, err
		}
		memberships = append(memberships, membership)
	}

	err = rows.Err()
	if err != nil {
		return nil, err
	}
	return memberships, nil
}
