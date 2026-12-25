package domain

import "testing"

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
