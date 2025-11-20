package sportsapi

import (
	"context"
	"fmt"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/sportsapi/baseball"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/sportsapi/sautils"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"strconv"
	"strings"
	"time"
)

type BaseballAdapter struct {
	client *baseball.ClientWithResponses
}

func (n *BaseballAdapter) CanHandle(id string) bool {
	return strings.HasPrefix(id, "BASEBALL-SA-")
}

func (n *BaseballAdapter) GetGames(ctx context.Context, league *persistence.League, season *persistence.LeagueSeason) ([]*persistence.Game, error) {
	leagueId, err := decodeBaseballId(league.ID)
	if err != nil {
		return nil, err
	}
	var seasonId int32
	s, err := strconv.Atoi(season.Name)
	seasonId = int32(s)
	if err != nil {
		return nil, fmt.Errorf("invalid season ID format: %s", season.Name)
	}

	gamesResponse, err := n.client.GetBaseballGamesWithResponse(ctx, &baseball.GetBaseballGamesParams{
		League: &leagueId,
		Season: &seasonId,
	})
	if err != nil {
		return nil, err
	}

	var games []*persistence.Game
	for _, g := range *gamesResponse.JSON200.Response {
		if g.Status.Short == nil {
			log.Warn().Msgf("Skipping game with nil status: %v", g)
			continue
		}
		if g.Timestamp == nil {
			log.Warn().Msgf("Skipping game with nil date: %v", g)
			continue
		}
		if g.Teams.Home.Id == nil || g.Teams.Away.Id == nil {
			log.Warn().Msgf("Skipping game with nil team IDs: %v", g)
			continue
		}

		game := &persistence.Game{
			ID:             encodeBaseballId(g.Id),
			LeagueSeasonID: fmt.Sprintf("%s#%s", league.ID, season.ID),
			Date:           time.Unix(*g.Timestamp, 0),
			HomeTeamID:     encodeBaseballId(*g.Teams.Home.Id),
			AwayTeamID:     encodeBaseballId(*g.Teams.Away.Id),
			Status:         fromBasebalGameStatus(*g.Status.Short),
		}

		if g.Scores.Home.Total != nil && g.Scores.Away.Total != nil {
			game.HomeScore = float32(*g.Scores.Home.Total)
			game.AwayScore = float32(*g.Scores.Away.Total)
		}

		game.Location = "N/A"

		games = append(games, game)
	}

	return games, nil

}

func fromBasebalGameStatus(status baseball.ShortStatus) persistence.GameStatus {
	switch status {
	case baseball.FT:
		return persistence.GameStatusCompleted
	case baseball.NS:
		return persistence.GameStatusScheduled
	case baseball.POST:
		return persistence.GameStatusPostponed
	case baseball.CANC:
		return persistence.GameStatusCanceled
	default:
		return persistence.GameStatusInProgress

	}
}

func (n *BaseballAdapter) ToString() string {
	return "BASEBALL"
}

func decodeBaseballId(extId string) (int32, error) {
	var leagueId int32
	_, err := fmt.Sscanf(extId, "BASEBALL-SA-%d", &leagueId)
	if err != nil {
		return -1, fmt.Errorf("invalid league ID format: %s", extId)
	}

	return leagueId, nil
}

func encodeBaseballId(id int32) string {
	return fmt.Sprintf("BASEBALL-SA-%d", id)
}

func (n *BaseballAdapter) GetLeagueSeasonTeam(ctx context.Context, league *persistence.League, season *persistence.LeagueSeason) ([]*persistence.Team, error) {
	leagueId, err := decodeBaseballId(league.ID)
	if err != nil {
		return nil, err
	}

	var seasonId int32
	s, err := strconv.Atoi(season.Name)
	seasonId = int32(s)
	if err != nil {
		return nil, fmt.Errorf("invalid season ID format: %s", season.Name)
	}

	res, err := n.client.GetBaseballTeamsWithResponse(ctx, &baseball.GetBaseballTeamsParams{
		League: &leagueId,
		Season: &seasonId,
	})
	if err != nil {
		return nil, err
	}

	var teams []*persistence.Team
	for _, t := range *res.JSON200.Response {
		if t.Name == nil {
			log.Warn().Msgf("Skipping team with nil name: %v", t)
			continue
		}
		team := &persistence.Team{
			ID:     encodeBaseballId(*t.Id),
			Name:   *t.Name,
			Logo:   *t.Logo,
			Colors: nil,
			Code:   nil,
		}
		teams = append(teams, team)
	}

	return teams, nil
}

func NewBaseballAdapter() (ApiAdapter, error) {
	re, err := sautils.GetSportsAPIKeyRequestEditor()
	if err != nil {
		return nil, err
	}
	cli, err := baseball.NewClientWithResponses(BaseballURL, baseball.WithRequestEditorFn(re))
	if err != nil {
		return nil, err
	}

	a := &BaseballAdapter{
		client: cli,
	}

	return a, nil
}

func (n *BaseballAdapter) GetLeaguesAndSeasons(context context.Context, _ string) ([]*LeagueAndSeasons, error) {
	res, err := n.client.GetBaseballLeaguesWithResponse(context, &baseball.GetBaseballLeaguesParams{
		Name:      aws.String("MLB"),
		CountryId: aws.Int32(1),
	})
	if err != nil {
		return nil, err
	}

	var leagues []*LeagueAndSeasons
	for _, l := range *res.JSON200.Response {
		league := &persistence.League{
			ID:          encodeBaseballId(*l.Id),
			Name:        *l.Name,
			Description: *l.Name,
			Colors:      nil,
			Logo:        *l.Logo,
		}

		var seasons []*persistence.LeagueSeason
		for _, s := range *l.Seasons {

			if s.End.Before(SeasonsFilterDate) {
				continue
			}
			id, _ := uuid.NewUUID()
			season := &persistence.LeagueSeason{
				ID:        id.String(),
				LeagueID:  league.ID,
				Name:      fmt.Sprintf("%d", *s.Season),
				StartDate: s.Start.Time,
				EndDate:   s.End.Time,
			}
			seasons = append(seasons, season)
		}

		leaagueAndSeasons := &LeagueAndSeasons{
			League:  league,
			Seasons: seasons,
		}

		leagues = append(leagues, leaagueAndSeasons)
	}

	return leagues, nil
}
