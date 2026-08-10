package worker

import (
	"context"
	"fmt"
	"task-processor/task-processor/internal/interfaces"
	"task-processor/task-processor/internal/models"
	"time"
)

type Worker struct {
	ID        int
	processor interfaces.Processor
}

func New(id int, processor interfaces.Process) *Worker {
	return &Worker{
		ID:        id,
		processor: processor,
	}
}
func (w *Worker) Process(
	ctx context.Context, task *models.Task,
) error {
	return w.processor.Process(ctx, task)
}

// func (w *Worker) Process(ctx context.Context, task *models.Task) error {
// 	fmt.Printf(
// 		"Worker %d started task: %s\n",
// 		w.ID,
// 		task.Name,
// 	)

// 	task.MarkProcessing()

// 	select {
// 	case <-time.After(2 * time.Second):
// 		task.MarkCompleted()

// 		fmt.Printf(
// 			"Worker %d completed task: %s\n",
// 			w.ID,
// 			task.Name,
// 		)

// 		return nil

// 	case <-ctx.Done():
// 		task.MarkFailed()

// 		fmt.Printf(
// 			"Worker %d cancelled task: %s\n",
// 			w.ID,
// 			task.Name,
// 		)

// 		return ctx.Err()
// 	}
// }
