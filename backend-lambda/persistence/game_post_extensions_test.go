package persistence

import (
	"context"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/stretchr/testify/assert"
)

func TestCommentOperations(t *testing.T) {
	// Skip if running in CI environment
	if testing.Short() {
		t.Skip("Skipping test in short mode")
	}

	// Create a DynamoDB client
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		t.Fatalf("Failed to load AWS config: %v", err)
	}
	client := dynamodb.NewFromConfig(cfg)

	// Create a database instance
	db := NewDatabase(client)

	// Create a test game post
	gamePost := &GamePost{
		UserId:   "test-user-id",
		GameId:   "test-game-id",
		Date:     time.Now(),
		Pictures: []string{},
		Friends:  []string{},
	}

	// Clean up any existing test data
	_ = db.DeleteGamePost(context.Background(), gamePost.UserId, gamePost.GameId)

	// Create the game post
	err = db.CreateGamePost(context.Background(), gamePost)
	if err != nil {
		t.Fatalf("Failed to create test game post: %v", err)
	}

	// Defer cleanup
	defer func() {
		_ = db.DeleteGamePost(context.Background(), gamePost.UserId, gamePost.GameId)
	}()

	// Test creating a comment
	comment := &Comment{
		GamePostID: gamePost.GameId,
		UserID:     "test-comment-user",
		Text:       "This is a test comment",
		Date:       time.Now(),
	}

	err = db.CreateComment(context.Background(), comment)
	assert.NoError(t, err)
	assert.NotEmpty(t, comment.ID, "Comment ID should be generated")

	// Test getting the comment by ID
	retrievedComment, err := db.GetCommentByID(context.Background(), gamePost.GameId, *comment.ID)
	assert.NoError(t, err)
	assert.NotNil(t, retrievedComment)
	assert.Equal(t, comment.ID, retrievedComment.ID)
	assert.Equal(t, comment.GamePostID, retrievedComment.GamePostID)
	assert.Equal(t, comment.UserID, retrievedComment.UserID)
	assert.Equal(t, comment.Text, retrievedComment.Text)

	// Test getting all comments for the game post
	comments, _, err := db.GetCommentsByGamePost(context.Background(), gamePost.GameId, nil)
	assert.NoError(t, err)
	assert.Len(t, comments, 1)
	assert.Equal(t, comment.ID, comments[0].ID)

	// Test updating a comment
	retrievedComment.Text = "Updated comment text"
	err = db.UpdateComment(context.Background(), retrievedComment)
	assert.NoError(t, err)

	// Verify the update
	updatedComment, err := db.GetCommentByID(context.Background(), gamePost.GameId, *comment.ID)
	assert.NoError(t, err)
	assert.Equal(t, "Updated comment text", updatedComment.Text)

	// Test deleting a comment
	err = db.DeleteComment(context.Background(), gamePost.GameId, *comment.ID, comment.UserID)
	assert.NoError(t, err)

	// Verify the comment was deleted
	deletedComment, err := db.GetCommentByID(context.Background(), gamePost.GameId, *comment.ID)
	assert.NoError(t, err)
	assert.Nil(t, deletedComment)
}

