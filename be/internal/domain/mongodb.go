package domain

type BulkUpsert struct {
	Filter interface{}
	Update interface{}
}
