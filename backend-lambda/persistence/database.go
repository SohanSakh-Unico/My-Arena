package persistence

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/util"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/rs/zerolog/log"
)

// mockDB is used for testing to inject a mock database
var mockDB *MockDatabase

// ProgressBar represents a simple progress bar for console output
type ProgressBar struct {
	total      int
	current    int
	width      int
	prefix     string
	suffix     string
	lastOutput string
}

// NewProgressBar creates a new progress bar
func NewProgressBar(total int, prefix string, suffix string) *ProgressBar {
	return &ProgressBar{
		total:   total,
		current: 0,
		width:   30,
		prefix:  prefix,
		suffix:  suffix,
	}
}

// Update increments the progress bar by the specified amount
func (p *ProgressBar) Update(increment int) {
	p.current += increment
	if p.current > p.total {
		p.current = p.total
	}
	p.render()
}

// render displays the progress bar
func (p *ProgressBar) render() {
	percent := float64(p.current) / float64(p.total)
	filled := int(percent * float64(p.width))
	if filled > p.width {
		filled = p.width
	}

	bar := "["
	for i := 0; i < p.width; i++ {
		if i < filled {
			bar += "="
		} else if i == filled {
			bar += ">"
		} else {
			bar += " "
		}
	}
	bar += "]"

	output := fmt.Sprintf("\r%s %s %3.0f%% %s", p.prefix, bar, percent*100, p.suffix)

	// Only print if the output has changed
	if output != p.lastOutput {
		log.Info().Msg(output)
		p.lastOutput = output
	}
}

// Complete marks the progress bar as complete
func (p *ProgressBar) Complete() {
	p.current = p.total
	p.render()
	fmt.Println() // Add a newline after completion
}

const (
	TableName              = "MyArenaTable"
	PKField                = "PK"
	SKField                = "SK"
	EntityType             = "EntityType"
	LeaguePrefix           = "LEAGUE#"
	TeamPrefix             = "TEAM#"
	UserPrefix             = "USER#"
	UserSettingsPrefix     = "USERSETTINGS#"
	UserFollowsPrefix      = "USERFOLLOWS#"
	GamePrefix             = "GAME#"
	UserFavoriteGamePrefix = "USERFAVGAME#"

	PK2Field = "PK2"
	SK2Field = "SK2"
)

// OnboardingStatus represents the status of a user's onboarding process
type OnboardingStatus string

const (
	OnboardingStatusInProgress OnboardingStatus = "IN_PROGRESS"
	OnboardingStatusCompleted  OnboardingStatus = "COMPLETED"
)

type League struct {
	ID          string   `dynamodbav:"ID" json:"id"`
	Name        string   `dynamodbav:"Name" json:"name"`
	Description string   `dynamodbav:"Description" json:"description"`
	Colors      []string `dynamodbav:"Colors" json:"colors"`
	Logo        string   `dynamodbav:"Logo" json:"logo"`
}

type LeagueSeason struct {
	ID        string    `dynamodbav:"ID" json:"id"`
	LeagueID  string    `dynamodbav:"LeagueID" json:"league_id"`
	Name      string    `dynamodbav:"Name" json:"name"`
	StartDate time.Time `dynamodbav:"StartDate" json:"start_date"`
	EndDate   time.Time `dynamodbav:"EndDate" json:"end_date"`
}

type Team struct {
	ID     string   `dynamodbav:"ID" json:"id"`
	Name   string   `dynamodbav:"Name" json:"name"`
	Colors []string `dynamodbav:"Colors" json:"colors"`
	Logo   string   `dynamodbav:"Logo" json:"logo"`
	Code   *string  `dynamodbav:"Code"`
}

type TeamLeagueSeason struct {
	TeamID         string `dynamodbav:"TeamID" json:"team_id"`
	LeagueSeasonID string `dynamodbav:"LeagueSeasonID" json:"league_season_id"`
	Wins           *int   `dynamodbav:"Wins" json:"wins"`
	Losses         *int   `dynamodbav:"Losses" json:"losses"`
	Ties           *int   `dynamodbav:"Ties" json:"ties"`
	PlayedGames    *int   `dynamodbav:"PlayedGames" json:"played_games"`
}

type UserFavoriteTeam struct {
	UserID string `dynamodbav:"UserID"`
	TeamID string `dynamodbav:"TeamID"`
}

type UserSettings struct {
	UserID           string           `dynamodbav:"UserID"`
	OnboardingStatus OnboardingStatus `dynamodbav:"OnboardingStatus"`
	ProfileImageId   string           `dynamodbav:"ProfileImageId"`
}

type UserFollows struct {
	FollowerID string `dynamodbav:"FollowerID"`
	FollowedID string `dynamodbav:"FollowedID"`
	StartDate  string `dynamodbav:"StartDate"`
}

type UserFavoriteGame struct {
	UserID string `dynamodbav:"UserID"`
	GameID string `dynamodbav:"GameID"`
}

type GameStatus string

const (
	// scheduled, in_progress, completed, postponed, canceled
	GameStatusScheduled  GameStatus = "scheduled"
	GameStatusInProgress GameStatus = "in_progress"
	GameStatusCompleted  GameStatus = "completed"
	GameStatusPostponed  GameStatus = "postponed"
	GameStatusCanceled   GameStatus = "canceled"
)

type Game struct {
	ID             string     `dynamodbav:"ID" json:"id"`
	LeagueSeasonID string     `dynamodbav:"LeagueSeasonID" json:"league_season_id"`
	Date           time.Time  `dynamodbav:"Date" json:"date"`
	HomeTeamID     string     `dynamodbav:"HomeTeamID" json:"home_team_id"`
	AwayTeamID     string     `dynamodbav:"AwayTeamID" json:"away_team_id"`
	Location       string     `dynamodbav:"Location" json:"location"`
	HomeScore      float32    `dynamodbav:"HomeScore" json:"home_score"`
	AwayScore      float32    `dynamodbav:"AwayScore" json:"away_score"`
	Status         GameStatus `dynamodbav:"Status" json:"status"`
}

// PaginationParams defines parameters for pagination
type PaginationParams struct {
	Limit     int                             `json:"limit,omitempty"`
	NextToken map[string]types.AttributeValue `json:"next_token,omitempty"`
}

// PaginatedResult is a generic structure for paginated results
type PaginatedResult[T any] struct {
	Items     []T                             `json:"items"`
	NextToken map[string]types.AttributeValue `json:"next_token,omitempty"`
}

type Database struct {
	client *dynamodb.Client
}

func NewDatabase(client *dynamodb.Client) *Database {
	return &Database{client: client}
}

// SetMockDatabase sets a mock database for testing
func SetMockDatabase(mock *MockDatabase) {
	mockDB = mock
}

// ClearMockDatabase clears the mock database
func ClearMockDatabase() {
	mockDB = nil
}

func NewDatabaseFromContext(ctx context.Context) (*Database, error) {
	// If a mock database is set, return a database with a nil client
	// The mock database will be used instead
	if mockDB != nil {
		return &Database{client: nil}, nil
	}

	// Load AWS config
	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("unable to load SDK config: %v", err)
	}

	return NewDatabase(dynamodb.NewFromConfig(cfg)), nil
}

func (db *Database) ListLeagues(ctx context.Context, sortByName bool, namePrefix string) ([]League, error) {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.ListLeagues(ctx, sortByName, namePrefix)
	}

	input := &dynamodb.QueryInput{
		TableName: aws.String(TableName),
	}

	// Use the EntityTypeNameIndex GSI for sorting by name
	if sortByName {
		input.IndexName = aws.String("EntityTypeNameIndex")
		input.KeyConditionExpression = aws.String("#et = :entityType")
		input.ExpressionAttributeNames = map[string]string{
			"#et": EntityType,
		}
		input.ExpressionAttributeValues = map[string]types.AttributeValue{
			":entityType": &types.AttributeValueMemberS{Value: "LEAGUE"},
		}

		// Add name prefix filtering if provided
		if namePrefix != "" {
			// Convert to lowercase for case-insensitive comparison
			lowercasePrefix := strings.ToLower(namePrefix)

			// Update key condition to include name prefix
			input.KeyConditionExpression = aws.String("#et = :entityType AND begins_with(#name, :namePrefix)")
			input.ExpressionAttributeNames["#name"] = "Name"
			input.ExpressionAttributeValues[":namePrefix"] = &types.AttributeValueMemberS{Value: lowercasePrefix}
		}
	} else {
		// Use the EntityTypeIndex if not sorting by name
		input.IndexName = aws.String("EntityTypeIndex")
		input.KeyConditionExpression = aws.String("#et = :entityType")
		input.ExpressionAttributeNames = map[string]string{
			"#et": EntityType,
		}
		input.ExpressionAttributeValues = map[string]types.AttributeValue{
			":entityType": &types.AttributeValueMemberS{Value: "LEAGUE"},
		}

		// Add filter by name prefix if provided
		if namePrefix != "" {
			// Convert to lowercase for case-insensitive comparison
			lowercasePrefix := strings.ToLower(namePrefix)

			// Add filter expression
			input.FilterExpression = aws.String("begins_with(#name, :namePrefix)")
			input.ExpressionAttributeNames["#name"] = "Name"
			input.ExpressionAttributeValues[":namePrefix"] = &types.AttributeValueMemberS{Value: lowercasePrefix}
		}
	}

	result, err := db.client.Query(ctx, input)
	if err != nil {
		return nil, err
	}

	var leagues []League
	err = attributevalue.UnmarshalListOfMaps(result.Items, &leagues)
	if err != nil {
		return nil, err
	}

	return leagues, nil
}

func (db *Database) GetLeagueByID(ctx context.Context, id string) (*League, error) {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.GetLeagueByID(ctx, id)
	}

	input := &dynamodb.GetItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: LeaguePrefix + id},
			SKField: &types.AttributeValueMemberS{Value: LeaguePrefix + id},
		},
	}

	result, err := db.client.GetItem(ctx, input)
	if err != nil {
		return nil, err
	}

	if result.Item == nil {
		return nil, nil
	}

	var league League
	err = attributevalue.UnmarshalMap(result.Item, &league)
	return &league, err
}

/**
 * UpdateTeamStats scans through all games and updates the statistics (wins, losses, ties, played games)
 * for each team for each season and persists it in the corresponding TeamLeagueSeason entity.
 *
 * The method works as follows:
 * 1. Retrieves all leagues in the system
 * 2. For each league, retrieves all its seasons
 * 3. For each season, retrieves all games
 * 4. Processes only completed games to calculate team statistics
 * 5. Updates the TeamLeagueSeason records with the calculated statistics
 *
 * Assumptions:
 * - Only games with status "completed" are counted in the statistics
 * - A win is determined when a team's score is higher than the opponent's
 * - A loss is determined when a team's score is lower than the opponent's
 * - A tie is determined when both teams have the same score
 * - Each game counts as one played game for both teams
 * - The method processes all leagues and seasons in the system
 * - Existing statistics in TeamLeagueSeason records will be overwritten
 */
