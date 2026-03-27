package request

type CreateCustomerAccountRequest struct {
	Name      string `json:"name" validate:"required"`
	Email     string `json:"email" validate:"required,email"`
	Password  string `json:"password" validate:"required,min=8"`
	Address   string `json:"address"`
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
	Phone     string `json:"phone" validate:"required"`
	Photo     string `json:"photo"`
	RoleID    int64  `json:"role_id" validate:"required"`
}
