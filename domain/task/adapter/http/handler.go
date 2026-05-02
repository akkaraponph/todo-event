package httpadapter

import (
	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/v2/bson"

	"todoe/domain/task/domain"
	"todoe/domain/task/port"
)

type Handler struct {
	useCase port.UseCase
}

func NewHandler(useCase port.UseCase) *Handler {
	return &Handler{useCase: useCase}
}

func (h *Handler) Audit(c *fiber.Ctx) error {
	var body domain.Task
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	return c.JSON(fiber.Map{"message": "audit log"})
}

func (h *Handler) Create(c *fiber.Ctx) error {
	var body struct {
		Title string `json:"title"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	result := h.useCase.CreateTask(c.Context(), body.Title)
	if result.IsError() {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": result.Error().Error()})
	}
	return c.Status(fiber.StatusCreated).JSON(result.MustGet())
}

func (h *Handler) List(c *fiber.Ctx) error {
	result := h.useCase.ListTasks(c.Context())
	if result.IsError() {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": "internal error"})
	}
	return c.JSON(result.MustGet())
}

func (h *Handler) ChangeStatus(c *fiber.Ctx) error {
	id, err := bson.ObjectIDFromHex(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}
	var body struct {
		Status domain.Status `json:"status"`
	}
	if err := c.BodyParser(&body); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}
	result := h.useCase.ChangeStatus(c.Context(), id, body.Status)
	if result.IsError() {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": result.Error().Error()})
	}
	return c.JSON(result.MustGet())
}
