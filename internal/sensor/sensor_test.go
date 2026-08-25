package sensor

import (
	"testing"
	"time"
)

func TestRegistryRegisterAndGet(t *testing.T) {
	r := NewRegistry()
	meta := Metadata{
		ID:       "temp-001",
		Name:     "Temperature Sensor 1",
		Type:     "temperature",
		Location: "section-A",
		MinValue: -20,
		MaxValue: 80,
	}

	err := r.Register(meta)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got, ok := r.Get("temp-001")
	if !ok {
		t.Fatal("expected to find registered sensor")
	}
	if got.Name != meta.Name {
		t.Errorf("expected name %q, got %q", meta.Name, got.Name)
	}

	err = r.Register(meta)
	if err == nil {
		t.Error("expected error for duplicate registration")
	}
}

func TestRegistryEmptyID(t *testing.T) {
	r := NewRegistry()
	err := r.Register(Metadata{ID: ""})
	if err == nil {
		t.Error("expected error for empty ID")
	}
}

func TestValidate(t *testing.T) {
	now := time.Date(2024, 1, 1, 12, 0, 0, 0, time.UTC)

	valid := Reading{
		SensorID:  "temp-001",
		Value:     25.5,
		Unit:      "°C",
		Timestamp: now,
	}
	if err := Validate(valid); err != nil {
		t.Errorf("expected no error for valid reading, got: %v", err)
	}

	noID := Reading{Value: 25.5, Unit: "°C", Timestamp: now}
	if err := Validate(noID); err == nil {
		t.Error("expected error for missing sensor ID")
	}

	noUnit := Reading{SensorID: "temp-001", Value: 25.5, Timestamp: now}
	if err := Validate(noUnit); err == nil {
		t.Error("expected error for missing unit")
	}

	noTime := Reading{SensorID: "temp-001", Value: 25.5, Unit: "°C"}
	if err := Validate(noTime); err == nil {
		t.Error("expected error for missing timestamp")
	}
}

func TestRegistryCount(t *testing.T) {
	r := NewRegistry()
	if r.Count() != 0 {
		t.Errorf("expected count 0, got %d", r.Count())
	}

	_ = r.Register(Metadata{ID: "s1", Name: "Sensor 1"})
	_ = r.Register(Metadata{ID: "s2", Name: "Sensor 2"})

	if r.Count() != 2 {
		t.Errorf("expected count 2, got %d", r.Count())
	}
}
