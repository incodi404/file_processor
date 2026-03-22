package hashcal

import (
	"crypto/md5"
	"fmt"
	"io"
	"os"
)

// function to find MD5 hash of a file
func HashCal(fullPath string) string {
	content, err := os.ReadFile(fullPath)
	if err != nil {
		return ""
	}

	// text format
	textContent := string(content)

	// initializing MD5 hash interface
	mdHash := md5.New()

	// calculating md5
	io.WriteString(mdHash, textContent)

	// returning
	return fmt.Sprintf("%x", mdHash.Sum(nil))
}
