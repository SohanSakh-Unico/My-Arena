package sportsapi

import (
	"context"
	"fmt"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
	"github.com/google/uuid"
	"strconv"
	"strings"
	"time"
)

type BasketballAdapter struct {
}

func (b *BasketballAdapter) CanHandle(id string) bool {
	return strings.HasPrefix(id, "sportsapi-")
}

func toGameStatus(status Status) persistence.GameStatus {
	res := persistence.GameStatusInProgress
	switch status.Code {
	case Postponed:
		res = persistence.GameStatusPostponed
		break
	case Cancelled:
		res = persistence.GameStatusCanceled
		break
	case NotStarted:
		res = persistence.GameStatusScheduled
		break
	case AfterOT, FullTime, Suspended:
		res = persistence.GameStatusCompleted
		break

	}
	return res
}

func (b *BasketballAdapter) GetGames(ctx context.Context, league *persistence.League, season *persistence.LeagueSeason) ([]*persistence.Game, error) {
	leagueId, err := decodeId(league.ID)
	if err != nil {
		return nil, err
	}

	games, err := GetGamesByLeagueAndSeason(leagueId, season.Name)
	if err != nil {
		return nil, err
	}

	leagueSeasonID := fmt.Sprintf("%s#%s", league.ID, season.ID)

	var res []*persistence.Game
	for _, game := range *games {
		homeTeamID := encodeId(game.Teams.Home.ID)
		awayTeamID := encodeId(game.Teams.Away.ID)

		// Parse timestamp from UTC timestamp
		gameDate := time.Unix(game.Timestamp, 0)

		// Create a unique ID for the game
		gameID := encodeId(game.ID)

		// Create the game record
		g := &persistence.Game{
			ID:             gameID,
			LeagueSeasonID: leagueSeasonID,
			Date:           gameDate,
			HomeTeamID:     homeTeamID,
			AwayTeamID:     awayTeamID,
			Location:       game.Venue,
			HomeScore:      float32(game.Scores.Home.Total),
			AwayScore:      float32(game.Scores.Away.Total),
			Status:         toGameStatus(game.Status),
		}

		res = append(res, g)
	}

	return res, nil

}

func (b *BasketballAdapter) ToString() string {
	return "Basketball"
}

func NewBasketballAdapter() (ApiAdapter, error) {
	return &BasketballAdapter{}, nil
}

func fixLeagueName(name string) string {
	if name == "NBA W" {
		return "WNBA"
	}
	return name
}

func decodeId(extId string) (int, error) {
	leagueId, err := strconv.Atoi(extId[len("sportsapi-"):])
	if err != nil {
		return -1, err
	}
	return leagueId, nil
}

func (b *BasketballAdapter) GetLeagueSeasonTeam(ctx context.Context, league *persistence.League, season *persistence.LeagueSeason) ([]*persistence.Team, error) {
	leagueId, err := decodeId(league.ID)
	if err != nil {
		return nil, err
	}
	teams, err := GetLeagueSeasonTeams(leagueId, season.Name)
	if err != nil {
		return nil, err
	}
	leagues := make([]*persistence.Team, 0, len(*teams))
	for _, team := range *teams {
		leagues = append(leagues, &persistence.Team{
			ID:   encodeId(team.Id),
			Name: fixTeamName(leagueId, team.Name),
			Logo: team.Logo,
		})
	}
	return leagues, nil
}

func fixTeamName(leagueId int, name string) string {
	if leagueId == 13 || leagueId == 423 {
		if strings.HasSuffix(name, " W") {
			return name[:len(name)-2]
		}
		return name
	} else {
		return name
	}
}

func (b *BasketballAdapter) GetLeaguesAndSeasons(ctx context.Context, countryId string) ([]*LeagueAndSeasons, error) {
	country, err := strconv.ParseInt(countryId, 10, 64)
	if err != nil {
		return nil, err
	}
	leagues, err := GetLeagues(int(country))
	if err != nil {
		return nil, err
	}

	result := make([]*LeagueAndSeasons, 0, len(*leagues))
	for _, league := range *leagues {
		persistenceLeague := &persistence.League{
			ID:          encodeId(league.Id),
			Name:        fixLeagueName(league.Name),
			Description: league.Name,
			Logo:        league.Logo,
		}

		seasons := *league.Seasons

		persistenceSeasons := make([]*persistence.LeagueSeason, 0, len(seasons))
		for _, season := range seasons {
			id, err := uuid.NewUUID()
			if err != nil {
				return nil, err
			}
			startDate, err := time.Parse(time.DateOnly, *season.Start)
			if err != nil {
				return nil, err
			}
			endDate, err := time.Parse(time.DateOnly, *season.End)
			if err != nil {
				return nil, err
			}
			if endDate.Before(SeasonsFilterDate) {
				continue
			}

			persistenceSeason := &persistence.LeagueSeason{
				ID:        id.String(),
				LeagueID:  persistenceLeague.ID,
				Name:      string(season.Season),
				StartDate: startDate,
				EndDate:   endDate,
			}
			persistenceSeasons = append(persistenceSeasons, persistenceSeason)
		}

		leagueWithSeasons := &LeagueAndSeasons{
			League:  persistenceLeague,
			Seasons: persistenceSeasons,
		}
		result = append(result, leagueWithSeasons)
	}

	return result, nil
}

func encodeId(id int) string {
	return fmt.Sprintf("sportsapi-%d", id)
}
