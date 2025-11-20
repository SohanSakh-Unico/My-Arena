package main

import (
	"context"
	"encoding/csv"
	"flag"
	"fmt"
	"net/http"
	"os"
	"slices"
	"strings"
	"sync"

	"github.com/rs/zerolog/log"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/api"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/api/impl"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/auth"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/google"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/graphql"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/sportsapi"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/sportsapi/nba"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/util"
	"github.com/aws/aws-lambda-go/events"
	"github.com/aws/aws-lambda-go/lambda"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/secretsmanager"
	"github.com/awslabs/aws-lambda-go-api-proxy/httpadapter"
)

type loggingMiddleware struct {
	next http.Handler
}

func (l loggingMiddleware) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	user := auth.GetAuthenticatedUser(request.Context())
	userId := "N/A"
	if user != nil {
		userId = *user.UserID
	}
	log.Ctx(request.Context()).Info().
		Str("method", request.Method).
		Str("path", request.URL.Path).
		Str("remote_addr", request.RemoteAddr).
		Str("user_id", userId).
		Msg("Incoming request")
	l.next.ServeHTTP(writer, request)
}

type authMiddleware struct {
	next http.Handler
}

func (a authMiddleware) ServeHTTP(writer http.ResponseWriter, request *http.Request) {
	request = auth.Authenticated(request)
	a.next.ServeHTTP(writer, request)
}

// Handler is our lambda handler invoked by the `lambda.Start` function call
func Handler(ctx context.Context, req events.APIGatewayProxyRequest) (events.APIGatewayProxyResponse, error) {
	// Create a new HTTP handler that will handle the API requests
	mux := http.NewServeMux()

	si := impl.NewServer()

	handler := api.HandlerWithOptions(si, api.StdHTTPServerOptions{
		BaseRouter: mux,
		Middlewares: []api.MiddlewareFunc{
			func(handler http.Handler) http.Handler {
				return authMiddleware{
					next: handler,
				}
			}, /*
				func(handler http.Handler) http.Handler {
					return loggingMiddleware{
						next: handler,
					}
				},*/
		},
	})

	handler = loggingMiddleware{
		next: handler,
	}

	handler = authMiddleware{
		next: handler,
	}

	logger := log.With().Str("request_id", req.RequestContext.RequestID).Logger()
	ctx = logger.WithContext(ctx)

	// Register the GraphQL handler for /graphql routes
	mux.HandleFunc("POST /graphql", graphql.GraphQLHandler)

	// Register the GraphQL playground handler for /playground routes
	mux.HandleFunc("GET /playground", graphql.PlaygroundHandler)
	mux.HandleFunc("HEAD /playground", graphql.PlaygroundHandler)
	mux.HandleFunc("POST /playground", graphql.PlaygroundHandler)
	mux.HandleFunc("PUT /playground", graphql.PlaygroundHandler)
	mux.HandleFunc("OPTIONS /playground", graphql.PlaygroundHandler)
	mux.HandleFunc("PATCH /playground", graphql.PlaygroundHandler)

	// Create an adapter for the HTTP handler
	adapter := httpadapter.New(handler)

	// Process the API Gateway proxy request
	return adapter.ProxyWithContext(ctx, req)
}

func getAdapterFor(leagueId string) (sportsapi.ApiAdapter, error) {
	adapters, err := allAdapters()
	if err != nil {
		return nil, err
	}

	for _, adapter := range adapters {
		if adapter.CanHandle(leagueId) {
			return adapter, nil
		}
	}

	return nil, fmt.Errorf("can't find an adapter that handles %s", leagueId)
}

// importLeagues imports leagues from a CSV file

