package events

import (
	"encoding/json"
	"errors"
	"time"
)

// Event is a single tracked event as received from a client SDK.
type Event struct {
	APIKey      string                 `json:"api_key"`
	Name        string                 `json:"event"`
	AnonymousID string                 `json:"anonymous_id"`
	UserID      string                 `json:"user_id"`
	URL         string                 `json:"url"`
	Referrer    string                 `json:"referrer"`
	Properties  map[string]interface{} `json:"properties"`

	// Set server-side, not read from the client payload.
	ProjectID string    `json:"-"`
	UserAgent string    `json:"-"`
	Timestamp time.Time `json:"-"`
}

func (e *Event) Validate() error {
	if e.APIKey == "" {
		return errors.New("api_key is required")
	}
	if e.Name == "" {
		return errors.New("event is required")
	}
	if e.AnonymousID == "" && e.UserID == "" {
		return errors.New("anonymous_id or user_id is required")
	}
	return nil
}

func (e *Event) PropertiesJSON() (string, error) {
	if e.Properties == nil {
		return "{}", nil
	}
	b, err := json.Marshal(e.Properties)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
