package main

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/auth"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/graphql/model"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/graphql/scalar"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-sdk-go-v2/aws"
)

// TestMain is used to set up the test environment
func TestMain(m *testing.M) {
	// Skip loading the OpenAPI spec during tests
	// This is done by setting an environment variable that we'll check in init()
	//os.Setenv("SKIP_OPENAPI_VALIDATION", "true")

	// Set up a mock database for testing
	mockDB := persistence.NewMockDatabase()

	// Add some test data to the mock database
	mockDB.Leagues = []persistence.League{
		{
			ID:          "league1",
			Name:        "NBA",
			Description: "English Premier League",
			Colors:      []string{"red", "blue"},
			Logo:        "logo1.png",
		},
	}

	mockDB.Teams = []persistence.Team{
		{
			ID:     "team1",
			Name:   "Manchester United",
			Colors: []string{"red", "white"},
		},
	}

	// Set the mock database for the tests
	persistence.SetMockDatabase(mockDB)

	// Run the tests
	exitCode := m.Run()

	// Clean up the mock database
	persistence.ClearMockDatabase()

	// Exit with the same code
	os.Exit(exitCode)
}

// TestSortRoutesByLength is in sort_routes_test.go

func TestHandler(t *testing.T) {

	// Create test cases
	tests := []struct {
		name          string
		method        string
		path          string
		body          string
		headers       map[string]string
		expectedCode  int
		expectedBody  string
		expectedError bool
	}{
		{
			name:         "Valid health request",
			method:       "GET",
			path:         "/health",
			headers:      map[string]string{"Content-Type": "application/json"},
			expectedCode: http.StatusOK,
			expectedBody: `{"status":"healthy","version":"2.0.0"}
`,
		},
		{
			name:          "Invalid method",
			method:        "POST",
			path:          "/health",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusMethodNotAllowed,
			expectedError: false,
		},
		{
			name:          "Invalid path",
			method:        "GET",
			path:          "/invalid",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusNotFound,
			expectedError: false,
		},
		{
			name:          "Valid leagues request",
			method:        "GET",
			path:          "/leagues",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedBody:  "[{\"id\":\"league1\",\"name\":\"NBA\",\"description\":\"English Premier League\",\"colors\":[\"red\",\"blue\"],\"logo\":\"logo1.png\"}]\n",
			expectedError: false,
		},
		{
			name:         "Valid teams request",
			method:       "GET",
			path:         "/leagues/league1/teams",
			headers:      map[string]string{"Content-Type": "application/json"},
			expectedCode: http.StatusOK,
			expectedBody: `[{"colors":["red","white"],"description":"Manchester United","favourite":false,"id":"team1","logo":"","name":"Manchester United"}]
`,
			expectedError: false,
		},
		{
			name:          "Get fav teams request",
			method:        "GET",
			path:          "/favourite/teams",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedBody:  "[]\n",
			expectedError: false,
		},
		{
			name:         "Set fav teams request",
			method:       "POST",
			path:         "/favourite/teams",
			headers:      map[string]string{"Content-Type": "application/json"},
			expectedCode: http.StatusOK,
			body:         "[{\"league_id\":\"league1\",\"team_id\":\"team1\",\"favourite\":true}]",
			expectedBody: `[{"favourite":true,"league_id":"league1","team_id":"team1"}]
`,
			expectedError: false,
		},
		{
			name:         "Lookup contacts",
			method:       "GET",
			path:         "/contacts/lookup?pn=93406738449",
			headers:      map[string]string{"Content-Type": "application/json"},
			expectedCode: http.StatusOK,

			expectedError: false,
		},
		{
			name:         "Lookup contacts POST",
			method:       "POST",
			path:         "/contacts/lookup",
			body:         `{"phone_numbers":["93406738449"]}`,
			headers:      map[string]string{"Content-Type": "application/json"},
			expectedCode: http.StatusOK,

			expectedError: false,
		},
		{
			name:         "Get Contacts  empty",
			method:       "GET",
			path:         "/contacts/lookup?pn=xxx",
			headers:      map[string]string{"Content-Type": "application/json"},
			expectedCode: http.StatusOK,
			expectedBody: `[]
`,
			expectedError: false,
		},
		{
			name:         "Get followed",
			method:       "GET",
			path:         "/contacts/followed",
			headers:      map[string]string{"Content-Type": "application/json"},
			expectedCode: http.StatusOK,
			expectedBody: `[]
`,
			expectedError: false,
		},
		{
			name:         "Get followers",
			method:       "GET",
			path:         "/contacts/followers",
			headers:      map[string]string{"Content-Type": "application/json"},
			expectedCode: http.StatusOK,
			expectedBody: `[]
`,
			expectedError: false,
		},
		{
			name:         "Get user picture presigned URL",
			method:       "GET",
			path:         "/user/picture/uploadUrl",
			headers:      map[string]string{"Content-Type": "application/json"},
			expectedCode: http.StatusOK,

			expectedError: false,
		},
		{
			name:         "Get user info",
			method:       "GET",
			path:         "/user/me",
			headers:      map[string]string{"Content-Type": "application/json"},
			expectedCode: http.StatusOK,

			expectedError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			userId := "7438a4e8-5041-70d3-8146-a174e6b7a002"
			auth.SetMockAuth(&auth.UserInfo{
				UserID: &userId,
			})
			// Create mock APIGatewayProxyRequest
			apireq := events.APIGatewayProxyRequest{
				Resource:                        "/{proxy+}",
				Path:                            tt.path,
				HTTPMethod:                      tt.method,
				Headers:                         tt.headers,
				MultiValueHeaders:               nil,
				QueryStringParameters:           nil,
				MultiValueQueryStringParameters: nil,
				PathParameters:                  map[string]string{"proxy": tt.path[1:]},
				StageVariables:                  nil,
				RequestContext: events.APIGatewayProxyRequestContext{
					AccountID: "123456789012",
					Stage:     "test",
					//RequestID:    test(),,
					APIID:        "testapi",
					DomainName:   "api.myarena.dev",
					DomainPrefix: "api",
					Protocol:     "https",
				},
				Body:            tt.body,
				IsBase64Encoded: false,
			}

			// Create handler with test registry
			resp, err := Handler(context.Background(), apireq)

			// Check error expectations
			if (err != nil) != tt.expectedError {
				t.Errorf("Handler.Handle() error = %v, expectedError %v", err, tt.expectedError)
				return
			}

			// Check status code
			if resp.StatusCode != tt.expectedCode {
				t.Errorf("Handler.Handle() status code = %v, expected %v", resp.StatusCode, tt.expectedCode)
			}

			t.Logf("resp.Body: %v", resp.Body)
			// Check response body if expected
			if tt.expectedBody != "" && resp.Body != tt.expectedBody {
				t.Errorf("Handler.Handle() body = %v, expected %v", resp.Body, tt.expectedBody)
			}
		})
	}
}

type graphQLQuery struct {
	Query     *string                `json:"query"`
	Mutation  *string                `json:"mutation"`
	Variables map[string]interface{} `json:"variables"`
}

