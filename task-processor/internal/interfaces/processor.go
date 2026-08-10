package interfaces

import (
	"context"
	"task-processor/task-processor/internal/models"
)

type Processor interface {
	Process(ctx context.Context, task *models.Task) error
}
