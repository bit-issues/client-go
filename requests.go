package clientgo

import (
	"maps"
	"net/url"
	"strconv"
	"strings"
)

// PaginationOptions holds the shared page-size and page-offset query
// parameters of the list endpoints. A nil field omits its parameter so the
// server-side default applies; a non-nil pointer renders the pointed-at value
// verbatim. The client performs no range validation: the server rejects
// limit < 1 and offset < 0, so callers must pass a valid page size or nil.
type PaginationOptions struct {
	// Limit maps to the "limit" query parameter (page size); nil omits it
	// and a non-nil pointer renders the value.
	Limit *int

	// Offset maps to the "offset" query parameter (page offset); nil omits
	// it and a non-nil pointer renders the value.
	Offset *int
}

// ToQuery renders the set pagination parameters of p as query values.
func (p PaginationOptions) ToQuery() url.Values {
	query := url.Values{}

	if p.Limit != nil {
		query.Set("limit", strconv.Itoa(*p.Limit))
	}
	if p.Offset != nil {
		query.Set("offset", strconv.Itoa(*p.Offset))
	}

	return query
}

// ListTasksParams holds the optional REST query parameters of
// GET /tasks (appended to the configured base URL). The optional scalar
// fields Sort, Project, Author and Search are pointers: nil omits the
// parameter so the server-side default applies; a non-nil pointer renders
// the pointed-at value verbatim. The Statuses/Priorities slices follow the
// empty/nil-omits rule. The embedded PaginationOptions follows the pointer
// rule for its nil pointers while a set pointer renders verbatim. Assignee
// is the exception among pointers: nil omits it while a pointer to 0
// filters to unassigned tasks.
type ListTasksParams struct {
	// PaginationOptions renders the "limit" and "offset" parameters.
	PaginationOptions

	// Sort maps to the "sort" query parameter: "created_at" sorts oldest
	// first, "-created_at" newest first. nil omits the parameter; a
	// non-nil pointer renders the value (a pointer to an empty string
	// renders sort=, which the server treats as its default). The API's
	// contract default is "-created_at" (newest first).
	Sort *string

	// Project maps to the "project" query parameter (project slug filter).
	// nil omits the parameter; a non-nil pointer renders the value (a
	// pointer to an empty string renders project=, which the server
	// treats as empty and ignores).
	Project *string

	// Author maps to the "author" query parameter (author user ID). nil
	// omits the parameter; a non-nil pointer renders the value even when
	// it points at 0 - the value must be >0 or nil (the server validates
	// min=1 and rejects 0 with a 400, so an explicit invalid value fails
	// loudly instead of being silently omitted).
	Author *int64

	// Assignee maps to the "assignee" query parameter (assignee user ID).
	// nil omits the parameter; a pointer to 0 filters to UNASSIGNED
	// (assignee=0); a positive value is an exact user ID.
	Assignee *int64

	// Statuses maps to the statuses query parameter; joined with commas by
	// ToQuery; empty/nil omits the parameter.
	Statuses []string

	// Priorities maps to the priorities query parameter; joined with commas
	// by ToQuery; empty/nil omits the parameter.
	Priorities []string

	// Search maps to the "search" query parameter (full-text filter). nil
	// omits the parameter; a non-nil pointer renders the value
	// unconditionally (a pointer to an empty string renders search=, which
	// the server treats as no filter).
	Search *string
}

// ToQuery renders the set parameters of p as query values.
func (p ListTasksParams) ToQuery() url.Values {
	query := url.Values{}
	maps.Copy(query, p.PaginationOptions.ToQuery())

	if p.Sort != nil {
		query.Set("sort", *p.Sort)
	}
	if p.Project != nil {
		query.Set("project", *p.Project)
	}
	if p.Author != nil {
		query.Set("author", strconv.FormatInt(*p.Author, 10))
	}
	if p.Assignee != nil {
		query.Set("assignee", strconv.FormatInt(*p.Assignee, 10))
	}
	if len(p.Statuses) > 0 {
		query.Set("statuses", strings.Join(p.Statuses, ","))
	}
	if len(p.Priorities) > 0 {
		query.Set("priorities", strings.Join(p.Priorities, ","))
	}
	if p.Search != nil {
		query.Set("search", *p.Search)
	}

	return query
}

// ListProjectsParams holds the optional REST query parameters of
// GET /projects (appended to the configured base URL). The optional scalar
// fields are pointers: nil omits the parameter so the server-side default
// applies; a non-nil pointer renders the pointed-at value verbatim (the
// embedded PaginationOptions follows the same rule).
type ListProjectsParams struct {
	// PaginationOptions renders the "limit" and "offset" parameters.
	PaginationOptions

	// Search maps to the "search" query parameter (project filter). nil
	// omits it; a non-nil pointer renders the value (a pointer to an
	// empty string renders search=, which the server treats as its
	// default and ignores).
	Search *string
}

// ToQuery renders the set parameters of p as query values.
func (p ListProjectsParams) ToQuery() url.Values {
	query := url.Values{}
	maps.Copy(query, p.PaginationOptions.ToQuery())

	if p.Search != nil {
		query.Set("search", *p.Search)
	}

	return query
}

// requestPath returns the canonical leading-slash form of an endpoint path.
func requestPath(path string) string {
	if strings.HasPrefix(path, "/") {
		return path
	}

	return "/" + path
}

// taskPath returns the /tasks/{id} path for a task ID.
func taskPath(id int64) string {
	return pathTasks + "/" + strconv.FormatInt(id, 10)
}
