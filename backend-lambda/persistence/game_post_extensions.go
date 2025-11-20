package persistence

import (
	"context"
	"fmt"
	"time"

	"github.com/HowlandMobile/myarena-backend/backend-lambda/util"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/google/uuid"
)

// CommentPrefix is the prefix used for Comment sort keys
const CommentPrefix = "COMMENT#"

// FeedbackPrefix is the prefix used for Feedback sort keys
const FeedbackPrefix = "FEEDBACK#"

// Comment represents a comment on a game post
type Comment struct {
	ID         *uuid.UUID `dynamodbav:"ID"`
	GamePostID string     `dynamodbav:"GamePostID"`
	UserID     string     `dynamodbav:"UserID"`
	Date       time.Time  `dynamodbav:"Date"`
	Text       string     `dynamodbav:"Text"`
	ParentID   *uuid.UUID `dynamodbav:"ParentID,omitempty"`
}

// Feedback represents a feedback (like, heart, etc.) on a game post
type Feedback struct {
	GamePostID string    `dynamodbav:"GamePostID"`
	UserID     string    `dynamodbav:"UserID"`
	Type       string    `dynamodbav:"Type"`
	Date       time.Time `dynamodbav:"Date"`
}

// commentMapper implements the ItemMapper interface for Comment
type commentMapper struct{}

func (c commentMapper) MapItem(item map[string]types.AttributeValue) (Comment, error) {
	var comment Comment
	err := attributevalue.UnmarshalMap(item, &comment)
	return comment, err
}

var theCommentMapper = commentMapper{}

// feedbackMapper implements the ItemMapper interface for Feedback
type feedbackMapper struct{}

func (f feedbackMapper) MapItem(item map[string]types.AttributeValue) (Feedback, error) {
	var feedback Feedback
	err := attributevalue.UnmarshalMap(item, &feedback)
	return feedback, err
}

var theFeedbackMapper = feedbackMapper{}

// CreateComment creates a new comment on a game post
func (db *Database) CreateComment(ctx context.Context, comment *Comment) error {
	// Validate required fields
	if comment.GamePostID == "" {
		return fmt.Errorf("GamePostID is required for creating a comment")
	}
	if comment.UserID == "" {
		return fmt.Errorf("UserID is required for creating a comment")
	}
	if comment.Text == "" {
		return fmt.Errorf("Text is required for creating a comment")
	}

	// Set the date if not provided
	if comment.Date.IsZero() {
		comment.Date = time.Now()
	}

	// Generate a unique ID if not provided
	if comment.ID == nil {
		id, _ := uuid.NewRandom()
		comment.ID = &id
	}

	// Marshal the comment to a DynamoDB item
	item, err := attributevalue.MarshalMap(comment)
	if err != nil {
		return err
	}

	// Create the PutItemInput with the appropriate keys and entity type
	input := &dynamodb.PutItemInput{
		TableName: aws.String(TableName),
		Item: map[string]types.AttributeValue{
			PKField:    &types.AttributeValueMemberS{Value: GamePostPrefix + comment.GamePostID},
			SKField:    &types.AttributeValueMemberS{Value: CommentPrefix + comment.ID.String()},
			EntityType: &types.AttributeValueMemberS{Value: "COMMENT"},
			// GSI2 used to query comments of a game post ordered by date
			PK2Field: &types.AttributeValueMemberS{Value: CommentPrefix + GamePostPrefix + comment.GamePostID},
			SK2Field: &types.AttributeValueMemberS{Value: comment.Date.Format(time.RFC3339)},
		},
	}

	// Add all the comment attributes to the item
	for k, v := range item {
		input.Item[k] = v
	}

	// Put the item in DynamoDB
	_, err = db.client.PutItem(ctx, input)
	return err
}

// GetCommentsByGamePost retrieves all comments for a game post, ordered by date
func (db *Database) GetCommentsByGamePost(ctx context.Context, gamePostID string, pag *PaginationParams) ([]Comment, map[string]types.AttributeValue, error) {
	// Create the QueryInput to get all comments for the game post
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		IndexName:              aws.String("GSI2"),
		KeyConditionExpression: aws.String("#pk = :pkValue"),
		ExpressionAttributeNames: map[string]string{
			"#pk": PK2Field,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pkValue": &types.AttributeValueMemberS{Value: CommentPrefix + GamePostPrefix + gamePostID},
		},
		ScanIndexForward: aws.Bool(false), // Order by date ascending
	}

	if pag.Limit > 0 {
		input.Limit = aws.Int32(int32(pag.Limit))
	}
	if pag.NextToken != nil {
		input.ExclusiveStartKey = pag.NextToken
	}

	return util.GetOnePage(ctx, db.client, input, theCommentMapper, nil, pag.Limit)

}

