package grpctransport

import (
	"context"

	"google.golang.org/protobuf/types/known/emptypb"

	"github.com/aevuum/lunico/backend/core-service/internal/domain"
	menuv1 "github.com/aevuum/lunico/proto/gen/go/menu/v1"
)

type MenuService interface {
	GetMenu(ctx context.Context) ([]domain.MenuSection, error)
	ListCategories(ctx context.Context) ([]domain.Category, error)
	ListDishes(ctx context.Context, categoryID *int64) ([]domain.Dish, error)
	GetDish(ctx context.Context, id int64) (domain.Dish, error)
	CreateDish(ctx context.Context, in domain.DishInput) (domain.Dish, error)
	UpdateDish(ctx context.Context, id int64, in domain.DishInput) (domain.Dish, error)
	DeleteDish(ctx context.Context, id int64) error
	CreateCategory(ctx context.Context, in domain.CategoryInput) (domain.Category, error)
	UpdateCategory(ctx context.Context, id int64, in domain.CategoryInput) (domain.Category, error)
	DeleteCategory(ctx context.Context, id int64) error
}

type MenuHandler struct {
	menuv1.UnimplementedMenuServiceServer
	svc MenuService
}

func NewMenuHandler(svc MenuService) *MenuHandler {
	return &MenuHandler{svc: svc}
}

func (h *MenuHandler) GetMenu(ctx context.Context, _ *menuv1.GetMenuRequest) (*menuv1.GetMenuResponse, error) {
	sections, err := h.svc.GetMenu(ctx)
	if err != nil {
		return nil, toStatus(err)
	}
	resp := &menuv1.GetMenuResponse{Sections: make([]*menuv1.MenuSection, 0, len(sections))}
	for _, s := range sections {
		resp.Sections = append(resp.Sections, &menuv1.MenuSection{
			Category: categoryToProto(s.Category),
			Dishes:   dishesToProto(s.Dishes),
		})
	}
	return resp, nil
}

func (h *MenuHandler) ListCategories(ctx context.Context, _ *menuv1.ListCategoriesRequest) (*menuv1.ListCategoriesResponse, error) {
	categories, err := h.svc.ListCategories(ctx)
	if err != nil {
		return nil, toStatus(err)
	}
	return &menuv1.ListCategoriesResponse{Categories: categoriesToProto(categories)}, nil
}

func (h *MenuHandler) ListDishes(ctx context.Context, req *menuv1.ListDishesRequest) (*menuv1.ListDishesResponse, error) {
	dishes, err := h.svc.ListDishes(ctx, req.CategoryId)
	if err != nil {
		return nil, toStatus(err)
	}
	return &menuv1.ListDishesResponse{Dishes: dishesToProto(dishes)}, nil
}

func (h *MenuHandler) GetDish(ctx context.Context, req *menuv1.GetDishRequest) (*menuv1.Dish, error) {
	dish, err := h.svc.GetDish(ctx, req.GetId())
	if err != nil {
		return nil, toStatus(err)
	}
	return dishToProto(dish), nil
}

func (h *MenuHandler) CreateDish(ctx context.Context, req *menuv1.CreateDishRequest) (*menuv1.Dish, error) {
	if req.GetDish() == nil {
		return nil, requiredField("dish")
	}
	dish, err := h.svc.CreateDish(ctx, dishInputFromProto(req.GetDish()))
	if err != nil {
		return nil, toStatus(err)
	}
	return dishToProto(dish), nil
}

func (h *MenuHandler) UpdateDish(ctx context.Context, req *menuv1.UpdateDishRequest) (*menuv1.Dish, error) {
	if req.GetDish() == nil {
		return nil, requiredField("dish")
	}
	dish, err := h.svc.UpdateDish(ctx, req.GetId(), dishInputFromProto(req.GetDish()))
	if err != nil {
		return nil, toStatus(err)
	}
	return dishToProto(dish), nil
}

func (h *MenuHandler) DeleteDish(ctx context.Context, req *menuv1.DeleteDishRequest) (*emptypb.Empty, error) {
	if err := h.svc.DeleteDish(ctx, req.GetId()); err != nil {
		return nil, toStatus(err)
	}
	return &emptypb.Empty{}, nil
}

func (h *MenuHandler) CreateCategory(ctx context.Context, req *menuv1.CreateCategoryRequest) (*menuv1.Category, error) {
	if req.GetCategory() == nil {
		return nil, requiredField("category")
	}
	category, err := h.svc.CreateCategory(ctx, categoryInputFromProto(req.GetCategory()))
	if err != nil {
		return nil, toStatus(err)
	}
	return categoryToProto(category), nil
}

func (h *MenuHandler) UpdateCategory(ctx context.Context, req *menuv1.UpdateCategoryRequest) (*menuv1.Category, error) {
	if req.GetCategory() == nil {
		return nil, requiredField("category")
	}
	category, err := h.svc.UpdateCategory(ctx, req.GetId(), categoryInputFromProto(req.GetCategory()))
	if err != nil {
		return nil, toStatus(err)
	}
	return categoryToProto(category), nil
}

func (h *MenuHandler) DeleteCategory(ctx context.Context, req *menuv1.DeleteCategoryRequest) (*emptypb.Empty, error) {
	if err := h.svc.DeleteCategory(ctx, req.GetId()); err != nil {
		return nil, toStatus(err)
	}
	return &emptypb.Empty{}, nil
}
