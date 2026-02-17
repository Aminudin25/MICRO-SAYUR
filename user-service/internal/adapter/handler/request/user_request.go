package request

type SigninRequest struct {
	Email    string `json:"email" validate:"required,email"`
	Password string `json:"password" validate:"required,min=8"`
}

type SignUpRequest struct {
	Name            string `json:"name" validate:"required"`
	Email           string `json:"email" validate:"required,email"`
	Password        string `json:"password" validate:"required,min=8"`
	PasswordConfirm string `json:"password_confirmation" validate:"required,eqfield=Password"`
}

type ForgetPasswordRequest struct {
	Email string `json:"email" validate:"required,email"`
}

type UpdatePasswordRequest struct {
	Password        string `json:"password,omitempty"`
	PasswordNew     string `json:"password_new" validate:"required"`
	PasswordConfirm string `json:"password_confirmation" validate:"required,eqfield=PasswordNew"`
}

type UpdateProfileRequest struct {
	Name      string  `json:"name" validate:"required"`
	Email     string  `json:"email" validate:"required,email"`
	Address   string  `json:"address" validate:"required"`
	Latitude  float64 `json:"latitude" validate:"required"`
	Longitude float64 `json:"longitude" validate:"required"`
	Phone     int64   `json:"phone" validate:"required"`
	Photo     string  `json:"photo" validate:"required"`
}
