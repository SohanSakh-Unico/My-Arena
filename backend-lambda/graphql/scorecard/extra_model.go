package scorecard

import (
	"time"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
)

type ScoreCardContext struct {
	GamePosts             []*persistence.GamePost
	TeamIds               map[string]bool
	FavTeamsGames         []persistence.Game
	TeamStats             map[string]*TeamStats
	GameMap               map[string]*persistence.Game
	TeamStatList          []*TeamStats
	FriendStatsList       []*FriendStats
	LocationStatsList     []*LocationStats
	LocationTypeStatsList []*LocationTypeStats
	PlaceMap              map[string]*persistence.UserPlace
	LongestStreak         int
	CurrentStreak         int
	Tz                    *time.Location
	WatchedWins           int
	WatchedLosses         int
	WatchedTies           int
}

type TeamStats struct {
	TeamId           string
	WatchedGames     int
	TotRating        float64
	NumRates         int
	NumWatchedWins   int
	NumWatchedLosses int
	NumWatchedTies   int
}

type LocationStats struct {
	LocationId string
	GamePosts  []*persistence.GamePost
	Wins       int
	Losses     int
	Ties       int
	Played     int
}

type LocationTypeStats struct {
	Category  persistence.PlaceCategory
	GamePosts []*persistence.GamePost
	Wins      int
	Losses    int
	Ties      int
	Played    int
}

type FriendStats struct {
	FriendId  string
	GamePosts []*persistence.GamePost
	Wins      int
	Losses    int
	Ties      int
	Played    int
}

func (s *FriendStats) AvgRating(sc *ScoreCardContext) float64 {
	numRates := 0
	totRating := 0.0
	for _, p := range s.GamePosts {
		g, ok := sc.GameMap[p.GameId]
		if ok && g.Status == persistence.GameStatusCompleted {
			if p.Rating != nil {
				numRates++
				totRating += *p.Rating
			}
		}
	}
	if numRates == 0 {
		return 0
	}
	return totRating / float64(numRates)
}
