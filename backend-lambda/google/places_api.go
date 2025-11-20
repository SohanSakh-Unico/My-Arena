package google

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"sort"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/secrets"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/util"
)

// PlacesAPIResponse represents the response from Google Places API
type PlacesAPIResponse struct {
	Results      []Place `json:"results"`
	Status       string  `json:"status"`
	ErrorMessage string  `json:"error_message,omitempty"`
}

// Place represents a place returned by the Google Places API
type Place struct {
	PlaceID          string             `json:"place_id"`
	Name             string             `json:"name"`
	FormattedAddress string             `json:"formatted_address,omitempty"`
	Geometry         PlaceGeometry      `json:"geometry"`
	Types            []string           `json:"types,omitempty"`
	Rating           float64            `json:"rating,omitempty"`
	UserRatings      int                `json:"user_ratings_total,omitempty"`
	Photos           []PlacePhoto       `json:"photos,omitempty"`
	OpeningHours     *PlaceOpeningHours `json:"opening_hours,omitempty"`
}

type DisplayName struct {
	Text         string `json:"text"`
	LanguageCode string `json:"languageCode"`
}

type PlacesAPIResponseV2 struct {
	Places []PlaceV2 `json:"places"`
	Error  *ErrorV2  `json:"error,omitempty"`
}

type ErrorV2 struct {
	Code    int32  `json:"code"`
	Message string `json:"message"`
}

type PlaceV2 struct {
	ID               string      `json:"id"`
	DisplayName      DisplayName `json:"displayName"`
	FormattedAddress string      `json:"formattedAddress,omitempty"`
	Location         Geolocation `json:"location"`
	Types            []string    `json:"types,omitempty"`
	WebsiteUri       string      `json:"websiteUri"`
	Distance         *float64    `json:"distance"`
}

// PlaceGeometry represents the geometry information for a place
type PlaceGeometry struct {
	Location PlaceLocation `json:"location"`
}

// PlaceLocation represents the latitude and longitude of a place
type PlaceLocation struct {
	Lat float64 `json:"lat"`
	Lng float64 `json:"lng"`
}

// PlacePhoto represents a photo of a place
type PlacePhoto struct {
	PhotoReference string `json:"photo_reference"`
	Height         int    `json:"height"`
	Width          int    `json:"width"`
}

// PlaceOpeningHours represents the opening hours of a place
type PlaceOpeningHours struct {
	OpenNow bool `json:"open_now,omitempty"`
}

type PlaceLocationSpec interface {
	isLocationSpec()
}

type Geolocation struct {
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
}

type CircleSpec struct {
	Center Geolocation `json:"center"`
	Radius float64     `json:"radius"`
}

type CircleLocation struct {
	Circle CircleSpec `json:"circle"`
}

type RectangleSpec struct {
	Low  Geolocation `json:"low"`
	High Geolocation `json:"high"`
}

type RectangleLocation struct {
	Rectangle RectangleSpec `json:"rectangle"`
}

func (s *RectangleLocation) isLocationSpec() {

}

func (s *CircleLocation) isLocationSpec() {

}

type PlaceTextSearchRequest struct {
	TextQuery           string            `json:"textQuery"`
	LocationBias        PlaceLocationSpec `json:"locationBias,omitempty"`
	LocationRestriction PlaceLocationSpec `json:"locationRestriction,omitempty"`
}

const (
	// GooglePlacesAPIURL is the base URL for the Google Places API
	GooglePlacesAPIURL   = "https://maps.googleapis.com/maps/api/place/textsearch/json"
	GooglePlacesV2APIURL = "https://places.googleapis.com/v1/places:searchText"
)

func computeDistance(lat1, lng1, lat2, lng2 float64) float64 {
	// Haversine formula
	// https://en.wikipedia.org/wiki/Haversine_formula
	const R = 6371 * 1000 // Earth radius in meters

	x1 := math.Cos(lat1*math.Pi/180) * math.Cos(lng1*math.Pi/180)
	y1 := math.Sin(lat1*math.Pi/180) * math.Cos(lng1*math.Pi/180)
	z1 := math.Sin(lng1 * math.Pi / 180)

	x2 := math.Cos(lat2*math.Pi/180) * math.Cos(lng2*math.Pi/180)
	y2 := math.Sin(lat2*math.Pi/180) * math.Cos(lng2*math.Pi/180)
	z2 := math.Sin(lng2 * math.Pi / 180)

	cosa := x1*x2 + y1*y2 + z1*z2

	a := math.Acos(cosa)

	return a * R
}

