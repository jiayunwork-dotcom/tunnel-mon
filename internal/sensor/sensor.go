package sensor

import (
	"errors"
	"fmt"
	"time"
)

type Reading struct {
	SensorID  string
	Value     float64
	Unit      string
	Timestamp time.Time
}

type Metadata struct {
	ID       string
	Name     string
	Type     string
	Location string
	MinValue float64
	MaxValue float64
}

type Registry struct {
	sensors map[string]Metadata
}

func NewRegistry() *Registry {
	return &Registry{
		sensors: make(map[string]Metadata),
	}
}

func (r *Registry) Register(meta Metadata) error {
	if meta.ID == "" {
		return errors.New("sensor ID cannot be empty")
	}
	if _, exists := r.sensors[meta.ID]; exists {
		return fmt.Errorf("sensor %s already registered", meta.ID)
	}
	r.sensors[meta.ID] = meta
	return nil
}

func (r *Registry) Get(id string) (Metadata, bool) {
	meta, ok := r.sensors[id]
	return meta, ok
}

func (r *Registry) List() []Metadata {
	result := make([]Metadata, 0, len(r.sensors))
	for _, meta := range r.sensors {
		result = append(result, meta)
	}
	return result
}

func (r *Registry) Count() int {
	return len(r.sensors)
}

func Validate(reading Reading) error {
	if reading.SensorID == "" {
		return errors.New("sensor ID is required")
	}
	if reading.Unit == "" {
		return errors.New("unit is required")
	}
	if reading.Timestamp.IsZero() {
		return errors.New("timestamp is required")
	}
	return nil
}