func (db *Database) UpdateTeamStats(ctx context.Context) error {
	// Helper function to create an integer pointer
	intPtr := func(i int) *int {
		return &i
	}

	// If a mock database is set, use it
	if mockDB != nil {
		// Assuming there's a mock implementation
		return nil
	}

	// Get all leagues
	leagues, err := db.ListLeagues(ctx, false, "")
	if err != nil {
		return fmt.Errorf("failed to list leagues: %w", err)
	}

	log.Info().Msgf("Starting team stats update for %d leagues", len(leagues))

	// Create a progress bar for leagues
	leagueBar := NewProgressBar(len(leagues), "Leagues", "")

	// For each league, get all seasons
	for leagueIdx, league := range leagues {
		leagueBar.suffix = fmt.Sprintf("[%d/%d] Processing %s", leagueIdx+1, len(leagues), league.Name)
		leagueBar.Update(1)

		seasons, err := db.GetLeagueSeasons(ctx, league.ID)
		if err != nil {
			return fmt.Errorf("failed to get seasons for league %s: %w", league.ID, err)
		}

		log.Info().Msgf("Found %d seasons for league %s", len(seasons), league.Name)

		// Create a progress bar for seasons
		seasonBar := NewProgressBar(len(seasons), "  Seasons", "")

		// For each season, get all games and update team stats
		for seasonIdx, season := range seasons {
			seasonBar.suffix = fmt.Sprintf("[%d/%d] Processing %s", seasonIdx+1, len(seasons), season.Name)
			seasonBar.Update(1)

			// Get all games for this league season
			p := &PaginationParams{
				Limit: -1,
			}
			gamesResult, err := db.GetGamesByLeagueSeason(ctx, league.ID, season.ID, nil, nil, nil, p)
			if err != nil {
				return fmt.Errorf("failed to get games for league %s, season %s: %w", league.ID, season.ID, err)
			}

			log.Info().Msgf("Found %d games for season %s", len(gamesResult.Items), season.Name)

			// Get all the season teams
			teams, err := db.GetTeamsByLeagueSeasonID(ctx, league.ID, season.ID, false, "")
			if err != nil {
				return fmt.Errorf("failed to get teams for league %s, season %s: %w", league.ID, season.ID, err)
			}
			log.Info().Msgf("Found %d teams for season %s", len(teams), season.Name)

			// Create a team map
			teamMap := make(map[string]bool)
			for _, team := range teams {
				teamMap[team.ID] = true
			}

			// Map to store team stats for this season
			teamStats := make(map[string]*TeamLeagueSeason)

			// Create a progress bar for games
			gameBar := NewProgressBar(len(gamesResult.Items), "    Games", "")

			// Process each game to update stats
			completedGames := 0
			for gameIdx, game := range gamesResult.Items {
				gameBar.suffix = fmt.Sprintf("Processing game %d/%d", gameIdx+1, len(gamesResult.Items))
				gameBar.Update(1)

				// Only count completed games
				if game.Status != GameStatusCompleted {
					continue
				}
				completedGames++

				// Initialize team stats if not already present
				homeTeamKey := game.HomeTeamID
				awayTeamKey := game.AwayTeamID

				if _, exists := teamStats[homeTeamKey]; !exists {
					teamStats[homeTeamKey] = &TeamLeagueSeason{
						TeamID:         homeTeamKey,
						LeagueSeasonID: league.ID + "#" + season.ID,
						Wins:           intPtr(0),
						Losses:         intPtr(0),
						Ties:           intPtr(0),
						PlayedGames:    intPtr(0),
					}
				}

				if _, exists := teamStats[awayTeamKey]; !exists {
					teamStats[awayTeamKey] = &TeamLeagueSeason{
						TeamID:         awayTeamKey,
						LeagueSeasonID: league.ID + "#" + season.ID,
						Wins:           intPtr(0),
						Losses:         intPtr(0),
						Ties:           intPtr(0),
						PlayedGames:    intPtr(0),
					}
				}

				// Increment played games counter
				*teamStats[homeTeamKey].PlayedGames++
				*teamStats[awayTeamKey].PlayedGames++

				// Update wins, losses, ties based on game result
				if game.HomeScore > game.AwayScore {
					// Home team won
					*teamStats[homeTeamKey].Wins++
					*teamStats[awayTeamKey].Losses++
				} else if game.HomeScore < game.AwayScore {
					// Away team won
					*teamStats[homeTeamKey].Losses++
					*teamStats[awayTeamKey].Wins++
				} else {
					// Tie
					*teamStats[homeTeamKey].Ties++
					*teamStats[awayTeamKey].Ties++
				}
			}
			gameBar.Complete()

			// Print summary of completed games
			log.Info().Msgf("Processed %d completed games out of %d total games", completedGames, len(gamesResult.Items))

			// Update TeamLeagueSeason records in the database
			teamsToUpdate := 0
			for _, stats := range teamStats {
				// Only count teams that are part of the league
				if _, exists := teamMap[stats.TeamID]; exists {
					teamsToUpdate++
				}
			}

			// Create a progress bar for team stats updates
			teamBar := NewProgressBar(teamsToUpdate, "    Teams", "")
			teamsUpdated := 0

			writeRequests := make([]types.WriteRequest, 0)
			for _, stats := range teamStats {
				// Only save stats if the team is part of the league
				if _, exists := teamMap[stats.TeamID]; !exists {
					continue
				}

				teamsUpdated++
				teamBar.suffix = fmt.Sprintf("Updating team %d/%d", teamsUpdated, teamsToUpdate)
				teamBar.Update(1)

				// Marshal the TeamLeagueSeason object
				item, err := attributevalue.MarshalMap(stats)
				if err != nil {
					return fmt.Errorf("failed to marshal team stats: %w", err)
				}

				// Create batch write input

				writeRequest := types.WriteRequest{
					PutRequest: &types.PutRequest{
						Item: map[string]types.AttributeValue{
							PKField:    &types.AttributeValueMemberS{Value: TeamPrefix + stats.TeamID},
							SKField:    &types.AttributeValueMemberS{Value: "LEAGUESEASON#" + league.ID + "#" + season.ID},
							EntityType: &types.AttributeValueMemberS{Value: "TEAMLEAGUESEASON"},
						},
					},
				}

				// Add all the fields from the marshaled item
				for k, v := range item {
					writeRequest.PutRequest.Item[k] = v
				}
				writeRequests = append(writeRequests, writeRequest)

				// Execute batch write for every 25 items
				if len(writeRequests) == 25 {
					input := &dynamodb.BatchWriteItemInput{
						RequestItems: map[string][]types.WriteRequest{
							TableName: writeRequests,
						},
					}

					// Process batch write with retries for unprocessed items
					var unprocessedItems map[string][]types.WriteRequest
					for {
						result, err := db.client.BatchWriteItem(ctx, input)
						if err != nil {
							return fmt.Errorf("failed to batch write team stats: %w", err)
						}

						unprocessedItems = result.UnprocessedItems
						if len(unprocessedItems) == 0 {
							break
						}

						// Retry unprocessed items
						input.RequestItems = unprocessedItems
					}

					// Reset write requests array
					writeRequests = make([]types.WriteRequest, 0)
				}
			}
			// Process any remaining items
			if len(writeRequests) > 0 {
				input := &dynamodb.BatchWriteItemInput{
					RequestItems: map[string][]types.WriteRequest{
						TableName: writeRequests,
					},
				}

				// Process batch write with retries for unprocessed items
				var unprocessedItems map[string][]types.WriteRequest
				for {
					result, err := db.client.BatchWriteItem(ctx, input)
					if err != nil {
						return fmt.Errorf("failed to batch write remaining team stats: %w", err)
					}

					unprocessedItems = result.UnprocessedItems
					if len(unprocessedItems) == 0 {
						break
					}

					// Retry unprocessed items
					input.RequestItems = unprocessedItems
				}
			}

			teamBar.Complete()
		}
		seasonBar.Complete()
	}
	leagueBar.Complete()

	log.Info().Msg("Team stats update completed successfully for all leagues, seasons, and teams.")
	return nil
}

func (db *Database) GetLeagueSeasons(ctx context.Context, leagueID string) ([]LeagueSeason, error) {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.MockGetLeagueSeasons(ctx, leagueID)
	}

	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		KeyConditionExpression: aws.String("#pk = :pkValue AND begins_with(#sk, :skPrefix)"),
		ExpressionAttributeNames: map[string]string{
			"#pk": PKField,
			"#sk": SKField,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pkValue":  &types.AttributeValueMemberS{Value: LeaguePrefix + leagueID},
			":skPrefix": &types.AttributeValueMemberS{Value: "LEAGUESEASON#"},
		},
	}

	result, err := db.client.Query(ctx, input)
	if err != nil {
		return nil, err
	}

	var seasons []LeagueSeason
	err = attributevalue.UnmarshalListOfMaps(result.Items, &seasons)
	if err != nil {
		return nil, err
	}

	return seasons, nil
}

func (db *Database) GetLeagueSeasonByID(ctx context.Context, leagueID string, seasonID string) (*LeagueSeason, error) {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.MockGetLeagueSeasonByID(ctx, leagueID, seasonID)
	}

	input := &dynamodb.GetItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: LeaguePrefix + leagueID},
			SKField: &types.AttributeValueMemberS{Value: "LEAGUESEASON#" + seasonID},
		},
	}

	result, err := db.client.GetItem(ctx, input)
	if err != nil {
		return nil, err
	}

	if result.Item == nil {
		return nil, nil
	}

	var season LeagueSeason
	err = attributevalue.UnmarshalMap(result.Item, &season)
	return &season, err
}

/**
 * BatchGetLeagueSeasons retrieves multiple LeagueSeason entities in a single DynamoDB BatchGetItem operation.
 *
 * This method is more efficient than making individual GetLeagueSeasonByID calls when fetching
 * multiple LeagueSeason entities, as it reduces the number of DynamoDB API calls.
 *
 * Parameters:
 * - ctx: The context for the operation
 * - leagueSeasonIDs: A list of LeagueSeason IDs in the format "leagueID#seasonID"
 *
 * Returns:
 * - A map with LeagueSeason IDs as keys and LeagueSeason objects as values
 * - An error if the BatchGetItem operation fails
 */
func (db *Database) BatchGetLeagueSeasons(ctx context.Context, leagueSeasonIDs []string) (map[string]*LeagueSeason, error) {
	// If a mock database is set, use it
	if mockDB != nil {
		// Assuming there's a mock implementation
		return nil, nil
	}

	if len(leagueSeasonIDs) == 0 {
		emptyMap := make(map[string]*LeagueSeason)
		return emptyMap, nil
	}

	// DynamoDB has a limit of 100 items per BatchGetItem request
	const batchSize = 100
	result := make(map[string]*LeagueSeason)

	// Process in batches of 100 items
	for i := 0; i < len(leagueSeasonIDs); i += batchSize {
		end := i + batchSize
		if end > len(leagueSeasonIDs) {
			end = len(leagueSeasonIDs)
		}

		batch := leagueSeasonIDs[i:end]
		keys := make([]map[string]types.AttributeValue, 0, len(batch))

		// Create keys for each LeagueSeason ID
		for _, id := range batch {
			// LeagueSeasonID is in format "leagueID#seasonID"
			parts := strings.Split(id, "#")
			if len(parts) != 2 {
				continue // Skip invalid format
			}

			leagueID := parts[0]
			seasonID := parts[1]

			keys = append(keys, map[string]types.AttributeValue{
				PKField: &types.AttributeValueMemberS{Value: LeaguePrefix + leagueID},
				SKField: &types.AttributeValueMemberS{Value: "LEAGUESEASON#" + seasonID},
			})
		}

		// Skip if no valid keys were created
		if len(keys) == 0 {
			continue
		}

		// Create the BatchGetItem input
		input := &dynamodb.BatchGetItemInput{
			RequestItems: map[string]types.KeysAndAttributes{
				TableName: {
					Keys: keys,
				},
			},
		}

		// Execute the BatchGetItem operation
		batchResult, err := db.client.BatchGetItem(ctx, input)
		if err != nil {
			return nil, fmt.Errorf("failed to batch get league seasons: %w", err)
		}

		// Process the results
		if items, ok := batchResult.Responses[TableName]; ok {
			for _, item := range items {
				var season LeagueSeason
				err := attributevalue.UnmarshalMap(item, &season)
				if err != nil {
					return nil, fmt.Errorf("failed to unmarshal league season: %w", err)
				}

				// Add to result map using the composite key
				leagueSeasonID := season.LeagueID + "#" + season.ID
				result[leagueSeasonID] = &season
			}
		}

		// Handle unprocessed keys if any
		if len(batchResult.UnprocessedKeys) > 0 {
			// In a production environment, you might want to retry unprocessed keys
			// For simplicity, we'll just log a warning here
			log.Ctx(ctx).Warn().Msgf("%d unprocessed keys in BatchGetLeagueSeasons", len(batchResult.UnprocessedKeys))
		}
	}

	return result, nil
}

