package entity

type UserEntity struct {
	ID         int64
	Name       string
	Email      string
	Password   string
	Address    string
	Latitude   string
	Longitude  string
	Phone      string
	Photo      string
	IsVerified bool
	Token      string
	RoleName   string
	RoleID     int64
}

type QueryStringCustomer struct {
	Search    string
	Page      int64
	Limit     int64
	OrderBy   string
	OrderType string
}
