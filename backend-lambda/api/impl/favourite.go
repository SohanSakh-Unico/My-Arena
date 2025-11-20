package impl

import (
	"encoding/json"
	"fmt"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/api"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/auth"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
	"net/http"
	"strings"
)

// handleGetUserFavouriteTeams handles the get user favourite teams endpoint
func handleGetUserFavouriteTeams(w http.ResponseWriter, r *http.Request) error {
	// Authenticate user
	userInfo, err := auth.GetUserInfo(r)
	if err != nil {
		return fmt.Errorf("invalid token: %v", err)
	}

	// Create a new database instance
	db, err := persistence.NewDatabaseFromContext(r.Context())
	if err != nil {
		return fmt.Errorf("unable to create database client: %v", err)
	}

	// Get the user's favourite teams
	teams, err := db.GetUserFavoriteTeams(r.Context(), *userInfo.UserID)
	if err != nil {
		return fmt.Errorf("unable to get user favourite teams: %v", err)
	}

	// Create a slice of TeamWithFavorite to include the favourite field
	teamsWithFavorite := make([]api.Team, len(teams))
	for i, team := range teams {
		teamsWithFavorite[i] = api.ToApiTeam(team, true)
	}

	// Set response headers
	w.Header().Set("Content-Type", "application/json")

	// Return the teams
	return json.NewEncoder(w).Encode(teamsWithFavorite)
}

// handleSetFavouriteTeamIds handles the set favourite team IDs endpoint
func handleSetFavouriteTeamIds(w http.ResponseWriter, r *http.Request) error {
	// Authenticate user
	userInfo, err := auth.GetUserInfo(r)
	if err != nil {
		return fmt.Errorf("invalid token: %v", err)
	}

	// Parse request body
	var teamRefs []api.TeamRef
	if err := json.NewDecoder(r.Body).Decode(&teamRefs); err != nil {
		return fmt.Errorf("invalid request body: %v", err)
	}

	// Create a new database instance
	db, err := persistence.NewDatabaseFromContext(r.Context())
	if err != nil {
		return fmt.Errorf("unable to create database client: %v", err)
	}

	// Process team references based on their favourite flag
	for _, teamRef := range teamRefs {
		if teamRef.Favourite {
			// Add team to favourites if the favourite flag is true
			if err := db.AddTeamToUserFavorites(r.Context(), *userInfo.UserID, teamRef.TeamId); err != nil {
				return fmt.Errorf("unable to add team to favourites: %v", err)
			}
		} else {
			// Remove team from favourites if the favourite flag is false
			if err := db.RemoveTeamFromUserFavorites(r.Context(), *userInfo.UserID, teamRef.TeamId); err != nil {
				return fmt.Errorf("unable to remove team from favourites: %v", err)
			}
		}
	}

	// Set response headers
	w.Header().Set("Content-Type", "application/json")

	// Return the updated favourite teams
	return json.NewEncoder(w).Encode(teamRefs)
}

// handleGetFavoriteGames handles the get favorite games endpoint
func handleGetFavoriteGames(w http.ResponseWriter, r *http.Request) error {
	// Authenticate user
	userInfo, err := auth.GetUserInfo(r)
	if err != nil {
		return fmt.Errorf("invalid token: %v", err)
	}

	// Create a new database instance
	db, err := persistence.NewDatabaseFromContext(r.Context())
	if err != nil {
		return fmt.Errorf("unable to create database client: %v", err)
	}

	postMap, err := db.GameWithPostsByUserMap(r.Context(), *userInfo.UserID)
	if err != nil {
		return fmt.Errorf("unable to get games with post: %v", err)
	}

	// Get the user's favorite games with pagination
	pagination := &persistence.PaginationParams{
		Limit: 100, // Set a reasonable limit
	}
	result, err := db.GetUserFavoriteGames(r.Context(), *userInfo.UserID, pagination)
	if err != nil {
		return fmt.Errorf("unable to get user favorite games: %v", err)
	}

	// Convert the games to GameWithFavorite objects
	gamesWithFavorite := make([]api.Game, len(result.Items))
	for i, game := range result.Items {
		// Get the home team
		homeTeam, err := db.GetTeamByID(r.Context(), game.HomeTeamID)
		if err != nil {
			return fmt.Errorf("unable to get home team: %v", err)
		}

		// Get the away team
		awayTeam, err := db.GetTeamByID(r.Context(), game.AwayTeamID)
		if err != nil {
			return fmt.Errorf("unable to get away team: %v", err)
		}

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

		// Create a GameWithFavorite object
		winner := persistence.Tie
		if game.HomeScore > game.AwayScore {
			winner = persistence.HomeWinner
		} else if game.HomeScore < game.AwayScore {
			winner = persistence.AwayWinner
		}

		hasPost := postMap[fmt.Sprintf("%s#%s", game.LeagueSeasonID, game.ID)]

		gamesWithFavorite[i] = NewGameWithFavoriteAndPost(game, *league, *homeTeam, *awayTeam, true, winner, &hasPost)

	}

	// Set response headers
	w.Header().Set("Content-Type", "application/json")

	// Return the games
	return json.NewEncoder(w).Encode(gamesWithFavorite)
}

// handleUpdateFavoriteGame handles the update favorite game endpoint
func handleUpdateFavoriteGame(w http.ResponseWriter, r *http.Request) error {
	// Authenticate user
	userInfo, err := auth.GetUserInfo(r)
	if err != nil {
		return fmt.Errorf("invalid token: %v", err)
	}

	// Parse request body
	var gameRefs []api.FavoriteGameRef
	if err := json.NewDecoder(r.Body).Decode(&gameRefs); err != nil {
		return fmt.Errorf("invalid request body: %v", err)
	}

	// Create a new database instance
	db, err := persistence.NewDatabaseFromContext(r.Context())
	if err != nil {
		return fmt.Errorf("unable to create database client: %v", err)
	}

	// Process game references based on their favorite flag
	for _, gameRef := range gameRefs {
		if gameRef.Favorite {

			gameId := api.DecodeGameId(gameRef.GameId)
			// Add game to favorites if the favorite flag is true
			if err := db.AddGameToUserFavorites(r.Context(), *userInfo.UserID, gameId); err != nil {
				return fmt.Errorf("unable to add game to favorites: %v", err)
			}

			hasPost, err := db.HasPostByUserAndGame(r.Context(), *userInfo.UserID, gameId)
			if err != nil {
				return fmt.Errorf("unable to check if user has post: %v", err)
			}
			if !hasPost {
				// Also add an empty gamepost
				gamePost := &persistence.GamePost{
					GameId: gameId,
					UserId: *userInfo.UserID,
				}
				err := db.CreateGamePost(r.Context(), gamePost)
				if err != nil {
					return fmt.Errorf("unable to create gamepost: %v", err)
				}
				fmt.Println("created gamepost")
			}

		} else {
			// Remove game from favorites if the favorite flag is false
			if err := db.RemoveGameFromUserFavorites(r.Context(), *userInfo.UserID, api.DecodeGameId(gameRef.GameId)); err != nil {
				return fmt.Errorf("unable to remove game from favorites: %v", err)
			}
		}
	}

	// Set response headers
	w.Header().Set("Content-Type", "application/json")

	// Return the updated favorite games
	return json.NewEncoder(w).Encode(gameRefs)
}
