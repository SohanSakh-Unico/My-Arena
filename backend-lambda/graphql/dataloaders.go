package graphql

import (
	"context"
	"fmt"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/graphql/model"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/graphql/scalar"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/user_store"
	"github.com/vikstrous/dataloadgen"
)

type DataLoaders struct {
	TeamLoader            *dataloadgen.Loader[string, *model.Team]
	TeamFavoritesLoader   *dataloadgen.Loader[string, bool]
	GameLoader            *dataloadgen.Loader[string, *model.Game]
	UserProfileLoader     *dataloadgen.Loader[string, *model.UserProfileInfo]
	SeasonTeamStatsLoader *dataloadgen.Loader[string, *model.SeasonTeamStats]
	UserTeamStatsLoader   *dataloadgen.Loader[string, *model.TeamStats]
}

type methods struct {
	db *persistence.Database
}

func safeInt(p *int) int {
	if p == nil {
		return 0
	}
	return *p
}

func (m *methods) LoadUserTeamStats(ctx context.Context, teamIds []string) ([]*model.TeamStats, []error) {
	user, err := getUserOrDie(ctx)
	if err != nil {
		return nil, []error{err}
	}

	posts, err := m.db.GetGamePostsByUser(ctx, *user.UserID)
	if err != nil {
		return nil, []error{err}
	}

	teamIdsMap := make(map[string]bool)
	for _, id := range teamIds {
		teamIdsMap[id] = true
	}

	gameIds := make([]persistence.GameKey, 0)
	for _, post := range posts {
		gid, err := ParseGameId(post.GameId)
		if err != nil {
			return nil, []error{err}
		}
		gk := persistence.GameKey{
			LeagueID: gid.LeagueSeasonId.LeagueId,
			SeasonID: gid.LeagueSeasonId.SeasonId,
			GameID:   gid.GameId,
		}
		gameIds = append(gameIds, gk)
	}

	games, _ := m.db.BulkGetGamesByID(ctx, gameIds)
	gameMap := make(map[string]*persistence.Game)
	for _, g := range games {
		lid, err := ParseLeagueSeasonId(g.LeagueSeasonID)
		if err != nil {
			return nil, []error{err}
		}

		id := GameId{
			LeagueSeasonId: lid,
			GameId:         g.ID,
		}
		gameMap[id.String()] = g
	}

	statsMap := make(map[string]*model.TeamStats)
	for _, teamId := range teamIds {
		statsMap[teamId] = &model.TeamStats{
			WatchedGames: 0,
			Wins:         0,
			Losses:       0,
			Ties:         0,
			Played:       0,
			Team:         nil,
		}
	}

	for _, post := range posts {
		game, ok := gameMap[post.GameId]
		if !ok {
			continue
		}

		if teamIdsMap[game.HomeTeamID] {
			updateTeamStatsForGame(statsMap[game.HomeTeamID], true, game)
		}

		if teamIdsMap[game.AwayTeamID] {
			updateTeamStatsForGame(statsMap[game.AwayTeamID], false, game)
		}
	}

	res := make([]*model.TeamStats, len(teamIds))
	for i, id := range teamIds {
		res[i] = statsMap[id]
	}
	return res, nil
}

func updateTeamStatsForGame(stats *model.TeamStats, isHome bool, game *persistence.Game) {
	stats.WatchedGames += 1
	if game.Status == persistence.GameStatusCompleted {
		stats.Played += 1
		var teamScore, opponentScore float32
		if isHome {
			teamScore = game.HomeScore
			opponentScore = game.AwayScore
		} else {
			teamScore = game.AwayScore
			opponentScore = game.HomeScore
		}
		if teamScore > opponentScore {
			stats.Wins += 1
		} else if teamScore < opponentScore {
			stats.Losses += 1
		} else {
			stats.Ties += 1
		}
	}
}

func (m *methods) LoadSeasonTeamStats(ctx context.Context, teamsIds []string) ([]*model.SeasonTeamStats, []error) {
	when, ok := ctx.Value("seasonAt").(*scalar.Epoch)
	if !ok {
		t := scalar.Epoch(time.Now())
		when = &t
	}
	teamsRes, err := m.db.BulkGetCurrentLeagueSeason(ctx, teamsIds, time.Time(*when))
	if err != nil {
		return nil, []error{err}
	}

	res := make([]*model.SeasonTeamStats, len(teamsIds))
	errs := make([]error, len(teamsIds))
	for i := range teamsIds {
		id := teamsIds[i]
		currentSeason, ok := teamsRes[id]
		if !ok {
			errs[i] = fmt.Errorf("no current season for team %s", id)
		} else {
			stat := &model.SeasonTeamStats{
				Wins:   safeInt(currentSeason.Wins),
				Losses: safeInt(currentSeason.Losses),
				Ties:   safeInt(currentSeason.Ties),
				Played: safeInt(currentSeason.PlayedGames),
				Season: currentSeason,
			}

			res[i] = stat
		}
	}

	return res, errs
}

