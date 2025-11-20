package api

import (
	"strings"
	"time"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/user_store"
)

func ToApiTeam(team persistence.Team, favourite bool) Team {
	return Team{
		Id:          team.ID,
		Name:        team.Name,
		Description: &team.Name,
		Logo:        &team.Logo,
		Colors:      &team.Colors,
		Code:        team.Code,

		Favourite: &favourite,
	}
}

func ToApiTeamNoFav(team persistence.Team) Team {
	return Team{
		Id:     team.ID,
		Name:   team.Name,
		Logo:   &team.Logo,
		Colors: &team.Colors,
		Code:   team.Code,

		Favourite: nil,
	}

}

func ToApiLeague(league persistence.League) League {
	return League{
		Id:          league.ID,
		Logo:        &league.Logo,
		Colors:      league.Colors,
		Name:        league.Name,
		Description: &league.Description,
	}
}

// ToGamePost converts a GamePostRequest to a persistence.GamePost
func ToGamePost(request *GamePost) *persistence.GamePost {
	// Extract friend IDs
	var friendIDs []string
	if request.Friends != nil {
		friendIDs = make([]string, 0, len(*request.Friends))
		for _, friend := range *request.Friends {
			friendIDs = append(friendIDs, *friend.UserId)
		}
	}

	// Extract picture IDs
	var pictureIDs []string
	if request.Pictures != nil {
		pictureIDs = make([]string, 0, len(*request.Pictures))
		for _, picture := range *request.Pictures {
			if picture.Delete == nil || !*picture.Delete { // Only include pictures that aren't marked for deletion
				pictureIDs = append(pictureIDs, (*picture.Id).String())
			}
		}
	}

	noteVisibility := persistence.NoteVisibilityPrivate
	if request.NoteVisibility != nil {
		noteVisibility = persistence.NoteVisibility(*request.NoteVisibility)
	}

	location := ToUserPlace(request.Location)

	return &persistence.GamePost{
		Rating:         request.Rating,
		Friends:        friendIDs,
		Note:           request.Note,
		Location:       location,
		Pictures:       pictureIDs,
		NoteVisibility: &noteVisibility,
		UserPrediction: (*persistence.Winner)(request.WinnerPrediction),
	}
}

func ToTime(dt *int64) *time.Time {
	if dt == nil {
		return nil
	}
	res := time.Unix(*dt, 0)
	return &res
}

func ToUserPlace(location *Place) *persistence.UserPlace {
	if location == nil {
		return nil
	}
	id := ""
	if location.Id != nil {
		id = *location.Id
	}
	return &persistence.UserPlace{
		ID:               id,
		DisplayName:      ToDisplayName(location.DisplayName),
		Location:         ToGeolocation(location.Location),
		WebsiteUri:       location.WebsiteUrl,
		Tag:              location.Tag,
		Types:            location.Types,
		FormattedAddress: location.FormattedAddress,
		LastTimeUsed:     ToTime(location.LastTimeUsed),
		Category:         revMapPlaceCategory(location.PlaceCategory),
	}
}

func ToGeolocation(location *GeoLocation) *persistence.Geolocation {
	if location == nil {
		return nil
	}
	return &persistence.Geolocation{
		Latitude:  *location.Latitude,
		Longitude: *location.Longitude,
	}
}

func orElse(ptr *string, def string) string {
	if ptr == nil {
		return def
	}
	return *ptr
}

func ToDisplayName(name *DisplayName) *persistence.DisplayName {
	if name == nil {
		return nil
	}

	return &persistence.DisplayName{
		Text:         *name.Text,
		LanguageCode: orElse(name.LanguageCode, ""),
	}
}

func DecodeGameId(encodedId string) string {
	return strings.Replace(encodedId, "_", "#", -1)
}

func EncodeGameId(decodedId string) string {
	return strings.Replace(decodedId, "#", "_", -1)
}

func ToContactInfos(details []user_store.UserDetails) []ContactInfo {
	result := make([]ContactInfo, 0, len(details))
	for _, ctx := range details {
		result = append(result, ToContactInfo(ctx))
	}
	return result
}

func ToContactInfo(ctx user_store.UserDetails) ContactInfo {
	return ContactInfo{
		Email:       &ctx.Email,
		FirstName:   &ctx.FirstName,
		LastName:    &ctx.LastName,
		PhoneNumber: &ctx.PhoneNumber,
		Picture:     ctx.Picture,
		UserId:      &ctx.UserID,
		Username:    &ctx.Username,
	}
}

func inferPlaceCategoryFromTypes(types *[]string) PlacePlaceCategory {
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
				return AtPub
			case "arena", "stadium":
				return AtGame
			default:
				return Other
			}
		}

	}
	return Other
}

func mapPlaceCategory(cat persistence.PlaceCategory) PlacePlaceCategory {
	switch cat {
	case persistence.AtHomePlaceCategory:
		return AtHome
	case persistence.AtGamePlaceCategory:
		return AtGame
	case persistence.AtPubPlaceCategory:
		return AtPub
	case persistence.AtFriendsPlaceCategory:
		return AtFriend
	default:
		return Other
	}
}

func revMapPlaceCategory(cat *PlacePlaceCategory) *persistence.PlaceCategory {
	if cat == nil {
		return nil
	}
	res := persistence.AtOtherPlaceCategory
	switch *cat {
	case AtHome:
		res = persistence.AtHomePlaceCategory
		break
	case AtGame:
		res = persistence.AtGamePlaceCategory
		break
	case AtPub:
		res = persistence.AtPubPlaceCategory
		break
	case AtFriend:
		res = persistence.AtFriendsPlaceCategory
		break
	}
	return &res
}

func placeCategory(cat *persistence.PlaceCategory, types []string) *PlacePlaceCategory {
	res := Other
	if cat != nil {
		res = mapPlaceCategory(*cat)
	} else {
		res = inferPlaceCategoryFromTypes(&types)
	}

	return &res
}

func ToApiPlace(location *persistence.UserPlace) *Place {
	if location == nil {
		return nil
	}
	types := &[]string{}
	if location.Types != nil {
		types = location.Types
	}
	return &Place{
		DisplayName:      ToApiDisplayName(location.DisplayName),
		FormattedAddress: location.FormattedAddress,
		Id:               &location.ID,
		Location:         ToApiLocation(location.Location),
		Tag:              location.Tag,
		Types:            location.Types,
		WebsiteUrl:       location.WebsiteUri,
		PlaceCategory:    placeCategory(location.Category, *types),
	}
}

func ToApiLocation(location *persistence.Geolocation) *GeoLocation {
	if location == nil {
		return nil
	}
	return &GeoLocation{
		Latitude:  &location.Latitude,
		Longitude: &location.Longitude,
	}
}

func ToApiDisplayName(name *persistence.DisplayName) *DisplayName {
	if name == nil {
		return nil
	}
	return &DisplayName{
		Text:         &name.Text,
		LanguageCode: &name.LanguageCode,
	}
}
