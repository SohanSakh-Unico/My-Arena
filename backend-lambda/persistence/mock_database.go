package persistence

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// MockDatabase is a mock implementation of the Database struct for testing
type MockDatabase struct {
	// Mock data
	Leagues           []League
	LeagueSeasons     []LeagueSeason
	Teams             []Team
	TeamLeagueSeasons []TeamLeagueSeason
	UserFavorites     map[string][]Team
	UserSettings      map[string]UserSettings
	UserFollows       map[string]map[string]UserFollows // Map of followerID -> followedID -> UserFollows
	Games             []Game
	UserFavoriteGames map[string][]Game      // Map of userID -> favorite games
	UserPlaces        map[string][]UserPlace // Map of userID -> places
	GamePosts         map[string][]GamePost  // Map of userID -> game posts

	// Function mocks to allow customizing behavior in tests
	MockBulkGetTeamByID                          func(ctx context.Context, teamIDs []string) (map[string]*Team, error)
	MockCountUserFollowers                       func(ctx context.Context, userID string) (int32, error)
	MockCountUserFollowing                       func(ctx context.Context, userID string) (int32, error)
	MockListLeagues                              func(ctx context.Context, sortByName bool, namePrefix string) ([]League, error)
	MockGetLeagueByID                            func(ctx context.Context, id string) (*League, error)
	MockGetLeagueSeasons                         func(ctx context.Context, leagueID string) ([]LeagueSeason, error)
	MockGetLeagueSeasonByID                      func(ctx context.Context, leagueID string, seasonID string) (*LeagueSeason, error)
	MockCreateLeagueSeason                       func(ctx context.Context, season *LeagueSeason) error
	MockUpdateLeagueSeason                       func(ctx context.Context, season *LeagueSeason) error
	MockDeleteLeagueSeason                       func(ctx context.Context, leagueID string, seasonID string) error
	MockAddTeamToLeagueSeason                    func(ctx context.Context, teamID string, leagueID string, seasonID string) error
	MockRemoveTeamFromLeagueSeason               func(ctx context.Context, teamID string, leagueID string, seasonID string) error
	MockGetTeamsByLeagueSeasonID                 func(ctx context.Context, leagueID string, seasonID string, sortByName bool, namePrefix string) ([]Team, error)
	MockGetTeamsByLeagueID                       func(ctx context.Context, leagueID string, sortByName bool, namePrefix string) ([]Team, error)
	MockGetTeamByID                              func(ctx context.Context, teamID string) (*Team, error)
	MockIsUserFavoriteTeam                       func(ctx context.Context, userID string, leagueID string, teamID string) (bool, error)
	MockGetUserFavoriteTeams                     func(ctx context.Context, userID string) ([]Team, error)
	MockCreateLeague                             func(ctx context.Context, league *League) error
	MockUpdateLeague                             func(ctx context.Context, league *League) error
	MockDeleteLeague                             func(ctx context.Context, id string) error
	MockCreateTeam                               func(ctx context.Context, team *Team) error
	MockUpdateTeam                               func(ctx context.Context, team *Team) error
	MockDeleteTeam                               func(ctx context.Context, teamID string) error
	MockAddTeamToUserFavorites                   func(ctx context.Context, userID string, teamID string) error
	MockRemoveTeamFromUserFavorites              func(ctx context.Context, userID string, teamID string) error
	MockGetOrCreateUserSettings                  func(ctx context.Context, userID string) (*UserSettings, error)
	MockCreateUserSettings                       func(ctx context.Context, userSettings *UserSettings) error
	MockUpdateUserSettings                       func(ctx context.Context, userSettings *UserSettings) error
	MockFollowUser                               func(ctx context.Context, followerID string, followedID string) error
	MockUnfollowUser                             func(ctx context.Context, followerID string, followedID string) error
	MockIsUserFollowing                          func(ctx context.Context, followerID string, followedID string) (bool, error)
	MockGetUserFollowers                         func(ctx context.Context, userID string) ([]UserFollows, error)
	MockGetUserFollowing                         func(ctx context.Context, userID string) ([]UserFollows, error)
	MockCreateGame                               func(ctx context.Context, game *Game) error
	MockGetGameByID                              func(ctx context.Context, leagueID string, seasonID string, gameID string) (*Game, error)
	MockUpdateGame                               func(ctx context.Context, game *Game) error
	MockDeleteGame                               func(ctx context.Context, leagueID string, seasonID string, gameID string) error
	MockGetGamesByLeagueSeason                   func(ctx context.Context, leagueID string, seasonID string, startTime *time.Time, endTime *time.Time, teamFilter map[string]bool, pagination *PaginationParams) (PaginatedResult[Game], error)
	MockSearchGamesByLeagueSeasonAndTimeInterval func(ctx context.Context, leagueID string, seasonID string, startTime *time.Time, endTime *time.Time, pagination *PaginationParams) (PaginatedResult[Game], error)
	MockSearchGamesByTimeInterval                func(ctx context.Context, startTime *time.Time, endTime *time.Time, teamFilter map[string]bool, pagination *PaginationParams) (PaginatedResult[Game], error)
	MockSearchGamesByTeam                        func(ctx context.Context, teamID string, pagination *PaginationParams) (PaginatedResult[Game], error)
	MockSearchGamesByCombinedCriteria            func(ctx context.Context, leagueID string, seasonID string, teamID []string, startTime *time.Time, endTime *time.Time, pagination *PaginationParams) (PaginatedResult[Game], error)
	MockAddGameToUserFavorites                   func(ctx context.Context, userID string, gameID string) error
	MockRemoveGameFromUserFavorites              func(ctx context.Context, userID string, gameID string) error
	MockIsUserFavoriteGame                       func(ctx context.Context, userID string, gameID string) (bool, error)
	MockGetUserFavoriteGames                     func(ctx context.Context, userID string, pagination *PaginationParams) (PaginatedResult[Game], error)
	MockUpsertUserPlace                          func(ctx context.Context, userPlace *UserPlace) error
	MockGetUserPlaceByID                         func(ctx context.Context, userId string, placeId string) (*UserPlace, error)
	MockDeleteUserPlace                          func(ctx context.Context, userId string, placeId string) error
	MockSearchPlacesByUser                       func(ctx context.Context, userId string) ([]UserPlace, error)
	MockSearchPlacesByUserOrderedByLastTimeUsed  func(ctx context.Context, userId string) ([]UserPlace, error)
	MockBulkUpsertUserPlaces                     func(ctx context.Context, userId string, userPlaces []UserPlace) error
}

