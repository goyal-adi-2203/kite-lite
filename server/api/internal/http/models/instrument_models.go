package models

type InstrumentResponse struct {
	ID       uint64  `json:"id"`
	Exchange string  `json:"exchange"`
	Symbol   string  `json:"symbol"`
	Name     *string `json:"name"`
	Currency string  `json:"currency"`
}

type InstrumentSearchResponse struct {
	Instruments []InstrumentResponse `json:"instruments"`
}