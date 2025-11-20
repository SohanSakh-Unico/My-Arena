package graphql

import (
	"context"
	"fmt"
	"strings"

	"github.com/rs/zerolog/log"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/api"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/graphql/model"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/graphql/scalar"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/user_store"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/util"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/google/uuid"
)

func MapUserPlace(place persistence.UserPlace) *model.UserPlace {
	types := place.Types
	if types == nil {
		types = &[]string{}
	}

	name := ""
	langCode := ""
	if place.DisplayName != nil {
		name = place.DisplayName.Text
		langCode = place.DisplayName.LanguageCode
	}

	return &model.UserPlace{
		ID:  place.ID,
		Tag: place.Tag,
		DisplayName: &api.DisplayName{
			Text:         &name,
			LanguageCode: &langCode,
		},
		FormattedAddress: place.FormattedAddress,
		Location: (func(plc *persistence.Geolocation) *model.Geolocation {
			if plc == nil {
				return &model.Geolocation{
					Latitude:  aws.Float64(float64(0)),
					Longitude: aws.Float64(float64(0)),
				}
			}
			return &model.Geolocation{
				Latitude:  aws.Float64(plc.Latitude),
				Longitude: aws.Float64(plc.Longitude),
			}
		})(place.Location),
		Types:         *types,
		WebsiteURI:    place.WebsiteUri,
		LastTimeUsed:  (*scalar.Epoch)(place.LastTimeUsed),
		PlaceCategory: inferPlaceCategory(&place),
	}
}

func mapPlaceCategory(category *model.PlaceCategory) *persistence.PlaceCategory {
	if category == nil {
		return nil
	}
	result := persistence.AtOtherPlaceCategory
	switch *category {
	case model.PlaceCategoryAtFriend:
		result = persistence.AtFriendsPlaceCategory
		break
	case model.PlaceCategoryAtHome:
		result = persistence.AtHomePlaceCategory
		break
	case model.PlaceCategoryAtGame:
		result = persistence.AtGamePlaceCategory
		break
	case model.PlaceCategoryAtPub:
		result = persistence.AtPubPlaceCategory
	}

	return &result
}

func revMapPlaceCategory(category persistence.PlaceCategory) model.PlaceCategory {
	switch category {
	case persistence.AtHomePlaceCategory:
		return model.PlaceCategoryAtHome
	case persistence.AtGamePlaceCategory:
		return model.PlaceCategoryAtGame
	case persistence.AtFriendsPlaceCategory:
		return model.PlaceCategoryAtFriend
	case persistence.AtPubPlaceCategory:
		return model.PlaceCategoryAtPub
	default:
		return model.PlaceCategoryOther
	}
}

func inferPlaceCategoryFromTypes(types *[]string) model.PlaceCategory {
	if types != nil && *types != nil && len(*types) > 0 {
		for _, t := range *types {
			switch t {
			case "acai_shop", "afghani_restaurant", "african_restaurant", "american_restaurant", "asian_restaurant",
				"bagel_shop",
				"bakery",
				"bar",
				"bar_and_grill",
				"barbecue_restaurant",
				"brazilian_restaurant",
				"breakfast_restaurant",
				"brunch_restaurant",
				"buffet_restaurant",
				"cafe",
				"cafeteria",
				"candy_store",
				"cat_cafe",
				"chinese_restaurant",
				"chocolate_factory",
				"chocolate_shop",
				"coffee_shop",
				"confectionery",
				"deli",
				"dessert_restaurant",
				"dessert_shop",
				"diner",
				"dog_cafe",
				"donut_shop",
				"fast_food_restaurant",
				"fine_dining_restaurant",
				"food_court",
				"french_restaurant",
				"greek_restaurant",
				"hamburger_restaurant",
				"ice_cream_shop",
				"indian_restaurant",
				"indonesian_restaurant",
				"italian_restaurant",
				"japanese_restaurant",
				"juice_shop",
				"korean_restaurant",
				"lebanese_restaurant",
				"meal_delivery",
				"meal_takeaway",
				"mediterranean_restaurant",
				"mexican_restaurant",
				"middle_eastern_restaurant",
				"pizza_restaurant",
				"pub",
				"ramen_restaurant",
				"restaurant",
				"sandwich_shop",
				"seafood_restaurant",
				"spanish_restaurant",
				"steak_house",
				"sushi_restaurant",
				"tea_house",
				"thai_restaurant",
				"turkish_restaurant",
				"vegan_restaurant",
				"vegetarian_restaurant",
				"vietnamese_restaurant",
				"wine_bar":
				return model.PlaceCategoryAtPub
			case "arena", "stadium":
				return model.PlaceCategoryAtGame
			default:
				return model.PlaceCategoryOther
			}
		}

	}
	return model.PlaceCategoryOther
}