// importGames imports games from the sports API for a specific league and season
// It syncs the database with the API by updating existing games, adding new ones, and deleting obsolete ones
func importGames(leagueID *string, seasonName *string, shouldDelete bool) error {
	// iterate over all leagues and seasons
	if shouldDelete {
		log.Warn().Msg("Deleting obsolete games is ENABLED")
	} else {
		log.Info().Msg("Deleting obsolete games is DISABLED")
	}
	// Store games in database
	db, err := persistence.NewDatabaseFromContext(context.Background())
	if err != nil {
		return fmt.Errorf("database connection not initialized")
	}

	leagues, err := db.ListLeagues(context.Background(), false, "")
	if err != nil {
		return err
	}
	for _, league := range leagues {
		if *leagueID != "" && league.ID != *leagueID {
			continue
		}

		// Import only the league that we are interested in
		if t, ok := util.AllowedLeagues[league.ID]; !ok || !t {
			continue
		}

		log.Info().Msgf("Importing games for league %s", league.ID)
		// Get the adapter based on the league id
		adapter, err := getAdapterFor(league.ID)
		if err != nil {
			log.Warn().Err(err).Msgf("Don't know how to handle this league %s", league.ID)
			continue
		}

		seasons, err := db.GetLeagueSeasons(context.Background(), league.ID)
		if err != nil {
			return err
		}

		var wg sync.WaitGroup
		errChan := make(chan error, len(seasons))

		for _, season := range seasons {
			if *seasonName != "" && *seasonName != season.Name {
				continue
			}

			wg.Add(1)
			go func(db *persistence.Database, adapter sportsapi.ApiAdapter, league persistence.League, season persistence.LeagueSeason) {
				defer wg.Done()
				if err := importGamesForLeagueSeason(db, adapter, league, season, shouldDelete); err != nil {
					errChan <- fmt.Errorf("error importing games for league %s season %s: %v", league.ID, season.Name, err)
				}
			}(db, adapter, league, season)

		}
		// Wait for all goroutines to complete
		wg.Wait()
		close(errChan)

		// Check for any errors
		for err := range errChan {
			if err != nil {
				return err
			}
		}
	}

	log.Info().Msg("Updating team stats")
	err = db.UpdateTeamStats(context.Background())
	if err != nil {
		return fmt.Errorf("error updating team stats: %v", err)
	}
	log.Info().Msg("Updating team stats completed")

	return nil
}

func importGamesForLeagueSeason(db *persistence.Database, adapter sportsapi.ApiAdapter, league persistence.League, season persistence.LeagueSeason, shouldDelete bool) error {
	log.Printf("Importing games for league %s, season %s (%s)", league.Name, season.Name, season.ID)

	// Fetch games from the sports API
	apiGames, err := adapter.GetGames(context.Background(), &league, &season)
	if err != nil {
		return fmt.Errorf("error fetching games: %v", err)
	}

	// Fetch all existing games for this league season using pagination
	var existingGames []persistence.Game
	pagination := &persistence.PaginationParams{
		Limit: 100,
	}

	for {
		existingGamesResult, err := db.GetGamesByLeagueSeason(context.Background(), league.ID, season.ID, nil, nil, nil, pagination)
		if err != nil {
			return fmt.Errorf("error fetching existing games: %v", err)
		}

		existingGames = append(existingGames, existingGamesResult.Items...)

		if len(existingGamesResult.NextToken) == 0 {
			break
		}

		pagination.NextToken = existingGamesResult.NextToken
	}

	// Create a map of existing games by ID for efficient lookup
	existingGamesMap := make(map[string]*persistence.Game)
	for i := range existingGames {
		existingGamesMap[existingGames[i].ID] = &existingGames[i]
	}

	// Create a map of API games by ID for tracking which games to delete
	apiGamesMap := make(map[string]bool)

	// Track statistics for logging
	var created, updated, unchanged, failed int

	log.Printf("Syncing %d games from API with %d existing games in database for league ID %s and season %s\n",
		len(apiGames), len(existingGames), league.ID, season.Name)

	// Process each game from the API
	for _, game := range apiGames {
		apiGamesMap[game.ID] = true

		// Check if the game already exists
		existingGame, exists := existingGamesMap[game.ID]
		if exists {
			// Check if the game needs to be updated
			if needsUpdate(existingGame, game) {
				// Update the game
				err = db.UpdateGame(context.Background(), game)
				if err != nil {
					log.Printf("Error updating game %s: %v\n", game.ID, err)
					failed++
					continue
				}
				updated++
				log.Printf("Updated game: %s\n", game.ID)
			} else {
				unchanged++
			}
		} else {
			// Create a new game
			err = db.CreateGame(context.Background(), game)
			if err != nil {
				log.Printf("Error creating game %s: %v\n", game.ID, err)
				failed++
				continue
			}
			created++
			log.Printf("Created game: %s\n", game.ID)
		}
	}

	// Delete games that exist in the database but not in the API

	var deleted, deleteFailures int
	for id := range existingGamesMap {
		if !apiGamesMap[id] {
			if shouldDelete {
				err = db.DeleteGame(context.Background(), league.ID, season.ID, id)
				if err != nil {
					log.Printf("Error deleting game %s: %v\n", id, err)
					deleteFailures++
					continue
				}
				log.Printf("Deleted obsolete game: %s\n", id)
			} else {
				log.Printf("Skipping delete of game %s\n", id)
			}
			deleted++

		}
	}

	log.Printf("Sync completed: %d created, %d updated, %d unchanged, %d deleted, %d failed, %d delete failures\n",
		created, updated, unchanged, deleted, failed, deleteFailures)
	return nil
}

