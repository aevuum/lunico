package handler

import (
	"strconv"

	"github.com/gofiber/fiber/v3"

	menuv1 "github.com/aevuum/lunico/proto/gen/go/menu/v1"
)

func (h *Handler) GetMenu(c fiber.Ctx) error {
	ctx, cancel := h.rpcContext(c)
	defer cancel()

	resp, err := h.menu.GetMenu(ctx, &menuv1.GetMenuRequest{})
	if err != nil {
		return fromGRPC(err)
	}
	sections := make([]menuSectionDTO, 0, len(resp.GetSections()))
	for _, s := range resp.GetSections() {
		sections = append(sections, menuSectionDTO{
			Category: categoryFromProto(s.GetCategory()),
			Dishes:   dishesFromProto(s.GetDishes()),
		})
	}
	c.Set(fiber.HeaderCacheControl, "public, max-age=60")
	return c.JSON(menuResponse{Sections: sections})
}

func (h *Handler) ListCategories(c fiber.Ctx) error {
	ctx, cancel := h.rpcContext(c)
	defer cancel()

	resp, err := h.menu.ListCategories(ctx, &menuv1.ListCategoriesRequest{})
	if err != nil {
		return fromGRPC(err)
	}
	categories := make([]categoryDTO, 0, len(resp.GetCategories()))
	for _, cat := range resp.GetCategories() {
		categories = append(categories, categoryFromProto(cat))
	}
	return c.JSON(categoriesResponse{Categories: categories})
}

func (h *Handler) ListDishes(c fiber.Ctx) error {
	req := &menuv1.ListDishesRequest{}
	if raw := c.Query("category_id"); raw != "" {
		id, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || id <= 0 {
			return fieldError("category_id", "must be a positive integer")
		}
		req.CategoryId = &id
	}

	ctx, cancel := h.rpcContext(c)
	defer cancel()

	resp, err := h.menu.ListDishes(ctx, req)
	if err != nil {
		return fromGRPC(err)
	}
	return c.JSON(dishesResponse{Dishes: dishesFromProto(resp.GetDishes())})
}

func (h *Handler) GetDish(c fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	ctx, cancel := h.rpcContext(c)
	defer cancel()

	dish, err := h.menu.GetDish(ctx, &menuv1.GetDishRequest{Id: id})
	if err != nil {
		return fromGRPC(err)
	}
	return c.JSON(dishFromProto(dish))
}

func (h *Handler) CreateDish(c fiber.Ctx) error {
	var body dishRequest
	if err := parseJSON(c, &body); err != nil {
		return err
	}
	ctx, cancel := h.rpcContext(c)
	defer cancel()

	dish, err := h.menu.CreateDish(ctx, &menuv1.CreateDishRequest{Dish: body.toProto()})
	if err != nil {
		return fromGRPC(err)
	}
	return c.Status(fiber.StatusCreated).JSON(dishFromProto(dish))
}

func (h *Handler) UpdateDish(c fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var body dishRequest
	if err := parseJSON(c, &body); err != nil {
		return err
	}
	ctx, cancel := h.rpcContext(c)
	defer cancel()

	dish, err := h.menu.UpdateDish(ctx, &menuv1.UpdateDishRequest{Id: id, Dish: body.toProto()})
	if err != nil {
		return fromGRPC(err)
	}
	return c.JSON(dishFromProto(dish))
}

func (h *Handler) DeleteDish(c fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	ctx, cancel := h.rpcContext(c)
	defer cancel()

	if _, err := h.menu.DeleteDish(ctx, &menuv1.DeleteDishRequest{Id: id}); err != nil {
		return fromGRPC(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

func (h *Handler) CreateCategory(c fiber.Ctx) error {
	var body categoryRequest
	if err := parseJSON(c, &body); err != nil {
		return err
	}
	ctx, cancel := h.rpcContext(c)
	defer cancel()

	category, err := h.menu.CreateCategory(ctx, &menuv1.CreateCategoryRequest{Category: body.toProto()})
	if err != nil {
		return fromGRPC(err)
	}
	return c.Status(fiber.StatusCreated).JSON(categoryFromProto(category))
}

func (h *Handler) UpdateCategory(c fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	var body categoryRequest
	if err := parseJSON(c, &body); err != nil {
		return err
	}
	ctx, cancel := h.rpcContext(c)
	defer cancel()

	category, err := h.menu.UpdateCategory(ctx, &menuv1.UpdateCategoryRequest{Id: id, Category: body.toProto()})
	if err != nil {
		return fromGRPC(err)
	}
	return c.JSON(categoryFromProto(category))
}

func (h *Handler) DeleteCategory(c fiber.Ctx) error {
	id, err := pathID(c)
	if err != nil {
		return err
	}
	ctx, cancel := h.rpcContext(c)
	defer cancel()

	if _, err := h.menu.DeleteCategory(ctx, &menuv1.DeleteCategoryRequest{Id: id}); err != nil {
		return fromGRPC(err)
	}
	return c.SendStatus(fiber.StatusNoContent)
}
