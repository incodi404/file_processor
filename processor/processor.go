package processor

import (
	"fmt"
	"os"
	"strings"
	"time"

	hashcal "github.com/incodi404/file_processor/hashCal"
)

/*
The processor job is very easy, no concurrency, no channel. It basically fetches a file content, do some analysis (e.g, total words count, total lines count etc.) and return the result.

Work flow ===========
Timer start => Getting file => extract content => analysis => return
*/

// data
type AnalyzedData struct {
	Lines int32
	Words int32
	MD5   string
}

// ProcessResult is the output of the processor
type ProcessResult struct {
	Filename string
	Success  bool
	Message  string
	Data     AnalyzedData
	Duration time.Duration // total time from starting the process to ending the process
}

func ProcessFile(filename string) ProcessResult {
	start := time.Now() // starting time

	// checking filename
	if filename == "" {
		return ProcessResult{
			Filename: "",
			Success:  false,
			Message:  "[+] ERROR :: Filename is required",
			Duration: time.Since(start),
		}
	}

	// reading the file
	content, err := os.ReadFile(filename)
	if err != nil {
		return ProcessResult{
			Filename: filename,
			Success:  false,
			Message:  fmt.Sprintf("[ERROR] :: Failed to read the file :: %v", err.Error()),
			Duration: time.Since(start),
		}
	}

	// converting to string
	text := string(content)
	lines := strings.Split(text, "\n") // DT => Array
	words := strings.Fields(text)      // DT => Array

	hashString := hashcal.HashCal(filename) // getting MD5 hash

	// returning result
	return ProcessResult{
		Filename: filename,
		Success:  true,
		Message:  "Analysis has been done successfully",
		Data: AnalyzedData{
			Lines: int32(len(lines)), // typecasting to int32()
			Words: int32(len(words)),
			MD5:   hashString,
		},
		Duration: time.Since(start),
	}
}