func (db *Database) CreateLeagueSeason(ctx context.Context, season *LeagueSeason) error {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.MockCreateLeagueSeason(ctx, season)
	}

	// Validate that the LeagueID is provided
	if season.LeagueID == "" {
		return fmt.Errorf("LeagueID is required for creating a league season")
	}

	// Check if the League exists
	_, err := db.GetLeagueByID(ctx, season.LeagueID)
	if err != nil {
		return fmt.Errorf("league with ID %s not found: %w", season.LeagueID, err)
	}

	item, err := attributevalue.MarshalMap(season)
	if err != nil {
		return err
	}

	input := &dynamodb.PutItemInput{
		TableName: aws.String(TableName),
		Item: map[string]types.AttributeValue{
			PKField:    &types.AttributeValueMemberS{Value: LeaguePrefix + season.LeagueID},
			SKField:    &types.AttributeValueMemberS{Value: "LEAGUESEASON#" + season.ID},
			EntityType: &types.AttributeValueMemberS{Value: "LEAGUESEASON"},
		},
	}
	for k, v := range item {
		input.Item[k] = v
	}

	_, err = db.client.PutItem(ctx, input)
	return err
}

func (db *Database) UpdateLeagueSeason(ctx context.Context, season *LeagueSeason) error {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.MockUpdateLeagueSeason(ctx, season)
	}

	// Validate that the LeagueID is provided
	if season.LeagueID == "" {
		return fmt.Errorf("LeagueID is required for updating a league season")
	}

	// Check if the League exists
	_, err := db.GetLeagueByID(ctx, season.LeagueID)
	if err != nil {
		return fmt.Errorf("league with ID %s not found: %w", season.LeagueID, err)
	}

	item, err := attributevalue.MarshalMap(season)
	if err != nil {
		return err
	}

	input := &dynamodb.UpdateItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: LeaguePrefix + season.LeagueID},
			SKField: &types.AttributeValueMemberS{Value: "LEAGUESEASON#" + season.ID},
		},
		UpdateExpression: aws.String("SET #n = :name, #sd = :startDate, #ed = :endDate"),
		ExpressionAttributeNames: map[string]string{
			"#n":  "Name",
			"#sd": "StartDate",
			"#ed": "EndDate",
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":name":      item["Name"],
			":startDate": item["StartDate"],
			":endDate":   item["EndDate"],
		},
	}

	_, err = db.client.UpdateItem(ctx, input)
	return err
}

func (db *Database) DeleteLeagueSeason(ctx context.Context, leagueID string, seasonID string) error {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.MockDeleteLeagueSeason(ctx, leagueID, seasonID)
	}

	input := &dynamodb.DeleteItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: LeaguePrefix + leagueID},
			SKField: &types.AttributeValueMemberS{Value: "LEAGUESEASON#" + seasonID},
		},
	}

	_, err := db.client.DeleteItem(ctx, input)
	return err
}

/**
 * BulkGetCurrentLeagueSeason finds the current TeamLeagueSeason entity for each team in the provided list.
 *
 * The function determines the "current" season as the most recent season that begins before or on the
 * provided "now" parameter. This allows clients to find the active season for each team at a specific point in time.
 *
 * The implementation is optimized to minimize DynamoDB queries by:
 * 1. Retrieving all TeamLeagueSeason entities for the requested teams in one query per team
 * 2. Extracting unique LeagueSeasonIDs and fetching their details in separate queries
 * 3. Performing the filtering logic in memory to find the current season for each team
 *
 * Parameters:
 * - ctx: The context for the operation
 * - teamIDs: A list of team IDs to find current seasons for
 * - now: The reference time to determine which season is current
 *
 * Returns:
 * - A map with team IDs as keys and their current TeamLeagueSeason entities as values
 * - Teams without a current season will not be included in the result map
 * - An error if any database operation fails
 */
func (db *Database) BulkGetCurrentLeagueSeason(ctx context.Context, teamIDs []string, now time.Time) (map[string]*TeamLeagueSeason, error) {
	// If a mock database is set, use it
	if mockDB != nil {
		// Assuming there's a mock implementation
		return nil, nil
	}

	// Get all TeamLeagueSeason entities for the requested teams
	allTeamLeagueSeasons, err := db.BulkGetTeamLeagueSeasonId(ctx, teamIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to get team league seasons: %w", err)
	}

	// Extract all unique LeagueSeasonIDs
	uniqueLeagueSeasonIDs := make([]string, 0)
	leagueSeasonIDSet := make(map[string]bool)
	for _, teamLeagueSeasons := range allTeamLeagueSeasons {
		for _, tls := range teamLeagueSeasons {
			if !leagueSeasonIDSet[tls.LeagueSeasonID] {
				leagueSeasonIDSet[tls.LeagueSeasonID] = true
				uniqueLeagueSeasonIDs = append(uniqueLeagueSeasonIDs, tls.LeagueSeasonID)
			}
		}
	}

	// Fetch LeagueSeason details using BatchGetItem for better efficiency
	leagueSeasons, err := db.BatchGetLeagueSeasons(ctx, uniqueLeagueSeasonIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to batch get league seasons: %w", err)
	}

	// Result map: teamID -> current TeamLeagueSeason
	result := make(map[string]*TeamLeagueSeason)

	// For each team, find the current season
	for teamID, teamLeagueSeasons := range allTeamLeagueSeasons {
		var currentTeamLeagueSeason *TeamLeagueSeason
		var currentSeasonStartDate time.Time

		// Find the most recent season that starts before now
		for _, tls := range teamLeagueSeasons {
			season, exists := leagueSeasons[tls.LeagueSeasonID]
			if !exists {
				continue
			}

			// Check if this season starts before now
			if season.StartDate.Before(now) || season.StartDate.Equal(now) {
				// If we haven't found a season yet, or this one starts later than our current candidate
				if currentTeamLeagueSeason == nil || season.StartDate.After(currentSeasonStartDate) {
					currentTeamLeagueSeason = tls
					currentSeasonStartDate = season.StartDate
				}
			}
		}

		// Add to result if we found a current season
		if currentTeamLeagueSeason != nil {
			result[teamID] = currentTeamLeagueSeason
		}
	}

	return result, nil
}

/**
 * BulkGetTeamLeagueSeasonId retrieves all TeamLeagueSeason entities for the given team IDs.
 *
 * This implementation is optimized to use a single DynamoDB query instead of one query per team ID.
 * It uses the EntityTypeIndex GSI to query all TeamLeagueSeason entities in one operation,
 * then filters and organizes the results by team ID in memory.
 *
 * Parameters:
 * - ctx: The context for the operation
 * - teamIDs: A list of team IDs to retrieve TeamLeagueSeason entities for
 *
 * Returns:
 * - A map with team IDs as keys and slices of TeamLeagueSeason objects as values
 * - An error if the query operation fails
 */
func (db *Database) BulkGetTeamLeagueSeasonId(ctx context.Context, teamIDs []string) (map[string][]*TeamLeagueSeason, error) {
	// If a mock database is set, use it
	if mockDB != nil {
		// Assuming there's a mock implementation
		return nil, nil
	}

	// Handle empty input
	if len(teamIDs) == 0 {
		return make(map[string][]*TeamLeagueSeason), nil
	}

	// Initialize the result map
	result := make(map[string][]*TeamLeagueSeason)

	// Initialize empty slices for each team ID in the result map
	for _, teamID := range teamIDs {
		result[teamID] = []*TeamLeagueSeason{}
	}

	// Create a set of team IDs for faster lookups
	teamIDSet := make(map[string]bool)
	for _, teamID := range teamIDs {
		teamIDSet[teamID] = true
	}

	// Query all TeamLeagueSeason entities using the EntityTypeIndex
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		IndexName:              aws.String("EntityTypeIndex"),
		KeyConditionExpression: aws.String("#et = :entityType"),
		ExpressionAttributeNames: map[string]string{
			"#et": EntityType,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":entityType": &types.AttributeValueMemberS{Value: "TEAMLEAGUESEASON"},
		},
	}

	// Execute the query
	var queryResult *dynamodb.QueryOutput
	var err error

	// Use pagination to handle large result sets
	paginator := dynamodb.NewQueryPaginator(db.client, input)
	for paginator.HasMorePages() {
		queryResult, err = paginator.NextPage(ctx)
		if err != nil {
			return nil, fmt.Errorf("failed to query TeamLeagueSeason entities: %w", err)
		}

		// Unmarshal the results
		var allTeamLeagueSeasons []*TeamLeagueSeason
		err = attributevalue.UnmarshalListOfMaps(queryResult.Items, &allTeamLeagueSeasons)
		if err != nil {
			return nil, fmt.Errorf("failed to unmarshal TeamLeagueSeason entities: %w", err)
		}

		// Filter and organize results by team ID
		for _, tls := range allTeamLeagueSeasons {
			// Only include items for the requested team IDs
			if teamIDSet[tls.TeamID] {
				result[tls.TeamID] = append(result[tls.TeamID], tls)
			}
		}
	}

	return result, nil
}

func (db *Database) AddTeamToLeagueSeason(ctx context.Context, teamID string, leagueID string, seasonID string) error {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.MockAddTeamToLeagueSeason(ctx, teamID, leagueID, seasonID)
	}

	// Check if the team exists
	team, err := db.GetTeamByID(ctx, teamID)
	if err != nil {
		return err
	}
	if team == nil {
		return fmt.Errorf("team with ID %s not found", teamID)
	}

	// Check if the league season exists
	season, err := db.GetLeagueSeasonByID(ctx, leagueID, seasonID)
	if err != nil {
		return err
	}
	if season == nil {
		return fmt.Errorf("league season with ID %s in league %s not found", seasonID, leagueID)
	}

	// Create a TeamLeagueSeason relationship
	teamLeagueSeason := TeamLeagueSeason{
		TeamID:         teamID,
		LeagueSeasonID: leagueID + "#" + seasonID,
	}

	item, err := attributevalue.MarshalMap(teamLeagueSeason)
	if err != nil {
		return err
	}

	input := &dynamodb.PutItemInput{
		TableName: aws.String(TableName),
		Item: map[string]types.AttributeValue{
			PKField:    &types.AttributeValueMemberS{Value: TeamPrefix + teamID},
			SKField:    &types.AttributeValueMemberS{Value: "LEAGUESEASON#" + leagueID + "#" + seasonID},
			EntityType: &types.AttributeValueMemberS{Value: "TEAMLEAGUESEASON"},
		},
	}
	for k, v := range item {
		input.Item[k] = v
	}

	_, err = db.client.PutItem(ctx, input)
	return err
}

