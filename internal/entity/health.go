package entity

type HealthStatus string

const (
	Good     HealthStatus = "good"     // all is good
	Moderate HealthStatus = "moderate" // need more attention, may be health up
	Sick     HealthStatus = "sick"     // need treatment
)
