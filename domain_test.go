package clientgo_test

import (
	"slices"
	"testing"

	clientgo "github.com/bit-issues/client-go"
)

func TestStatusValues(t *testing.T) {
	t.Parallel()

	want := []clientgo.Status{
		clientgo.StatusNew,
		clientgo.StatusOpen,
		clientgo.StatusInProgress,
		clientgo.StatusResolved,
		clientgo.StatusClosed,
		clientgo.StatusReopened,
		clientgo.StatusInvalid,
		clientgo.StatusDuplicate,
		clientgo.StatusWontfix,
		clientgo.StatusOnHold,
	}
	got := clientgo.AllStatuses()
	if !slices.Equal(got, want) {
		t.Fatalf("AllStatuses() = %v, want %v", got, want)
	}

	for _, value := range want {
		if !value.IsValid() {
			t.Errorf("%q.IsValid() = false, want true", value)
		}
	}
	for _, value := range []clientgo.Status{"", "Nope"} {
		if value.IsValid() {
			t.Errorf("%q.IsValid() = true, want false", value)
		}
	}

	got[0] = ""
	if !slices.Equal(clientgo.AllStatuses(), want) {
		t.Error("AllStatuses() shares its backing slice between calls")
	}
}

func TestPriorityValues(t *testing.T) {
	t.Parallel()

	want := []clientgo.Priority{
		clientgo.PriorityTrivial,
		clientgo.PriorityMinor,
		clientgo.PriorityMajor,
		clientgo.PriorityCritical,
		clientgo.PriorityBlocker,
	}
	got := clientgo.AllPriorities()
	if !slices.Equal(got, want) {
		t.Fatalf("AllPriorities() = %v, want %v", got, want)
	}

	for _, value := range want {
		if !value.IsValid() {
			t.Errorf("%q.IsValid() = false, want true", value)
		}
	}
	for _, value := range []clientgo.Priority{"", "Nope"} {
		if value.IsValid() {
			t.Errorf("%q.IsValid() = true, want false", value)
		}
	}

	got[0] = ""
	if !slices.Equal(clientgo.AllPriorities(), want) {
		t.Error("AllPriorities() shares its backing slice between calls")
	}
}

func TestSortValues(t *testing.T) {
	t.Parallel()

	want := []clientgo.Sort{
		clientgo.SortCreatedAtAsc,
		clientgo.SortCreatedAtDesc,
		clientgo.SortPriorityAsc,
		clientgo.SortPriorityDesc,
		clientgo.SortDueDateAsc,
		clientgo.SortDueDateDesc,
		clientgo.SortStatusAsc,
		clientgo.SortStatusDesc,
	}
	got := clientgo.AllSorts()
	if !slices.Equal(got, want) {
		t.Fatalf("AllSorts() = %v, want %v", got, want)
	}

	for _, value := range want {
		if !value.IsValid() {
			t.Errorf("%q.IsValid() = false, want true", value)
		}
	}
	for _, value := range []clientgo.Sort{"", "nope"} {
		if value.IsValid() {
			t.Errorf("%q.IsValid() = true, want false", value)
		}
	}

	if clientgo.DefaultSort != clientgo.SortCreatedAtDesc || !clientgo.DefaultSort.IsValid() {
		t.Errorf("DefaultSort = %q, want valid %q", clientgo.DefaultSort, clientgo.SortCreatedAtDesc)
	}

	got[0] = ""
	if !slices.Equal(clientgo.AllSorts(), want) {
		t.Error("AllSorts() shares its backing slice between calls")
	}
}
