package dto

type UserDto struct {
	ID         uint   `json:"id"`
	Username   string `json:"username"`
	RegisterIP string `json:"registerIP"`
	Role       uint   `json:"role"`
	Disabled   bool   `json:"disabled"`
	CreatedAt  string `json:"createdAt"`
	UpdatedAt  string `json:"updatedAt"`
}
