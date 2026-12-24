package main

import (
	"context"

	fgaclient "github.com/openfga/go-sdk/client"
)

func checkOpenFGA(
	ctx context.Context,
	fga *fgaclient.OpenFgaClient,
	subject, relation, accountID string,
) (bool, error) {
	request := fgaclient.ClientCheckRequest{
		User:     "user:" + subject,
		Relation: relation,
		Object:   "account:" + accountID,
	}

	decision, err := fga.Check(ctx).Body(request).Execute()
	if err != nil {
		return false, err
	}

	return decision.GetAllowed(), nil
}