func NewGraphQLQuery(query string, variables map[string]interface{}) (string, error) {
	req := graphQLQuery{
		Query:     &query,
		Variables: variables,
	}
	b, err := json.Marshal(req)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func NewForceGraphQLQuery(query string, variables map[string]interface{}) string {
	r, err := NewGraphQLQuery(query, variables)
	if err != nil {
		log.Fatal().Err(err)
	}
	return r
}

func NewGraphQLMutation(mutation string, variables map[string]interface{}) (string, error) {
	req := graphQLQuery{
		Mutation:  &mutation,
		Variables: variables,
	}
	b, err := json.Marshal(req)
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func NewForceGraphQLMutation(mutation string, variables map[string]interface{}) string {
	r, err := NewGraphQLMutation(mutation, variables)
	if err != nil {
		log.Fatal().Err(err)
	}
	return r
}

func pstrings(s []string) []*string {
	r := make([]*string, len(s))
	for i := range s {
		r[i] = &s[i]
	}
	return r
}

func epoch(n int64) *scalar.Epoch {
	t := scalar.Epoch(time.Unix(n, 0))
	return &t
}

/*
func strings(s []string) []*string {
	r := make([]*string, len(s))
	for i := range s {
		r[i] = &s[i]
	}
	return r
}

/*
func epoch(n int64) *scalar.Epoch {
	t := scalar.Epoch(time.Unix(n, 0))
	return &t
}*/

func TestHandlerNoMock(t *testing.T) {
	persistence.SetMockDatabase(nil)
	authToken := "eyJraWQiOiJ1UkNvS2dhTW5pUUFOZ2JGSGJxT2Q4enM1N1pZQVdcL2dHU1wvNnJ4d2lFbDA9IiwiYWxnIjoiUlMyNTYifQ.eyJzdWIiOiI3NDc4YTRhOC0wMDYxLTcwMmItZmExNS02YjUyNmUyYzFjNTMiLCJpc3MiOiJodHRwczpcL1wvY29nbml0by1pZHAudXMtZWFzdC0xLmFtYXpvbmF3cy5jb21cL3VzLWVhc3QtMV9jbGpzNnNTbDMiLCJ2ZXJzaW9uIjoyLCJjbGllbnRfaWQiOiI2NnIydGYyaWFpN2VvOHJtdm5nMTk3cXVlbCIsIm9yaWdpbl9qdGkiOiI5Y2ZkNWExMS1iMGI2LTQ3MGUtYmEyNi1hNjBiMDA5NzZkYWMiLCJ0b2tlbl91c2UiOiJhY2Nlc3MiLCJzY29wZSI6Im9wZW5pZCIsImF1dGhfdGltZSI6MTc0OTQxMTA4OSwiZXhwIjoxNzQ5NDE0Njg5LCJpYXQiOjE3NDk0MTEwODksImp0aSI6Ijc5ODAxMjY0LTY0YjEtNDNlOC1hYjI5LTZlNjUyOGVhYTFhYSIsInVzZXJuYW1lIjoiNzQ3OGE0YTgtMDA2MS03MDJiLWZhMTUtNmI1MjZlMmMxYzUzIn0.SA2LFdzj_VBfMpmU9ceK-dEYcfUdQqQO7D2tP5iSgXx0Uw22yq7PZwmdK9iyBBbXJgVtl_rTBkhwExiLSy3-6s89ME4PWwgeKeIGdswW54rocgWCFsZBqhGG2PxswISHrn_Kf6vKyGzVVJaNe57wViUKHv5XZNn8uq8VALGMhdsQNfao6FHZXyEm4k2TB2jnXdtFIKThsF45kqzvSYc4TNGIu7wBerGE9jlHlBfW4CU6JFogbpsCCnvA_wveLpdOqDRnBABvXAfTpMbUQhlJnqxplDfCpTFp1_Sji7Sj_ZfPtMfOV6igJB85_zSim75w9TD_QBBlbNd-OxZj7hlMlQ"
	// Create test cases
	tests := []struct {
		name          string
		method        string
		path          string
		body          string
		headers       map[string]string
		expectedCode  int
		expectedBody  string
		expectedError bool
		auth          *string
	}{
		{
			name:         "Get user",
			method:       "GET",
			path:         "/user/me",
			headers:      map[string]string{"Content-Type": "application/json"},
			expectedCode: http.StatusOK,
			//auth:          &authToken,
			expectedError: false,
		},
		{
			name:         "Valid leagues request",
			method:       "GET",
			path:         "/leagues",
			headers:      map[string]string{"Content-Type": "application/json"},
			expectedCode: http.StatusOK,
			//auth:         &authToken,
			expectedBody: `[{"colors":null,"description":"NCAA","id":"sportsapi-116","logo":"https://media.api-sports.io/basketball/leagues/116.png","name":"NCAA"},{"colors":null,"description":"NBA","id":"sportsapi-12","logo":"https://media.api-sports.io/basketball/leagues/12.png","name":"NBA"},{"colors":null,"description":"NBA W","id":"sportsapi-13","logo":"https://media.api-sports.io/basketball/leagues/13.png","name":"NBA W"},{"colors":null,"description":"NCAA Women","id":"sportsapi-423","logo":"https://media.api-sports.io/basketball/leagues/423.png","name":"NCAA Women"}]
`,
			expectedError: false,
		},
		{
			name:          "Valid teams request",
			method:        "GET",
			path:          "/leagues/sportsapi-12/teams",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
		},
		{
			name:          "Get followed",
			method:        "GET",
			path:          "/contacts/followed",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
		},
		{
			name:          "Valid teams request",
			method:        "GET",
			path:          "/leagues/sportsapi-116/teams",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
		},
		{
			name:          "Valid teams request MLB",
			method:        "GET",
			path:          "/leagues/BASEBALL-SA-1/teams",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
		},
		{
			name:          "Valid teams request NBA",
			method:        "GET",
			path:          "/leagues/sportsapi-13/teams",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
		},
		{
			name:          "Fav teams request",
			method:        "GET",
			path:          "/favourite/teams",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			auth:          &authToken,
		},
		{
			name:          "List games next page",
			method:        "GET",
			path:          "/games?next_page_token=eyJEYXRlIjp7IlZhbHVlIjoiMjAyNC0xMC0xMFQwMjowMDowMCswMjowMCJ9LCJFbnRpdHlUeXBlIjp7IlZhbHVlIjoiR0FNRSJ9LCJQSyI6eyJWYWx1ZSI6IkxFQUdVRSNzcG9ydHNhcGktMTIjU0VBU09OI2QxMjY0N2MwLTM1OWMtMTFmMC1hNjk5LTQyZDZmY2E0NzFjMSJ9LCJTSyI6eyJWYWx1ZSI6IkdBTUUjc3BvcnRzYXBpLTQyNTA4NiJ9fQ==",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
		},
		{
			name:          "List games",
			method:        "GET",
			path:          "/games",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
		},
		{
			name:          "List games ASC",
			method:        "GET",
			path:          "/games?order=ASC&team_ids=sportsapi-133&page_size=1",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
		},
		{
			name:          "Fv games request",
			method:        "GET",
			path:          "/favourite/games",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
		},
		/// sportsapi-176_f8c6dd3a-359c-11f0-a699-42d6fca471c1_sportsapi-314831
		{
			name:          "Set Fv games request",
			method:        "POST",
			path:          "/favourite/games",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			// language=json
			body: `[
  {
    "game_id": "sportsapi-176_f8c6dd3a-359c-11f0-a699-42d6fca471c1_sportsapi-314831",
    "favorite": true
  }
]
`,
		},
		{
			name:          "Create a GamePost",
			method:        "POST",
			path:          "/games/sportsapi-12_d12647c0-359c-11f0-a699-42d6fca471c1_sportsapi-413874/post",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusInternalServerError,
			expectedError: false,
			// language=JSON
			body: `{
  
}
`,
		},
		{
			name:          "Update a GamePost",
			method:        "PATCH",
			path:          "/games/sportsapi-12_d12647c0-359c-11f0-a699-42d6fca471c1_sportsapi-413874/post",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			// language=JSON
			body: `{
  "note": "this is a test post changed",
  "rating": 6,
  "location": {
        "display_name": {
            "language_code": "it",
            "text": "Parco Urbano Cafè Imperia"
        },
        "formatted_address": "Lungomare Amerigo Vespucci, 18100 Imperia IM, Italy",
        "id": "ChIJnzLERRxs0hIRVuc84wTdA1c",
        "location": {
            "latitude": 43.8846321,
            "longitude": 8.029105099999999
        },
        "tag": "Nice Place",
        "types": [
            "bar",
            "cafeteria",
            "cafe",
            "event_venue",
            "restaurant",
            "food",
            "point_of_interest",
            "establishment"
        ],
        "website_uri": "https://rentysport.com/shops/14/products?sport=1&ref=nolobici&framed"
    },
  "friends": [
    {
      "user_id": "64a89418-1011-7012-5376-302f1f5c6a00"
    }
  ],
  "pictures": [
    {
      "id": "1547ba0f-d672-49a5-a33d-ec8f0f5bfe3f"
    }
  ]
}
`,
		},
		{
			name:          "Update a GamePost2",
			method:        "PATCH",
			path:          "/games/sportsapi-12_d12647c0-359c-11f0-a699-42d6fca471c1_sportsapi-413874/post",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			// language=JSON
			body: `{
  "note": "this is a test post changed",
  "rating": 6,
  "friends": [
  ],
  "pictures": []
}
`,
		},
		{
			name:          "Update a GamePost3",
			method:        "PATCH",
			path:          "/games/sportsapi-12_d12647c0-359c-11f0-a699-42d6fca471c1_sportsapi-413874/post",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			// language=JSON
			body: `{
  "note": "this is a test post changed",
  "rating": 6,
  "friends": [
  ],
  "pictures": []
}
`,
		},
		{
			name:          "Update a GamePost4",
			method:        "PATCH",
			path:          "/games/BASEBALL-SA-1_e8a724bc-6181-11f0-a9f1-42d6fca471c1_BASEBALL-SA-164966/post",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			// language=JSON
			body: `
{
  "location": {
    "id": "ChIJLVqby8P-v1QR5biU-gsWHus",
    "place_category": "AtPub",
    "location": {
      "longitude": -122.9831369,
      "latitude": 44.9445589
    },
    "display_name": {
      "text": "Starbucks",
      "language_code": "en"
    },
    "formatted_address": "1134 Lancaster Dr NE, Salem, OR 97301, USA"
  },
  "rating": 8.9,
  "winner_prediction": null,
  "note_visibility": "PUBLIC",
  "friends": [
    {
      "first_name": "Molly",
      "user_id": "24189458-e041-7075-69a5-c9aba703d40a",
      "picture": "https://myarena-assets.s3.us-east-1.amazonaws.com/user-pictures/ded08403-ed78-4536-91a8-3ac85ef5df9b?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Checksum-Mode=ENABLED&X-Amz-Credential=ASIAZ355NOIU7RBIVT6P%2F20250814%2Fus-east-1%2Fs3%2Faws4_request&X-Amz-Date=20250814T154013Z&X-Amz-Expires=3600&X-Amz-Security-Token=IQoJb3JpZ2luX2VjEAAaCXVzLWVhc3QtMSJGMEQCIDqau6qBisVDvxIzXq2a%2Bqr%2FGUDCGyWwto0H%2BEzDQm71AiB1vEt%2BIV5Up2UNwDAjhEocwd57gZokmSxVhGgjqA82TyqrAwhJEAAaDDY3ODQ2NTIwNDc3NyIM3ICD%2F31gSElEdIUuKogDwigI8xsX6zH%2BjaUL6fT%2F1ly44BwKDZjxiDvEFiKF1v6aLVY1f4tepfyW1ECRap1VlC%2FYWytsy4VOP51hBlfIxXuMSh0aloNF%2FpiMrduP1OVixK0O5ORW5ZaLQ6whdwRbFYxlbk%2BwZi4ETNYkxg1sIutFdkEkS0iDgfYdcj4thj4Y%2BAmA42HDcLzCQgpZXE14xGBeDqGhPY6RbU1uKPaJNxLq6XoyNfczQBXt76nBbVIH5XYxp2K7gXiS4W71pdibv1xUyky2lkDgtVL8cB93hd%2Bt3xg7CSO1g4obWAJ7Pf86ptQc3z7l67RtYjSJNR56Nf7b3t%2Fo49oTePzu1z%2Fj23%2BpgwGQpsnOss9H%2FYlGmDCVvnVtp81kzwnjfk4W98n994Kz3%2Fd%2BiRP8BufoQ8fpwmda8buRjBDfdXVZrgSydk4PLIStmyyZi40pXPLqiYe8laSGAsRRK0PVPdiX4YvNMTZzgIkNeUJYUE%2FdlvV%2FErPbYbywmBsX8ObWIcmLkihBMQfEoUxRfLYwq4H4xAY6ngG%2Fez98voPeCDRzxWAeLqKGSadWvEhvV9oYz%2FREVw1HBXkUGuZ%2BvXCTOpx7aj9cDP3ECPabSDzm3t7TBMQt7SpzfvzsUZux6Gb%2F3c7ndTVnC0lDoVpEyYiI7%2FhkfcWvp9nPmzvqKgTdCjSb81qTw%2B1uS%2F8Nv2n0O7k%2B9v7T5Vdc4z%2B%2B%2BJmykqK5STBPuu5DcXJO9adarHaPrH0QbuHQ0w%3D%3D&X-Amz-SignedHeaders=host&x-id=GetObject&X-Amz-Signature=19be7b57c47f046732fc3788a0a9549d3bed89e7167e141f5ff4500085f60fe5",
      "last_name": "Weiss"
    },
    {
      "first_name": "Jake",
      "user_id": "14d88488-f0e1-7033-e454-57c0b9d1a1cd",
      "picture": "",
      "last_name": "Weiss"
    },
    {
      "first_name": "Nico",
      "user_id": "24d804d8-10f1-70ad-5371-a6ea7a7f4b71",
      "picture": "",
      "last_name": "Matsu"
    },
    {
      "first_name": "Thomas",
      "user_id": "d4e8f418-c061-70bf-828d-4f0c765951a1",
      "picture": "",
      "last_name": "Schaper"
    },
    {
      "first_name": "Zach",
      "user_id": "448814e8-7021-701a-7faa-1e7074e1b27f",
      "picture": "https://myarena-assets.s3.us-east-1.amazonaws.com/user-pictures/448814e8-7021-701a-7faa-1e7074e1b27f?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Checksum-Mode=ENABLED&X-Amz-Credential=ASIAZ355NOIU7RBIVT6P%2F20250814%2Fus-east-1%2Fs3%2Faws4_request&X-Amz-Date=20250814T154014Z&X-Amz-Expires=3600&X-Amz-Security-Token=IQoJb3JpZ2luX2VjEAAaCXVzLWVhc3QtMSJGMEQCIDqau6qBisVDvxIzXq2a%2Bqr%2FGUDCGyWwto0H%2BEzDQm71AiB1vEt%2BIV5Up2UNwDAjhEocwd57gZokmSxVhGgjqA82TyqrAwhJEAAaDDY3ODQ2NTIwNDc3NyIM3ICD%2F31gSElEdIUuKogDwigI8xsX6zH%2BjaUL6fT%2F1ly44BwKDZjxiDvEFiKF1v6aLVY1f4tepfyW1ECRap1VlC%2FYWytsy4VOP51hBlfIxXuMSh0aloNF%2FpiMrduP1OVixK0O5ORW5ZaLQ6whdwRbFYxlbk%2BwZi4ETNYkxg1sIutFdkEkS0iDgfYdcj4thj4Y%2BAmA42HDcLzCQgpZXE14xGBeDqGhPY6RbU1uKPaJNxLq6XoyNfczQBXt76nBbVIH5XYxp2K7gXiS4W71pdibv1xUyky2lkDgtVL8cB93hd%2Bt3xg7CSO1g4obWAJ7Pf86ptQc3z7l67RtYjSJNR56Nf7b3t%2Fo49oTePzu1z%2Fj23%2BpgwGQpsnOss9H%2FYlGmDCVvnVtp81kzwnjfk4W98n994Kz3%2Fd%2BiRP8BufoQ8fpwmda8buRjBDfdXVZrgSydk4PLIStmyyZi40pXPLqiYe8laSGAsRRK0PVPdiX4YvNMTZzgIkNeUJYUE%2FdlvV%2FErPbYbywmBsX8ObWIcmLkihBMQfEoUxRfLYwq4H4xAY6ngG%2Fez98voPeCDRzxWAeLqKGSadWvEhvV9oYz%2FREVw1HBXkUGuZ%2BvXCTOpx7aj9cDP3ECPabSDzm3t7TBMQt7SpzfvzsUZux6Gb%2F3c7ndTVnC0lDoVpEyYiI7%2FhkfcWvp9nPmzvqKgTdCjSb81qTw%2B1uS%2F8Nv2n0O7k%2B9v7T5Vdc4z%2B%2B%2BJmykqK5STBPuu5DcXJO9adarHaPrH0QbuHQ0w%3D%3D&X-Amz-SignedHeaders=host&x-id=GetObject&X-Amz-Signature=7801835b756cf46243e77ef656d8098e6ed05fbaa166a664f2b011a321e5c501",
      "last_name": "Loeb"
    },
    {
      "first_name": "Juli",
      "user_id": "4448b4c8-9011-7026-6bc4-767df681e407",
      "picture": "https://myarena-assets.s3.us-east-1.amazonaws.com/user-pictures/4448b4c8-9011-7026-6bc4-767df681e407?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Checksum-Mode=ENABLED&X-Amz-Credential=ASIAZ355NOIU7RBIVT6P%2F20250814%2Fus-east-1%2Fs3%2Faws4_request&X-Amz-Date=20250814T154014Z&X-Amz-Expires=3600&X-Amz-Security-Token=IQoJb3JpZ2luX2VjEAAaCXVzLWVhc3QtMSJGMEQCIDqau6qBisVDvxIzXq2a%2Bqr%2FGUDCGyWwto0H%2BEzDQm71AiB1vEt%2BIV5Up2UNwDAjhEocwd57gZokmSxVhGgjqA82TyqrAwhJEAAaDDY3ODQ2NTIwNDc3NyIM3ICD%2F31gSElEdIUuKogDwigI8xsX6zH%2BjaUL6fT%2F1ly44BwKDZjxiDvEFiKF1v6aLVY1f4tepfyW1ECRap1VlC%2FYWytsy4VOP51hBlfIxXuMSh0aloNF%2FpiMrduP1OVixK0O5ORW5ZaLQ6whdwRbFYxlbk%2BwZi4ETNYkxg1sIutFdkEkS0iDgfYdcj4thj4Y%2BAmA42HDcLzCQgpZXE14xGBeDqGhPY6RbU1uKPaJNxLq6XoyNfczQBXt76nBbVIH5XYxp2K7gXiS4W71pdibv1xUyky2lkDgtVL8cB93hd%2Bt3xg7CSO1g4obWAJ7Pf86ptQc3z7l67RtYjSJNR56Nf7b3t%2Fo49oTePzu1z%2Fj23%2BpgwGQpsnOss9H%2FYlGmDCVvnVtp81kzwnjfk4W98n994Kz3%2Fd%2BiRP8BufoQ8fpwmda8buRjBDfdXVZrgSydk4PLIStmyyZi40pXPLqiYe8laSGAsRRK0PVPdiX4YvNMTZzgIkNeUJYUE%2FdlvV%2FErPbYbywmBsX8ObWIcmLkihBMQfEoUxRfLYwq4H4xAY6ngG%2Fez98voPeCDRzxWAeLqKGSadWvEhvV9oYz%2FREVw1HBXkUGuZ%2BvXCTOpx7aj9cDP3ECPabSDzm3t7TBMQt7SpzfvzsUZux6Gb%2F3c7ndTVnC0lDoVpEyYiI7%2FhkfcWvp9nPmzvqKgTdCjSb81qTw%2B1uS%2F8Nv2n0O7k%2B9v7T5Vdc4z%2B%2B%2BJmykqK5STBPuu5DcXJO9adarHaPrH0QbuHQ0w%3D%3D&X-Amz-SignedHeaders=host&x-id=GetObject&X-Amz-Signature=8f194c7a766ffa834438e86db040f34ae4544002682de95c401e234d79320e22",
      "last_name": "Valle"
    }
  ]
}`,
		},
		{
			name:          "GET a GamePost",
			method:        "GET",
			path:          "/games/sportsapi-12_d12647c0-359c-11f0-a699-42d6fca471c1_sportsapi-413874/post",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
		},
		{
			name:          "Request upload URL",
			method:        "POST",
			path:          "/upload/prepare",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			// language=JSON
			body: `[{"media_type":"image/jpeg"}]
`,
		},
		{
			name:          "Ramiro's post",
			method:        "PATCH",
			path:          "/games/sportsapi-13_c0321a7a-4b95-11f0-984c-42d6fca471c1_sportsapi-443165/post",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			// language=JSON
			body: `{
  "rating": 0,
  "location": {
    "id": "ChIJBYaXUGIoQg0RAIlKM0o3jio",
    "display_name": {
      "text": "Casa Macareno"
    },
    "location": {
      "latitude": 40.425963599999996,
      "longitude": -3.7047437000000003
    },
    "tag": "CM2",
    "types": [],
    "formatted_address": "C. de San Vicente Ferrer, 44, Centro, 28004 Madrid, Spain",
    "category": "foodAndDrink"
  },
  "friends": [
    {
      "user_id": "7478a4a8-0061-702b-fa15-6b526e2c1c53",
      "picture": "https:\/\/myarena-assets.s3.us-east-1.amazonaws.com\/user-pictures\/149dc5f5-d784-4469-8b02-0e9d5ff2fb46?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Checksum-Mode=ENABLED&X-Amz-Credential=ASIAZ355NOIUQT2O2L2Y%2F20250709%2Fus-east-1%2Fs3%2Faws4_request&X-Amz-Date=20250709T051753Z&X-Amz-Expires=3600&X-Amz-Security-Token=IQoJb3JpZ2luX2VjEJX%2F%2F%2F%2F%2F%2F%2F%2F%2F%2FwEaCXVzLWVhc3QtMSJIMEYCIQDC07bD7jEaD8frRxfhhekyWTDhklfPlgwA2EmwasyOIwIhAIqzIb2UDcwZlr72q%2B1y83phE3DBk9QyeblxtEQ7LnMzKrQDCJ7%2F%2F%2F%2F%2F%2F%2F%2F%2F%2FwEQABoMNjc4NDY1MjA0Nzc3IgyvZlMZ4mrHfCuFEacqiAPymHNQV2UvXD4h5rMbhIi2mt1b8tQpcdEn2VP69LXTu5oykfxhOCkQlKuWjA1VEAbkUCK99M4b7sTVCsvsflv6UDsatjzqGNfhH7DIjSj18MkvdmvwDfpOqso4z%2FE4ngvExMjPL7%2BhCs8PWaPLnDC5%2FKw4mUziLQBZuIXHStpMHAsaK3%2BNOXU9DGEmWO3zvQ8MgqCYHuya0KEBcunJ7MD94F6ibWBJVDYWGYXAmI2dh8XY2UOCwivsPFsagSd62b7nABeNEDlQcXQ0p72Q1zSKGqjzItJWqcmywpbtuRJqdGBprXfvB2tCyX31lim2xN3qJTd5pd%2Fie6o%2Fq%2Fx2P2tFf2vSWjBHLG8b3mo00HlrEyGCUc0jt8x33IJdxr%2FVihLMf1PC5VIAYnse8vSulWt6JRKD19RfJnlUQDBvROvjKs%2BhACUaAOl%2B%2F%2Fuz0Pekeo5dYyJ9W%2Fpw%2FYmx1zso15NoqdsmQY9UvUTRjCjiC7Duvl0YuKRD9K4BYeRWMqxiOXQZaIrNh3b1EjCs77fDBjqcAR6x7I30MSh%2B0gokIfDjrbxcCU0el6IAabWWZy%2FxKljMcnXfx1KGJQun%2FuEWQ%2FQR%2FASM%2BhNo7C0dR%2BEJcsBFSHbyEGjdPykmCDgywIeAD%2FOKQ5bGXJIehtMSNyZC44HeYufeW%2BfvPLgMitfxKQQVOqwtyGo0mNtkoZo6mmyA0rc5yQolTqh%2Bcqvp8cHfucRiGNOCDN171gHbwZe97A%3D%3D&X-Amz-SignedHeaders=host&x-id=GetObject&X-Amz-Signature=30f354f094bf58e71ffa9266dfda77c0b8879041b5bc06b1d3a9c47e2bdd7cd9",
      "last_name": "Ballestra",
      "first_name": "Vittorio"
    }
  ],
  "pictures": [
    {
      "id": "28b52ea6-3460-41d5-8c98-7c3fa0da67c7",
      "url": "https:\/\/myarena-assets.s3.us-east-1.amazonaws.com\/uploads\/28b52ea6-3460-41d5-8c98-7c3fa0da67c7.bin?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Checksum-Mode=ENABLED&X-Amz-Credential=ASIAZ355NOIUQT2O2L2Y%2F20250709%2Fus-east-1%2Fs3%2Faws4_request&X-Amz-Date=20250709T051753Z&X-Amz-Expires=3600&X-Amz-Security-Token=IQoJb3JpZ2luX2VjEJX%2F%2F%2F%2F%2F%2F%2F%2F%2F%2FwEaCXVzLWVhc3QtMSJIMEYCIQDC07bD7jEaD8frRxfhhekyWTDhklfPlgwA2EmwasyOIwIhAIqzIb2UDcwZlr72q%2B1y83phE3DBk9QyeblxtEQ7LnMzKrQDCJ7%2F%2F%2F%2F%2F%2F%2F%2F%2F%2FwEQABoMNjc4NDY1MjA0Nzc3IgyvZlMZ4mrHfCuFEacqiAPymHNQV2UvXD4h5rMbhIi2mt1b8tQpcdEn2VP69LXTu5oykfxhOCkQlKuWjA1VEAbkUCK99M4b7sTVCsvsflv6UDsatjzqGNfhH7DIjSj18MkvdmvwDfpOqso4z%2FE4ngvExMjPL7%2BhCs8PWaPLnDC5%2FKw4mUziLQBZuIXHStpMHAsaK3%2BNOXU9DGEmWO3zvQ8MgqCYHuya0KEBcunJ7MD94F6ibWBJVDYWGYXAmI2dh8XY2UOCwivsPFsagSd62b7nABeNEDlQcXQ0p72Q1zSKGqjzItJWqcmywpbtuRJqdGBprXfvB2tCyX31lim2xN3qJTd5pd%2Fie6o%2Fq%2Fx2P2tFf2vSWjBHLG8b3mo00HlrEyGCUc0jt8x33IJdxr%2FVihLMf1PC5VIAYnse8vSulWt6JRKD19RfJnlUQDBvROvjKs%2BhACUaAOl%2B%2F%2Fuz0Pekeo5dYyJ9W%2Fpw%2FYmx1zso15NoqdsmQY9UvUTRjCjiC7Duvl0YuKRD9K4BYeRWMqxiOXQZaIrNh3b1EjCs77fDBjqcAR6x7I30MSh%2B0gokIfDjrbxcCU0el6IAabWWZy%2FxKljMcnXfx1KGJQun%2FuEWQ%2FQR%2FASM%2BhNo7C0dR%2BEJcsBFSHbyEGjdPykmCDgywIeAD%2FOKQ5bGXJIehtMSNyZC44HeYufeW%2BfvPLgMitfxKQQVOqwtyGo0mNtkoZo6mmyA0rc5yQolTqh%2Bcqvp8cHfucRiGNOCDN171gHbwZe97A%3D%3D&X-Amz-SignedHeaders=host&x-id=GetObject&X-Amz-Signature=7a3a7c608c1e3a2daea63df32804dfae2840dcf1e3746e1690f3f1d3ca60b555"
    },
    {
      "id": "a8f7b0dc-6acd-4480-853a-3f9555a4b550",
      "url": "https:\/\/myarena-assets.s3.us-east-1.amazonaws.com\/uploads\/a8f7b0dc-6acd-4480-853a-3f9555a4b550.bin?X-Amz-Algorithm=AWS4-HMAC-SHA256&X-Amz-Credential=ASIAZ355NOIUQT2O2L2Y%2F20250709%2Fus-east-1%2Fs3%2Faws4_request&X-Amz-Date=20250709T052144Z&X-Amz-Expires=3600&X-Amz-Security-Token=IQoJb3JpZ2luX2VjEJX%2F%2F%2F%2F%2F%2F%2F%2F%2F%2FwEaCXVzLWVhc3QtMSJIMEYCIQDC07bD7jEaD8frRxfhhekyWTDhklfPlgwA2EmwasyOIwIhAIqzIb2UDcwZlr72q%2B1y83phE3DBk9QyeblxtEQ7LnMzKrQDCJ7%2F%2F%2F%2F%2F%2F%2F%2F%2F%2FwEQABoMNjc4NDY1MjA0Nzc3IgyvZlMZ4mrHfCuFEacqiAPymHNQV2UvXD4h5rMbhIi2mt1b8tQpcdEn2VP69LXTu5oykfxhOCkQlKuWjA1VEAbkUCK99M4b7sTVCsvsflv6UDsatjzqGNfhH7DIjSj18MkvdmvwDfpOqso4z%2FE4ngvExMjPL7%2BhCs8PWaPLnDC5%2FKw4mUziLQBZuIXHStpMHAsaK3%2BNOXU9DGEmWO3zvQ8MgqCYHuya0KEBcunJ7MD94F6ibWBJVDYWGYXAmI2dh8XY2UOCwivsPFsagSd62b7nABeNEDlQcXQ0p72Q1zSKGqjzItJWqcmywpbtuRJqdGBprXfvB2tCyX31lim2xN3qJTd5pd%2Fie6o%2Fq%2Fx2P2tFf2vSWjBHLG8b3mo00HlrEyGCUc0jt8x33IJdxr%2FVihLMf1PC5VIAYnse8vSulWt6JRKD19RfJnlUQDBvROvjKs%2BhACUaAOl%2B%2F%2Fuz0Pekeo5dYyJ9W%2Fpw%2FYmx1zso15NoqdsmQY9UvUTRjCjiC7Duvl0YuKRD9K4BYeRWMqxiOXQZaIrNh3b1EjCs77fDBjqcAR6x7I30MSh%2B0gokIfDjrbxcCU0el6IAabWWZy%2FxKljMcnXfx1KGJQun%2FuEWQ%2FQR%2FASM%2BhNo7C0dR%2BEJcsBFSHbyEGjdPykmCDgywIeAD%2FOKQ5bGXJIehtMSNyZC44HeYufeW%2BfvPLgMitfxKQQVOqwtyGo0mNtkoZo6mmyA0rc5yQolTqh%2Bcqvp8cHfucRiGNOCDN171gHbwZe97A%3D%3D&X-Amz-SignedHeaders=host&x-id=PutObject&X-Amz-Signature=c1f6afc0d6783bbaa371e23b76516e4524bde1f96507b073f0fbff16972f97d3"
    }
  ]
}
`,
		},
		{
			name:          "Ramiro's post 2",
			method:        "PATCH",
			path:          "/games/BASEBALL-SA-1_e8a724bc-6181-11f0-a9f1-42d6fca471c1_BASEBALL-SA-164905/post",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			// language=JSON
			body: `{
  "note_visibility": "PUBLIC",
  "location": {
    "location": {
      "longitude": -121.1692863,
      "latitude": 44.259105299999995
    },
    "types": [
      "point_of_interest",
      "establishment"
    ],
    "display_name": {
      "text": "Ed Staub & Sons Propane",
      "language_code": "en"
    },
    "formatted_address": "1819 S 1st St, Redmond, OR 97756, USA",
    "id": "ChIJjXwhxdXUuFQRq1VokLrb97s",
    "category": null
  },
  "rating": 5.4,
  "winner_prediction": null,
  "note": "N"
}`,
		},
		{
			name:          "Search Places REST",
			method:        "POST",
			path:          "/places/search",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			// language=JSON
			body: `{
  "text": "Pubs",
  "latitude": 40.7288053,
  "longitude": -73.9896791
}
`,
		},
		{
			name:          "Search Places no loc REST",
			method:        "POST",
			path:          "/places/search",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			// language=JSON
			body: `{
  "text": "Pubs"
}
`,
		},
		{
			name:          "Get User Places REST",
			method:        "GET",
			path:          "/user/places",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
		},
		{
			name:          "Root schema",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			// language=json
			body: `{
  "query": "query { __schema { types { name } }}"
}`,
		},
		{
			name:          "Get user",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,

			body: NewForceGraphQLQuery(
				// language=graphql
				`query { user { user_id, first_name, last_name, email, phone_number, followersCount, followingCount, hearts: likesCount(feedBackType: Heart), likes: likesCount(feedBackType: Like), following { userId, firstName} , followers { userId, firstName}  }}`,
				map[string]interface{}{}),
		},
		{
			name:          "Get user places",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`query getPlaces($q: String!, $lat: Float, $lng: Float) {
    user {
        places {
            display_name {
                text
            }
            id
            types
			last_time_used
			place_category
        }
    }

    places(query: $q, latitude: $lat, longitude: $lng) {
        display_name {
            text
            language_code
        }
        formatted_address
        types
        website_uri
        id
		location {
			latitude
			longitude
		}
		distance
    }
}`,
				map[string]interface{}{"q": "Pubs",
					"lat": 40.7288053,
					"lng": -73.9896791}),
		},
		{
			name:          "Last Season",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`{
    league(id: "sportsapi-423") {
        last_season {
            id
            name
            from
            to
        }
    }
}`,
				map[string]interface{}{
					"pageSize":   10,
					"startToken": nil,
				}),
		},
		{
			name:          "Feed from Ramiro",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`query GetUserGamePostFeed($pageSize: Int, $startToken: String) { user { __typename gamePostFeed(pageSize: $pageSize, startToken: $startToken) { __typename nextToken items { __typename ...SocialGamePostFragment } } } }
fragment DisplayNameFragment on DisplayName { __typename text language_code }
fragment FeedbackCounterFragment on FeedbackCounter { __typename feedbackType count reacted }
fragment GameFragment on Game { __typename id homeTeam { __typename ...TeamFragment } awayTeam { __typename ...TeamFragment } league { __typename ...LeagueFragment } dateUtcEpoch: date location venue homeScore awayScore status isFavorite hasPost winner }
fragment GamePostCommentFragment on GamePostComment { __typename id author { __typename ...UserProfileInfoFragment } comment date }
fragment GamePostFragment on GamePost { __typename id author { __typename ...UserProfileInfoFragment } game { __typename ...GameFragment } friends { __typename ...UserProfileInfoFragment } location { __typename ...UserPlaceFragment } pictures { __typename ...PictureMetadataFragment } note rating noteVisibility date winnerForecast }
fragment GeolocationFragment on Geolocation { __typename latitude longitude }
fragment LeagueFragment on League { __typename id name logo colors }
fragment PictureMetadataFragment on PictureMetadata { __typename id url }
fragment SocialGamePostFragment on SocialGamePost { __typename id gamePost { __typename ...GamePostFragment } numberOfComments hearts: feedbackCounters(feedbackType: Heart) { __typename ...FeedbackCounterFragment } comments(pageSize: 5, startToken: null) { __typename nextToken items { __typename ...GamePostCommentFragment } } }
fragment TeamFragment on Team { __typename id name logo isFavourite colors code }
fragment UserPlaceFragment on UserPlace { __typename id tag display_name { __typename ...DisplayNameFragment } formatted_address location { __typename ...GeolocationFragment } types place_category website_uri distance last_time_used }
fragment UserProfileInfoFragment on UserProfileInfo { __typename userId firstName lastName picture }
`,
				map[string]interface{}{
					"pageSize":   10,
					"startToken": nil,
				}),
		},
		{
			name:          "Get leagues and games",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`{
    league(id:"BASEBALL-SA-1") {
        id
        name
        last_season {
            id
            name
            from
            to

            teams(pageSize: 2) {
                nextToken
                items {
                    id
                    name
                    logo
                    colors
                }
            }

            games(pageSize: 2) {
                nextToken
                items {
                    id
                    date
                    status
					homeTeam {
                        name
                        logo
                        colors
                    }
                    awayTeam {
                        name
                        logo
                        colors
                    }
                }
            }
        }
    }
}`,
				map[string]interface{}{"q": "Pubs",
					"lat": 40.7288053,
					"lng": -73.9896791}),
		}, //
		{
			name:          "Scorecard test one team",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`query scorecards($tids: [String!]){
    user {
        scoreCardStats(teamIds: $tids, timeZone: "America/New_York") {
            totalGames
            totalViewed
            avgRating
            watchedLosses
            watchedWins
            watchedTies
            teamHighlights {
                team {
                    id
                    name
                }
                type
                value
            }
            activityStat {
                month
                year
                numPost
            }
            topRated {
                date
                rating
                game {
                    date
                    homeTeam {
                        name
                    }
                    awayTeam {
                        name
                    }
                }
            }
            topViewedTeams {
                team {
                    id
                    name
                }
                views
            }
            topFriends {
                friend {
                    userId
                    firstName
                    lastName
                }
                viewedGames
                winsWithFriend
                mineAvgRating
            }
            gamesByCategory {
                category
                viewedGames
                wins
            }
            gamesByLocation {
                viewedGames
                location {
                    id
                    display_name {
                        text
                    }
                    place_category
                }
            }
            highlights {
                highlightType: __typename
                ... on PostStreakHighlight {
                    type
                    streakLength
                }
                ... on FriendHighlight {
                    friend {
                        firstName
                        lastName
                    }
                    numViews
                }
                ... on LocationHighlight {
                    category
                    numViews
                }
            }
        }
    }
}`,
				map[string]interface{}{
					"tids": []string{"BASEBALL-SA-3"},
				}),
		},
		{
			name:          "Scorecard test",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`{
    user {
        scoreCardStats {
            totalGames
            totalViewed
            avgRating
            watchedLosses
            watchedWins
            watchedTies
            teamHighlights {
                team {
                    id
                    name
                }
                type
                value
            }
            activityStat {
                month
                year
                numPost
            }
            topRated {
                date
                rating
                game {
                    date
                    homeTeam {
                        name
                    }
                    awayTeam {
                        name
                    }
                }
            }
            topViewedTeams {
                team {
                    id
                    name
					nextGame {
						date
					}
                }
                views
                views
            }
            topFriends {
                friend {
                    userId
                    firstName
                    lastName
                }
                viewedGames
                winsWithFriend
                mineAvgRating
            }
            gamesByCategory {
                category
                viewedGames
                wins
            }
            gamesByLocation {
                viewedGames
                location {
                    id
                    display_name {
                        text
                    }
					place_category
                }
            }
            highlights {
                highlightType: __typename
                ... on PostStreakHighlight {
                    type
                    streakLength
                }
                ... on FriendHighlight {
                    friend {
                        firstName
                        lastName
                    }
                    numViews
                }
                ... on LocationHighlight {
                    category
                    numViews
                }
            }
        }
    }
}`,
				map[string]interface{}{"q": "Pubs",
					"lat": 40.7288053,
					"lng": -73.9896791}),
		},
		{
			name:          "Gamestats ramy",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`query GetGamesWithStats($gamesFilter: GamesFilterInput!, $sort: Order!, $statsFilter: GamesFilterInput!, $timeZone: String) { games(filter: $gamesFilter, order: $sort, pageSize: 10, startToken: null) { __typename nextToken items { __typename ...GameFragment } } gameStatsByMonth(filter: $statsFilter, timeZone: $timeZone) { __typename ...GameStatsFragment } }
fragment GameFragment on Game { __typename id homeTeam { __typename ...TeamFragment } awayTeam { __typename ...TeamFragment } league { __typename ...LeagueFragment } dateUtcEpoch: date location venue homeScore awayScore status isFavorite hasPost winner }
fragment GameStatsFragment on GameStats { __typename month year numberOfGames }
fragment LeagueFragment on League { __typename id name logo colors }
fragment TeamFragment on Team { __typename id name logo isFavourite colors code }
`,
				map[string]interface{}{
					"gamesFilter": &model.GamesFilterInput{
						ByLeagueID: aws.String("BASEBALL-SA-1"),
						FromDate:   epoch(1754017200),
						ToDate:     epoch(1756695599),
						StatusIn: []model.GameStatus{
							model.GameStatusCompleted,
							model.GameStatusPostponed,
							model.GameStatusInProgress,
						},
					},
					"sort": "DESCENDING",
					"statsFilter": &model.GamesFilterInput{
						ByLeagueID: aws.String("BASEBALL-SA-1"),
						FromDate:   epoch(1738378800),
						ToDate:     epoch(1769914799),
					},
					"timeZone": "America/Argentina/Buenos_Aires",
				}),
		},

		{
			name:          "Get fav teams with stats",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`{
    user {
        gamePosts(teamIds: ["SA-NFL-20","SA-NBA-1"]) {
            id
            game {
                date
				status
                homeTeam {
                    name
                    id
                }
                awayTeam {
                    name
                    id
                }
            }
        }
        
        favouriteTeams {
            id
            name
            nextGame(since: 1747260000) {
                id
                date
                venue
                status
                homeTeam {
                    name
                }

                awayTeam {
                    name
                }
                homeScore
                awayScore
            }
            stats {
                wins
                losses
                ties
                played
                watchedGames
            }
        }
    }
}`,
				map[string]interface{}{"q": "Pubs",
					"lat": 40.7288053,
					"lng": -73.9896791}),
		},
		{
			name:          "Get user graphql",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`query  {
    user {
        user_id
        first_name
        last_name
        username
        picture
    }

}`,
				map[string]interface{}{"q": "Pubs",
					"lat": 40.7288053,
					"lng": -73.9896791}),
		},
		{
			name:          "Get league graphql",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`{
    leagues{
        id
        name
        last_season {
            id
            name
        }
        seasons {
            id
            name
            is_last
        }
    }
}`,
				map[string]interface{}{"q": "Pubs",
					"lat": 40.7288053,
					"lng": -73.9896791}),
		},
		{
			name:          "Get Schema",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			// language=json
			body: `{
  "query": "query { __schema { types { name } }}"
}`,
		},
		{
			name:          "Get user",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			// language=json
			body: `{
  "query": "query { user { user_id }}"
}`,
		},
		{
			name:          "Get user places",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`query getPlaces($q: String!, $lat: Float, $lng: Float) {
    user {
        places {
            display_name {
                text
            }
            id
            types
			last_time_used
        }
    }

    places(query: $q, latitude: $lat, longitude: $lng) {
        display_name {
            text
            language_code
        }
        formatted_address
        types
        website_uri
        id
		location {
			latitude
			longitude
		}
		distance
		place_category
    }
}`,
				map[string]interface{}{"q": "Pubs",
					"lat": 40.7288053,
					"lng": -73.9896791}),
		},
		{
			name:          "Get user graphql",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`query  {
    user {
        user_id
        first_name
        last_name
        username
        picture
    }

}`,
				map[string]interface{}{"q": "Pubs",
					"lat": 40.7288053,
					"lng": -73.9896791}),
		},
		{
			name:          "Get feed",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`query {
    user {
        user_id
        gamePostFeed(pageSize: 17) {
			nextToken
            items {
                gamePost {
                    id
					date
					author {
						firstName
					}
                    game {
                        id
						homeTeam {
								name
								isFavourite						
						}
						awayTeam {
							name
							isFavourite				
						}
                    }
                }
            }
        }
    }
}`,
				map[string]interface{}{}),
		},
		{
			name:          "Get leagues Ramy",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`fragment LeagueFragment on League {
    id
    name
    logo
    colors
    last_season {
        name
        teams(pageSize: -1, startToken: null, onlyFavourite: true) {
            nextToken
            items {
                id
                name
                isFavourite
            }
        }
    }
}

query GetLeagues {
    leagues {
        ...LeagueFragment
    }
}`,
				map[string]interface{}{}),
		},
		{
			name:          "Get feed page 2",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`query users($nextToken: String){
    user {
        user_id
        gamePostFeed(startToken: $nextToken, pageSize: 1) {
            nextToken
            items {
                gamePost {
					date
                    author {
                        userId
                        firstName
                        lastName
                    }
                    id
                    game {
                        id
                        awayScore
                        homeScore
                        date
                        awayTeam {
                            name
                        }
                        homeTeam {
                            name
                        }
                    }
                }
            }
        }
    }
}`,
				map[string]interface{}{
					"nextToken": "eyJNIjp7Ijc0NzhhNGE4LTAwNjEtNzAyYi1mYTE1LTZiNTI2ZTJjMWM1MyI6eyJNIjp7IlNLIjp7IlMiOiJHQU1FUE9TVCNzcG9ydHNhcGktMTIjZDEyNjQ3YzAtMzU5Yy0xMWYwLWE2OTktNDJkNmZjYTQ3MWMxI3Nwb3J0c2FwaS00MTM5MDIifSwiUEsiOnsiUyI6IlVTRVIjNzQ3OGE0YTgtMDA2MS03MDJiLWZhMTUtNmI1MjZlMmMxYzUzIn0sIlBLMiI6eyJTIjoiR0FNRVBPU1QjVVNFUiM3NDc4YTRhOC0wMDYxLTcwMmItZmExNS02YjUyNmUyYzFjNTMifSwiU0syIjp7IlMiOiIyMDI1LTA2LTAzVDE4OjA2OjQ4WiJ9fX0sImU0Mzg0NGE4LTQwYzEtNzBmNS1jNGZlLWM2MGQwN2E5NGM0NSI6eyJNIjp7IlNLMiI6eyJTIjoiMjAyNS0wNi0wM1QxODozODowOFoifSwiU0siOnsiUyI6IkdBTUVQT1NUI3Nwb3J0c2FwaS0xMiNkMTI2NDdjMC0zNTljLTExZjAtYTY5OS00MmQ2ZmNhNDcxYzEjc3BvcnRzYXBpLTQxMzg3NyJ9LCJQSyI6eyJTIjoiVVNFUiNlNDM4NDRhOC00MGMxLTcwZjUtYzRmZS1jNjBkMDdhOTRjNDUifSwiUEsyIjp7IlMiOiJHQU1FUE9TVCNVU0VSI2U0Mzg0NGE4LTQwYzEtNzBmNS1jNGZlLWM2MGQwN2E5NGM0NSJ9fX19fQ==",
				}),
		},
		{
			name:          "Get feed page 3",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`query users($nextToken: String){
    user {
        user_id
        gamePostFeed(startToken: $nextToken, pageSize: 10) {
            nextToken
            items {
                gamePost {
					date
                    author {
                        userId
                        firstName
                        lastName
                    }
                    id
                    game {
                        id
                        awayScore
                        homeScore
                        date
                        awayTeam {
                            name
                        }
                        homeTeam {
                            name
                        }
                    }
                }
            }
        }
    }
}`,
				map[string]interface{}{
					"nextToken": "eyJNIjp7Ijc0NzhhNGE4LTAwNjEtNzAyYi1mYTE1LTZiNTI2ZTJjMWM1MyI6eyJNIjp7IlNLMiI6eyJTIjoiMjAyNS0wNi0wM1QxODowNjo0OFoifSwiU0siOnsiUyI6IkdBTUVQT1NUI3Nwb3J0c2FwaS0xMiNkMTI2NDdjMC0zNTljLTExZjAtYTY5OS00MmQ2ZmNhNDcxYzEjc3BvcnRzYXBpLTQxMzkwMiJ9LCJQSyI6eyJTIjoiVVNFUiM3NDc4YTRhOC0wMDYxLTcwMmItZmExNS02YjUyNmUyYzFjNTMifSwiUEsyIjp7IlMiOiJHQU1FUE9TVCNVU0VSIzc0NzhhNGE4LTAwNjEtNzAyYi1mYTE1LTZiNTI2ZTJjMWM1MyJ9fX0sImU0Mzg0NGE4LTQwYzEtNzBmNS1jNGZlLWM2MGQwN2E5NGM0NSI6eyJNIjp7IlBLIjp7IlMiOiJVU0VSI2U0Mzg0NGE4LTQwYzEtNzBmNS1jNGZlLWM2MGQwN2E5NGM0NSJ9LCJQSzIiOnsiUyI6IkdBTUVQT1NUI1VTRVIjZTQzODQ0YTgtNDBjMS03MGY1LWM0ZmUtYzYwZDA3YTk0YzQ1In0sIlNLMiI6eyJTIjoiMjAyNS0wNi0wM1QxMzoyMzozNVoifSwiU0siOnsiUyI6IkdBTUVQT1NUI3Nwb3J0c2FwaS0xMiNkMTI2NDdjMC0zNTljLTExZjAtYTY5OS00MmQ2ZmNhNDcxYzEjc3BvcnRzYXBpLTQxMzg3NCJ9fX19fQ==",
				}),
		},
		{
			name:          "Create user places",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`mutation updatePlace($plc: UserPlaceInput!) {
    upsertUserPlace(place: $plc) {
        display_name {
            text
        }
        id
        types
		last_time_used
    }
}`,
				map[string]interface{}{
					"plc": map[string]interface{}{
						"tag": "MyPub",
						"id":  "ChIJB4G3vM1t0hIRlcYA14pf7wU",
						"display_name": map[string]interface{}{
							"text":          "Winston Churchill",
							"language_code": "it",
						},
						"types": []string{
							"hamburger_restaurant",
							"bar",
							"american_restaurant",
							"restaurant",
							"food",
							"point_of_interest",
							"establishment",
						},
						"website_uri":       "https://winstonchurchillimperia.it/",
						"formatted_address": "Via Giuseppe Airenti, 378, 18100 Imperia IM, Italy",
						"location": map[string]interface{}{
							"latitude":  43.879966599999996,
							"longitude": 8.0138366,
						},
					},
				}),
		},
		{
			name:          "Create user places REST",
			method:        "PATCH",
			path:          "/user/places/ChIJB4G3vM1t0hIRlcYA14pf7wU",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			// language=JSON
			body: `{
  "tag": "MyPub",
  "id": "ChIJB4G3vM1t0hIRlcYA14pf7wU",
  "display_name": {
    "text": "Winston Churchill",
    "language_code": "it"
  },
  "types": [
    "hamburger_restaurant",
    "bar",
    "american_restaurant",
    "restaurant",
    "food",
    "point_of_interest",
    "establishment"
  ],
  "website_uri": "https://winstonchurchillimperia.it/",
  "formatted_address": "Via Giuseppe Airenti, 378, 18100 Imperia IM, Italy",
  "location": {
    "latitude": 43.879966599999996,
    "longitude": 8.0138366
  },
	"place_category": "AtHome"
}`,
		},
		{
			name:          "Get game post with friends",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`fragment gamePostDetails on SocialGamePost{
    id
    numberOfComments
    likes: feedbackCounters { count, reacted }
    gamePost {
        id
        date
        author {
            userId
            firstName
            lastName
            picture			
        }
        friends {
            firstName
            lastName
            picture
        }
        pictures {
            url
            id
        }
        location {
            display_name {
                text
            }
        }
        game {
            id
            awayScore
            homeScore
            date
            awayTeam {
                name
				isFavourite
            }
            homeTeam {
                name
				isFavourite
            }
            hasPost
            season {
                from
                to
                name
                league {
                    name
                }
            }

        }
    }
    comments( pageSize: 2 ) {
        nextToken
        items {
            id
            author {
                firstName
				picture
            }
            date
            comment
        }
    }
}

query users{
    socialGamePost(id: "e43844a8-40c1-70f5-c4fe-c60d07a94c45#sportsapi-12#d12647c0-359c-11f0-a699-42d6fca471c1#sportsapi-449250") {
        ...gamePostDetails
    }
}`,
				map[string]interface{}{
					//"nextToken": ""
				}),
		},
		{
			name:          "Get games in a time interval",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`

query games{
    games(filter: {allFavouriteTeams: true, fromDate:1762106400 , toDate: 1767484800}) {
        nextToken
        items {
            id
            date
            homeTeam {
                name
				isFavourite
            }
            awayTeam {
                name
				isFavourite
            }
            status
        }
    }
    
    gameStatsByMonth(filter: {allFavouriteTeams: true}, timeZone: "Europe/Rome") {
        month
        year
        numberOfGames
    }
}`,
				map[string]interface{}{
					//"nextToken": ""
				}),
		},
		{
			name:          "Get games in a time interval Rami",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`query GetGamesWithStats($gamesFilter: GamesFilterInput!, $statsFilter: GamesFilterInput!, $timeZone: String) {
    games(filter: $gamesFilter, pageSize: -1, startToken: null) { 
        __typename 
        items { 
            __typename 
            ...GameFragment 
        } 
    } 
    
    gameStatsByMonth(filter: $statsFilter, timeZone: $timeZone) { 
        __typename ...GameStatsFragment 
    } 
}

fragment GameFragment on Game { 
    __typename 
    id 
    homeTeam { 
        __typename 
        ...TeamFragment 
    } 
    awayTeam { 
        __typename 
        ...TeamFragment 
    } 
    league { 
        __typename 
        ...LeagueFragment 
    } 
    
    dateUtcEpoch: date 
    location 
    venue 
    homeScore 
    awayScore 
    status 
    isFavorite 
    hasPost 
    winner 
}

fragment GameStatsFragment on GameStats { 
    __typename 
    month 
    year 
    numberOfGames 
}

fragment LeagueFragment on League { 
    __typename 
    id 
    name 
    logo 
    colors 
}
fragment TeamFragment on Team { 
    __typename 
    id 
    name 
    logo 
    isFavourite 
    colors 
    code 
}`,
				map[string]interface{}{
					"gamesFilter": &model.GamesFilterInput{
						ByTeamIds: pstrings([]string{
							"BASEBALL-SA-2",
							"BASEBALL-SA-963",
							"BASEBALL-SA-3",
							"BASEBALL-SA-4",
							"BASEBALL-SA-5",
						}),
						FromDate: epoch(1751342400),
						ToDate:   epoch(1754020799),
					},
					"statsFilter": &model.GamesFilterInput{
						ByTeamIds: pstrings([]string{
							"BASEBALL-SA-2",
							"BASEBALL-SA-963",
							"BASEBALL-SA-3",
							"BASEBALL-SA-4",
							"BASEBALL-SA-5",
						}),
						FromDate: epoch(1735707600),
						ToDate:   epoch(1767243600),
					},
					"timeZone": "Europe/Rome",
				}),
		},
		{
			name:          "Get games with team in a time interval Rami",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`query GetUserGamePosts($teamIds: [String!]) { user { __typename gamePosts(teamIds: $teamIds) { __typename ...GamePostFragment } } }
fragment DisplayNameFragment on DisplayName { __typename text language_code }
fragment GameFragment on Game { __typename id homeTeam { __typename ...TeamFragment } awayTeam { __typename ...TeamFragment } league { __typename ...LeagueFragment } dateUtcEpoch: date location venue homeScore awayScore status isFavorite hasPost winner }
fragment GamePostFragment on GamePost { __typename id author { __typename ...UserProfileInfoFragment } game { __typename ...GameFragment } friends { __typename ...UserProfileInfoFragment } location { __typename ...UserPlaceFragment } pictures { __typename ...PictureMetadataFragment } note rating noteVisibility date winnerForecast }
fragment GeolocationFragment on Geolocation { __typename latitude longitude }
fragment LeagueFragment on League { __typename id name logo colors }
fragment PictureMetadataFragment on PictureMetadata { __typename id url }
fragment TeamFragment on Team { __typename id name logo isFavourite colors code }
fragment UserPlaceFragment on UserPlace { __typename id tag display_name { __typename ...DisplayNameFragment } formatted_address location { __typename ...GeolocationFragment } website_uri distance last_time_used place_category }
fragment UserProfileInfoFragment on UserProfileInfo { __typename userId firstName lastName picture }
`,
				map[string]interface{}{
					"teamIds": []string{
						//"BASEBALL-SA-24",
					},
				}),
		},
		{
			name:          "Create a comment",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`mutation createComment($gamePostId:String!, $comment: String!) {
    addComment(gamePostId: $gamePostId, text:$comment ) {
        id
        comment
        date
    }
}`,
				map[string]interface{}{
					"gamePostId": "e43844a8-40c1-70f5-c4fe-c60d07a94c45#sportsapi-12#d12647c0-359c-11f0-a699-42d6fca471c1#sportsapi-449250",
					"comment":    "This is another comment",
				}),
		},
		{
			name:          "Search contacts",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`query searchContacts($searchString: String, $token: String) {
    contacts(filter: $searchString, pageSize: 10, startToken: $token) {
        items {
            userId
            firstName
            lastName
			following
        }
        nextToken
    }
}`,
				map[string]interface{}{
					"searchString": "B",
					"token":        nil,
				}),
		},
		{
			name:          "Delete a comment",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`mutation createComment($gamePostId:String!, $commentId: UUID!) {
    deleteComment(gamePostId: $gamePostId, commentId:$commentId)
}`,
				map[string]interface{}{
					"gamePostId": "e43844a8-40c1-70f5-c4fe-c60d07a94c45#sportsapi-12#d12647c0-359c-11f0-a699-42d6fca471c1#sportsapi-449250",
					"commentId":  "9033d3cf-0e02-4216-b8b7-e1504fad7ae7",
				}),
		},
		{
			name:          "Create a feedback",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`mutation like($gamePostId:String!, $type: FeedbackType!) {
    addFeedback(gamePostId: $gamePostId, feedback:$type ) {
        id
        likes: feedbackCounters(feedbackType: Like) {
			count
        }
        feedbacks {
            author {
                firstName
            }
            date
            feedbackType
        }
    }
}`,
				map[string]interface{}{
					"gamePostId": "e43844a8-40c1-70f5-c4fe-c60d07a94c45#sportsapi-12#d12647c0-359c-11f0-a699-42d6fca471c1#sportsapi-449250",
					"type":       model.FeedbackTypeLike,
				}),
		},
		{
			name:          "Delete a feedback",
			method:        "POST",
			path:          "/graphql",
			headers:       map[string]string{"Content-Type": "application/json"},
			expectedCode:  http.StatusOK,
			expectedError: false,
			body: NewForceGraphQLQuery(
				// language=graphql
				`mutation like($gamePostId:String!, $type: FeedbackType!) {
    removeFeedback(gamePostId: $gamePostId, feedback:$type ) {
        id
        likes: feedbackCounters(feedbackType: Like) {
			count
        }
        feedbacks {
            author {
                firstName
            }
            date
            feedbackType
        }
    }
}`,
				map[string]interface{}{
					"gamePostId": "e43844a8-40c1-70f5-c4fe-c60d07a94c45#sportsapi-12#d12647c0-359c-11f0-a699-42d6fca471c1#sportsapi-449250",
					"type":       model.FeedbackTypeLike,
				}),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Ramiro
			//userId := "e43844a8-40c1-70f5-c4fe-c60d07a94c45"
			userId := "448814e8-7021-701a-7faa-1e7074e1b27f"
			//userId := "7438a4e8-5041-70d3-8146-a174e6b7a002"
			//userId := "7478a4a8-0061-702b-fa15-6b526e2c1c53"
			//userId := "e43844a8-40c1-70f5-c4fe-c60d07a94c45"
			if tt.auth == nil {
				auth.SetMockAuth(&auth.UserInfo{
					UserID: &userId,
				})
			} else {
				tt.headers["Authorization"] = "Bearer " + *tt.auth
			}
			// Create mock APIGatewayProxyRequest
			apireq := events.APIGatewayProxyRequest{
				Resource:                        "/{proxy+}",
				Path:                            tt.path,
				HTTPMethod:                      tt.method,
				Headers:                         tt.headers,
				MultiValueHeaders:               nil,
				QueryStringParameters:           nil,
				MultiValueQueryStringParameters: nil,
				PathParameters:                  map[string]string{"proxy": tt.path[1:]},
				StageVariables:                  nil,
				RequestContext: events.APIGatewayProxyRequestContext{
					AccountID: "123456789012",
					Stage:     "test",
					//RequestID:    test(),,
					APIID:        "testapi",
					DomainName:   "api.myarena.dev",
					DomainPrefix: "api",
					Protocol:     "https",
				},
				Body:            tt.body,
				IsBase64Encoded: false,
			}

			// Create handler with test registry
			resp, err := Handler(context.Background(), apireq)

			// Try to pretty print JSON response
			var prettyJSON bytes.Buffer
			if err := json.Indent(&prettyJSON, []byte(resp.Body), "", "    "); err == nil {
				t.Logf("resp.Body: \n%s", prettyJSON.String())
			} else {
				t.Logf("resp.Body: %v", resp.Body)
			}

			// Check error expectations
			if (err != nil) != tt.expectedError {
				t.Errorf("Handler.Handle() error = %v, expectedError %v", err, tt.expectedError)
				return
			}

			// Check status code
			if resp.StatusCode != tt.expectedCode {
				t.Errorf("Handler.Handle() status code = %v, expected %v", resp.StatusCode, tt.expectedCode)
			}

			// Check response body if expected
			if tt.expectedBody != "" && resp.Body != tt.expectedBody {
				t.Errorf("Handler.Handle() body = %v, expected %v", resp.Body, tt.expectedBody)
			}
		})
	}
}
