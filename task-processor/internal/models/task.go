// package main
// every folder becomes a package
package models

import "time"

// task struct only use by models
// Task big letter struct can be exported, other packages can use it
type Task struct {
	ID          int
	Name        string
	Status      string
	CreatedAt   time.Time
	Priority    int
	CompletedAt time.Time
	Description string // 2nd exercise
}

const (
	StatusPending    = "Pending"
	StatusProcessing = "Processing"
	StatusCompleted  = "Completed"
	StatusFailed     = "Failed" //1st exercise
)

// new task
func NewTask(id int, name string, priority int) *Task {
	return &Task{
		ID:        id,
		Name:      name,
		Priority:  priority,
		Status:    StatusPending,
		CreatedAt: time.Now(),
	}
}

// MarkProcessing changes the task status
func (t *Task) MarkProcessing() {
	t.Status = StatusProcessing
}

// MarkCompleted marks the task as completed
func (t *Task) MarkCompleted() {
	t.Status = StatusCompleted
	t.CompletedAt = time.Now()
}

//IsCompleted reports whether the task has finished
func (t Task) IsCompleted() bool {
	return t.Status == StatusCompleted
}

// MarkFailed method modify the status to Failed
func (t *Task) MarkFailed() {
	t.Status = StatusFailed
}

// IsPending
func (t Task) IsPending() bool {
	return t.Status == StatusPending
}

// IsHighPriority
func (t Task) IsHighPriority() bool {
	// if t.Priority >= 5 {
	// 	return true
	// } else {
	// 	return false
	// }
	return t.Priority >= 5
}
