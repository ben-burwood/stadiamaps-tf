// Copyright (c) HashiCorp, Inc.

package client

import (
	"fmt"
	"net/http"
	"time"
)

const hostURL string = "https://client.stadiamaps.com/api/v1"

type StadiaMapsManagementApiClient struct {
	ApiKey     string
	HostURL    string
	HTTPClient *http.Client
}

func NewStadiaMapsManagementApiClient(apiToken string) (*StadiaMapsManagementApiClient, error) {
	client := &StadiaMapsManagementApiClient{
		ApiKey:     apiToken,
		HostURL:    hostURL,
		HTTPClient: &http.Client{Timeout: 10 * time.Second},
	}

	_, err := client.TestAPIKey()
	if err != nil {
		return nil, err
	}

	return client, nil
}

// TestAPIKey makes a GET request to /plans/get/ to test the API key
func (c *StadiaMapsManagementApiClient) TestAPIKey() (bool, error) {
	url := c.HostURL + "/plans/get/"

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return false, err
	}

	req.Header.Set("Authorization", c.ApiKey)
	httpRes, err := c.HTTPClient.Do(req)
	if err != nil {
		return false, err
	}

	defer httpRes.Body.Close()
	if httpRes.StatusCode == http.StatusOK {
		return true, nil
	}
	return false, fmt.Errorf("status: %d", httpRes.StatusCode)
}
