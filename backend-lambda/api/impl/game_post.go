package impl

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/api"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/auth"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/user_store"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/util"
	"github.com/aws/smithy-go/ptr"
	"github.com/google/uuid"
)

// RegisterGamePostHandlers registers all handlers for the game post paths
// handleCreateGamePost handles the create game post endpoint
func handleCreateGamePost(w http.ResponseWriter, r *http.Request, gameID string) error {
	// Get the game ID from the path parameters
	gameID = api.DecodeGameId(gameID)

	// Get the current user
	userInfo, err := auth.GetUserInfo(r)
	if err != nil {
		return fmt.Errorf("unable to get user info: %v", err)
	}
	if userInfo.UserID == nil {
		return fmt.Errorf("user ID is required")
	}
	userID := *userInfo.UserID

	// Parse the request body
	var requestBody api.GamePost
	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		return fmt.Errorf("invalid request body: %v", err)
	}

	// Convert the request DTO to a persistence entity
	gamePost := api.ToGamePost(&requestBody)

	// Set the user ID and game ID
	gamePost.UserId = userID
	gamePost.GameId = gameID

	// Create a new database instance
	db, err := persistence.NewDatabaseFromContext(r.Context())
	if err != nil {
		return fmt.Errorf("unable to create database client: %v", err)
	}

	// Create the game post
	if err := db.CreateGamePost(r.Context(), gamePost); err != nil {
		return fmt.Errorf("unable to create game post: %v", err)
	}

	// Prepare the response
	response, err := prepareGamePostResponse(r.Context(), db, gamePost)
	if err != nil {
		return fmt.Errorf("unable to prepare response: %v", err)
	}

	// Return the response
	w.Header().Set("Content-Type", "application/json")
	return json.NewEncoder(w).Encode(response)
}

// handleGetGamePost handles the get game post endpoint
func handleGetGamePost(w http.ResponseWriter, r *http.Request, gameID string) error {
	// Get the game ID from the path parameters
	gameID = api.DecodeGameId(gameID)

	// Get the current user
	userInfo, err := auth.GetUserInfo(r)
	if err != nil {
		return fmt.Errorf("unable to get user info: %v", err)
	}
	if userInfo.UserID == nil {
		return fmt.Errorf("user ID is required")
	}
	userID := *userInfo.UserID

	// Create a new database instance
	db, err := persistence.NewDatabaseFromContext(r.Context())
	if err != nil {
		return fmt.Errorf("unable to create database client: %v", err)
	}

	// Get the game post
	gamePost, err := db.GetGamePostByUserAndGame(r.Context(), userID, gameID)
	if err != nil {
		return fmt.Errorf("unable to get game post: %v", err)
	}
	if gamePost == nil {
		return fmt.Errorf("game post not found")
	}

	// Prepare the response
	response, err := prepareGamePostResponse(r.Context(), db, gamePost)
	if err != nil {
		return fmt.Errorf("unable to prepare response: %v", err)
	}

	// Return the response
	w.Header().Set("Content-Type", "application/json")
	return json.NewEncoder(w).Encode(response)
}

// handleUpdateGamePost handles the update game post endpoint
func handleUpdateGamePost(w http.ResponseWriter, r *http.Request, gameID string) error {
	// Get the game ID from the path parameters
	gameID = api.DecodeGameId(gameID)

	// Get the current user
	userInfo, err := auth.GetUserInfo(r)
	if err != nil {
		return fmt.Errorf("unable to get user info: %v", err)
	}
	if userInfo.UserID == nil {
		return fmt.Errorf("user ID is required")
	}
	userID := *userInfo.UserID

	// Create a new database instance
	db, err := persistence.NewDatabaseFromContext(r.Context())
	if err != nil {
		return fmt.Errorf("unable to create database client: %v", err)
	}

	// Get the existing game post
	existingPost, err := db.GetGamePostByUserAndGame(r.Context(), userID, gameID)
	if err != nil {
		return fmt.Errorf("unable to get existing game post: %v", err)
	}
	if existingPost == nil {
		existingPost = &persistence.GamePost{
			Date: time.Now(),
		}
	}

	// Parse the request body
	var requestBody api.GamePost
	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		return fmt.Errorf("invalid request body: %v", err)
	}

	// Convert the request DTO to a persistence entity
	gamePost := api.ToGamePost(&requestBody)

	// if a location is passed, use only the id
	if gamePost.Location != nil {
		loc, err := db.GetUserPlaceByID(r.Context(), userID, gamePost.Location.ID)
		if err != nil {
			return fmt.Errorf("unable to get location: %v", err)
		}
		if loc != nil {
			gamePost.Location = loc
		}

	}

	// Update the game post with the necessary values
	gamePost.UserId = userID
	gamePost.GameId = gameID
	gamePost.Date = existingPost.Date // Preserve the original date

	// Update the game post
	if err := db.UpdateGamePost(r.Context(), gamePost); err != nil {
		return fmt.Errorf("unable to update game post: %v", err)
	}

	// Prepare the response
	response, err := prepareGamePostResponse(r.Context(), db, gamePost)
	if err != nil {
		return fmt.Errorf("unable to prepare response: %v", err)
	}

	// Return the response
	w.Header().Set("Content-Type", "application/json")
	return json.NewEncoder(w).Encode(response)
}

