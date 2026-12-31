package repository

import (
	"context"
	"database/sql"
)

// Repository defines the contract for all database interactions.
type Repository interface {
	// Search runs
	SearchRuns(ctx context.Context, filter RunFilter) ([]PipelineRun, error)
	GetRunByID(ctx context.Context, runID string) (*PipelineRun, error)

	// Search events
	SearchEvents(ctx context.Context, filter EventFilter) ([]PipelineEvent, error)
	GetEventsByRun(ctx context.Context, runID string) ([]PipelineEvent, error)

	// Search audit events
	SearchAuditEvents(ctx context.Context, filter AuditFilter) ([]APIEvent, error)

	// Search users
	SearchUsers(ctx context.Context, filter UserFilter) ([]APIUser, error)
	GetUser(ctx context.Context, username string) (*APIUser, error)

	// Search groups
	SearchGroups(ctx context.Context, filter GroupFilter) ([]APIGroup, error)
	GetGroup(ctx context.Context, groupName string) (*APIGroup, error)

	// Search group members
	SearchGroupMembers(ctx context.Context, filter GroupMemberFilter) ([]GroupMember, error)

	// Search pipeline groups
	SearchPipelineGroups(ctx context.Context, filter PipelineGroupFilter) ([]PipelineGroup, error)
	GetPipelineGroup(ctx context.Context, groupName string) (*PipelineGroup, error)

	// Search pipeline group members
	SearchPipelineGroupMembers(ctx context.Context, filter PipelineGroupMemberFilter) ([]PipelineGroupMember, error)

	// Search ACL rules
	SearchACLs(ctx context.Context, filter ACLFilter) ([]ACLRules, error)

	// Search locks
	SearchLocks(ctx context.Context, filter LockFilter) ([]Lock, error)

	// Search templates
	SearchTemplates(ctx context.Context, filter TemplateFilter) ([]Template, error)
	GetTemplate(ctx context.Context, templateID string) (*Template, error)

	// Search token state
	SearchTokenState(ctx context.Context, filter TokenFilter) ([]TokenState, error)

	// Search pipeline content
	SearchPipelineContent(ctx context.Context, filter PipelineContentFilter) ([]PipelineContent, error)
	GetPipelineContent(ctx context.Context, name string) (*PipelineContent, error)

	// Search options content
	SearchOptionsContent(ctx context.Context, filter OptionsContentFilter) ([]OptionsContent, error)
	GetOptionsContent(ctx context.Context, name string) (*OptionsContent, error)

	// Search config content
	SearchConfigContent(ctx context.Context, filter ConfigContentFilter) ([]ConfigContent, error)
	GetConfigContent(ctx context.Context, name string) (*ConfigContent, error)

	// Search user groups
	SearchUserGroups(ctx context.Context, filter UserGroupFilter) ([]UserGroup, error)
	GetUserGroups(ctx context.Context, username string) ([]UserGroup, error)
}

// SQLServerRepo implements the Repository interface using MSSQL.
type SQLServerRepo struct {
	DB     *sql.DB
	Schema string
}

// RunFilter defines search criteria for pipeline runs.
type RunFilter struct {
	Status   string
	UserName string
	DBServer string
	Limit    int
}

// EventFilter defines search criteria for pipeline events.
type EventFilter struct {
	RunID     string
	NodeID    string
	NodeKind  string
	Status    string
	EventType string
	Limit     int
}

// AuditFilter defines search criteria for audit events.
type AuditFilter struct {
	UserName  string
	EventType string
	Resource  string
	Since     string
	Until     string
	Limit     int
}

// UserFilter defines search criteria for users.
type UserFilter struct {
	IsActive   *bool
	Permission string
	GroupName  string
	Limit      int
}

// GroupFilter defines search criteria for groups.
type GroupFilter struct {
	NamePrefix string
	Limit      int
}

// GroupMemberFilter defines search criteria for group members.
type GroupMemberFilter struct {
	GroupName string
	UserName  string
	Limit     int
}

// PipelineGroupFilter defines search criteria for pipeline groups.
type PipelineGroupFilter struct {
	NamePrefix string
	Limit      int
}

