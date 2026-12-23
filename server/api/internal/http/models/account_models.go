package models

type AccountResponse struct {
	ExternalID       string `json:"external_id"`
	Currency         string `json:"currency"`
	AvailableBalance string `json:"available_balance"`
	Status           string `json:"status"`
	CreatedAt        string `json:"created_at"`
}

type AccountsResponse struct {
	Accounts []AccountResponse `json:"accounts"`
}
