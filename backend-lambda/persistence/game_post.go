package persistence

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/rs/zerolog/log"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/util"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

// GamePostPrefix is the prefix used for GamePost sort keys
const GamePostPrefix = "GAMEPOST#"

type Location struct {
	PlaceID   string `dynamodbav:"PlaceID" json:"place_id"`
	Name      string `dynamodbav:"Name" json:"name"`
	Latitude  string `dynamodbav:"Latitude" json:"latitude"`
	Longitude string `dynamodbav:"Longitude" json:"longitude"`
}

type NoteVisibility string

const (
	NoteVisibilityPublic  NoteVisibility = "PUBLIC"
	NoteVisibilityPrivate NoteVisibility = "PRIVATE"
)

type GamePost struct {
	Date           time.Time       `dynamodbav:"Date"`
	UserId         string          `dynamodbav:"UserId"`
	GameId         string          `dynamodbav:"GameId"`
	Location       *UserPlace      `dynamodbav:"Location"`
	Pictures       []string        `dynamodbav:"Pictures"`
	Friends        []string        `dynamodbav:"Friends"`
	Note           *string         `dynamodbav:"Note"`
	Rating         *float64        `dynamodbav:"RatingFloat"`
	NoteVisibility *NoteVisibility `dynamodbav:"NoteVisibility"`
	UserPrediction *Winner         `dynamodbav:"UserPrediction"`
}

// CreateGamePost creates a new game post
func (db *Database) CreateGamePost(ctx context.Context, gamePost *GamePost) error {
	// Note: Mock database support is not implemented for GamePost methods

	// Validate required fields
	if gamePost.UserId == "" {
		return fmt.Errorf("UserId is required for creating a game post")
	}
	if gamePost.GameId == "" {
		return fmt.Errorf("GameId is required for creating a game post")
	}

	// Set the date if not provided
	if gamePost.Date.IsZero() {
		gamePost.Date = time.Now()
	}

	// Check if a game post already exists for this user and game
	existingPost, err := db.HasPostByUserAndGame(ctx, gamePost.UserId, gamePost.GameId)
	if err != nil {
		return fmt.Errorf("error checking for existing game post: %w", err)
	}
	if existingPost {
		return fmt.Errorf("a game post already exists for user %s and game %s", gamePost.UserId, gamePost.GameId)
	}

	// Marshal the game post to a DynamoDB item
	item, err := attributevalue.MarshalMap(gamePost)
	if err != nil {
		return err
	}

	// Create the PutItemInput with the appropriate keys and entity type
	input := &dynamodb.PutItemInput{
		TableName: aws.String(TableName),
		Item: map[string]types.AttributeValue{
			PKField:    &types.AttributeValueMemberS{Value: UserPrefix + gamePost.UserId},
			SKField:    &types.AttributeValueMemberS{Value: GamePostPrefix + gamePost.GameId},
			EntityType: &types.AttributeValueMemberS{Value: "GAME_POST"},
			// GSI2 used to query gameposts of a user ordered by date
			PK2Field: &types.AttributeValueMemberS{Value: GamePostPrefix + UserPrefix + gamePost.UserId},
			SK2Field: &types.AttributeValueMemberS{Value: gamePost.Date.Format(time.RFC3339)},
		},
	}

	// Add all the game post attributes to the item
	for k, v := range item {
		input.Item[k] = v
	}

	// Put the item in DynamoDB
	_, err = db.client.PutItem(ctx, input)
	return err
}

// GetGamePostByUserAndGame retrieves a game post by user ID and game ID
func (db *Database) GetGamePostByUserAndGame(ctx context.Context, userId string, gameId string) (*GamePost, error) {
	// Note: Mock database support is not implemented for GamePost methods

	// Create the GetItemInput with the appropriate keys
	input := &dynamodb.GetItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: UserPrefix + userId},
			SKField: &types.AttributeValueMemberS{Value: GamePostPrefix + gameId},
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

	// Unmarshal the item to a GamePost
	var gamePost GamePost
	err = attributevalue.UnmarshalMap(result.Item, &gamePost)
	return &gamePost, err
}
func (db *Database) HasPostByUserAndGame(ctx context.Context, userId string, gameId string) (bool, error) {
	// Note: Mock database support is not implemented for GamePost methods

	// Create the GetItemInput with the appropriate keys
	input := &dynamodb.GetItemInput{
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: UserPrefix + userId},
			SKField: &types.AttributeValueMemberS{Value: GamePostPrefix + gameId},
		},
		TableName:       aws.String(TableName),
		AttributesToGet: []string{PKField, SKField, EntityType},
	}

	// Get the item from DynamoDB
	result, err := db.client.GetItem(ctx, input)
	if err != nil {
		return false, err
	}

	// If no item was found, return nil
	if result.Item == nil {
		return false, nil
	}

	return true, err
}