func TestFeedbackOperations(t *testing.T) {
	// Skip if running in CI environment
	if testing.Short() {
		t.Skip("Skipping test in short mode")
	}

	// Create a DynamoDB client
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		t.Fatalf("Failed to load AWS config: %v", err)
	}
	client := dynamodb.NewFromConfig(cfg)

	// Create a database instance
	db := NewDatabase(client)

	// Create a test game post
	gamePost := &GamePost{
		UserId:   "test-user-id",
		GameId:   "test-game-id",
		Date:     time.Now(),
		Pictures: []string{},
		Friends:  []string{},
	}

	// Clean up any existing test data
	_ = db.DeleteGamePost(context.Background(), gamePost.UserId, gamePost.GameId)

	// Create the game post
	err = db.CreateGamePost(context.Background(), gamePost)
	if err != nil {
		t.Fatalf("Failed to create test game post: %v", err)
	}

	// Defer cleanup
	defer func() {
		_ = db.DeleteGamePost(context.Background(), gamePost.UserId, gamePost.GameId)
	}()

	// Test creating a feedback
	feedback := &Feedback{
		GamePostID: gamePost.GameId,
		UserID:     "test-feedback-user",
		Type:       "like",
		Date:       time.Now(),
	}

	err = db.CreateFeedback(context.Background(), feedback)
	assert.NoError(t, err)

	// Test getting the feedback
	retrievedFeedback, err := db.GetFeedbackByUserAndGamePostAndType(context.Background(), feedback.UserID, gamePost.GameId, feedback.Type)
	assert.NoError(t, err)
	assert.NotNil(t, retrievedFeedback)
	assert.Equal(t, feedback.GamePostID, retrievedFeedback.GamePostID)
	assert.Equal(t, feedback.UserID, retrievedFeedback.UserID)
	assert.Equal(t, feedback.Type, retrievedFeedback.Type)

	// Test creating a duplicate feedback (should fail)
	duplicateFeedback := &Feedback{
		GamePostID: gamePost.GameId,
		UserID:     feedback.UserID,
		Type:       feedback.Type,
		Date:       time.Now(),
	}
	err = db.CreateFeedback(context.Background(), duplicateFeedback)
	assert.Error(t, err)

	// Test creating a different type of feedback for the same user and game post
	differentFeedback := &Feedback{
		GamePostID: gamePost.GameId,
		UserID:     feedback.UserID,
		Type:       "heart",
		Date:       time.Now(),
	}
	err = db.CreateFeedback(context.Background(), differentFeedback)
	assert.NoError(t, err)

	// Test getting all feedbacks for the game post
	feedbacks, err := db.GetFeedbacksByGamePost(context.Background(), gamePost.GameId)
	assert.NoError(t, err)
	assert.Len(t, feedbacks, 2)

	// Test deleting a feedback
	err = db.DeleteFeedback(context.Background(), feedback.UserID, gamePost.GameId, feedback.Type)
	assert.NoError(t, err)

	// Verify the feedback was deleted
	deletedFeedback, err := db.GetFeedbackByUserAndGamePostAndType(context.Background(), feedback.UserID, gamePost.GameId, feedback.Type)
	assert.NoError(t, err)
	assert.Nil(t, deletedFeedback)

	// Verify the other feedback still exists
	remainingFeedback, err := db.GetFeedbackByUserAndGamePostAndType(context.Background(), differentFeedback.UserID, gamePost.GameId, differentFeedback.Type)
	assert.NoError(t, err)
	assert.NotNil(t, remainingFeedback)
}

func TestNestedComments(t *testing.T) {
	// Skip if running in CI environment
	if testing.Short() {
		t.Skip("Skipping test in short mode")
	}

	// Create a DynamoDB client
	cfg, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		t.Fatalf("Failed to load AWS config: %v", err)
	}
	client := dynamodb.NewFromConfig(cfg)

	// Create a database instance
	db := NewDatabase(client)

	// Create a test game post
	gamePost := &GamePost{
		UserId:   "test-user-id",
		GameId:   "test-game-id",
		Date:     time.Now(),
		Pictures: []string{},
		Friends:  []string{},
	}

	// Clean up any existing test data
	_ = db.DeleteGamePost(context.Background(), gamePost.UserId, gamePost.GameId)

	// Create the game post
	err = db.CreateGamePost(context.Background(), gamePost)
	if err != nil {
		t.Fatalf("Failed to create test game post: %v", err)
	}

	// Defer cleanup
	defer func() {
		_ = db.DeleteGamePost(context.Background(), gamePost.UserId, gamePost.GameId)
	}()

	// Create a parent comment
	parentComment := &Comment{
		GamePostID: gamePost.GameId,
		UserID:     "test-parent-user",
		Text:       "This is a parent comment",
		Date:       time.Now(),
	}

	err = db.CreateComment(context.Background(), parentComment)
	assert.NoError(t, err)
	assert.NotEmpty(t, parentComment.ID)

	// Create a child comment
	childComment := &Comment{
		GamePostID: gamePost.GameId,
		UserID:     "test-child-user",
		Text:       "This is a reply to the parent comment",
		Date:       time.Now().Add(time.Minute), // Ensure it's later than the parent
		ParentID:   parentComment.ID,
	}

	err = db.CreateComment(context.Background(), childComment)
	assert.NoError(t, err)
	assert.NotEmpty(t, childComment.ID)

	// Get all comments for the game post
	comments, _, err := db.GetCommentsByGamePost(context.Background(), gamePost.GameId, nil)
	assert.NoError(t, err)
	assert.Len(t, comments, 2)

	// Verify we can identify parent-child relationships
	var foundParent, foundChild bool
	for _, c := range comments {
		if c.ID == parentComment.ID {
			foundParent = true
			assert.Nil(t, c.ParentID)
		}
		if c.ID == childComment.ID {
			foundChild = true
			assert.NotNil(t, c.ParentID)
			assert.Equal(t, parentComment.ID, *c.ParentID)
		}
	}
	assert.True(t, foundParent, "Parent comment should be found")
	assert.True(t, foundChild, "Child comment should be found")
}
