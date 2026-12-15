package middleware

import "context"

// IsResourceOwner checks whether the authenticated user
// owns the requested resource.
func IsResourceOwner(ctx context.Context, resourceOwnerID uint64) bool {
	// Get authenticated user ID from request context.
	userID, ok := UserIDFromContext(ctx)
	if !ok {
		return false
	}

	// Reject invalid resource owner IDs.
	if resourceOwnerID == 0 {
		return false
	}

	// Check whether the authenticated user owns the resource.
	return userID == resourceOwnerID
}