// NewMockDatabase creates a new MockDatabase with default implementations
func NewMockDatabase() *MockDatabase {
	return &MockDatabase{
		Leagues:           []League{},
		LeagueSeasons:     []LeagueSeason{},
		Teams:             []Team{},
		TeamLeagueSeasons: []TeamLeagueSeason{},
		UserFavorites:     make(map[string][]Team),
		UserSettings:      make(map[string]UserSettings),
		UserFollows:       make(map[string]map[string]UserFollows),
		Games:             []Game{},
		UserFavoriteGames: make(map[string][]Game),
		UserPlaces:        make(map[string][]UserPlace),
		GamePosts:         make(map[string][]GamePost),
	}
}

// ListLeagues implements the Database.ListLeagues method
func (m *MockDatabase) ListLeagues(ctx context.Context, sortByName bool, namePrefix string) ([]League, error) {
	if m.MockListLeagues != nil {
		return m.MockListLeagues(ctx, sortByName, namePrefix)
	}
	return m.Leagues, nil
}

// GetLeagueByID implements the Database.GetLeagueByID method
func (m *MockDatabase) GetLeagueByID(ctx context.Context, id string) (*League, error) {
	if m.MockGetLeagueByID != nil {
		return m.MockGetLeagueByID(ctx, id)
	}
	for _, league := range m.Leagues {
		if league.ID == id {
			return &league, nil
		}
	}
	return nil, nil
}

// GetTeamsByLeagueID implements the Database.GetTeamsByLeagueID method
func (m *MockDatabase) GetTeamsByLeagueID(ctx context.Context, leagueID string, sortByName bool, namePrefix string) ([]Team, error) {
	if m.MockGetTeamsByLeagueID != nil {
		return m.MockGetTeamsByLeagueID(ctx, leagueID, sortByName, namePrefix)
	}
	// With the new data model, we need to implement this using TeamLeagueSeason
	// For now, return all teams as a placeholder
	return m.Teams, nil
}

func (db *MockDatabase) DeleteAllLeagues(ctx context.Context) error {
	db.Leagues = []League{}
	return nil
}

func (db *MockDatabase) DeleteAllTeams(ctx context.Context) error {
	db.Teams = []Team{}
	return nil
}

// GetTeamByID implements the Database.GetTeamByID method
func (m *MockDatabase) GetTeamByID(ctx context.Context, teamID string) (*Team, error) {
	if m.MockGetTeamByID != nil {
		return m.MockGetTeamByID(ctx, teamID)
	}
	for _, team := range m.Teams {
		if team.ID == teamID {
			return &team, nil
		}
	}
	return nil, nil
}

// IsUserFavoriteTeam implements the Database.IsUserFavoriteTeam method
func (m *MockDatabase) IsUserFavoriteTeam(ctx context.Context, userID string, leagueID string, teamID string) (bool, error) {
	if m.MockIsUserFavoriteTeam != nil {
		return m.MockIsUserFavoriteTeam(ctx, userID, leagueID, teamID)
	}
	teams, exists := m.UserFavorites[userID]
	if !exists {
		return false, nil
	}
	for _, team := range teams {
		if team.ID == teamID {
			return true, nil
		}
	}
	return false, nil
}

