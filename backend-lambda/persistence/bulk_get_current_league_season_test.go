package persistence

import (
	"context"
	"testing"
	"time"
)

func TestBulkGetCurrentLeagueSeason(t *testing.T) {
	t.Run("BulkGetCurrentLeagueSeason test", func(t *testing.T) {
		// Create a database instance
		db, err := NewDatabaseFromContext(context.Background())
		if err != nil {
			t.Error(err)
			return
		}

		// Define a list of team IDs to test with
		// Note: These should be valid team IDs in your database for a real test
		teamIDs := []string{"team1", "team2", "team3"}

		// Use the current time for the "now" parameter
		now := time.Now()

		// Call the BulkGetCurrentLeagueSeason method
		result, err := db.BulkGetCurrentLeagueSeason(context.Background(), teamIDs, now)
		if err != nil {
			t.Error(err)
			return
		}

		// Verify the result is a map
		if result == nil {
			t.Error("Expected a non-nil result map")
			return
		}

		// Note: This is a basic test that just ensures the method runs without errors.
		// In a real-world scenario, you would want to:
		// 1. Set up test data (teams, leagues, seasons with different start dates)
		// 2. Call BulkGetCurrentLeagueSeason with a specific "now" date
		// 3. Verify that the returned map contains only the current season for each team
		// However, this would require more complex setup with mock data or a test database.
	})
}