func inferPlaceCategory(place *persistence.UserPlace) model.PlaceCategory {

	if place.Category != nil {
		return revMapPlaceCategory(*place.Category)
	}

	return inferPlaceCategoryFromTypes(place.Types)
}

func mapSocialGamePosts(items []persistence.GamePost) []*model.SocialGamePost {
	var result []*model.SocialGamePost
	for _, item := range items {
		result = append(result, mapSocialGamePost(item))
	}
	return result
}

func mapSocialGamePost(item persistence.GamePost) *model.SocialGamePost {
	gp := mapGamePost(item, true)
	return &model.SocialGamePost{
		ID:       gp.ID,
		GamePost: gp,
	}
}

func mapGamePost(item persistence.GamePost, withVisibility bool) *model.GamePost {
	note := item.Note
	if withVisibility && (item.NoteVisibility == nil || *item.NoteVisibility != persistence.NoteVisibilityPublic) {
		note = nil
	}
	return &model.GamePost{
		ID:             fmt.Sprintf("%s#%s", item.UserId, item.GameId),
		Note:           note,
		NoteVisibility: mapNoteVisibility(item.NoteVisibility),
		Date:           scalar.Epoch(item.Date),
		WinnerForecast: mapWinnerForecast(item.UserPrediction),
		Rating:         item.Rating,
		Model:          &item,
	}
}

func mapGamePosts(posts []persistence.GamePost) []*model.GamePost {
	res := make([]*model.GamePost, 0)
	for _, post := range posts {
		res = append(res, mapGamePost(post, false))
	}
	return res
}

func mapWinnerForecast(prediction *persistence.Winner) *api.Winner {
	if prediction == nil {
		return nil
	}

	var result api.Winner
	switch *prediction {
	case persistence.HomeWinner:
		result = api.Home
		break
	case persistence.AwayWinner:
		result = api.Away
		break
	case persistence.Tie:
		result = api.Tie
		break
	}
	return &result
}

func revMapWinnerForecast(prediction *api.Winner) *persistence.Winner {
	if prediction == nil {
		return nil
	}

	var result persistence.Winner
	switch *prediction {
	case api.Home:
		result = persistence.HomeWinner
		break
	case api.Away:
		result = persistence.AwayWinner
		break
	case api.Tie:
		result = persistence.Tie
		break
	}
	return &result
}

type LeagueSeasonId struct {
	LeagueId string
	SeasonId string
}

func (id LeagueSeasonId) String() string {
	return fmt.Sprintf("%s#%s", id.LeagueId, id.SeasonId)
}

type GameId struct {
	LeagueSeasonId *LeagueSeasonId
	GameId         string
}

func (id GameId) String() string {
	return fmt.Sprintf("%s#%s", id.LeagueSeasonId.String(), id.GameId)
}

type GamePostId struct {
	GameId *GameId
	UserId string
}

func (id GamePostId) String() string {
	return fmt.Sprintf("%s#%s", id.UserId, id.GameId.String())
}

func ParseGamePostId(id string) (*GamePostId, error) {
	user, gameId, err := decodeGamePostId(id)
	if err != nil {
		return nil, err
	}

	gid, err := ParseGameId(gameId)
	return &GamePostId{
		GameId: gid,
		UserId: user,
	}, nil
}

func ParseGameId(id string) (*GameId, error) {
	leagueSeasonId, gameId, err := decodeGameId(id)
	if err != nil {
		return nil, err
	}

	lid, err := ParseLeagueSeasonId(leagueSeasonId)
	if err != nil {
		return nil, err
	}

	return &GameId{
		LeagueSeasonId: lid,
		GameId:         gameId,
	}, nil

}

