package clientgo_test

import (
	"net/url"
	"reflect"
	"testing"

	clientgo "github.com/bit-issues/client-go"
)

// Addressable fixtures for the pointer-valued Assignee, Limit, Offset, Sort,
// Project, Author and Search fields (mnd compliance).
var (
	testAssigneeUnassigned = int64(0)
	testAssigneeTarget     = int64(testListAssigneeID)
	testLimitPage          = testListLimit
	testOffsetPage         = testListOffset
	testLimitZero          = int(0)
	testOffsetZero         = int(0)
	testLimitNegative      = int(-1)
	testOffsetNegative     = int(-5)
	testSortNewest         = "-created_at"
	testSortEmpty          = ""
	testProjectSlug        = "backend-service"
	testProjectEmpty       = ""
	testSearchEmpty        = ""
	testSearchProjects     = "demo"
	testSearchLogin        = "login"
	testSearchFull         = "nil pointer dereference"
	testAuthorZero         = int64(0)
	testAuthorPositive     = int64(testListAuthorID)
)

// TestListTasksParamsToQuery checks the render rules of ListTasksParams.ToQuery:
// nil pointers omit, non-nil pointers render verbatim (including a pointer to
// an empty string and a pointer to 0), slices join with commas, and Assignee
// is nil-omitted while a pointer to 0 still renders assignee=0.
func TestListTasksParamsToQuery(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		params clientgo.ListTasksParams
		want   url.Values
	}{
		{
			name:   "zero value omits everything",
			params: clientgo.ListTasksParams{},
			want:   url.Values{},
		},
		{
			name: "all fields set pass through verbatim",
			params: clientgo.ListTasksParams{
				PaginationOptions: clientgo.PaginationOptions{
					Limit:  &testLimitPage,
					Offset: &testOffsetPage,
				},
				Sort:       &testSortNewest,
				Project:    &testProjectSlug,
				Author:     &testAuthorPositive,
				Assignee:   &testAssigneeTarget,
				Statuses:   []string{"New", "In Progress"},
				Priorities: []string{"Minor", "Critical"},
				Search:     &testSearchFull,
			},
			want: url.Values{
				"limit":      {"20"},
				"offset":     {"40"},
				"sort":       {"-created_at"},
				"project":    {"backend-service"},
				"author":     {"7"},
				"assignee":   {"3"},
				"statuses":   {"New,In Progress"},
				"priorities": {"Minor,Critical"},
				"search":     {"nil pointer dereference"},
			},
		},
		{
			// nil Limit/Offset omit their parameters so the server-side
			// defaults apply.
			name: "nil limit and offset omit the parameters",
			params: clientgo.ListTasksParams{
				Sort:    &testSortNewest,
				Project: &testProjectSlug,
			},
			want: url.Values{
				"sort":    {"-created_at"},
				"project": {"backend-service"},
			},
		},
		{
			// A pointer to 0 renders limit=0/offset=0 verbatim. The SERVER
			// rejects limit=0 (min 1), so callers must pass >=1 or nil; the
			// CLI always passes a clamped limit >= 1.
			name: "pointer to zero renders limit=0 and offset=0",
			params: clientgo.ListTasksParams{
				PaginationOptions: clientgo.PaginationOptions{Limit: &testLimitZero, Offset: &testOffsetZero},
			},
			want: url.Values{"limit": {"0"}, "offset": {"0"}},
		},
		{
			// ToQuery only nil-checks the embedded pointers and carries no
			// validator, so a negative value renders verbatim. The server
			// rejects limit < 1 and offset < 0; callers must clamp (the CLI
			// does).
			name: "negative pointers render verbatim",
			params: clientgo.ListTasksParams{
				PaginationOptions: clientgo.PaginationOptions{
					Limit:  &testLimitNegative,
					Offset: &testOffsetNegative,
				},
			},
			want: url.Values{"limit": {"-1"}, "offset": {"-5"}},
		},
		{
			name:   "nil assignee omits the parameter",
			params: clientgo.ListTasksParams{Sort: &testSortNewest},
			want:   url.Values{"sort": {"-created_at"}},
		},
		{
			name:   "assignee pointer to zero renders assignee=0",
			params: clientgo.ListTasksParams{Assignee: &testAssigneeUnassigned},
			want:   url.Values{"assignee": {"0"}},
		},
		{
			// Nil Sort/Project/Author omit their parameters while the set
			// Search pointer renders its value.
			name:   "nil sort, project and author omit the parameters",
			params: clientgo.ListTasksParams{Search: &testSearchLogin},
			want:   url.Values{"search": {"login"}},
		},
		{
			// A pointer to an empty string renders search=; the server
			// treats an empty search as no filter.
			name:   "search pointer to empty renders search=",
			params: clientgo.ListTasksParams{Search: &testSearchEmpty},
			want:   url.Values{"search": {""}},
		},
		{
			// A pointer to an empty string renders the parameter with an
			// empty value (sort= / project=); the server treats empty as
			// its default.
			name: "pointer to empty string renders empty values",
			params: clientgo.ListTasksParams{
				Sort:    &testSortEmpty,
				Project: &testProjectEmpty,
			},
			want: url.Values{"sort": {""}, "project": {""}},
		},
		{
			// Author: nil omits; a pointer to 0 renders author=0 even
			// though the server rejects it (min=1) - explicit invalid
			// values fail loudly rather than being silently omitted.
			name:   "author pointer to zero renders author=0",
			params: clientgo.ListTasksParams{Author: &testAuthorZero},
			want:   url.Values{"author": {"0"}},
		},
		{
			name:   "author pointer to positive renders the user id",
			params: clientgo.ListTasksParams{Author: &testAuthorPositive},
			want:   url.Values{"author": {"7"}},
		},
		{
			name:   "empty statuses and priorities slices omit the parameters",
			params: clientgo.ListTasksParams{Statuses: []string{}, Priorities: []string(nil)},
			want:   url.Values{},
		},
		{
			name:   "single status and priority render bare",
			params: clientgo.ListTasksParams{Statuses: []string{"New"}, Priorities: []string{"Critical"}},
			want: url.Values{
				"statuses":   {"New"},
				"priorities": {"Critical"},
			},
		},
		{
			name: "statuses and priorities join with commas",
			params: clientgo.ListTasksParams{
				Statuses:   []string{"New", "In Progress"},
				Priorities: []string{"Minor", "Critical"},
			},
			want: url.Values{
				"statuses":   {"New,In Progress"},
				"priorities": {"Minor,Critical"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.params.ToQuery()
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ToQuery() = %v, want %v", got, tt.want)
			}
		})
	}
}

