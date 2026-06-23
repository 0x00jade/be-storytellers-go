package httpx

import "testing"

func TestNewPageEmptyContent(t *testing.T) {
	p := NewPage[int](nil, 0, 20, 0)
	if p.Content == nil {
		t.Fatal("expected non-nil empty slice")
	}
	if p.TotalPages != 0 {
		t.Errorf("expected 0 pages, got %d", p.TotalPages)
	}
}

func TestNewPageRoundsUp(t *testing.T) {
	p := NewPage([]int{1, 2, 3}, 0, 2, 5)
	if p.TotalPages != 3 {
		t.Errorf("expected 3 totalPages, got %d", p.TotalPages)
	}
}
