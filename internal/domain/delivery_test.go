package domain

import (
	"testing"
	"time"
)

func TestDeliveryTransitionTo(t *testing.T) {
	tests := []struct {
		name        string
		current     StatusEnum
		next        StatusEnum
		shouldError bool
	}{
		{
			name:        "Pending to InFlight",
			current:     StatusPending,
			next:        StatusInFlight,
			shouldError: false,
		},
		{
			name:        "InFlight to Delivered",
			current:     StatusInFlight,
			next:        StatusDelivered,
			shouldError: false,
		},
		{
			name:        "InFlight to Retrying",
			current:     StatusInFlight,
			next:        StatusRetrying,
			shouldError: false,
		},
		{
			name:        "Delivered to Pending",
			current:     StatusDelivered,
			next:        StatusPending,
			shouldError: true,
		},
		{
			name:        "Pending to Delivered",
			current:     StatusPending,
			next:        StatusDelivered,
			shouldError: true,
		},
		{
			name:        "Cancelled to InFlight",
			current:     StatusCancelled,
			next:        StatusInFlight,
			shouldError: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			delivery := Delivery{
				Status: tt.current,
			}

			_, err := delivery.TransitionTo(tt.next)

			if tt.shouldError && err == nil {
				t.Errorf("expected an error, but got nil")
			}

			if !tt.shouldError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}

			if !tt.shouldError && delivery.Status != tt.next {
				t.Errorf(
					"expected status %s, got %s",
					tt.next,
					delivery.Status,
				)
			}

			if tt.shouldError && delivery.Status != tt.current {
				t.Errorf(
					"status changed after invalid transition: expected %s, got %s",
					tt.current,
					delivery.Status,
				)
			}
		})
	}
}

func TestDeliveryValidate(t *testing.T) {
	tests := []struct {
		name     string
		delivery Delivery
		wantErr  bool
	}{
		{
			name: "valid delivery",
			delivery: Delivery{
				Id:         "dlv-1",
				EventId:    "evt-1",
				EndpointId: "endpoint-1",
				Status:     StatusPending,
				Attempts:   0,
			},
			wantErr: false,
		},
		{
			name: "empty delivery id",
			delivery: Delivery{
				EventId:    "evt-1",
				EndpointId: "endpoint-1",
				Status:     StatusPending,
			},
			wantErr: true,
		},
		{
			name: "negative attempts",
			delivery: Delivery{
				Id:         "dlv-1",
				EventId:    "evt-1",
				EndpointId: "endpoint-1",
				Status:     StatusPending,
				Attempts:   -1,
			},
			wantErr: true,
		},
		{
			name: "empty endpoint id",
			delivery: Delivery{
				Id:      "dlv-1",
				EventId: "evt-1",
				Status:  StatusPending,
			},
			wantErr: true,
		},
		{
			name: "empty event id",
			delivery: Delivery{
				Id:         "dlv-1",
				EndpointId: "endpoint-1",
				Status:     StatusPending,
			},
			wantErr: true,
		},
		{
			name: "empty status",
			delivery: Delivery{
				Id:         "dlv-1",
				EventId:    "evt-1",
				EndpointId: "endpoint-1",
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.delivery.Validate()

			if (err != nil) != tt.wantErr {
				t.Errorf("Validate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestNewDelivery(t *testing.T) {
	d, err := NewDelivery("evt-1", "endpoint-1")
	if err != nil {
		t.Fatalf("unexpected constructor error: %v", err)
	}

	if d.Id == "" {
		t.Error("expected generated delivery id")
	}

	if d.EventId != "evt-1" || d.EndpointId != "endpoint-1" {
		t.Error("event or endpoint ID was not assigned correctly")
	}

	if d.Status != StatusPending {
		t.Errorf("expected pending status, got %s", d.Status)
	}

	if d.Attempts != 0 {
		t.Errorf("expected 0 attempts, got %d", d.Attempts)
	}

	if d.NextAttemptAt.Before(time.Now()) {
		t.Error("expected next attempt time to be in the future")
	}
}
