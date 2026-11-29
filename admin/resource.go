package admin

import (
	"bytes"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/a-h/templ"
)

const DefaultPageSize = 25

var defaultPageSizeOptions = []int{10, 25, 50, 100}

// ResourceConfig wires host-owned ResourceHandlers into standard server-rendered CRUD routes.
type ResourceConfig struct {
	BasePath        string
	Title           string
	SingularTitle   string
	PageSize        int
	PageSizeOptions []int
	Nav             []NavItem
	CurrentPath     string
	Columns         []TableColumn
	EmptyText       string
	CreateLabel     string
	Fields          []FormField
	ItemLabel       func(TableRow) string
	Handlers        ResourceHandlers
}

// RegisterResource mounts list, create, edit, and delete routes onto mux using config.Handlers.
func RegisterResource(mux *http.ServeMux, config ResourceConfig) {
	base := "/" + strings.Trim(config.BasePath, "/")
	if base == "/" {
		base = "/resource"
	}
	currentPath := config.CurrentPath
	if currentPath == "" {
		currentPath = base
	}
	singular := config.SingularTitle
	if singular == "" {
		singular = config.Title
	}
	if singular == "" {
		singular = "Entry"
	}
	listTitle := config.Title
	if listTitle == "" {
		listTitle = singular
	}

	mux.HandleFunc("GET "+base, func(w http.ResponseWriter, r *http.Request) {
		if config.Handlers.List == nil && config.Handlers.ListPage == nil {
			renderStatus(w, r, http.StatusNotFound, Layout("Unavailable", config.Nav, currentPath, Unavailable(UnavailableConfig{
				Title:   listTitle + " unavailable",
				Message: "No list handler is configured for this resource.",
			})))
			return
		}
		var tableCfg TableConfig
		var err error
		if config.Handlers.ListPage != nil {
			tableCfg, err = paginatedTableConfig(r, listTitle, config)
		} else {
			var rows []TableRow
			rows, err = config.Handlers.List()
			tableCfg = TableConfig{
				Title:       listTitle,
				Columns:     config.Columns,
				Rows:        rows,
				EmptyText:   config.EmptyText,
				CreateLabel: config.CreateLabel,
			}
		}
		if err != nil {
			renderStatus(w, r, http.StatusInternalServerError, Layout(listTitle, config.Nav, currentPath, Unavailable(UnavailableConfig{
				Title:   listTitle,
				Message: "Unable to load entries: " + err.Error(),
			})))
			return
		}
		if config.Handlers.Create != nil {
			tableCfg.CreateHref = base + "/new"
		}
		if config.Handlers.Update != nil {
			tableCfg.EditHref = func(id string) string { return base + "/" + id + "/edit" }
		}
		if config.Handlers.Delete != nil {
			tableCfg.DeleteHref = func(id string) string { return base + "/" + id + "/delete" }
		}

		renderStatus(w, r, http.StatusOK, Layout(listTitle, config.Nav, currentPath, Table(tableCfg)))
	})

	if config.Handlers.Create != nil {
		createTitle := "Add " + singular
		createAction := base + "/new"

		mux.HandleFunc("GET "+createAction, func(w http.ResponseWriter, r *http.Request) {
			formCfg := buildFormConfig(createTitle, createAction, base, config.Fields, nil, nil)
			renderStatus(w, r, http.StatusOK, Layout(createTitle, config.Nav, currentPath, ResourceForm(formCfg)))
		})

		mux.HandleFunc("POST "+createAction, func(w http.ResponseWriter, r *http.Request) {
			values, ok := parseResourceForm(r, config.Fields)
			if !ok {
				formCfg := buildFormConfig(createTitle, createAction, base, config.Fields, values, map[string]string{"form": "Invalid form submission"})
				renderStatus(w, r, http.StatusBadRequest, Layout(createTitle, config.Nav, currentPath, ResourceForm(formCfg)))
				return
			}
			res := config.Handlers.Create(values)
			if !res.Success {
				formCfg := buildFormConfig(createTitle, createAction, base, config.Fields, values, res.Errors)
				renderStatus(w, r, http.StatusOK, Layout(createTitle, config.Nav, currentPath, ResourceForm(formCfg)))
				return
			}
			http.Redirect(w, r, base, http.StatusSeeOther)
		})
	}

	if config.Handlers.Update != nil {
		editTitle := "Edit " + singular

		mux.HandleFunc("GET "+base+"/{id}/edit", func(w http.ResponseWriter, r *http.Request) {
			id := r.PathValue("id")
			row, found := findResourceRow(config.Handlers, id)
			if !found {
				renderUnavailable(w, r, config, currentPath, listTitle)
				return
			}
			action := base + "/" + id + "/edit"
			formCfg := buildFormConfig(editTitle, action, base, config.Fields, row.Values, nil)
			renderStatus(w, r, http.StatusOK, Layout(editTitle, config.Nav, currentPath, ResourceForm(formCfg)))
		})

		mux.HandleFunc("POST "+base+"/{id}/edit", func(w http.ResponseWriter, r *http.Request) {
			id := r.PathValue("id")
			action := base + "/" + id + "/edit"
			values, ok := parseResourceForm(r, config.Fields)
			if !ok {
				formCfg := buildFormConfig(editTitle, action, base, config.Fields, values, map[string]string{"form": "Invalid form submission"})
				renderStatus(w, r, http.StatusBadRequest, Layout(editTitle, config.Nav, currentPath, ResourceForm(formCfg)))
				return
			}
			res := config.Handlers.Update(id, values)
			if res.NotFound {
				renderUnavailable(w, r, config, currentPath, listTitle)
				return
			}
			if !res.Success {
				formCfg := buildFormConfig(editTitle, action, base, config.Fields, values, res.Errors)
				renderStatus(w, r, http.StatusOK, Layout(editTitle, config.Nav, currentPath, ResourceForm(formCfg)))
				return
			}
			http.Redirect(w, r, base, http.StatusSeeOther)
		})
	}

	if config.Handlers.Delete != nil {
		deleteTitle := "Delete " + singular

		mux.HandleFunc("GET "+base+"/{id}/delete", func(w http.ResponseWriter, r *http.Request) {
			id := r.PathValue("id")
			row, found := findResourceRow(config.Handlers, id)
			if !found {
				renderUnavailable(w, r, config, currentPath, listTitle)
				return
			}
			label := resolveItemLabel(config, row)
			renderStatus(w, r, http.StatusOK, Layout(deleteTitle, config.Nav, currentPath, DeleteConfirmation(DeleteConfig{
				Title:      deleteTitle,
				ItemLabel:  label,
				Action:     base + "/" + id + "/delete",
				CancelHref: base,
			})))
		})

		mux.HandleFunc("POST "+base+"/{id}/delete", func(w http.ResponseWriter, r *http.Request) {
			id := r.PathValue("id")
			if !config.Handlers.Delete(id) {
				renderUnavailable(w, r, config, currentPath, listTitle)
				return
			}
			http.Redirect(w, r, base, http.StatusSeeOther)
		})
	}
}

