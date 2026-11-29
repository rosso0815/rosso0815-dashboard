package admin

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestParsePage(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  int
	}{
		{name: "missing", want: 1},
		{name: "malformed", value: "abc", want: 1},
		{name: "zero", value: "0", want: 1},
		{name: "negative", value: "-2", want: 1},
		{name: "positive", value: "3", want: 3},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := parsePage(tt.value); got != tt.want {
				t.Fatalf("parsePage(%q) = %d, want %d", tt.value, got, tt.want)
			}
		})
	}
}

func TestPageCount(t *testing.T) {
	tests := []struct {
		total, pageSize, want int
	}{
		{total: 0, pageSize: 10, want: 0},
		{total: 1, pageSize: 10, want: 1},
		{total: 10, pageSize: 10, want: 1},
		{total: 11, pageSize: 10, want: 2},
		{total: 25, pageSize: 10, want: 3},
		{total: 10, pageSize: 0, want: 0},
	}
	for _, tt := range tests {
		if got := pageCount(tt.total, tt.pageSize); got != tt.want {
			t.Errorf("pageCount(%d, %d) = %d, want %d", tt.total, tt.pageSize, got, tt.want)
		}
	}
}

func TestPageSizeOptions(t *testing.T) {
	options := pageSizeOptions([]int{10, 25, 25, 0, -1}, 15)
	if got, want := options, []int{10, 25, 15}; !equalInts(got, want) {
		t.Fatalf("pageSizeOptions() = %v, want %v", got, want)
	}
	if got := parsePageSize("25", 10, options); got != 25 {
		t.Fatalf("parsePageSize() = %d, want 25", got)
	}
	if got := parsePageSize("50", 10, options); got != 10 {
		t.Fatalf("invalid parsePageSize() = %d, want fallback 10", got)
	}
}

func equalInts(left, right []int) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func TestPaginatedTableConfigUsesDefaultAndClampsPage(t *testing.T) {
	var requests []PageRequest
	config := ResourceConfig{
		Handlers: ResourceHandlers{
			ListPage: func(request PageRequest) (PageResult, error) {
				requests = append(requests, request)
				return PageResult{
					Rows:  []TableRow{{ID: "last"}},
					Total: 51,
				}, nil
			},
		},
	}
	request := httptest.NewRequest("GET", "/users?page=999", nil)
	table, err := paginatedTableConfig(request, "Users", config)
	if err != nil {
		t.Fatalf("paginatedTableConfig returned error: %v", err)
	}
	if len(requests) != 2 {
		t.Fatalf("expected initial and clamped requests, got %d", len(requests))
	}
	if requests[0] != (PageRequest{Page: 999, PageSize: DefaultPageSize}) {
		t.Fatalf("unexpected initial request: %+v", requests[0])
	}
	if requests[1] != (PageRequest{Page: 3, PageSize: DefaultPageSize}) {
		t.Fatalf("unexpected clamped request: %+v", requests[1])
	}
	if table.Pagination == nil || table.Pagination.Page != 3 || table.Pagination.TotalPages != 3 {
		t.Fatalf("unexpected pagination metadata: %+v", table.Pagination)
	}
}

func TestRegisterResourceUsesPaginatedHandler(t *testing.T) {
	var requests []PageRequest
	mux := NewResourceMux(ResourceConfig{
		BasePath: "/users",
		Title:    "Users",
		PageSize: 2,
		Columns:  []TableColumn{{Key: "name", Label: "Name"}},
		Handlers: ResourceHandlers{
			ListPage: func(request PageRequest) (PageResult, error) {
				requests = append(requests, request)
				return PageResult{
					Rows:  []TableRow{{ID: "last", Values: map[string]string{"name": "Last"}}},
					Total: 5,
				}, nil
			},
		},
	})

	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/users?page=invalid&filter=active", nil))
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), "Last") {
		t.Fatalf("paginated list failed: status=%d body=%s", rec.Code, rec.Body.String())
	}
	if len(requests) != 1 || requests[0] != (PageRequest{Page: 1, PageSize: 2}) {
		t.Fatalf("unexpected page request: %+v", requests)
	}
}

func TestPageHrefPreservesQueryParameters(t *testing.T) {
	request := httptest.NewRequest("GET", "/users?page=2&filter=active", nil)
	if got, want := pageHref(request.URL, 3), "/users?filter=active&page=3"; got != want {
		t.Fatalf("pageHref() = %q, want %q", got, want)
	}
	if got, want := pageSizeHref(request.URL, 50), "/users?filter=active&page=1&page_size=50"; got != want {
		t.Fatalf("pageSizeHref() = %q, want %q", got, want)
	}
}

func TestRegisterResourcePaginatedErrorAndEmptyState(t *testing.T) {
	mux := NewResourceMux(ResourceConfig{
		BasePath:  "/broken",
		Title:     "Broken",
		EmptyText: "No broken entries",
		Handlers: ResourceHandlers{
			ListPage: func(PageRequest) (PageResult, error) {
				return PageResult{}, errors.New("database offline")
			},
		},
	})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/broken", nil))
	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "database offline") {
		t.Fatalf("expected paginated list error, status=%d body=%s", rec.Code, rec.Body.String())
	}

	mux = NewResourceMux(ResourceConfig{
		BasePath:  "/empty",
		Title:     "Empty",
		EmptyText: "No empty entries",
		Handlers: ResourceHandlers{
			ListPage: func(PageRequest) (PageResult, error) {
				return PageResult{}, nil
			},
		},
	})
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest("GET", "/empty", nil))
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "No empty entries") {
		t.Fatalf("expected paginated empty state, status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func NewResourceMux(config ResourceConfig) *http.ServeMux {
	mux := http.NewServeMux()
	RegisterResource(mux, config)
	return mux
}