func (db *Database) RemoveTeamFromLeagueSeason(ctx context.Context, teamID string, leagueID string, seasonID string) error {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.MockRemoveTeamFromLeagueSeason(ctx, teamID, leagueID, seasonID)
	}

	input := &dynamodb.DeleteItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: TeamPrefix + teamID},
			SKField: &types.AttributeValueMemberS{Value: "LEAGUESEASON#" + leagueID + "#" + seasonID},
		},
	}

	_, err := db.client.DeleteItem(ctx, input)
	return err
}

func (db *Database) GetTeamsByLeagueSeasonID(ctx context.Context, leagueID string, seasonID string, sortByName bool, namePrefix string) ([]Team, error) {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.MockGetTeamsByLeagueSeasonID(ctx, leagueID, seasonID, sortByName, namePrefix)
	}

	// First, get all TeamLeagueSeason relationships for this league season
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		IndexName:              aws.String("EntityTypeIndex"),
		KeyConditionExpression: aws.String("#sk = :skValue AND #et = :entityType"),
		ExpressionAttributeNames: map[string]string{
			"#sk": SKField,
			"#et": EntityType,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":skValue":    &types.AttributeValueMemberS{Value: "LEAGUESEASON#" + leagueID + "#" + seasonID},
			":entityType": &types.AttributeValueMemberS{Value: "TEAMLEAGUESEASON"},
		},
	}

	result, err := db.client.Query(ctx, input)
	if err != nil {
		return nil, err
	}

	var teamLeagueSeasons []TeamLeagueSeason
	err = attributevalue.UnmarshalListOfMaps(result.Items, &teamLeagueSeasons)
	if err != nil {
		return nil, err
	}

	if len(teamLeagueSeasons) == 0 {
		return []Team{}, nil
	}

	// Prepare batch get items for teams
	var keys []map[string]types.AttributeValue
	for _, tls := range teamLeagueSeasons {
		keys = append(keys, map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: TeamPrefix + tls.TeamID},
			SKField: &types.AttributeValueMemberS{Value: TeamPrefix + tls.TeamID},
		})
	}

	// DynamoDB BatchGetItem has a limit of 100 items per request
	var teams []Team
	for i := 0; i < len(keys); i += 100 {
		end := i + 100
		if end > len(keys) {
			end = len(keys)
		}

		batchInput := &dynamodb.BatchGetItemInput{
			RequestItems: map[string]types.KeysAndAttributes{
				TableName: {
					Keys: keys[i:end],
				},
			},
		}

		var unprocessedKeys map[string]types.KeysAndAttributes
		for {
			batchResult, err := db.client.BatchGetItem(ctx, batchInput)
			if err != nil {
				return nil, err
			}

			if items, ok := batchResult.Responses[TableName]; ok {
				for _, item := range items {
					var team Team
					if err := attributevalue.UnmarshalMap(item, &team); err != nil {
						return nil, err
					}
					teams = append(teams, team)
				}
			}

			unprocessedKeys = batchResult.UnprocessedKeys
			if len(unprocessedKeys) == 0 {
				break
			}

			// Retry unprocessed keys
			batchInput.RequestItems = unprocessedKeys
		}
	}

	if sortByName {
		sort.Slice(teams, func(i, j int) bool {
			return strings.ToLower(teams[i].Name) < strings.ToLower(teams[j].Name)
		})
	}

	return teams, nil
}

func (db *Database) GetTeamsByLeagueID(ctx context.Context, leagueID string, sortByName bool, namePrefix string) ([]Team, error) {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.GetTeamsByLeagueID(ctx, leagueID, sortByName, namePrefix)
	}

	// Get all seasons for this league
	seasons, err := db.GetLeagueSeasons(ctx, leagueID)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()

	// Get last season which is started
	var season *LeagueSeason
	for _, s := range seasons {
		if (season == nil || season.StartDate.Before(s.StartDate)) && s.StartDate.Before(now) {
			season = &s
		}
	}
	if season == nil {
		return []Team{}, nil
	}

	// Get all teams for each season
	teams, err := db.GetTeamsByLeagueSeasonID(ctx, leagueID, season.ID, sortByName, namePrefix)
	if err != nil {
		return nil, err
	}

	return teams, nil
}

func (db *Database) GetTeamByID(ctx context.Context, teamID string) (*Team, error) {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.GetTeamByID(ctx, teamID)
	}

	input := &dynamodb.GetItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: TeamPrefix + teamID},
			SKField: &types.AttributeValueMemberS{Value: TeamPrefix + teamID},
		},
	}

	result, err := db.client.GetItem(ctx, input)
	if err != nil {
		return nil, err
	}

	if result.Item == nil {
		return nil, nil
	}

	var team Team
	err = attributevalue.UnmarshalMap(result.Item, &team)
	return &team, err
}

func (db *Database) BulkGetTeamByID(ctx context.Context, teamIDs []string) (map[string]*Team, error) {
	// If a mock database is set, use it
	if mockDB != nil {
		if mockDB.MockRemoveTeamFromLeagueSeason != nil {
			return mockDB.MockBulkGetTeamByID(ctx, teamIDs)
		} else {
			return make(map[string]*Team), nil
		}
	}

	// Prepare batch get items for teams
	var keys []map[string]types.AttributeValue
	for _, teamID := range teamIDs {
		keys = append(keys, map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: TeamPrefix + teamID},
			SKField: &types.AttributeValueMemberS{Value: TeamPrefix + teamID},
		})
	}

	// DynamoDB BatchGetItem has a limit of 100 items per request
	teams := make(map[string]*Team)
	for i := 0; i < len(keys); i += 100 {
		end := i + 100
		if end > len(keys) {
			end = len(keys)
		}

		batchInput := &dynamodb.BatchGetItemInput{
			RequestItems: map[string]types.KeysAndAttributes{
				TableName: {
					Keys: keys[i:end],
				},
			},
		}

		var unprocessedKeys map[string]types.KeysAndAttributes
		for {
			batchResult, err := db.client.BatchGetItem(ctx, batchInput)
			if err != nil {
				return nil, err
			}

			if items, ok := batchResult.Responses[TableName]; ok {
				for _, item := range items {
					var team Team
					if err := attributevalue.UnmarshalMap(item, &team); err != nil {
						return nil, err
					}
					teams[team.ID] = &team
				}
			}

			unprocessedKeys = batchResult.UnprocessedKeys
			if len(unprocessedKeys) == 0 {
				break
			}

			// Retry unprocessed keys
			batchInput.RequestItems = unprocessedKeys
		}
	}

	return teams, nil
}

func (db *Database) IsUserFavoriteTeam(ctx context.Context, userID string, teamID string) (bool, error) {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.IsUserFavoriteTeam(ctx, userID, "", teamID)
	}

	input := &dynamodb.GetItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: UserPrefix + userID},
			SKField: &types.AttributeValueMemberS{Value: TeamPrefix + teamID},
		},
	}

	result, err := db.client.GetItem(ctx, input)
	if err != nil {
		return false, err
	}

	if result.Item == nil {
		return false, nil
	}

	team, err := db.GetTeamByID(ctx, teamID)
	if err != nil {
		return false, err
	}

	return team != nil, err
}

func (db *Database) GetUserFavoriteTeams(ctx context.Context, userID string) ([]Team, error) {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.GetUserFavoriteTeams(ctx, userID)
	}

	// First, get the user's favorite team IDs
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		KeyConditionExpression: aws.String("#pk = :pkValue"),
		ExpressionAttributeNames: map[string]string{
			"#pk": PKField,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pkValue": &types.AttributeValueMemberS{Value: UserPrefix + userID},
		},
	}

	result, err := db.client.Query(ctx, input)
	if err != nil {
		return nil, err
	}

	// Extract the team IDs and league IDs from the result
	var favoriteTeams []UserFavoriteTeam
	err = attributevalue.UnmarshalListOfMaps(result.Items, &favoriteTeams)
	if err != nil {
		return nil, err
	}

	// If no favorite teams, return empty slice
	if len(favoriteTeams) == 0 {
		return []Team{}, nil
	}

	// For each favorite team, get the team details
	var teams []Team
	for _, favoriteTeam := range favoriteTeams {
		// Get the team details
		// Note: This assumes that the TeamID in UserFavoriteTeam includes the league ID information
		// If not, this would need to be adjusted to include the league ID
		// With the new data model, we don't need to split the team ID
		teamID := favoriteTeam.TeamID

		team, err := db.GetTeamByID(ctx, teamID)
		if err != nil {
			// Log the error but continue with other teams
			log.Ctx(ctx).Error().Msgf("Error getting team %s: %v", favoriteTeam.TeamID, err)
			continue
		}
		if team != nil {
			teams = append(teams, *team)
		} else {
			err = db.RemoveTeamFromUserFavorites(ctx, userID, teamID)
			if err != nil {
				// Log the error but continue with other teams
				log.Ctx(ctx).Error().Msgf("Error removing team %s from favorites: %v", favoriteTeam.TeamID, err)
			}
		}

	}

	return teams, nil
}

func (db *Database) GetUserFavoriteTeamsIdMap(ctx context.Context, userID string) (map[string]bool, error) {
	// If a mock database is set, use it
	if mockDB != nil {
		teamsMap := make(map[string]bool)
		teams, _ := mockDB.GetUserFavoriteTeams(ctx, userID)
		for _, t := range teams {
			if t.ID != "" {
				teamsMap[t.ID] = true
			}
		}
		return teamsMap, nil
	}

	// First, get the user's favorite team IDs
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		KeyConditionExpression: aws.String("#pk = :pkValue"),
		ExpressionAttributeNames: map[string]string{
			"#pk": PKField,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pkValue": &types.AttributeValueMemberS{Value: UserPrefix + userID},
		},
	}

	result, err := db.client.Query(ctx, input)
	if err != nil {
		return nil, err
	}

	// Extract the team IDs and league IDs from the result
	var favoriteTeams []UserFavoriteTeam
	err = attributevalue.UnmarshalListOfMaps(result.Items, &favoriteTeams)
	if err != nil {
		return nil, err
	}

	teamsMap := make(map[string]bool)
	for _, favoriteTeam := range favoriteTeams {
		if favoriteTeam.TeamID == "" {
			continue
		}
		teamsMap[favoriteTeam.TeamID] = true
	}

	// If no favorite teams, return empty slice
	return teamsMap, nil

}

func (db *Database) CreateLeague(ctx context.Context, league *League) error {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.CreateLeague(ctx, league)
	}

	item, err := attributevalue.MarshalMap(league)
	if err != nil {
		return err
	}

	input := &dynamodb.PutItemInput{
		TableName: aws.String(TableName),
		Item: map[string]types.AttributeValue{
			PKField:    &types.AttributeValueMemberS{Value: LeaguePrefix + league.ID},
			SKField:    &types.AttributeValueMemberS{Value: LeaguePrefix + league.ID},
			EntityType: &types.AttributeValueMemberS{Value: "LEAGUE"},
		},
	}
	for k, v := range item {
		input.Item[k] = v
	}

	_, err = db.client.PutItem(ctx, input)
	return err
}

