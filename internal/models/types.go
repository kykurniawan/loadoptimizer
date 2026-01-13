package models

type OptimizeRequest struct {
	Truck  Truck   `json:"truck"`
	Orders []Order `json:"orders"`
}

type Truck struct {
	ID            string `json:"id"`
	MaxWeightLbs  int    `json:"max_weight_lbs"`
	MaxVolumeCuft int    `json:"max_volume_cuft"`
}

type Order struct {
	ID           string `json:"id"`
	PayoutCents  int64  `json:"payout_cents"`
	WeightLbs    int    `json:"weight_lbs"`
	VolumeCuft   int    `json:"volume_cuft"`
	Origin       string `json:"origin"`
	Destination  string `json:"destination"`
	PickupDate   string `json:"pickup_date"`
	DeliveryDate string `json:"delivery_date"`
	IsHazmat     bool   `json:"is_hazmat"`
}

type OptimizeResponse struct {
	TruckID                  string   `json:"truck_id"`
	SelectedOrderIDs         []string `json:"selected_order_ids"`
	TotalPayoutCents         int64    `json:"total_payout_cents"`
	TotalWeightLbs           int      `json:"total_weight_lbs"`
	TotalVolumeCuft          int      `json:"total_volume_cuft"`
	UtilizationWeightPercent float64  `json:"utilization_weight_percent"`
	UtilizationVolumePercent float64  `json:"utilization_volume_percent"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