func (db *Database) ReindexGamePost(ctx context.Context) error {
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		IndexName:              aws.String("EntityTypeDateIndex"),
		KeyConditionExpression: aws.String("#et = :entityType"),
		ExpressionAttributeNames: map[string]string{
			"#et": EntityType,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":entityType": &types.AttributeValueMemberS{Value: "GAME_POST"},
		},
		Limit: aws.Int32(100),
	}

	iter, err := util.NewQueryProcessorIterator(ctx, db.client, input, theGamePostMapper)
	if err != nil {
		return err
	}

	for item, _, err := iter.Next(ctx); err == nil && item != nil; item, _, err = iter.Next(ctx) {
		log.Info().Msgf("Reindexing gamepost %s::%s", item.UserId, item.GameId)
		err = db.UpdateGamePost(ctx, item)
	}

	return err
}

// UpdateGamePost updates an existing game post
func (db *Database) UpdateGamePost(ctx context.Context, gamePost *GamePost) error {
	// Note: Mock database support is not implemented for GamePost methods

	// Validate required fields
	if gamePost.UserId == "" {
		return fmt.Errorf("UserId is required for updating a game post")
	}
	if gamePost.GameId == "" {
		return fmt.Errorf("GameId is required for updating a game post")
	}

	// Check if the game post exists
	existingPost, err := db.GetGamePostByUserAndGame(ctx, gamePost.UserId, gamePost.GameId)
	if err != nil {
		return fmt.Errorf("error checking for existing game post: %w", err)
	}
	if existingPost == nil {
		return db.CreateGamePost(ctx, gamePost)
	}

	// Marshal the game post to a DynamoDB item
	item, err := attributevalue.MarshalMap(gamePost)
	if err != nil {
		return err
	}

	// Create the PutItemInput with the appropriate keys and entity type
	input := &dynamodb.PutItemInput{
		TableName: aws.String(TableName),
		Item: map[string]types.AttributeValue{
			PKField:    &types.AttributeValueMemberS{Value: UserPrefix + gamePost.UserId},
			SKField:    &types.AttributeValueMemberS{Value: GamePostPrefix + gamePost.GameId},
			EntityType: &types.AttributeValueMemberS{Value: "GAME_POST"},
			PK2Field:   &types.AttributeValueMemberS{Value: GamePostPrefix + UserPrefix + gamePost.UserId},
			SK2Field:   &types.AttributeValueMemberS{Value: gamePost.Date.Format(time.RFC3339)},
		},
	}

	// Add all the game post attributes to the item
	for k, v := range item {
		input.Item[k] = v
	}

	// Put the item in DynamoDB
	_, err = db.client.PutItem(ctx, input)
	return err
}

// DeleteGamePost deletes a game post
func (db *Database) DeleteGamePost(ctx context.Context, userId string, gameId string) error {
	// Note: Mock database support is not implemented for GamePost methods

	// Create the DeleteItemInput with the appropriate keys
	input := &dynamodb.DeleteItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: UserPrefix + userId},
			SKField: &types.AttributeValueMemberS{Value: GamePostPrefix + gameId},
		},
	}

	// Delete the item from DynamoDB
	_, err := db.client.DeleteItem(ctx, input)
	return err
}

