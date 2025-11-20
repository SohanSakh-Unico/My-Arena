package sportsapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/sportsapi/sautils"
)

type GetLeagueResponse struct {
	Leagues []League `json:"response"`
}

type Team struct {
	Id       int    `json:"id"`
	Name     string `json:"name"`
	Logo     string `json:"logo"`
	National bool   `json:"national"`
}

type Country struct {
	Id   int    `json:"id"`
	Name string `json:"name"`
	Code string `json:"code"`
	Flag string `json:"flag"`
}

type SeasonString string

func (s *SeasonString) UnmarshalJSON(b []byte) error {
	var asString string
	if err := json.Unmarshal(b, &asString); err == nil {
		*s = SeasonString(asString)
		return nil
	}
	var asNumber int
	if err := json.Unmarshal(b, &asNumber); err == nil {
		*s = SeasonString(fmt.Sprintf("%d", asNumber))
		return nil
	}

	var asNumber2 float64
	if err := json.Unmarshal(b, &asNumber2); err == nil {
		*s = SeasonString(fmt.Sprintf("%d", int(asNumber2)))
		return nil
	}
	return fmt.Errorf("SeasonString: value is not a string or int: %s", string(b))
}

type Season struct {
	Season SeasonString `json:"season"`
	Start  *string      `json:"start"`
	End    *string      `json:"end"`
}

type League struct {
	Id         int       `json:"id"`
	Name       string    `json:"name"`
	LeagueType string    `json:"type"`
	Logo       string    `json:"logo"`
	Country    Country   `json:"country"`
	Seasons    *[]Season `json:"seasons"`
}

type Game struct {
	ID        int        `json:"id"`
	Date      string     `json:"date"`
	Time      string     `json:"time"`
	Timestamp int64      `json:"timestamp"`
	Timezone  string     `json:"timezone"`
	Stage     *string    `json:"stage"`
	Week      *string    `json:"week"`
	Venue     string     `json:"venue"`
	Status    Status     `json:"status"`
	League    LeagueInfo `json:"league"`
	Country   Country    `json:"country"`
	Teams     Teams      `json:"teams"`
	Scores    Scores     `json:"scores"`
}

type GameStatusCode string

const (
	NotStarted GameStatusCode = "NS"
	Quarter1   GameStatusCode = "Q1"
	Quarter2   GameStatusCode = "Q2"
	Quarter3   GameStatusCode = "Q3"
	Quarter4   GameStatusCode = "Q4"
	Overtime   GameStatusCode = "OT"
	BreakTime  GameStatusCode = "BT"
	Halftime   GameStatusCode = "HT"
	FullTime   GameStatusCode = "FT"
	AfterOT    GameStatusCode = "AOT"
	Postponed  GameStatusCode = "POST"
	Cancelled  GameStatusCode = "CANC"
	Suspended  GameStatusCode = "SUSP"
	Awarded    GameStatusCode = "AWD"
	Abandoned  GameStatusCode = "ABD"
)

type Status struct {
	Long  string         `json:"long"`
	Code  GameStatusCode `json:"short"`
	Timer *string        `json:"timer"`
}

type LeagueInfo struct {
	ID     int          `json:"id"`
	Name   string       `json:"name"`
	Type   string       `json:"type"`
	Season SeasonString `json:"season"`
	Logo   string       `json:"logo"`
}

type Teams struct {
	Home TeamInfo `json:"home"`
	Away TeamInfo `json:"away"`
}

type TeamInfo struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Logo string `json:"logo"`
}

type Scores struct {
	Home ScoreDetails `json:"home"`
	Away ScoreDetails `json:"away"`
}

type ScoreDetails struct {
	Quarter1 int  `json:"quarter_1"`
	Quarter2 int  `json:"quarter_2"`
	Quarter3 int  `json:"quarter_3"`
	Quarter4 int  `json:"quarter_4"`
	OverTime *int `json:"over_time"`
	Total    int  `json:"total"`
}

const (
	BasketballAPIURL = "https://v1.basketball.api-sports.io"
	AfApiURL         = "https://v1.american-football.api-sports.io"
	NBAApiURL        = "https://v2.nba.api-sports.io"
	BaseballURL      = "https://v1.baseball.api-sports.io"
	SportsApiKey     = "x-apisports-key"
)

type GameResponse struct {
	Response []Game `json:"response"`
}

// Assume Game and support structs are already defined

func GetGamesByLeagueAndSeason(leagueID int, season string) (*[]Game, error) {
	apiKey, err := apiKey()
	if err != nil {
		return nil, err
	}

	client := &http.Client{}
	url := fmt.Sprintf("%s/games?league=%d&season=%s", BasketballAPIURL, leagueID, season)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}
	req.Header.Add(SportsApiKey, apiKey)

	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("error executing request: %v", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("error reading response: %v", err)
	}

	var response GameResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("error unmarshaling response: %v", err)
	}

	return &response.Response, nil
}

func GetLeagues(countryId int) (*[]League, error) {
	apiKey, err := apiKey()
	if err != nil {
		return nil, err
	}

	// Create HTTP client
	client := &http.Client{}

	// Create request
	url := fmt.Sprintf("%s/leagues?country_id=%d", BasketballAPIURL, countryId)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	// Add headers
	req.Header.Add("x-apisports-key", apiKey)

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
	var response GetLeagueResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("error parsing response body: %v", err)
	}

	return &response.Leagues, nil
}

func apiKey() (string, error) {
	return sautils.GetSportsAPIKey()
}

func GetLeagueSeasonTeams(leagueId int, season string) (*[]Team, error) {
	apiKey, err := apiKey()
	if err != nil {
		return nil, err
	}

	// Create HTTP client
	client := &http.Client{}

	// Create request
	url := fmt.Sprintf("%s/teams?league=%d&season=%s", BasketballAPIURL, leagueId, season)
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("error creating request: %v", err)
	}

	// Add headers
	req.Header.Add("x-apisports-key", apiKey)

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

	var response struct {
		Teams []Team `json:"response"`
	}
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf("error parsing response body: %v", err)
	}

	return &response.Teams, nil
}
