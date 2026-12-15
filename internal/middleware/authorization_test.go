package middleware

import (
	"context"
	"testing"
)

func TestIsResourceOwner(t *testing.T) {
	tests := []struct {
		name            string
		userID          uint64
		resourceOwnerID uint64
		hasUser         bool
		expected        bool
	}{
		{
			name:            "user owns resource",
			userID:          1,
			resourceOwnerID: 1,
			hasUser:         true,
			expected:        true,
		},
		{
			name:            "user does not own resource",
			userID:          1,
			resourceOwnerID: 2,
			hasUser:         true,
			expected:        false,
		},
		{
			name:            "user not authenticated",
			resourceOwnerID: 1,
			hasUser:         false,
			expected:        false,
		},
		{
			name:            "invalid resource owner",
			userID:          1,
			resourceOwnerID: 0,
			hasUser:         true,
			expected:        false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()

			if tt.hasUser {
				ctx = context.WithValue(ctx, userIDKey, tt.userID)
			}

			result := IsResourceOwner(ctx, tt.resourceOwnerID)

			if result != tt.expected {
				t.Errorf(
					"expected %v, got %v",
					tt.expected,
					result,
				)
			}
		})
	}
}
