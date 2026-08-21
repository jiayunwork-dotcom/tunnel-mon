package trend

import (
	"testing"
	"time"
)

var t0 = time.Date(2025, 6, 1, 10, 0, 0, 0, time.UTC)

func TestConsecutiveRising(t *testing.T) {
	det, err := New(Config{ConsecutiveN: 3})
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	// feed 3 rising points
	det.Feed("S1", Point{Time: t0, Value: 1.0})
	det.Feed("S1", Point{Time: t0.Add(time.Minute), Value: 2.0})
	rising := det.Feed("S1", Point{Time: t0.Add(2 * time.Minute), Value: 3.0})

	if !rising {
		t.Error("expected rising=true after 3 consecutive increases")
	}
	if !det.IsRising("S1") {
		t.Error("IsRising(S1) should be true")
	}
}

func TestNotEnoughPoints(t *testing.T) {
	det, _ := New(Config{ConsecutiveN: 4})

	det.Feed("S1", Point{Time: t0, Value: 1.0})
	det.Feed("S1", Point{Time: t0.Add(time.Minute), Value: 2.0})
	rising := det.Feed("S1", Point{Time: t0.Add(2 * time.Minute), Value: 3.0})

	if rising {
		t.Error("only 3 points but N=4, should not trigger")
	}
}

func TestDecreaseBreaksRun(t *testing.T) {
	det, _ := New(Config{ConsecutiveN: 3})

	det.Feed("S1", Point{Time: t0, Value: 1.0})
	det.Feed("S1", Point{Time: t0.Add(time.Minute), Value: 2.0})
	// decrease
	det.Feed("S1", Point{Time: t0.Add(2 * time.Minute), Value: 1.5})
	rising := det.Feed("S1", Point{Time: t0.Add(3 * time.Minute), Value: 2.5})

	if rising {
		t.Error("decrease broke the run, only 2 consecutive rises after")
	}
}

func TestGapBreaksSequence(t *testing.T) {
	det, _ := New(Config{ConsecutiveN: 3, MaxGap: 5 * time.Minute})

	det.Feed("S1", Point{Time: t0, Value: 1.0})
	det.Feed("S1", Point{Time: t0.Add(time.Minute), Value: 2.0})
	// gap of 10 minutes exceeds MaxGap of 5 minutes
	rising := det.Feed("S1", Point{Time: t0.Add(11 * time.Minute), Value: 3.0})

	if rising {
		t.Error("gap should break the consecutive run")
	}
	if det.IsRising("S1") {
		t.Error("IsRising should be false after gap")
	}
}

func TestGapThenRebuilds(t *testing.T) {
	det, _ := New(Config{ConsecutiveN: 3, MaxGap: 5 * time.Minute})

	det.Feed("S1", Point{Time: t0, Value: 1.0})
	det.Feed("S1", Point{Time: t0.Add(time.Minute), Value: 2.0})
	// gap breaks
	det.Feed("S1", Point{Time: t0.Add(11 * time.Minute), Value: 3.0})
	// now rebuild run
	det.Feed("S1", Point{Time: t0.Add(12 * time.Minute), Value: 4.0})
	rising := det.Feed("S1", Point{Time: t0.Add(13 * time.Minute), Value: 5.0})

	if !rising {
		t.Error("should trigger after rebuilding 3 consecutive points post-gap")
	}
}

func TestMultipleSensorsIndependent(t *testing.T) {
	det, _ := New(Config{ConsecutiveN: 2})

	det.Feed("A", Point{Time: t0, Value: 1.0})
	det.Feed("A", Point{Time: t0.Add(time.Minute), Value: 2.0})
	det.Feed("B", Point{Time: t0, Value: 10.0})
	det.Feed("B", Point{Time: t0.Add(time.Minute), Value: 9.0}) // decrease

	if !det.IsRising("A") {
		t.Error("A should be rising")
	}
	if det.IsRising("B") {
		t.Error("B should not be rising")
	}
}

func TestEqualValueDoesNotRise(t *testing.T) {
	det, _ := New(Config{ConsecutiveN: 2})

	det.Feed("S1", Point{Time: t0, Value: 5.0})
	rising := det.Feed("S1", Point{Time: t0.Add(time.Minute), Value: 5.0})

	if rising {
		t.Error("equal values should not count as rising")
	}
}

func TestNewRejectsBadConfig(t *testing.T) {
	if _, err := New(Config{ConsecutiveN: 1}); err == nil {
		t.Error("ConsecutiveN=1 should be rejected")
	}
	if _, err := New(Config{ConsecutiveN: 2, MaxGap: -time.Second}); err == nil {
		t.Error("negative MaxGap should be rejected")
	}
}

func TestReset(t *testing.T) {
	det, _ := New(Config{ConsecutiveN: 2})
	det.Feed("S1", Point{Time: t0, Value: 1.0})
	det.Feed("S1", Point{Time: t0.Add(time.Minute), Value: 2.0})

	det.Reset()
	if det.IsRising("S1") {
		t.Error("after Reset, should not be rising")
	}
	if len(det.Sensors()) != 0 {
		t.Error("after Reset, sensors should be empty")
	}
}