// TestListTasksParamsToQueryFilterWireIdentity proves the slice join renders
// the exact CSV value string the deleted service-level joinCSV produced
// (strings.Join(values, ",")) and that the wire bytes produced by the
// client's query.Encode() path (client.go Do) are unchanged by the refactor.
func TestListTasksParamsToQueryFilterWireIdentity(t *testing.T) {
	t.Parallel()

	query := clientgo.ListTasksParams{
		Statuses:   []string{"New", "In Progress"},
		Priorities: []string{"Minor", "Critical"},
	}.ToQuery()

	// joinCSV was strings.Join(values, ",") with no spaces: the value string
	// set on url.Values must be byte-identical to that output.
	if got, want := query.Get("statuses"), "New,In Progress"; got != want {
		t.Errorf("statuses value = %q, want %q (joinCSV output)", got, want)
	}
	if got, want := query.Get("priorities"), "Minor,Critical"; got != want {
		t.Errorf("priorities value = %q, want %q (joinCSV output)", got, want)
	}

	// The request URL is built with url.Values.Encode() (client.go), which
	// QueryEscapes ',' to %2C and ' ' to '+'. The encoder runs on the same
	// value string before and after the refactor, so these bytes are
	// identical to the pre-refactor wire output.
	const wantEncoded = "priorities=Minor%2CCritical&statuses=New%2CIn+Progress"
	if got := query.Encode(); got != wantEncoded {
		t.Errorf("Encode() = %q, want %q", got, wantEncoded)
	}
}