// PipelineGroupMemberFilter defines search criteria for pipeline group members.
type PipelineGroupMemberFilter struct {
	GroupName    string
	PipelineName string
	Limit        int
}

// ACLFilter defines search criteria for ACL rules.
type ACLFilter struct {
	PrincipalType string
	PrincipalName string
	ResourceType  string
	ResourceName  string
	Action        string
	Effect        string
	Limit         int
}

// LockFilter defines search criteria for locks.
type LockFilter struct {
	ResourceID string
	OwnerID    string
	Limit      int
}

// TemplateFilter defines search criteria for templates.
type TemplateFilter struct {
	NamePrefix string
	CreatedBy  string
	Active     *bool
	Limit      int
}

// TokenFilter defines search criteria for token state.
type TokenFilter struct {
	Valid        *bool
	ExpiresAfter string
	Limit        int
}

// PipelineContentFilter defines search criteria for pipeline content.
type PipelineContentFilter struct {
	NamePrefix string
	Active     *bool
	Limit      int
}

// OptionsContentFilter defines search criteria for options content.
type OptionsContentFilter struct {
	NamePrefix string
	Active     *bool
	Limit      int
}

// ConfigContentFilter defines search criteria for config content.
type ConfigContentFilter struct {
	NamePrefix string
	Active     *bool
	Limit      int
}

// UserGroupFilter defines search criteria for user groups.
type UserGroupFilter struct {
	GroupName string
	UserName  string
	Limit     int
}

// APIUser represents a user in the flow_api_users table.
type APIUser struct {
	Username     string  `json:"username"`
	Permission  string  `json:"permission"`
	IsActive    bool    `json:"is_active"`
	PasswordHash string  `json:"-"`
	Description *string `json:"description,omitempty"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

// APIGroup represents a group in the flow_api_groups table.
type APIGroup struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// GroupMember represents a user-group membership in flow_api_user_groups.
type GroupMember struct {
	GroupName   string  `json:"group_name"`
	UserName    string  `json:"user_name"`
	AddedAt     string  `json:"added_at"`
	AddsBy      string  `json:"added_by"`
	IsActive    bool    `json:"-"`
	Description *string `json:"description,omitempty"`
	CreatedAt   string  `json:"group_created_at"`
	UpdatedAt   string  `json:"group_updated_at"`
}

// PipelineGroup represents a pipeline group in the flow_pipeline_groups table.
type PipelineGroup struct {
	ID          int    `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	OwnerID     int    `json:"owner_id"`
	NamePattern string `json:"name_pattern,omitempty"`
	CreatedAt   string `json:"created_at"`
	UpdatedAt   string `json:"updated_at"`
}

// PipelineGroupMember represents a pipeline group membership.
type PipelineGroupMember struct {
	GroupName   string  `json:"group_name"`
	PipelineName string  `json:"pipeline_name"`
	AddedAt     string  `json:"added_at"`
	AddsBy      string  `json:"added_by"`
	AccessType  string  `json:"access_type,omitempty"`
	Pattern     string  `json:"pattern,omitempty"`
	OwnerID     int     `json:"owner_id"`
}

// ACLRule represents an access control rule in the flow_pipeline_acl table.
type ACLRules struct {
	ID            int    `json:"id"`
	PrincipalType string `json:"principal_type"`
	PrincipalName string `json:"principal_name"`
	ResourceType  string `json:"resource_type"`
	ResourceName  string `json:"resource_name"`
	Action        string `json:"action"`
	Effect        string `json:"effect"`
	IsAdmin       bool   `json:"is_admin"`
	CreatedBy     string `json:"created_by"`
	CreatedAt     string `json:"created_at"`
	UpdatedAt     string `json:"updated_at"`
}

// Lock represents a distributed lock in the flow_locks table.
type Lock struct {
	ID         int    `json:"id"`
	ResourceID string `json:"resource_id"`
	OwnerID    string `json:"owner_id"`
	AcquiredAt string `json:"acquired_at"`
	ExpiresAt  string `json:"expires_at"`
}

// Template represents a template in the flow_templates table.
type Template struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Content     string   `json:"content"`
	Active      bool     `json:"active"`
	CreatedBy   string   `json:"created_by"`
	CreatedAt   string   `json:"created_at"`
	UpdatedAt   string   `json:"updated_at"`
}

