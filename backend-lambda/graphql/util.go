package graphql

import (
	"context"
	"fmt"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/auth"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/graphql/model"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
	"time"
)

func getUserOrDie(ctx context.Context) (*auth.UserInfo, error) {
	userId := auth.GetAuthenticatedUser(ctx)
	if userId != nil {
		return userId, nil
	}
	return nil, fmt.Errorf("user not authenticated")
}

func getTeamsFilter(ctx context.Context, db *persistence.Database, filter model.GamesFilterInput) (map[string]bool, *time.Time, *time.Time, error) {

	var teams map[string]bool

	if filter.AllFavouriteTeams != nil && *filter.AllFavouriteTeams {
		user, err := getUserOrDie(ctx)
		if err != nil {
			return nil, nil, nil, err
		}
		userId := *user.UserID
		teams, err = db.GetUserFavoriteTeamsIdMap(ctx, userId)
		if err != nil {
			return nil, nil, nil, err
		}
	} else if filter.ByTeamIds != nil {
		teams = make(map[string]bool)
		for _, team := range filter.ByTeamIds {
			teams[*team] = true
		}
	}

	return teams, (*time.Time)(filter.FromDate), (*time.Time)(filter.ToDate), nil
}
