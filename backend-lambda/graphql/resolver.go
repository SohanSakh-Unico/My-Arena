package graphql

import (
	"context"
	"github.com/HowlandMobile/myarena-backend/backend-lambda/persistence"
)

// This file will not be regenerated automatically.
//
// It serves as dependency injection for your app, add any dependencies you require here.

// Resolver is the resolver root.
type Resolver struct {
	db      *persistence.Database
	loaders *DataLoaders
}

func NewResolver(ctx context.Context) (*Resolver, error) {
	db, err := persistence.NewDatabaseFromContext(ctx)
	if err != nil {
		return nil, err
	}

	loaders := NewDataLoaders(db)

	return &Resolver{db: db, loaders: loaders}, nil

}

// Query returns the query resolver.
/*
func (r *Resolver) Query() generated.QueryResolver {
	return &queryResolver{r}
}

// Mutation returns the mutation resolver.
func (r *Resolver) Mutation() generated.MutationResolver {
	return &mutationResolver{r}
}

// User returns the user resolver.
func (r *Resolver) User() generated.UserResolver {
	return &userResolver{r}
}
*/
//type userResolver struct{ *Resolver }

// User resolves the user query
/*
func (r *queryResolver) User(ctx context.Context) (*model.User, error) {
	// Get the user info from the auth package
	userInfo, ok := ctx.Value("user").(*auth.UserInfo)
	if !ok || userInfo == nil {
		return nil, fmt.Errorf("no user found")
	}

	// Recycle user me
	err := userHandlers.GetFullUserInfo(ctx, userInfo)
	if err != nil {
		return nil, err
	}

	// Convert auth.UserInfo to model.User
	user := &model.User{
		UserID:           userInfo.UserID,
		Username:         userInfo.Username,
		FirstName:        userInfo.FirstName,
		LastName:         userInfo.LastName,
		Email:            userInfo.Email,
		PhoneNumber:      userInfo.PhoneNumber,
		OnboardingStatus: userInfo.OnboardingStatus,
		Picture:          userInfo.Picture,
	}

	return user, nil
}


// Places resolves the places query
func (r *queryResolver) Places(ctx context.Context, query string, latitude *float64, longitude *float64) ([]*model.UserPlace, error) {
	places, err := google.SearchPlacesV2(query, latitude, longitude)
	if err != nil {
		return nil, err
	}

	// Convert the places to model.UserPlace
	result := make([]*model.UserPlace, len(places))
	for i, place := range places {
		result[i] = &model.UserPlace{
			ID: place.ID,
			DisplayName: &model.DisplayName{
				Text:         place.DisplayName.Text,
				LanguageCode: place.DisplayName.LanguageCode,
			},
			FormattedAddress: place.FormattedAddress,
			Location: &model.Geolocation{
				Latitude:  place.Location.Latitude,
				Longitude: place.Location.Longitude,
			},
			Types:      place.Types,
			WebsiteURI: &place.WebsiteUri,
			Distance:   place.Distance,
		}
	}

	return result, nil
}

*/

// Places resolves the user.places field
/*
func (r *userResolver) Places(ctx context.Context, obj *model.User, sortByLastUsed *bool) ([]*model.UserPlace, error) {
	if obj.UserID == nil {
		return nil, nil
	}

	// Create a database connection
	db, err := persistence.NewDatabaseFromContext(ctx)
	if err != nil {
		return nil, err
	}

	// Get the user places from the database
	var places []persistence.UserPlace
	if sortByLastUsed != nil && *sortByLastUsed {
		places, err = db.SearchPlacesByUserOrderedByLastTimeUsed(ctx, *obj.UserID)
	} else {
		places, err = db.SearchPlacesByUser(ctx, *obj.UserID)
	}
	if err != nil {
		return nil, err
	}

	// Convert the places to model.UserPlace
	result := make([]*model.UserPlace, len(places))
	for i, place := range places {
		result[i] = &model.UserPlace{
			UserID: place.UserId,
			ID:     place.ID,
			Tag:    &place.Tag,
			DisplayName: &model.DisplayName{
				Text:         place.DisplayName.Text,
				LanguageCode: place.DisplayName.LanguageCode,
			},
			FormattedAddress: place.FormattedAddress,
			Location: &model.Geolocation{
				Latitude:  place.Location.Latitude,
				Longitude: place.Location.Longitude,
			},
			Types:      place.Types,
			WebsiteURI: &place.WebsiteUri,
		}
		if place.LastTimeUsed != nil {
			lastTimeUsed := model.Epoch(*place.LastTimeUsed)
			result[i].LastTimeUsed = &lastTimeUsed
		}
	}

	return result, nil
}
*/
// UpsertUserPlace creates or updates a user place
/*
func (r *mutationResolver) UpsertUserPlace(ctx context.Context, place model.UserPlaceInput) (*model.UserPlace, error) {
	// Get the user info from the context
	userInfo, ok := ctx.Value("user").(*auth.UserInfo)
	if !ok || userInfo == nil || userInfo.UserID == nil {
		return nil, fmt.Errorf("user not authenticated")
	}

	// Convert model.UserPlaceInput to persistence.UserPlace
	userPlace := persistence.UserPlace{
		UserId: userInfo.UserID,
		ID:     *place.ID,
		Tag:    *place.Tag,
		DisplayName: persistence.DisplayName{
			Text:         place.DisplayName.Text,
			LanguageCode: place.DisplayName.LanguageCode,
		},
		FormattedAddress: place.FormattedAddress,
		Location: persistence.Geolocation{
			Latitude:  place.Location.Latitude,
			Longitude: place.Location.Longitude,
		},
		Types:      place.Types,
		WebsiteUri: *place.WebsiteURI,
	}
	t := time.Now()
	userPlace.LastTimeUsed = &t

	// Create a database connection
	db, err := persistence.NewDatabaseFromContext(ctx)
	if err != nil {
		return nil, err
	}

	// Upsert the user place
	err = db.UpsertUserPlace(ctx, &userPlace)
	if err != nil {
		return nil, fmt.Errorf("failed to upsert place: %v", err)
	}

	// Convert persistence.UserPlace to model.UserPlace
	result := &model.UserPlace{
		UserID: userPlace.UserId,
		ID:     userPlace.ID,
		Tag:    &userPlace.Tag,
		DisplayName: &model.DisplayName{
			Text:         userPlace.DisplayName.Text,
			LanguageCode: userPlace.DisplayName.LanguageCode,
		},
		FormattedAddress: userPlace.FormattedAddress,
		Location: &model.Geolocation{
			Latitude:  userPlace.Location.Latitude,
			Longitude: userPlace.Location.Longitude,
		},
		Types:      userPlace.Types,
		WebsiteURI: &userPlace.WebsiteUri,
	}
	if userPlace.LastTimeUsed != nil {
		lastTimeUsed := model.Epoch(*userPlace.LastTimeUsed)
		result.LastTimeUsed = &lastTimeUsed
	}

	return result, nil
}
*/
// DeleteUserPlace deletes a user place
/*
func (r *mutationResolver) DeleteUserPlace(ctx context.Context, id string) (bool, error) {
	// Get the user info from the context
	userInfo, ok := ctx.Value("user").(*auth.UserInfo)
	if !ok || userInfo == nil || userInfo.UserID == nil {
		return false, fmt.Errorf("user not authenticated")
	}

	// Create a database connection
	db, err := persistence.NewDatabaseFromContext(ctx)
	if err != nil {
		return false, err
	}

	// Delete the user place
	err = db.DeleteUserPlace(ctx, *userInfo.UserID, id)
	if err != nil {
		return false, err
	}

	return true, nil
}
*/
