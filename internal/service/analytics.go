package service

import (
	"context"
	"sort"
	"strings"
	"time"

	"github.com/alan22333/inkdesk/internal/git"
	"github.com/alan22333/inkdesk/internal/post"
)

// MonthStat is one month of published posts and words.
type MonthStat struct {
	Month string `json:"month"` // YYYY-MM
	Posts int    `json:"posts"`
	Words int    `json:"words"`
}

// DayStat is the activity count for one local calendar day.
type DayStat struct {
	Date  string `json:"date"` // YYYY-MM-DD
	Count int    `json:"count"`
}

// NameCount is a tag/category name with its post count.
type NameCount struct {
	Name  string `json:"name"`
	Count int    `json:"count"`
}

// Analytics summarizes the site's writing history for the insights page.
type Analytics struct {
	TotalPosts      int         `json:"totalPosts"`
	TotalDrafts     int         `json:"totalDrafts"`
	TotalPages      int         `json:"totalPages"`
	TotalWords      int         `json:"totalWords"`
	TotalTags       int         `json:"totalTags"`
	TotalCategories int         `json:"totalCategories"`
	ActiveDays      int         `json:"activeDays"`
	CurrentStreak   int         `json:"currentStreak"`
	LongestStreak   int         `json:"longestStreak"`
	Monthly         []MonthStat `json:"monthly"`
	Activity        []DayStat   `json:"activity"`
	TopTags         []NameCount `json:"topTags"`
	TopCategories   []NameCount `json:"topCategories"`
}

func parsePostDay(s string) (time.Time, bool) {
	n := post.NormalizeDate(s)
	for _, l := range []string{"2006-01-02 15:04:05", "2006-01-02"} {
		if t, err := time.ParseInLocation(l, n, time.Local); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

// Analytics aggregates post metadata and git activity for the writing
// insights page.
func (s *PostService) Analytics() (Analytics, error) {
	site, err := s.core.open()
	if err != nil {
		return Analytics{}, err
	}
	list, err := s.List()
	if err != nil {
		return Analytics{}, err
	}
	out := Analytics{Monthly: []MonthStat{}, Activity: []DayStat{}, TopTags: []NameCount{}, TopCategories: []NameCount{}}
	now := time.Now()
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, time.Local)
	monthKeys := make([]string, 12)
	monthIndex := map[string]int{}
	for i := 0; i < 12; i++ {
		t := monthStart.AddDate(0, i-11, 0)
		monthKeys[i] = t.Format("2006-01")
		monthIndex[monthKeys[i]] = i
		out.Monthly = append(out.Monthly, MonthStat{Month: monthKeys[i]})
	}
	tagCounts := map[string]int{}
	catCounts := map[string]int{}
	activity := map[string]int{}

	for _, sum := range list {
		if sum.Broken != "" {
			continue
		}
		if sum.Page {
			out.TotalPages++
		} else if sum.Draft {
			out.TotalDrafts++
		} else {
			out.TotalPosts++
		}
		if !sum.Page {
			out.TotalWords += sum.Words
			for _, tag := range sum.Tags {
				if tag != "" {
					tagCounts[tag]++
				}
			}
			parts := sum.Categories
			for i := 1; i <= len(parts); i++ {
				if key := strings.Join(parts[:i], " / "); key != "" {
					catCounts[key]++
				}
			}
			if !sum.Draft {
				if t, ok := parsePostDay(sum.Date); ok {
					if idx, found := monthIndex[t.Format("2006-01")]; found {
						out.Monthly[idx].Posts++
						out.Monthly[idx].Words += sum.Words
					}
				}
			}
		}
	}
	out.TotalTags = len(tagCounts)
	out.TotalCategories = len(catCounts)

	// Activity: git commits per day when the site is a repo, otherwise post
	// modification dates.
	since := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local).AddDate(0, 0, -364)
	usedGit := false
	if r, gerr := git.Open(site.root); gerr == nil {
		if counts, cerr := r.CommitActivity(context.Background(), since); cerr == nil && len(counts) > 0 {
			usedGit = true
			for day, n := range counts {
				activity[day] += n
			}
		}
	}
	if !usedGit {
		for _, sum := range list {
			if sum.ModTime == 0 || sum.Broken != "" {
				continue
			}
			t := time.UnixMilli(sum.ModTime)
			if t.Before(since) {
				continue
			}
			activity[t.Format("2006-01-02")]++
		}
	}

	days := make([]string, 0, len(activity))
	for day, n := range activity {
		if n > 0 {
			days = append(days, day)
			out.Activity = append(out.Activity, DayStat{Date: day, Count: n})
		}
	}
	sort.Slice(out.Activity, func(i, j int) bool { return out.Activity[i].Date < out.Activity[j].Date })
	sort.Strings(days)
	out.ActiveDays = len(days)

	// Streaks (consecutive local days with activity).
	longest, run := 0, 0
	var prev time.Time
	for i, day := range days {
		t, perr := time.ParseInLocation("2006-01-02", day, time.Local)
		if perr != nil {
			continue
		}
		if i > 0 && t.Sub(prev) == 24*time.Hour {
			run++
		} else {
			run = 1
		}
		if run > longest {
			longest = run
		}
		prev = t
	}
	out.LongestStreak = longest
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.Local)
	cursor := today
	if activity[cursor.Format("2006-01-02")] == 0 {
		cursor = cursor.AddDate(0, 0, -1)
	}
	for activity[cursor.Format("2006-01-02")] > 0 {
		out.CurrentStreak++
		cursor = cursor.AddDate(0, 0, -1)
	}

	out.TopTags = topCounts(tagCounts, 8)
	out.TopCategories = topCounts(catCounts, 8)
	return out, nil
}

func topCounts(m map[string]int, limit int) []NameCount {
	out := make([]NameCount, 0, len(m))
	for name, n := range m {
		out = append(out, NameCount{Name: name, Count: n})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Count != out[j].Count {
			return out[i].Count > out[j].Count
		}
		return out[i].Name < out[j].Name
	})
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}