func ParseLeagueSeasonId(id string) (*LeagueSeasonId, error) {
	leagueId, seasonId, err := decodeLeagueSeasonId(id)
	if err != nil {
		return nil, err
	}

	return &LeagueSeasonId{
		LeagueId: leagueId,
		SeasonId: seasonId,
	}, nil
}

func encodeGameId(leagueSeasonId string, gameId string) string {
	return fmt.Sprintf("%s#%s", leagueSeasonId, gameId)
}

func decodeGameId(gameId string) (string, string, error) {
	parts := strings.Split(gameId, "#")
	if len(parts) != 3 {
		return "", "", fmt.Errorf("cannot decode game id %s", gameId)
	}
	return encodeLeagueSeasonId(parts[0], parts[1]), parts[2], nil
}

func decodeGamePostId(id string) (string, string, error) {
	parts := strings.Split(id, "#")
	if len(parts) != 4 {
		return "", "", fmt.Errorf("cannot decode game post id %s", id)
	}
	leagenseasonId := encodeLeagueSeasonId(parts[1], parts[2])
	gameId := encodeGameId(leagenseasonId, parts[3])

	return parts[0], gameId, nil
}

func encodeLeagueSeasonId(leagueId string, seasonId string) string {
	return fmt.Sprintf("%s#%s", leagueId, seasonId)
}

func decodeLeagueSeasonId(leagueSeasonId string) (string, string, error) {
	parts := strings.Split(leagueSeasonId, "#")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("cannot decode league season id %s", leagueSeasonId)
	}
	return parts[0], parts[1], nil
}

func mapFeedbacks(fbks []persistence.Feedback) []*model.Feedback {
	res := make([]*model.Feedback, len(fbks))
	for i, fbk := range fbks {
		res[i] = mapFeedback(&fbk)
	}

	return res
}

func mapFeedback(fbk *persistence.Feedback) *model.Feedback {
	return &model.Feedback{
		Date:         scalar.Epoch(fbk.Date),
		FeedbackType: model.FeedbackType(fbk.Type),
		Model:        fbk,
	}
}

func mapComment(cmt *persistence.Comment) *model.GamePostComment {
	return &model.GamePostComment{
		ID:      scalar.UUID(*cmt.ID),
		Date:    scalar.Epoch(cmt.Date),
		Comment: cmt.Text,
		ReplyTo: (*scalar.UUID)(cmt.ParentID),
		Model:   cmt,
	}
}

func mapComments(coms []persistence.Comment) []*model.GamePostComment {
	cns := make([]*model.GamePostComment, len(coms))
	for i, com := range coms {
		cns[i] = mapComment(&com)
	}
	return cns
}

func mapTeam(team *persistence.Team) *model.Team {
	return &model.Team{
		ID:          team.ID,
		Name:        team.Name,
		Logo:        &team.Logo,
		Colors:      team.Colors,
		Code:        team.Code,
		IsFavourite: false, // Managed by the resolver
		Model:       team,
	}
}

func mapUserProfile(u *user_store.UserDetails) *model.UserProfileInfo {
	if u == nil {
		return nil
	}

	return &model.UserProfileInfo{
		UserID:    u.UserID,
		FirstName: u.FirstName,
		LastName:  u.LastName,
		Picture:   u.Picture,
	}
}

func mapGamePostPics(ctx context.Context, pics []string) ([]*model.PictureMetadata, error) {
	metadata := make([]*model.PictureMetadata, len(pics))
	for n, pic := range pics {
		m, err := mapGamePostPic(ctx, pic)
		if err != nil {
			return nil, err
		}
		metadata[n] = m
	}
	return metadata, nil
}

func mapGamePostPic(ctx context.Context, pic string) (*model.PictureMetadata, error) {
	_, url, err := util.GetMetadataAndDownloadURL[map[string]interface{}](ctx, pic)
	if err != nil {
		return nil, err
	}
	return &model.PictureMetadata{
		ID:  pic,
		URL: url,
	}, nil
}

func mapUsers(users []user_store.UserDetails) []*model.UserProfileInfo {
	usersprofile := make([]*model.UserProfileInfo, len(users))
	for i, user := range users {
		usersprofile[i] = mapUserProfile(&user)
	}
	return usersprofile
}

