// Package schedule 提供隧道维护任务调度功能。
// 用于管理周期性检查和维护任务的计划与执行。
package schedule

import (
	"sort"
	"time"
)

// Priority 表示任务优先级
type Priority int

const (
	// PriorityLow 低优先级
	PriorityLow Priority = iota
	// PriorityMedium 中优先级
	PriorityMedium
	// PriorityHigh 高优先级
	PriorityHigh
	// PriorityCritical 紧急优先级
	PriorityCritical
)

// Task 表示一个维护任务
type Task struct {
	ID       string
	Name     string
	DueDate  time.Time
	Priority Priority
	Interval time.Duration // 重复间隔，0表示单次任务
	LastDone time.Time
}

// IsOverdue 判断任务是否已过期
func (t Task) IsOverdue(now time.Time) bool {
	return now.After(t.DueDate)
}

// Scheduler 管理维护任务调度
type Scheduler struct {
	tasks map[string]Task
}

// NewScheduler 创建新的任务调度器
func NewScheduler() *Scheduler {
	return &Scheduler{
		tasks: make(map[string]Task),
	}
}

// AddTask 添加任务
func (s *Scheduler) AddTask(task Task) {
	s.tasks[task.ID] = task
}

// RemoveTask 移除任务
func (s *Scheduler) RemoveTask(id string) {
	delete(s.tasks, id)
}

// GetTask 获取指定任务
func (s *Scheduler) GetTask(id string) (Task, bool) {
	t, ok := s.tasks[id]
	return t, ok
}

// DueTasks 返回当前时间已到期的任务列表，按优先级排序
func (s *Scheduler) DueTasks(now time.Time) []Task {
	var due []Task
	for _, t := range s.tasks {
		if !now.Before(t.DueDate) {
			due = append(due, t)
		}
	}
	// 按优先级降序排序
	sort.Slice(due, func(i, j int) bool {
		return due[i].Priority > due[j].Priority
	})
	return due
}

// CompleteTask 标记任务完成，如果是周期性任务则更新下次执行时间
func (s *Scheduler) CompleteTask(id string, now time.Time) {
	t, ok := s.tasks[id]
	if !ok {
		return
	}
	t.LastDone = now
	if t.Interval > 0 {
		t.DueDate = now.Add(t.Interval)
	} else {
		// 单次任务完成后删除
		delete(s.tasks, id)
		return
	}
	s.tasks[id] = t
}

// Count 返回任务总数
func (s *Scheduler) Count() int {
	return len(s.tasks)
}

// OverdueTasks 返回所有超期未完成的任务
func (s *Scheduler) OverdueTasks(now time.Time) []Task {
	var overdue []Task
	for _, t := range s.tasks {
		if t.IsOverdue(now) {
			overdue = append(overdue, t)
		}
	}
	return overdue
}
