package graphql

import (
	"context"
	"testing"
	"time"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/auth"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/graphql/model"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
	"github.com/vikstrous/dataloadgen"
)

// helper to make a pointer
func strp(s string) *string { return &s }

func TestNewScoreCardContext_NoIds_And_WithIds(t *testing.T) {
	ctx := context.Background()

	// Setup mock DB
	mock := persistence.NewMockDatabase()
	persistence.SetMockDatabase(mock)
	defer persistence.ClearMockDatabase()

	userID := "user-1"

	// Teams
	teamA := persistence.Team{ID: "TA", Name: "Team A"}
	teamB := persistence.Team{ID: "TB", Name: "Team B"}
	teamC := persistence.Team{ID: "TC", Name: "Team C"}
	mock.Teams = []persistence.Team{teamA, teamB, teamC}

	// Favorites: A and B are favorites for the user
	mock.UserFavorites[userID] = []persistence.Team{teamA, teamB}

	// LeagueSeason id
	ls := "L1#S1"

	// Games: construct IDs with league season
	// g1: A(home) vs B(away), home wins
	// g2: A(away) vs C(home), away wins (A wins)
	// g3: B(home) vs C(away), tie
	// g4: C(home) vs B(away), home wins (B loses)
	baseDate := time.Now().Add(-48 * time.Hour)
	games := []persistence.Game{
		{ID: "g1", LeagueSeasonID: ls, Date: baseDate.Add(0), HomeTeamID: teamA.ID, AwayTeamID: teamB.ID, HomeScore: 3, AwayScore: 1, Status: persistence.GameStatusCompleted},
		{ID: "g2", LeagueSeasonID: ls, Date: baseDate.Add(1 * time.Hour), HomeTeamID: teamC.ID, AwayTeamID: teamA.ID, HomeScore: 0, AwayScore: 2, Status: persistence.GameStatusCompleted},
		{ID: "g3", LeagueSeasonID: ls, Date: baseDate.Add(2 * time.Hour), HomeTeamID: teamB.ID, AwayTeamID: teamC.ID, HomeScore: 2, AwayScore: 2, Status: persistence.GameStatusCompleted},
		{ID: "g4", LeagueSeasonID: ls, Date: baseDate.Add(3 * time.Hour), HomeTeamID: teamC.ID, AwayTeamID: teamB.ID, HomeScore: 1, AwayScore: 0, Status: persistence.GameStatusCompleted},
	}
	mock.Games = games

	// Build GameIDs as used in posts: League#Season#GameID
	gid := func(g persistence.Game) string {
		return encodeGameId(g.LeagueSeasonID, g.ID)
	}

	// Posts by user: one per game, with simple dates and optional ratings
	posts := []persistence.GamePost{
		{UserId: userID, GameId: gid(games[0]), Date: baseDate.Add(0), Rating: nil},
		{UserId: userID, GameId: gid(games[1]), Date: baseDate.Add(1 * time.Hour)},
		{UserId: userID, GameId: gid(games[2]), Date: baseDate.Add(2 * time.Hour)},
		{UserId: userID, GameId: gid(games[3]), Date: baseDate.Add(3 * time.Hour)},
	}
	mock.GamePosts[userID] = posts

	// Custom GameLoader that returns our games as model.Game with Model pointing to the persistence.Game
	gameMap := map[string]*persistence.Game{}
	for i := range games {
		g := &games[i]
		k := GameId{LeagueSeasonId: &LeagueSeasonId{LeagueId: "L1", SeasonId: "S1"}, GameId: g.ID}.String()
		gameMap[k] = g
	}

	gameLoader := dataloadgen.NewLoader(func(_ context.Context, keys []string) ([]*model.Game, []error) {
		res := make([]*model.Game, len(keys))
		errs := make([]error, len(keys))
		for i, k := range keys {
			if g, ok := gameMap[k]; ok {
				mg := mapGame(g)
				res[i] = mg
			} else {
				errs[i] = nil
			}
		}
		return res, errs
	})

	loaders := &DataLoaders{GameLoader: gameLoader}
	// Create a mock-aware db instance (returns a placeholder that respects mockDB)
	db, err := persistence.NewDatabaseFromContext(ctx)
	if err != nil {
		t.Fatalf("failed to create db: %v", err)
	}

	user := &auth.UserInfo{UserID: strp(userID)}
	loc := time.FixedZone("UTC", 0)

	// Scenario A: no ids -> use favorites {A, B}
	sc, err := NewScoreCardContext(ctx, user, nil, loc, loaders, db)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// Expected: watchedWins/Losses/Ties computed without double-count when both teams are favorites (g1)
	// Posts:
	// g1: A vs B (both favorites), A wins -> should NOT contribute to aggregate watched wins/losses due to both favs
	// g2: A vs C (only A fav), A wins -> +1 win
	// g3: B vs C (only B fav), tie -> +1 tie
	// g4: C vs B (only B fav), B loses -> +1 loss
	if sc.WatchedWins != 1 || sc.WatchedLosses != 1 || sc.WatchedTies != 1 {
		t.Errorf("unexpected watched totals: got W/L/T = %d/%d/%d, want 1/1/1", sc.WatchedWins, sc.WatchedLosses, sc.WatchedTies)
	}

	// Team stats: WatchedGames should count posts where team is favored, even if both are favored
	// Team A: g1, g2 => 2 watched
	// Team B: g1, g3, g4 => 3 watched
	if ts, ok := sc.TeamStats[teamA.ID]; !ok || ts.WatchedGames != 2 || ts.NumWatchedWins != 1 || ts.NumWatchedLosses != 0 || ts.NumWatchedTies != 0 {
		t.Errorf("team A stats unexpected: %+v", ts)
	}
	if ts, ok := sc.TeamStats[teamB.ID]; !ok || ts.WatchedGames != 3 || ts.NumWatchedWins != 0 || ts.NumWatchedLosses != 1 || ts.NumWatchedTies != 1 {
		t.Errorf("team B stats unexpected: %+v", ts)
	}

	// Scenario B: ids = {A} -> only games where A plays should be considered in filtering
	ids := []string{teamA.ID}
	sc2, err := NewScoreCardContext(ctx, user, ids, loc, loaders, db)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Only g1 and g2 posts remain. For aggregate watched:
	// g1 both favorites -> excluded from aggregate
	// g2 only A favored -> A won -> wins = 1
	if sc2.WatchedWins != 2 || sc2.WatchedLosses != 0 || sc2.WatchedTies != 0 {
		t.Errorf("unexpected watched totals for ids={A}: got W/L/T = %d/%d/%d, want 1/0/0", sc2.WatchedWins, sc2.WatchedLosses, sc2.WatchedTies)
	}
	if _, ok := sc2.TeamStats[teamB.ID]; ok {
		t.Errorf("team B should not be present in stats when filtering by A")
	}
	if ts, ok := sc2.TeamStats[teamA.ID]; !ok || ts.WatchedGames != 2 || ts.NumWatchedWins != 2 || ts.NumWatchedLosses != 0 || ts.NumWatchedTies != 0 {
		t.Errorf("team A stats with ids filter unexpected: %+v", ts)
	}
}
