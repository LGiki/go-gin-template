package dto

type LoginLogResponse struct {
	UserID            *uint   `json:"userId"`
	IP                string  `json:"ip"`
	UserAgent         string  `json:"userAgent"`
	LoginFailedReason *string `json:"default:null"`
}