func (db *Database) UpdateLeague(ctx context.Context, league *League) error {
	item, err := attributevalue.MarshalMap(league)
	if err != nil {
		return err
	}

	input := &dynamodb.UpdateItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: LeaguePrefix + league.ID},
			SKField: &types.AttributeValueMemberS{Value: LeaguePrefix + league.ID},
		},
		UpdateExpression: aws.String("SET #n = :name, #c = :colors, #l = :logo"),
		ExpressionAttributeNames: map[string]string{
			"#n": "Name",
			"#c": "Colors",
			"#l": "Logo",
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":name":   item["Name"],
			":colors": item["Colors"],
			":logo":   item["Logo"],
		},
	}

	_, err = db.client.UpdateItem(ctx, input)
	return err
}

func (db *Database) DeleteLeague(ctx context.Context, id string) error {
	input := &dynamodb.DeleteItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: LeaguePrefix + id},
			SKField: &types.AttributeValueMemberS{Value: LeaguePrefix + id},
		},
	}

	_, err := db.client.DeleteItem(ctx, input)
	return err
}

func (db *Database) CreateTeam(ctx context.Context, team *Team) error {
	item, err := attributevalue.MarshalMap(team)
	if err != nil {
		return err
	}

	input := &dynamodb.PutItemInput{
		TableName: aws.String(TableName),
		Item: map[string]types.AttributeValue{
			PKField:    &types.AttributeValueMemberS{Value: TeamPrefix + team.ID},
			SKField:    &types.AttributeValueMemberS{Value: TeamPrefix + team.ID},
			EntityType: &types.AttributeValueMemberS{Value: "TEAM"},
		},
	}
	for k, v := range item {
		input.Item[k] = v
	}

	_, err = db.client.PutItem(ctx, input)
	return err
}

func (db *Database) UpdateTeam(ctx context.Context, team *Team) error {
	item, err := attributevalue.MarshalMap(team)
	if err != nil {
		return err
	}

	input := &dynamodb.UpdateItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: TeamPrefix + team.ID},
			SKField: &types.AttributeValueMemberS{Value: TeamPrefix + team.ID},
		},
		UpdateExpression: aws.String("SET #n = :name, #c = :colors, #l = :logo, #cd = :code"),
		ExpressionAttributeNames: map[string]string{
			"#n":  "Name",
			"#c":  "Colors",
			"#l":  "Logo",
			"#cd": "Code",
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":name":   item["Name"],
			":colors": item["Colors"],
			":logo":   item["Logo"],
			":code":   item["Code"],
		},
	}

	_, err = db.client.UpdateItem(ctx, input)
	return err
}

func (db *Database) DeleteTeam(ctx context.Context, teamID string) error {
	input := &dynamodb.DeleteItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: TeamPrefix + teamID},
			SKField: &types.AttributeValueMemberS{Value: TeamPrefix + teamID},
		},
	}

	_, err := db.client.DeleteItem(ctx, input)
	return err
}

func (db *Database) DeleteAllLeagues(ctx context.Context) error {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.DeleteAllLeagues(ctx)
	}

	// Query all leagues using the EntityTypeIndex
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		IndexName:              aws.String("EntityTypeIndex"),
		KeyConditionExpression: aws.String("#et = :entityType"),
		ExpressionAttributeNames: map[string]string{
			"#et": EntityType,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":entityType": &types.AttributeValueMemberS{Value: "LEAGUE"},
		},
	}

	result, err := db.client.Query(ctx, input)
	if err != nil {
		return err
	}

	var leagues []League
	err = attributevalue.UnmarshalListOfMaps(result.Items, &leagues)
	if err != nil {
		return err
	}

	// Delete each league
	for _, league := range leagues {
		err = db.DeleteLeague(ctx, league.ID)
		if err != nil {
			return err
		}
	}

	return nil
}

func (db *Database) DeleteAllLeagueSeasons(ctx context.Context) error {
	// If a mock database is set, use it

	// Query all league seasons using the EntityTypeIndex
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		IndexName:              aws.String("EntityTypeIndex"),
		KeyConditionExpression: aws.String("#et = :entityType"),
		ExpressionAttributeNames: map[string]string{
			"#et": EntityType,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":entityType": &types.AttributeValueMemberS{Value: "LEAGUESEASON"},
		},
	}

	result, err := db.client.Query(ctx, input)
	if err != nil {
		return err
	}

	var seasons []LeagueSeason
	err = attributevalue.UnmarshalListOfMaps(result.Items, &seasons)
	if err != nil {
		return err
	}

	// Delete each league season
	for _, season := range seasons {
		err = db.DeleteLeagueSeason(ctx, season.LeagueID, season.ID)
		if err != nil {
			return err
		}
	}

	return nil
}

func (db *Database) DeleteAllEntities(ctx context.Context) error {
	// If a mock database is set, use it

	// Delete all leagues
	if err := db.DeleteAllLeagues(ctx); err != nil {
		return fmt.Errorf("error deleting leagues: %v", err)
	}

	// Delete all league seasons
	if err := db.DeleteAllLeagueSeasons(ctx); err != nil {
		return fmt.Errorf("error deleting league seasons: %v", err)
	}

	// Delete all teams
	if err := db.DeleteAllTeams(ctx); err != nil {
		return fmt.Errorf("error deleting teams: %v", err)
	}

	return nil
}

func (db *Database) DeleteAllTeams(ctx context.Context) error {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.DeleteAllTeams(ctx)
	}

	// Query all teams using the EntityTypeIndex
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		IndexName:              aws.String("EntityTypeIndex"),
		KeyConditionExpression: aws.String("#et = :entityType"),
		ExpressionAttributeNames: map[string]string{
			"#et": EntityType,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":entityType": &types.AttributeValueMemberS{Value: "TEAM"},
		},
	}

	result, err := db.client.Query(ctx, input)
	if err != nil {
		return err
	}

	var teams []Team
	err = attributevalue.UnmarshalListOfMaps(result.Items, &teams)
	if err != nil {
		return err
	}

	// Delete each team
	for _, team := range teams {
		err = db.DeleteTeam(ctx, team.ID)
		if err != nil {
			return err
		}
	}

	return nil
}

// AddTeamToUserFavorites adds a team to a user's favorite teams
func (db *Database) AddTeamToUserFavorites(ctx context.Context, userID string, teamID string) error {
	if mockDB != nil {
		return mockDB.AddTeamToUserFavorites(ctx, userID, teamID)
	}
	// First, check if the team exists
	team, err := db.GetTeamByID(ctx, teamID)
	if err != nil {
		return err
	}
	if team == nil {
		return fmt.Errorf("team with ID %s  not found", teamID)
	}

	// Create a new UserFavoriteTeam
	favoriteTeam := UserFavoriteTeam{
		UserID: userID,
		TeamID: teamID, // Store the team ID with the league ID for later retrieval
	}

	// Marshal the favorite team
	item, err := attributevalue.MarshalMap(favoriteTeam)
	if err != nil {
		return err
	}

	// Add the favorite team to the user's favorites
	input := &dynamodb.PutItemInput{
		TableName: aws.String(TableName),
		Item: map[string]types.AttributeValue{
			PKField:    &types.AttributeValueMemberS{Value: UserPrefix + userID},
			SKField:    &types.AttributeValueMemberS{Value: TeamPrefix + teamID},
			EntityType: &types.AttributeValueMemberS{Value: "USER_FAVORITE_TEAM"},
		},
	}
	for k, v := range item {
		input.Item[k] = v
	}

	_, err = db.client.PutItem(ctx, input)
	return err
}

// RemoveTeamFromUserFavorites removes a team from a user's favorite teams
func (db *Database) RemoveTeamFromUserFavorites(ctx context.Context, userID string, teamID string) error {
	if mockDB != nil {
		return mockDB.RemoveTeamFromUserFavorites(ctx, userID, teamID)
	}
	// Delete the favorite team from the user's favorites
	input := &dynamodb.DeleteItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: UserPrefix + userID},
			SKField: &types.AttributeValueMemberS{Value: TeamPrefix + teamID},
		},
	}

	_, err := db.client.DeleteItem(ctx, input)
	return err
}

// GetOrCreateUserSettings retrieves the settings for a specific user or creates default settings if they don't exist
func (db *Database) GetOrCreateUserSettings(ctx context.Context, userID string) (*UserSettings, error) {
	if mockDB != nil {
		return &UserSettings{
			UserID:           userID,
			OnboardingStatus: OnboardingStatusInProgress,
		}, nil
	}
	input := &dynamodb.GetItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: UserPrefix + userID},
			SKField: &types.AttributeValueMemberS{Value: UserSettingsPrefix + userID},
		},
	}

	result, err := db.client.GetItem(ctx, input)
	if err != nil {
		return nil, err
	}

	if result.Item == nil {
		// Create default settings
		defaultSettings := &UserSettings{
			UserID:           userID,
			OnboardingStatus: OnboardingStatusInProgress,
		}

		// Save the default settings
		err = db.CreateUserSettings(ctx, defaultSettings)
		if err != nil {
			return nil, err
		}

		return defaultSettings, nil
	}

	var userSettings UserSettings
	err = attributevalue.UnmarshalMap(result.Item, &userSettings)
	return &userSettings, err
}

// CreateUserSettings creates settings for a user
func (db *Database) CreateUserSettings(ctx context.Context, userSettings *UserSettings) error {
	item, err := attributevalue.MarshalMap(userSettings)
	if err != nil {
		return err
	}

	input := &dynamodb.PutItemInput{
		TableName: aws.String(TableName),
		Item: map[string]types.AttributeValue{
			PKField:    &types.AttributeValueMemberS{Value: UserPrefix + userSettings.UserID},
			SKField:    &types.AttributeValueMemberS{Value: UserSettingsPrefix + userSettings.UserID},
			EntityType: &types.AttributeValueMemberS{Value: "USER_SETTINGS"},
		},
	}
	for k, v := range item {
		input.Item[k] = v
	}

	_, err = db.client.PutItem(ctx, input)
	return err
}

// UpdateUserSettings updates the settings for a user
func (db *Database) UpdateUserSettings(ctx context.Context, userSettings *UserSettings) error {
	if mockDB != nil {
		return nil
	}
	input := &dynamodb.UpdateItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: UserPrefix + userSettings.UserID},
			SKField: &types.AttributeValueMemberS{Value: UserSettingsPrefix + userSettings.UserID},
		},
		UpdateExpression: aws.String("SET #os = :onboardingStatus, #pic = :pic"),
		ExpressionAttributeNames: map[string]string{
			"#os":  "OnboardingStatus",
			"#pic": "ProfileImageId",
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":onboardingStatus": &types.AttributeValueMemberS{Value: string(userSettings.OnboardingStatus)},
			":pic":              &types.AttributeValueMemberS{Value: userSettings.ProfileImageId},
		},
	}

	_, err := db.client.UpdateItem(ctx, input)
	return err
}

