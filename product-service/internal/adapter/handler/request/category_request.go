package request

type SaveCategory struct {
	Name        string `json:"name" validate:"required"`
	Icon        string `json:"icon" validate:"required"`
	Status      string `json:"status" validate:"required"`
	Description string `json:"description"`
	ParentID    *int64 `json:"parent_id"`
}