func toGameStatus(status sportsapi.Status) persistence.GameStatus {
	res := persistence.GameStatusInProgress
	switch status.Code {
	case sportsapi.Postponed:
		res = persistence.GameStatusPostponed
		break
	case sportsapi.Cancelled:
		res = persistence.GameStatusCanceled
		break
	case sportsapi.NotStarted:
		res = persistence.GameStatusScheduled
		break
	case sportsapi.AfterOT, sportsapi.FullTime, sportsapi.Suspended:
		res = persistence.GameStatusCompleted
		break

	}
	return res
}

// needsUpdate checks if a game needs to be updated by comparing it with the API data
func needsUpdate(existingGame *persistence.Game, apiGame *persistence.Game) bool {
	// Compare relevant fields to determine if an update is needed
	return existingGame.HomeScore != apiGame.HomeScore ||
		existingGame.AwayScore != apiGame.AwayScore ||
		existingGame.Status != apiGame.Status

	/*
		return existingGame.Date != apiGame.Date ||
			existingGame.HomeTeamID != apiGame.HomeTeamID ||
			existingGame.AwayTeamID != apiGame.AwayTeamID ||
			existingGame.Location != apiGame.Location ||
			existingGame.HomeScore != apiGame.HomeScore ||
			existingGame.AwayScore != apiGame.AwayScore ||
			existingGame.Status != apiGame.Status

	*/
}
func importLeaguesFromAllAdapters(countryId int, deleteExisting bool, skipUpdate bool) error {
	overrideHelper, err := google.NewOverridesHelper()
	if err != nil {
		return err
	}
	log.Printf("Overrides loaded : %d\n", overrideHelper.Rows())

	adapters, err := allAdapters()
	if err != nil {
		return err
	}
	for i, adapter := range adapters {
		log.Printf("Processing leages from adapter #%d %s", i, adapter.ToString())
		err := importLeagues(adapter, countryId, deleteExisting, skipUpdate, overrideHelper)
		if err != nil {
			return err
		}
	}
	return nil
}

func allAdapters() ([]sportsapi.ApiAdapter, error) {
	var mapp []sportsapi.ApiAdapter

	factories := []func() (sportsapi.ApiAdapter, error){
		sportsapi.NewBaseballAdapter,
		nba.NewNBAAdapter,
		sportsapi.NewNflAdapter,
		sportsapi.NewBasketballAdapter,
	}

	for _, factory := range factories {
		a, e := factory()
		if e != nil {
			return nil, e
		}
		mapp = append(mapp, a)
	}

	return mapp, nil
}

