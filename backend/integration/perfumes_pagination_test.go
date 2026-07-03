package integration

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

// seedPerfumeNamed seeds a perfume with a specific name (for asserting page
// ordering/content) and returns its ID.
func seedPerfumeNamed(t *testing.T, p *pgxpool.Pool, name string) int {
	t.Helper()
	var id int
	err := p.QueryRow(context.Background(),
		`INSERT INTO perfumes (name, brand, price, gender, accords, notes_top, notes_middle, notes_base)
		 VALUES ($1, $2, $3, $4, $5, $5, $5, $5) RETURNING id`,
		name, "Pagination Brand", 4900, "унисекс", []string{},
	).Scan(&id)
	if err != nil {
		t.Fatalf("seedPerfumeNamed: %v", err)
	}
	return id
}

type pagedPerfumesResponse struct {
	Items []struct {
		ID   int    `json:"id"`
		Name string `json:"name"`
	} `json:"items"`
	Total  int `json:"total"`
	Limit  int `json:"limit"`
	Offset int `json:"offset"`
}

func decodePagedPerfumes(t *testing.T, resp *http.Response) pagedPerfumesResponse {
	t.Helper()
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	var out pagedPerfumesResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return out
}

// TestListPerfumesPaged_ReturnsRequestedSlice — the shared test catalog grows
// as other integration tests seed perfumes, so instead of asserting an
// absolute total we snapshot the count before seeding 3 known perfumes, then
// request exactly that slice by offset and verify both its contents (in
// insertion/id order) and that total grew by exactly 3.
func TestListPerfumesPaged_ReturnsRequestedSlice(t *testing.T) {
	before := decodePagedPerfumes(t, getJSON(t, "/api/v1/perfumes?limit=1&offset=0", ""))

	idA := seedPerfumeNamed(t, testPool, "Pagination Test A")
	idB := seedPerfumeNamed(t, testPool, "Pagination Test B")
	idC := seedPerfumeNamed(t, testPool, "Pagination Test C")

	page := decodePagedPerfumes(t, getJSON(t, fmt.Sprintf("/api/v1/perfumes?limit=3&offset=%d", before.Total), ""))

	if page.Total != before.Total+3 {
		t.Errorf("total=%d, want %d", page.Total, before.Total+3)
	}
	if len(page.Items) != 3 {
		t.Fatalf("items len=%d, want 3", len(page.Items))
	}
	gotIDs := []int{page.Items[0].ID, page.Items[1].ID, page.Items[2].ID}
	wantIDs := []int{idA, idB, idC}
	for i := range wantIDs {
		if gotIDs[i] != wantIDs[i] {
			t.Errorf("items[%d].ID=%d, want %d (order should follow insertion/id order)", i, gotIDs[i], wantIDs[i])
		}
	}
}

// TestListPerfumesPaged_HasMoreViaTotal — the frontend derives "has more" from
// perfumes.length < total (see web/pages/Catalog.tsx); verify that arithmetic
// holds: requesting fewer than `total` items leaves more to fetch.
func TestListPerfumesPaged_HasMoreViaTotal(t *testing.T) {
	seedPerfumeNamed(t, testPool, "Pagination HasMore Filler")

	page := decodePagedPerfumes(t, getJSON(t, "/api/v1/perfumes?limit=1&offset=0", ""))
	if page.Total < 2 {
		t.Fatalf("expected at least 2 perfumes in catalog, total=%d", page.Total)
	}
	hasMore := len(page.Items) < page.Total
	if !hasMore {
		t.Error("expected hasMore=true when limit=1 and total>=2")
	}
}

// TestListPerfumesPaged_OffsetBeyondTotal — an offset past the end returns an
// empty (not error) page with the correct total still reported.
func TestListPerfumesPaged_OffsetBeyondTotal(t *testing.T) {
	before := decodePagedPerfumes(t, getJSON(t, "/api/v1/perfumes?limit=1&offset=0", ""))

	page := decodePagedPerfumes(t, getJSON(t, fmt.Sprintf("/api/v1/perfumes?limit=10&offset=%d", before.Total+1000), ""))
	if len(page.Items) != 0 {
		t.Errorf("items len=%d, want 0 for offset beyond total", len(page.Items))
	}
	if page.Total != before.Total {
		t.Errorf("total=%d, want %d (unchanged by offset)", page.Total, before.Total)
	}
}

// TestListPerfumesPaged_NegativeOffsetDefaultsToZero mirrors the handler's
// documented behavior (negative offset clamped to 0).
func TestListPerfumesPaged_NegativeOffsetDefaultsToZero(t *testing.T) {
	page := decodePagedPerfumes(t, getJSON(t, "/api/v1/perfumes?limit=1&offset=-10", ""))
	if page.Offset != 0 {
		t.Errorf("offset=%d, want 0", page.Offset)
	}
}

// TestListPerfumesPaged_InvalidLimit covers the boundary validation in
// PerfumeHandler.List: limit must be a positive integer <= 100.
func TestListPerfumesPaged_InvalidLimit(t *testing.T) {
	cases := []string{
		"/api/v1/perfumes?limit=0",
		"/api/v1/perfumes?limit=-5",
		"/api/v1/perfumes?limit=101",
		"/api/v1/perfumes?limit=abc",
	}
	for _, path := range cases {
		resp := getJSON(t, path, "")
		if resp.StatusCode != http.StatusBadRequest {
			body, _ := io.ReadAll(resp.Body)
			t.Errorf("%s: status=%d, want 400, body=%s", path, resp.StatusCode, body)
		}
		resp.Body.Close()
	}
}

// TestListPerfumesPaged_DefaultFullListBackwardsCompat — without limit/offset
// params, the endpoint still returns the legacy bare array (not the
// {items,total,...} envelope) — existing callers (e.g. admin tooling) depend
// on this shape.
func TestListPerfumesPaged_DefaultFullListBackwardsCompat(t *testing.T) {
	resp := getJSON(t, "/api/v1/perfumes", "")
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		t.Fatalf("status=%d body=%s", resp.StatusCode, body)
	}
	var out []map[string]any
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		t.Fatalf("expected bare array response, decode failed: %v", err)
	}
}
