package service

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"
)

type ParsedRow map[string]interface{}

type ParserService struct{}

func NewParserService() *ParserService {
	return &ParserService{}
}

// ParseExcel opens an Excel file and reads rows into a slice of maps with type detection
func (s *ParserService) ParseExcel(filePath string) ([]ParsedRow, error) {
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file: %w", err)
	}
	defer f.Close()

	// Get the first sheet name
	sheetName := f.GetSheetName(0)
	if sheetName == "" {
		return nil, fmt.Errorf("no sheets found")
	}

	rows, err := f.GetRows(sheetName)
	if err != nil {
		return nil, fmt.Errorf("failed to get rows: %w", err)
	}

	if len(rows) < 2 {
		return nil, fmt.Errorf("file is empty or has no data")
	}

	headers := rows[0]
	var parsedData []ParsedRow

	for i := 1; i < len(rows); i++ {
		row := rows[i]
		rowMap := make(ParsedRow)

		for j, cellValue := range row {
			if j >= len(headers) {
				continue
			}
			header := headers[j]
			rowMap[header] = detectType(cellValue)
		}
		parsedData = append(parsedData, rowMap)
	}

	return parsedData, nil
}

// detectType attempts to infer the data type of a cell value
func detectType(value string) interface{} {
	value = strings.TrimSpace(value)
	if value == "" {
		return nil
	}

	// Try to parse as integer
	if i, err := strconv.ParseInt(value, 10, 64); err == nil {
		return i
	}

	// Try to parse as float (including currency with $ or ,)
	cleanedValue := strings.ReplaceAll(value, ",", "")
	cleanedValue = strings.ReplaceAll(cleanedValue, "$", "")
	if f, err := strconv.ParseFloat(cleanedValue, 64); err == nil {
		return f
	}

	// Try to parse as date (common formats)
	formats := []string{
		"2006-01-02",
		"02-01-2006",
		"01/02/2006",
		"2006/01/02",
		time.RFC3339,
	}
	for _, format := range formats {
		if t, err := time.Parse(format, value); err == nil {
			return t
		}
	}

	// Default to string
	return value
}
