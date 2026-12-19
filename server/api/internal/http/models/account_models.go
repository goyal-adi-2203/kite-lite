package models


type AccountResponse struct {
    ID               uint64 `json:"id"`
    ExternalID       string `json:"external_id"`
    Currency         string `json:"currency"`
    AvailableBalance string `json:"available_balance"`
    Status           string `json:"status"`
    CreatedAt        string `json:"created_at"`
}

type AccountsResponse struct {
    Accounts []AccountResponse `json:"accounts"`
}