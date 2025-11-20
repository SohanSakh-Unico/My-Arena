package impl

import (
	"context"
	"encoding/json"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/api"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/graphql"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
	"net/http"
)

// handleGetLeagues handles the get leagues endpoint
func handleGetLeagues(w http.ResponseWriter, r *http.Request) error {

	var out struct {
		Leagues []*api.League `json:"leagues"`
	}
	// language=graphql
	err := graphql.RunGQLWithMap(r.Context(), `
{
  leagues {
		id
		name
		logo
		description
  }
}
`, nil, "", &out)
	if err != nil {
		return err
	}
	// Set the content type header
	w.Header().Set("Content-Type", "application/json")

	// Encode the leagues as JSON and send the response
	return json.NewEncoder(w).Encode(out.Leagues)

}

// handleGetLeagueTeams handles the get league teams endpoint
func handleGetLeagueTeams(w http.ResponseWriter, r *http.Request, leagueID string) error {
	// Create a new database instance
	db, err := persistence.NewDatabaseFromContext(context.Background())
	if err != nil {
		http.Error(w, "Failed to connect to database", http.StatusInternalServerError)
		return err
	}

	// Get all teams for the league from the database
	teams, err := db.GetTeamsByLeagueID(r.Context(), leagueID, true, "")
	if err != nil {
		http.Error(w, "Failed to retrieve teams", http.StatusInternalServerError)
		return err
	}

	favoriteTeamIDs, err := getFavouriteTeamIds(r, db)
	if err != nil {
		http.Error(w, "Failed to retrieve favorite teams", http.StatusInternalServerError)
		return err
	}

	// Create a slice of TeamWithFavorite to include the favourite field
	teamsWithFavorite := make([]api.Team, len(teams))
	for i, team := range teams {
		fav := favoriteTeamIDs[team.ID]
		teamsWithFavorite[i] = api.ToApiTeam(team, fav)
	}

	// Set the content type header
	w.Header().Set("Content-Type", "application/json")

	// Encode the teams as JSON and send the response
	return json.NewEncoder(w).Encode(teamsWithFavorite)
}

func getFavouriteTeamIds(r *http.Request, db *persistence.Database) (map[string]bool, error) {
	userID, err := getUserOrDie(r)
	if err != nil {
		return nil, err
	}
	// Get the user's favorite teams
	if favoriteTeams, err := db.GetUserFavoriteTeams(r.Context(), *userID.UserID); err != nil {
		// Log the error but continue without favorites
		return nil, err
	} else {
		// Create a map of favorite team IDs for quick lookup
		favoriteTeamIDs := make(map[string]bool)
		for _, team := range favoriteTeams {
			favoriteTeamIDs[team.ID] = true
		}
		return favoriteTeamIDs, nil
	}

}

// handleGetLeagueTeam handles the get league team endpoint
func handleGetLeagueTeam(w http.ResponseWriter, r *http.Request, leagueID string, teamID string) error {
	// Create a new database instance
	db, err := persistence.NewDatabaseFromContext(context.Background())
	if err != nil {
		http.Error(w, "Failed to connect to database", http.StatusInternalServerError)
		return err
	}

	// Get the team from the database
	team, err := db.GetTeamByID(r.Context(), teamID)
	if err != nil {
		http.Error(w, "Failed to retrieve team", http.StatusInternalServerError)
		return err
	}

	// If the team doesn't exist, return a 404
	if team == nil {
		http.Error(w, "Team not found", http.StatusNotFound)
		return nil
	}

	// Get the user ID from the request context
	user, err := getUserOrDie(r)
	if err != nil {
		return err
	}

	// Initialize the favourite field to false
	favourite := false

	// If we have a user ID, check if the team is a favorite
	fav, err := db.IsUserFavoriteTeam(r.Context(), *user.UserID, teamID)
	if err != nil {
		return err
	} else {
		favourite = fav
	}

	// Create a TeamWithFavorite to include the favourite field
	teamWithFavorite := api.ToApiTeam(*team, favourite)

	// Set the content type header
	w.Header().Set("Content-Type", "application/json")

	// Encode the team as JSON and send the response
	return json.NewEncoder(w).Encode(teamWithFavorite)
}
