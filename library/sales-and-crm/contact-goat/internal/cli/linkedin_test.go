// Copyright 2026 matt-van-horn. Licensed under Apache-2.0. See LICENSE.

package cli

import (
	"bytes"
	"encoding/json"
	"io"
	"reflect"
	"testing"
)

func TestNormalizePersonInput(t *testing.T) {
	cases := []struct {
		in, want string
	}{
		{"williamhgates", "williamhgates"},
		{"https://www.linkedin.com/in/williamhgates", "williamhgates"},
		{"https://www.linkedin.com/in/williamhgates/", "williamhgates"},
		{"http://linkedin.com/in/alonsovelasco", "alonsovelasco"},
		{"http://linkedin.com/in/alonsovelasco/", "alonsovelasco"},
		{"/in/alonsovelasco/", "alonsovelasco"},
		{"  jenniferbonuso  ", "jenniferbonuso"},
	}
	for _, tc := range cases {
		if got := normalizePersonInput(tc.in); got != tc.want {
			t.Errorf("normalizePersonInput(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNormalizeSections(t *testing.T) {
	cases := []struct {
		in   []string
		want string
	}{
		{nil, ""},
		{[]string{}, ""},
		{[]string{"experience"}, "experience"},
		{[]string{"experience", "education"}, "experience,education"},
	}
	for _, tc := range cases {
		if got := normalizeSections(tc.in); got != tc.want {
			t.Errorf("normalizeSections(%v) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestLinkedInDryRunConversationUsesThreadID(t *testing.T) {
	payload := linkedInDryRunPayload(t, "conversation", "2-NzBjZjM4NDktNjRkMy00")

	if got := payload["thread_id"]; got != "2-NzBjZjM4NDktNjRkMy00" {
		t.Fatalf("thread_id = %v, want positional conversation as thread_id", got)
	}
	if _, ok := payload["user_or_thread_id"]; ok {
		t.Fatalf("payload must not include stale user_or_thread_id: %v", payload)
	}
}

func TestLinkedInDryRunCompanyPostsUsesCompanyNameOnly(t *testing.T) {
	payload := linkedInDryRunPayload(t, "company-posts", "anthropic", "--limit", "3")

	if got := payload["company_name"]; got != "anthropic" {
		t.Fatalf("company_name = %v, want anthropic", got)
	}
	for _, stale := range []string{"company_slug", "limit"} {
		if _, ok := payload[stale]; ok {
			t.Fatalf("payload must not include stale %s: %v", stale, payload)
		}
	}
}

func TestLinkedInDryRunCurrentSchemaCommands(t *testing.T) {
	cases := []struct {
		name string
		args []string
		want map[string]any
	}{
		{
			name: "search-people",
			args: []string{"search-people", "steel", "--location", "Chicago", "--network", "F", "--current-company", "1115", "--limit", "2"},
			want: map[string]any{"keywords": "steel", "location": "Chicago", "current_company": "1115", "network": []any{"F"}},
		},
		{
			name: "search-jobs",
			args: []string{"search-jobs", "metallurgy", "--location", "Remote", "--max-pages", "2", "--date-posted", "past_week", "--job-type", "full_time", "--experience-level", "executive", "--work-type", "hybrid", "--easy-apply", "--sort-by", "date"},
			want: map[string]any{"keywords": "metallurgy", "location": "Remote", "max_pages": float64(2), "date_posted": "past_week", "job_type": "full_time", "experience_level": "executive", "work_type": "hybrid", "easy_apply": true, "sort_by": "date"},
		},
		{
			name: "get-person",
			args: []string{"get-person", "https://www.linkedin.com/in/williamhgates/", "--sections", "experience,education", "--max-scrolls", "3"},
			want: map[string]any{"linkedin_username": "williamhgates", "sections": "experience,education", "max_scrolls": float64(3)},
		},
		{
			name: "get-my-profile",
			args: []string{"get-my-profile", "--sections", "experience", "--max-scrolls", "2"},
			want: map[string]any{"sections": "experience", "max_scrolls": float64(2)},
		},
		{
			name: "get-company",
			args: []string{"get-company", "arcelormittal", "--sections", "posts,jobs"},
			want: map[string]any{"company_name": "arcelormittal", "sections": "posts,jobs"},
		},
		{
			name: "search-companies",
			args: []string{"search-companies", "steel"},
			want: map[string]any{"keywords": "steel"},
		},
		{
			name: "inbox",
			args: []string{"inbox", "--limit", "4"},
			want: map[string]any{"limit": float64(4)},
		},
		{
			name: "search-conversations",
			args: []string{"search-conversations", "series A", "--limit", "7"},
			want: map[string]any{"keywords": "series A", "limit": float64(7)},
		},
		{
			name: "sidebar-profiles",
			args: []string{"sidebar-profiles", "https://www.linkedin.com/in/williamhgates/"},
			want: map[string]any{"linkedin_username": "williamhgates"},
		},
		{
			name: "connect",
			args: []string{"connect", "williamhgates", "--note", "Met at NASCC"},
			want: map[string]any{"linkedin_username": "williamhgates", "note": "Met at NASCC"},
		},
		{
			name: "send-message",
			args: []string{"send-message", "williamhgates", "hello", "--profile-urn", "ACoAAB"},
			want: map[string]any{
				"linkedin_username": "williamhgates",
				"message":           "hello",
				"profile_urn":       "ACoAAB",
				"confirm_send":      false,
			},
		},
		{
			name: "company-employees",
			args: []string{"company-employees", "anthropic", "--keywords", "sales"},
			want: map[string]any{"company_name": "anthropic", "keywords": "sales"},
		},
		{
			name: "job-details",
			args: []string{"job-details", "4252026496"},
			want: map[string]any{"job_id": "4252026496"},
		},
		{
			name: "get-feed",
			args: []string{"get-feed", "--num-posts", "5"},
			want: map[string]any{"num_posts": float64(5)},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			payload := linkedInDryRunPayload(t, tc.args...)
			for key, want := range tc.want {
				if got := payload[key]; !reflect.DeepEqual(got, want) {
					t.Fatalf("%s = %v, want %v in payload %v", key, got, want, payload)
				}
			}
		})
	}
}

func linkedInDryRunPayload(t *testing.T, args ...string) map[string]any {
	t.Helper()

	flags := &rootFlags{dryRun: true}
	cmd := newLinkedInCmd(flags)
	var out bytes.Buffer
	cmd.SetOut(&out)
	cmd.SetErr(io.Discard)
	cmd.SetArgs(args)

	if err := cmd.Execute(); err != nil {
		t.Fatalf("linkedin %v failed: %v", args, err)
	}

	var payload map[string]any
	if err := json.Unmarshal(out.Bytes(), &payload); err != nil {
		t.Fatalf("unmarshal dry-run payload: %v\nraw=%s", err, out.String())
	}
	return payload
}
