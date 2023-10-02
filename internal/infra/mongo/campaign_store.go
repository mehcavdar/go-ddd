package mongo

import (
	"context"
	"github.com/mehcavdar/go-ddd/internal/domain"
	"github.com/mehcavdar/go-ddd/pkg/aggregate"
	"gopkg.in/mgo.v2/bson"
	"time"
)

const collectiName = "campaigns"

type campaignBson struct {
	CampaignCode           string    `bson:"campaignCode"`
	ProductCode            string    `bson:"customerId"`
	Duration               uint      `bson:"duration"`
	PriceManipulationLimit uint      `bson:"priceManipulationLimit"`
	TargetSalesCount       uint      `bson:"targetSalesCount"`
	CreatedTime            time.Time `bson:"createdTime"`
	Status                 int       `bson:"status"`
	Version                string    `bson:"version"`
}

func FromCampaignBson(o *campaignBson) *domain.Campaign {
	cmpg, _ := domain.NewCampaings(domain.ProductCode(o.ProductCode),
		domain.CampaignCode(o.CampaignCode),
		domain.Duration(o.Duration),
		domain.PriceManipulationLimit(o.PriceManipulationLimit),
		domain.TargetSalesCount(o.TargetSalesCount),
		time.Now,
		domain.OrderStatus(o.Status),
		aggregate.Version(o.Version))

	cmpg.Clear()
	return cmpg
}

type CampaignRepository struct {
	mStore *Store
}

func NewCampaignRepository(mongoStore *Store) *CampaignRepository {
	return &CampaignRepository{mStore: mongoStore}
}

func (r *CampaignRepository) GetAll(ctx context.Context) ([]*domain.Campaign, error) {
	var result []*campaignBson
	if err := r.mStore.FindAll(ctx, collectiName, bson.M{}, &result); err != nil {
		return nil, err
	}

	var campaigns []*domain.Campaign
	for _, o := range result {
		campaigns = append(campaigns, FromCampaignBson(o))
	}

	return campaigns, nil
}

func (r *CampaignRepository) Get(ctx context.Context, id string) (*domain.Campaign, error) {
	var (
		bsonResult = &campaignBson{}
		query      = bson.M{"campaignCode": id}
	)

	if err := r.mStore.FindOne(ctx, collectiName, query, nil, bsonResult); err != nil {
		return nil, err
	}

	return FromCampaignBson(bsonResult), nil
}

func (r *CampaignRepository) Update(ctx context.Context, o *domain.Campaign) error {
	query := bson.M{"campaignCode": o.CampaignCode, "version": o.Version}
	update := bson.M{"$set": bson.M{"status": o.Status, "version": aggregate.NewVersion().String()}}

	return r.mStore.Update(ctx, collectiName, query, update)
}

func (r *CampaignRepository) Create(ctx context.Context, o *domain.Campaign) error {
	bOrder := fromCampaign(o)
	if bOrder.Version == "" {
		bOrder.Version = aggregate.NewVersion().String()
	}

	return r.mStore.Store(ctx, collectiName, bOrder)
}

func fromCampaign(o *domain.Campaign) *campaignBson {
	return &campaignBson{
		CampaignCode:           string(o.GetCampaignCode()),
		ProductCode:            o.GetProductCode(),
		Duration:               uint(o.GetDuration()),
		PriceManipulationLimit: uint(o.GetPriceManipulationLimit()),
		TargetSalesCount:       uint(o.GetTargetSalesCount()),
		Status:                 int(o.GetStatus()),
		Version:                o.GetVersion(),
	}
}