// FollowUser creates a follow relationship between follower and followed users
func (db *Database) FollowUser(ctx context.Context, followerID string, followedID string) error {
	if mockDB != nil {
		return mockDB.FollowUser(ctx, followerID, followedID)
	}

	// Create a new UserFollows with current date
	userFollows := UserFollows{
		FollowerID: followerID,
		FollowedID: followedID,
		StartDate:  time.Now().Format(time.RFC3339),
	}

	// Marshal the user follows
	item, err := attributevalue.MarshalMap(userFollows)
	if err != nil {
		return err
	}

	// Add the follow relationship
	input := &dynamodb.PutItemInput{
		TableName: aws.String(TableName),
		Item: map[string]types.AttributeValue{
			PKField:    &types.AttributeValueMemberS{Value: UserPrefix + followerID},
			SKField:    &types.AttributeValueMemberS{Value: UserFollowsPrefix + followedID},
			EntityType: &types.AttributeValueMemberS{Value: "USER_FOLLOWS"},
		},
	}
	for k, v := range item {
		input.Item[k] = v
	}

	_, err = db.client.PutItem(ctx, input)
	return err
}

// UnfollowUser removes a follow relationship between follower and followed users
func (db *Database) UnfollowUser(ctx context.Context, followerID string, followedID string) error {
	if mockDB != nil {
		return mockDB.UnfollowUser(ctx, followerID, followedID)
	}

	// Delete the follow relationship
	input := &dynamodb.DeleteItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: UserPrefix + followerID},
			SKField: &types.AttributeValueMemberS{Value: UserFollowsPrefix + followedID},
		},
	}

	_, err := db.client.DeleteItem(ctx, input)
	return err
}

// IsUserFollowing checks if a user is following another user
func (db *Database) IsUserFollowing(ctx context.Context, followerID string, followedID string) (bool, error) {
	if mockDB != nil {
		return mockDB.IsUserFollowing(ctx, followerID, followedID)
	}

	input := &dynamodb.GetItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: UserPrefix + followerID},
			SKField: &types.AttributeValueMemberS{Value: UserFollowsPrefix + followedID},
		},
	}

	result, err := db.client.GetItem(ctx, input)
	if err != nil {
		return false, err
	}

	return result.Item != nil, nil
}

// GetUserFollowers retrieves all users who follow a specific user
func (db *Database) GetUserFollowers(ctx context.Context, userID string) ([]UserFollows, error) {
	if mockDB != nil {
		return mockDB.GetUserFollowers(ctx, userID)
	}

	// Query the GSI to find all users who follow the specified user
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		IndexName:              aws.String("EntityTypeIndex"),
		KeyConditionExpression: aws.String("#et = :entityType"),
		ExpressionAttributeNames: map[string]string{
			"#et": EntityType,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":entityType": &types.AttributeValueMemberS{Value: "USER_FOLLOWS"},
		},
		FilterExpression: aws.String("#followedID = :followedID"),
	}
	input.ExpressionAttributeNames["#followedID"] = "FollowedID"
	input.ExpressionAttributeValues[":followedID"] = &types.AttributeValueMemberS{Value: userID}

	result, err := db.client.Query(ctx, input)
	if err != nil {
		return nil, err
	}

	var followers []UserFollows
	err = attributevalue.UnmarshalListOfMaps(result.Items, &followers)
	if err != nil {
		return nil, err
	}

	return followers, nil
}

// GetUserFollowing retrieves all users followed by a specific user
func (db *Database) GetUserFollowing(ctx context.Context, userID string) ([]UserFollows, error) {
	if mockDB != nil {
		return mockDB.GetUserFollowing(ctx, userID)
	}

	// Query to find all users that the specified user follows
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		KeyConditionExpression: aws.String("#pk = :pkValue AND begins_with(#sk, :skPrefix)"),
		ExpressionAttributeNames: map[string]string{
			"#pk": PKField,
			"#sk": SKField,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pkValue":  &types.AttributeValueMemberS{Value: UserPrefix + userID},
			":skPrefix": &types.AttributeValueMemberS{Value: UserFollowsPrefix},
		},
	}

	result, err := db.client.Query(ctx, input)
	if err != nil {
		return nil, err
	}

	var following []UserFollows
	err = attributevalue.UnmarshalListOfMaps(result.Items, &following)
	if err != nil {
		return nil, err
	}

	return following, nil
}

// CountUserFollowers returns the number of followers for a specific user (count only)
func (db *Database) CountUserFollowers(ctx context.Context, userID string) (int32, error) {
	if mockDB != nil {
		return mockDB.CountUserFollowers(ctx, userID)
	}
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		IndexName:              aws.String("EntityTypeIndex"),
		KeyConditionExpression: aws.String("#et = :entityType"),
		ExpressionAttributeNames: map[string]string{
			"#et": EntityType,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":entityType": &types.AttributeValueMemberS{Value: "USER_FOLLOWS"},
		},
		FilterExpression: aws.String("#followedID = :followedID"),
		Select:           types.SelectCount,
	}
	input.ExpressionAttributeNames["#followedID"] = "FollowedID"
	input.ExpressionAttributeValues[":followedID"] = &types.AttributeValueMemberS{Value: userID}
	res, err := db.client.Query(ctx, input)
	if err != nil {
		return -1, err
	}
	return res.Count, nil
}

// CountUserFollowing returns the number of users a specific user is following (count only)
func (db *Database) CountUserFollowing(ctx context.Context, userID string) (int32, error) {
	if mockDB != nil {
		return mockDB.CountUserFollowing(ctx, userID)
	}
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		KeyConditionExpression: aws.String("#pk = :pkValue AND begins_with(#sk, :skPrefix)"),
		ExpressionAttributeNames: map[string]string{
			"#pk": PKField,
			"#sk": SKField,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pkValue":  &types.AttributeValueMemberS{Value: UserPrefix + userID},
			":skPrefix": &types.AttributeValueMemberS{Value: UserFollowsPrefix},
		},
		Select: types.SelectCount,
	}
	res, err := db.client.Query(ctx, input)
	if err != nil {
		return -1, err
	}
	return res.Count, nil
}

// CreateGame creates a new game in a league season
func (db *Database) CreateGame(ctx context.Context, game *Game) error {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.MockCreateGame(ctx, game)
	}

	// Validate that the LeagueSeasonID is provided
	if game.LeagueSeasonID == "" {
		return fmt.Errorf("LeagueSeasonID is required for creating a game")
	}

	// Extract LeagueID from LeagueSeasonID (assuming format: leagueID#seasonID)
	parts := strings.Split(game.LeagueSeasonID, "#")
	if len(parts) != 2 {
		return fmt.Errorf("invalid LeagueSeasonID format: %s", game.LeagueSeasonID)
	}
	leagueID := parts[0]
	seasonID := parts[1]

	// Check if the LeagueSeason exists
	_, err := db.GetLeagueSeasonByID(ctx, leagueID, seasonID)
	if err != nil {
		return fmt.Errorf("league season with ID %s not found: %w", game.LeagueSeasonID, err)
	}

	// Check if the HomeTeam exists
	_, err = db.GetTeamByID(ctx, game.HomeTeamID)
	if err != nil {
		return fmt.Errorf("home team with ID %s not found: %w", game.HomeTeamID, err)
	}

	// Check if the AwayTeam exists
	_, err = db.GetTeamByID(ctx, game.AwayTeamID)
	if err != nil {
		return fmt.Errorf("away team with ID %s not found: %w", game.AwayTeamID, err)
	}

	item, err := attributevalue.MarshalMap(game)
	if err != nil {
		return err
	}

	input := &dynamodb.PutItemInput{
		TableName: aws.String(TableName),
		Item: map[string]types.AttributeValue{
			PKField:    &types.AttributeValueMemberS{Value: LeaguePrefix + leagueID + "#SEASON#" + seasonID},
			SKField:    &types.AttributeValueMemberS{Value: GamePrefix + game.ID},
			EntityType: &types.AttributeValueMemberS{Value: "GAME"},
		},
	}
	for k, v := range item {
		input.Item[k] = v
	}

	_, err = db.client.PutItem(ctx, input)
	return err
}

// GetGameByID retrieves a game by its ID and league season ID
func (db *Database) GetGameByID(ctx context.Context, leagueID string, seasonID string, gameID string) (*Game, error) {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.MockGetGameByID(ctx, leagueID, seasonID, gameID)
	}

	input := &dynamodb.GetItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: LeaguePrefix + leagueID + "#SEASON#" + seasonID},
			SKField: &types.AttributeValueMemberS{Value: GamePrefix + gameID},
		},
	}

	result, err := db.client.GetItem(ctx, input)
	if err != nil {
		return nil, err
	}

	if result.Item == nil {
		return nil, nil
	}

	var game Game
	err = attributevalue.UnmarshalMap(result.Item, &game)
	return &game, err
}

type GameKey struct {
	LeagueID string
	SeasonID string
	GameID   string
}

func (k *GameKey) String() string {
	return fmt.Sprintf("%s#%s#%s", k.LeagueID, k.SeasonID, k.GameID)
}

func (db *Database) BulkGetGamesByID(ctx context.Context, gameKeys []GameKey) ([]*Game, []error) {
	// If a mock database is set, use it
	if mockDB != nil {
		return nil, nil
	}

	keys := make([]map[string]types.AttributeValue, 0)

	for _, gameKey := range gameKeys {
		leagueID := gameKey.LeagueID
		seasonID := gameKey.SeasonID
		gameID := gameKey.GameID

		keys = append(keys, map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: LeaguePrefix + leagueID + "#SEASON#" + seasonID},
			SKField: &types.AttributeValueMemberS{Value: GamePrefix + gameID},
		})
	}

	gamesMap := make(map[string]*Game)
	errorsMap := make(map[string]error)

	// DynamoDB BatchGetItem has a limit of 100 items per request
	for i := 0; i < len(keys); i += 100 {
		end := i + 100
		if end > len(keys) {
			end = len(keys)
		}

		batchInput := &dynamodb.BatchGetItemInput{
			RequestItems: map[string]types.KeysAndAttributes{
				TableName: {
					Keys: keys[i:end],
				},
			},
		}

		var unprocessedKeys map[string]types.KeysAndAttributes
		for {
			batchResult, err := db.client.BatchGetItem(ctx, batchInput)
			if err != nil {
				return nil, []error{err}
			}

			if items, ok := batchResult.Responses[TableName]; ok {
				for _, item := range items {
					k := item[PKField].(*types.AttributeValueMemberS).Value + "|" + item[SKField].(*types.AttributeValueMemberS).Value
					game := Game{}
					err = attributevalue.UnmarshalMap(item, &game)
					if err != nil {
						errorsMap[k] = err
					} else {
						gamesMap[k] = &game
					}
				}
			}

			unprocessedKeys = batchResult.UnprocessedKeys
			if len(unprocessedKeys) == 0 {
				break
			}

			// Retry unprocessed keys
			batchInput.RequestItems = unprocessedKeys
		}
	}

	games := make([]*Game, 0)
	errors := make([]error, 0)
	for _, item := range keys {
		k := item[PKField].(*types.AttributeValueMemberS).Value + "|" + item[SKField].(*types.AttributeValueMemberS).Value
		games = append(games, gamesMap[k])
		errors = append(errors, errorsMap[k])
	}

	return games, errors
}

