package google

import (
	"os"
	"strings"
	"testing"
)

func TestSearchPlaces(t *testing.T) {
	// Skip test if API key is not set
	apiKey := os.Getenv("GOOGLE_PLACES_API_KEY")
	if apiKey == "" {
		t.Skip("Skipping test: GOOGLE_PLACES_API_KEY environment variable not set")
	}

	// Test case 1: Search with just a query
	t.Run("Search with query only", func(t *testing.T) {
		query := "restaurants in New York"
		places, err := SearchPlaces(query, nil, nil)

		if err != nil {
			t.Fatalf("SearchPlaces returned an error: %v", err)
		}

		if len(places) == 0 {
			t.Log("No places found, but this might be expected depending on the API response")
		} else {
			t.Logf("Found %d places", len(places))
			// Log the first place for debugging
			if len(places) > 0 {
				t.Logf("First place: %s at %f,%f, %s",
					places[0].Name,
					places[0].Geometry.Location.Lat,
					places[0].Geometry.Location.Lng,
					strings.Join(places[0].Types, ","))
			}
		}
	})

	// Test case 1: Search with just a query
	t.Run("Search with query only (by name)", func(t *testing.T) {
		query := "Sciabecco pizzeria Imperia"
		places, err := SearchPlaces(query, nil, nil)

		if err != nil {
			t.Fatalf("SearchPlaces returned an error: %v", err)
		}

		if len(places) == 0 {
			t.Log("No places found, but this might be expected depending on the API response")
		} else {
			t.Logf("Found %d places", len(places))
			// Log the first place for debugging
			if len(places) > 0 {
				t.Logf("First place: %s at %f,%f, %s",
					places[0].Name,
					places[0].Geometry.Location.Lat,
					places[0].Geometry.Location.Lng,
					strings.Join(places[0].Types, ","))
			}
		}
	})

	// Test case 2: Search with query and location
	t.Run("Search with query and location", func(t *testing.T) {
		query := "coffee shops"
		lat := 40.7128  // New York City latitude
		lng := -74.0060 // New York City longitude

		places, err := SearchPlaces(query, &lat, &lng)

		if err != nil {
			t.Fatalf("SearchPlaces returned an error: %v", err)
		}

		if len(places) == 0 {
			t.Log("No places found, but this might be expected depending on the API response")
		} else {
			t.Logf("Found %d places", len(places))
			// Log the first place for debugging
			if len(places) > 0 {
				t.Logf("First place: %s at %f,%f, %s",
					places[0].Name,
					places[0].Geometry.Location.Lat,
					places[0].Geometry.Location.Lng,
					strings.Join(places[0].Types, ","))
			}
		}
	})

	// Test case 3: Error handling for invalid API key
	t.Run("Error handling for invalid API key", func(t *testing.T) {
		// Temporarily set an invalid API key
		originalAPIKey := os.Getenv("GOOGLE_PLACES_API_KEY")
		os.Setenv("GOOGLE_PLACES_API_KEY", "invalid_api_key")
		defer os.Setenv("GOOGLE_PLACES_API_KEY", originalAPIKey) // Restore original API key

		query := "parks"
		_, err := SearchPlaces(query, nil, nil)

		if err == nil {
			t.Fatal("Expected an error with invalid API key, but got nil")
		}

		t.Logf("Got expected error with invalid API key: %v", err)
	})
}

func TestGetGoogleAPIKey(t *testing.T) {
	// Test case 1: API key is set
	t.Run("API key is set", func(t *testing.T) {
		// Ensure API key is set for this test
		originalAPIKey := os.Getenv("GOOGLE_PLACES_API_KEY")
		os.Setenv("GOOGLE_PLACES_API_KEY", "test_api_key")
		defer os.Setenv("GOOGLE_PLACES_API_KEY", originalAPIKey) // Restore original API key

		apiKey, err := getGoogleAPIKey()

		if err != nil {
			t.Fatalf("getGoogleAPIKey returned an error: %v", err)
		}

		if apiKey != "test_api_key" {
			t.Fatalf("Expected API key 'test_api_key', got '%s'", apiKey)
		}
	})

	// Test case 2: API key is not set
	t.Run("API key is not set", func(t *testing.T) {
		// Temporarily unset the API key
		originalAPIKey := os.Getenv("GOOGLE_PLACES_API_KEY")
		os.Unsetenv("GOOGLE_PLACES_API_KEY")
		defer os.Setenv("GOOGLE_PLACES_API_KEY", originalAPIKey) // Restore original API key

		_, err := getGoogleAPIKey()

		if err == nil {
			t.Fatal("Expected an error when API key is not set, but got nil")
		}

		expectedError := "GOOGLE_PLACES_API_KEY environment variable is not set"
		if err.Error() != expectedError {
			t.Fatalf("Expected error message '%s', got '%s'", expectedError, err.Error())
		}
	})
}

