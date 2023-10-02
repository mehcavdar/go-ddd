package domain

import (
	"github.com/mehcavdar/go-ddd/pkg/aggregate"
	"math/rand"
	"time"
)

type ProductCode string

type Price uint64

type Stock uint

type Products struct {
	aggregate.Root

	ProductCode ProductCode
	Price       Price
	Stock       Stock
	CreatedTime time.Time
	Status      OrderStatus
	Version     aggregate.Version
}

func NewProducts(productCode ProductCode, price Price, stock Stock, now aggregate.Now,
	status OrderStatus, version aggregate.Version) (*Products, error) {
	p := Products{
		ProductCode: productCode,
		Price:       price,
		Stock:       stock,
		CreatedTime: now(),
		Status:      status,
		Version:     version,
	}
	if err := Isvalid(&p); err != nil {
		return nil, err
	}
	p.AddEvent(CreatedEvent{id: string(productCode)})

	return &p, nil
}
func NewStock() Stock {
	min := 1
	max := 500
	quantity := rand.Intn(max-min) + min

	return Stock(quantity)
}
func (o *Products) Pay() {
	o.Status = Paid
	o.AddEvent(PaidEvent{id: string(o.ProductCode)})
}

func (o *Products) Cancel() {
	o.Status = Canceled
	o.AddEvent(CancelledEvent{id: string(o.ProductCode)})
}

func (o *Products) Ship() error {
	if o.Status != Paid {
		return ErrNotPaid
	}
	o.Status = Shipped
	return nil
}
func NewPrice() Price {
	min := 1
	max := 300
	quantity := rand.Intn(max-min) + min

	return Price(quantity)
}

func (p *Products) GetProductCode() string { return string(p.ProductCode) }

func (p *Products) GetStock() Stock { return p.Stock }

func (p *Products) GetPrice() Price { return p.Price }

func (p *Products) GetVersion() string { return p.Version.String() }

func (p *Products) GetStatus() OrderStatus { return p.Status }

func Isvalid(p *Products) error {
	if p.ProductCode == "" || p.GetPrice() == 0 || p.GetStock() == 0 {
		return ErrInvalidValue
	}
	return nil
}
