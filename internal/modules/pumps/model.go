package pumps

import "time"

// ─── Reading type ─────────────────────────────────────────────────────────────

type ReadingType string

const (
	ReadingTypeOpening ReadingType = "opening"
	ReadingTypeClosing ReadingType = "closing"
)

// ─── Domain models ────────────────────────────────────────────────────────────

// PumpReading is a single odometer snapshot on a nozzle at shift open or close.
type PumpReading struct {
	ID          string      `json:"id"`
	NozzleID    string      `json:"nozzle_id"`
	ShiftID     string      `json:"shift_id"`
	ReadingType ReadingType `json:"reading_type"`
	MeterValue  float64     `json:"meter_value"`
	RecordedBy  string      `json:"recorded_by"`
	RecordedAt  time.Time   `json:"recorded_at"`
	CreatedAt   time.Time   `json:"created_at"`
}

// PumpDowntime records a period when a pump was offline.
type PumpDowntime struct {
	ID         string     `json:"id"`
	PumpID     string     `json:"pump_id"`
	ShiftID    *string    `json:"shift_id,omitempty"`
	Reason     string     `json:"reason,omitempty"`
	StartedAt  time.Time  `json:"started_at"`
	EndedAt    *time.Time `json:"ended_at,omitempty"`
	RecordedBy string     `json:"recorded_by"`
	CreatedAt  time.Time  `json:"created_at"`
}

// ─── Request bodies ───────────────────────────────────────────────────────────

type CreateReadingReq struct {
	NozzleID    string      `json:"nozzle_id"`
	ShiftID     string      `json:"shift_id"`
	ReadingType ReadingType `json:"reading_type"`
	MeterValue  float64     `json:"meter_value"`
}

type CreateDowntimeReq struct {
	ShiftID *string `json:"shift_id"`
	Reason  string  `json:"reason"`
}
