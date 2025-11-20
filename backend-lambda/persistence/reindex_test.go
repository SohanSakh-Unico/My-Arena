package persistence

import (
	"context"
	"testing"
)

func TestReindex(t *testing.T) {
	t.Run("Reindex test", func(t *testing.T) {
		db, err := NewDatabaseFromContext(context.Background())
		if err != nil {
			t.Error(err)
			return
		}

		err = db.ReindexGamePost(context.Background())
		if err != nil {
			t.Error(err)
		}
	})

}
