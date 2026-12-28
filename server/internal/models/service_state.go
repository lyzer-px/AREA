package models

import "time"

// ServiceState is whether a service of the catalogue is enabled, a row of SERVICES. The service itself, its name
// and its Actions, is code (catalog.Service): the row holds only what an admin changes (UC-M3).
type ServiceState struct {
	ID             string `gorm:"primaryKey"`
	Enabled        bool
	DisabledReason *string // set while the service is disabled
	UpdatedAt      time.Time
}

// TableName is SERVICES.
func (ServiceState) TableName() string { return "services" }
