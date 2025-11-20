package google

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
)

const (
	// GoogleSheetsAPIURL is the base URL for Google Sheets API v4
	GoogleSheetsAPIURL = "https://sheets.googleapis.com/v4/spreadsheets"
)

// SheetData represents a row in a Google Sheet as a map where keys are column headers
type SheetData map[string]string

// SheetsResponse represents the response from the Google Sheets API
type SheetsResponse struct {
	Properties struct {
		Title string `json:"title"`
	} `json:"properties"`
	Sheets []struct {
		Properties struct {
			Title string `json:"title"`
		} `json:"properties"`
		Data []struct {
			RowData []struct {
				Values []struct {
					FormattedValue string `json:"formattedValue"`
				} `json:"values"`
			} `json:"rowData"`
		} `json:"data"`
	} `json:"sheets"`
}

// ReadGoogleSheet reads a Google Sheet and returns its content as a slice of maps
// where each map represents a row with column headers as keys
// It uses OAuth authentication to access the Google Sheets API
// If a refresh token is available in the GOOGLE_API_REFRESH_TOKEN environment variable or SSM,
// it will be used to get an access token. Otherwise, it will initiate the OAuth flow
// and print the refresh token for future use.
func ReadGoogleSheet(ctx context.Context, sheetID string, httpClient ...*http.Client) (map[string][]SheetData, error) {
	// Create HTTP client or use the provided one
	var client *http.Client
	if len(httpClient) > 0 && httpClient[0] != nil {
		client = httpClient[0]
	} else {
		var err error
		client, err = GetGoogleOAuthClient(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to get Google OAuth client: %v", err)
		}
	}

	// Build URL with query parameters
	url := fmt.Sprintf("%s/%s?includeGridData=true", GoogleSheetsAPIURL, sheetID)

	// Create request
	req, err := http.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	// Execute request
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error executing request: %v", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Google Sheets API returned status: %s", resp.Status)
	}

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %v", err)
	}

	// Parse response
	var response SheetsResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("error parsing response body: %v", err)
	}

	// Process each sheet in the spreadsheet
	result := make(map[string][]SheetData)
	for _, sheet := range response.Sheets {
		sheetName := sheet.Properties.Title

		// Skip empty sheets
		if len(sheet.Data) == 0 || len(sheet.Data[0].RowData) == 0 {
			continue
		}

		// Get headers from the first row
		headers := make([]string, 0)
		if len(sheet.Data[0].RowData) > 0 && len(sheet.Data[0].RowData[0].Values) > 0 {
			for _, cell := range sheet.Data[0].RowData[0].Values {
				headers = append(headers, cell.FormattedValue)
			}
		}

		// Process data rows (skip the header row)
		var sheetData []SheetData
		for i := 1; i < len(sheet.Data[0].RowData); i++ {
			row := sheet.Data[0].RowData[i]
			rowData := make(SheetData)

			// Skip empty rows
			if len(row.Values) == 0 {
				continue
			}

			// Map cell values to headers
			for j, cell := range row.Values {
				if j < len(headers) && headers[j] != "" {
					rowData[headers[j]] = cell.FormattedValue
				}
			}

			// Only add non-empty rows
			if len(rowData) > 0 {
				sheetData = append(sheetData, rowData)
			}
		}

		result[sheetName] = sheetData
	}

	return result, nil
}