func TestSearchPlacesV2(t *testing.T) {
	// Skip test if API key is not set
	apiKey := os.Getenv("GOOGLE_PLACES_API_KEY")
	if apiKey == "" {
		t.Skip("Skipping test: GOOGLE_PLACES_API_KEY environment variable not set")
	}

	// Test case 1: Search with just a query
	t.Run("Search with query only", func(t *testing.T) {
		query := "restaurants in New York"
		places, err := SearchPlacesV2(query, nil, nil)

		if err != nil {
			t.Fatalf("SearchPlaces returned an error: %v", err)
		}

		if len(places) == 0 {
			t.Log("No places found, but this might be expected depending on the API response")
		} else {
			t.Logf("Found %d places", len(places))
			// Log the first place for debugging
			if len(places) > 0 {
				t.Logf("First place: %s at %f,%f, %s",
					places[0].DisplayName.Text,
					places[0].Location.Latitude,
					places[0].Location.Longitude,
					strings.Join(places[0].Types, ","))
			}
		}
	})

	// Test case 1: Search with just a query
	t.Run("Search with query only (by name)", func(t *testing.T) {
		query := "Sciabecco pizzeria Imperia"
		places, err := SearchPlacesV2(query, nil, nil)

		if err != nil {
			t.Fatalf("SearchPlaces returned an error: %v", err)
		}

		if len(places) == 0 {
			t.Log("No places found, but this might be expected depending on the API response")
		} else {
			t.Logf("Found %d places", len(places))
			// Log the first place for debugging
			if len(places) > 0 {
				t.Logf("First place: %s at %f,%f, %s",
					places[0].DisplayName.Text,
					places[0].Location.Latitude,
					places[0].Location.Longitude,
					strings.Join(places[0].Types, ","))
			}
		}
	})

	// Test case 1: Search with just a query
	t.Run("Search with an address", func(t *testing.T) {
		query := "Via Verdi 30/1, 18100 Imperia"
		places, err := SearchPlacesV2(query, nil, nil)

		if err != nil {
			t.Fatalf("SearchPlaces returned an error: %v", err)
		}

		if len(places) == 0 {
			t.Log("No places found, but this might be expected depending on the API response")
		} else {
			t.Logf("Found %d places", len(places))
			// Log the first place for debugging
			if len(places) > 0 {
				t.Logf("First place: %s at %f,%f, %s",
					places[0].DisplayName.Text,
					places[0].Location.Latitude,
					places[0].Location.Longitude,
					strings.Join(places[0].Types, ","))
			}
		}
	})

	// Test case 1: Search with just a query

	t.Run("Search with only Location", func(t *testing.T) {
		lat := 43.879966599999996
		lng := 8.0138366
		query := "pub"
		places, err := SearchPlacesV2(query, &lat, &lng)

		if err != nil {
			t.Fatalf("SearchPlaces returned an error: %v", err)
		}

		if len(places) == 0 {
			t.Log("No places found, but this might be expected depending on the API response")
		} else {
			t.Logf("Found %d places", len(places))
			// Log the first place for debugging
			if len(places) > 0 {
				t.Logf("First place: %s at %f,%f, %s",
					places[0].DisplayName.Text,
					places[0].Location.Latitude,
					places[0].Location.Longitude,
					strings.Join(places[0].Types, ","))
			}
		}
	})

	// Test case 2: Search with query and location
	t.Run("Search with query and location", func(t *testing.T) {
		query := "coffee shops"
		lat := 40.7128  // New York City latitude
		lng := -74.0060 // New York City longitude

		places, err := SearchPlacesV2(query, &lat, &lng)

		if err != nil {
			t.Fatalf("SearchPlaces returned an error: %v", err)
		}

		if len(places) == 0 {
			t.Log("No places found, but this might be expected depending on the API response")
		} else {
			t.Logf("Found %d places", len(places))
			// Log the first place for debugging
			if len(places) > 0 {
				t.Logf("First place: %s at %f,%f, %s",
					places[0].DisplayName.Text,
					places[0].Location.Latitude,
					places[0].Location.Longitude,
					strings.Join(places[0].Types, ","))
			}
		}
	})

	// Test case 3: Error handling for invalid API key
	t.Run("Error handling for invalid API key", func(t *testing.T) {
		// Temporarily set an invalid API key
		originalAPIKey := os.Getenv("GOOGLE_PLACES_API_KEY")
		os.Setenv("GOOGLE_PLACES_API_KEY", "invalid_api_key")
		defer os.Setenv("GOOGLE_PLACES_API_KEY", originalAPIKey) // Restore original API key

		query := "parks"
		_, err := SearchPlacesV2(query, nil, nil)

		if err == nil {
			t.Fatal("Expected an error with invalid API key, but got nil")
		}

		t.Logf("Got expected error with invalid API key: %v", err)
	})
}