// TokenState represents token validation state.
type TokenState struct {
	JTI         string  `json:"jti"`
	PrincipalID string  `json:"principal_id"`
	IssuedAt    string  `json:"issued_at"`
	ExpiresAt   string  `json:"expires_at"`
	Revoked     string  `json:"revoked"`
}

// PipelineContent represents a pipeline configuration file.
type PipelineContent struct {
	Name        string  `json:"name"`
	Content     string  `json:"content"`
	Active      bool    `json:"active"`
	CreatedBy   string  `json:"created_by"`
	Description *string `json:"description,omitempty"`
	CreatedAt   string  `json:"created_at"`
	UpdatedAt   string  `json:"updated_at"`
}

// OptionsContent represents a pipeline options file (not stored in DB yet).
type OptionsContent struct {
	Line1  string  `json:"line1"`
	Line2  string  `json:"line2"`
	Line3  string  `json:"line3"`
	Line4  string  `json:"line4"`
	After  *string `json:"after,omitempty"`
	Before *string `json:"before,omitempty"`
	Active bool    `json:"active"`
}

// ConfigContent represents a application's hCL config file (not stored in DB yet).
type ConfigContent struct {
	Name    string  `json:"name"`
	Content string  `json:"content"`
	Active  bool    `json:"active"`
	Kind    string  `json:"kind"`
	CreatedBy string `json:"created_by"`
}

// UserGroup represents a user group membership.
type UserGroup struct {
	Group  string  `json:"group"`
	User   string  `json:"user"`
	Source string  `json:"source"` // "api" or "db"
	Active bool   `json:"active"`
}

// APIEvent represents a single audit event from flow_api_events.
type APIEvent struct {
	EventID     string  `json:"event_id"`
	OccurredAt  string  `json:"occurred_at"`
	EventType   string  `json:"event_type"`
	HTTPMethod  string  `json:"http_method"`
	Path        string  `json:"path"`
	ArtifactType string  `json:"artifact_type"`
	ArtifactName string  `json:"artifact_name"`
	RunID       string  `json:"run_id"`
	AuthUser    string  `json:"auth_user"`
	RemoteAddr  string  `json:"remote_addr"`
	StatusCode  int     `json:"status_code"`
	Status      string  `json:"status"`
	DurationMs  int64   `json:"duration_ms"`
	ErrorMsg    *string `json:"error_message,omitempty"`
	DetailsJSON *string `json:"details_json,omitempty"`
}

// PipelineRun represents the high-level summary of a completed Flow execution.
type PipelineRun struct {
	RunID         string  `json:"run_id"`
	File          string  `json:"file_path"`
	Config        string  `json:"config_path"`
	Status        string  `json:"status"`
	DurationMs    int64   `json:"duration_ms"`
	TaskCount     int     `json:"task_count"`
	StartTime     string  `json:"started_at"`
	EndTime       string  `json:"finished_at"`
	UserID        string  `json:"user_name"`
	DBServer      string  `json:"db_server"`
	Spid          int64   `json:"spid"`
	ApplicationName string `json:"application_name"`
	HostName      string  `json:"hostname"`
	OptionsPath   string  `json:"options_path"`
	ErrorClass    string  `json:"error_class"`
	ErrorMessage  string  `json:"error_message"`
}

// PipelineEvent represents a single, discrete step/node completion during runtime.
type PipelineEvent struct {
	RunID         string  `json:"run_id"`
	SequenceNum   int64   `json:"sequence_num"`
	EventType     string  `json:"event_type"`
	NodeKind      string  `json:"node_kind"`
	NodeID        string  `json:"node_id"`
	Status        string  `json:"status"`
	OccurredAt    string  `json:"occurred_at"`
	UserID        string  `json:"user_name"`
	DBServer      string  `json:"db_server"`
	Spid          int64   `json:"spid"`
	ApplicationName string `json:"application_name"`
	RowsRead      int64   `json:"rows_read"`
	RowsWritten   int64   `json:"rows_written"`
	RowsAffected  int64   `json:"rows_affected"`
	NodeOutput    string  `json:"node_output,omitempty"`
}