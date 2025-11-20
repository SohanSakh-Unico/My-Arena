package sportsapi

import (
	"context"
	"fmt"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/sportsapi/nfl"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/sportsapi/sautils"
	"github.com/google/uuid"
	"github.com/rs/zerolog/log"
	"strconv"
	"strings"
	"time"
)

type LeagueAndSeasons struct {
	League  *persistence.League
	Seasons []*persistence.LeagueSeason
}

type ApiAdapter interface {
	GetLeaguesAndSeasons(ctx context.Context, countryId string) ([]*LeagueAndSeasons, error)
	GetLeagueSeasonTeam(ctx context.Context, league *persistence.League, season *persistence.LeagueSeason) ([]*persistence.Team, error)
	GetGames(ctx context.Context, league *persistence.League, season *persistence.LeagueSeason) ([]*persistence.Game, error)
	ToString() string
	CanHandle(id string) bool
}

type NflAdapter struct {
	client *nfl.ClientWithResponses
}

func (n *NflAdapter) CanHandle(id string) bool {
	return strings.HasPrefix(id, "SA-NFL-")
}

func (n *NflAdapter) GetGames(ctx context.Context, league *persistence.League, season *persistence.LeagueSeason) ([]*persistence.Game, error) {
	leagueId, err := decodeNFLId(league.ID)
	if err != nil {
		return nil, err
	}
	var seasonId int32
	s, err := strconv.Atoi(season.Name)
	seasonId = int32(s)
	if err != nil {
		return nil, fmt.Errorf("invalid season ID format: %s", season.Name)
	}

	gamesResponse, err := n.client.GetGamesWithResponse(ctx, &nfl.GetGamesParams{
		League: &leagueId,
		Season: &seasonId,
	})
	if err != nil {
		return nil, err
	}

	var games []*persistence.Game
	for _, g := range *gamesResponse.JSON200.Response {
		if g.Game.Status.Short == nil && g.Game.Status.Long != nil && *g.Game.Status.Long == "Final/OT" {
			ft := nfl.FT
			g.Game.Status.Short = &ft
		}
		if g.Game.Status.Short == nil {
			log.Warn().Msgf("Skipping game with nil status: %v", g)
			continue
		}
		if g.Game.Date.Timestamp == nil {
			log.Warn().Msgf("Skipping game with nil date: %v", g)
			continue
		}
		if g.Teams.Home.Id == nil || g.Teams.Away.Id == nil {
			log.Warn().Msgf("Skipping game with nil team IDs: %v", g)
			continue
		}

		game := &persistence.Game{
			ID:             encodeNFLId(*g.Game.Id),
			LeagueSeasonID: fmt.Sprintf("%s#%s", league.ID, season.ID),
			Date:           time.Unix(*g.Game.Date.Timestamp, 0),
			HomeTeamID:     encodeNFLId(*g.Teams.Home.Id),
			AwayTeamID:     encodeNFLId(*g.Teams.Away.Id),
			Status:         fromNflGameStatus(*g.Game.Status.Short),
		}

		if g.Scores.Home.Total != nil && g.Scores.Away.Total != nil {
			game.HomeScore = float32(*g.Scores.Home.Total)
			game.AwayScore = float32(*g.Scores.Away.Total)
		}

		if g.Game.Venue.Name != nil && g.Game.Venue.City != nil {
			game.Location += fmt.Sprintf("%s - %s", *g.Game.Venue.Name, *g.Game.Venue.City)
		}
		games = append(games, game)
	}

	return games, nil

}

func fromNflGameStatus(status nfl.GameStatusShort) persistence.GameStatus {
	switch status {
	case nfl.AOT, nfl.FT:
		return persistence.GameStatusCompleted
	case nfl.NS:
		return persistence.GameStatusScheduled
	case nfl.PST:
		return persistence.GameStatusPostponed
	case nfl.CANC:
		return persistence.GameStatusCanceled
	default:
		return persistence.GameStatusInProgress

	}
}

func (n *NflAdapter) ToString() string {
	return "NFL"
}

func decodeNFLId(extId string) (int32, error) {
	var leagueId int32
	_, err := fmt.Sscanf(extId, "SA-NFL-%d", &leagueId)
	if err != nil {
		return -1, fmt.Errorf("invalid league ID format: %s", extId)
	}

	return leagueId, nil
}

func encodeNFLId(id int32) string {
	return fmt.Sprintf("SA-NFL-%d", id)
}

func (n *NflAdapter) GetLeagueSeasonTeam(ctx context.Context, league *persistence.League, season *persistence.LeagueSeason) ([]*persistence.Team, error) {
	leagueId, err := decodeNFLId(league.ID)
	if err != nil {
		return nil, err
	}

	var seasonId int32
	s, err := strconv.Atoi(season.Name)
	seasonId = int32(s)
	if err != nil {
		return nil, fmt.Errorf("invalid season ID format: %s", season.Name)
	}

	res, err := n.client.GetTeamsWithResponse(ctx, &nfl.GetTeamsParams{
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
			ID:     encodeNFLId(*t.Id),
			Name:   *t.Name,
			Logo:   *t.Logo,
			Colors: nil,
			Code:   t.Code,
		}
		teams = append(teams, team)
	}

	return teams, nil
}

func NewNflAdapter() (ApiAdapter, error) {
	re, err := sautils.GetSportsAPIKeyRequestEditor()
	if err != nil {
		return nil, err
	}
	cli, err := nfl.NewClientWithResponses(AfApiURL, nfl.WithRequestEditorFn(re))
	if err != nil {
		return nil, err
	}

	a := &NflAdapter{
		client: cli,
	}

	return a, nil
}

var SeasonsFilterDate = time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)

func (n *NflAdapter) GetLeaguesAndSeasons(context context.Context, _ string) ([]*LeagueAndSeasons, error) {
	res, err := n.client.GetLeaguesWithResponse(context, &nfl.GetLeaguesParams{})
	if err != nil {
		return nil, err
	}

	var leagues []*LeagueAndSeasons
	for _, l := range *res.JSON200.Response {
		league := &persistence.League{
			ID:          encodeNFLId(*l.League.Id),
			Name:        *l.League.Name,
			Description: *l.League.Name,
			Colors:      nil,
			Logo:        *l.League.Logo,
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
				Name:      fmt.Sprintf("%d", *s.Year),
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
