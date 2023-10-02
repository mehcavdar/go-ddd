package domain

import (
	"github.com/google/uuid"
	"github.com/mehcavdar/go-ddd/pkg/aggregate"
	"math/rand"
	"time"
)

type OrderID string

type OrderStatus int

type Quantity uint

const (
	Unknown OrderStatus = iota
	Submitted
	Paid
	Shipped
	Canceled
)

type Order struct {
	aggregate.Root

	Id          OrderID
	CustomerID  CustomerID
	ProductID   ProductID
	Quantity    Quantity
	CreatedTime time.Time
	Status      OrderStatus
	Version     aggregate.Version
}

func NewOrder(id OrderID, customerID CustomerID,
	productID ProductID, quantity Quantity, now aggregate.Now,
	status OrderStatus, version aggregate.Version) (*Order, error) {
	if id == "" {
		id = OrderID(uuid.New().String())
	}
	o := Order{
		Id:          id,
		CustomerID:  customerID,
		ProductID:   productID,
		Quantity:    quantity,
		CreatedTime: now(),
		Status:      status,
		Version:     version,
	}
	if err := valid(&o); err != nil {
		return nil, err
	}
	o.AddEvent(CreatedEvent{id: string(id)})

	return &o, nil
}
func NewQuantity() Quantity {
	min := 1
	max := 300
	quantity := rand.Intn(max-min) + min

	return Quantity(quantity)
}

func (o *Order) Pay() {
	o.Status = Paid
	o.AddEvent(PaidEvent{id: string(o.Id)})
}

func (o *Order) Cancel() {
	o.Status = Canceled
	o.AddEvent(CancelledEvent{id: string(o.Id)})
}

func (o *Order) Ship() error {
	if o.Status != Paid {
		return ErrNotPaid
	}
	o.Status = Shipped
	return nil
}

func (o *Order) GetID() string { return string(o.Id) }

func (o *Order) GetProductID() string { return o.ProductID.String() }

func (o *Order) GetQuantity() Quantity { return o.Quantity }

func (o *Order) GetCustomerID() string { return o.CustomerID.String() }

func (o *Order) GetVersion() string { return o.Version.String() }

func (o *Order) GetStatus() OrderStatus { return o.Status }

func valid(o *Order) error {
	//
	if o.Id == "" || o.CustomerID == "" || o.ProductID == "" {
		return ErrInvalidValue
	}
	return nil
}