func paginatedTableConfig(r *http.Request, listTitle string, config ResourceConfig) (TableConfig, error) {
	page := parsePage(r.URL.Query().Get("page"))
	pageSize := config.PageSize
	if pageSize <= 0 {
		pageSize = DefaultPageSize
	}
	pageSizeOptions := pageSizeOptions(config.PageSizeOptions, pageSize)
	pageSize = parsePageSize(r.URL.Query().Get("page_size"), pageSize, pageSizeOptions)
	result, err := config.Handlers.ListPage(PageRequest{Page: page, PageSize: pageSize})
	if err != nil {
		return TableConfig{}, err
	}
	totalPages := pageCount(result.Total, pageSize)
	if totalPages > 0 && page > totalPages {
		page = totalPages
		result, err = config.Handlers.ListPage(PageRequest{Page: page, PageSize: pageSize})
		if err != nil {
			return TableConfig{}, err
		}
	}

	pagination := &TablePagination{
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
		PageSizes:  make([]TablePageSizeOption, 0, len(pageSizeOptions)),
	}
	if page > 1 {
		pagination.PreviousHref = pageHref(r.URL, page-1)
	}
	if page < totalPages {
		pagination.NextHref = pageHref(r.URL, page+1)
	}
	for _, option := range pageSizeOptions {
		pagination.PageSizes = append(pagination.PageSizes, TablePageSizeOption{
			Size:     option,
			Href:     pageSizeHref(r.URL, option),
			Selected: option == pageSize,
		})
	}
	return TableConfig{
		Title:       listTitle,
		Columns:     config.Columns,
		Rows:        result.Rows,
		Pagination:  pagination,
		EmptyText:   config.EmptyText,
		CreateLabel: config.CreateLabel,
	}, nil
}

