package main

import (
	"slices"
	"sort"
	"time"
)

// Activity kinds recorded by collectors.
const (
	KindCommit         = "commit"
	KindPR             = "pr"
	KindReview         = "review"
	KindComment        = "comment"
	KindBranchCreated  = "branch-created"
	KindBranchActivity = "branch-activity"
	KindSession        = "session"
	KindNote           = "note"
)

// Activity describes when and where a collected entry happened. Manually
// added entries have none.
type Span struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}
type Activity struct {
	Intervals  []Span     `json:"intervals,omitempty"`
	Kind       string     `json:"kind"`
	Collector  string     `json:"collector"`
	OccurredAt time.Time  `json:"occurredAt"`
	EndedAt    *time.Time `json:"endedAt,omitempty"`
	// Repo is "owner/repo" when the repository has a GitHub-style remote and
	// the directory name otherwise.
	Repo      string   `json:"repo,omitempty"`
	Branch    string   `json:"branch,omitempty"`
	Tickets   []string `json:"tickets,omitempty"`
	Device    string   `json:"device,omitempty"`
	URL       string   `json:"url,omitempty"`
	SHA       string   `json:"sha,omitempty"`
	Number    int      `json:"number,omitempty"`
	Action    string   `json:"action,omitempty"`
	Directory string   `json:"directory,omitempty"`
	Changes   *Changes `json:"changes,omitempty"`
	// Count holds how many items an aggregated entry stands for, such as the
	// comments on a pull request or the prompts of a session.
	Count int `json:"count,omitempty"`
}

// Changes summarizes the uncommitted and unpushed work on a branch when it
// was collected.
type Changes struct {
	Files      int `json:"files,omitempty"`
	Insertions int `json:"insertions,omitempty"`
	Deletions  int `json:"deletions,omitempty"`
	Untracked  int `json:"untracked,omitempty"`
	Unpushed   int `json:"unpushed,omitempty"`
}

// Snapshot reports whether the activity describes a state that changes while
// the work goes on, so a later collection replaces it instead of filling it.
func (a *Activity) Snapshot() bool {
	switch a.Kind {
	case KindSession, KindBranchActivity, KindComment:
		return true
	}
	return false
}

type Entry struct {
	Id          string     `json:"id"`
	Project     string     `json:"project"`
	Description string     `json:"description"`
	Tags        []string   `json:"tags"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt,omitempty"`
	DeletedAt   *time.Time `json:"deletedAt,omitempty"`
	// Source identifies the external origin of an entry (e.g. "commit:<sha>"),
	// used to keep repeated syncs idempotent. Empty for manually added entries.
	Source   string    `json:"source,omitempty"`
	Activity *Activity `json:"activity,omitempty"`
}

func mergeEntry(stored, incoming Entry) Entry {
	merged := stored
	if incoming.Activity.Snapshot() {
		merged.Project = incoming.Project
		merged.Description = incoming.Description
		merged.Tags = incoming.Tags
		activity := *incoming.Activity
		merged.Activity = &activity
		return merged
	}
	fill := func(value *string, candidate string) {
		if *value == "" {
			*value = candidate
		}
	}
	fill(&merged.Project, incoming.Project)
	fill(&merged.Description, incoming.Description)
	if stored.Activity == nil {
		activity := *incoming.Activity
		merged.Activity = &activity
		return merged
	}
	activity := *stored.Activity
	in := incoming.Activity
	fill(&activity.Repo, in.Repo)
	fill(&activity.Branch, in.Branch)
	fill(&activity.URL, in.URL)
	fill(&activity.SHA, in.SHA)
	fill(&activity.Action, in.Action)
	fill(&activity.Directory, in.Directory)
	if activity.Number == 0 {
		activity.Number = in.Number
	}
	if activity.EndedAt == nil {
		activity.EndedAt = in.EndedAt
	}
	if activity.Changes == nil {
		activity.Changes = in.Changes
	}
	activity.Tickets = uniqueSorted(append(slices.Clone(activity.Tickets), in.Tickets...))
	merged.Activity = &activity
	return merged
}

func uniqueSorted(values []string) []string {
	if len(values) == 0 {
		return nil
	}
	sorted := slices.Clone(values)
	sort.Strings(sorted)
	return slices.Compact(sorted)
}
