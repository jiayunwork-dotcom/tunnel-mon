package schedule

import (
	"testing"
	"time"
)

func TestAddAndGetTask(t *testing.T) {
	s := NewScheduler()
	task := Task{
		ID:       "maint-001",
		Name:     "通风设备检查",
		DueDate:  time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC),
		Priority: PriorityHigh,
		Interval: 7 * 24 * time.Hour,
	}

	s.AddTask(task)
	got, ok := s.GetTask("maint-001")
	if !ok {
		t.Fatal("expected to find task")
	}
	if got.Name != task.Name {
		t.Errorf("expected name %q, got %q", task.Name, got.Name)
	}
	if s.Count() != 1 {
		t.Errorf("expected count 1, got %d", s.Count())
	}
}

func TestDueTasks(t *testing.T) {
	s := NewScheduler()
	now := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)

	s.AddTask(Task{ID: "1", Name: "Task A", DueDate: now.Add(-1 * time.Hour), Priority: PriorityLow})
	s.AddTask(Task{ID: "2", Name: "Task B", DueDate: now.Add(-2 * time.Hour), Priority: PriorityHigh})
	s.AddTask(Task{ID: "3", Name: "Task C", DueDate: now.Add(1 * time.Hour), Priority: PriorityCritical})

	due := s.DueTasks(now)
	if len(due) != 2 {
		t.Fatalf("expected 2 due tasks, got %d", len(due))
	}
	if due[0].Priority < due[1].Priority {
		t.Error("expected tasks sorted by priority descending")
	}
}

func TestCompletePeriodicTask(t *testing.T) {
	s := NewScheduler()
	now := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)
	interval := 7 * 24 * time.Hour

	s.AddTask(Task{
		ID:       "periodic-1",
		Name:     "周期检查",
		DueDate:  now,
		Priority: PriorityMedium,
		Interval: interval,
	})

	s.CompleteTask("periodic-1", now)

	got, ok := s.GetTask("periodic-1")
	if !ok {
		t.Fatal("periodic task should still exist after completion")
	}
	expectedDue := now.Add(interval)
	if !got.DueDate.Equal(expectedDue) {
		t.Errorf("expected due date %v, got %v", expectedDue, got.DueDate)
	}
}

func TestCompleteOneTimeTask(t *testing.T) {
	s := NewScheduler()
	now := time.Date(2024, 1, 15, 0, 0, 0, 0, time.UTC)

	s.AddTask(Task{
		ID:       "once-1",
		Name:     "单次任务",
		DueDate:  now,
		Priority: PriorityLow,
		Interval: 0,
	})

	s.CompleteTask("once-1", now)

	_, ok := s.GetTask("once-1")
	if ok {
		t.Error("one-time task should be removed after completion")
	}
}

func TestIsOverdue(t *testing.T) {
	now := time.Date(2024, 1, 15, 12, 0, 0, 0, time.UTC)
	task := Task{DueDate: now.Add(-1 * time.Hour)}
	if !task.IsOverdue(now) {
		t.Error("expected task to be overdue")
	}

	future := Task{DueDate: now.Add(1 * time.Hour)}
	if future.IsOverdue(now) {
		t.Error("expected task not to be overdue")
	}
}
