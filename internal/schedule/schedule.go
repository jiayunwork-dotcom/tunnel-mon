package schedule

import (
	"sort"
	"time"
)

type Priority int

const (
	PriorityLow Priority = iota
	PriorityMedium
	PriorityHigh
	PriorityCritical
)

type Task struct {
	ID       string
	Name     string
	DueDate  time.Time
	Priority Priority
	Interval time.Duration
	LastDone time.Time
}

func (t Task) IsOverdue(now time.Time) bool {
	return now.After(t.DueDate)
}

type Scheduler struct {
	tasks map[string]Task
}

func NewScheduler() *Scheduler {
	return &Scheduler{
		tasks: make(map[string]Task),
	}
}

func (s *Scheduler) AddTask(task Task) {
	s.tasks[task.ID] = task
}

func (s *Scheduler) RemoveTask(id string) {
	delete(s.tasks, id)
}

func (s *Scheduler) GetTask(id string) (Task, bool) {
	t, ok := s.tasks[id]
	return t, ok
}

func (s *Scheduler) DueTasks(now time.Time) []Task {
	var due []Task
	for _, t := range s.tasks {
		if !now.Before(t.DueDate) {
			due = append(due, t)
		}
	}
	sort.Slice(due, func(i, j int) bool {
		return due[i].Priority > due[j].Priority
	})
	return due
}

func (s *Scheduler) CompleteTask(id string, now time.Time) {
	t, ok := s.tasks[id]
	if !ok {
		return
	}
	t.LastDone = now
	if t.Interval > 0 {
		t.DueDate = now.Add(t.Interval)
	} else {
		delete(s.tasks, id)
		return
	}
	s.tasks[id] = t
}

func (s *Scheduler) Count() int {
	return len(s.tasks)
}

func (s *Scheduler) OverdueTasks(now time.Time) []Task {
	var overdue []Task
	for _, t := range s.tasks {
		if t.IsOverdue(now) {
			overdue = append(overdue, t)
		}
	}
	return overdue
}
