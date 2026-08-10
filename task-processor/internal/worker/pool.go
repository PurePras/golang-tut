package worker

import (
	"context"
	"fmt"
	"sync"
	"task-processor/task-processor/internal/interfaces"
	"task-processor/task-processor/internal/models"
)

type Pool struct {
	workers   int
	tasks     chan *models.Task
	wg        sync.WaitGroup
	processor interfaces.Processor
}

func NewPool(workerCount int, processor interfaces.Processor) *Pool {
	return &Pool{
		workers:   workerCount,
		tasks:     make(chan *models.Task),
		processor: processor,
	}
}
func (p *Pool) Start(ctx context.Context) {
	for i := 1; i <= p.workers; i++ {
		w := New(i, p.processor)
		p.wg.Add(1)
		go func() {
			defer p.wg.Done()
			// for task := range p.tasks {
			// 	w.Process(task)
			// }
			for {
				select {
				case task, ok := <-p.tasks:
					if !ok {
						return
					}
					if err := w.Process(ctx, task); err != nil {
						// fmt.Println("task failed", err)
						_ = err
					}

				case <-ctx.Done():
					return
				}
			}
		}()
	}
}
func (p *Pool) Submit(task *models.Task) {
	p.tasks <- task
}
func (p *Pool) Stop() {
	close(p.tasks)
	p.wg.Wait()
}
