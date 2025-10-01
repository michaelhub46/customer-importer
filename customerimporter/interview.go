// Package customerimporter reads from a CSV file and returns a sorted (data
// structure of your choice) of email domains along with the number of customers
// with e-mail addresses for each domain. This should be able to be ran from the
// CLI and output the sorted domains to the terminal or to a file. Any errors
// should be logged (or handled). Performance matters (this is only ~3k lines,
// but could be 1m lines or run on a small machine).
package customerimporter

import (
	"bufio"
	"cmp"
	"encoding/csv"
	"io"
	"os"
	"slices"
	"strings"
)

type DomainData struct {
	Domain           string
	CustomerQuantity uint64
}

type CustomerImporter struct {
	path *string
}

// NewCustomerImporter returns a new CustomerImporter that reads from file at specified path.
func NewCustomerImporter(filePath *string) *CustomerImporter {
	return &CustomerImporter{
		path: filePath,
	}
}

// ImportDomainData reads and returns sorted customer domain data from CSV file.
func (ci CustomerImporter) ImportDomainData() ([]DomainData, error) {
	file, err := os.Open(*ci.path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	// Use buffered reader for better I/O performance
	bufferedReader := bufio.NewReader(file)
	csvReader := csv.NewReader(bufferedReader)

	// Pre-allocate with estimated capacity to reduce map resizing
	data := make(map[string]uint64, 1000)

	// skip first line with headers
	_, readErr := csvReader.Read()
	if readErr != nil {
		return nil, readErr
	}

	// More efficient loop - avoid repeated assignment
	for {
		line, readErr := csvReader.Read()
		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return nil, readErr
		}

		// Check bounds to avoid panic
		if len(line) < 3 {
			continue // Skip malformed lines instead of failing
		}

		// More robust email validation and domain extraction
		email := strings.TrimSpace(line[2])
		if email == "" {
			continue // Skip empty emails
		}

		// Check for exactly one '@' symbol
		atCount := strings.Count(email, "@")
		if atCount != 1 {
			continue // Skip emails with 0 or multiple '@' symbols
		}

		atIndex := strings.LastIndexByte(email, '@')
		if atIndex <= 0 || atIndex == len(email)-1 {
			continue // Skip if '@' is at start/end
		}

		domain := email[atIndex+1:]
		// Basic domain validation - must contain at least one dot and no spaces
		if !strings.Contains(domain, ".") || strings.Contains(domain, " ") {
			continue // Skip invalid domains
		}

		data[domain]++
	}
	domainData := make([]DomainData, 0, len(data))
	for k, v := range data {
		domainData = append(domainData, DomainData{
			Domain:           k,
			CustomerQuantity: v,
		})
	}
	slices.SortFunc(domainData, func(l, r DomainData) int {
		return cmp.Compare(l.Domain, r.Domain)
	})
	return domainData, nil
}
