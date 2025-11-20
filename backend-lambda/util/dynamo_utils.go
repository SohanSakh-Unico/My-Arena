package util

import (
	"context"
	"encoding/base64"
	"fmt"
	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/feature/dynamodb/attributevalue"
	"github.com/google/uuid"

	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
)

type Paginator[T any] struct {
	iterator Iterator[T]
	filter   func(T) bool
	pageSize int
}

type PaginatorIterator[T any] struct {
	paginator *Paginator[T]
	lastKey   map[string]types.AttributeValue
}

type ItemMapper[T any] interface {
	MapItem(item map[string]types.AttributeValue) (T, error)
}

type QueryProcessor[T any] struct {
	client     *dynamodb.Client
	queryInput *dynamodb.QueryInput
	mapper     ItemMapper[T]
}

type Iterator[T any] interface {
	Next(context.Context) (*T, map[string]types.AttributeValue, error)
}

type Comparator[T any] func(T, T) int

type queryIterator[T any] struct {
	processor       *QueryProcessor[T]
	currentPage     *dynamodb.QueryOutput
	itemIndex       int
	lastKey         map[string]types.AttributeValue
	keys            []string
	lastIteratorKey map[string]types.AttributeValue
}

func NewQueryProcessor[T any](client *dynamodb.Client, queryInput *dynamodb.QueryInput, mapper ItemMapper[T]) *QueryProcessor[T] {
	return &QueryProcessor[T]{
		client:     client,
		queryInput: queryInput,
		mapper:     mapper,
	}
}

func NewQueryProcessorIterator[T any](ctx context.Context, client *dynamodb.Client, queryInput *dynamodb.QueryInput, mapper ItemMapper[T]) (Iterator[T], error) {
	return NewQueryProcessor(client, queryInput, mapper).ProcessQuery(ctx)
}

func (p *QueryProcessor[T]) ProcessQuery(ctx context.Context) (Iterator[T], error) {
	// set tmp limit to 1 just to get the correct keys for the next token if any
	savedLimit := p.queryInput.Limit
	p.queryInput.Limit = aws.Int32(1)
	output, err := p.client.Query(ctx, p.queryInput)
	p.queryInput.Limit = savedLimit
	if err != nil {
		return nil, err
	}
	var keys []string
	if output.LastEvaluatedKey != nil {
		for k := range output.LastEvaluatedKey {
			keys = append(keys, k)
		}
	}

	return &queryIterator[T]{
		processor:       p,
		currentPage:     output,
		itemIndex:       0,
		lastKey:         output.LastEvaluatedKey,
		lastIteratorKey: nil,
		keys:            keys,
	}, nil
}

func (i *queryIterator[T]) Next(ctx context.Context) (*T, map[string]types.AttributeValue, error) {
	for !i.currentPageHasNext() {
		if i.lastKey == nil {
			return nil, nil, nil
		}
		i.processor.queryInput.ExclusiveStartKey = i.lastKey
		output, err := i.processor.client.Query(ctx, i.processor.queryInput)
		if err != nil {
			return nil, nil, err
		}
		i.currentPage = output
		i.itemIndex = 0

		i.lastKey = output.LastEvaluatedKey
		i.lastIteratorKey = nil
	}

	item, err := i.processor.mapper.MapItem(i.currentPage.Items[i.itemIndex])

	// Update lastKey with values from current item
	if i.keys != nil {
		i.lastIteratorKey = make(map[string]types.AttributeValue)
		currentItem := i.currentPage.Items[i.itemIndex]
		for _, key := range i.keys {
			if val, exists := currentItem[key]; exists {
				i.lastIteratorKey[key] = val
			}
		}
	}

	if err != nil {
		return nil, nil, err
	}
	i.itemIndex++
	return &item, i.lastIteratorKey, nil
}

func (i *queryIterator[T]) currentPageHasNext() bool {
	return i.currentPage != nil && i.itemIndex < len(i.currentPage.Items)
}

func NewPaginator[T any](iterator Iterator[T], filter func(T) bool, pageSize int) *Paginator[T] {
	if filter == nil {
		filter = NoFilter
	}
	return &Paginator[T]{
		iterator: iterator,
		filter:   filter,
		pageSize: pageSize,
	}
}

func (p *Paginator[T]) ProcessPagination() (*PaginatorIterator[T], error) {
	return &PaginatorIterator[T]{
		paginator: p,
		lastKey:   nil,
	}, nil
}

func NewPaginatorIterator[T any](iterator Iterator[T], filter func(T) bool, pageSize int) (*PaginatorIterator[T], error) {
	return NewPaginator(iterator, filter, pageSize).ProcessPagination()
}

func (pi *PaginatorIterator[T]) Next(ctx context.Context) ([]T, map[string]types.AttributeValue, error) {
	var page []T
	var lastKey map[string]types.AttributeValue

	for len(page) < pi.paginator.pageSize || pi.paginator.pageSize < 0 {
		item, key, err := pi.paginator.iterator.Next(ctx)
		if err != nil {
			return nil, nil, err
		}

		lastKey = key
		if item == nil {
			break
		}

		if pi.paginator.filter(*item) {
			page = append(page, *item)
		}
	}

	if len(page) == 0 && lastKey == nil {
		return nil, nil, nil
	}

	return page, lastKey, nil
}

