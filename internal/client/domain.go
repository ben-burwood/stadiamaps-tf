// Copyright (c) HashiCorp, Inc.

package client

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

// Domain represents a domain object.
type Domain struct {
	ID         int64  `json:"id"`
	PropertyID int64  `json:"property_id"`
	BaseDomain string `json:"base_domain"`
	Wildcard   bool   `json:"wildcard"`
	Subdomain  string `json:"subdomain"`
}

// CreateDomain creates a new domain (POST /domains/)
func (c *StadiaMapsManagementApiClient) CreateDomain(propertyID int64, baseDomain string, wildcard bool, subdomain string) (*Domain, error) {
	url := c.HostURL + "/domains/"
	payload := map[string]interface{}{
		"property_id": propertyID,
		"base_domain": baseDomain,
		"wildcard":    wildcard,
		"subdomain":   subdomain,
	}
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
		return nil, fmt.Errorf("failed to create domain: %s", string(b))
	}
	var domain Domain
	if err := json.NewDecoder(res.Body).Decode(&domain); err != nil {
		return nil, err
	}
	return &domain, nil
}

// ListDomains returns all domains for the account (GET /domains/)
func (c *StadiaMapsManagementApiClient) ListDomains() ([]Domain, error) {
	url := c.HostURL + "/domains/"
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
		return nil, fmt.Errorf("failed to list domains: %s", string(b))
	}
	var domains []Domain
	if err := json.NewDecoder(res.Body).Decode(&domains); err != nil {
		return nil, err
	}
	return domains, nil
}

// GetDomain returns details of a domain (GET /domains/<domain_id>/)
func (c *StadiaMapsManagementApiClient) GetDomain(domainID int64) (*Domain, error) {
	url := fmt.Sprintf("%s/domains/%d/", c.HostURL, domainID)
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
		return nil, fmt.Errorf("failed to get domain: %s", string(b))
	}
	var domain Domain
	if err := json.NewDecoder(res.Body).Decode(&domain); err != nil {
		return nil, err
	}
	return &domain, nil
}

// UpdateDomain updates a domain (PUT /domains/<domain_id>/)
func (c *StadiaMapsManagementApiClient) UpdateDomain(domainID int64, baseDomain string, wildcard bool, subdomain string) (*Domain, error) {
	url := fmt.Sprintf("%s/domains/%d/", c.HostURL, domainID)
	payload := map[string]interface{}{
		"base_domain": baseDomain,
		"wildcard":    wildcard,
		"subdomain":   subdomain,
	}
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
		return nil, fmt.Errorf("failed to update domain: %s", string(b))
	}
	var domain Domain
	if err := json.NewDecoder(res.Body).Decode(&domain); err != nil {
		return nil, err
	}
	return &domain, nil
}

// PatchDomain partially updates a domain (PATCH /domains/<domain_id>/)
func (c *StadiaMapsManagementApiClient) PatchDomain(domainID int64, updates map[string]interface{}) (*Domain, error) {
	url := fmt.Sprintf("%s/domains/%d/", c.HostURL, domainID)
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
		return nil, fmt.Errorf("failed to patch domain: %s", string(b))
	}
	var domain Domain
	if err := json.NewDecoder(res.Body).Decode(&domain); err != nil {
		return nil, err
	}
	return &domain, nil
}

// DeleteDomain deletes a domain (DELETE /domains/<domain_id>/)
func (c *StadiaMapsManagementApiClient) DeleteDomain(domainID int64) error {
	url := fmt.Sprintf("%s/domains/%d/", c.HostURL, domainID)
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
		return fmt.Errorf("failed to delete domain: %s", string(b))
	}
	return nil
}
