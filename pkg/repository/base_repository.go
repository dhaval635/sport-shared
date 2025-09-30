package repository

import (
	"context"
	"errors"
	"fmt"

	"gorm.io/gorm"

)

// PaginationParams holds pagination options
type PaginationParams struct {
	Page  int
	Limit int
}

// Default pagination
const (
	DefaultPage  = 1
	DefaultLimit = 10
	MaxLimit     = 100
)

// SearchOptions allows flexible filtering
type SearchOptions struct {
	Conditions []interface{} // e.g., "status = ?", "active"
	Preloads   []string      // e.g., "User", "Orders"
	Order      string        // e.g., "created_at DESC"
	Select     []string      // e.g., []string{"id", "name"}
}

// IBaseRepository defines the contract
type IBaseRepository[T any] interface {
	DB() *gorm.DB
	WithContext(ctx context.Context) IBaseRepository[T]

	Create(ctx context.Context, model *T) error
	CreateInBatch(ctx context.Context, models []T) error

	GetByID(ctx context.Context, id interface{}) (*T, error)
	GetByIDs(ctx context.Context, ids []interface{}) ([]T, error)

	Update(ctx context.Context, model *T) error
	UpdateColumns(ctx context.Context, model *T, columns []string) error

	Delete(ctx context.Context, id interface{}) error
	DeleteSoft(ctx context.Context, id interface{}) error // if soft delete enabled

	FindBy(ctx context.Context, dest *T, conditions ...interface{}) error
	FindAll(ctx context.Context, dest *[]T, page, limit int, opts ...SearchOption) (total int64, err error)

	// Transaction helpers
	BeginTx(ctx context.Context) (IBaseRepository[T], error)
	CommitTx(ctx context.Context) error
	RollbackTx(ctx context.Context) error
}

// SearchOption functional option pattern for flexible querying
type SearchOption func(*SearchOptions)

func WithConditions(conds ...interface{}) SearchOption {
	return func(o *SearchOptions) {
		o.Conditions = conds
	}
}

func WithPreload(preloads ...string) SearchOption {
	return func(o *SearchOptions) {
		o.Preloads = preloads
	}
}

func WithOrder(order string) SearchOption {
	return func(o *SearchOptions) {
		o.Order = order
	}
}

func WithSelect(columns ...string) SearchOption {
	return func(o *SearchOptions) {
		o.Select = columns
	}
}

// BaseRepository implements IBaseRepository
type BaseRepository[T any] struct {
	db *gorm.DB
}

func NewBaseRepository[T any](db *gorm.DB) *BaseRepository[T] {
	return &BaseRepository[T]{db: db}
}

func (r *BaseRepository[T]) DB() *gorm.DB {
	return r.db
}

func (r *BaseRepository[T]) WithContext(ctx context.Context) IBaseRepository[T] {
	return &BaseRepository[T]{db: r.db.WithContext(ctx)}
}

// --- CREATE ---
func (r *BaseRepository[T]) Create(ctx context.Context, model *T) error {
	return r.db.WithContext(ctx).Create(model).Error
}

func (r *BaseRepository[T]) CreateInBatch(ctx context.Context, models []T) error {
	if len(models) == 0 {
		return nil
	}
	return r.db.WithContext(ctx).CreateInBatches(models, 100).Error
}

// --- READ ---
func (r *BaseRepository[T]) GetByID(ctx context.Context, id interface{}) (*T, error) {
	var model T
	err := r.db.WithContext(ctx).First(&model, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("record not found")
	}
	return &model, err
}

func (r *BaseRepository[T]) GetByIDs(ctx context.Context, ids []interface{}) ([]T, error) {
	var models []T
	err := r.db.WithContext(ctx).Find(&models, ids).Error
	return models, err
}

func (r *BaseRepository[T]) FindBy(ctx context.Context, dest *T, conditions ...interface{}) error {
	if len(conditions) == 0 {
		return fmt.Errorf("conditions required for FindBy")
	}
	query := r.db.WithContext(ctx).Where(conditions[0], conditions[1:]...)
	return query.First(dest).Error
}

func (r *BaseRepository[T]) FindAll(
	ctx context.Context,
	dest *[]T,
	page, limit int,
	opts ...SearchOption,
) (total int64, err error) {
	options := &SearchOptions{}
	for _, opt := range opts {
		opt(options)
	}

	query := r.db.WithContext(ctx).Model(new(T))

	// Apply conditions
	if len(options.Conditions) > 0 {
		query = query.Where(options.Conditions[0], options.Conditions[1:]...)
	}

	// Apply preloads
	for _, preload := range options.Preloads {
		query = query.Preload(preload)
	}

	// Apply select
	if len(options.Select) > 0 {
		query = query.Select(options.Select)
	}

	// Count total (before pagination)
	if err = query.Count(&total).Error; err != nil {
		return 0, err
	}

	// Normalize pagination
	if page < DefaultPage {
		page = DefaultPage
	}
	if limit < 1 {
		limit = DefaultLimit
	}
	if limit > MaxLimit {
		limit = MaxLimit
	}
	offset := (page - 1) * limit

	// Apply order
	if options.Order != "" {
		query = query.Order(options.Order)
	}

	// Apply pagination and fetch
	err = query.Offset(offset).Limit(limit).Find(dest).Error
	return total, err
}

// --- UPDATE ---
func (r *BaseRepository[T]) Update(ctx context.Context, model *T) error {
	return r.db.WithContext(ctx).Save(model).Error
}

func (r *BaseRepository[T]) UpdateColumns(ctx context.Context, model *T, columns []string) error {
	if len(columns) == 0 {
		return fmt.Errorf("columns required for selective update")
	}
	return r.db.WithContext(ctx).Select(columns).Save(model).Error
}

// --- DELETE ---
func (r *BaseRepository[T]) Delete(ctx context.Context, id interface{}) error {
	var model T
	return r.db.WithContext(ctx).Unscoped().Delete(&model, id).Error
}

func (r *BaseRepository[T]) DeleteSoft(ctx context.Context, id interface{}) error {
	var model T
	return r.db.WithContext(ctx).Delete(&model, id).Error // relies on gorm.DeletedAt
}

// --- TRANSACTION SUPPORT ---
func (r *BaseRepository[T]) BeginTx(ctx context.Context) (IBaseRepository[T], error) {
	tx := r.db.WithContext(ctx).Begin()
	if tx.Error != nil {
		return nil, tx.Error
	}
	return &BaseRepository[T]{db: tx}, nil
}

func (r *BaseRepository[T]) CommitTx(ctx context.Context) error {
	return r.db.WithContext(ctx).Commit().Error
}

func (r *BaseRepository[T]) RollbackTx(ctx context.Context) error {
	return r.db.WithContext(ctx).Rollback().Error
}