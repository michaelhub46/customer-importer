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
	"runtime"
	"slices"
	"strings"
	"sync"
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

// ImportDomainDataSyncMap uses sync.Map for lock-free concurrent access
func (ci CustomerImporter) ImportDomainDataSyncMap() ([]DomainData, error) {
	file, err := os.Open(*ci.path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	bufferedReader := bufio.NewReader(file)
	csvReader := csv.NewReader(bufferedReader)

	// skip headers
	_, readErr := csvReader.Read()
	if readErr != nil {
		return nil, readErr
	}

	// Channels and worker setup
	linesChan := make(chan []string, 100)
	numWorkers := runtime.NumCPU()
	var wg sync.WaitGroup
	var syncMap sync.Map

	// Start workers
	wg.Add(numWorkers)
	for i := 0; i < numWorkers; i++ {
		go func() {
			defer wg.Done()
			ci.processLinesWithSyncMap(linesChan, &syncMap)
		}()
	}

	// Read and distribute lines
	go func() {
		defer close(linesChan)
		for {
			line, readErr := csvReader.Read()
			if readErr == io.EOF {
				break
			}
			if readErr != nil {
				return
			}
			linesChan <- line
		}
	}()

	// Wait for all workers to complete
	wg.Wait()

	// Convert sync.Map to sorted slice
	var domainData []DomainData
	syncMap.Range(func(key, value interface{}) bool {
		domain := key.(string)
		count := value.(uint64)
		domainData = append(domainData, DomainData{
			Domain:           domain,
			CustomerQuantity: count,
		})
		return true
	})

	slices.SortFunc(domainData, func(l, r DomainData) int {
		return cmp.Compare(l.Domain, r.Domain)
	})
	return domainData, nil
}

// processLinesWithSyncMap processes lines using sync.Map for concurrent counting
func (ci CustomerImporter) processLinesWithSyncMap(linesChan <-chan []string, syncMap *sync.Map) {
	for line := range linesChan {
		if len(line) < 3 {
			continue
		}

		email := strings.TrimSpace(line[2])
		if email == "" {
			continue
		}

		atCount := strings.Count(email, "@")
		if atCount != 1 {
			continue
		}

		atIndex := strings.LastIndexByte(email, '@')
		if atIndex <= 0 || atIndex == len(email)-1 {
			continue
		}

		domain := email[atIndex+1:]
		if !strings.Contains(domain, ".") || strings.Contains(domain, " ") {
			continue
		}

		// Atomic increment using sync.Map
		for {
			if existing, loaded := syncMap.LoadOrStore(domain, uint64(1)); loaded {
				if syncMap.CompareAndSwap(domain, existing, existing.(uint64)+1) {
					break
				}
			} else {
				break
			}
		}
	}
}
