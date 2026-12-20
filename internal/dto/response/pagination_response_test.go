package response

import (
	"encoding/json"
	"testing"
)

func TestPaginatedResponse_JSONKeysAreLowercase(t *testing.T) {
	res := NewPaginatedResponse([]int{1, 2}, PaginationResponse{Page: 2, Limit: 2, Total: 5, TotalPages: 3})

	raw, err := json.Marshal(res)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	if len(decoded) != 2 {
		t.Errorf("keys = %v, want exactly data and pagination", decoded)
	}

	data, ok := decoded["data"].([]any)
	if !ok || len(data) != 2 {
		t.Fatalf("data = %#v, want a list of 2 items", decoded["data"])
	}

	pagination, ok := decoded["pagination"].(map[string]any)
	if !ok {
		t.Fatalf("pagination = %#v, want an object", decoded["pagination"])
	}

	want := map[string]float64{"page": 2, "limit": 2, "total": 5, "total_pages": 3}
	for key, value := range want {
		if pagination[key] != value {
			t.Errorf("pagination[%q] = %v, want %v", key, pagination[key], value)
		}
	}
}

func TestNewPaginatedResponse_NilItemsBecomeEmptyList(t *testing.T) {
	var items []string

	raw, err := json.Marshal(NewPaginatedResponse(items, PaginationResponse{Page: 1, Limit: 10}))
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	var decoded map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	data, ok := decoded["data"].([]any)
	if !ok || len(data) != 0 {
		t.Errorf("data = %#v, want an empty list [] and not null", decoded["data"])
	}
}