// GetUserFavoriteTeams implements the Database.GetUserFavoriteTeams method
func (m *MockDatabase) GetUserFavoriteTeams(ctx context.Context, userID string) ([]Team, error) {
	if m.MockGetUserFavoriteTeams != nil {
		return m.MockGetUserFavoriteTeams(ctx, userID)
	}
	teams, exists := m.UserFavorites[userID]
	if !exists {
		return []Team{}, nil
	}
	return teams, nil
}

// CreateLeague implements the Database.CreateLeague method
func (m *MockDatabase) CreateLeague(ctx context.Context, league *League) error {
	if m.MockCreateLeague != nil {
		return m.MockCreateLeague(ctx, league)
	}
	m.Leagues = append(m.Leagues, *league)
	return nil
}

// UpdateLeague implements the Database.UpdateLeague method
func (m *MockDatabase) UpdateLeague(ctx context.Context, league *League) error {
	if m.MockUpdateLeague != nil {
		return m.MockUpdateLeague(ctx, league)
	}
	for i, l := range m.Leagues {
		if l.ID == league.ID {
			m.Leagues[i] = *league
			return nil
		}
	}
	return nil
}

// DeleteLeague implements the Database.DeleteLeague method
func (m *MockDatabase) DeleteLeague(ctx context.Context, id string) error {
	if m.MockDeleteLeague != nil {
		return m.MockDeleteLeague(ctx, id)
	}
	for i, league := range m.Leagues {
		if league.ID == id {
			m.Leagues = append(m.Leagues[:i], m.Leagues[i+1:]...)
			return nil
		}
	}
	return nil
}

// CreateTeam implements the Database.CreateTeam method
func (m *MockDatabase) CreateTeam(ctx context.Context, team *Team) error {
	if m.MockCreateTeam != nil {
		return m.MockCreateTeam(ctx, team)
	}
	m.Teams = append(m.Teams, *team)
	return nil
}

// UpdateTeam implements the Database.UpdateTeam method
func (m *MockDatabase) UpdateTeam(ctx context.Context, team *Team) error {
	if m.MockUpdateTeam != nil {
		return m.MockUpdateTeam(ctx, team)
	}
	for i, t := range m.Teams {
		if t.ID == team.ID {
			m.Teams[i] = *team
			return nil
		}
	}
	return nil
}

// DeleteTeam implements the Database.DeleteTeam method
func (m *MockDatabase) DeleteTeam(ctx context.Context, teamID string) error {
	if m.MockDeleteTeam != nil {
		return m.MockDeleteTeam(ctx, teamID)
	}
	for i, team := range m.Teams {
		if team.ID == teamID {
			m.Teams = append(m.Teams[:i], m.Teams[i+1:]...)
			return nil
		}
	}
	return nil
}

// AddTeamToUserFavorites implements the Database.AddTeamToUserFavorites method
func (m *MockDatabase) AddTeamToUserFavorites(ctx context.Context, userID string, teamID string) error {
	if m.MockAddTeamToUserFavorites != nil {
		return m.MockAddTeamToUserFavorites(ctx, userID, teamID)
	}
	team, _ := m.GetTeamByID(ctx, teamID)
	if team == nil {
		return nil
	}

	if _, exists := m.UserFavorites[userID]; !exists {
		m.UserFavorites[userID] = []Team{}
	}
	m.UserFavorites[userID] = append(m.UserFavorites[userID], *team)
	return nil
}

// RemoveTeamFromUserFavorites implements the Database.RemoveTeamFromUserFavorites method
func (m *MockDatabase) RemoveTeamFromUserFavorites(ctx context.Context, userID string, teamID string) error {
	if m.MockRemoveTeamFromUserFavorites != nil {
		return m.MockRemoveTeamFromUserFavorites(ctx, userID, teamID)
	}
	teams, exists := m.UserFavorites[userID]
	if !exists {
		return nil
	}
	for i, team := range teams {
		if team.ID == teamID {
			m.UserFavorites[userID] = append(teams[:i], teams[i+1:]...)
			return nil
		}
	}
	return nil
}

// GetOrCreateUserSettings implements the Database.GetOrCreateUserSettings method
func (m *MockDatabase) GetOrCreateUserSettings(ctx context.Context, userID string) (*UserSettings, error) {
	if m.MockGetOrCreateUserSettings != nil {
		return m.MockGetOrCreateUserSettings(ctx, userID)
	}
	settings, exists := m.UserSettings[userID]
	if !exists {
		settings = UserSettings{
			UserID:           userID,
			OnboardingStatus: OnboardingStatusInProgress,
		}
		m.UserSettings[userID] = settings
	}
	return &settings, nil
}

