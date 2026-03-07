package response

type SigningResponse struct {
	Role        string `json:"role"`
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Email       string `json:"email"`
	Phone       string `json:"phone"`
	Latitude    string `json:"latitude"`
	Longitude   string `json:"longitude"`
	Is_Verified bool   `json:"is_verified"`
	AccessToken string `json:"access_token"`
}

type TokenResponse struct {
	Token string `json:"token"`
}

type GetProfileResponse struct {
	Role      string `json:"role"`
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Address   string `json:"address"`
	Phone     string `json:"phone"`
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
	Photo     string `json:"photo"`
}

type CustomerResponse struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Email     string `json:"email"`
	Address   string `json:"address"`
	Phone     string `json:"phone"`
	Latitude  string `json:"latitude"`
	Longitude string `json:"longitude"`
	Photo     string `json:"photo"`
	RoleName  string `json:"role_name"`
	RoleID    int64  `json:"role_id"`
}
