package domain

import "context"

type BulkUpsertModel struct {
	Filter interface{}
	Update interface{}
}

type GenericRepository[T any] interface {
	Create(ctx context.Context, collectionName string, entity *T) error
	CreateMany(ctx context.Context, collectionName string, entities []T) error
	GetByID(ctx context.Context, collectionName string, id string) (*T, error)
	Find(ctx context.Context, collectionName string, filter interface{}, limit, offset int64) ([]T, int64, error)
	Update(ctx context.Context, collectionName string, id string, updateData interface{}) error
	Delete(ctx context.Context, collectionName string, id string) error
	BulkUpsert(ctx context.Context, collectionName string, models []BulkUpsertModel) error
}
