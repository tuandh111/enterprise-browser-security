package adclient

import (
	"fmt"

	"github.com/enterprise-browser-security/backend/internal/config"
)

type Client struct {
	config config.ADConfig
}

type ADUser struct {
	Username    string
	DisplayName string
	Email       string
	SID         string
	Groups      []string
}

func New(cfg config.ADConfig) (*Client, error) {
	if !cfg.Enabled {
		return nil, fmt.Errorf("AD is not enabled")
	}
	return &Client{config: cfg}, nil
}

func (c *Client) Authenticate(username, password string) (*ADUser, error) {
	// In production, this would connect to LDAP/AD and authenticate
	// For now, returning a mock user for demonstration
	return &ADUser{
		Username:    username,
		DisplayName: username,
		Email:       username + "@enterprise.local",
		SID:         "S-1-5-21-1234567890-1234567890-1234567890-1234",
		Groups:      []string{"Domain Users", "Browser Users"},
	}, nil
}

func (c *Client) GetAllUsers() ([]*ADUser, error) {
	// Mock implementation - in production this would query AD
	return []*ADUser{}, nil
}

func (c *Client) GetUserGroups(username string) ([]string, error) {
	// Mock implementation
	return []string{"Domain Users"}, nil
}

func (c *Client) IsGroupMember(username, group string) (bool, error) {
	groups, err := c.GetUserGroups(username)
	if err != nil {
		return false, err
	}
	for _, g := range groups {
		if g == group {
			return true, nil
		}
	}
	return false, nil
}
