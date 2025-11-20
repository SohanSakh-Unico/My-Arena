package persistence

import (
	"context"
	"fmt"
	"sort"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// UserPlacePrefix is the prefix used for UserPlace sort keys
const UserPlacePrefix = "USERPLACE#"

type DisplayName struct {
	Text         string `dynamodbav:"Text" json:"text"`
	LanguageCode string `dynamodbav:"LanguageCode" json:"language_code"`
}

type Geolocation struct {
	Latitude  float64 `dynamodbav:"Latitude" json:"latitude"`
	Longitude float64 `dynamodbav:"Longitude" json:"longitude"`
}

type Place struct {
	ID               string      `dynamodbav:"Id" json:"id"`
	DisplayName      DisplayName `dynamodbav:"DisplayName" json:"display_name"`
	FormattedAddress string      `dynamodbav:"FormattedAddress" json:"formatted_address"`
	Location         Geolocation `dynamodbav:"Location" json:"location"`
	Types            []string    `dynamodbav:"Types" json:"types"`
	WebsiteUri       string      `dynamodbav:"WebsiteUri" json:"website_uri"`
}

type PlaceCategory string

const (
	AtHomePlaceCategory    PlaceCategory = "HOME"
	AtGamePlaceCategory    PlaceCategory = "GAME"
	AtFriendsPlaceCategory PlaceCategory = "FRIENDS"
	AtPubPlaceCategory     PlaceCategory = "PUB"
	AtOtherPlaceCategory   PlaceCategory = "OTHER"
)

type UserPlace struct {
	UserId           *string        `dynamodbav:"UserId" json:"user_id"`
	ID               string         `dynamodbav:"Id" json:"id"`
	DisplayName      *DisplayName   `dynamodbav:"DisplayName" json:"display_name"`
	FormattedAddress *string        `dynamodbav:"FormattedAddress" json:"formatted_address"`
	Location         *Geolocation   `dynamodbav:"Location" json:"location"`
	Types            *[]string      `dynamodbav:"Types" json:"types"`
	WebsiteUri       *string        `dynamodbav:"WebsiteUri" json:"website_uri"`
	Tag              *string        `dynamodbav:"Tag" json:"tag"`
	LastTimeUsed     *time.Time     `dynamodbav:"LastTimeUsed" json:"last_time_used"`
	Category         *PlaceCategory `dynamodbav:"Category" json:"place_category"`
}

// UpsertUserPlace creates or updates a user place
func (db *Database) UpsertUserPlace(ctx context.Context, userPlace *UserPlace) error {
	// If a mock database is set, use it
	if mockDB != nil {
		return fmt.Errorf("mock database not implemented for UserPlace")
	}

	// Validate required fields
	if userPlace.UserId == nil {
		return fmt.Errorf("UserId is required for creating a user place")
	}
	if userPlace.ID == "" {
		return fmt.Errorf("ID is required for creating a user place")
	}
	if userPlace.Tag == nil || *userPlace.Tag == "" {
		return fmt.Errorf("tag is required for creating a user place")
	}

	// Set LastTimeUsed if not provided
	t := time.Now()
	userPlace.LastTimeUsed = &t

	// Marshal the user place to a DynamoDB item
	item, err := attributevalue.MarshalMap(userPlace)
	if err != nil {
		return err
	}

	// Create the PutItemInput with the appropriate keys and entity type
	// Encode the userId along with the entity name in the EntityType field
	entityTypeValue := fmt.Sprintf("USER_PLACE#%s", *userPlace.UserId)
	input := &dynamodb.PutItemInput{
		TableName: aws.String(TableName),
		Item: map[string]types.AttributeValue{
			PKField:    &types.AttributeValueMemberS{Value: UserPrefix + *userPlace.UserId},
			SKField:    &types.AttributeValueMemberS{Value: UserPlacePrefix + userPlace.ID},
			EntityType: &types.AttributeValueMemberS{Value: entityTypeValue},
			// Add Date attribute for EntityTypeDateIndex to work properly
			"Date": &types.AttributeValueMemberS{Value: userPlace.LastTimeUsed.Format(time.RFC3339)},
		},
	}

	// Add all the user place attributes to the item
	for k, v := range item {
		input.Item[k] = v
	}

	// Put the item in DynamoDB
	_, err = db.client.PutItem(ctx, input)
	return err
}

// GetUserPlaceByID retrieves a user place by user ID and place ID
func (db *Database) GetUserPlaceByID(ctx context.Context, userId string, placeId string) (*UserPlace, error) {
	// If a mock database is set, use it
	if mockDB != nil {
		return nil, fmt.Errorf("mock database not implemented for UserPlace")
	}

	// Create the GetItemInput with the appropriate keys
	input := &dynamodb.GetItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: UserPrefix + userId},
			SKField: &types.AttributeValueMemberS{Value: UserPlacePrefix + placeId},
		},
	}

	// Get the item from DynamoDB
	result, err := db.client.GetItem(ctx, input)
	if err != nil {
		return nil, err
	}

	// If no item was found, return nil
	if result.Item == nil {
		return nil, nil
	}

	// Unmarshal the item to a UserPlace
	var userPlace UserPlace
	err = attributevalue.UnmarshalMap(result.Item, &userPlace)
	return &userPlace, err
}

