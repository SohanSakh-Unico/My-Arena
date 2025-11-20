package nba

import (
	"context"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/sportsapi"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/sportsapi/sautils"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
)

func decodeId(extId string) (int32, error) {
	var leagueId int32
	_, err := fmt.Sscanf(extId, "SA-NBA-%d", &leagueId)
	if err != nil {
		return -1, fmt.Errorf("invalid league ID format: %s", extId)
	}

	return leagueId, nil
}

func encodeIdStr(id string) string {
	return fmt.Sprintf("SA-NBA-%s", id)
}

func decodeIdStr(extId string) (string, error) {
	var leagueId string
	_, err := fmt.Sscanf(extId, "SA-NBA-%s", &leagueId)
	if err != nil {
		return "", fmt.Errorf("invalid league ID format: %s", extId)
	}

	return leagueId, nil
}

func encodeId(id int32) string {
	return fmt.Sprintf("SA-NBA-%d", id)
}

type NBAAdapter struct {
	client *ClientWithResponses
}

func (N NBAAdapter) GetLeaguesAndSeasons(ctx context.Context, countryId string) ([]*sportsapi.LeagueAndSeasons, error) {
	leagues, err := N.client.GetNBALeaguesWithResponse(ctx)
	if err != nil {
		return nil, err
	}
	seasons, err := N.client.GetNBASeasonsWithResponse(ctx)
	if err != nil {
		return nil, err
	}

	var leaguesAndSeasons []*sportsapi.LeagueAndSeasons
	for _, l := range *leagues.JSON200.Response {
		league := persistence.League{
			ID:          encodeIdStr(l),
			Name:        "NBA",
			Description: "NBA - " + l,
			Colors:      nil,
			Logo:        "",
		}

		var ss []*persistence.LeagueSeason

		for _, s := range *seasons.JSON200.Response {
			id, _ := uuid.NewUUID()
			season := persistence.LeagueSeason{
				ID:        id.String(),
				LeagueID:  league.ID,
				Name:      fmt.Sprintf("%d", s),
				StartDate: time.Date(int(s), 1, 1, 0, 0, 0, 0, time.UTC),
				EndDate:   time.Date(int(s), 12, 31, 0, 0, 0, 0, time.UTC),
			}
			ss = append(ss, &season)
		}

		leaguesAndSeasons = append(leaguesAndSeasons, &sportsapi.LeagueAndSeasons{
			League:  &league,
			Seasons: ss,
		})
	}

	return leaguesAndSeasons, nil
}

func (N NBAAdapter) GetLeagueSeasonTeam(ctx context.Context, league *persistence.League, season *persistence.LeagueSeason) ([]*persistence.Team, error) {

	leagueId, err := decodeIdStr(league.ID)
	if err != nil {
		return nil, err
	}

	teams, err := N.client.GetNBATeamsWithResponse(ctx, &GetNBATeamsParams{
		League: &leagueId,
	})
	if err != nil {
		return nil, err
	}

	var teamsList []*persistence.Team

	for _, t := range *teams.JSON200.Response {
		if t.NbaFranchise != nil && *t.NbaFranchise == false {
			log.Warn().Msgf("Skipping team %s because it's not a franchise", t.Name)
			continue
		}
		if t.AllStar != nil && *t.AllStar == true {
			log.Warn().Msgf("Skipping team %s because it's an All-Star team", t.Name)
			continue
		}
		team := &persistence.Team{
			ID:   encodeId(t.Id),
			Name: t.Name,
			Code: &t.Code,
		}

		if t.Logo != nil {
			team.Logo = *t.Logo
		}
		teamsList = append(teamsList, team)
	}

	return teamsList, nil
}

var statusMap = []persistence.GameStatus{
	persistence.GameStatusScheduled,
	persistence.GameStatusInProgress,
	persistence.GameStatusCompleted,
	persistence.GameStatusPostponed,
	persistence.GameStatusPostponed,
	persistence.GameStatusCanceled,
}

func (N NBAAdapter) GetGames(ctx context.Context, league *persistence.League, season *persistence.LeagueSeason) ([]*persistence.Game, error) {
	if season.EndDate.Before(sportsapi.SeasonsFilterDate) {
		return nil, nil
	}
	leagueId, err := decodeIdStr(league.ID)
	if err != nil {
		return nil, err
	}
	seasonId, err := strconv.Atoi(season.Name)
	if err != nil {
		return nil, err
	}
	s32 := int32(seasonId)

	games, err := N.client.GetNBAGamesWithResponse(ctx, &GetNBAGamesParams{
		League: &leagueId,
		Season: &s32,
	})
	if err != nil {
		return nil, err
	}

	var gamesList []*persistence.Game
	for _, g := range *games.JSON200.Response {
		location := "unknown"
		if g.Arena != nil {
			if g.Arena.Name != nil {
				location = *g.Arena.Name
			} else if g.Arena.City != nil {
				location = *g.Arena.City
			}
		}
		game := &persistence.Game{
			ID:             encodeId(g.Id),
			LeagueSeasonID: fmt.Sprintf("%s#%s", league.ID, season.ID),
			Date:           *g.Date.Start,
			HomeTeamID:     encodeId(g.Teams.Home.Id),
			AwayTeamID:     encodeId(g.Teams.Visitors.Id),
			Location:       location,
			Status:         statusMap[*g.Status.Short-1],
		}
		if g.Scores.Home.Points != nil && g.Scores.Visitors.Points != nil {
			game.HomeScore = float32(*g.Scores.Home.Points)
			game.AwayScore = float32(*g.Scores.Visitors.Points)
		}
		gamesList = append(gamesList, game)
	}
	return gamesList, nil
}

func (N NBAAdapter) ToString() string {
	return "NBA"
}

func (N NBAAdapter) CanHandle(id string) bool {
	return strings.HasPrefix(id, "SA-NBA-")
}

func NewNBAAdapter() (sportsapi.ApiAdapter, error) {
	re, err := sautils.GetSportsAPIKeyRequestEditor()
	if err != nil {
		return nil, err
	}
	cli, err := NewClientWithResponses(sportsapi.NBAApiURL, WithRequestEditorFn(re))
	if err != nil {
		return nil, err
	}

	return NBAAdapter{cli}, nil
}