// UpdateGame updates an existing game
func (db *Database) UpdateGame(ctx context.Context, game *Game) error {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.MockUpdateGame(ctx, game)
	}

	// Validate that the LeagueSeasonID is provided
	if game.LeagueSeasonID == "" {
		return fmt.Errorf("LeagueSeasonID is required for updating a game")
	}

	// Extract LeagueID from LeagueSeasonID (assuming format: leagueID#seasonID)
	parts := strings.Split(game.LeagueSeasonID, "#")
	if len(parts) != 2 {
		return fmt.Errorf("invalid LeagueSeasonID format: %s", game.LeagueSeasonID)
	}
	leagueID := parts[0]
	seasonID := parts[1]

	// Check if the LeagueSeason exists
	_, err := db.GetLeagueSeasonByID(ctx, leagueID, seasonID)
	if err != nil {
		return fmt.Errorf("league season with ID %s not found: %w", game.LeagueSeasonID, err)
	}

	// Check if the HomeTeam exists
	_, err = db.GetTeamByID(ctx, game.HomeTeamID)
	if err != nil {
		return fmt.Errorf("home team with ID %s not found: %w", game.HomeTeamID, err)
	}

	// Check if the AwayTeam exists
	_, err = db.GetTeamByID(ctx, game.AwayTeamID)
	if err != nil {
		return fmt.Errorf("away team with ID %s not found: %w", game.AwayTeamID, err)
	}

	item, err := attributevalue.MarshalMap(game)
	if err != nil {
		return err
	}

	input := &dynamodb.UpdateItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: LeaguePrefix + leagueID + "#SEASON#" + seasonID},
			SKField: &types.AttributeValueMemberS{Value: GamePrefix + game.ID},
		},
		UpdateExpression: aws.String("SET #date = :date, #homeTeamID = :homeTeamID, #awayTeamID = :awayTeamID, #location = :location, #homeScore = :homeScore, #awayScore = :awayScore, #status = :status"),
		ExpressionAttributeNames: map[string]string{
			"#date":       "Date",
			"#homeTeamID": "HomeTeamID",
			"#awayTeamID": "AwayTeamID",
			"#location":   "Location",
			"#homeScore":  "HomeScore",
			"#awayScore":  "AwayScore",
			"#status":     "Status",
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":date":       item["Date"],
			":homeTeamID": item["HomeTeamID"],
			":awayTeamID": item["AwayTeamID"],
			":location":   item["Location"],
			":homeScore":  item["HomeScore"],
			":awayScore":  item["AwayScore"],
			":status":     item["Status"],
		},
	}

	_, err = db.client.UpdateItem(ctx, input)
	return err
}

// DeleteGame deletes a game
func (db *Database) DeleteGame(ctx context.Context, leagueID string, seasonID string, gameID string) error {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.MockDeleteGame(ctx, leagueID, seasonID, gameID)
	}

	input := &dynamodb.DeleteItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: LeaguePrefix + leagueID + "#SEASON#" + seasonID},
			SKField: &types.AttributeValueMemberS{Value: GamePrefix + gameID},
		},
	}

	_, err := db.client.DeleteItem(ctx, input)
	return err
}

// GetGamesByLeagueSeason retrieves games for a specific league season with pagination
func (db *Database) GetGamesByLeagueSeason(ctx context.Context, leagueID string, seasonID string, startTime *time.Time, endTime *time.Time, teamFilter map[string]bool, pagination *PaginationParams) (PaginatedResult[Game], error) {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.MockGetGamesByLeagueSeason(ctx, leagueID, seasonID, startTime, endTime, teamFilter, pagination)
	}

	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		KeyConditionExpression: aws.String("#pk = :pkValue AND begins_with(#sk, :skPrefix)"),
		ExpressionAttributeNames: map[string]string{
			"#pk": PKField,
			"#sk": SKField,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pkValue":  &types.AttributeValueMemberS{Value: LeaguePrefix + leagueID + "#SEASON#" + seasonID},
			":skPrefix": &types.AttributeValueMemberS{Value: GamePrefix},
		},
	}

	// Apply pagination parameters if provided
	limit := 20
	if pagination != nil {
		if pagination.Limit > 0 {
			limit = pagination.Limit
			input.Limit = aws.Int32(int32(pagination.Limit))
		} else if pagination.Limit == -1 {
			limit = -1
			input.Limit = aws.Int32(10000)
		}
		if pagination.NextToken != nil {
			input.ExclusiveStartKey = pagination.NextToken
		}
	}

	iter, err := util.NewQueryProcessorIterator(ctx, db.client, input, theGameMapper)
	if err != nil {
		return PaginatedResult[Game]{}, err
	}

	pages, err := util.NewPaginatorIterator(iter, func(game Game) bool {
		matchesTeam := len(teamFilter) == 0 || teamFilter[game.HomeTeamID] || teamFilter[game.AwayTeamID]
		matchesTimeInterval := (startTime == nil || !game.Date.Before(*startTime)) && (endTime == nil || !game.Date.After(*endTime))

		return matchesTeam && matchesTimeInterval
	}, limit)
	if err != nil {
		return PaginatedResult[Game]{}, err
	}

	page, nextToken, err := pages.Next(ctx)

	// Create the paginated result
	paginatedResult := PaginatedResult[Game]{
		Items:     page,
		NextToken: nextToken,
	}

	return paginatedResult, nil
}

type gameMapper struct{}

func (g gameMapper) MapItem(item map[string]types.AttributeValue) (Game, error) {
	var game Game
	err := attributevalue.UnmarshalMap(item, &game)
	return game, err
}

var theGameMapper = gameMapper{}

// SearchGamesByTimeInterval searches for games across all league seasons within a time interval with pagination
// NOTE: This function requires a GSI named "EntityTypeDateIndex" with:
//   - Partition key: EntityType
//   - Sort key: Date
//
// This index must be created in the DynamoDB table to enable efficient time-based queries.
func (db *Database) SearchGamesByTimeInterval(ctx context.Context, startTime *time.Time, endTime *time.Time, teamFilter map[string]bool, pagination *PaginationParams, order Order) (PaginatedResult[Game], error) {
	return db.SearchGamesByTimeIntervalAndSeason(ctx, startTime, endTime, teamFilter, nil, nil, pagination, order)
}

func (db *Database) SearchGamesByTimeIntervalAndSeason(ctx context.Context, startTime *time.Time, endTime *time.Time, teamFilter map[string]bool, leagueId *string, statusIn []GameStatus, pagination *PaginationParams, order Order) (PaginatedResult[Game], error) {
	// If a mock database is set, use it
	if mockDB != nil {
		// Use the mock's in-memory implementation
		return mockDB.SearchGamesByTimeInterval(ctx, startTime, endTime, teamFilter, pagination)
	}

	scanForward := order == ASC
	// Use the EntityTypeDateIndex GSI to find games within a time interval
	input := &dynamodb.QueryInput{
		TableName: aws.String(TableName),
		IndexName: aws.String("EntityTypeDateIndex"),
		ExpressionAttributeNames: map[string]string{
			"#et": EntityType,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":entityType": &types.AttributeValueMemberS{Value: "GAME"},
		},
		ScanIndexForward: &scanForward,
	}

	keyConditionExpression := "#et = :entityType"

	// Add date range conditions if provided

	if startTime != nil && endTime != nil {
		input.ExpressionAttributeNames["#date"] = "Date"
		keyConditionExpression += " AND #date BETWEEN :startDate AND :endDate"
		input.ExpressionAttributeValues[":startDate"] = &types.AttributeValueMemberS{Value: startTime.Format(time.RFC3339)}
		input.ExpressionAttributeValues[":endDate"] = &types.AttributeValueMemberS{Value: endTime.Format(time.RFC3339)}
	} else if startTime != nil {
		input.ExpressionAttributeNames["#date"] = "Date"
		keyConditionExpression += " AND #date >= :startDate"
		input.ExpressionAttributeValues[":startDate"] = &types.AttributeValueMemberS{Value: startTime.Format(time.RFC3339)}
	} else if endTime != nil {
		input.ExpressionAttributeNames["#date"] = "Date"
		keyConditionExpression += " AND #date <= :endDate"
		input.ExpressionAttributeValues[":endDate"] = &types.AttributeValueMemberS{Value: endTime.Format(time.RFC3339)}
	}

	input.KeyConditionExpression = &keyConditionExpression

	// Apply pagination parameters if provided
	limit := 20
	if pagination != nil {
		if pagination.Limit > 0 {
			limit = pagination.Limit
			// The actual pages shouldn't be less than 100, so that we minimize the number of read requests
			l := pagination.Limit
			if l < 100 {
				l = 100
			}
			input.Limit = aws.Int32(int32(l))
		} else if pagination.Limit == -1 {
			input.Limit = aws.Int32(10000)
			limit = -1
		}
		if pagination.NextToken != nil {
			input.ExclusiveStartKey = pagination.NextToken
		}
	}

	// Add team filter if provided

	var andedExpr []string
	if len(teamFilter) > 0 {
		var teamIDs []string
		for teamID := range teamFilter {
			teamIDs = append(teamIDs, teamID)
		}

		var filterExpressions []string
		for i, teamID := range teamIDs {
			paramName := fmt.Sprintf(":team%d", i)
			filterExpressions = append(filterExpressions, fmt.Sprintf("HomeTeamID = %s OR AwayTeamID = %s", paramName, paramName))
			input.ExpressionAttributeValues[paramName] = &types.AttributeValueMemberS{Value: teamID}
		}

		if len(filterExpressions) > 0 {
			andedExpr = append(andedExpr, "("+strings.Join(filterExpressions, " OR ")+")")
		}
	}

	if len(statusIn) > 0 {

		var filterExpressions []string
		input.ExpressionAttributeNames["#st"] = "Status"
		for i, status := range statusIn {
			paramName := fmt.Sprintf(":st%d", i)
			filterExpressions = append(filterExpressions, fmt.Sprintf("#st = %s", paramName))
			input.ExpressionAttributeValues[paramName] = &types.AttributeValueMemberS{Value: string(status)}
		}

		if len(filterExpressions) > 0 {
			andedExpr = append(andedExpr, "("+strings.Join(filterExpressions, " OR ")+")")
		}
	}

	if leagueId != nil {
		andedExpr = append(andedExpr, "begins_with(#ls, :lsid)")
		input.ExpressionAttributeNames["#ls"] = "LeagueSeasonID"
		input.ExpressionAttributeValues[":lsid"] = &types.AttributeValueMemberS{Value: *leagueId}
	}

	if andedExpr != nil && len(andedExpr) > 0 {
		input.FilterExpression = aws.String(strings.Join(andedExpr, " AND "))
	}

	page, nextToken, err := util.GetOnePage(ctx, db.client, input, theGameMapper, nil, limit)
	if err != nil {
		return PaginatedResult[Game]{}, err
	}

	return PaginatedResult[Game]{
		Items:     page,
		NextToken: nextToken,
	}, nil
}