// DeleteUserPlace deletes a user place
func (db *Database) DeleteUserPlace(ctx context.Context, userId string, placeId string) error {
	// If a mock database is set, use it
	if mockDB != nil {
		return fmt.Errorf("mock database not implemented for UserPlace")
	}

	// Create the DeleteItemInput with the appropriate keys
	input := &dynamodb.DeleteItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: UserPrefix + userId},
			SKField: &types.AttributeValueMemberS{Value: UserPlacePrefix + placeId},
		},
	}

	// Delete the item from DynamoDB
	_, err := db.client.DeleteItem(ctx, input)
	return err
}

// SearchPlacesByUser retrieves all places for a user, ordered by Tag
func (db *Database) SearchPlacesByUser(ctx context.Context, userId string) ([]UserPlace, error) {
	// If a mock database is set, use it
	if mockDB != nil {
		return nil, fmt.Errorf("mock database not implemented for UserPlace")
	}

	// Create the QueryInput to get all places for the user
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		KeyConditionExpression: aws.String("#pk = :pkValue AND begins_with(#sk, :skPrefix)"),
		ExpressionAttributeNames: map[string]string{
			"#pk": PKField,
			"#sk": SKField,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pkValue":  &types.AttributeValueMemberS{Value: UserPrefix + userId},
			":skPrefix": &types.AttributeValueMemberS{Value: UserPlacePrefix},
		},
	}

	// Query DynamoDB
	result, err := db.client.Query(ctx, input)
	if err != nil {
		return nil, err
	}

	// Unmarshal the items to UserPlaces
	var userPlaces []UserPlace
	err = attributevalue.UnmarshalListOfMaps(result.Items, &userPlaces)
	if err != nil {
		return nil, err
	}

	// Sort the user places by Tag
	sort.Slice(userPlaces, func(i, j int) bool {
		return *userPlaces[i].Tag < *userPlaces[j].Tag
	})

	return userPlaces, nil
}

// SearchPlacesByUserOrderedByLastTimeUsed retrieves all places for a user, ordered by LastTimeUsed
// Uses the EntityTypeDateIndex GSI with encoded userId in the EntityType field
func (db *Database) SearchPlacesByUserOrderedByLastTimeUsed(ctx context.Context, userId string) ([]UserPlace, error) {
	// If a mock database is set, use it
	if mockDB != nil {
		return nil, fmt.Errorf("mock database not implemented for UserPlace")
	}

	// Create the QueryInput to get all places for the user
	// Use the EntityTypeDateIndex GSI with encoded userId in the EntityType field
	entityTypeValue := fmt.Sprintf("USER_PLACE#%s", userId)
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		IndexName:              aws.String("EntityTypeDateIndex"),
		KeyConditionExpression: aws.String("#et = :entityType"),
		ExpressionAttributeNames: map[string]string{
			"#et": EntityType,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":entityType": &types.AttributeValueMemberS{Value: entityTypeValue},
		},
		ScanIndexForward: aws.Bool(false), // Descending order (newest first)
	}

	// Query DynamoDB
	result, err := db.client.Query(ctx, input)
	if err != nil {
		return nil, err
	}

	// Unmarshal the items to UserPlaces
	var userPlaces []UserPlace
	err = attributevalue.UnmarshalListOfMaps(result.Items, &userPlaces)
	if err != nil {
		return nil, err
	}

	return userPlaces, nil
}

// BulkUpsertUserPlaces creates or updates multiple user places for a given user
func (db *Database) BulkUpsertUserPlaces(ctx context.Context, userId string, userPlaces []UserPlace) error {
	// If a mock database is set, use it
	if mockDB != nil {
		return fmt.Errorf("mock database not implemented for UserPlace")
	}

	// Validate that we have places to upsert
	if len(userPlaces) == 0 {
		return nil // Nothing to do
	}

	// Validate that all places have the same user ID
	for _, place := range userPlaces {
		if *place.UserId != userId {
			return fmt.Errorf("all places must have the same user ID")
		}
	}

	// Process places in batches of 25 (DynamoDB batch write limit)
	batchSize := 25
	for i := 0; i < len(userPlaces); i += batchSize {
		end := i + batchSize
		if end > len(userPlaces) {
			end = len(userPlaces)
		}
		batch := userPlaces[i:end]

		// Create a batch write request
		writeRequests := make([]types.WriteRequest, len(batch))
		for j, place := range batch {
			// Set LastTimeUsed if not provided
			t := time.Now()
			place.LastTimeUsed = &t

			// Marshal the user place to a DynamoDB item
			item, err := attributevalue.MarshalMap(place)
			if err != nil {
				return err
			}

			// Add the key attributes
			item[PKField] = &types.AttributeValueMemberS{Value: UserPrefix + *place.UserId}
			item[SKField] = &types.AttributeValueMemberS{Value: UserPlacePrefix + place.ID}
			// Encode the userId along with the entity name in the EntityType field
			entityTypeValue := fmt.Sprintf("USER_PLACE#%s", *place.UserId)
			item[EntityType] = &types.AttributeValueMemberS{Value: entityTypeValue}
			// Add Date attribute for EntityTypeDateIndex to work properly
			item["Date"] = &types.AttributeValueMemberS{Value: place.LastTimeUsed.Format(time.RFC3339)}

			// Create a put request
			writeRequests[j] = types.WriteRequest{
				PutRequest: &types.PutRequest{
					Item: item,
				},
			}
		}

		// Execute the batch write
		input := &dynamodb.BatchWriteItemInput{
			RequestItems: map[string][]types.WriteRequest{
				TableName: writeRequests,
			},
		}

		// BatchWriteItem has a limit of 25 items per request
		_, err := db.client.BatchWriteItem(ctx, input)
		if err != nil {
			return err
		}
	}

	return nil
}
