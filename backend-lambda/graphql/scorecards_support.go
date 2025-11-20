package graphql

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/auth"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/graphql/scorecard"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
)

type teamStatsMap map[string]*scorecard.TeamStats

func (m teamStatsMap) GetOrCreate(teamId string) *scorecard.TeamStats {
	if t, ok := m[teamId]; ok {
		return t
	}
	m[teamId] = &scorecard.TeamStats{
		TeamId:       teamId,
		WatchedGames: 0,
		TotRating:    0,
		NumRates:     0,
	}
	return m[teamId]
}

type friendStatsMap map[string]*scorecard.FriendStats

func (m friendStatsMap) GetOrCreate(friendId string) *scorecard.FriendStats {
	if t, ok := m[friendId]; ok {
		return t
	}
	m[friendId] = &scorecard.FriendStats{
		FriendId:  friendId,
		GamePosts: make([]*persistence.GamePost, 0),
	}
	return m[friendId]
}

type locationStatsMap map[string]*scorecard.LocationStats

type locationTypeStatsMap map[persistence.PlaceCategory]*scorecard.LocationTypeStats

func (m locationTypeStatsMap) GetOrCreate(placeCategory persistence.PlaceCategory) *scorecard.LocationTypeStats {
	if t, ok := m[placeCategory]; ok {
		return t
	}
	m[placeCategory] = &scorecard.LocationTypeStats{
		Category:  placeCategory,
		GamePosts: make([]*persistence.GamePost, 0),
	}

	return m[placeCategory]
}

func (m locationStatsMap) GetOrCreate(locationId string) *scorecard.LocationStats {
	if t, ok := m[locationId]; ok {
		return t
	}
	m[locationId] = &scorecard.LocationStats{
		LocationId: locationId,
		GamePosts:  make([]*persistence.GamePost, 0),
	}

	return m[locationId]
}