func (db *Database) GamesStatsByTimeInterval(ctx context.Context, tz *time.Location, startTime *time.Time, endTime *time.Time, teamFilter map[string]bool, leagueId *string) (map[string]int, error) {
	// Go through all the games and create a stat
	// If a mock database is set, use it
	if mockDB != nil {
		return nil, nil
	}

	// Use the EntityTypeDateIndex GSI to find games within a time interval
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		IndexName:              aws.String("EntityTypeDateIndex"),
		KeyConditionExpression: aws.String("#et = :entityType"),
		ExpressionAttributeNames: map[string]string{
			"#et": EntityType,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":entityType": &types.AttributeValueMemberS{Value: "GAME"},
		},
	}

	// Add date range conditions if provided
	if startTime != nil || endTime != nil {
		input.ExpressionAttributeNames["#date"] = "Date"

		if startTime != nil && endTime != nil {
			input.KeyConditionExpression = aws.String("#et = :entityType AND #date BETWEEN :startDate AND :endDate")
			input.ExpressionAttributeValues[":startDate"] = &types.AttributeValueMemberS{Value: startTime.Format(time.RFC3339)}
			input.ExpressionAttributeValues[":endDate"] = &types.AttributeValueMemberS{Value: endTime.Format(time.RFC3339)}
		} else if startTime != nil {
			input.KeyConditionExpression = aws.String("#et = :entityType AND #date >= :startDate")
			input.ExpressionAttributeValues[":startDate"] = &types.AttributeValueMemberS{Value: startTime.Format(time.RFC3339)}
		} else if endTime != nil {
			input.KeyConditionExpression = aws.String("#et = :entityType AND #date <= :endDate")
			input.ExpressionAttributeValues[":endDate"] = &types.AttributeValueMemberS{Value: endTime.Format(time.RFC3339)}
		}
	}

	// Apply pagination parameters if provided

	// Add team filter if provided
	if len(teamFilter) > 0 {
		var teamIDs []string
		for teamID := range teamFilter {
			teamIDs = append(teamIDs, teamID)
		}

		var filterExpressions []string
		for i, teamID := range teamIDs {
			paramName := fmt.Sprintf(":team%d", i)
			filterExpressions = append(filterExpressions, fmt.Sprintf("HomeTeamID = %s OR AwayTeamID = %s", paramName, paramName))
			input.ExpressionAttributeValues[paramName] = &types.AttributeValueMemberS{Value: teamID}
		}

		if len(filterExpressions) > 0 {
			filterExpr := "(" + strings.Join(filterExpressions, " OR ") + ")"
			input.FilterExpression = aws.String(filterExpr)
		}
	}

	if leagueId != nil {
		filterExpr := ""
		if input.FilterExpression != nil {
			filterExpr = *input.FilterExpression + " AND "
		}
		filterExpr += "begins_with(#ls, :lsid)"
		input.FilterExpression = &filterExpr
		input.ExpressionAttributeNames["#ls"] = "LeagueSeasonID"
		input.ExpressionAttributeValues[":lsid"] = &types.AttributeValueMemberS{Value: *leagueId}
	}

	res := make(map[string]int)

	err := util.ConsumeQuery(ctx, db.client, input, theGameMapper, nil, func(g Game) error {
		d := g.Date.In(tz)
		month := d.Month()
		year := d.Year()
		k := fmt.Sprintf("%04d-%02d", year, month)
		count, ok := res[k]
		if !ok {
			count = 1
		} else {
			count += 1
		}
		res[k] = count
		return nil
	})
	if err != nil {
		return nil, err
	}

	return res, nil
}

// SearchGamesByCombinedCriteria searches for games by combining multiple criteria with pagination
func (db *Database) SearchGamesByCombinedCriteria(ctx context.Context, leagueID *string, seasonID string, teamID []string, startTime *time.Time, endTime *time.Time, pagination *PaginationParams, order Order) (PaginatedResult[Game], error) {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.MockSearchGamesByCombinedCriteria(ctx, *leagueID, seasonID, teamID, startTime, endTime, pagination)
	}

	var allGames []Game
	var nextToken map[string]types.AttributeValue

	teamFilter := make(map[string]bool)
	for _, team := range teamID {
		teamFilter[team] = true
	}

	// If leagueID and seasonID are provided, search by league season
	if leagueID != nil && seasonID != "" {
		// Get games with pagination
		result, err := db.GetGamesByLeagueSeason(ctx, *leagueID, seasonID, startTime, endTime, teamFilter, pagination)
		if err != nil {
			return PaginatedResult[Game]{}, err
		}
		allGames = result.Items
		nextToken = result.NextToken
	} else {
		// Otherwise, get all games
		result, err := db.SearchGamesByTimeInterval(ctx, startTime, endTime, teamFilter, pagination, order)
		if err != nil {
			return PaginatedResult[Game]{}, err
		}
		allGames = result.Items
		nextToken = result.NextToken
	}

	// Create the paginated result
	return PaginatedResult[Game]{
		Items:     allGames,
		NextToken: nextToken,
	}, nil
}

// AddGameToUserFavorites adds a game to a user's favorite games
func (db *Database) AddGameToUserFavorites(ctx context.Context, userID string, gameID string) error {
	if mockDB != nil {
		return mockDB.AddGameToUserFavorites(ctx, userID, gameID)
	}

	// Extract leagueID and seasonID from gameID (assuming format: leagueID#seasonID#gameID)
	parts := strings.Split(gameID, "#")
	if len(parts) != 3 {
		return fmt.Errorf("invalid gameID format: %s", gameID)
	}
	leagueID := parts[0]
	seasonID := parts[1]
	actualGameID := parts[2]

	// First, check if the game exists
	game, err := db.GetGameByID(ctx, leagueID, seasonID, actualGameID)
	if err != nil {
		return err
	}
	if game == nil {
		return fmt.Errorf("game with ID %s not found", gameID)
	}

	// Create a new UserFavoriteGame
	favoriteGame := UserFavoriteGame{
		UserID: userID,
		GameID: gameID,
	}

	// Marshal the favorite game
	item, err := attributevalue.MarshalMap(favoriteGame)
	if err != nil {
		return err
	}

	// Add the favorite game to the user's favorites
	input := &dynamodb.PutItemInput{
		TableName: aws.String(TableName),
		Item: map[string]types.AttributeValue{
			PKField:    &types.AttributeValueMemberS{Value: UserPrefix + userID},
			SKField:    &types.AttributeValueMemberS{Value: UserFavoriteGamePrefix + gameID},
			EntityType: &types.AttributeValueMemberS{Value: "USER_FAVORITE_GAME"},
		},
	}
	for k, v := range item {
		input.Item[k] = v
	}

	_, err = db.client.PutItem(ctx, input)
	return err
}

// RemoveGameFromUserFavorites removes a game from a user's favorite games
func (db *Database) RemoveGameFromUserFavorites(ctx context.Context, userID string, gameID string) error {
	if mockDB != nil {
		return mockDB.RemoveGameFromUserFavorites(ctx, userID, gameID)
	}

	// Delete the favorite game from the user's favorites
	input := &dynamodb.DeleteItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: UserPrefix + userID},
			SKField: &types.AttributeValueMemberS{Value: UserFavoriteGamePrefix + gameID},
		},
	}

	_, err := db.client.DeleteItem(ctx, input)
	return err
}

// IsUserFavoriteGame checks if a game is a favorite for a user
func (db *Database) IsUserFavoriteGame(ctx context.Context, userID string, gameID string) (bool, error) {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.IsUserFavoriteGame(ctx, userID, gameID)
	}

	input := &dynamodb.GetItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: UserPrefix + userID},
			SKField: &types.AttributeValueMemberS{Value: UserFavoriteGamePrefix + gameID},
		},
	}

	result, err := db.client.GetItem(ctx, input)
	if err != nil {
		return false, err
	}

	return result.Item != nil, nil
}

// GetUserFavoriteGamesMap given a user id, retrive a map from favorite full game ids to true
func (db *Database) GetUserFavoriteGamesMap(ctx context.Context, userID string) (map[string]bool, error) {
	// If a mock database is set, use it
	if mockDB != nil {
		return make(map[string]bool), nil
	}

	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		KeyConditionExpression: aws.String("#pk = :pkValue AND begins_with(#sk, :skPrefix)"),
		ExpressionAttributeNames: map[string]string{
			"#pk": PKField,
			"#sk": SKField,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pkValue":  &types.AttributeValueMemberS{Value: UserPrefix + userID},
			":skPrefix": &types.AttributeValueMemberS{Value: UserFavoriteGamePrefix},
		},
	}

	result, err := db.client.Query(ctx, input)
	if err != nil {
		return nil, err
	}

	var favoriteGames []UserFavoriteGame
	err = attributevalue.UnmarshalListOfMaps(result.Items, &favoriteGames)
	if err != nil {
		return nil, err
	}

	// Create map of game IDs to true
	favoriteGamesMap := make(map[string]bool)
	for _, favoriteGame := range favoriteGames {
		favoriteGamesMap[favoriteGame.GameID] = true
	}

	return favoriteGamesMap, nil
}

// GetUserFavoriteGames retrieves all favorite games for a user
func (db *Database) GetUserFavoriteGames(ctx context.Context, userID string, pagination *PaginationParams) (PaginatedResult[Game], error) {
	// If a mock database is set, use it
	if mockDB != nil {
		return mockDB.GetUserFavoriteGames(ctx, userID, pagination)
	}

	// First, get the user's favorite game IDs
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		KeyConditionExpression: aws.String("#pk = :pkValue AND begins_with(#sk, :skPrefix)"),
		ExpressionAttributeNames: map[string]string{
			"#pk": PKField,
			"#sk": SKField,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pkValue":  &types.AttributeValueMemberS{Value: UserPrefix + userID},
			":skPrefix": &types.AttributeValueMemberS{Value: UserFavoriteGamePrefix},
		},
	}

	// Apply pagination parameters if provided
	if pagination != nil {
		if pagination.Limit > 0 {
			input.Limit = aws.Int32(int32(pagination.Limit))
		}
		if pagination.NextToken != nil {
			input.ExclusiveStartKey = pagination.NextToken
		}
	}

	result, err := db.client.Query(ctx, input)
	if err != nil {
		return PaginatedResult[Game]{}, err
	}

	// Extract the game IDs from the result
	var favoriteGames []UserFavoriteGame
	err = attributevalue.UnmarshalListOfMaps(result.Items, &favoriteGames)
	if err != nil {
		return PaginatedResult[Game]{}, err
	}

	// If no favorite games, return empty slice
	if len(favoriteGames) == 0 {
		return PaginatedResult[Game]{
			Items:     []Game{},
			NextToken: nil,
		}, nil
	}

	// For each favorite game, get the game details
	var games []Game
	for _, favoriteGame := range favoriteGames {
		// Extract leagueID, seasonID, and gameID from the GameID
		parts := strings.Split(favoriteGame.GameID, "#")
		if len(parts) != 3 {
			// Skip invalid game IDs
			continue
		}
		leagueID := parts[0]
		seasonID := parts[1]
		gameID := parts[2]

		// Get the game details
		game, err := db.GetGameByID(ctx, leagueID, seasonID, gameID)
		if err != nil {
			// Log the error but continue with other games
			log.Ctx(ctx).Error().Msgf("Error getting game %s: %v", favoriteGame.GameID, err)
			continue
		}
		if game != nil {
			games = append(games, *game)
		} else {
			// If the game doesn't exist anymore, remove it from the user's favorites
			err = db.RemoveGameFromUserFavorites(ctx, userID, favoriteGame.GameID)
			if err != nil {
				// Log the error but continue with other games
				log.Ctx(ctx).Error().Msgf("Error removing game %s from favorites: %v", favoriteGame.GameID, err)
			}
		}
	}

	// Create the paginated result
	return PaginatedResult[Game]{
		Items:     games,
		NextToken: result.LastEvaluatedKey,
	}, nil
}

type Order string

const (
	ASC = Order("ASC")
	DES = Order("DES")
)