// prepareGamePostResponse prepares the response for a game post operation
func prepareGamePostResponse(ctx context.Context, db *persistence.Database, gamePost *persistence.GamePost) (*api.GamePost, error) {
	// Get the game details
	leagueID, seasonID, gameID, err := parseGameID(gamePost.GameId)
	if err != nil {
		return nil, fmt.Errorf("invalid game ID: %v", err)
	}

	game, err := db.GetGameByID(ctx, leagueID, seasonID, gameID)
	if err != nil {
		return nil, fmt.Errorf("unable to get game: %v", err)
	}
	if game == nil {
		return nil, fmt.Errorf("game not found")
	}

	// Get the league details
	league, err := db.GetLeagueByID(ctx, leagueID)
	if err != nil {
		return nil, fmt.Errorf("unable to get league: %v", err)
	}
	if league == nil {
		return nil, fmt.Errorf("league not found")
	}

	// Get the home team details
	homeTeam, err := db.GetTeamByID(ctx, game.HomeTeamID)
	if err != nil {
		return nil, fmt.Errorf("unable to get home team: %v", err)
	}
	if homeTeam == nil {
		return nil, fmt.Errorf("home team not found")
	}

	// Get the away team details
	awayTeam, err := db.GetTeamByID(ctx, game.AwayTeamID)
	if err != nil {
		return nil, fmt.Errorf("unable to get away team: %v", err)
	}
	if awayTeam == nil {
		return nil, fmt.Errorf("away team not found")
	}

	// Check if the game is a favorite for the user
	isFavorite, err := db.IsUserFavoriteGame(ctx, gamePost.UserId, gamePost.GameId)
	if err != nil {
		return nil, fmt.Errorf("unable to check if game is favorite: %v", err)
	}

	// Determine the winner
	var winner persistence.Winner
	if game.Status == "completed" {
		if game.HomeScore > game.AwayScore {
			winner = "home"
		} else if game.HomeScore < game.AwayScore {
			winner = "away"
		} else {
			winner = "tie"
		}
	}

	// Create the game with favorite
	gameWithFavorite := NewGameWithFavoriteAndPost(*game, *league, *homeTeam, *awayTeam, isFavorite, winner, ptr.Bool(true))

	// Get the friend details
	var friends []api.ContactInfo
	if len(gamePost.Friends) > 0 {
		friendDetails, err := user_store.FindUsersByUserIds(ctx, gamePost.Friends)
		if err != nil {
			return nil, fmt.Errorf("unable to get friend details: %v", err)
		}
		friends = api.ToContactInfos(friendDetails)
	}

	author, err := user_store.FindUsersByUserId(ctx, gamePost.UserId)
	if err != nil {
		return nil, fmt.Errorf("unable to get author details: %v", err)
	}

	// Get the picture details
	var pictures []api.PictureRef
	for _, pictureID := range gamePost.Pictures {
		// Get the metadata and download URL for the picture
		_, downloadURL, err := util.GetMetadataAndDownloadURL[map[string]interface{}](ctx, pictureID)
		if err != nil {
			return nil, fmt.Errorf("unable to get picture details: %v", err)
		}
		id, err := uuid.Parse(pictureID)
		if err != nil {
			return nil, fmt.Errorf("unable to parse picture ID: %v", err)
		}
		pictures = append(pictures, api.PictureRef{
			Id:  &id,
			Url: &downloadURL,
		})
	}

	// Create the response
	dt := gamePost.Date.Unix()

	aut := api.ToContactInfo(*author)

	response := &api.GamePost{
		Id:               fmt.Sprintf("%s#%s", gamePost.UserId, gamePost.GameId),
		Date:             &dt,
		Game:             &gameWithFavorite,
		Rating:           gamePost.Rating,
		Friends:          &friends,
		Note:             gamePost.Note,
		Location:         api.ToApiPlace(gamePost.Location),
		Pictures:         &pictures,
		NoteVisibility:   (*api.GamePostNoteVisibility)(gamePost.NoteVisibility),
		WinnerPrediction: (*api.Winner)(gamePost.UserPrediction),
		Author:           &aut,
	}

	return response, nil
}

// parseGameID parses a game ID into its components
func parseGameID(gameID string) (string, string, string, error) {
	parts := strings.Split(gameID, "#")
	if len(parts) != 3 {
		return "", "", "", fmt.Errorf("invalid game ID format: %s", gameID)
	}
	return parts[0], parts[1], parts[2], nil
}
