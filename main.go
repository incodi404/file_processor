package main

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/incodi404/file_processor/watcher"
	"github.com/incodi404/file_processor/worker"
)

func main() {
	// Config
	workDir := "/home"
	workerCount := 5

	// signal from OS
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
	// syscall.SIGINT & syscall.SIGTERM => Signals from system of kill <PID>, shutdown etc.

	// context
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel() // when main() stops for any reason, it will cancel the ctx, this is for safety reason

	// wire things up
	jobs := make(chan string, 100)
	results := worker.StartWorkerPool(ctx, jobs, workerCount) // workerpool initialization

	// goroutine watcher
	go watcher.StartWatcher(ctx, workDir, jobs)

	fmt.Println("[MAIN] File proccessor has been started")
	fmt.Printf("[MAIN] Watching: %s, Worker: %d\n", workDir, workerCount)
	fmt.Println("[MAIN] Press CTRL+C to stop")
	fmt.Println("============================= OUTPUT =============================")

	// concurrent result traversing
	go func() {
		for result := range results {
			status := "OK"
			if !result.Success {
				status = "ERROR"
			}

			fmt.Printf("[FILE INFO] Status: %s | Filename: %s | Message: %s | Duration: %s\n",
				status,
				result.Filename,
				result.Message,
				result.Duration.Round(1*1000*1000), // to MS
			)

			fmt.Printf("[ANALYZED INFO] Lines: %d | Words: %d | MD5 Hash: %s\n",
				result.Data.Lines,
				result.Data.Words,
				result.Data.MD5,
			)
		}
	}()

	// block until get terminate signal
	sigC := <-sigCh
	fmt.Printf("[MAIN] Terminating signal recieved: %s\n", sigC)
	fmt.Println("[MAIN] Shutting down...")

	cancel()

	fmt.Println("[MAIN] Successfully terminated")

}