// CreateUserSettings implements the Database.CreateUserSettings method
func (m *MockDatabase) CreateUserSettings(ctx context.Context, userSettings *UserSettings) error {
	if m.MockCreateUserSettings != nil {
		return m.MockCreateUserSettings(ctx, userSettings)
	}
	m.UserSettings[userSettings.UserID] = *userSettings
	return nil
}

// UpdateUserSettings implements the Database.UpdateUserSettings method
func (m *MockDatabase) UpdateUserSettings(ctx context.Context, userSettings *UserSettings) error {
	if m.MockUpdateUserSettings != nil {
		return m.MockUpdateUserSettings(ctx, userSettings)
	}
	m.UserSettings[userSettings.UserID] = *userSettings
	return nil
}

// FollowUser implements the Database.FollowUser method
func (m *MockDatabase) FollowUser(ctx context.Context, followerID string, followedID string) error {
	if m.MockFollowUser != nil {
		return m.MockFollowUser(ctx, followerID, followedID)
	}

	// Initialize the map for this follower if it doesn't exist
	if _, exists := m.UserFollows[followerID]; !exists {
		m.UserFollows[followerID] = make(map[string]UserFollows)
	}

	// Create the follow relationship
	m.UserFollows[followerID][followedID] = UserFollows{
		FollowerID: followerID,
		FollowedID: followedID,
		StartDate:  time.Now().Format(time.RFC3339),
	}

	return nil
}

// UnfollowUser implements the Database.UnfollowUser method
func (m *MockDatabase) UnfollowUser(ctx context.Context, followerID string, followedID string) error {
	if m.MockUnfollowUser != nil {
		return m.MockUnfollowUser(ctx, followerID, followedID)
	}

	// Check if the follower exists in the map
	if followedMap, exists := m.UserFollows[followerID]; exists {
		// Delete the followed user from the map
		delete(followedMap, followedID)
	}

	return nil
}

// IsUserFollowing implements the Database.IsUserFollowing method
func (m *MockDatabase) IsUserFollowing(ctx context.Context, followerID string, followedID string) (bool, error) {
	if m.MockIsUserFollowing != nil {
		return m.MockIsUserFollowing(ctx, followerID, followedID)
	}

	// Check if the follower exists in the map
	if followedMap, exists := m.UserFollows[followerID]; exists {
		// Check if the followed user exists in the map
		_, isFollowing := followedMap[followedID]
		return isFollowing, nil
	}

	return false, nil
}

// GetUserFollowers implements the Database.GetUserFollowers method
func (m *MockDatabase) GetUserFollowers(ctx context.Context, userID string) ([]UserFollows, error) {
	if m.MockGetUserFollowers != nil {
		return m.MockGetUserFollowers(ctx, userID)
	}

	var followers []UserFollows

	// Iterate through all followers
	for _, followedMap := range m.UserFollows {
		// Check if this follower is following the specified user
		if userFollow, isFollowing := followedMap[userID]; isFollowing {
			followers = append(followers, userFollow)
		}
	}

	return followers, nil
}

// GetUserFollowing implements the Database.GetUserFollowing method
func (m *MockDatabase) GetUserFollowing(ctx context.Context, userID string) ([]UserFollows, error) {
	if m.MockGetUserFollowing != nil {
		return m.MockGetUserFollowing(ctx, userID)
	}

	var following []UserFollows

	// Check if the user exists in the map
	if followedMap, exists := m.UserFollows[userID]; exists {
		// Collect all users that this user is following
		for _, userFollow := range followedMap {
			following = append(following, userFollow)
		}
	}

	return following, nil
}

// CountUserFollowers implements count of followers for a user
func (m *MockDatabase) CountUserFollowers(ctx context.Context, userID string) (int32, error) {
	if m.MockCountUserFollowers != nil {
		return m.MockCountUserFollowers(ctx, userID)
	}
	var count int32 = 0
	for _, followedMap := range m.UserFollows {
		if _, ok := followedMap[userID]; ok {
			count++
		}
	}
	return count, nil
}

// CountUserFollowing implements count of following for a user
func (m *MockDatabase) CountUserFollowing(ctx context.Context, userID string) (int32, error) {
	if m.MockCountUserFollowing != nil {
		return m.MockCountUserFollowing(ctx, userID)
	}
	var count int32 = 0
	if followedMap, ok := m.UserFollows[userID]; ok {
		count = int32(len(followedMap))
	}
	return count, nil
}

// CreateGame implements the Database.CreateGame method
func (m *MockDatabase) CreateGame(ctx context.Context, game *Game) error {
	if m.MockCreateGame != nil {
		return m.MockCreateGame(ctx, game)
	}
	m.Games = append(m.Games, *game)
	return nil
}

