package domain

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	WildcardEventType   = "*"
	DefaultRateLimitRPS = 10
	MaxRateLimitRPS     = 1000
	secretPrefix        = "whsec_"
	maxURLLen           = 2048
	maxDescriptionLen   = 500
	maxEventTypeLen     = 255 // matches events.event_type VARCHAR(255)
)

type Endpoint struct {
	ID           string    `json:"id"`
	URL          string    `json:"url"`
	Description  string    `json:"description"`
	EventTypes   []string  `json:"event_types"`
	RateLimitRPS int       `json:"rate_limit_rps"`
	IsActive     bool      `json:"is_active"`
	CreatedAt    time.Time `json:"created_at"`
	Secret       string    `json:"-"` // never serialized; see the create response below
}

// NewEndpointInput is what the caller is allowed to choose.
// ID, secret, timestamps and IsActive are server-owned.
type NewEndpointInput struct {
	URL          string
	Description  string
	EventTypes   []string // empty means all events
	RateLimitRPS int      // 0 means default
}

func NewEndpoint(in NewEndpointInput, now time.Time) (*Endpoint, error) {
	secret, err := generateSecret()
	if err != nil {
		return nil, err
	}

	types := in.EventTypes
	if len(types) == 0 {
		types = []string{WildcardEventType}
	}
	rps := in.RateLimitRPS
	if rps == 0 {
		rps = DefaultRateLimitRPS
	}

	ep := &Endpoint{
		ID:           uuid.NewString(),
		URL:          strings.TrimSpace(in.URL),
		Description:  strings.TrimSpace(in.Description),
		EventTypes:   types,
		RateLimitRPS: rps,
		IsActive:     true,
		CreatedAt:    now.UTC(),
		Secret:       secret,
	}
	if err := ep.Validate(); err != nil {
		return nil, err
	}
	return ep, nil
}

// Matches reports whether this endpoint should receive an event of the given type.
func (ep *Endpoint) Matches(eventType string) bool {
	if !ep.IsActive {
		return false
	}
	for _, t := range ep.EventTypes {
		if t == WildcardEventType || t == eventType {
			return true
		}
	}
	return false
}

func (ep *Endpoint) Validate() error {
	if ep == nil {
		return fmt.Errorf("endpoint cannot be nil")
	}
	if ep.ID == "" {
		return fmt.Errorf("endpoint id cannot be empty")
	}

	if len(ep.URL) > maxURLLen {
		return fmt.Errorf("endpoint URL is too long (max %d characters)", maxURLLen)
	}
	u, err := url.ParseRequestURI(ep.URL)
	if err != nil || u.Host == "" {
		return fmt.Errorf("invalid endpoint URL")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("endpoint URL must use http or https")
	}
	if u.User != nil {
		return fmt.Errorf("endpoint URL must not contain credentials")
	}

	if strings.TrimSpace(ep.Secret) == "" {
		return fmt.Errorf("endpoint secret cannot be empty")
	}
	if len(ep.Description) > maxDescriptionLen {
		return fmt.Errorf("description is too long (max %d characters)", maxDescriptionLen)
	}
	if ep.RateLimitRPS < 1 || ep.RateLimitRPS > MaxRateLimitRPS {
		return fmt.Errorf("rate limit must be between 1 and %d requests per second", MaxRateLimitRPS)
	}

	if len(ep.EventTypes) == 0 {
		return fmt.Errorf("endpoint must have at least one event type")
	}
	for _, t := range ep.EventTypes {
		if t == WildcardEventType {
			continue
		}
		if err := validateEventType(t); err != nil {
			return fmt.Errorf("invalid endpoint event type: %w", err)
		}
	}
	return nil
}

func generateSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("generate secret: %w", err)
	}
	return secretPrefix + base64.RawURLEncoding.EncodeToString(b), nil
}