// GetGamePostsByUser retrieves all game posts for a user, ordered by date
func (db *Database) GetGamePostsByUser(ctx context.Context, userId string) ([]GamePost, error) {
	// Use mock database if available
	if mockDB != nil {
		posts := mockDB.GamePosts[userId]
		// return a copy to avoid external mutation
		res := make([]GamePost, len(posts))
		copy(res, posts)
		return res, nil
	}

	// Create the QueryInput to get all game posts for the user
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		IndexName:              aws.String("GSI2"),
		KeyConditionExpression: aws.String("#pk = :pkValue"),
		ExpressionAttributeNames: map[string]string{
			"#pk": PK2Field,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pkValue": &types.AttributeValueMemberS{Value: GamePostPrefix + UserPrefix + userId},
		},
		ScanIndexForward: aws.Bool(false),
	}

	// Query DynamoDB
	result, err := db.client.Query(ctx, input)
	if err != nil {
		return nil, err
	}

	// Unmarshal the items to GamePosts
	var gamePosts []GamePost
	err = attributevalue.UnmarshalListOfMaps(result.Items, &gamePosts)
	if err != nil {
		return nil, err
	}

	return gamePosts, nil
}

// gamePostMapper implements the ItemMapper interface for GamePost
type gamePostMapper struct{}

func (g gamePostMapper) MapItem(item map[string]types.AttributeValue) (GamePost, error) {
	var gamePost GamePost
	err := attributevalue.UnmarshalMap(item, &gamePost)
	return gamePost, err
}

var theGamePostMapper = gamePostMapper{}

// SearchGamePostsByUser searches for game posts by user with pagination using the EntityTypeDateIndex
func (db *Database) SearchGamePostsByUser(ctx context.Context, userId string, startTime *time.Time, endTime *time.Time, pagination *PaginationParams, order Order) (PaginatedResult[GamePost], error) {
	// Note: Mock database support is not implemented for GamePost methods

	scanForward := order == ASC
	// Use the EntityTypeDateIndex GSI to find game posts
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		IndexName:              aws.String("GSI2"),
		KeyConditionExpression: aws.String("#pk = :pkValue"),
		ExpressionAttributeNames: map[string]string{
			"#pk": PK2Field,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pkValue": &types.AttributeValueMemberS{Value: GamePostPrefix + UserPrefix + userId},
		},
		ScanIndexForward: &scanForward,
	}

	// Add date range conditions if provided
	if startTime != nil || endTime != nil {
		dateConditions := []string{}
		if startTime != nil {
			dateConditions = append(dateConditions, "#date >= :startDate")
			input.ExpressionAttributeNames["#date"] = SK2Field
			input.ExpressionAttributeValues[":startDate"] = &types.AttributeValueMemberS{Value: startTime.Format(time.RFC3339)}
		}
		if endTime != nil {
			dateConditions = append(dateConditions, "#date <= :endDate")
			input.ExpressionAttributeNames["#date"] = SK2Field
			input.ExpressionAttributeValues[":endDate"] = &types.AttributeValueMemberS{Value: endTime.Format(time.RFC3339)}
		}

		if len(dateConditions) > 0 {
			dateConditionStr := strings.Join(dateConditions, " AND ")
			input.KeyConditionExpression = aws.String(fmt.Sprintf("%s AND %s", *input.KeyConditionExpression, dateConditionStr))
		}
	}

	// Apply pagination parameters if provided
	limit := 20
	if pagination != nil {
		if pagination.Limit > 0 {
			limit = pagination.Limit
			// The actual pages shouldn't be less than 100, so that we minimize the number of read requests
			l := pagination.Limit
			if l < 100 {
				l = 100
			}
			input.Limit = aws.Int32(int32(l))
		}
		if pagination.NextToken != nil {
			input.ExclusiveStartKey = pagination.NextToken
		}
	}

	page, nextToken, err := util.GetOnePage(ctx, db.client, input, theGamePostMapper, nil, limit)
	if err != nil {
		return PaginatedResult[GamePost]{}, err
	}

	return PaginatedResult[GamePost]{
		Items:     page,
		NextToken: nextToken,
	}, nil
}

type emptyIterator[T any] struct {
}

func (e *emptyIterator[T]) Next(ctx context.Context) (*T, map[string]types.AttributeValue, error) {
	return nil, nil, nil
}