func importLeagues(adapter sportsapi.ApiAdapter, countryId int, deleteExisting bool, skipUpdate bool, helper *google.OverridesHelper) error {
	leagueOverrides, err := helper.GetLeaguesOverride()
	if err != nil {
		return err
	}
	// Store leagues in database
	db, err := persistence.NewDatabaseFromContext(context.Background())
	if err != nil {
		return fmt.Errorf("database connection not initialized")
	}

	// We'll handle deletion of entities that are no longer returned by the adapter at the end
	// if deleteExisting is true

	leaguesAndSeasons, err := adapter.GetLeaguesAndSeasons(context.Background(), fmt.Sprintf("%d", countryId))
	if err != nil {
		return fmt.Errorf("error getting leagues and seasons: %v", err)
	}
	log.Printf("Importing %d leagues\n", len(leaguesAndSeasons))

	// Track statistics for logging
	var leaguesCreated, leaguesUpdated, seasonsCreated, seasonsUpdated, teamsCreated, teamsUpdated int
	var leaguesDeleted, seasonsDeleted, teamsDeleted int

	// Create maps to track which entities are returned by the adapter
	apiLeaguesMap := make(map[string]bool)
	apiSeasonsMap := make(map[string]bool) // key: leagueID#seasonName
	apiTeamsMap := make(map[string]bool)

	// Fetch all existing leagues at once and create a map for efficient lookup
	existingLeaguesAll, err := db.ListLeagues(context.Background(), false, "")
	if err != nil {
		return fmt.Errorf("error fetching existing leagues: %v", err)
	}
	existingLeaguesMap := make(map[string]*persistence.League)
	for i := range existingLeaguesAll {
		existingLeaguesMap[existingLeaguesAll[i].ID] = &existingLeaguesAll[i]
	}
	log.Printf("Fetched %d existing leagues\n", len(existingLeaguesMap))

	// Collect all team IDs that we'll need to process
	var allTeamIDs []string
	allTeams := make(map[string]*persistence.Team)

	// Track which teams belong to which league and season
	type leagueSeasonKey struct {
		leagueID string
		seasonID string
	}
	teamsByLeagueSeason := make(map[leagueSeasonKey][]*persistence.Team)

	// First pass: process leagues and seasons, and collect team IDs
	for _, l := range leaguesAndSeasons {
		lg := l.League
		log.Printf("Processing league: %s (ID: %s)\n", lg.Name, lg.ID)

		applyOverides(lg, leagueOverrides)

		// Mark this league as returned by the adapter
		apiLeaguesMap[lg.ID] = true

		// Check if league already exists using the map
		old, exists := existingLeaguesMap[lg.ID]
		if exists {

			needsUpdate := !skipUpdate && leagueNeedsUpdate(old, lg)

			if !needsUpdate {
				log.Printf("Skipping update of existing league: %s\n", lg.Name)

			} else {
				// Update existing league
				log.Printf("Updating existing league: %s\n", lg.Name)
				err = db.UpdateLeague(context.Background(), lg)
				if err != nil {
					return fmt.Errorf("error updating league: %v", err)
				}

				leaguesUpdated++
			}
		} else {
			// Create new league
			log.Printf("Creating new league: %s\n", lg.Name)
			err = db.CreateLeague(context.Background(), lg)
			if err != nil {
				return fmt.Errorf("error creating league: %v", err)
			}
			leaguesCreated++
		}

		// Get existing seasons for this league
		existingSeasons, err := db.GetLeagueSeasons(context.Background(), lg.ID)
		if err != nil {
			return fmt.Errorf("error getting existing seasons: %v", err)
		}

		// Create a map of existing seasons by name for efficient lookup
		existingSeasonsMap := make(map[string]*persistence.LeagueSeason)
		for i := range existingSeasons {
			// BEWARE : here we want to store the pointer to the array version
			// if we put the range iterator here instead we get the pointer to a copy
			// and changing it will not update the existingSeasons too
			existingSeasonsMap[existingSeasons[i].Name] = &existingSeasons[i]
		}

		// Process all seasons for this league
		for _, s := range l.Seasons {
			log.Printf("Processing season: %s\n", s.Name)

			// Make sure LeagueID is set correctly
			s.LeagueID = lg.ID

			// Mark this season as returned by the adapter
			seasonKey := fmt.Sprintf("%s#%s", lg.ID, s.Name)
			apiSeasonsMap[seasonKey] = true

			// Check if season already exists by name
			existingSeason, exists := existingSeasonsMap[s.Name]
			if exists {
				s.ID = existingSeason.ID
				sNeedsUpdate := !skipUpdate && seasonNeedUpdate(existingSeason, s)
				if !sNeedsUpdate {
					log.Printf("Skipping update of existing season: %s (ID: %s)\n", s.Name, s.ID)
				} else {
					// Update existing season with new data but keep the same ID
					log.Printf("Updating existing season: %s (ID: %s)\n", s.Name, s.ID)
					err = db.UpdateLeagueSeason(context.Background(), s)
					if err != nil {
						return fmt.Errorf("error updating season: %v", err)
					}
					seasonsUpdated++
				}
			} else {
				// Create new season
				log.Printf("Creating new season: %s\n", s.Name)
				err = db.CreateLeagueSeason(context.Background(), s)
				if err != nil {
					return fmt.Errorf("error creating season: %v", err)
				}
				seasonsCreated++
			}

			// Get teams for this league and season
			teams, err := adapter.GetLeagueSeasonTeam(context.Background(), lg, s)
			if err != nil {
				log.Printf("Error getting teams for league %s and season %s: %v\n", lg.Name, s.Name, err)
				continue
			}

			// Collect team IDs and store teams for later processing
			key := leagueSeasonKey{leagueID: lg.ID, seasonID: s.ID}
			for _, t := range teams {
				helper.ApplyTeamOverrides(t)
				if !slices.Contains(allTeamIDs, t.ID) {
					log.Printf("Found team ID: %s\n", t.ID)
					allTeamIDs = append(allTeamIDs, t.ID)
				}

				allTeams[t.ID] = t

				// Mark this team as returned by the adapter
				apiTeamsMap[t.ID] = true

				// Store which teams belong to this league and season
				teamsByLeagueSeason[key] = append(teamsByLeagueSeason[key], t)
			}
		}
	}

	// Fetch all existing teams at once using BulkGetTeamByID
	existingTeamsMap, err := db.BulkGetTeamByID(context.Background(), allTeamIDs)
	if err != nil {
		return fmt.Errorf("error fetching existing teams: %v", err)
	}
	log.Printf("Fetched %d existing teams\n", len(existingTeamsMap))

	// Second pass: process teams using the bulk-fetched data and the teams we've already collected
	for _, l := range leaguesAndSeasons {
		lg := l.League

		for _, s := range l.Seasons {

			// Get teams for this league and season from our collected map
			key := leagueSeasonKey{leagueID: lg.ID, seasonID: s.ID}
			teamsForLeagueSeason := teamsByLeagueSeason[key]

			teamsInSeason, err := db.GetTeamsByLeagueSeasonID(context.Background(), lg.ID, s.ID, false, "")
			if err != nil {
				return fmt.Errorf("error getting teams for league %s and season %s: %v\n", lg.Name, s.Name, err)
			}
			teamsInSeasonMap := make(map[string]*persistence.Team)
			for i := range teamsInSeason {
				teamsInSeasonMap[teamsInSeason[i].ID] = &teamsInSeason[i]
			}

			// Process teams for this league and season
			for _, t := range teamsForLeagueSeason {
				log.Printf("Processing team: %s (ID: %s)\n", t.Name, t.ID)

				// Check if team already exists using the map
				existingTeam, exists := existingTeamsMap[t.ID]
				if exists {
					tNeedsUpdate := !skipUpdate && teamNeedsUpdate(existingTeam, t)
					if !tNeedsUpdate {
						log.Printf("Skipping update of existing team: %s\n", t.Name)
					} else {
						// Update existing team
						// Preserve colors if they exist and the new team doesn't have colors
						if len(existingTeam.Colors) > 0 && (t.Colors == nil || len(t.Colors) == 0) {
							t.Colors = existingTeam.Colors
						}

						// Preserve Code
						if existingTeam.Code != nil && t.Code == nil {
							t.Code = existingTeam.Code
						}

						log.Printf("Updating existing team: %s\n", t.Name)
						err = db.UpdateTeam(context.Background(), t)
						if err != nil {
							return fmt.Errorf("error updating team: %v", err)
						}
						teamsUpdated++
					}
				} else {
					// Create new team
					log.Printf("Creating new team: %s\n", t.Name)
					err = db.CreateTeam(context.Background(), t)
					if err != nil {
						return fmt.Errorf("error creating team: %v", err)
					}
					// Update Existing team map so that we don't create it anymore
					existingTeamsMap[t.ID] = t
					teamsCreated++
				}

				// Add team to league season (this is idempotent, so we can call it regardless)
				// but for perf reasons let's do it only if the team wasn't previously existing
				// in the season
				_, ok := teamsInSeasonMap[t.ID]
				excluded := helper.IsExcluded(t.ID)
				if excluded && ok {
					err = db.RemoveTeamFromLeagueSeason(context.Background(), t.ID, lg.ID, s.ID)
					if err != nil {
						return fmt.Errorf("error removing team from league season: %v", err)
					}
					log.Printf("Removing team %s from season %s\n", t.Name, s.Name)
				} else if !ok && !excluded {
					log.Printf("Adding team %s to season %s\n", t.Name, s.Name)
					err = db.AddTeamToLeagueSeason(context.Background(), t.ID, lg.ID, s.ID)
					if err != nil {
						return fmt.Errorf("error adding team to league season: %v", err)
					}
				} else {
					log.Printf("Team %s already exists in season %s\n", t.Name, s.Name)
				}
			}
		}
	}

	// If deleteExisting is true, delete entities that are no longer returned by the adapter
	if deleteExisting {
		log.Printf("Deleting entities that are no longer returned by the adapter\n")

		// Delete teams that are no longer returned by the adapter
		for teamID := range existingTeamsMap {
			if !apiTeamsMap[teamID] {
				log.Printf("Deleting team: %s\n", teamID)
				err = db.DeleteTeam(context.Background(), teamID)
				if err != nil {
					log.Printf("Error deleting team %s: %v\n", teamID, err)
					continue
				}
				teamsDeleted++
			}
		}

		// Delete seasons that are no longer returned by the adapter
		for _, league := range existingLeaguesAll {
			existingSeasons, err := db.GetLeagueSeasons(context.Background(), league.ID)
			if err != nil {
				log.Printf("Error getting seasons for league %s: %v\n", league.ID, err)
				continue
			}

			for _, season := range existingSeasons {
				seasonKey := fmt.Sprintf("%s#%s", league.ID, season.Name)
				if !apiSeasonsMap[seasonKey] {
					log.Printf("Deleting season: %s (ID: %s)\n", season.Name, season.ID)
					err = db.DeleteLeagueSeason(context.Background(), league.ID, season.ID)
					if err != nil {
						log.Printf("Error deleting season %s: %v\n", season.ID, err)
						continue
					}
					seasonsDeleted++
				}
			}
		}

		// Delete leagues that are no longer returned by the adapter
		for leagueID := range existingLeaguesMap {
			if !apiLeaguesMap[leagueID] {
				log.Printf("Deleting league: %s\n", leagueID)
				err = db.DeleteLeague(context.Background(), leagueID)
				if err != nil {
					log.Printf("Error deleting league %s: %v\n", leagueID, err)
					continue
				}
				leaguesDeleted++
			}
		}
	}

	log.Printf("Import completed: %d leagues created, %d leagues updated, %d leagues deleted, %d seasons created, %d seasons updated, %d seasons deleted, %d teams created, %d teams updated, %d teams deleted\n",
		leaguesCreated, leaguesUpdated, leaguesDeleted, seasonsCreated, seasonsUpdated, seasonsDeleted, teamsCreated, teamsUpdated, teamsDeleted)

	return nil
}

