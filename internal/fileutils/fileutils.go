package fileutils

import (
	"fmt"
	"os"
	"regexp"
	"strconv"
	"strings"
)

const adrDir = "adr"

// GetNextADRNumber returns the next sequential ADR number from a counter file.
func GetNextADRNumber() (int, error) {
	counterFile := ".adr_counter"
	
	// Read current number
	data, err := os.ReadFile(counterFile)
	current := 0
	if err == nil {
		current, err = strconv.Atoi(strings.TrimSpace(string(data)))
		if err != nil {
			current = 0
		}
	}
	
	next := current + 1
	
	// Write next number
	err = os.WriteFile(counterFile, []byte(strconv.Itoa(next)), 0644)
	if err != nil {
		return 0, fmt.Errorf("could not write counter file: %w", err)
	}
	
	return next, nil
}

// Slugify converts a string into a URL-friendly slug.
func Slugify(s string) string {
	// to lower case
	slug := strings.ToLower(s)

	// replace non-alphanumeric characters with a hyphen
	re := regexp.MustCompile(`[^a-z0-9]+`)
	slug = re.ReplaceAllString(slug, "-")

	// trim leading and trailing hyphens
	slug = strings.Trim(slug, "-")

	return slug
}
