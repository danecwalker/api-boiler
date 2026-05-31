package users

import "time"

// User is the domain model for this slice. Keep domain fields free from JSON
// and database tags; translate at the edges in DTOs/repositories.
type User struct {
	ID        string
	Email     string
	Name      string
	CreatedAt time.Time
	UpdatedAt time.Time
}
