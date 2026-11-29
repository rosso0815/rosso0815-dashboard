package admin

import (
	"bytes"
	"net/http"

	"github.com/a-h/templ"
)

// NavItem defines a single navigation link in the dashboard sidebar.
type NavItem struct {
	Label string
	Href  string
}

// TableColumn maps a row value key to a table column header.
type TableColumn struct {
	Key   string
	Label string
}

// TableRow represents one resource record rendered in a Table.
type TableRow struct {
	ID     string
	Values map[string]string
}

// PageRequest identifies the page of resource rows requested by a host.
type PageRequest struct {
	Page     int
	PageSize int
}

// PageResult contains one resource page and the total number of matching rows.
type PageResult struct {
	Rows  []TableRow
	Total int
}

// TablePageSizeOption defines one selectable page-size value and its URL.
type TablePageSizeOption struct {
	Size     int
	Href     string
	Selected bool
}

// TablePagination configures optional server-side pagination controls.
type TablePagination struct {
	Page         int
	PageSize     int
	TotalPages   int
	PreviousHref string
	NextHref     string
	PageSizes    []TablePageSizeOption
}

// TableConfig configures a reusable resource table and optional header actions.
type TableConfig struct {
	Title       string
	Columns     []TableColumn
	Rows        []TableRow
	Pagination  *TablePagination
	EmptyText   string
	CreateHref  string
	CreateLabel string
	EditHref    func(string) string
	DeleteHref  func(string) string
}

// FormField defines a single input rendered by ResourceForm.
type FormField struct {
	Name        string
	Label       string
	Value       string
	Type        string
	Placeholder string
	Required    bool
}

// FormConfig configures a reusable create or edit form.
type FormConfig struct {
	Title       string
	Action      string
	Method      string
	SubmitLabel string
	CancelHref  string
	Fields      []FormField
	Errors      map[string]string
}

// DeleteConfig configures a delete confirmation page.
type DeleteConfig struct {
	Title      string
	ItemLabel  string
	Action     string
	CancelHref string
}

// UnavailableConfig configures the missing-resource state rendered inside Layout.
type UnavailableConfig struct {
	Title     string
	Message   string
	BackHref  string
	BackLabel string
}

// SubmissionResult reports the outcome of a host create or update handler.
type SubmissionResult struct {
	Success  bool
	Errors   map[string]string
	NotFound bool
}

// ResourceHandlers defines host-owned persistence and validation callbacks.
type ResourceHandlers struct {
	List     func() ([]TableRow, error)
	ListPage func(PageRequest) (PageResult, error)
	Get      func(string) (TableRow, bool)
	Create   func(map[string]string) SubmissionResult
	Update   func(string, map[string]string) SubmissionResult
	Delete   func(string) bool
}

func Render(w http.ResponseWriter, r *http.Request, component templ.Component) {
	var buf bytes.Buffer
	if err := component.Render(r.Context(), &buf); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = buf.WriteTo(w)
}