func NoFilter[T any](_ T) bool {
	return true
}

func GetOnePage[T any](ctx context.Context, client *dynamodb.Client, queryInput *dynamodb.QueryInput, mapper ItemMapper[T], filter func(T) bool, pageSize int) ([]T, map[string]types.AttributeValue, error) {
	if filter == nil {
		filter = NoFilter
	}
	iter, err := NewQueryProcessorIterator(ctx, client, queryInput, mapper)
	if err != nil {
		return nil, nil, err
	}
	pages, err := NewPaginatorIterator(iter, filter, pageSize)
	if err != nil {
		return nil, nil, err
	}

	return pages.Next(ctx)
}

func ConsumeQuery[T any](ctx context.Context, client *dynamodb.Client, queryInput *dynamodb.QueryInput, mapper ItemMapper[T], filter func(T) bool, consumer func(T) error) error {
	if filter == nil {
		filter = NoFilter
	}
	iter, err := NewQueryProcessorIterator(ctx, client, queryInput, mapper)
	if err != nil {
		return err
	}
	for item, _, err := iter.Next(ctx); item != nil; item, _, err = iter.Next(ctx) {
		if err != nil {
			return err
		}
		err = consumer(*item)
		if err != nil {
			return err
		}
	}
	return nil
}

// mapMergedIterator is a new implementation of mergedIterator that uses map[string]Iterator[T] instead of []Iterator[T]
type mapMergedIterator[T any] struct {
	iterators    map[string]Iterator[T]
	comparator   Comparator[*T]
	currentItems map[string]*T
	currentKeys  map[string]map[string]types.AttributeValue
	initialized  bool
	lastKey      map[string]types.AttributeValue
}

func NewMapMergedIterator[T any](iterators map[string]Iterator[T], comparator Comparator[*T], nextToken map[string]types.AttributeValue) Iterator[T] {
	currentKeys := make(map[string]map[string]types.AttributeValue)
	if nextToken != nil {
		// Init current keys with next token
		for key, val := range nextToken {
			if valM, ok := val.(*types.AttributeValueMemberM); ok {
				currentKeys[key] = valM.Value
			} else {
				currentKeys[key] = nil
			}
		}
	}

	if nextToken == nil {
		nextToken = make(map[string]types.AttributeValue)
	}
	return &mapMergedIterator[T]{
		iterators:    iterators,
		comparator:   comparator,
		currentItems: make(map[string]*T),
		currentKeys:  currentKeys,
		initialized:  false,
		lastKey:      nextToken,
	}
}

func (m *mapMergedIterator[T]) Next(ctx context.Context) (*T, map[string]types.AttributeValue, error) {
	// Initialize the iterator if it hasn't been initialized yet
	if !m.initialized {
		for key, iter := range m.iterators {
			item, itemKey, err := iter.Next(ctx)
			if err != nil {
				return nil, nil, err
			}
			m.currentItems[key] = item
			m.currentKeys[key] = itemKey
		}
		m.initialized = true
	}

	// Find the key of the iterator with the smallest item
	var smallestKey string
	var smallestItem *T

	for key, item := range m.currentItems {
		if item == nil {
			continue
		}
		if smallestItem == nil || m.comparator(item, smallestItem) < 0 {
			smallestKey = key
			smallestItem = item
		}
	}

	// If no valid item was found, we're done
	if smallestItem == nil {
		return nil, nil, nil
	}

	// Get the smallest item
	result := m.currentItems[smallestKey]

	// Update only the last key that is returned (we aren't progressing on the other branches)
	keyMap := m.currentKeys[smallestKey]
	if keyMap != nil {
		m.lastKey[smallestKey] = &types.AttributeValueMemberM{
			Value: keyMap,
		}
	} else {
		// Put a null when the iterator is finished
		m.lastKey[smallestKey] = &types.AttributeValueMemberNULL{}
	}

	// Fetch the next item from the iterator that provided the smallest item
	nextItem, nextKey, err := m.iterators[smallestKey].Next(ctx)
	if err != nil {
		return nil, nil, err
	}
	m.currentItems[smallestKey] = nextItem
	m.currentKeys[smallestKey] = nextKey

	return result, m.lastKey, nil
}

func MarshalNextToken(token map[string]types.AttributeValue) (*string, error) {
	if token == nil || len(token) == 0 {
		return nil, nil
	}
	json, err := attributevalue.MarshalJSON(&types.AttributeValueMemberM{Value: token})
	if err != nil {
		return nil, err
	}

	res := base64.StdEncoding.EncodeToString(json)
	return &res, nil
}

func UnmarshalNextToken(token *string) (map[string]types.AttributeValue, error) {
	if token == nil {
		return nil, nil
	}
	json, err := base64.StdEncoding.DecodeString(*token)
	if err != nil {
		return nil, err
	}

	val, err := attributevalue.UnmarshalJSON(json)
	if err != nil {
		return nil, err
	}

	valM, ok := val.(*types.AttributeValueMemberM)
	if !ok {
		return nil, fmt.Errorf("expected AttributeValueMemberM, got %T", val)
	}
	return valM.Value, nil
}

func GenerateUUID() string {
	id, err := uuid.NewUUID()
	if err != nil {
		panic(err)
	}
	return id.String()
}