// GetGameByID implements the Database.GetGameByID method
func (m *MockDatabase) GetGameByID(ctx context.Context, leagueID string, seasonID string, gameID string) (*Game, error) {
	if m.MockGetGameByID != nil {
		return m.MockGetGameByID(ctx, leagueID, seasonID, gameID)
	}
	for _, game := range m.Games {
		if game.ID == gameID {
			// Check if the game belongs to the specified league season
			parts := strings.Split(game.LeagueSeasonID, "#")
			if len(parts) == 2 && parts[0] == leagueID && parts[1] == seasonID {
				return &game, nil
			}
		}
	}
	return nil, nil
}

// UpdateGame implements the Database.UpdateGame method
func (m *MockDatabase) UpdateGame(ctx context.Context, game *Game) error {
	if m.MockUpdateGame != nil {
		return m.MockUpdateGame(ctx, game)
	}
	for i, g := range m.Games {
		if g.ID == game.ID {
			// Check if the game belongs to the specified league season
			parts := strings.Split(g.LeagueSeasonID, "#")
			if len(parts) == 2 {
				leagueID := parts[0]
				seasonID := parts[1]
				parts2 := strings.Split(game.LeagueSeasonID, "#")
				if len(parts2) == 2 && parts2[0] == leagueID && parts2[1] == seasonID {
					m.Games[i] = *game
					return nil
				}
			}
		}
	}
	return nil
}

// DeleteGame implements the Database.DeleteGame method
func (m *MockDatabase) DeleteGame(ctx context.Context, leagueID string, seasonID string, gameID string) error {
	if m.MockDeleteGame != nil {
		return m.MockDeleteGame(ctx, leagueID, seasonID, gameID)
	}
	for i, game := range m.Games {
		if game.ID == gameID {
			// Check if the game belongs to the specified league season
			parts := strings.Split(game.LeagueSeasonID, "#")
			if len(parts) == 2 && parts[0] == leagueID && parts[1] == seasonID {
				m.Games = append(m.Games[:i], m.Games[i+1:]...)
				return nil
			}
		}
	}
	return nil
}

// GetGamesByLeagueSeason implements the Database.GetGamesByLeagueSeason method
func (m *MockDatabase) GetGamesByLeagueSeason(ctx context.Context, leagueID string, seasonID string, startTime *time.Time, endTime *time.Time, teamFilter map[string]bool, pagination *PaginationParams) (PaginatedResult[Game], error) {
	if m.MockGetGamesByLeagueSeason != nil {
		return m.MockGetGamesByLeagueSeason(ctx, leagueID, seasonID, startTime, endTime, teamFilter, pagination)
	}
	var games []Game
	for _, game := range m.Games {
		// Check if the game belongs to the specified league season
		parts := strings.Split(game.LeagueSeasonID, "#")
		if len(parts) == 2 && parts[0] == leagueID && parts[1] == seasonID {
			games = append(games, game)
		}
	}

	// Apply pagination if provided
	var paginatedGames []Game
	var nextToken map[string]types.AttributeValue

	if pagination != nil && pagination.Limit > 0 && len(games) > pagination.Limit {
		paginatedGames = games[:pagination.Limit]
		// In a real implementation, we would set the nextToken based on the last evaluated key
		// For the mock, we'll just set a dummy token if there are more items
		if len(games) > pagination.Limit {
			nextToken = map[string]types.AttributeValue{
				"dummy": &types.AttributeValueMemberS{Value: "token"},
			}
		}
	} else {
		paginatedGames = games
	}

	return PaginatedResult[Game]{
		Items:     paginatedGames,
		NextToken: nextToken,
	}, nil
}

// SearchGamesByLeagueSeasonAndTimeInterval implements the Database.SearchGamesByLeagueSeasonAndTimeInterval method
func (m *MockDatabase) SearchGamesByLeagueSeasonAndTimeInterval(ctx context.Context, leagueID string, seasonID string, startTime *time.Time, endTime *time.Time, pagination *PaginationParams) (PaginatedResult[Game], error) {
	if m.MockSearchGamesByLeagueSeasonAndTimeInterval != nil {
		return m.MockSearchGamesByLeagueSeasonAndTimeInterval(ctx, leagueID, seasonID, startTime, endTime, pagination)
	}

	// Get all games for the league season with pagination
	result, err := m.GetGamesByLeagueSeason(ctx, leagueID, seasonID, startTime, endTime, nil, pagination)
	if err != nil {
		return PaginatedResult[Game]{}, err
	}

	// Filter games by time interval
	var filteredGames []Game
	for _, game := range result.Items {
		// Check if the game is within the time interval
		if (startTime == nil || !game.Date.Before(*startTime)) && (endTime == nil || !game.Date.After(*endTime)) {
			filteredGames = append(filteredGames, game)
		}
	}

	// Create the paginated result
	// Note: In a real implementation, we would need to handle pagination more carefully
	// when filtering, as the filtering might reduce the number of items below the limit
	return PaginatedResult[Game]{
		Items:     filteredGames,
		NextToken: result.NextToken,
	}, nil
}