func (db *Database) CountCommentsByGamePost(ctx context.Context, gamePostID string) (int32, error) {
	// Create the QueryInput to get all comments for the game post
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		IndexName:              aws.String("GSI2"),
		KeyConditionExpression: aws.String("#pk = :pkValue"),
		ExpressionAttributeNames: map[string]string{
			"#pk": PK2Field,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pkValue": &types.AttributeValueMemberS{Value: CommentPrefix + GamePostPrefix + gamePostID},
		},
		Select: types.SelectCount,
	}

	res, err := db.client.Query(ctx, input)
	if err != nil {
		return -1, err
	}

	return res.Count, nil

}

// GetCommentByID retrieves a comment by its ID
func (db *Database) GetCommentByID(ctx context.Context, gamePostID string, commentID uuid.UUID) (*Comment, error) {
	// Create the GetItemInput with the appropriate keys
	input := &dynamodb.GetItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: GamePostPrefix + gamePostID},
			SKField: &types.AttributeValueMemberS{Value: CommentPrefix + commentID.String()},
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

	// Unmarshal the item to a Comment
	var comment Comment
	err = attributevalue.UnmarshalMap(result.Item, &comment)
	return &comment, err
}

// UpdateComment updates an existing comment
func (db *Database) UpdateComment(ctx context.Context, comment *Comment) error {
	// Validate required fields
	if comment.ID == nil {
		return fmt.Errorf("ID is required for updating a comment")
	}
	if comment.GamePostID == "" {
		return fmt.Errorf("GamePostID is required for updating a comment")
	}
	if comment.UserID == "" {
		return fmt.Errorf("UserID is required for updating a comment")
	}
	if comment.Text == "" {
		return fmt.Errorf("Text is required for updating a comment")
	}

	// Check if the comment exists
	existingComment, err := db.GetCommentByID(ctx, comment.GamePostID, *comment.ID)
	if err != nil {
		return fmt.Errorf("error checking for existing comment: %w", err)
	}
	if existingComment == nil {
		return fmt.Errorf("comment with ID %s does not exist", comment.ID)
	}

	// Ensure the user is the owner of the comment
	if existingComment.UserID != comment.UserID {
		return fmt.Errorf("user %s is not authorized to update this comment", comment.UserID)
	}

	// Preserve the original date
	comment.Date = existingComment.Date

	// Marshal the comment to a DynamoDB item
	item, err := attributevalue.MarshalMap(comment)
	if err != nil {
		return err
	}

	// Create the PutItemInput with the appropriate keys and entity type
	input := &dynamodb.PutItemInput{
		TableName: aws.String(TableName),
		Item: map[string]types.AttributeValue{
			PKField:    &types.AttributeValueMemberS{Value: GamePostPrefix + comment.GamePostID},
			SKField:    &types.AttributeValueMemberS{Value: CommentPrefix + comment.ID.String()},
			EntityType: &types.AttributeValueMemberS{Value: "COMMENT"},
			PK2Field:   &types.AttributeValueMemberS{Value: CommentPrefix + GamePostPrefix + comment.GamePostID},
			SK2Field:   &types.AttributeValueMemberS{Value: comment.Date.Format(time.RFC3339)},
		},
	}

	// Add all the comment attributes to the item
	for k, v := range item {
		input.Item[k] = v
	}

	// Put the item in DynamoDB
	_, err = db.client.PutItem(ctx, input)
	return err
}

// DeleteComment deletes a comment
func (db *Database) DeleteComment(ctx context.Context, gamePostID string, commentID uuid.UUID, userID string) error {
	// Check if the comment exists and the user is authorized to delete it
	existingComment, err := db.GetCommentByID(ctx, gamePostID, commentID)
	if err != nil {
		return fmt.Errorf("error checking for existing comment: %w", err)
	}
	if existingComment == nil {
		return fmt.Errorf("comment with ID %s does not exist", commentID)
	}

	// Ensure the user is the owner of the comment
	if existingComment.UserID != userID {
		return fmt.Errorf("user %s is not authorized to delete this comment", userID)
	}

	// Create the DeleteItemInput with the appropriate keys
	input := &dynamodb.DeleteItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: GamePostPrefix + gamePostID},
			SKField: &types.AttributeValueMemberS{Value: CommentPrefix + commentID.String()},
		},
	}

	// Delete the item from DynamoDB
	_, err = db.client.DeleteItem(ctx, input)
	return err
}

