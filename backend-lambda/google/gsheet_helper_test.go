package google

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
)

// MockHTTPClient is a mock implementation of http.Client for testing
type MockHTTPClient struct {
	DoFunc func(req *http.Request) (*http.Response, error)
}

// Do is the mock implementation of http.Client's Do method
func (m *MockHTTPClient) Do(req *http.Request) (*http.Response, error) {
	return m.DoFunc(req)
}

func TestGetGoogleOAuthClient(t *testing.T) {
	// Skip this test in automated testing as it requires OAuth credentials
	t.Skip("Skipping test that requires OAuth credentials")

	// Test case: Get OAuth client with refresh token
	t.Run("Get OAuth client with refresh token", func(t *testing.T) {
		// This test requires a valid refresh token in the environment
		// It will be skipped in automated testing
		client, err := GetGoogleOAuthClient(context.Background())
		if err != nil {
			t.Fatalf("GetGoogleOAuthClient returned an error: %v", err)
		}
		if client == nil {
			t.Fatal("Expected a non-nil HTTP client, got nil")
		}

		// Test the client by making a request to the Google Sheets API
		resp, err := client.Get("https://sheets.googleapis.com/v4/spreadsheets/1NJvxvwp3_0qatTAx9BQAkHTcEsTK-M0e_vy6SXnj3sg?fields=properties.title")
		if err != nil {
			t.Fatalf("Error making request with OAuth client: %v", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			t.Fatalf("Expected status code %d, got %d", http.StatusOK, resp.StatusCode)
		}

		// Read and parse the response
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("Error reading response body: %v", err)
		}

		var result map[string]interface{}
		if err := json.Unmarshal(body, &result); err != nil {
			t.Fatalf("Error parsing response body: %v", err)
		}

		// Check that we got a valid response
		properties, ok := result["properties"].(map[string]interface{})
		if !ok {
			t.Fatal("Response does not contain properties field")
		}

		title, ok := properties["title"].(string)
		if !ok {
			t.Fatal("Properties does not contain title field")
		}

		t.Logf("Spreadsheet title: %s", title)
	})
}