func teamNeedsUpdate(existing *persistence.Team, update *persistence.Team) bool {
	return existing.Logo != update.Logo ||
		len(existing.Colors) == 0 && len(update.Colors) > 0 ||
		len(existing.Colors) > 0 && len(update.Colors) > 0 && !slices.Equal(existing.Colors, update.Colors) ||
		update.Code != nil && (existing.Code == nil || *update.Code != *existing.Code)
}

func seasonNeedUpdate(season *persistence.LeagueSeason, s *persistence.LeagueSeason) bool {
	return season.StartDate != s.StartDate || s.EndDate != season.EndDate
}

func leagueNeedsUpdate(exists *persistence.League, lg *persistence.League) bool {
	return exists.Name != lg.Name || exists.Logo != lg.Logo
}

func applyOverides(lg *persistence.League, overrides map[string]*persistence.League) {
	o, ok := overrides[lg.ID]
	if !ok {
		return
	}
	log.Printf("applying overrides %v", o)
	lg.Name = o.Name
	lg.Logo = o.Logo
}

// importTeamColors imports team colors from a CSV file
// The CSV file should have columns for TEAMID and COLOR (case-insensitive)
// Additional columns are ignored
// Example: TEAMID, COLOR, NOTES
//
//	sportsapi-123, #ffeeee, Some notes
func importTeamColors(csvFilePath string) error {
	// Open the CSV file
	file, err := os.Open(csvFilePath)
	if err != nil {
		return fmt.Errorf("error opening CSV file: %v", err)
	}
	defer file.Close()

	// Create a new CSV reader
	reader := csv.NewReader(file)
	reader.TrimLeadingSpace = true

	// Read all records from the CSV file
	records, err := reader.ReadAll()
	if err != nil {
		return fmt.Errorf("error reading CSV file: %v", err)
	}

	// Connect to the database
	db, err := persistence.NewDatabaseFromContext(context.Background())
	if err != nil {
		return fmt.Errorf("database connection not initialized")
	}

	// Track statistics for logging
	var updated, failed int

	// Check if we have at least one row (header)
	if len(records) == 0 {
		return fmt.Errorf("CSV file is empty")
	}

	// Find the column indices for TEAMID and COLOR
	header := records[0]
	var teamIDIndex, colorIndex int = -1, -1

	for i, column := range header {
		columnName := strings.TrimSpace(strings.ToUpper(column))
		if columnName == "TEAMID" {
			teamIDIndex = i
		} else if columnName == "COLOR" {
			colorIndex = i
		}
	}

	// Check if we found both required columns
	if teamIDIndex == -1 {
		return fmt.Errorf("CSV file is missing the TEAMID column")
	}
	if colorIndex == -1 {
		return fmt.Errorf("CSV file is missing the COLOR column")
	}

	// Process each record in the CSV file (skip header)
	for i, record := range records {
		// Skip header row
		if i == 0 {
			continue
		}

		// Ensure the record has enough columns
		if len(record) <= teamIDIndex || len(record) <= colorIndex {
			log.Printf("Skipping row %d: insufficient columns", i+1)
			failed++
			continue
		}

		teamID := strings.TrimSpace(record[teamIDIndex])
		color := strings.TrimSpace(record[colorIndex])

		// Get the team from the database
		team, err := db.GetTeamByID(context.Background(), teamID)
		if err != nil {
			log.Printf("Error getting team %s: %v", teamID, err)
			failed++
			continue
		}

		if team == nil {
			log.Printf("Team not found: %s", teamID)
			failed++
			continue
		}

		// Update the team's colors
		team.Colors = []string{color}

		// Save the updated team to the database
		err = db.UpdateTeam(context.Background(), team)
		if err != nil {
			log.Printf("Error updating team %s: %v", teamID, err)
			failed++
			continue
		}

		updated++
		log.Printf("Updated team %s with color %s", teamID, color)
	}

	log.Printf("Import completed: %d teams updated, %d failed", updated, failed)
	return nil
}

