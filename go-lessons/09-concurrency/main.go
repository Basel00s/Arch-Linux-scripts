package main

import (
	"fmt"
	"sync"
	"time"
)

func worker(id int, jobs <-chan int, results chan<- int, wg *sync.WaitGroup) {
	defer wg.Done()
	for job := range jobs {
		time.Sleep(20 * time.Millisecond)
		results <- job * job
		fmt.Printf("worker %d finished job %d\n", id, job)
	}
}

func main() {
	jobs := make(chan int, 5)
	results := make(chan int, 5)

	var wg sync.WaitGroup
	for i := 1; i <= 3; i++ {
		wg.Add(1)
		go worker(i, jobs, results, &wg)
	}

	for job := 1; job <= 5; job++ {
		jobs <- job
	}
	close(jobs)

	wg.Wait()
	close(results)

	for result := range results {
		fmt.Println("result:", result)
	}
}
