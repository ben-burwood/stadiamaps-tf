// Copyright (c) HashiCorp, Inc.

package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Plan represents a usage tier plan.
type Plan struct {
	ID                   int64  `json:"id"`
	Name                 string `json:"name"`
	Interval             string `json:"interval"`
	BasePrice            string `json:"base_price"`
	AdditionalUsagePrice string `json:"additional_usage_price"`
	Currency             string `json:"currency"`
	IncludedCredits      int64  `json:"included_credits"`
}

// ListPlans returns all available Plans for an account (GET /plans/)
func (c *StadiaMapsManagementApiClient) ListPlans() ([]Plan, error) {
	url := c.HostURL + "/plans/"
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", c.ApiKey)
	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("failed to list plans: %s", string(b))
	}
	var plans []Plan
	if err := json.NewDecoder(res.Body).Decode(&plans); err != nil {
		return nil, err
	}
	return plans, nil
}