// SearchGamesByTimeInterval implements the Database.SearchGamesByTimeInterval method
func (m *MockDatabase) SearchGamesByTimeInterval(ctx context.Context, startTime *time.Time, endTime *time.Time, teamFilter map[string]bool, pagination *PaginationParams) (PaginatedResult[Game], error) {
	if m.MockSearchGamesByTimeInterval != nil {
		return m.MockSearchGamesByTimeInterval(ctx, startTime, endTime, teamFilter, pagination)
	}

	// Filter games by time interval
	var filteredGames []Game
	for _, game := range m.Games {
		// Check if the game is within the time interval
		matchesTimeInterval := (startTime == nil || !game.Date.Before(*startTime)) && (endTime == nil || !game.Date.After(*endTime))
		// Check if the game matches the team filter
		matchesTeam := len(teamFilter) == 0 || teamFilter[game.HomeTeamID] || teamFilter[game.AwayTeamID]

		if matchesTimeInterval && matchesTeam {
			filteredGames = append(filteredGames, game)
		}
	}

	// Apply pagination if provided
	var paginatedGames []Game
	var nextToken map[string]types.AttributeValue

	if pagination != nil && pagination.Limit > 0 && len(filteredGames) > pagination.Limit {
		paginatedGames = filteredGames[:pagination.Limit]
		// In a real implementation, we would set the nextToken based on the last evaluated key
		// For the mock, we'll just set a dummy token if there are more items
		if len(filteredGames) > pagination.Limit {
			nextToken = map[string]types.AttributeValue{
				"dummy": &types.AttributeValueMemberS{Value: "token"},
			}
		}
	} else {
		paginatedGames = filteredGames
	}

	return PaginatedResult[Game]{
		Items:     paginatedGames,
		NextToken: nextToken,
	}, nil
}

// SearchGamesByTeam implements the Database.SearchGamesByTeam method
func (m *MockDatabase) SearchGamesByTeam(ctx context.Context, teamID string, pagination *PaginationParams) (PaginatedResult[Game], error) {
	if m.MockSearchGamesByTeam != nil {
		return m.MockSearchGamesByTeam(ctx, teamID, pagination)
	}
	var filteredGames []Game
	for _, game := range m.Games {
		// Check if the game involves the team
		if game.HomeTeamID == teamID || game.AwayTeamID == teamID {
			filteredGames = append(filteredGames, game)
		}
	}

	// Apply pagination if provided
	var paginatedGames []Game
	var nextToken map[string]types.AttributeValue

	if pagination != nil && pagination.Limit > 0 && len(filteredGames) > pagination.Limit {
		paginatedGames = filteredGames[:pagination.Limit]
		// In a real implementation, we would set the nextToken based on the last evaluated key
		// For the mock, we'll just set a dummy token if there are more items
		if len(filteredGames) > pagination.Limit {
			nextToken = map[string]types.AttributeValue{
				"dummy": &types.AttributeValueMemberS{Value: "token"},
			}
		}
	} else {
		paginatedGames = filteredGames
	}

	return PaginatedResult[Game]{
		Items:     paginatedGames,
		NextToken: nextToken,
	}, nil
}

// SearchGamesByCombinedCriteria implements the Database.SearchGamesByCombinedCriteria method
func (m *MockDatabase) SearchGamesByCombinedCriteria(ctx context.Context, leagueID string, seasonID string, teamID []string, startTime *time.Time, endTime *time.Time, pagination *PaginationParams) (PaginatedResult[Game], error) {
	if m.MockSearchGamesByCombinedCriteria != nil {
		return m.MockSearchGamesByCombinedCriteria(ctx, leagueID, seasonID, teamID, startTime, endTime, pagination)
	}

	var allGames []Game
	var nextToken map[string]types.AttributeValue
	teamFilter := make(map[string]bool)
	for _, team := range teamID {
		teamFilter[team] = true
	}

	// If leagueID and seasonID are provided, search by league season
	if leagueID != "" && seasonID != "" {
		// Get all games for the league season with pagination
		result, err := m.GetGamesByLeagueSeason(ctx, leagueID, seasonID, startTime, endTime, teamFilter, pagination)
		if err != nil {
			return PaginatedResult[Game]{}, err
		}
		allGames = result.Items
		nextToken = result.NextToken
	} else {
		// Otherwise, use all games
		allGames = m.Games
	}

	// Filter games by criteria
	var filteredGames []Game
	for _, game := range allGames {
		// Check if the game matches all criteria
		matchesTeam := len(teamFilter) == 0 || teamFilter[game.HomeTeamID] || teamFilter[game.AwayTeamID]
		matchesTimeInterval := (startTime == nil || !game.Date.Before(*startTime)) && (endTime == nil || !game.Date.After(*endTime))
		if matchesTeam && matchesTimeInterval {
			filteredGames = append(filteredGames, game)
		}
	}

	// Create the paginated result
	return PaginatedResult[Game]{
		Items:     filteredGames,
		NextToken: nextToken,
	}, nil
}

