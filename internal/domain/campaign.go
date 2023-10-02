package domain

import (
	"github.com/mehcavdar/go-ddd/pkg/aggregate"
	"time"
)

type CampaignCode string

type Duration uint

type PriceManipulationLimit uint

type TargetSalesCount uint

type Campaign struct {
	aggregate.Root

	ProductCode            ProductCode
	CampaignCode           CampaignCode
	Duration               Duration
	PriceManipulationLimit PriceManipulationLimit
	TargetSalesCount       TargetSalesCount
	CreatedTime            time.Time
	Status                 OrderStatus
	Version                aggregate.Version
}

func NewCampaings(productCode ProductCode, campaignName CampaignCode, duration Duration,
	priceManipulationLimit PriceManipulationLimit, targetSalesCount TargetSalesCount, now aggregate.Now,
	status OrderStatus, version aggregate.Version) (*Campaign, error) {
	o := Campaign{
		ProductCode:            productCode,
		CampaignCode:           campaignName,
		Duration:               duration,
		PriceManipulationLimit: priceManipulationLimit,
		TargetSalesCount:       targetSalesCount,
		CreatedTime:            now(),
		Status:                 status,
		Version:                version,
	}
	if err := IsCampaignValid(&o); err != nil {
		return nil, err
	}
	o.AddEvent(CreatedEvent{id: string(productCode)})

	return &o, nil
}

func (o *Campaign) Pay() {
	o.Status = Paid
	o.AddEvent(PaidEvent{id: string(o.ProductCode)})
}

func (o *Campaign) Cancel() {
	o.Status = Canceled
	o.AddEvent(CancelledEvent{id: string(o.ProductCode)})
}

func (o *Campaign) Ship() error {
	if o.Status != Paid {
		return ErrNotPaid
	}
	o.Status = Shipped
	return nil
}
func (o *Campaign) GetProductCode() string { return string(o.ProductCode) }

func (o *Campaign) GetCampaignCode() CampaignCode { return o.CampaignCode }

func (o *Campaign) GetPriceManipulationLimit() PriceManipulationLimit {
	return o.PriceManipulationLimit
}
func (o *Campaign) GetDuration() Duration { return o.Duration }

func (o *Campaign) GetTargetSalesCount() TargetSalesCount { return o.TargetSalesCount }

func (o *Campaign) GetVersion() string { return o.Version.String() }

func (o *Campaign) GetStatus() OrderStatus { return o.Status }

func IsCampaignValid(o *Campaign) error {
	if o.ProductCode == "" || string(o.CampaignCode) == "" || o.PriceManipulationLimit == 0 {
		return ErrInvalidValue
	}
	return nil
}
