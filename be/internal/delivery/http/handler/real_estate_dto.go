package handler

// TriggerScraperRentalEstateRequest DTO
type TriggerScraperRentalEstateRequest struct {
	TargetURL string `json:"target_url" validate:"required" example:"https://www.dotproperty.co.th/en/condos-for-rent/bangkok"`
	StartPage int    `json:"start_page" example:"1"`
	MaxPage   int    `json:"max_page" example:"1"`
}