// SearchPlaces searches for places using the Google Places API
// query: the search string
// lat, lng: optional latitude and longitude coordinates
// If lat and lng are provided, the search will be biased towards that location
func SearchPlaces(query string, lat, lng *float64) ([]Place, error) {
	apiKey, err := getGoogleAPIKey()
	if err != nil {
		return nil, err
	}

	// Create HTTP client
	client := &http.Client{}

	// Build URL with query parameters
	params := url.Values{}
	params.Add("query", query)
	params.Add("key", apiKey)

	// Add location bias if coordinates are provided
	if lat != nil && lng != nil {
		params.Add("location", fmt.Sprintf("%f,%f", *lat, *lng))
	}

	// Create request
	requestURL := fmt.Sprintf("%s?%s", GooglePlacesAPIURL, params.Encode())
	req, err := http.NewRequest("GET", requestURL, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	// Execute request
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error executing request: %v", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %v", err)
	}

	// Parse response
	var response PlacesAPIResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("error parsing response body: %v", err)
	}

	// Check for API errors
	if response.Status != "OK" && response.Status != "ZERO_RESULTS" {
		errorMsg := response.ErrorMessage
		if errorMsg == "" {
			errorMsg = fmt.Sprintf("API returned status: %s", response.Status)
		}
		return nil, fmt.Errorf("Google Places API error: %s", errorMsg)
	}

	return response.Results, nil
}

// SearchPlaces searches for places using the Google Places API
// query: the search string
// lat, lng: optional latitude and longitude coordinates
// If lat and lng are provided, the search will be biased towards that location
func SearchPlacesV2(query string, lat, lng *float64) ([]PlaceV2, error) {
	apiKey, err := getGoogleAPIKey()
	if err != nil {
		return nil, err
	}

	// Create HTTP client
	client := &http.Client{}

	// Build URL with query parameters
	request := PlaceTextSearchRequest{
		TextQuery: query,
	}

	// Add location bias if coordinates are provided
	if lat != nil && lng != nil {
		request.LocationBias = &CircleLocation{
			Circle: CircleSpec{
				Center: Geolocation{
					Latitude:  *lat,
					Longitude: *lng,
				},
				Radius: 2000.0,
			},
		}
	}

	// Create request
	requestBytes, err := json.Marshal(request)
	payload := bytes.NewReader(requestBytes)

	req, err := http.NewRequest("POST", GooglePlacesV2APIURL, payload)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}
	req.Header.Add("Content-Type", "application/json")
	req.Header.Add("X-Goog-Api-Key", apiKey)
	req.Header.Add("X-Goog-FieldMask", "places.displayName,places.formattedAddress,places.types,places.websiteUri,places.location,places.id")

	// Execute request
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error executing request: %v", err)
	}
	defer resp.Body.Close()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response body: %v", err)
	}

	// Parse response
	var response PlacesAPIResponseV2
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("error parsing response body: %v", err)
	}

	// Check for API errors
	if response.Error != nil {
		errorMsg := response.Error.Message
		if errorMsg == "" {
			errorMsg = fmt.Sprintf("API returned status: %d", response.Error.Code)
		}
		return nil, fmt.Errorf("google Places APIV2 error: %s", errorMsg)
	}

	// Calculate distances and sort places if coordinates are provided
	if lat != nil && lng != nil {
		// Calculate distance for each place
		for i := range response.Places {
			d := computeDistance(*lat, *lng,
				response.Places[i].Location.Latitude,
				response.Places[i].Location.Longitude)
			response.Places[i].Distance = &d
		}

		// Sort places by distance
		sort.Slice(response.Places, func(i, j int) bool {
			return *response.Places[i].Distance < *response.Places[j].Distance
		})
	}

	return response.Places, nil
}

// getGoogleAPIKey retrieves the Google API key from environment variables
func getGoogleAPIKey() (string, error) {
	apiKey := os.Getenv("GOOGLE_PLACES_API_KEY")
	if apiKey == "" {
		apiKey, err := util.GetSecretFromEnv(context.Background(), secrets.SecretsArnEnvGooglePlacesArn)
		if err != nil {
			return "", err
		}
		return apiKey, nil
	}
	return apiKey, nil
}
