package shipping

import (
	"time"

	shippingdomain "commerce-platform/internal/domain/shipping"
)

type publicShippingZone struct {
	ID        uint      `json:"id"`
	Name      string    `json:"name"`
	Countries string    `json:"countries"`
	States    string    `json:"states"`
	Enabled   bool      `json:"enabled"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

func buildPublicShippingZone(zone shippingdomain.ShippingZone) publicShippingZone {
	return publicShippingZone{ID: zone.ID, Name: zone.Name, Countries: zone.Countries, States: zone.States, Enabled: zone.Enabled, CreatedAt: zone.CreatedAt, UpdatedAt: zone.UpdatedAt}
}
