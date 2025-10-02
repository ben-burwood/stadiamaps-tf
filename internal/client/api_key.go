// Copyright (c) HashiCorp, Inc.

package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// APIKey represents an API key object.
type APIKey struct {
	Key        string `json:"key"`
	PropertyID int64  `json:"property_id"`
	Kind       string `json:"kind"`
}

// CreateAPIKey creates a new API key (POST /api_keys/)
func (c *StadiaMapsManagementApiClient) CreateAPIKey(propertyID int64) (*APIKey, error) {
	url := c.HostURL + "/api_keys/"
	payload := map[string]interface{}{"property_id": propertyID}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", c.ApiKey)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusCreated {
		b, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("failed to create API key: %s", string(b))
	}
	var apiKey APIKey
	if err := json.NewDecoder(res.Body).Decode(&apiKey); err != nil {
		return nil, err
	}
	return &apiKey, nil
}

// ListAPIKeys returns all API keys for the account (GET /api_keys/)
func (c *StadiaMapsManagementApiClient) ListAPIKeys() ([]APIKey, error) {
	url := c.HostURL + "/api_keys/"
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
		return nil, fmt.Errorf("failed to list API keys: %s", string(b))
	}
	var apiKeys []APIKey
	if err := json.NewDecoder(res.Body).Decode(&apiKeys); err != nil {
		return nil, err
	}
	return apiKeys, nil
}

// GetAPIKey returns details of an API key (GET /api_keys/<key>/)
func (c *StadiaMapsManagementApiClient) GetAPIKey(key string) (*APIKey, error) {
	url := fmt.Sprintf("%s/api_keys/%s/", c.HostURL, key)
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
		return nil, fmt.Errorf("failed to get API key: %s", string(b))
	}
	var apiKey APIKey
	if err := json.NewDecoder(res.Body).Decode(&apiKey); err != nil {
		return nil, err
	}
	return &apiKey, nil
}

// RecycleAPIKey replaces the current API key with a new key (POST /api_keys/<key>/recycle/)
func (c *StadiaMapsManagementApiClient) RecycleAPIKey(key string) (*APIKey, error) {
	url := fmt.Sprintf("%s/api_keys/%s/recycle/", c.HostURL, key)
	req, err := http.NewRequest("POST", url, nil)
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
		return nil, fmt.Errorf("failed to recycle API key: %s", string(b))
	}
	var apiKey APIKey
	if err := json.NewDecoder(res.Body).Decode(&apiKey); err != nil {
		return nil, err
	}
	return &apiKey, nil
}

// UpdateAPIKey updates an API key (PUT /api_keys/<key>/)
func (c *StadiaMapsManagementApiClient) UpdateAPIKey(key string, propertyID int64) (*APIKey, error) {
	url := fmt.Sprintf("%s/api_keys/%s/", c.HostURL, key)
	payload := map[string]interface{}{"property_id": propertyID}
	body, _ := json.Marshal(payload)
	req, err := http.NewRequest("PUT", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", c.ApiKey)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("failed to update API key: %s", string(b))
	}
	var apiKey APIKey
	if err := json.NewDecoder(res.Body).Decode(&apiKey); err != nil {
		return nil, err
	}
	return &apiKey, nil
}

// PatchAPIKey partially updates an API key (PATCH /api_keys/<key>/)
func (c *StadiaMapsManagementApiClient) PatchAPIKey(key string, updates map[string]interface{}) (*APIKey, error) {
	url := fmt.Sprintf("%s/api_keys/%s/", c.HostURL, key)
	body, _ := json.Marshal(updates)
	req, err := http.NewRequest("PATCH", url, bytes.NewBuffer(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", c.ApiKey)
	req.Header.Set("Content-Type", "application/json")
	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		b, _ := io.ReadAll(res.Body)
		return nil, fmt.Errorf("failed to patch API key: %s", string(b))
	}
	var apiKey APIKey
	if err := json.NewDecoder(res.Body).Decode(&apiKey); err != nil {
		return nil, err
	}
	return &apiKey, nil
}

// DeleteAPIKey deletes an API key (DELETE /api_keys/<key>/)
func (c *StadiaMapsManagementApiClient) DeleteAPIKey(key string) error {
	url := fmt.Sprintf("%s/api_keys/%s/", c.HostURL, key)
	req, err := http.NewRequest("DELETE", url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", c.ApiKey)
	res, err := c.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusNoContent {
		b, _ := io.ReadAll(res.Body)
		return fmt.Errorf("failed to delete API key: %s", string(b))
	}
	return nil
}
