package handlers

import (
	"loadoptimizer/internal/models"
	"loadoptimizer/internal/services"
	"time"

	"github.com/gofiber/fiber/v2"
)

func OptimizeHandler(c *fiber.Ctx) error {
	var req models.OptimizeRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: "Invalid JSON format",
		})
	}

	if err := validateRequest(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(models.ErrorResponse{
			Error: err.Error(),
		})
	}

	response := services.OptimizeLoad(req.Truck, req.Orders)

	return c.Status(fiber.StatusOK).JSON(response)
}

func validateRequest(req *models.OptimizeRequest) error {
	if req.Truck.ID == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Truck ID is required")
	}
	if req.Truck.MaxWeightLbs <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "Truck max weight must be positive")
	}
	if req.Truck.MaxVolumeCuft <= 0 {
		return fiber.NewError(fiber.StatusBadRequest, "Truck max volume must be positive")
	}

	for i, order := range req.Orders {
		if order.ID == "" {
			return fiber.NewError(fiber.StatusBadRequest, "Order ID is required")
		}
		if order.PayoutCents <= 0 {
			return fiber.NewError(fiber.StatusBadRequest, "Order payout must be positive")
		}
		if order.WeightLbs <= 0 {
			return fiber.NewError(fiber.StatusBadRequest, "Order weight must be positive")
		}
		if order.VolumeCuft <= 0 {
			return fiber.NewError(fiber.StatusBadRequest, "Order volume must be positive")
		}
		if order.Origin == "" || order.Destination == "" {
			return fiber.NewError(fiber.StatusBadRequest, "Order origin and destination are required")
		}

		pickupDate, err := time.Parse("2006-01-02", order.PickupDate)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid pickup date format (use YYYY-MM-DD)")
		}
		deliveryDate, err := time.Parse("2006-01-02", order.DeliveryDate)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid delivery date format (use YYYY-MM-DD)")
		}

		if pickupDate.After(deliveryDate) {
			return fiber.NewError(fiber.StatusBadRequest, "Pickup date must be before or equal to delivery date for order "+order.ID)
		}

		_ = i
	}

	return nil
}