func NewScoreCardContext(ctx context.Context, user *auth.UserInfo, ids []string, tz *time.Location, m *DataLoaders, db *persistence.Database) (*scorecard.ScoreCardContext, error) {
	posts_, err := db.GetGamePostsByUser(ctx, *user.UserID)
	if err != nil {
		return nil, err
	}

	// Build the set used to filter stats (teamIds) and also keep a set of user favorites (favTeamIds)
	teamIds := make(map[string]bool)
	favTeamIds, err := db.GetUserFavoriteTeamsIdMap(ctx, *user.UserID)
	if err != nil {
		return nil, err
	}
	if (ids != nil) && (len(ids) > 0) {
		for _, id := range ids {
			teamIds[id] = true
		}
	} else {
		teamIds = favTeamIds
	}

	acceptGame := func(game *persistence.Game) bool {
		return game.Status == persistence.GameStatusCompleted
	}

	if ids != nil && len(ids) > 0 {
		acceptGame = func(game *persistence.Game) bool {
			return (teamIds[game.HomeTeamID] || teamIds[game.AwayTeamID]) &&
				(game.Status == persistence.GameStatusCompleted)
		}
	}

	posts := make([]*persistence.GamePost, len(posts_))
	for i := range posts_ {
		posts[i] = &posts_[i]
	}

	gameIDs := make([]string, 0)
	for _, post := range posts {
		gameIDs = append(gameIDs, post.GameId)
	}
	postGames, err := m.GameLoader.LoadAll(ctx, gameIDs)
	if err != nil {
		return nil, err
	}

	gameMap := make(map[string]*persistence.Game)
	for _, g := range postGames {
		if g == nil || g.Model == nil {
			continue
		}
		lsid, err := ParseLeagueSeasonId(g.Model.LeagueSeasonID)
		if err != nil {
			return nil, err
		}
		gid := GameId{
			LeagueSeasonId: lsid,
			GameId:         g.Model.ID,
		}
		gameMap[gid.String()] = g.Model
	}

	// Now filter the posts
	filteredPosts := make([]*persistence.GamePost, 0)
	for _, post := range posts {
		if acceptGame(gameMap[post.GameId]) {
			filteredPosts = append(filteredPosts, post)
		}
	}
	posts = filteredPosts

	sort.Slice(posts, func(i, j int) bool {
		rateI := 5.0
		if posts[i].Rating != nil {
			rateI = *posts[i].Rating
		}
		rateJ := 5.0
		if posts[j].Rating != nil {
			rateJ = *posts[j].Rating
		}
		return rateI > rateJ
	})

	p := &persistence.PaginationParams{
		Limit: -1,
	}
	// TODO Find a better way to get all the games by just using the gameId
	games, err := db.SearchGamesByTimeInterval(ctx, nil, nil, teamIds, p, persistence.ASC)
	if err != nil {
		return nil, err
	}

	teamStatsMap := make(teamStatsMap)
	friendStatsMap := make(friendStatsMap)
	locationStatsMap := make(locationStatsMap)
	locationTypeStatsMap := make(locationTypeStatsMap)
	placesMap := make(map[string]*persistence.UserPlace)
	watchedWins := 0
	watchedLosses := 0
	watchedTies := 0
	for _, post := range posts {
		game, ok := gameMap[post.GameId]
		if !ok {
			continue
		}

		var locStat *scorecard.LocationStats
		var locTypeStats *scorecard.LocationTypeStats
		if post.Location != nil && post.Location.ID != "" {
			if game.Status == persistence.GameStatusCompleted {
				locStat = locationStatsMap.GetOrCreate(post.Location.ID)
				locStat.GamePosts = append(locStat.GamePosts, post)
				loc := post.Location
				if loc2, ok := placesMap[post.Location.ID]; !ok {
					loc3, err := db.GetUserPlaceByID(ctx, *user.UserID, loc.ID)
					if err == nil && loc3 != nil {
						loc = loc3
					}
				} else {
					loc = loc2
				}
				placesMap[post.Location.ID] = loc

				c := inferPlaceCategory(loc)
				cat := *mapPlaceCategory(&c)

				locTypeStats = locationTypeStatsMap.GetOrCreate(cat)
				locTypeStats.GamePosts = append(locTypeStats.GamePosts, post)
			}
		}

		if teamIds[game.HomeTeamID] {
			stats := teamStatsMap.GetOrCreate(game.HomeTeamID)

			if post.Rating != nil {
				stats.TotRating = stats.TotRating + *post.Rating
				stats.NumRates += 1
			}

			if game.Status == persistence.GameStatusCompleted {
				stats.WatchedGames += 1

				// Only count home team games if they are not fav
				if !teamIds[game.AwayTeamID] {
					if game.HomeScore > game.AwayScore {
						stats.NumWatchedWins += 1
						watchedWins += 1
						if locStat != nil {
							locStat.Wins += 1
						}
						if locTypeStats != nil {
							locTypeStats.Wins += 1
						}
					} else if game.HomeScore < game.AwayScore {
						stats.NumWatchedLosses += 1
						watchedLosses += 1
						if locStat != nil {
							locStat.Losses += 1
						}
						if locTypeStats != nil {
							locTypeStats.Losses += 1
						}
					} else {
						stats.NumWatchedTies += 1
						watchedTies += 1
						if locStat != nil {
							locStat.Ties += 1
						}
						if locTypeStats != nil {
							locTypeStats.Ties += 1
						}
					}
				}
			}
		}

		if teamIds[game.AwayTeamID] {
			stats := teamStatsMap.GetOrCreate(game.AwayTeamID)

			if post.Rating != nil {
				stats.TotRating = stats.TotRating + *post.Rating
				stats.NumRates += 1
			}

			if game.Status == persistence.GameStatusCompleted {
				stats.WatchedGames += 1

				// Only count away team games if they are not fav
				if !teamIds[game.HomeTeamID] {
					if game.HomeScore < game.AwayScore {
						stats.NumWatchedWins += 1
						watchedWins += 1
						if locStat != nil {
							locStat.Wins += 1
						}
						if locTypeStats != nil {
							locTypeStats.Wins += 1
						}
					} else if game.HomeScore > game.AwayScore {
						stats.NumWatchedLosses += 1
						watchedLosses += 1
						if locStat != nil {
							locStat.Losses += 1
						}
						if locTypeStats != nil {
							locTypeStats.Losses += 1
						}
					} else {
						stats.NumWatchedTies += 1
						watchedTies += 1
						// Shall we count ties double when both teams are fav?
						if locStat != nil {
							locStat.Ties += 1
						}
						if locTypeStats != nil {
							locTypeStats.Ties += 1
						}
					}
				}
			}
		}

		for _, friendId := range post.Friends {
			friendStats := friendStatsMap.GetOrCreate(friendId)

			if game.Status == persistence.GameStatusCompleted {
				// Put only completed games
				friendStats.GamePosts = append(friendStats.GamePosts, post)

				if teamIds[game.HomeTeamID] && !teamIds[game.AwayTeamID] {
					if game.HomeScore > game.AwayScore {
						friendStats.Wins += 1
					} else if game.HomeScore < game.AwayScore {
						friendStats.Losses += 1

					} else {
						friendStats.Ties += 1
					}
				}
				if teamIds[game.AwayTeamID] && !teamIds[game.HomeTeamID] {
					if game.HomeScore < game.AwayScore {
						friendStats.Wins += 1
					} else if game.HomeScore > game.AwayScore {
						friendStats.Losses += 1
					} else {
						friendStats.Ties += 1
					}
				}
			}
		}
	}

	friendStatsList := make([]*scorecard.FriendStats, 0)
	for _, stats := range friendStatsMap {
		friendStatsList = append(friendStatsList, stats)
	}
	sort.Slice(friendStatsList, func(i, j int) bool {
		if len(friendStatsList[i].GamePosts) == len(friendStatsList[j].GamePosts) {
			if friendStatsList[i].Wins == friendStatsList[j].Wins {
				return strings.Compare(friendStatsList[i].FriendId, friendStatsList[j].FriendId) < 0

			}
			return friendStatsList[i].Wins > friendStatsList[j].Wins
		}
		return len(friendStatsList[i].GamePosts) > len(friendStatsList[j].GamePosts)
	})

	locationStatsList := make([]*scorecard.LocationStats, 0)
	for _, stats := range locationStatsMap {
		locationStatsList = append(locationStatsList, stats)
	}
	sort.Slice(locationStatsList, func(i, j int) bool {
		return len(locationStatsList[i].GamePosts) > len(locationStatsList[j].GamePosts)
	})

	locationTypeStatsList := make([]*scorecard.LocationTypeStats, 0)
	for _, stats := range locationTypeStatsMap {
		locationTypeStatsList = append(locationTypeStatsList, stats)
	}
	sort.Slice(locationTypeStatsList, func(i, j int) bool {
		if len(locationTypeStatsList[i].GamePosts) == len(locationTypeStatsList[j].GamePosts) {
			return locationTypeStatsList[i].Category < locationTypeStatsList[j].Category
		}
		return len(locationTypeStatsList[i].GamePosts) > len(locationTypeStatsList[j].GamePosts)
	})

	teamStatsList := make([]*scorecard.TeamStats, 0)
	for _, stats := range teamStatsMap {
		teamStatsList = append(teamStatsList, stats)
	}

	sort.Slice(teamStatsList, func(i, j int) bool {
		return teamStatsList[i].WatchedGames > teamStatsList[j].WatchedGames
	})

	// Order posts be daate
	postByDate := make([]*persistence.GamePost, len(posts))
	for i := range posts {
		postByDate[i] = posts[i]
	}
	sort.Slice(postByDate, func(i, j int) bool {
		return postByDate[i].Date.Before(postByDate[j].Date)
	})

	// compute longest slice
	longest := 0
	current := 0

	var prevDate *time.Time
	prevDate = nil
	for i := 0; i < len(postByDate); i++ {
		curDate := postByDate[i].Date.In(tz)
		curDate = time.Date(curDate.Year(), curDate.Month(), curDate.Day(), 12, 0, 0, 0, tz)
		if prevDate != nil {
			delta := curDate.Sub(*prevDate)
			// Take into account any daylight savings (sometime a day lasts more than 24 hours)
			if delta.Hours() < 30 {
				current += 1
			} else {
				current = 1
			}

			if current > longest {
				longest = current
			}
		}
		prevDate = &curDate
	}

	now := time.Now().In(tz)
	now = time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, tz)
	if prevDate != nil && *prevDate != now {
		current = 0
	}

	return &scorecard.ScoreCardContext{
		GamePosts:             posts,
		TeamIds:               teamIds,
		FavTeamsGames:         games.Items,
		GameMap:               gameMap,
		TeamStats:             teamStatsMap,
		TeamStatList:          teamStatsList,
		FriendStatsList:       friendStatsList,
		LocationStatsList:     locationStatsList,
		LocationTypeStatsList: locationTypeStatsList,
		PlaceMap:              placesMap,
		LongestStreak:         longest,
		CurrentStreak:         current,
		Tz:                    tz,
		WatchedWins:           watchedWins,
		WatchedLosses:         watchedLosses,
		WatchedTies:           watchedTies,
	}, nil
}