type SecretArnEnv string

const (
	SecretsArnEnvAPIClientSecretArn   SecretArnEnv = "api_client_secret_arn"
	SecretsArnEnvAPIRefreshTokenArn   SecretArnEnv = "api_refresh_token_arn"
	SecretsArnEnvSheetsAPIKeyArn      SecretArnEnv = "sheets_api_key_arn"
	SecretsArnEnvSportsAPIKeyArn      SecretArnEnv = "sports_api_key_arn"
	SecretsArnEnvGoogleAPIClientIDArn SecretArnEnv = "google_api_client_id_arn"
)

var SecretsArnEnvs = []SecretArnEnv{
	SecretsArnEnvAPIClientSecretArn,
	SecretsArnEnvAPIRefreshTokenArn,
	SecretsArnEnvSheetsAPIKeyArn,
	SecretsArnEnvSportsAPIKeyArn,
	SecretsArnEnvGoogleAPIClientIDArn,
}

func LoadSecretsFromEnv(ctx context.Context) (map[SecretArnEnv]string, error) {

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("unable to load SDK config: %v", err)
	}
	svc := secretsmanager.NewFromConfig(cfg)

	res := make(map[SecretArnEnv]string)
	for _, env := range SecretsArnEnvs {
		arn := os.Getenv(string(env))
		if arn == "" {
			continue
		}

		output, err := svc.GetSecretValue(ctx, &secretsmanager.GetSecretValueInput{
			SecretId: aws.String(arn),
		})
		if err != nil {
			return nil, fmt.Errorf("failed to get secret value for %s: %v", env, err)
		}

		res[env] = *output.SecretString
	}
	return res, nil
}

