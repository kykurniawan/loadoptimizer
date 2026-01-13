package services

import (
	"loadoptimizer/internal/models"
	"sort"
	"time"
)

func OptimizeLoad(truck models.Truck, orders []models.Order) models.OptimizeResponse {
	response := models.OptimizeResponse{
		TruckID:                  truck.ID,
		SelectedOrderIDs:         []string{},
		TotalPayoutCents:         0,
		TotalWeightLbs:           0,
		TotalVolumeCuft:          0,
		UtilizationWeightPercent: 0,
		UtilizationVolumePercent: 0,
	}

	if len(orders) == 0 {
		return response
	}

	validOrders := filterValidOrders(orders)
	if len(validOrders) == 0 {
		return response
	}

	routeGroups := groupByRoute(validOrders)

	var bestCombination []models.Order
	var bestPayout int64

	for _, routeOrders := range routeGroups {
		combination := findBestCombinationGreedy(truck, routeOrders)
		totalPayout := calculateTotalPayout(combination)

		if totalPayout > bestPayout {
			bestPayout = totalPayout
			bestCombination = combination
		}
	}

	for _, order := range bestCombination {
		response.SelectedOrderIDs = append(response.SelectedOrderIDs, order.ID)
		response.TotalPayoutCents += order.PayoutCents
		response.TotalWeightLbs += order.WeightLbs
		response.TotalVolumeCuft += order.VolumeCuft
	}

	if truck.MaxWeightLbs > 0 {
		response.UtilizationWeightPercent = float64(response.TotalWeightLbs) / float64(truck.MaxWeightLbs) * 100
	}
	if truck.MaxVolumeCuft > 0 {
		response.UtilizationVolumePercent = float64(response.TotalVolumeCuft) / float64(truck.MaxVolumeCuft) * 100
	}

	return response
}

func filterValidOrders(orders []models.Order) []models.Order {
	valid := []models.Order{}

	for _, order := range orders {
		pickupDate, err1 := time.Parse("2006-01-02", order.PickupDate)
		deliveryDate, err2 := time.Parse("2006-01-02", order.DeliveryDate)

		if err1 != nil || err2 != nil || pickupDate.After(deliveryDate) {
			continue
		}

		valid = append(valid, order)
	}

	return valid
}

func groupByRoute(orders []models.Order) map[string][]models.Order {
	groups := make(map[string][]models.Order)

	for _, order := range orders {
		route := order.Origin + " -> " + order.Destination
		groups[route] = append(groups[route], order)
	}

	return groups
}

func findBestCombinationGreedy(truck models.Truck, orders []models.Order) []models.Order {
	sortedOrders := make([]models.Order, len(orders))
	copy(sortedOrders, orders)

	sort.Slice(sortedOrders, func(i, j int) bool {
		return sortedOrders[i].PayoutCents > sortedOrders[j].PayoutCents
	})

	selected := []models.Order{}
	currentWeight := 0
	currentVolume := 0

	for _, order := range sortedOrders {
		if currentWeight+order.WeightLbs <= truck.MaxWeightLbs &&
			currentVolume+order.VolumeCuft <= truck.MaxVolumeCuft {
			selected = append(selected, order)
			currentWeight += order.WeightLbs
			currentVolume += order.VolumeCuft
		}
	}

	return selected
}

func calculateTotalPayout(orders []models.Order) int64 {
	total := int64(0)
	for _, order := range orders {
		total += order.PayoutCents
	}
	return total
}
