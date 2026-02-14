package dto

type SystemConfigResponse struct {
	ID       uint   `json:"id"`
	Category string `json:"category"`
	Key      string `json:"key"`
	Value    string `json:"value"`
}