func main() {
	// Define command-line flags
	importFlag := flag.Bool("import", false, "Import data from sports API")
	leaguesFlag := flag.Bool("leagues", false, "Import leagues")
	gamesFlag := flag.Bool("games", false, "Import games from sports API")
	teamColorsFlag := flag.Bool("team-colors", false, "Import team colors from CSV")
	deleteExistingFlag := flag.Bool("delete-existing", false, "Delete entities that are no longer returned by the adapter (default: false, keep all entities)")
	skipUpdateFlag := flag.Bool("skip-update", false, "Do not update existing entities (default: false, update existing entities)")
	csvFilePath := flag.String("csv", "", "Path to CSV file for team colors import")
	countryId := flag.Int("country_id", 0, "Country ID")
	leagueId := flag.String("league_id", "", "League ID")
	seasonName := flag.String("season", "", "Season name")

	// Parse command-line flags
	flag.Parse()

	// Check if import leagues flag is set
	if *importFlag && *leaguesFlag && countryId != nil {
		log.Printf("Importing leagues from api-sports")
		if *deleteExistingFlag {
			log.Printf("Warning: Delete existing flag is set. Entities that are no longer returned by the adapter will be deleted.")
		} else {
			log.Printf("Running in idempotent mode. All existing entities will be kept, even if they are no longer returned by the adapter.")
		}
		err := importLeaguesFromAllAdapters(*countryId, *deleteExistingFlag, *skipUpdateFlag)
		if err != nil {
			log.Fatal().Err(err).Msg("Error importing leagues")
		}
		log.Printf("Import completed")
		os.Exit(0)
		return
	}

	// Check if import games flag is set
	if *importFlag && *gamesFlag {
		log.Printf("Importing games from api-sports for league ID %s and season %s", *leagueId, *seasonName)
		err := importGames(leagueId, seasonName, *deleteExistingFlag)
		if err != nil {
			log.Fatal().Err(err).Msg("Error importing games")
		}
		log.Printf("Import completed")
		os.Exit(0)
		return
	}

	// Check if import team colors flag is set
	if *importFlag && *teamColorsFlag && *csvFilePath != "" {
		log.Printf("Importing team colors from CSV file: %s", *csvFilePath)
		err := importTeamColors(*csvFilePath)
		if err != nil {
			log.Fatal().Err(err).Msg("Error importing team colors")
		}
		log.Printf("Import completed")
		return
	}

	// If no import flags, start the Lambda function
	log.Printf("REST API proxy lambda starting")
	lambda.Start(Handler)
}
