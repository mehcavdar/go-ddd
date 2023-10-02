package mongo

import (
	"context"
	"github.com/mehcavdar/go-ddd/internal/domain"
	"github.com/mehcavdar/go-ddd/pkg/aggregate"
	"gopkg.in/mgo.v2/bson"
	"time"
)

const collectionsName = "products"

type productBson struct {
	ProductCode string    `bson:"productCode"`
	Price       uint64    `bson:"price"`
	Stock       uint      `bson:"stock"`
	CreatedTime time.Time `bson:"createdTime"`
	Status      int       `bson:"status"`
	Version     string    `bson:"version"`
}

func FromProductBson(o *productBson) *domain.Products {
	prd, _ := domain.NewProducts(
		domain.ProductCode(o.ProductCode),
		domain.Price(o.Price),
		domain.Stock(o.Stock),
		time.Now,
		domain.OrderStatus(o.Status),
		aggregate.Version(o.Version))

	prd.Clear()
	return prd
}

type ProductRepository struct {
	mStore *Store
}

func NewProductRepository(mongoStore *Store) *ProductRepository {
	return &ProductRepository{mStore: mongoStore}
}

func (r *ProductRepository) GetAll(ctx context.Context) ([]*domain.Products, error) {
	var result []*productBson
	if err := r.mStore.FindAll(ctx, collectionsName, bson.M{}, &result); err != nil {
		return nil, err
	}

	var orders []*domain.Products
	for _, o := range result {
		orders = append(orders, FromProductBson(o))
	}

	return orders, nil
}

func (r *ProductRepository) Get(ctx context.Context, productCode string) (*domain.Products, error) {
	var (
		bsonResult = &productBson{}
		query      = bson.M{"productCode": productCode}
	)

	if err := r.mStore.FindOne(ctx, collectionsName, query, nil, bsonResult); err != nil {
		return nil, err
	}

	return FromProductBson(bsonResult), nil
}

func (r *ProductRepository) Update(ctx context.Context, o *domain.Products) error {
	query := bson.M{"productCode": o.GetProductCode(), "version": o.GetVersion()}
	update := bson.M{"$set": bson.M{"status": o.GetStatus(), "version": aggregate.NewVersion().String()}}

	return r.mStore.Update(ctx, collectionName, query, update)
}

func (r *ProductRepository) Create(ctx context.Context, o *domain.Products) error {
	bOrder := fromProduct(o)
	if bOrder.Version == "" {
		bOrder.Version = aggregate.NewVersion().String()
	}

	return r.mStore.Store(ctx, collectionsName, bOrder)
}

func fromProduct(o *domain.Products) *productBson {
	return &productBson{
		ProductCode: o.GetProductCode(),
		Price:       uint64(o.GetPrice()),
		Stock:       uint(o.GetStock()),
		Status:      int(o.GetStatus()),
		Version:     o.GetVersion(),
	}

}
