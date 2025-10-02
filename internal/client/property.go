// Copyright (c) HashiCorp, Inc.

package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Property represents a property object.
type Property struct {
	ID        int64  `json:"id"`
	AccountID int64  `json:"account_id"`
	Name      string `json:"name"`
}

// CreateProperty creates a new property (POST /properties/)
func (c *StadiaMapsManagementApiClient) CreateProperty(name string) (*Property, error) {
	url := c.HostURL + "/properties/"
	payload := map[string]string{"name": name}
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
		return nil, fmt.Errorf("failed to create property: %s", string(b))
	}
	var property Property
	if err := json.NewDecoder(res.Body).Decode(&property); err != nil {
		return nil, err
	}
	return &property, nil
}

// ListProperties returns all properties for the account (GET /properties/)
func (c *StadiaMapsManagementApiClient) ListProperties() ([]Property, error) {
	url := c.HostURL + "/properties/"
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
		return nil, fmt.Errorf("failed to list properties: %s", string(b))
	}
	var properties []Property
	if err := json.NewDecoder(res.Body).Decode(&properties); err != nil {
		return nil, err
	}
	return properties, nil
}

// GetProperty returns details of a property (GET /properties/<property_id>/)
func (c *StadiaMapsManagementApiClient) GetProperty(propertyID int64) (*Property, error) {
	url := fmt.Sprintf("%s/properties/%d/", c.HostURL, propertyID)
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
		return nil, fmt.Errorf("failed to get property: %s", string(b))
	}
	var property Property
	if err := json.NewDecoder(res.Body).Decode(&property); err != nil {
		return nil, err
	}
	return &property, nil
}

// UpdateProperty updates a property (PUT /properties/<property_id>/)
func (c *StadiaMapsManagementApiClient) UpdateProperty(propertyID int64, name string) (*Property, error) {
	url := fmt.Sprintf("%s/properties/%d/", c.HostURL, propertyID)
	payload := map[string]string{"name": name}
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
		return nil, fmt.Errorf("failed to update property: %s", string(b))
	}
	var property Property
	if err := json.NewDecoder(res.Body).Decode(&property); err != nil {
		return nil, err
	}
	return &property, nil
}

// PatchProperty partially updates a property (PATCH /properties/<property_id>/)
func (c *StadiaMapsManagementApiClient) PatchProperty(propertyID int64, updates map[string]interface{}) (*Property, error) {
	url := fmt.Sprintf("%s/properties/%d/", c.HostURL, propertyID)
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
		return nil, fmt.Errorf("failed to patch property: %s", string(b))
	}
	var property Property
	if err := json.NewDecoder(res.Body).Decode(&property); err != nil {
		return nil, err
	}
	return &property, nil
}

// DeleteProperty deletes a property (DELETE /properties/<property_id>/)
func (c *StadiaMapsManagementApiClient) DeleteProperty(propertyID int64) error {
	url := fmt.Sprintf("%s/properties/%d/", c.HostURL, propertyID)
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
		return fmt.Errorf("failed to delete property: %s", string(b))
	}
	return nil
}