// AddGameToUserFavorites implements the Database.AddGameToUserFavorites method
func (m *MockDatabase) AddGameToUserFavorites(ctx context.Context, userID string, gameID string) error {
	if m.MockAddGameToUserFavorites != nil {
		return m.MockAddGameToUserFavorites(ctx, userID, gameID)
	}

	// Extract leagueID, seasonID, and gameID from the gameID string
	parts := strings.Split(gameID, "#")
	if len(parts) != 3 {
		return fmt.Errorf("invalid gameID format: %s", gameID)
	}
	leagueID := parts[0]
	seasonID := parts[1]
	actualGameID := parts[2]

	// Get the game by ID
	var game *Game
	for _, g := range m.Games {
		if g.ID == actualGameID {
			// Check if the game belongs to the specified league season
			parts := strings.Split(g.LeagueSeasonID, "#")
			if len(parts) == 2 && parts[0] == leagueID && parts[1] == seasonID {
				game = &g
				break
			}
		}
	}

	if game == nil {
		return fmt.Errorf("game with ID %s not found", gameID)
	}

	// Initialize the map for this user if it doesn't exist
	if _, exists := m.UserFavoriteGames[userID]; !exists {
		m.UserFavoriteGames[userID] = []Game{}
	}

	// Add the game to the user's favorites
	m.UserFavoriteGames[userID] = append(m.UserFavoriteGames[userID], *game)
	return nil
}

// RemoveGameFromUserFavorites implements the Database.RemoveGameFromUserFavorites method
func (m *MockDatabase) RemoveGameFromUserFavorites(ctx context.Context, userID string, gameID string) error {
	if m.MockRemoveGameFromUserFavorites != nil {
		return m.MockRemoveGameFromUserFavorites(ctx, userID, gameID)
	}

	// Extract leagueID, seasonID, and gameID from the gameID string
	parts := strings.Split(gameID, "#")
	if len(parts) != 3 {
		return fmt.Errorf("invalid gameID format: %s", gameID)
	}
	actualGameID := parts[2]

	// Check if the user has any favorite games
	games, exists := m.UserFavoriteGames[userID]
	if !exists {
		return nil
	}

	// Find the game in the user's favorites and remove it
	for i, game := range games {
		if game.ID == actualGameID {
			m.UserFavoriteGames[userID] = append(games[:i], games[i+1:]...)
			return nil
		}
	}

	return nil
}

// IsUserFavoriteGame implements the Database.IsUserFavoriteGame method
func (m *MockDatabase) IsUserFavoriteGame(ctx context.Context, userID string, gameID string) (bool, error) {
	if m.MockIsUserFavoriteGame != nil {
		return m.MockIsUserFavoriteGame(ctx, userID, gameID)
	}

	// Extract leagueID, seasonID, and gameID from the gameID string
	parts := strings.Split(gameID, "#")
	if len(parts) != 3 {
		return false, fmt.Errorf("invalid gameID format: %s", gameID)
	}
	actualGameID := parts[2]

	// Check if the user has any favorite games
	games, exists := m.UserFavoriteGames[userID]
	if !exists {
		return false, nil
	}

	// Check if the game is in the user's favorites
	for _, game := range games {
		if game.ID == actualGameID {
			return true, nil
		}
	}

	return false, nil
}

// GetUserFavoriteGames implements the Database.GetUserFavoriteGames method
func (m *MockDatabase) GetUserFavoriteGames(ctx context.Context, userID string, pagination *PaginationParams) (PaginatedResult[Game], error) {
	if m.MockGetUserFavoriteGames != nil {
		return m.MockGetUserFavoriteGames(ctx, userID, pagination)
	}

	// Check if the user has any favorite games
	games, exists := m.UserFavoriteGames[userID]
	if !exists {
		return PaginatedResult[Game]{
			Items:     []Game{},
			NextToken: nil,
		}, nil
	}

	// Apply pagination if provided
	var paginatedGames []Game
	var nextToken map[string]types.AttributeValue

	if pagination != nil && pagination.Limit > 0 && len(games) > pagination.Limit {
		paginatedGames = games[:pagination.Limit]
		// In a real implementation, we would set the nextToken based on the last evaluated key
		// For the mock, we'll just set a dummy token if there are more items
		if len(games) > pagination.Limit {
			nextToken = map[string]types.AttributeValue{
				"dummy": &types.AttributeValueMemberS{Value: "token"},
			}
		}
	} else {
		paginatedGames = games
	}

	return PaginatedResult[Game]{
		Items:     paginatedGames,
		NextToken: nextToken,
	}, nil
}

