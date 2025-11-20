package util

import (
	"context"
	"testing"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/assert"
)

// mockIterator is a simple implementation of Iterator for testing
type mockIterator[T any] struct {
	items []T
	index int
}

func (m *mockIterator[T]) Next(ctx context.Context) (*T, map[string]types.AttributeValue, error) {
	if m.index >= len(m.items) {
		return nil, nil, nil
	}
	item := m.items[m.index]
	m.index++
	return &item, nil, nil
}

func newMockIterator[T any](items []T) Iterator[T] {
	return &mockIterator[T]{
		items: items,
		index: 0,
	}
}

func TestMapMergedIterator(t *testing.T) {
	// Create mock iterators with predefined items
	iter1 := newMockIterator([]int{1, 5, 7})
	iter2 := newMockIterator([]int{2, 4, 9})
	iter3 := newMockIterator([]int{3, 6, 8})

	// Create a map of iterators
	iterators := map[string]Iterator[int]{
		"iter1": iter1,
		"iter2": iter2,
		"iter3": iter3,
	}

	// Create a comparator function for integers
	comparator := func(a, b *int) int {
		if *a < *b {
			return -1
		} else if *a > *b {
			return 1
		}
		return 0
	}

	// Create a map merged iterator
	mergedIter := NewMapMergedIterator(iterators, comparator, nil)

	// Expected merged sequence
	expected := []int{1, 2, 3, 4, 5, 6, 7, 8, 9}

	// Verify that items are returned in the correct order
	ctx := context.Background()
	for i := 0; i < len(expected); i++ {
		item, _, err := mergedIter.Next(ctx)
		assert.NoError(t, err)
		assert.NotNil(t, item)
		assert.Equal(t, expected[i], *item)
	}

	// Verify that the iterator is exhausted
	item, _, err := mergedIter.Next(ctx)
	assert.NoError(t, err)
	assert.Nil(t, item)
}

func TestMapMergedIteratorWithEmptyIterators(t *testing.T) {
	// Create mock iterators with predefined items
	iter1 := newMockIterator([]int{})
	iter2 := newMockIterator([]int{2, 5})
	iter3 := newMockIterator([]int{})

	// Create a map of iterators
	iterators := map[string]Iterator[int]{
		"iter1": iter1,
		"iter2": iter2,
		"iter3": iter3,
	}

	// Create a comparator function for integers
	comparator := func(a, b *int) int {
		if *a < *b {
			return -1
		} else if *a > *b {
			return 1
		}
		return 0
	}

	// Create a map merged iterator
	mergedIter := NewMapMergedIterator(iterators, comparator, nil)

	// Expected merged sequence
	expected := []int{2, 5}

	// Verify that items are returned in the correct order
	ctx := context.Background()
	for i := 0; i < len(expected); i++ {
		item, _, err := mergedIter.Next(ctx)
		assert.NoError(t, err)
		assert.NotNil(t, item)
		assert.Equal(t, expected[i], *item)
	}

	// Verify that the iterator is exhausted
	item, _, err := mergedIter.Next(ctx)
	assert.NoError(t, err)
	assert.Nil(t, item)
}
