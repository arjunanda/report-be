package service

import (
	"encoding/json"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	"report-be/internal/model"
	"report-be/internal/repository"

	"gorm.io/datatypes"
)

type IngestionService struct {
	salesRepo repository.SalesRecordRepository
	parser    *ParserService
}

func NewIngestionService(salesRepo repository.SalesRecordRepository, parser *ParserService) *IngestionService {
	return &IngestionService{
		salesRepo: salesRepo,
		parser:    parser,
	}
}

// ProcessAndStore parses the file and inserts records concurrently
func (s *IngestionService) ProcessAndStore(filePath string, dataSourceID uint) error {
	// 1. Parse the Excel file
	rawRows, err := s.parser.ParseExcel(filePath)
	if err != nil {
		return fmt.Errorf("parsing failed: %w", err)
	}

	if len(rawRows) == 0 {
		return nil
	}

	// 2. Convert to SalesRecord models concurrently
	// We'll use a worker pool pattern to process the raw rows into SalesRecord structs
	numWorkers := 10
	jobs := make(chan ParsedRow, len(rawRows))
	results := make(chan model.SalesRecord, len(rawRows))

	var wg sync.WaitGroup

	// Start workers
	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for row := range jobs {
				record, err := convertRowToRecord(row, dataSourceID)
				if err != nil {
					// Log error and skip bad rows, or handle accordingly
					log.Printf("Error converting row: %v", err)
					continue
				}
				results <- record
			}
		}()
	}

	// Send jobs
	for _, row := range rawRows {
		jobs <- row
	}
	close(jobs)

	// Wait for workers to finish
	wg.Wait()
	close(results)

	// Collect results
	var records []model.SalesRecord
	for record := range results {
		records = append(records, record)
	}

	// 3. Bulk Insert
	// GORM's CreateInBatches is efficient. We can also run this in chunks if needed.
	// For "Concurrent Processing" requirement, we could split the inserts into multiple goroutines,
	// but GORM with a large batch size is usually sufficient.
	// However, to demonstrate concurrent insertion as requested:

	batchSize := 1000
	var insertWg sync.WaitGroup
	errChan := make(chan error, 1)

	// Split records into chunks
	for i := 0; i < len(records); i += batchSize {
		end := i + batchSize
		if end > len(records) {
			end = len(records)
		}

		chunk := records[i:end]
		insertWg.Add(1)
		go func(c []model.SalesRecord) {
			defer insertWg.Done()
			// Use the repository here
			if err := s.salesRepo.CreateBatch(c, len(c)); err != nil {
				select {
				case errChan <- err:
				default:
				}
			}
		}(chunk)
	}

	insertWg.Wait()

	select {
	case err := <-errChan:
		return fmt.Errorf("bulk insert failed: %w", err)
	default:
	}

	return nil
}

func convertRowToRecord(row ParsedRow, dataSourceID uint) (model.SalesRecord, error) {
	// Marshal raw data to JSON
	jsonBytes, err := json.Marshal(row)
	if err != nil {
		return model.SalesRecord{}, err
	}

	// Extract SaleDate and TotalAmount if they exist
	// This relies on finding keys that look like "date" or "amount" or using specific known headers
	// For this generic implementation, we'll try to find keys.
	// In a real app, we might map these based on column definitions.

	var saleDate time.Time
	var totalAmount float64

	// Heuristic: look for common names
	for k, v := range row {
		key := strings.ToLower(k)
		if strings.Contains(key, "date") {
			if t, ok := v.(time.Time); ok {
				saleDate = t
			} else if s, ok := v.(string); ok {
				// Try parsing if it stayed as string
				if t, err := time.Parse("2006-01-02", s); err == nil {
					saleDate = t
				}
			}
		}
		if strings.Contains(key, "amount") || strings.Contains(key, "total") || strings.Contains(key, "price") {
			if f, ok := v.(float64); ok {
				totalAmount = f
			} else if i, ok := v.(int64); ok {
				totalAmount = float64(i)
			}
		}
	}

	// If no date found, default to now or handle error
	if saleDate.IsZero() {
		saleDate = time.Now()
	}

	return model.SalesRecord{
		DataSourceID: dataSourceID,
		RawData:      datatypes.JSON(jsonBytes),
		SaleDate:     saleDate,
		TotalAmount:  totalAmount,
	}, nil
}