func TestReadGoogleSheet(t *testing.T) {
	// Test case 1: Successful response with multiple sheets
	t.Run("Successful response with multiple sheets", func(t *testing.T) {
		// Create mock HTTP client
		mockClient := &http.Client{
			Transport: &mockTransport{
				response: &http.Response{
					StatusCode: http.StatusOK,
					Body: io.NopCloser(bytes.NewBufferString(`{
						"properties": {
							"title": "Test Spreadsheet"
						},
						"sheets": [
							{
								"properties": {
									"title": "Sheet1"
								},
								"data": [
									{
										"rowData": [
											{
												"values": [
													{"formattedValue": "Name"},
													{"formattedValue": "Age"},
													{"formattedValue": "City"}
												]
											},
											{
												"values": [
													{"formattedValue": "John"},
													{"formattedValue": "30"},
													{"formattedValue": "New York"}
												]
											},
											{
												"values": [
													{"formattedValue": "Jane"},
													{"formattedValue": "25"},
													{"formattedValue": "San Francisco"}
												]
											}
										]
									}
								]
							},
							{
								"properties": {
									"title": "Sheet2"
								},
								"data": [
									{
										"rowData": [
											{
												"values": [
													{"formattedValue": "Product"},
													{"formattedValue": "Price"}
												]
											},
											{
												"values": [
													{"formattedValue": "Laptop"},
													{"formattedValue": "1000"}
												]
											},
											{
												"values": [
													{"formattedValue": "Phone"},
													{"formattedValue": "500"}
												]
											}
										]
									}
								]
							}
						]
					}`)),
				},
			},
		}

		// Call the function with the mock client
		result, err := ReadGoogleSheet(context.Background(), "test_sheet_id", mockClient)

		// Check results
		if err != nil {
			t.Fatalf("ReadGoogleSheet returned an error: %v", err)
		}

		// Check Sheet1
		sheet1Data, ok := result["Sheet1"]
		if !ok {
			t.Fatal("Expected Sheet1 in result, but it was not found")
		}
		if len(sheet1Data) != 2 {
			t.Fatalf("Expected 2 rows in Sheet1, got %d", len(sheet1Data))
		}
		if sheet1Data[0]["Name"] != "John" || sheet1Data[0]["Age"] != "30" || sheet1Data[0]["City"] != "New York" {
			t.Fatalf("Unexpected data in Sheet1 row 1: %v", sheet1Data[0])
		}
		if sheet1Data[1]["Name"] != "Jane" || sheet1Data[1]["Age"] != "25" || sheet1Data[1]["City"] != "San Francisco" {
			t.Fatalf("Unexpected data in Sheet1 row 2: %v", sheet1Data[1])
		}

		// Check Sheet2
		sheet2Data, ok := result["Sheet2"]
		if !ok {
			t.Fatal("Expected Sheet2 in result, but it was not found")
		}
		if len(sheet2Data) != 2 {
			t.Fatalf("Expected 2 rows in Sheet2, got %d", len(sheet2Data))
		}
		if sheet2Data[0]["Product"] != "Laptop" || sheet2Data[0]["Price"] != "1000" {
			t.Fatalf("Unexpected data in Sheet2 row 1: %v", sheet2Data[0])
		}
		if sheet2Data[1]["Product"] != "Phone" || sheet2Data[1]["Price"] != "500" {
			t.Fatalf("Unexpected data in Sheet2 row 2: %v", sheet2Data[1])
		}
	})

	// Test case 2: Empty sheet
	t.Run("Empty sheet", func(t *testing.T) {
		// Create mock HTTP client
		mockClient := &http.Client{
			Transport: &mockTransport{
				response: &http.Response{
					StatusCode: http.StatusOK,
					Body: io.NopCloser(bytes.NewBufferString(`{
						"properties": {
							"title": "Test Spreadsheet"
						},
						"sheets": [
							{
								"properties": {
									"title": "EmptySheet"
								},
								"data": [
									{
										"rowData": []
									}
								]
							}
						]
					}`)),
				},
			},
		}

		// Call the function with the mock client
		result, err := ReadGoogleSheet(context.Background(), "test_sheet_id", mockClient)

		// Check results
		if err != nil {
			t.Fatalf("ReadGoogleSheet returned an error: %v", err)
		}

		// Check that the result is empty
		if len(result) != 0 {
			t.Fatalf("Expected empty result, got %d sheets", len(result))
		}
	})

	// Test case 3: Error response
	t.Run("Error response", func(t *testing.T) {
		// Create mock HTTP client
		mockClient := &http.Client{
			Transport: &mockTransport{
				response: &http.Response{
					StatusCode: http.StatusUnauthorized,
					Status:     "401 Unauthorized",
					Body:       io.NopCloser(bytes.NewBufferString(`{"error": "Invalid API key"}`)),
				},
			},
		}

		// Call the function with the mock client
		_, err := ReadGoogleSheet(context.Background(), "test_sheet_id", mockClient)

		// Check results
		if err == nil {
			t.Fatal("Expected an error, but got nil")
		}
		expectedError := "Google Sheets API returned status: 401 Unauthorized"
		if err.Error() != expectedError {
			t.Fatalf("Expected error message '%s', got '%s'", expectedError, err.Error())
		}
	})

	t.Run("Real doc", func(t *testing.T) {
		// Skip this test in automated testing as it requires OAuth credentials

		resp, err := ReadGoogleSheet(context.Background(), "1NJvxvwp3_0qatTAx9BQAkHTcEsTK-M0e_vy6SXnj3sg", nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Logf("%+v", resp)
	})
}

// mockTransport is a mock implementation of http.RoundTripper for testing
type mockTransport struct {
	response *http.Response
	err      error
}

// RoundTrip is the mock implementation of http.RoundTripper's RoundTrip method
func (m *mockTransport) RoundTrip(*http.Request) (*http.Response, error) {
	return m.response, m.err
}