func mapGame(game *persistence.Game) *model.Game {

	var winner api.Winner
	if game.AwayScore > game.HomeScore {
		winner = api.Away
	} else if game.AwayScore < game.HomeScore {
		winner = api.Home
	} else {
		winner = api.Tie
	}

	return &model.Game{
		AwayScore: aws.Float64(float64(game.AwayScore)),
		Date:      scalar.Epoch(game.Date),
		HomeScore: aws.Float64(float64(game.HomeScore)),
		ID:        strings.Replace(encodeGameId(game.LeagueSeasonID, game.ID), "#", "_", -1),
		Location:  &game.Location,
		Status:    mapGameStatus2(game.Status),
		Venue:     &game.Location,
		Winner:    &winner,
		Model:     game,
	}
}

func mapGameStatus(status persistence.GameStatus) api.GameStatus {
	switch status {
	case persistence.GameStatusScheduled:
		return api.Scheduled
	case persistence.GameStatusInProgress:
		return api.InProgress
	case persistence.GameStatusPostponed:
		return api.Postponed
	case persistence.GameStatusCompleted:
		return api.Completed
	case persistence.GameStatusCanceled:
		return api.Canceled
	default:
		return api.Scheduled
	}
}

func mapGameStatus2(status persistence.GameStatus) model.GameStatus {
	switch status {
	case persistence.GameStatusScheduled:
		return model.GameStatusScheduled
	case persistence.GameStatusInProgress:
		return model.GameStatusInProgress
	case persistence.GameStatusPostponed:
		return model.GameStatusPostponed
	case persistence.GameStatusCompleted:
		return model.GameStatusCompleted
	case persistence.GameStatusCanceled:
		return model.GameStatusCanceled
	default:
		return model.GameStatusScheduled
	}
}

func mapNoteVisibility(visibility *persistence.NoteVisibility) *model.Visibility {
	if visibility == nil {
		return nil
	}

	var result model.Visibility
	switch *visibility {
	case persistence.NoteVisibilityPublic:
		result = model.VisibilityPublic
		break
	case persistence.NoteVisibilityPrivate:
		result = model.VisibilityPrivate
		break
	}

	return &result
}

func revMapNoteVisibility(visibility *model.Visibility) *persistence.NoteVisibility {
	if visibility == nil {
		return nil
	}

	var result persistence.NoteVisibility
	switch *visibility {
	case model.VisibilityPublic:
		result = persistence.NoteVisibilityPublic
		break
	case model.VisibilityPrivate:
		result = persistence.NoteVisibilityPrivate
		break
	}

	return &result
}

func MapUserPlaces(places []persistence.UserPlace) []*model.UserPlace {
	result := make([]*model.UserPlace, len(places))
	for i, place := range places {

		result[i] = MapUserPlace(place)
	}

	return result
}

func ToApiSeason(season persistence.LeagueSeason, isLast bool) *model.Season {
	u, err := uuid.Parse(season.ID)
	if err != nil {
		log.Error().Msgf("cannot decode %s as an uuid", season.ID)
		return nil
	}
	return &model.Season{
		ID:     scalar.UUID(u),
		Name:   season.Name,
		From:   scalar.Epoch(season.StartDate),
		To:     scalar.Epoch(season.EndDate),
		IsLast: isLast,
		Model:  &season,
	}
}

func toFloat64(f *float32) *float64 {
	if f == nil {
		return nil
	}
	ff := float64(*f)

	return &ff

}

func toUserInfo(friends *[]api.ContactInfo) []*model.UserProfileInfo {
	if friends == nil {
		return nil
	}
	res := make([]*model.UserProfileInfo, 0, len(*friends))
	for _, f := range *friends {
		// Default values
		uid := ""
		first := ""
		last := ""
		pic := (*string)(nil)
		following := false

		if f.UserId != nil {
			uid = *f.UserId
		}
		if f.FirstName != nil {
			first = *f.FirstName
		}
		if f.LastName != nil {
			last = *f.LastName
		}
		if f.Picture != nil {
			pic = f.Picture
		}
		if f.Following != nil {
			following = *f.Following
		}

		res = append(res, &model.UserProfileInfo{
			UserID:    uid,
			FirstName: first,
			LastName:  last,
			Picture:   pic,
			Following: following,
		})
	}
	return res
}
