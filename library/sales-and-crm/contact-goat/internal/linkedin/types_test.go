// Copyright 2026 matt-van-horn. Licensed under Apache-2.0. See LICENSE.

package linkedin

import (
	"reflect"
	"testing"
)

func TestToolNamesMatchLinkedInScraperMCPV4131(t *testing.T) {
	want := map[string]string{
		"GetPersonProfile":    "get_person_profile",
		"SearchPeople":        "search_people",
		"ConnectWithPerson":   "connect_with_person",
		"GetSidebarProfiles":  "get_sidebar_profiles",
		"GetMyProfile":        "get_my_profile",
		"GetCompanyProfile":   "get_company_profile",
		"GetCompanyPosts":     "get_company_posts",
		"SearchCompanies":     "search_companies",
		"GetCompanyEmployees": "get_company_employees",
		"GetJobDetails":       "get_job_details",
		"SearchJobs":          "search_jobs",
		"GetInbox":            "get_inbox",
		"GetConversation":     "get_conversation",
		"SearchConversations": "search_conversations",
		"SendMessage":         "send_message",
		"GetFeed":             "get_feed",
		"CloseSession":        "close_session",
	}

	got := reflect.ValueOf(ToolNames)
	for field, wantName := range want {
		value := got.FieldByName(field)
		if !value.IsValid() {
			t.Errorf("ToolNames missing field %s for tool %q", field, wantName)
			continue
		}
		if gotName := value.String(); gotName != wantName {
			t.Errorf("ToolNames.%s = %q, want %q", field, gotName, wantName)
		}
	}

	stale := map[string]bool{
		"search_messages":           true,
		"get_job":                   true,
		"get_sidebar":               true,
		"send_connection_request":   true,
		"get_profile":               true,
		"get_company_by_slug":       true,
		"get_linkedin_conversation": true,
	}
	for i := 0; i < got.NumField(); i++ {
		if name := got.Field(i).String(); stale[name] {
			t.Errorf("ToolNames contains stale linkedin-scraper-mcp tool name %q", name)
		}
	}
}

func TestArgumentStructJSONTagsMatchLinkedInScraperMCPV4131(t *testing.T) {
	cases := []struct {
		name string
		in   any
		want map[string]string
	}{
		{
			name: "GetPersonProfileArgs",
			in:   GetPersonProfileArgs{},
			want: map[string]string{
				"LinkedInUsername": "linkedin_username",
				"Sections":         "sections,omitempty",
				"MaxScrolls":       "max_scrolls,omitempty",
			},
		},
		{
			name: "SearchPeopleArgs",
			in:   SearchPeopleArgs{},
			want: map[string]string{
				"Keywords":       "keywords",
				"Location":       "location,omitempty",
				"Network":        "network,omitempty",
				"CurrentCompany": "current_company,omitempty",
			},
		},
		{
			name: "ConnectWithPersonArgs",
			in:   ConnectWithPersonArgs{},
			want: map[string]string{
				"LinkedInUsername": "linkedin_username",
				"Note":             "note,omitempty",
			},
		},
		{
			name: "GetConversationArgs",
			in:   GetConversationArgs{},
			want: map[string]string{
				"LinkedInUsername": "linkedin_username,omitempty",
				"ThreadID":         "thread_id,omitempty",
				"Index":            "index,omitempty",
			},
		},
		{
			name: "GetCompanyPostsArgs",
			in:   GetCompanyPostsArgs{},
			want: map[string]string{
				"CompanyName": "company_name",
			},
		},
		{
			name: "SendMessageArgs",
			in:   SendMessageArgs{},
			want: map[string]string{
				"LinkedInUsername": "linkedin_username",
				"Message":          "message",
				"ConfirmSend":      "confirm_send",
				"ProfileURN":       "profile_urn,omitempty",
			},
		},
		{
			name: "SearchJobsArgs",
			in:   SearchJobsArgs{},
			want: map[string]string{
				"Keywords":        "keywords",
				"Location":        "location,omitempty",
				"MaxPages":        "max_pages,omitempty",
				"DatePosted":      "date_posted,omitempty",
				"JobType":         "job_type,omitempty",
				"ExperienceLevel": "experience_level,omitempty",
				"WorkType":        "work_type,omitempty",
				"EasyApply":       "easy_apply,omitempty",
				"SortBy":          "sort_by,omitempty",
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			typ := reflect.TypeOf(tc.in)
			for field, wantTag := range tc.want {
				gotField, ok := typ.FieldByName(field)
				if !ok {
					t.Errorf("%s missing field %s", tc.name, field)
					continue
				}
				if gotTag := gotField.Tag.Get("json"); gotTag != wantTag {
					t.Errorf("%s.%s json tag = %q, want %q", tc.name, field, gotTag, wantTag)
				}
			}
		})
	}
}
