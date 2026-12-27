package domain

import (
	"fmt"
	"net/url"
	"time"

	"github.com/google/uuid"
)

type Endpoint struct {
	Id        string    `json:"id"`
	Url       string    `json:"url"`
	IsActive  bool      `json:"isActive"`
	CreatedAt time.Time `json:"createdAt"`
	Secret    string    `json:"secret"`
}

func newEndpoint(url string) *Endpoint {
	if url == "" {
		fmt.Println("endpoint url cant be empty")
		return nil
	}
	return &Endpoint{
		Id:        uuid.NewString(),
		Url:       url,
		IsActive:  true,
		CreatedAt: time.Now(),
		Secret:    "leaveForNow",
	}
}

func (ep *Endpoint) Validate() error {
	u, err := url.ParseRequestURI(ep.Url)
	if err != nil {
		return fmt.Errorf("invalid url")
	}
	if u.Scheme != "http" && u.Scheme != "https" {
		return fmt.Errorf("invalid url scheme: %s", u.Scheme)
	}

	if ep.Secret == "" {
		return fmt.Errorf("empty secret")
	}

	return nil
}
