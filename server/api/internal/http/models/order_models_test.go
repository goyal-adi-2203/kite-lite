package models

import (
	"encoding/json"
	"testing"
)

func TestOrderResponseOmitsInternalAccountID(t *testing.T) {
	encoded, err := json.Marshal(OrderResponse{
		Order: OrderDTO{},
	})
	if err != nil {
		t.Fatal(err)
	}

	var response map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &response); err != nil {
		t.Fatal(err)
	}
	var order map[string]json.RawMessage
	if err := json.Unmarshal(response["order"], &order); err != nil {
		t.Fatal(err)
	}
	if _, exists := order["AccountId"]; exists {
		t.Fatal("order response must not expose the internal account ID")
	}
}
