package impl

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/api"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/auth"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"net/http"
	"strings"
)

// GameWithFavorite extends the Game struct to include the is_favorite field

func NewGameWithFavoriteAndPost(game persistence.Game, league persistence.League, homeTeam persistence.Team, awayTeam persistence.Team, isFavorite bool, winner persistence.Winner, hasPost *bool) api.Game {
	date := game.Date.Unix()
	return api.Game{
		Id:           api.EncodeGameId(fmt.Sprintf("%s#%s", game.LeagueSeasonID, game.ID)),
		HomeTeam:     api.ToApiTeamNoFav(homeTeam),
		AwayTeam:     api.ToApiTeamNoFav(awayTeam),
		League:       api.ToApiLeague(league),
		Date:         game.Date,
		DateUtcEpoch: &date,
		Location:     game.Location,
		HomeScore:    &game.HomeScore,
		AwayScore:    &game.AwayScore,
		IsFavorite:   &isFavorite,
		Status:       api.GameStatus(game.Status),
		Winner:       (*api.Winner)(&winner),
		HasPost:      hasPost,
	}
}

func NewGameWithFavorite(game persistence.Game, league persistence.League, homeTeam persistence.Team, awayTeam persistence.Team, isFavorite bool, winner persistence.Winner) api.Game {
	return NewGameWithFavoriteAndPost(game, league, homeTeam, awayTeam, isFavorite, winner, nil)
}

// handleGetGames handles the get games endpoint
func handleGetGames(w http.ResponseWriter, r *http.Request, params api.GetGamesParams) error {
	// Parse query parameters
	startDateStr := params.StartDate
	startDate := api.ToTime(params.StartDateEpoch)
	endDate := api.ToTime(params.EndDateEpoch)
	endDateStr := params.EndDate
	teamIDs := params.TeamIds
	leagueID := params.LeagueId
	pageSizeStr := params.PageSize
	nextPageToken := params.NextPageToken

	var order persistence.Order
	if r.URL.Query().Has("order") {
		order = persistence.Order(r.URL.Query().Get("order"))
	} else {
		order = persistence.DES
	}

	// Parse start_date and end_date if provided
	if startDate == nil && startDateStr != nil {
		startDate = startDateStr
	}
	if endDate == nil && endDateStr != nil {
		endDate = endDateStr
	}

	// Parse page_size if provided, default to 20
	pageSize := -1
	if pageSizeStr != nil {
		parsedPageSize := int(*pageSizeStr)
		pageSize = parsedPageSize
	}

	// Create pagination parameters
	pagination := &persistence.PaginationParams{
		Limit: pageSize,
	}

	// Parse nextPageToken if provided
	if nextPageToken != nil && *nextPageToken != "" {
		decodedBytes, err := base64.StdEncoding.DecodeString(*nextPageToken)
		if err != nil {
			return fmt.Errorf("invalid next_page_token format: %v", err)
		}
		simpleAttributes := make(map[string]struct {
			Value string
		})
		if err := json.Unmarshal(decodedBytes, &simpleAttributes); err != nil {
			return fmt.Errorf("invalid next_page_token content: %v", err)
		}

		// transform
		pagination.NextToken = make(map[string]types.AttributeValue)
		for k, v := range simpleAttributes {
			pagination.NextToken[k] = &types.AttributeValueMemberS{
				Value: v.Value,
			}
		}
	}

	// Create a new database instance
	db, err := persistence.NewDatabaseFromContext(r.Context())
	if err != nil {
		return fmt.Errorf("unable to create database client: %v", err)
	}

	// Get user info for checking favorites
	var userID string
	userInfo, err := auth.GetUserInfo(r)
	if err == nil && userInfo.UserID != nil {
		userID = *userInfo.UserID
	}

	// Search for games based on the provided criteria
	var result persistence.PaginatedResult[persistence.Game]
	if teamIDs == nil {
		teamIDs = &[]string{}
	}
	result, err = db.SearchGamesByCombinedCriteria(r.Context(), leagueID, "", *teamIDs, startDate, endDate, pagination, order)

	if err != nil {
		return fmt.Errorf("unable to search games: %v", err)
	}

	// Convert the games to GameWithFavorite objects
	gamesWithFavorite := make([]api.Game, len(result.Items))

	// Create maps to store teams and favorite games
	fteamIDs := make(map[string]bool)
	teamMap := make(map[string]*persistence.Team)
	favoriteGames := make(map[string]bool)

	// Collect all team IDs
	for _, game := range result.Items {
		fteamIDs[game.HomeTeamID] = true
		fteamIDs[game.AwayTeamID] = true
	}

	// Fetch all teams at once
	fteamIDsList := make([]string, 0)
	for teamID := range fteamIDs {
		fteamIDsList = append(fteamIDsList, teamID)
	}
	teamMap, err = db.BulkGetTeamByID(r.Context(), fteamIDsList)

	var postMap map[string]bool
	// If user is logged in, get all favorite games
	if userID != "" {
		// Create a list of games for bulk favorite check
		favoriteGames, err = db.GetUserFavoriteGamesMap(r.Context(), userID)
		if err != nil {
			return fmt.Errorf("unable to get favorite games: %v", err)
		}

		postMap, err = db.GameWithPostsByUserMap(r.Context(), userID)
		if err != nil {
			return fmt.Errorf("unable to get games with post: %v", err)
		}

	}

	// Create GameWithFavorite objects using the maps
	for i, game := range result.Items {
		// Extract league ID from LeagueSeasonID
		leagueID := game.LeagueSeasonID
		if idx := strings.Index(game.LeagueSeasonID, "#"); idx >= 0 {
			leagueID = game.LeagueSeasonID[:idx]
		}

		// Get the league
		league, err := db.GetLeagueByID(r.Context(), leagueID)
		if err != nil {
			return fmt.Errorf("unable to get league: %v", err)
		}

		// Determine winner
		winner := persistence.Tie
		if game.HomeScore > game.AwayScore {
			winner = persistence.HomeWinner
		} else if game.HomeScore < game.AwayScore {
			winner = persistence.AwayWinner
		}

		// Get favorite status
		fullGameID := fmt.Sprintf("%s#%s", game.LeagueSeasonID, game.ID)
		isFavorite := favoriteGames[fullGameID]
		hasPost := postMap[fullGameID]

		gamesWithFavorite[i] = NewGameWithFavoriteAndPost(game, *league, *teamMap[game.HomeTeamID], *teamMap[game.AwayTeamID], isFavorite, winner, &hasPost)

	}

	// Create a PageOfGames object
	var nextToken *string
	if result.NextToken != nil {
		jsonBytes, err := json.Marshal(result.NextToken)
		if err == nil {
			v := base64.StdEncoding.EncodeToString(jsonBytes)
			nextToken = &v
		}
	}

	pageOfGames := api.PageOfGames{
		Items:         &gamesWithFavorite,
		NextPageToken: nextToken,
	}

	// Set response headers
	w.Header().Set("Content-Type", "application/json")

	// Return the games
	return json.NewEncoder(w).Encode(pageOfGames)
}