// TestListTasksParamsFullyPopulatedWireIdentity proves the exact query string
// of a fully-populated ListTasksParams is byte-identical to the pre-refactor
// output: the expected string was captured from ToQuery().Encode() before
// Sort/Project/Author became pointers and is the wire truth for this refactor.
func TestListTasksParamsFullyPopulatedWireIdentity(t *testing.T) {
	t.Parallel()

	query := clientgo.ListTasksParams{
		PaginationOptions: clientgo.PaginationOptions{Limit: &testLimitPage, Offset: &testOffsetPage},
		Sort:              &testSortNewest,
		Project:           &testProjectSlug,
		Author:            &testAuthorPositive,
		Assignee:          &testAssigneeTarget,
		Statuses:          []string{"New", "In Progress"},
		Priorities:        []string{"Minor", "Critical"},
		Search:            &testSearchFull,
	}.ToQuery()

	const wantEncoded = "assignee=3&author=7&limit=20&offset=40" +
		"&priorities=Minor%2CCritical&project=backend-service" +
		"&search=nil+pointer+dereference&sort=-created_at" +
		"&statuses=New%2CIn+Progress"
	if got := query.Encode(); got != wantEncoded {
		t.Errorf("Encode() = %q, want %q", got, wantEncoded)
	}
}

// TestListProjectsParamsToQuery checks the render rules of
// ListProjectsParams.ToQuery: the zero value omits every parameter and each
// field renders only when its pointer is set.
func TestListProjectsParamsToQuery(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		params clientgo.ListProjectsParams
		want   url.Values
	}{
		{
			name:   "zero value omits everything",
			params: clientgo.ListProjectsParams{},
			want:   url.Values{},
		},
		{
			name: "limit only",
			params: clientgo.ListProjectsParams{
				PaginationOptions: clientgo.PaginationOptions{Limit: &testLimitPage},
			},
			want: url.Values{"limit": {"20"}},
		},
		{
			name: "offset only",
			params: clientgo.ListProjectsParams{
				PaginationOptions: clientgo.PaginationOptions{Offset: &testOffsetPage},
			},
			want: url.Values{"offset": {"40"}},
		},
		{
			// A pointer to 0 renders limit=0/offset=0 verbatim. The SERVER
			// rejects limit=0 (min 1), so callers must pass >=1 or nil; the
			// CLI always passes a clamped limit >= 1.
			name: "pointer to zero renders limit=0 and offset=0",
			params: clientgo.ListProjectsParams{
				PaginationOptions: clientgo.PaginationOptions{Limit: &testLimitZero, Offset: &testOffsetZero},
			},
			want: url.Values{"limit": {"0"}, "offset": {"0"}},
		},
		{
			// Also the nil Limit/Offset case: both pointers stay nil, so the
			// server-side pagination defaults apply.
			name:   "search only",
			params: clientgo.ListProjectsParams{Search: &testSearchProjects},
			want:   url.Values{"search": {"demo"}},
		},
		{
			name: "nil search omits the parameter",
			params: clientgo.ListProjectsParams{
				PaginationOptions: clientgo.PaginationOptions{Limit: &testLimitPage},
			},
			want: url.Values{"limit": {"20"}},
		},
		{
			// A pointer to an empty string renders search=; the server
			// treats empty as its default.
			name:   "search pointer to empty renders search=",
			params: clientgo.ListProjectsParams{Search: &testSearchEmpty},
			want:   url.Values{"search": {""}},
		},
		{
			name: "all fields set pass through verbatim",
			params: clientgo.ListProjectsParams{
				PaginationOptions: clientgo.PaginationOptions{
					Limit:  &testLimitPage,
					Offset: &testOffsetPage,
				},
				Search: &testSearchProjects,
			},
			want: url.Values{
				"limit":  {"20"},
				"offset": {"40"},
				"search": {"demo"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got := tt.params.ToQuery()
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("ToQuery() = %v, want %v", got, tt.want)
			}
		})
	}
}
