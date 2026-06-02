package request

type CreateCustomerAccountRequest struct {
	Name      string  `json:"name" validate:"required"`
	Email     string  `json:"email" validate:"required,email"`
	Password  string  `json:"password" validate:"required,min=8"`
	Address   string  `json:"address"`
	Latitude  float64 `json:"latitude"`
	Longitude float64 `json:"longitude"`
	Photo     string  `json:"photo"`
	Phone     string  `json:"phone" validate:"required"`
	RoleID    int64   `json:"role_id" validate:"required"`
}
