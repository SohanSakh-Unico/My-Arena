package impl

import (
	"encoding/json"
	"fmt"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/api"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/auth"
	graphqlHandlers "github.com/HowlandMobile/myarena-backend/backend-lambda/graphql"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/graphql/model"
	"io"
	"net/http"
)

const (
	SearchPlacesOperationId = "searchPlaces"
	UpsertPlaceOperationId  = "upsertPlace"
	ListUserPlacesId        = "listUserPlaces"
)

func handleListUserPlaces(writer http.ResponseWriter, request *http.Request) error {
	// language=GraphQL
	q := `fragment userPlace on UserPlace {
    id
    display_name {
        text
        language_code
    }
    location {
        latitude
        longitude
    }
    formatted_address
    website_uri
    types
	place_category
}

query find {
    user {
        places {
            ...userPlace
            tag
            last_time_used
        }
    }
}
`

	ctx, _ := auth.GetARequestuthenticatedContext(request)

	result, err := graphqlHandlers.RunGQL(ctx, q, nil, "find")
	if err != nil {
		return err
	}
	writer.Header().Set("Content-Type", "application/json")

	if result.Errors != nil {
		writer.WriteHeader(http.StatusInternalServerError)
		return json.NewEncoder(writer).Encode(result.Errors)
	}
	var data struct {
		User *model.User `json:"user"`
	}
	err = json.Unmarshal(result.Data, &data)
	if err != nil {
		return err
	}

	return json.NewEncoder(writer).Encode(data.User.Places)
}

func handleSearchPlaces(writer http.ResponseWriter, request *http.Request) error {
	// language=GraphQL
	q := `fragment userPlace on UserPlace {
    id
    display_name {
        text
        language_code
    }
    location {
        latitude
        longitude
    }
    formatted_address
    website_uri
    types
	place_category
}

query find($q: String!, $lat: Float, $lng: Float) {
    places(query: $q, latitude: $lat, longitude: $lng) {
        ...userPlace
        distance
    }
}
`
	body, err := io.ReadAll(request.Body)
	if err != nil {
		return fmt.Errorf("error reading request body, %v", err)
	}
	var requestBody api.PlaceSearchRequest
	if err := json.Unmarshal(body, &requestBody); err != nil {
		return fmt.Errorf("error parsing request body, %v", err)
	}

	v := map[string]interface{}{
		"q": requestBody.Text,
	}

	if requestBody.Latitude != nil {
		v["lat"] = *requestBody.Latitude
	}
	if requestBody.Longitude != nil {
		v["lng"] = *requestBody.Longitude
	}

	ctx, _ := auth.GetARequestuthenticatedContext(request)

	result, err := graphqlHandlers.RunGQL(ctx, q, v, "find")
	if err != nil {
		return err
	}
	writer.Header().Set("Content-Type", "application/json")

	if result.Errors != nil {
		writer.WriteHeader(http.StatusInternalServerError)
		return json.NewEncoder(writer).Encode(result.Errors)
	}
	return json.NewEncoder(writer).Encode(result.Data)
}

func handleUpsertPlace(writer http.ResponseWriter, request *http.Request, placeID string) error {
	// Read and parse request body
	body, err := io.ReadAll(request.Body)
	if err != nil {
		return fmt.Errorf("error reading request body: %v", err)
	}

	var place model.UserPlaceInput
	if err := json.Unmarshal(body, &place); err != nil {
		return fmt.Errorf("error parsing request body: %v", err)
	}

	// Ensure the place ID in the path matches the one in the body
	place.ID = &placeID

	// GraphQL mutation for upserting a user place
	mutation := `mutation UpsertPlace($place: UserPlaceInput!) {
		upsertUserPlace(place: $place) {
			id	
			tag
			display_name {
				text
				language_code
			}
			formatted_address
			location {
				latitude
				longitude
			}
			types
			website_uri
			last_time_used
			place_category
		}
	}`

	// Prepare variables for the GraphQL mutation
	plc, err := json.Marshal(place)
	var m map[string]interface{}
	_ = json.Unmarshal(plc, &m)
	variables := map[string]interface{}{
		"place": &m,
	}

	// Get authenticated context
	ctx, err := auth.GetARequestuthenticatedContext(request)
	if err != nil {
		writer.WriteHeader(http.StatusUnauthorized)
		return fmt.Errorf("authentication required: %v", err)
	}

	// Execute the GraphQL mutation
	result, err := graphqlHandlers.RunGQL(ctx, mutation, variables, "UpsertPlace")
	if err != nil {
		return err
	}
	writer.Header().Set("Content-Type", "application/json")

	if result.Errors != nil {
		writer.WriteHeader(http.StatusInternalServerError)
		return json.NewEncoder(writer).Encode(result.Errors)
	}

	// Extract the upserted place from the result
	var data struct {
		UpsertUserPlace map[string]interface{} `json:"upsertUserPlace"`
	}
	err = json.Unmarshal(result.Data, &data)
	if err != nil {
		writer.WriteHeader(http.StatusInternalServerError)
		return fmt.Errorf("unexpected response format: %v", err)
	}

	return json.NewEncoder(writer).Encode(data.UpsertUserPlace)
}
