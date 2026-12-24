package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"
)

func checkOPAAccountOperation(ctx context.Context, accountBlocked bool, userID string, decisionPath string) (bool, error) {
	body, err := json.Marshal(map[string]any{
		"input": map[string]any{
			"account_blocked": accountBlocked,
			"user_id":         userID,
		},
	})
	if err != nil {
		return false, err
	}

	opaURL := os.Getenv("BANKING_OPA_URL")
	if opaURL == "" {
		opaURL = "http://127.0.0.1:8181"
	}

	decisionURL := strings.TrimRight(opaURL, "/") + decisionPath

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		decisionURL,
		bytes.NewReader(body),
	)
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return false, fmt.Errorf("OPA повернув HTTP %d", resp.StatusCode)
	}

	var decision struct {
		Result *bool `json:"result"`
	}

	err = json.NewDecoder(resp.Body).Decode(&decision)
	if err != nil {
		return false, err
	}
	if decision.Result == nil {
		return false, errors.New("у відповіді OPA немає result")
	}

	return *decision.Result, nil
}