func parsePage(value string) int {
	page, err := strconv.Atoi(value)
	if err != nil || page < 1 {
		return 1
	}
	return page
}

func parsePageSize(value string, fallback int, options []int) int {
	size, err := strconv.Atoi(value)
	if err != nil {
		return fallback
	}
	for _, option := range options {
		if size == option {
			return size
		}
	}
	return fallback
}

func pageSizeOptions(configured []int, current int) []int {
	source := configured
	if len(source) == 0 {
		source = defaultPageSizeOptions
	}
	options := make([]int, 0, len(source)+1)
	seen := make(map[int]struct{}, len(source)+1)
	for _, option := range source {
		if option <= 0 {
			continue
		}
		if _, ok := seen[option]; ok {
			continue
		}
		seen[option] = struct{}{}
		options = append(options, option)
	}
	if _, ok := seen[current]; !ok {
		options = append(options, current)
	}
	return options
}

func pageCount(total, pageSize int) int {
	if total <= 0 || pageSize <= 0 {
		return 0
	}
	return (total + pageSize - 1) / pageSize
}

func pageSizeHref(current *url.URL, pageSize int) string {
	query := current.Query()
	query.Set("page", "1")
	query.Set("page_size", strconv.Itoa(pageSize))
	copy := *current
	copy.RawQuery = query.Encode()
	return copy.RequestURI()
}

func pageHref(current *url.URL, page int) string {
	query := current.Query()
	query.Set("page", strconv.Itoa(page))
	copy := *current
	copy.RawQuery = query.Encode()
	return copy.RequestURI()
}

func findResourceRow(handlers ResourceHandlers, id string) (TableRow, bool) {
	if handlers.Get != nil {
		return handlers.Get(id)
	}
	if handlers.List == nil {
		return TableRow{}, false
	}
	rows, err := handlers.List()
	if err != nil {
		return TableRow{}, false
	}
	for _, row := range rows {
		if row.ID == id {
			return row, true
		}
	}
	return TableRow{}, false
}

func resolveItemLabel(config ResourceConfig, row TableRow) string {
	if config.ItemLabel != nil {
		if label := config.ItemLabel(row); label != "" {
			return label
		}
	}
	for _, col := range config.Columns {
		if val := row.Values[col.Key]; val != "" {
			return val
		}
	}
	return row.ID
}

func buildFormConfig(title, action, cancelHref string, templateFields []FormField, values map[string]string, errors map[string]string) FormConfig {
	fields := make([]FormField, len(templateFields))
	for i, f := range templateFields {
		if values != nil {
			if v, ok := values[f.Name]; ok {
				f.Value = v
			}
		}
		fields[i] = f
	}
	return FormConfig{
		Title:       title,
		Action:      action,
		Method:      "post",
		SubmitLabel: "Save",
		CancelHref:  cancelHref,
		Fields:      fields,
		Errors:      errors,
	}
}

func parseResourceForm(r *http.Request, fields []FormField) (map[string]string, bool) {
	if err := r.ParseForm(); err != nil {
		return map[string]string{}, false
	}
	values := make(map[string]string, len(fields))
	for _, f := range fields {
		values[f.Name] = strings.TrimSpace(r.Form.Get(f.Name))
	}
	return values, true
}

func renderUnavailable(w http.ResponseWriter, r *http.Request, config ResourceConfig, currentPath, listTitle string) {
	base := "/" + strings.Trim(config.BasePath, "/")
	if base == "/" {
		base = "/resource"
	}
	renderStatus(w, r, http.StatusNotFound, Layout("Entry Unavailable", config.Nav, currentPath, Unavailable(UnavailableConfig{
		Title:     "Entry Unavailable",
		Message:   "The requested entry could not be found or was deleted.",
		BackHref:  base,
		BackLabel: "Back to " + listTitle,
	})))
}

func renderStatus(w http.ResponseWriter, r *http.Request, status int, component templ.Component) {
	var buf bytes.Buffer
	if err := component.Render(r.Context(), &buf); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	_, _ = buf.WriteTo(w)
}
