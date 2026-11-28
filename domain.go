package clientgo

import "slices"

// Enumerations: task domain values shared across the wire and the client.

// Priority represents task priority levels, matching BitBucket values.
type Priority string

// Priority constants.
const (
	PriorityTrivial  Priority = "Trivial"
	PriorityMinor    Priority = "Minor"
	PriorityMajor    Priority = "Major"
	PriorityCritical Priority = "Critical"
	PriorityBlocker  Priority = "Blocker"
)

// IsValid checks if the priority value is one of the allowed constants.
func (p Priority) IsValid() bool {
	return slices.Contains(AllPriorities(), p)
}

// AllPriorities returns the valid Priority values in canonical order.
func AllPriorities() []Priority {
	return []Priority{
		PriorityTrivial,
		PriorityMinor,
		PriorityMajor,
		PriorityCritical,
		PriorityBlocker,
	}
}

// Kind represents the type of task, matching BitBucket values.
type Kind string

// Kind constants.
const (
	KindBug         Kind = "Bug"
	KindEnhancement Kind = "Enhancement"
	KindTask        Kind = "Task"
	KindProposal    Kind = "Proposal"
)

// IsValid checks if the kind value is one of the allowed constants.
func (k Kind) IsValid() bool {
	switch k {
	case KindBug, KindEnhancement, KindTask, KindProposal:
		return true
	default:
		return false
	}
}

// Status represents task lifecycle states, matching BitBucket values.
type Status string

// Status constants.
const (
	StatusNew        Status = "New"
	StatusOpen       Status = "Open"
	StatusInProgress Status = "In Progress"
	StatusResolved   Status = "Resolved"
	StatusClosed     Status = "Closed"
	StatusReopened   Status = "Reopened"
	StatusInvalid    Status = "Invalid"
	StatusDuplicate  Status = "Duplicate"
	StatusWontfix    Status = "Wontfix"
	StatusOnHold     Status = "On Hold"
)

// IsValid checks if the status value is one of the allowed constants.
func (s Status) IsValid() bool {
	return slices.Contains(AllStatuses(), s)
}

// AllStatuses returns the valid Status values in canonical order.
func AllStatuses() []Status {
	return []Status{
		StatusNew,
		StatusOpen,
		StatusInProgress,
		StatusResolved,
		StatusClosed,
		StatusReopened,
		StatusInvalid,
		StatusDuplicate,
		StatusWontfix,
		StatusOnHold,
	}
}

// Sort represents task list sort keys, matching the REST query contract.
type Sort string

// Sort constants. A leading '-' means descending order.
const (
	SortCreatedAtAsc  Sort = "created_at"
	SortCreatedAtDesc Sort = "-created_at"
	SortPriorityAsc   Sort = "priority"
	SortPriorityDesc  Sort = "-priority"
	SortDueDateAsc    Sort = "due_date"
	SortDueDateDesc   Sort = "-due_date"
	SortStatusAsc     Sort = "status"
	SortStatusDesc    Sort = "-status"
)

// DefaultSort is the sort applied when the caller omits a sort key.
const DefaultSort = SortCreatedAtDesc

// IsValid checks if the sort value is one of the allowed constants.
func (s Sort) IsValid() bool {
	return slices.Contains(AllSorts(), s)
}

// AllSorts returns the valid Sort values in canonical order.
func AllSorts() []Sort {
	return []Sort{
		SortCreatedAtAsc,
		SortCreatedAtDesc,
		SortPriorityAsc,
		SortPriorityDesc,
		SortDueDateAsc,
		SortDueDateDesc,
		SortStatusAsc,
		SortStatusDesc,
	}
}

// Credential value types exchanged by the auth surface.

// Auth is the per-call credential of the STATELESS read surface: an empty
// Auth sends no bearer header. It exists for callers that already hold an
// access token; code that must never touch tokens should hold a [Session]
// instead and call its reads without credentials.
type Auth struct {
	// AccessToken is sent as the bearer credential when non-empty.
	AccessToken string
}

// Tokens is the credential pair exchanged by Login and Refresh and stored by
// a Session. The library never logs token values or injects them into errors,
// but server error bodies are passed through verbatim in *restkit.APIError
// and can echo a token on an error response; do not log raw errors.
type Tokens struct {
	AccessToken  string
	RefreshToken string
}

// LoginResult is what a successful Login returns: the exchanged token pair
// (to persist outside client-go as the caller sees fit) and the profile.
type LoginResult struct {
	Tokens Tokens
	User   UserResponseDTO
}
