package worker

import (
	"context"
	"fmt"
	"sync"

	"github.com/incodi404/file_processor/processor"
)

/*
Worker :-
Worker is the function that runs within the Goroutines.

StartWorkerPool :-
This is function that will create workers, handles worker group etc.
*/

// StartWorkerPool
/*
*** Params explaination
ctx => context (to control workers)
jobs (jobs <- chan string) => RECIEVE-only channel to get jobs for workers
count => total number of workers

*** Return
Return type (<- chan processor.ProcessResult) => Return a RECIEVE-only channel which data type is ProcessResult.

*** Work flow of StartWorkerPool :-
Create result chan => Initialize waitgroup => Create goroutines => Handle close of goroutines => return results
*/
func StartWorkerPool(ctx context.Context, jobs <-chan string, count int) <-chan processor.ProcessResult {
	// creating channel
	results := make(chan processor.ProcessResult, count) // size (count) => Buffer storage. Let say count = 5, so this channel can hold 5 results can be stored. After 5, the SEND will be blocked to put any result/data to the channel.

	var wg sync.WaitGroup // wait group initialization

	for i := 0; i < count; i++ {
		wg.Add(1) // add a wait group (wg = wg + 1)
		go func(id int) {
			defer wg.Done()                // closing a wait group (wg = wg - 1)
			worker(ctx, jobs, id, results) // worker/logic of goroutine
		}(i + 1) // passing id
	}

	// closing results channel when every worker is done with their jobs
	go func() {
		wg.Wait()      // waiting for wg = 0
		close(results) // closing channel
	}()

	return results
}

/*
*** Work flow of worker :-
Print info => switch-case => case 1: exit => case 2: run actual function => write result to the channel
*/
func worker(ctx context.Context, job <-chan string, id int, results chan<- processor.ProcessResult) {
	// entry info
	fmt.Printf("[INFO] Worker has been started :: Worker ID: %d\n", id)

	// for {...} is infinite loop
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("[ERROR] Worker has stopped :: Worker ID: %d\n", id)
			return

		case filename, ok := <-job:
			if !ok {
				fmt.Printf("[ERROR] Job closed :: Worker ID: %d\n", id)
			}

			fmt.Printf("[INFO] File is processing :: Worker ID: %d\n", id)
			result := processor.ProcessFile(filename)
			results <- result
		}
	}
}