func (db *Database) SearchGamePostsByUsers(ctx context.Context, userIds []string, startTime *time.Time, endTime *time.Time, pagination *PaginationParams, order Order) (PaginatedResult[GamePost], error) {
	// Note: Mock database support is not implemented for GamePost methods

	scanForward := order == ASC
	// Use the EntityTypeDateIndex GSI to find game posts

	iterators := make(map[string]util.Iterator[GamePost])

	limit := 20
	if pagination != nil {
		if pagination.Limit > 0 {
			limit = pagination.Limit
		}
	}

	for _, userId := range userIds {
		input := &dynamodb.QueryInput{
			TableName:              aws.String(TableName),
			IndexName:              aws.String("GSI2"),
			KeyConditionExpression: aws.String("#pk = :pkValue"),
			ExpressionAttributeNames: map[string]string{
				"#pk": PK2Field,
			},
			ExpressionAttributeValues: map[string]types.AttributeValue{
				":pkValue": &types.AttributeValueMemberS{Value: GamePostPrefix + UserPrefix + userId},
			},
			ScanIndexForward: &scanForward,
		}

		// Add date range conditions if provided
		if startTime != nil || endTime != nil {
			var dateConditions []string
			if startTime != nil {
				dateConditions = append(dateConditions, "#date >= :startDate")
				input.ExpressionAttributeNames["#date"] = SK2Field
				input.ExpressionAttributeValues[":startDate"] = &types.AttributeValueMemberS{Value: startTime.Format(time.RFC3339)}
			}
			if endTime != nil {
				dateConditions = append(dateConditions, "#date <= :endDate")
				input.ExpressionAttributeNames["#date"] = SK2Field
				input.ExpressionAttributeValues[":endDate"] = &types.AttributeValueMemberS{Value: endTime.Format(time.RFC3339)}
			}

			if dateConditions != nil && len(dateConditions) > 0 {
				dateConditionStr := strings.Join(dateConditions, " AND ")
				input.KeyConditionExpression = aws.String(fmt.Sprintf("%s AND %s", *input.KeyConditionExpression, dateConditionStr))
			}
		}

		// Apply pagination parameters if provided
		if pagination != nil {
			if pagination.NextToken != nil {
				nextToken, ok := pagination.NextToken[userId]
				if ok {
					mapV, ok := nextToken.(*types.AttributeValueMemberM)
					if ok {
						input.ExclusiveStartKey = mapV.Value
					} else {
						// Skip this query since it it was finished
						iterators[userId] = &emptyIterator[GamePost]{}
						continue
					}
				}
			}
		}

		iter, err := util.NewQueryProcessor(db.client, input, theGamePostMapper).ProcessQuery(ctx)
		if err != nil {
			return PaginatedResult[GamePost]{}, err
		}

		iterators[userId] = iter

	}

	var dir int
	if order == ASC {
		dir = 1
	} else {
		dir = -1
	}

	mergedIterator := util.NewMapMergedIterator(iterators, func(a *GamePost, b *GamePost) int {
		if a.Date.Before(b.Date) {
			return -1 * dir
		} else if a.Date.After(b.Date) {
			return 1 * dir
		} else {
			return 0
		}
	}, pagination.NextToken)

	pager, err := util.NewPaginatorIterator(mergedIterator, nil, limit)
	if err != nil {
		return PaginatedResult[GamePost]{}, err
	}

	page, nextToken, err := pager.Next(ctx)
	if err != nil {
		return PaginatedResult[GamePost]{}, err
	}

	return PaginatedResult[GamePost]{
		Items:     page,
		NextToken: nextToken,
	}, nil
}

func (db *Database) GameWithPostsByUserMap(ctx context.Context, userId string) (map[string]bool, error) {
	// Note: Mock database support is not implemented for GamePost methods

	// Use the EntityTypeDateIndex GSI to find game posts
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		IndexName:              aws.String("EntityTypeDateIndex"),
		KeyConditionExpression: aws.String("#et = :entityType"),
		ExpressionAttributeNames: map[string]string{
			"#et": EntityType,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":entityType": &types.AttributeValueMemberS{Value: "GAME_POST"},
		},
	}

	// Add user filter
	input.FilterExpression = aws.String("UserId = :userId")
	input.ExpressionAttributeValues[":userId"] = &types.AttributeValueMemberS{Value: userId}

	gameIdMap := make(map[string]bool)
	err := util.ConsumeQuery(ctx, db.client, input, theGamePostMapper, nil, func(g GamePost) error {
		gameIdMap[g.GameId] = true
		return nil
	})
	if err != nil {
		return nil, err
	}
	return gameIdMap, nil
}

type Winner string

const (
	HomeWinner = Winner("home")
	AwayWinner = Winner("away")
	Tie        = Winner("tie")
)
