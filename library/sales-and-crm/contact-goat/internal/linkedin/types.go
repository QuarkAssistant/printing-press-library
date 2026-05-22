// Copyright 2026 matt-van-horn. Licensed under Apache-2.0. See LICENSE.

// Package linkedin wraps the stickerdaniel/linkedin-mcp-server Python MCP
// subprocess (installable via `uvx linkedin-scraper-mcp@latest`). It speaks
// the MCP 2024-11-05 JSON-RPC protocol over stdin/stdout.
//
// Tool argument shapes are modeled as typed Go structs for the common case but
// ultimately cross the wire as map[string]any, and tool results are returned
// as json.RawMessage so the caller can pass them through unchanged. This keeps
// the client forward-compatible when the upstream server adds fields.
package linkedin

import "encoding/json"

// ProtocolVersion is the MCP revision this client speaks.
const ProtocolVersion = "2024-11-05"

// JSONRPCRequest is a single JSON-RPC 2.0 request frame.
type JSONRPCRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      any    `json:"id,omitempty"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

// JSONRPCResponse is a single JSON-RPC 2.0 response frame.
type JSONRPCResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      any             `json:"id,omitempty"`
	Result  json.RawMessage `json:"result,omitempty"`
	Error   *JSONRPCError   `json:"error,omitempty"`
}

// JSONRPCError is the error body of a JSON-RPC response.
type JSONRPCError struct {
	Code    int             `json:"code"`
	Message string          `json:"message"`
	Data    json.RawMessage `json:"data,omitempty"`
}

// Implementation identifies the client or server party in an initialize
// exchange.
type Implementation struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

// ClientCapabilities is sent in the initialize request. We send an empty
// object because we don't register roots or sampling.
type ClientCapabilities struct {
	Experimental map[string]any `json:"experimental,omitempty"`
	Roots        *RootsCap      `json:"roots,omitempty"`
	Sampling     *struct{}      `json:"sampling,omitempty"`
}

// RootsCap describes roots support.
type RootsCap struct {
	ListChanged bool `json:"listChanged,omitempty"`
}

// ServerCapabilities is returned by the server in the initialize response.
type ServerCapabilities struct {
	Experimental map[string]any `json:"experimental,omitempty"`
	Logging      map[string]any `json:"logging,omitempty"`
	Prompts      *struct {
		ListChanged bool `json:"listChanged,omitempty"`
	} `json:"prompts,omitempty"`
	Resources *struct {
		Subscribe   bool `json:"subscribe,omitempty"`
		ListChanged bool `json:"listChanged,omitempty"`
	} `json:"resources,omitempty"`
	Tools *struct {
		ListChanged bool `json:"listChanged,omitempty"`
	} `json:"tools,omitempty"`
}

// InitializeRequest matches `initialize` params.
type InitializeRequest struct {
	ProtocolVersion string             `json:"protocolVersion"`
	Capabilities    ClientCapabilities `json:"capabilities"`
	ClientInfo      Implementation     `json:"clientInfo"`
}

// InitializeResult is the server's reply.
type InitializeResult struct {
	ProtocolVersion string             `json:"protocolVersion"`
	Capabilities    ServerCapabilities `json:"capabilities"`
	ServerInfo      Implementation     `json:"serverInfo"`
	Instructions    string             `json:"instructions,omitempty"`
}

// Tool describes a single tool returned by `tools/list`.
type Tool struct {
	Name        string          `json:"name"`
	Description string          `json:"description,omitempty"`
	InputSchema json.RawMessage `json:"inputSchema,omitempty"`
}

// ListToolsResult is returned by `tools/list`.
type ListToolsResult struct {
	Tools      []Tool `json:"tools"`
	NextCursor string `json:"nextCursor,omitempty"`
}

// CallToolRequest is `tools/call` params.
type CallToolRequest struct {
	Name      string         `json:"name"`
	Arguments map[string]any `json:"arguments,omitempty"`
}

// ContentBlock is one entry in CallToolResult.Content. MCP defines several
// types (text, image, resource); we only read text blocks.
type ContentBlock struct {
	Type     string          `json:"type"`
	Text     string          `json:"text,omitempty"`
	Data     string          `json:"data,omitempty"`
	MIMEType string          `json:"mimeType,omitempty"`
	Resource json.RawMessage `json:"resource,omitempty"`
}

// CallToolResult is returned by `tools/call`.
type CallToolResult struct {
	Content []ContentBlock `json:"content"`
	IsError bool           `json:"isError,omitempty"`
}

// ---------------------------------------------------------------------------
// LinkedIn tool argument shapes.
//
// These are convenience structs that marshal to the `arguments` map the MCP
// server expects. The CLI layer builds map[string]any directly from cobra
// flags; these are primarily for documentation and for any caller that wants
// type safety.
// ---------------------------------------------------------------------------

// PATCH: Align typed LinkedIn argument shapes with linkedin-scraper-mcp v4.13.1.
// SearchPeopleArgs corresponds to the `search_people` tool.
type SearchPeopleArgs struct {
	Keywords       string   `json:"keywords"`
	Location       string   `json:"location,omitempty"`
	Network        []string `json:"network,omitempty"`
	CurrentCompany string   `json:"current_company,omitempty"`
}

// SearchJobsArgs corresponds to the `search_jobs` tool.
type SearchJobsArgs struct {
	Keywords        string `json:"keywords"`
	Location        string `json:"location,omitempty"`
	MaxPages        int    `json:"max_pages,omitempty"`
	DatePosted      string `json:"date_posted,omitempty"`
	JobType         string `json:"job_type,omitempty"`
	ExperienceLevel string `json:"experience_level,omitempty"`
	WorkType        string `json:"work_type,omitempty"`
	EasyApply       bool   `json:"easy_apply,omitempty"`
	SortBy          string `json:"sort_by,omitempty"`
}

// GetPersonProfileArgs corresponds to `get_person_profile`.
type GetPersonProfileArgs struct {
	LinkedInUsername string `json:"linkedin_username"`
	Sections         string `json:"sections,omitempty"`
	MaxScrolls       int    `json:"max_scrolls,omitempty"`
}

// ConnectWithPersonArgs corresponds to `connect_with_person`.
type ConnectWithPersonArgs struct {
	LinkedInUsername string `json:"linkedin_username"`
	Note             string `json:"note,omitempty"`
}

// GetSidebarProfilesArgs corresponds to `get_sidebar_profiles`.
type GetSidebarProfilesArgs struct {
	LinkedInUsername string `json:"linkedin_username"`
}

// GetMyProfileArgs corresponds to `get_my_profile`.
type GetMyProfileArgs struct {
	Sections   string `json:"sections,omitempty"`
	MaxScrolls int    `json:"max_scrolls,omitempty"`
}

// GetCompanyProfileArgs corresponds to `get_company_profile`.
type GetCompanyProfileArgs struct {
	CompanyName string `json:"company_name"`
	Sections    string `json:"sections,omitempty"`
}

// GetCompanyPostsArgs corresponds to `get_company_posts`.
type GetCompanyPostsArgs struct {
	CompanyName string `json:"company_name"`
}

// SearchCompaniesArgs corresponds to `search_companies`.
type SearchCompaniesArgs struct {
	Keywords string `json:"keywords"`
}

// GetCompanyEmployeesArgs corresponds to `get_company_employees`.
type GetCompanyEmployeesArgs struct {
	CompanyName string `json:"company_name"`
	Keywords    string `json:"keywords,omitempty"`
}

// GetJobDetailsArgs corresponds to `get_job_details`.
type GetJobDetailsArgs struct {
	JobID string `json:"job_id"`
}

// GetInboxArgs corresponds to `get_inbox`.
type GetInboxArgs struct {
	Limit int `json:"limit,omitempty"`
}

// GetConversationArgs corresponds to `get_conversation`.
type GetConversationArgs struct {
	LinkedInUsername string `json:"linkedin_username,omitempty"`
	ThreadID         string `json:"thread_id,omitempty"`
	Index            int    `json:"index,omitempty"`
}

// SearchConversationsArgs corresponds to `search_conversations`.
type SearchConversationsArgs struct {
	Keywords string `json:"keywords"`
	Limit    int    `json:"limit,omitempty"`
}

// SendMessageArgs corresponds to `send_message`.
type SendMessageArgs struct {
	LinkedInUsername string `json:"linkedin_username"`
	Message          string `json:"message"`
	ConfirmSend      bool   `json:"confirm_send"`
	ProfileURN       string `json:"profile_urn,omitempty"`
}

// GetFeedArgs corresponds to `get_feed`.
type GetFeedArgs struct {
	NumPosts int `json:"num_posts,omitempty"`
}

// PATCH: ToolNames mirrors linkedin-scraper-mcp v4.13.1 exactly; removed
// schema-era names must not be reintroduced.
// ToolNames enumerates the LinkedIn tools wired in the CLI.
var ToolNames = struct {
	GetPersonProfile    string
	SearchPeople        string
	ConnectWithPerson   string
	GetSidebarProfiles  string
	GetMyProfile        string
	GetCompanyProfile   string
	GetCompanyPosts     string
	SearchCompanies     string
	GetCompanyEmployees string
	GetJobDetails       string
	SearchJobs          string
	GetInbox            string
	GetConversation     string
	SearchConversations string
	SendMessage         string
	GetFeed             string
	CloseSession        string
}{
	GetPersonProfile:    "get_person_profile",
	SearchPeople:        "search_people",
	ConnectWithPerson:   "connect_with_person",
	GetSidebarProfiles:  "get_sidebar_profiles",
	GetMyProfile:        "get_my_profile",
	GetCompanyProfile:   "get_company_profile",
	GetCompanyPosts:     "get_company_posts",
	SearchCompanies:     "search_companies",
	GetCompanyEmployees: "get_company_employees",
	GetJobDetails:       "get_job_details",
	SearchJobs:          "search_jobs",
	GetInbox:            "get_inbox",
	GetConversation:     "get_conversation",
	SearchConversations: "search_conversations",
	SendMessage:         "send_message",
	GetFeed:             "get_feed",
	CloseSession:        "close_session",
}
