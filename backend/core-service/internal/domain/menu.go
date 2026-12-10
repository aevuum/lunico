package domain

import "time"

type Category struct {
	ID        int64     `json:"id"`
	Slug      string    `json:"slug"`
	Name      string    `json:"name"`
	SortOrder int32     `json:"sort_order"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CategoryInput struct {
	Slug      string
	Name      string
	SortOrder int32
}

type Dish struct {
	ID          int64     `json:"id"`
	CategoryID  int64     `json:"category_id"`
	Name        string    `json:"name"`
	Description string    `json:"description"`
	Price       int64     `json:"price"`
	ImageURL    string    `json:"image_url"`
	IsAvailable bool      `json:"is_available"`
	SortOrder   int32     `json:"sort_order"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type DishInput struct {
	CategoryID  int64
	Name        string
	Description string
	Price       int64
	ImageURL    string
	IsAvailable bool
	SortOrder   int32
}

type DishFilter struct {
	CategoryID    *int64
	OnlyAvailable bool
}

type MenuSection struct {
	Category Category `json:"category"`
	Dishes   []Dish   `json:"dishes"`
}