func (m *methods) LoadUsers(ctx context.Context, userIds []string) ([]*model.UserProfileInfo, []error) {
	users, err := user_store.FindUsersByUserIds(ctx, userIds)
	if err != nil {
		return nil, []error{err}
	}

	userMap := make(map[string]*user_store.UserDetails)
	for i := range users {
		user := &users[i]
		userMap[user.UserID] = user
	}

	users = make([]user_store.UserDetails, len(userIds))
	for i, id := range userIds {
		user, ok := userMap[id]
		if !ok {
			users[i] = user_store.UserDetails{
				UserID:      id,
				Username:    "<deleted user>",
				FirstName:   "<deleted user>",
				LastName:    "<deleted user>",
				Email:       "",
				PhoneNumber: "",
				Picture:     nil,
			}
		} else {
			users[i] = *user
		}

	}

	res := mapUsers(users)
	return res, make([]error, len(userIds))
}

func (m *methods) LoadFav(ctx context.Context, teamId []string) ([]bool, []error) {
	user, err := getUserOrDie(ctx)
	if err != nil {
		return nil, []error{err}
	}

	favMap, err := m.db.GetUserFavoriteTeamsIdMap(ctx, *user.UserID)
	if err != nil {
		return nil, []error{err}
	}

	res := make([]bool, 0)
	for _, teamId := range teamId {
		f, ok := favMap[teamId]
		res = append(res, ok && f)
	}

	return res, make([]error, len(teamId))
}

func (m *methods) LoadTeams(ctx context.Context, teamIds []string) ([]*model.Team, []error) {
	teams, err := m.db.BulkGetTeamByID(ctx, teamIds)
	if err != nil {
		return nil, []error{err}
	}

	res := make([]*model.Team, len(teamIds))
	errors := make([]error, len(teamIds))
	for i, id := range teamIds {
		if tm, ok := teams[id]; ok {
			res[i] = mapTeam(tm)

		} else {
			log.Ctx(ctx).Warn().Msgf("Team %s not found in database", id)
			errors[i] = fmt.Errorf("team %s not found in database", id)
		}

	}

	return res, errors
}

func (m *methods) LoadGames(ctx context.Context, gameIds []string) ([]*model.Game, []error) {
	keys := make([]persistence.GameKey, 0)
	for _, gameId := range gameIds {
		id, err := ParseGameId(gameId)
		if err != nil {
			return nil, []error{err}
		}
		keys = append(keys, persistence.GameKey{
			LeagueID: id.LeagueSeasonId.LeagueId,
			SeasonID: id.LeagueSeasonId.SeasonId,
			GameID:   id.GameId,
		})
	}
	resp, errs := m.db.BulkGetGamesByID(ctx, keys)
	games := make([]*model.Game, len(resp))
	for i, game := range resp {
		if errs[i] == nil {
			games[i] = mapGame(game)
		}
	}
	return games, errs

}

func NewDataLoaders(db *persistence.Database) *DataLoaders {
	methods := &methods{
		db: db,
	}
	return &DataLoaders{
		TeamLoader:            dataloadgen.NewLoader(methods.LoadTeams, dataloadgen.WithWait(time.Millisecond*500)),
		TeamFavoritesLoader:   dataloadgen.NewLoader(methods.LoadFav, dataloadgen.WithWait(time.Millisecond*500)),
		GameLoader:            dataloadgen.NewLoader(methods.LoadGames, dataloadgen.WithWait(time.Millisecond*500)),
		UserProfileLoader:     dataloadgen.NewLoader(methods.LoadUsers, dataloadgen.WithWait(time.Millisecond*500)),
		SeasonTeamStatsLoader: dataloadgen.NewLoader(methods.LoadSeasonTeamStats, dataloadgen.WithWait(time.Millisecond*500)),
		UserTeamStatsLoader:   dataloadgen.NewLoader(methods.LoadUserTeamStats, dataloadgen.WithWait(time.Millisecond*500)),
	}
}
