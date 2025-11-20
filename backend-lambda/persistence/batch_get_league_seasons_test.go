package persistence

import (
	"context"
	"testing"
)

func TestBatchGetLeagueSeasons(t *testing.T) {
	t.Run("BatchGetLeagueSeasons test", func(t *testing.T) {
		// Create a database instance
		db, err := NewDatabaseFromContext(context.Background())
		if err != nil {
			t.Error(err)
			return
		}

		// Define a list of LeagueSeason IDs to test with
		// Note: These should be valid LeagueSeason IDs in your database for a real test
		leagueSeasonIDs := []string{"league1#season1", "league2#season2", "league3#season3"}

		// Call the BatchGetLeagueSeasons method
		result, err := db.BatchGetLeagueSeasons(context.Background(), leagueSeasonIDs)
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
		// 1. Set up test data (leagues, seasons)
		// 2. Call BatchGetLeagueSeasons
		// 3. Verify that the returned map contains the expected LeagueSeason entities
		// However, this would require more complex setup with mock data or a test database.
	})

	t.Run("BatchGetLeagueSeasons with empty input", func(t *testing.T) {
		// Create a database instance
		db, err := NewDatabaseFromContext(context.Background())
		if err != nil {
			t.Error(err)
			return
		}

		// Call the BatchGetLeagueSeasons method with an empty list
		result, err := db.BatchGetLeagueSeasons(context.Background(), []string{})
		if err != nil {
			t.Error(err)
			return
		}

		// Verify the result is an empty map
		if result == nil {
			t.Error("Expected a non-nil result map")
			return
		}

		if len(result) != 0 {
			t.Errorf("Expected an empty map, got %d items", len(result))
			return
		}
	})
}
