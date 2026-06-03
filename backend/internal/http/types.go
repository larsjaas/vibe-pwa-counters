package http

import "time"

// AuthProvider represents a configured OAuth provider.
type AuthProvider struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// UserSession contains authentication and identity information for a request.
type UserSession struct {
	UserID int
	Email  string
	Name   string
}

// sessionUser represents the session data stored in Redis (minimal decode).
type sessionUser struct {
	UserID int `json:"user_id"`
}

// --- Response DTOs ---

// counterResponse is the JSON response for a single counter in list endpoints.
type counterResponse struct {
	ID              int         `json:"id"`
	UserEmail       string      `json:"user_email"`
	Name            string      `json:"name"`
	CreateTime      time.Time   `json:"createtime"`
	ArchiveTime     interface{} `json:"archivetime"`
	DeleteTime      interface{} `json:"deletetime"`
	Step            int         `json:"step"`
	Type            string      `json:"type"`
	Frequency       *int64      `json:"frequency"`
	AlertWindow     *int64      `json:"alert_window"`
	InitialValue    int         `json:"initial_value"`
	Overdue         interface{} `json:"overdue"`
	LastPerformedAt interface{} `json:"last_performed_at"`
	PriorityScore   float64     `json:"priority_score"`
	RepeatStatus    string      `json:"repeat_status"`
}

// countResponse is the JSON response for a single count record in list endpoints.
type countResponse struct {
	ID         int       `json:"id"`
	CounterID  int       `json:"counter"`
	UserEmail  string    `json:"user_email"`
	Delta      int       `json:"delta"`
	Operation  string    `json:"operation"`
	When       time.Time `json:"when"`
	DeleteTime interface{} `json:"deletetime"`
}

// tagResponse is the JSON response for a single tag in list endpoints.
type tagResponse struct {
	ID         int       `json:"id"`
	UserEmail  string    `json:"user_email"`
	Name       string    `json:"name"`
	CreateTime time.Time `json:"createtime"`
	DeleteTime interface{} `json:"deletetime"`
}

// --- OAuth provider user DTOs ---

// metaUser is the user info fetched from the Facebook Graph API.
type metaUser struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// githubUser is the user info fetched from the GitHub API.
type githubUser struct {
	Login string `json:"login"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// gitlabUser is the user info fetched from the GitLab API.
type gitlabUser struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Email string `json:"email"`
}

// linkedinUser is the user info fetched from the LinkedIn API.
type linkedinUser struct {
	Name  string `json:"name"`
	Email string `json:"email"`
	Sub   string `json:"sub"`
}

// --- Request body DTOs ---

// SignupTokenRequest is used for account signup confirmation and notification email verification.
type SignupTokenRequest struct {
	Token string `json:"token"`
}

// EmailRequest is used for endpoints that accept a single email address.
type EmailRequest struct {
	Email string `json:"email"`
}

// CreateCounterRequest is the request body for creating a counter.
type CreateCounterRequest struct {
	Name        string  `json:"name"`
	Initial     int     `json:"initial"`
	Step        int     `json:"step"`
	Type        string  `json:"type"`
	Frequency   *int64  `json:"frequency"`
	AlertWindow *int64  `json:"alert_window"`
}

// UpdateCounterRequest is the request body for updating a counter.
type UpdateCounterRequest struct {
	ID           int    `json:"id"`
	Name         string `json:"name"`
	Step         int    `json:"step"`
	InitialValue int    `json:"initial_value"`
	Type         string `json:"type"`
	Frequency    *int64 `json:"frequency"`
	AlertWindow  *int64 `json:"alert_window"`
	Overdue      *int64 `json:"overdue"`
}

// ArchiveCounterRequest is the request body for archiving a counter.
type ArchiveCounterRequest struct {
	ArchiveTime *string `json:"archivetime"`
}

// CreateCountRequest is the request body for recording a count delta.
type CreateCountRequest struct {
	Counter   int    `json:"counter"`
	Delta     int    `json:"delta"`
	Operation string `json:"operation"`
}

// UpdateCountTimestampRequest is the request body for updating a count timestamp.
type UpdateCountTimestampRequest struct {
	When string `json:"when"`
}

// CreateTagRequest is the request body for creating or updating a tag.
type CreateTagRequest struct {
	Name string `json:"name"`
}

// TagSettingRequest is the request body for setting a tag-level setting.
type TagSettingRequest struct {
	Setting string `json:"setting"`
	Value   string `json:"value"`
}

// UserSettingRequest is the request body for setting a user-level setting.
type UserSettingRequest struct {
	Setting string `json:"setting"`
	Value   string `json:"value"`
}

// CreateInviteRequest is the request body for inviting a user to a tag.
type CreateInviteRequest struct {
	Email       string `json:"email"`
	AccessLevel int    `json:"access_level"`
}
