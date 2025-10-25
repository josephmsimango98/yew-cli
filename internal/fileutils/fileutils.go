package fileutils

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

const adrDir = "adr"

// GetNextADRNumber scans the ADR directory and returns the next sequential number.
func GetNextADRNumber() (int, error) {
	if err := os.MkdirAll(adrDir, 0755); err != nil {
		return 0, fmt.Errorf("could not create adr directory: %w", err)
	}

	files, err := os.ReadDir(adrDir)
	if err != nil {
		return 0, fmt.Errorf("could not read adr directory: %w", err)
	}

	var numbers []int
	re := regexp.MustCompile(`^(\d{4})-.*\.md$`)

	for _, file := range files {
		if !file.IsDir() {
			matches := re.FindStringSubmatch(file.Name())
			if len(matches) > 1 {
				number, err := strconv.Atoi(matches[1])
				if err == nil {
					numbers = append(numbers, number)
				}
			}
		}
	}

	if len(numbers) == 0 {
		return 1, nil
	}

	sort.Ints(numbers)
	return numbers[len(numbers)-1] + 1, nil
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

// CreateADRFile creates a new ADR file from the template.
func CreateADRFile(templatePath, title string) (string, error) {
	number, err := GetNextADRNumber()
	if err != nil {
		return "", err
	}

	slug := Slugify(title)
	filename := fmt.Sprintf("%04d-%s.md", number, slug)
	filePath := filepath.Join(adrDir, filename)

	// Further implementation will involve reading the template and writing the new file
	// For now, we just create an empty file.

	return filePath, nil
}