// CreateFeedback creates a new feedback on a game post
func (db *Database) CreateFeedback(ctx context.Context, feedback *Feedback) error {
	// Validate required fields
	if feedback.GamePostID == "" {
		return fmt.Errorf("GamePostID is required for creating a feedback")
	}
	if feedback.UserID == "" {
		return fmt.Errorf("UserID is required for creating a feedback")
	}
	if feedback.Type == "" {
		return fmt.Errorf("Type is required for creating a feedback")
	}

	// Set the date if not provided
	if feedback.Date.IsZero() {
		feedback.Date = time.Now()
	}

	// Check if a feedback already exists for this user, game post, and type
	existingFeedback, err := db.GetFeedbackByUserAndGamePostAndType(ctx, feedback.UserID, feedback.GamePostID, feedback.Type)
	if err != nil {
		return fmt.Errorf("error checking for existing feedback: %w", err)
	}
	if existingFeedback != nil {
		return nil
	}

	// Marshal the feedback to a DynamoDB item
	item, err := attributevalue.MarshalMap(feedback)
	if err != nil {
		return err
	}

	// Create the PutItemInput with the appropriate keys and entity type
	input := &dynamodb.PutItemInput{
		TableName: aws.String(TableName),
		Item: map[string]types.AttributeValue{
			PKField:    &types.AttributeValueMemberS{Value: GamePostPrefix + feedback.GamePostID},
			SKField:    &types.AttributeValueMemberS{Value: FeedbackPrefix + feedback.UserID + "#" + feedback.Type},
			EntityType: &types.AttributeValueMemberS{Value: "FEEDBACK"},
			// GSI2 used to query feedbacks of a game post
			PK2Field: &types.AttributeValueMemberS{Value: FeedbackPrefix + GamePostPrefix + feedback.GamePostID},
			SK2Field: &types.AttributeValueMemberS{Value: feedback.Type + "#" + feedback.UserID},
		},
	}

	// Add all the feedback attributes to the item
	for k, v := range item {
		input.Item[k] = v
	}

	// Put the item in DynamoDB
	_, err = db.client.PutItem(ctx, input)
	return err
}

// GetFeedbackByUserAndGamePostAndType retrieves a feedback by user ID, game post ID, and type
func (db *Database) GetFeedbackByUserAndGamePostAndType(ctx context.Context, userID string, gamePostID string, feedbackType string) (*Feedback, error) {
	// Create the GetItemInput with the appropriate keys
	input := &dynamodb.GetItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: GamePostPrefix + gamePostID},
			SKField: &types.AttributeValueMemberS{Value: FeedbackPrefix + userID + "#" + feedbackType},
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

	// Unmarshal the item to a Feedback
	var feedback Feedback
	err = attributevalue.UnmarshalMap(result.Item, &feedback)
	return &feedback, err
}

// GetFeedbacksByGamePost retrieves all feedbacks for a game post
func (db *Database) GetFeedbacksByGamePost(ctx context.Context, gamePostID string) ([]Feedback, error) {
	// Create the QueryInput to get all feedbacks for the game post
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		IndexName:              aws.String("GSI2"),
		KeyConditionExpression: aws.String("#pk = :pkValue"),
		ExpressionAttributeNames: map[string]string{
			"#pk": PK2Field,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pkValue": &types.AttributeValueMemberS{Value: FeedbackPrefix + GamePostPrefix + gamePostID},
		},
	}

	// Unmarshal the items to Feedbacks
	var feedbacks []Feedback

	err := util.ConsumeQuery(ctx, db.client, input, theFeedbackMapper, nil, func(feedback Feedback) error {
		feedbacks = append(feedbacks, feedback)
		return nil
	})

	if err != nil {
		return nil, err
	}

	return feedbacks, nil
}

// CountFeedbacksByGamePostAndType returns the number of feedbacks of a specific type for a game post
func (db *Database) CountFeedbacksByGamePostAndType(ctx context.Context, gamePostID string, feedbackType string) (int32, error) {
	input := &dynamodb.QueryInput{
		TableName:              aws.String(TableName),
		IndexName:              aws.String("GSI2"),
		KeyConditionExpression: aws.String("#pk = :pkValue AND begins_with(#sk, :skPrefix)"),
		ExpressionAttributeNames: map[string]string{
			"#pk": PK2Field,
			"#sk": SK2Field,
		},
		ExpressionAttributeValues: map[string]types.AttributeValue{
			":pkValue":  &types.AttributeValueMemberS{Value: FeedbackPrefix + GamePostPrefix + gamePostID},
			":skPrefix": &types.AttributeValueMemberS{Value: feedbackType + "#"},
		},
		Select: types.SelectCount,
	}
	res, err := db.client.Query(ctx, input)
	if err != nil {
		return -1, err
	}
	return res.Count, nil
}

// DeleteFeedback deletes a feedback
func (db *Database) DeleteFeedback(ctx context.Context, userID string, gamePostID string, feedbackType string) error {
	// Create the DeleteItemInput with the appropriate keys
	input := &dynamodb.DeleteItemInput{
		TableName: aws.String(TableName),
		Key: map[string]types.AttributeValue{
			PKField: &types.AttributeValueMemberS{Value: GamePostPrefix + gamePostID},
			SKField: &types.AttributeValueMemberS{Value: FeedbackPrefix + userID + "#" + feedbackType},
		},
	}

	// Delete the item from DynamoDB
	_, err := db.client.DeleteItem(ctx, input)
	return err
}
