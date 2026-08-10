package main

import (
	"fmt"
	// "sync"
	"task-processor/task-processor/internal/models"
	"task-processor/task-processor/internal/worker"
)

// func main() {
// 	// task := models.NewTask(
// 	// 	1, "send Welcome Email", 3,
// 	// )
// 	// fmt.Println("Initial Status:", task.Status)
// 	// w := worker.New(1)
// 	// w.Process(task)
// 	// fmt.Println("Final Status : ", task.Status)
// 	task1 := models.NewTask(1, "Send Email", 10)
// 	task2 := models.NewTask(2, "Generate PDF", 11)
// 	task3 := models.NewTask(3, "Resize Image", 12)
// 	fmt.Println("initial status : ", task1.Status)
// 	worker1 := worker.New(1)
// 	go worker1.Process(task1)
// 	fmt.Println("Final status : ", task1.Status)

// 	fmt.Println("initial status : ", task2.Status)
// 	worker2 := worker.New(2)
// 	go worker2.Process(task2)
// 	fmt.Println("Final status : ", task2.Status)
// 	fmt.Println("initial status : ", task3.Status)
// 	worker3 := worker.New(3)
// 	go worker3.Process(task3)
// 	fmt.Println("Final status : ", task3.Status)

// }
// func main() {

// 	task1 := models.NewTask(1, "Send Email", 10)
// 	task2 := models.NewTask(2, "Generate PDF", 11)
// 	task3 := models.NewTask(3, "Resize Image", 12)
// 	task4 := models.NewTask(4, "Resize Image", 13)
// 	task5 := models.NewTask(5, "Resize Image", 14)

// 	worker1 := worker.New(1)
// 	worker2 := worker.New(2)
// 	worker3 := worker.New(3)
// 	worker4 := worker.New(4)
// 	worker5 := worker.New(5)

// 	var wg sync.WaitGroup
// 	wg.Add(5)
// 	go func() {
// 		defer wg.Done()
// 		worker1.Process(task1)
// 	}()
// 	go func() {
// 		defer wg.Done()
// 		worker2.Process(task2)
// 	}()
// 	go func() {
// 		defer wg.Done()
// 		worker3.Process(task3)
// 	}()
// 	go func() {
// 		defer wg.Done()
// 		worker4.Process(task4)
// 	}()
// 	go func() {
// 		defer wg.Done()
// 		worker5.Process(task5)
// 	}()
// 	// wait until all three workers finish
// 	wg.Wait()

// 	fmt.Println("All tasks completed")

// 	fmt.Println("Task 1:", task1.Status)
// 	fmt.Println("Task 2:", task2.Status)
// 	fmt.Println("Task 3:", task3.Status)
// 	fmt.Println("Task 4:", task4.Status)
// 	fmt.Println("Task 5:", task5.Status)
// 	pool := worker.NewPool(3)
// 	pool.Start()
// 	fmt.Println("worker pool started")
// }

// func processTask(wg *sync.WaitGroup, w *worker.Worker, task *models.Task)

func main() {
	task1 := models.NewTask(1, "Send Email", 10)
	task2 := models.NewTask(2, "Generate PDF", 11)
	task3 := models.NewTask(3, "Resize Image", 12)
	task4 := models.NewTask(4, "Generate Report", 13)
	task5 := models.NewTask(5, "Backup Data", 14)

	pool := worker.NewPool(3)

	pool.Start()

	pool.Submit(task1)
	pool.Submit(task2)
	pool.Submit(task3)
	pool.Submit(task4)
	pool.Submit(task5)

	pool.Stop()

	fmt.Println("All tasks completed")
}
