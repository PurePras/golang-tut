package services

import (
	"context"
	"errors"
	"fmt"
	"task-processor/task-processor/internal/models"
	"time"
)

// TaskProcessor contains the actual business logic
// for processing a task.
type TaskProcessor struct{}

// NewTaskProcessor creates a new TaskProcessor.
func NewTaskProcessor() *TaskProcessor {
	return &TaskProcessor{}
}

// Process performs the actual task processing.
//
// TaskProcessor automatically implements
// interfaces.Processor because it has the required
// Process method.
func (p *TaskProcessor) Process(
	ctx context.Context,
	task *models.Task,
) error {

	// Validate the task before processing.
	if task.Priority < 0 {
		return errors.New("invalid task priority")
	}

	fmt.Printf(
		"Processing task: %s\n",
		task.Name,
	)

	// Change task status from Pending → Processing.
	task.MarkProcessing()

	// Simulate some work that takes 2 seconds.
	select {

	// Task processing completed successfully.
	case <-time.After(2 * time.Second):

		task.MarkCompleted()

		fmt.Printf(
			"Completed task: %s\n",
			task.Name,
		)

		return nil

	// Context was cancelled while processing.
	case <-ctx.Done():

		task.MarkFailed()

		return ctx.Err()
	}
}
