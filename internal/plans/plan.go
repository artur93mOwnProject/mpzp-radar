// Package plans fetches and parses local spatial development plans
// published by the City of Poznań (poznan.pl).
package plans

import (
	"encoding/json"
	"time"
)

// Geometry is the GeoJSON geometry of a plan boundary.
type Geometry struct {
	Type string `json:"type"`
	// Coordinates stays raw because its nesting depth depends on Type.
	Coordinates json.RawMessage `json:"coordinates"`
}

// Plan is a single local spatial development plan.
type Plan struct {
	ID                 string
	Code               string
	Name               string
	StartResolution    string
	StartedOn          time.Time
	AdoptionResolution string
	AdoptedOn          time.Time
	Journal            string
	PublishedOn        time.Time
	URL                string
	Geometry           Geometry
}
