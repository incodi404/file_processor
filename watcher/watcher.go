package watcher

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	hashcal "github.com/incodi404/file_processor/hashCal"
)

/*
StartWatcher :-
This is a watcher function that continuously keep eye on the given folder. If there is any new file, it put that file into the worker.
*/
func StartWatcher(ctx context.Context, dir string, job chan<- string) {
	// initializing the map
	seen := make(map[string]string)
	// initializing timer
	timer := time.NewTicker(1 * time.Second)
	defer timer.Stop()

	fmt.Printf("[INFO] Watching directory: %s\n", dir)

	// infinite loop
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("[INFO] Quiting watcher due to interuption")
			return
		case <-timer.C:
			// timer.C periodically send signal that keeps the watcher running periodically.
			// reading the dir
			entries, err := os.ReadDir(dir)
			if err != nil {
				fmt.Printf("[ERROR] Reading directory has been failed: %s\n", dir)
				continue // here, we used continue over return because return will terminate the watch forever but continue keeps it running and will wait for next timer signal
			}

			// travarsing "entries"
			for _, entry := range entries {
				// total filepath
				fullPath := filepath.Join(dir, entry.Name())

				// calculating hash
				md5Hash := hashcal.HashCal(fullPath)

				// if the file is not visited till now
				if seen[fullPath] != md5Hash {
					// checking if it is subdir
					if entry.IsDir() {
						fmt.Printf("[INFO] %s is a subdirectory, skipping...\n", entry.Name())
						seen[fullPath] = md5Hash
						continue
					}

					select {
					case job <- fullPath:
						fmt.Printf("[INFO] %s has been enqueued\n", fullPath)
						seen[fullPath] = md5Hash
					case <-ctx.Done():
						fmt.Printf("[INFO] Shutting down the watcher while enqueuing a file")
						return
					}
				}
			}
		}
	}
}
