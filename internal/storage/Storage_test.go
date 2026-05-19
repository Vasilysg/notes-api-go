package storage

import (
	"api_proj/internal/models"
	"testing"
)

func TestEdit(t *testing.T) {
	arr := []models.BodyNote{{ID: "1", Content: "text"}}

	res := Edit(arr, "test", 0)

	if len(res) != 1 {
		t.Errorf("expected length 1, got %d", len(res))
	}
	
	if res[0].Content != "test" {
		t.Errorf("expected test in result, got %s", res[0].Content)
	}
}

func TestDel(t *testing.T) {
	arr := []models.BodyNote{{ID: "1", Content: "text"}}

	res := Del(1, arr)

	if len(res) == 0 {
		t.Errorf("expected length 1, got %d", len(res))
	}
}

func TestAllDel(t *testing.T) {
	arr := []models.BodyNote{{ID: "1", Content: "text"}, {ID: "2", Content: "text_2"}}

	res := All_Del(arr)

	if len(res) != 0 {
		t.Errorf("expected length 1, got %d", len(res))
	}
}