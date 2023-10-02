package query

type (
	GetOrdersDto struct {
		OrderViews []OrderView
	}

	GetOrderDto struct {
		OrderView OrderView
	}

	OrderView struct {
		ID         string
		CustomerID string
		ProductID  string
		Quantity   uint
		Status     int
	}

	GetProductsDto struct {
		ProductView []ProductView
	}

	GetProductDto struct {
		ProductView ProductView
	}

	ProductView struct {
		ProductCode string
		Price       uint64
		Stock       uint
		Status      int
	}

	GetCampaignsDto struct {
		CampaignView []CampaignView
	}

	GetCampaignDto struct {
		CampaignView CampaignView
	}

	CampaignView struct {
		CampaignCode           string
		ProductCode            string
		Duration               uint
		PriceManipulationLimit uint
		TargetSalesCount       uint
		Status                 int
	}
)
