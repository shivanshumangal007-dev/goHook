package domain

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

type Endpoint struct {
	Id        string    `json:"id"`
	Url       string    `json:"url"`
	IsActive  bool      `json:"isActive"`
	CreatedAt time.Time `json:"createdAt"`
	Secret    string    `json:"-"`
}

// NewEndpoint creates the server-owned fields for an endpoint and validates the input.
func NewEndpoint(endpointURL string, secret string) (*Endpoint, error) {
	endpoint := &Endpoint{
		Id:        uuid.NewString(),
		Url:       endpointURL,
		IsActive:  true,
		CreatedAt: time.Now().UTC(),
		Secret:    secret,
	}

	if err := endpoint.Validate(); err != nil {
		return nil, err
	}
	return endpoint, nil
}

func (ep *Endpoint) Validate() error {
	if ep == nil {
		return fmt.Errorf("endpoint cannot be nil")
	}
	parsedURL, err := url.ParseRequestURI(ep.Url)
	if err != nil || parsedURL.Host == "" {
		return fmt.Errorf("invalid endpoint URL")
	}
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return fmt.Errorf("endpoint URL must use http or https")
	}
	if strings.TrimSpace(ep.Secret) == "" {
		return fmt.Errorf("endpoint secret cannot be empty")
	}
	return nil
}