// UpsertUserPlace implements the Database.UpsertUserPlace method
func (m *MockDatabase) UpsertUserPlace(ctx context.Context, userPlace *UserPlace) error {
	if m.MockUpsertUserPlace != nil {
		return m.MockUpsertUserPlace(ctx, userPlace)
	}

	// Validate required fields
	if userPlace.UserId == nil {
		return fmt.Errorf("UserId is required for creating a user place")
	}
	if userPlace.ID == "" {
		return fmt.Errorf("ID is required for creating a user place")
	}
	if userPlace.Tag == nil {
		return fmt.Errorf("Tag is required for creating a user place")
	}

	// Set LastTimeUsed if not provided

	// Check if the user already has places
	if _, exists := m.UserPlaces[*userPlace.UserId]; !exists {
		m.UserPlaces[*userPlace.UserId] = []UserPlace{}
	}

	// Check if the place already exists for this user
	for i, place := range m.UserPlaces[*userPlace.UserId] {
		if place.ID == userPlace.ID {
			// Update existing place
			m.UserPlaces[*userPlace.UserId][i] = *userPlace
			return nil
		}
	}

	// Add new place
	m.UserPlaces[*userPlace.UserId] = append(m.UserPlaces[*userPlace.UserId], *userPlace)
	return nil
}

// GetUserPlaceByID implements the Database.GetUserPlaceByID method
func (m *MockDatabase) GetUserPlaceByID(ctx context.Context, userId string, placeId string) (*UserPlace, error) {
	if m.MockGetUserPlaceByID != nil {
		return m.MockGetUserPlaceByID(ctx, userId, placeId)
	}

	// Check if the user has any places
	places, exists := m.UserPlaces[userId]
	if !exists {
		return nil, nil
	}

	// Find the place by ID
	for _, place := range places {
		if place.ID == placeId {
			return &place, nil
		}
	}

	return nil, nil
}

// DeleteUserPlace implements the Database.DeleteUserPlace method
func (m *MockDatabase) DeleteUserPlace(ctx context.Context, userId string, placeId string) error {
	if m.MockDeleteUserPlace != nil {
		return m.MockDeleteUserPlace(ctx, userId, placeId)
	}

	// Check if the user has any places
	places, exists := m.UserPlaces[userId]
	if !exists {
		return nil
	}

	// Find the place by ID and remove it
	for i, place := range places {
		if place.ID == placeId {
			m.UserPlaces[userId] = append(places[:i], places[i+1:]...)
			return nil
		}
	}

	return nil
}

// SearchPlacesByUser implements the Database.SearchPlacesByUser method
func (m *MockDatabase) SearchPlacesByUser(ctx context.Context, userId string) ([]UserPlace, error) {
	if m.MockSearchPlacesByUser != nil {
		return m.MockSearchPlacesByUser(ctx, userId)
	}

	// Check if the user has any places
	places, exists := m.UserPlaces[userId]
	if !exists {
		return []UserPlace{}, nil
	}

	// Sort the places by Tag
	result := make([]UserPlace, len(places))
	copy(result, places)
	sort.Slice(result, func(i, j int) bool {
		return *result[i].Tag < *result[j].Tag
	})

	return result, nil
}

// SearchPlacesByUserOrderedByLastTimeUsed implements the Database.SearchPlacesByUserOrderedByLastTimeUsed method
// This simulates using the EntityTypeDateIndex GSI with encoded userId in the EntityType field
func (m *MockDatabase) SearchPlacesByUserOrderedByLastTimeUsed(ctx context.Context, userId string) ([]UserPlace, error) {
	if m.MockSearchPlacesByUserOrderedByLastTimeUsed != nil {
		return m.MockSearchPlacesByUserOrderedByLastTimeUsed(ctx, userId)
	}

	// Check if the user has any places
	places, exists := m.UserPlaces[userId]
	if !exists {
		return []UserPlace{}, nil
	}

	// Sort the places by LastTimeUsed (newest first)
	// This simulates the behavior of querying the EntityTypeDateIndex with ScanIndexForward=false
	result := make([]UserPlace, len(places))
	copy(result, places)
	sort.Slice(result, func(i, j int) bool {
		return result[i].LastTimeUsed.After(*result[j].LastTimeUsed)
	})

	return result, nil
}

// BulkUpsertUserPlaces implements the Database.BulkUpsertUserPlaces method
func (m *MockDatabase) BulkUpsertUserPlaces(ctx context.Context, userId string, userPlaces []UserPlace) error {
	if m.MockBulkUpsertUserPlaces != nil {
		return m.MockBulkUpsertUserPlaces(ctx, userId, userPlaces)
	}

	// Validate that we have places to upsert
	if len(userPlaces) == 0 {
		return nil // Nothing to do
	}

	// Validate that all places have the same user ID
	for _, place := range userPlaces {
		if *place.UserId != userId {
			return fmt.Errorf("all places must have the same user ID")
		}
	}

	// Upsert each place individually
	for _, place := range userPlaces {
		err := m.UpsertUserPlace(ctx, &place)
		if err != nil {
			return err
		}
	}

	return nil
}
