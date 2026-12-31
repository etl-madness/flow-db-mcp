package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/denisenkom/go-mssqldb"
)

// NewSQLServerRepo establishes the connection pool.
func NewSQLServerRepo(connString string, schema string) (*SQLServerRepo, error) {
	sqlDB, err := sql.Open("mssql", connString)
	if err != nil {
		return nil, fmt.Errorf("failed to open database connection: %w", err)
	}

	// Test the connection immediately
	ctx := context.Background()
	if err := sqlDB.PingContext(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return &SQLServerRepo{DB: sqlDB, Schema: schema}, nil
}

// SearchRuns searches for pipeline runs with filters.
func (r *SQLServerRepo) SearchRuns(ctx context.Context, filter RunFilter) ([]PipelineRun, error) {
	query := "SELECT run_id, file_path, config_path, status, started_at, finished_at, duration_ms, task_count, user_name, db_server, spid, application_name, hostname, options_path, error_class, error_message FROM " + r.qualify("pipeline_runs")
	where := []string{}
	args := []any{}

	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.UserName != "" {
		where = append(where, "user_name = ?")
		args = append(args, filter.UserName)
	}
	if filter.DBServer != "" {
		where = append(where, "db_server = ?")
		args = append(args, filter.DBServer)
	}

	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	query += " ORDER BY started_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" OFFSET 0 ROWS FETCH NEXT %d ROWS ONLY", filter.Limit)
	}

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query runs: %w", err)
	}
	defer rows.Close()

	var runs []PipelineRun
	for rows.Next() {
		var pr PipelineRun
		err := rows.Scan(
			&pr.RunID,
			&pr.File,
			&pr.Config,
			&pr.Status,
			&pr.StartTime,
			&pr.EndTime,
			&pr.DurationMs,
			&pr.TaskCount,
			&pr.UserID,
			&pr.DBServer,
			&pr.Spid,
			&pr.ApplicationName,
			&pr.HostName,
			&pr.OptionsPath,
			&pr.ErrorClass,
			&pr.ErrorMessage,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan run row: %w", err)
		}
		runs = append(runs, pr)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return runs, nil
}

// GetRunByID retrieves a specific run by ID.
func (r *SQLServerRepo) GetRunByID(ctx context.Context, runID string) (*PipelineRun, error) {
	query := "SELECT run_id, file_path, config_path, status, started_at, finished_at, duration_ms, task_count, user_name, db_server, spid, application_name, hostname, options_path, error_class, error_message FROM " + r.qualify("pipeline_runs") + " WHERE run_id = ?"

	var pr PipelineRun
	err := r.DB.QueryRowContext(ctx, query, runID).Scan(
		&pr.RunID,
		&pr.File,
		&pr.Config,
		&pr.Status,
		&pr.StartTime,
		&pr.EndTime,
		&pr.DurationMs,
		&pr.TaskCount,
		&pr.UserID,
		&pr.DBServer,
		&pr.Spid,
		&pr.ApplicationName,
		&pr.HostName,
		&pr.OptionsPath,
		&pr.ErrorClass,
		&pr.ErrorMessage,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("run not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get run: %w", err)
	}
	return &pr, nil
}

// SearchEvents searches for pipeline events with filters.
func (r *SQLServerRepo) SearchEvents(ctx context.Context, filter EventFilter) ([]PipelineEvent, error) {
	query := "SELECT run_id, sequence_num, event_type, node_kind, node_id, status, occurred_at, user_name, db_server, spid, application_name, rows_read, rows_written, rows_affected, node_output FROM " + r.qualify("pipeline_events")
	where := []string{}
	args := []any{}

	if filter.RunID != "" {
		where = append(where, "run_id = ?")
		args = append(args, filter.RunID)
	}
	if filter.NodeID != "" {
		where = append(where, "node_id = ?")
		args = append(args, filter.NodeID)
	}
	if filter.NodeKind != "" {
		where = append(where, "node_kind = ?")
		args = append(args, filter.NodeKind)
	}
	if filter.Status != "" {
		where = append(where, "status = ?")
		args = append(args, filter.Status)
	}
	if filter.EventType != "" {
		where = append(where, "event_type = ?")
		args = append(args, filter.EventType)
	}

	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	query += " ORDER BY occurred_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" OFFSET 0 ROWS FETCH NEXT %d ROWS ONLY", filter.Limit)
	}

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query events: %w", err)
	}
	defer rows.Close()

	var events []PipelineEvent
	for rows.Next() {
		var e PipelineEvent

		err := rows.Scan(
			&e.RunID,
			&e.SequenceNum,
			&e.EventType,
			&e.NodeKind,
			&e.NodeID,
			&e.Status,
			&e.OccurredAt,
			&e.UserID,
			&e.DBServer,
			&e.Spid,
			&e.ApplicationName,
			&e.RowsRead,
			&e.RowsWritten,
			&e.RowsAffected,
			&e.NodeOutput,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan event row: %w", err)
		}
		events = append(events, e)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return events, nil
}

// GetEventsByRun retrieves all events for a specific run.
func (r *SQLServerRepo) GetEventsByRun(ctx context.Context, runID string) ([]PipelineEvent, error) {
	return r.SearchEvents(ctx, EventFilter{RunID: runID})
}

// SearchAuditEvents searches for audit events with filters.
func (r *SQLServerRepo) SearchAuditEvents(ctx context.Context, filter AuditFilter) ([]APIEvent, error) {
	query := "SELECT event_id, occurred_at, event_type, http_method, path, artifact_type, artifact_name, run_id, auth_user, remote_addr, status_code, status, duration_ms, error_message, details_json FROM " + r.qualify("flow_api_events")
	where := []string{}
	args := []any{}

	if filter.UserName != "" {
		where = append(where, "auth_user = ?")
		args = append(args, filter.UserName)
	}
	if filter.EventType != "" {
		where = append(where, "event_type = ?")
		args = append(args, filter.EventType)
	}
	if filter.Resource != "" {
		where = append(where, "artifact_name = ?")
		args = append(args, filter.Resource)
	}
	if filter.Since != "" {
		where = append(where, "occurred_at >= ?")
		args = append(args, filter.Since)
	}
	if filter.Until != "" {
		where = append(where, "occurred_at <= ?")
		args = append(args, filter.Until)
	}

	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	query += " ORDER BY occurred_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" OFFSET 0 ROWS FETCH NEXT %d ROWS ONLY", filter.Limit)
	}

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query audit events: %w", err)
	}
	defer rows.Close()

	var events []APIEvent
	for rows.Next() {
		var e APIEvent
		var nullableBytes []byte
		var nullableString sql.NullString

		err := rows.Scan(
			&e.EventID,
			&e.OccurredAt,
			&e.EventType,
			&e.HTTPMethod,
			&e.Path,
			&e.ArtifactType,
			&nullableString,
			&nullableString,
			&e.AuthUser,
			&e.RemoteAddr,
			&e.StatusCode,
			&e.Status,
			&e.DurationMs,
			&nullableString,
			&nullableBytes,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan audit row: %w", err)
		}

		if len(nullableBytes) > 0 {
			e.DetailsJSON = &nullableString.String
		}
		if nullableString.Valid {
			e.ErrorMsg = &nullableString.String
		}

		events = append(events, e)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return events, nil
}

// SearchUsers searches for users with filters.
func (r *SQLServerRepo) SearchUsers(ctx context.Context, filter UserFilter) ([]APIUser, error) {
	query := "SELECT username, permission, is_active, description, created_at, updated_at FROM " + r.qualify("flow_api_users")
	where := []string{}
	args := []any{}

	if filter.IsActive != nil {
		where = append(where, "is_active = ?")
		args = append(args, *filter.IsActive)
	}
	if filter.Permission != "" {
		where = append(where, "permission = ?")
		args = append(args, filter.Permission)
	}
	if filter.GroupName != "" {
		where = append(where, "EXISTS (SELECT 1 FROM "+r.qualify("flow_api_user_groups")+" ug WHERE ug.username = flow_api_users.username AND ug.group_name = ?)")
		args = append(args, filter.GroupName)
	}

	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	query += " ORDER BY username ASC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" OFFSET 0 ROWS FETCH NEXT %d ROWS ONLY", filter.Limit)
	}

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query users: %w", err)
	}
	defer rows.Close()

	var users []APIUser
	for rows.Next() {
		var u APIUser
		var nullableString sql.NullString

		err := rows.Scan(
			&u.Username,
			&u.Permission,
			&u.IsActive,
			&nullableString,
			&u.CreatedAt,
			&u.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user row: %w", err)
		}
		if nullableString.Valid {
			u.Description = &nullableString.String
		}
		users = append(users, u)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return users, nil
}

// GetUser retrieves a specific user by username.
func (r *SQLServerRepo) GetUser(ctx context.Context, username string) (*APIUser, error) {
	query := "SELECT username, permission, is_active, description, created_at, updated_at FROM " + r.qualify("flow_api_users") + " WHERE username = ?"

	var u APIUser
	var nullableString sql.NullString
	err := r.DB.QueryRowContext(ctx, query, username).Scan(
		&u.Username,
		&u.Permission,
		&u.IsActive,
		&nullableString,
		&u.CreatedAt,
		&u.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get user: %w", err)
	}
	if nullableString.Valid {
		u.Description = &nullableString.String
	}
	return &u, nil
}

// SearchGroups searches for groups with filters.
func (r *SQLServerRepo) SearchGroups(ctx context.Context, filter GroupFilter) ([]APIGroup, error) {
	query := "SELECT id, name, description, created_at, updated_at FROM " + r.qualify("flow_api_groups")
	where := []string{}
	args := []any{}

	if filter.NamePrefix != "" {
		where = append(where, "name LIKE ?")
		args = append(args, filter.NamePrefix+"%")
	}

	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	query += " ORDER BY name ASC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" OFFSET 0 ROWS FETCH NEXT %d ROWS ONLY", filter.Limit)
	}

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query groups: %w", err)
	}
	defer rows.Close()

	var groups []APIGroup
	for rows.Next() {
		var g APIGroup
		err := rows.Scan(
			&g.ID,
			&g.Name,
			&g.Description,
			&g.CreatedAt,
			&g.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan group row: %w", err)
		}
		groups = append(groups, g)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return groups, nil
}

// GetGroup retrieves a specific group by name.
func (r *SQLServerRepo) GetGroup(ctx context.Context, groupName string) (*APIGroup, error) {
	query := "SELECT id, name, description, created_at, updated_at FROM " + r.qualify("flow_api_groups") + " WHERE name = ?"

	var g APIGroup
	err := r.DB.QueryRowContext(ctx, query, groupName).Scan(
		&g.ID,
		&g.Name,
		&g.Description,
		&g.CreatedAt,
		&g.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("group not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get group: %w", err)
	}
	return &g, nil
}

// SearchGroupMembers searches for group members with filters.
func (r *SQLServerRepo) SearchGroupMembers(ctx context.Context, filter GroupMemberFilter) ([]GroupMember, error) {
	query := "SELECT ug.group_name, ug.username, ug.added_at, ug.added_by, " +
		"u.permission, u.is_active, u.description, " +
		"g.description, g.created_at, g.updated_at " +
		"FROM " + r.qualify("flow_api_user_groups") + " ug " +
		"INNER JOIN " + r.qualify("flow_api_users") + " u ON u.username = ug.username " +
		"INNER JOIN " + r.qualify("flow_api_groups") + " g ON g.name = ug.group_name "
	where := []string{}
	args := []any{}

	if filter.GroupName != "" {
		where = append(where, "ug.group_name = ?")
		args = append(args, filter.GroupName)
	}
	if filter.UserName != "" {
		where = append(where, "ug.username = ?")
		args = append(args, filter.UserName)
	}

	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	query += " ORDER BY ug.added_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" OFFSET 0 ROWS FETCH NEXT %d ROWS ONLY", filter.Limit)
	}

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query group members: %w", err)
	}
	defer rows.Close()

	var members []GroupMember
	for rows.Next() {
		var m GroupMember
		var isActive bool
		var desc, addedBy sql.NullString

		err := rows.Scan(
			&m.GroupName,
			&m.UserName,
			&m.AddedAt,
			&addedBy,
			&isActive,
			&desc,
			&m.Description,
			&m.CreatedAt,
			&m.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan group member row: %w", err)
		}
		if desc.Valid {
			m.Description = &desc.String
		}
		m.IsActive = isActive
		members = append(members, m)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return members, nil
}

// SearchPipelineGroups searches for pipeline groups with filters.
func (r *SQLServerRepo) SearchPipelineGroups(ctx context.Context, filter PipelineGroupFilter) ([]PipelineGroup, error) {
	query := "SELECT id, name, description, owner_id, name_pattern, created_at, updated_at FROM " + r.qualify("flow_pipeline_groups")
	where := []string{}
	args := []any{}

	if filter.NamePrefix != "" {
		where = append(where, "name LIKE ?")
		args = append(args, filter.NamePrefix+"%")
	}

	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	query += " ORDER BY name ASC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" OFFSET 0 ROWS FETCH NEXT %d ROWS ONLY", filter.Limit)
	}

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query pipeline groups: %w", err)
	}
	defer rows.Close()

	var groups []PipelineGroup
	for rows.Next() {
		var g PipelineGroup
		err := rows.Scan(
			&g.ID,
			&g.Name,
			&g.Description,
			&g.OwnerID,
			&g.NamePattern,
			&g.CreatedAt,
			&g.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan pipeline group row: %w", err)
		}
		groups = append(groups, g)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return groups, nil
}

// GetPipelineGroup retrieves a specific pipeline group by name.
func (r *SQLServerRepo) GetPipelineGroup(ctx context.Context, groupName string) (*PipelineGroup, error) {
	query := "SELECT id, name, description, owner_id, name_pattern, created_at, updated_at FROM " + r.qualify("flow_pipeline_groups") + " WHERE name = ?"

	var g PipelineGroup
	err := r.DB.QueryRowContext(ctx, query, groupName).Scan(
		&g.ID,
		&g.Name,
		&g.Description,
		&g.OwnerID,
		&g.NamePattern,
		&g.CreatedAt,
		&g.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("pipeline group not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get pipeline group: %w", err)
	}
	return &g, nil
}

// SearchPipelineGroupMembers retrieves all members of a pipeline group.
func (r *SQLServerRepo) SearchPipelineGroupMembers(ctx context.Context, filter PipelineGroupMemberFilter) ([]PipelineGroupMember, error) {
	query := "SELECT group_name, pipeline_name, added_at, added_by, " +
		"CASE WHEN p.guarded IS TRUE THEN 'guarded' ELSE 'standard' END, " +
		"p.name_pattern, p.owner_id " +
		"FROM " + r.qualify("flow_pipeline_group_members") + " m " +
		"LEFT JOIN " + r.qualify("flow_pipeline_groups") + " g ON g.name = m.group_name " +
		"LEFT JOIN " + r.qualify("flow_pipeline_content") + " p ON p.name = m.pipeline_name "
	where := []string{}
	args := []any{}

	if filter.GroupName != "" {
		where = append(where, "m.group_name = ?")
		args = append(args, filter.GroupName)
	}
	if filter.PipelineName != "" {
		where = append(where, "m.pipeline_name = ?")
		args = append(args, filter.PipelineName)
	}

	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	query += " ORDER BY m.added_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" OFFSET 0 ROWS FETCH NEXT %d ROWS ONLY", filter.Limit)
	}

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query pipeline group members: %w", err)
	}
	defer rows.Close()

	var members []PipelineGroupMember
	for rows.Next() {
		var m PipelineGroupMember
		err := rows.Scan(
			&m.GroupName,
			&m.PipelineName,
			&m.AddedAt,
			&m.AccessType,
			&m.Pattern,
			&m.OwnerID,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan pipeline group member row: %w", err)
		}
		members = append(members, m)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return members, nil
}

// SearchACLs searches for ACL rules with filters.
func (r *SQLServerRepo) SearchACLs(ctx context.Context, filter ACLFilter) ([]ACLRules, error) {
	query := "SELECT id, principal_type, principal_name, resource_type, resource_name, action, effect, is_admin, created_by, created_at, updated_at FROM " + r.qualify("flow_pipeline_acl")
	where := []string{}
	args := []any{}

	if filter.PrincipalType != "" {
		where = append(where, "principal_type = ?")
		args = append(args, filter.PrincipalType)
	}
	if filter.PrincipalName != "" {
		where = append(where, "principal_name = ?")
		args = append(args, filter.PrincipalName)
	}
	if filter.ResourceType != "" {
		where = append(where, "resource_type = ?")
		args = append(args, filter.ResourceType)
	}
	if filter.ResourceName != "" {
		where = append(where, "resource_name = ?")
		args = append(args, filter.ResourceName)
	}
	if filter.Action != "" {
		where = append(where, "action = ?")
		args = append(args, filter.Action)
	}
	if filter.Effect != "" {
		where = append(where, "effect = ?")
		args = append(args, filter.Effect)
	}

	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	query += " ORDER BY created_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" OFFSET 0 ROWS FETCH NEXT %d ROWS ONLY", filter.Limit)
	}

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query ACLs: %w", err)
	}
	defer rows.Close()

	var rules []ACLRules
	for rows.Next() {
		var rule ACLRules
		err := rows.Scan(
			&rule.ID,
			&rule.PrincipalType,
			&rule.PrincipalName,
			&rule.ResourceType,
			&rule.ResourceName,
			&rule.Action,
			&rule.Effect,
			&rule.IsAdmin,
			&rule.CreatedBy,
			&rule.CreatedAt,
			&rule.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan ACL row: %w", err)
		}
		rules = append(rules, rule)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return rules, nil
}

// SearchLocks searches for locks with filters.
func (r *SQLServerRepo) SearchLocks(ctx context.Context, filter LockFilter) ([]Lock, error) {
	query := "SELECT id, resource_id, owner_id, acquired_at, expires_at FROM " + r.qualify("flow_locks")
	where := []string{}
	args := []any{}

	if filter.ResourceID != "" {
		where = append(where, "resource_id = ?")
		args = append(args, filter.ResourceID)
	}
	if filter.OwnerID != "" {
		where = append(where, "owner_id = ?")
		args = append(args, filter.OwnerID)
	}

	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	query += " ORDER BY acquired_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" OFFSET 0 ROWS FETCH NEXT %d ROWS ONLY", filter.Limit)
	}

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query locks: %w", err)
	}
	defer rows.Close()

	var locks []Lock
	for rows.Next() {
		var l Lock
		err := rows.Scan(
			&l.ID,
			&l.ResourceID,
			&l.OwnerID,
			&l.AcquiredAt,
			&l.ExpiresAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan lock row: %w", err)
		}
		locks = append(locks, l)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return locks, nil
}

// SearchTemplates searches for templates with filters.
func (r *SQLServerRepo) SearchTemplates(ctx context.Context, filter TemplateFilter) ([]Template, error) {
	query := "SELECT id, name, description, content, active, created_by, created_at, updated_at FROM " + r.qualify("flow_templates")
	where := []string{}
	args := []any{}

	if filter.NamePrefix != "" {
		where = append(where, "name LIKE ?")
		args = append(args, filter.NamePrefix+"%")
	}
	if filter.CreatedBy != "" {
		where = append(where, "created_by = ?")
		args = append(args, filter.CreatedBy)
	}
	if filter.Active != nil {
		where = append(where, "active = ?")
		args = append(args, *filter.Active)
	}

	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	query += " ORDER BY updated_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" OFFSET 0 ROWS FETCH NEXT %d ROWS ONLY", filter.Limit)
	}

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query templates: %w", err)
	}
	defer rows.Close()

	var templates []Template
	for rows.Next() {
		var t Template
		err := rows.Scan(
			&t.ID,
			&t.Name,
			&t.Description,
			&t.Content,
			&t.Active,
			&t.CreatedBy,
			&t.CreatedAt,
			&t.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan template: %w", err)
		}
		templates = append(templates, t)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return templates, nil
}

// GetTemplate retrieves a specific template by ID.
func (r *SQLServerRepo) GetTemplate(ctx context.Context, templateID string) (*Template, error) {
	query := "SELECT id, name, description, content, active, created_by, created_at, updated_at FROM " + r.qualify("flow_templates") + " WHERE id = ?"

	var t Template
	err := r.DB.QueryRowContext(ctx, query, templateID).Scan(
		&t.ID,
		&t.Name,
		&t.Description,
		&t.Content,
		&t.Active,
		&t.CreatedBy,
		&t.CreatedAt,
		&t.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("template not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get template: %w", err)
	}
	return &t, nil
}

// SearchTokenState searches for token state with filters.
func (r *SQLServerRepo) SearchTokenState(ctx context.Context, filter TokenFilter) ([]TokenState, error) {
	query := "SELECT jti, principal_id, issued_at, expires_at, revoked_at FROM " + r.qualify("flow_token_state")
	where := []string{}
	args := []any{}

	if filter.Valid != nil {
		now := time.Now().UTC()
		if *filter.Valid {
			where = append(where, "expires_at > ?")
			args = append(args, now)
		} else {
			where = append(where, "expires_at <= ?")
			args = append(args, now)
		}
	}
	if filter.ExpiresAfter != "" {
		where = append(where, "expires_at > ?")
		args = append(args, filter.ExpiresAfter)
	}

	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	query += " ORDER BY issued_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" OFFSET 0 ROWS FETCH NEXT %d ROWS ONLY", filter.Limit)
	}

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query token state: %w", err)
	}
	defer rows.Close()

	var states []TokenState
	for rows.Next() {
		var s TokenState
		err := rows.Scan(
			&s.JTI,
			&s.PrincipalID,
			&s.IssuedAt,
			&s.ExpiresAt,
			&s.Revoked,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan token state row: %w", err)
		}
		states = append(states, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return states, nil
}

// SearchPipelineContent searches for pipeline content info with filters.
func (r *SQLServerRepo) SearchPipelineContent(ctx context.Context, filter PipelineContentFilter) ([]PipelineContent, error) {
	query := "SELECT name, content, active, created_by, created_at, updated_at FROM " + r.qualify("flow_pipeline_content")
	where := []string{}
	args := []any{}

	if filter.NamePrefix != "" {
		where = append(where, "name LIKE ?")
		args = append(args, filter.NamePrefix+"%")
	}
	if filter.Active != nil {
		where = append(where, "active = ?")
		args = append(args, *filter.Active)
	}

	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	query += " ORDER BY updated_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" OFFSET 0 ROWS FETCH NEXT %d ROWS ONLY", filter.Limit)
	}

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query pipeline content: %w", err)
	}
	defer rows.Close()

	var contents []PipelineContent
	for rows.Next() {
		var c PipelineContent
		err := rows.Scan(
			&c.Name,
			&c.Content,
			&c.Active,
			&c.CreatedBy,
			&c.CreatedAt,
			&c.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan pipeline content row: %w", err)
		}
		contents = append(contents, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return contents, nil
}

// GetPipelineContent retrieves a specific pipeline content by name.
func (r *SQLServerRepo) GetPipelineContent(ctx context.Context, name string) (*PipelineContent, error) {
	query := "SELECT name, content, active, created_by, created_at, updated_at FROM " + r.qualify("flow_pipeline_content") + " WHERE name = ?"

	var c PipelineContent
	err := r.DB.QueryRowContext(ctx, query, name).Scan(
		&c.Name,
		&c.Content,
		&c.Active,
		&c.CreatedBy,
		&c.CreatedAt,
		&c.UpdatedAt,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("pipeline content not found: %w", err)
		}
		return nil, fmt.Errorf("failed to get pipeline content: %w", err)
	}
	return &c, nil
}

// SearchOptionsContent searches for options content info with filters.
func (r *SQLServerRepo) SearchOptionsContent(ctx context.Context, filter OptionsContentFilter) ([]OptionsContent, error) {
	// Options content is not stored in DB; return empty list.
	return []OptionsContent{}, nil
}

// GetOptionsContent retrieves options content by name.
func (r *SQLServerRepo) GetOptionsContent(ctx context.Context, name string) (*OptionsContent, error) {
	// Options content is not stored in DB; return nil.
	return nil, nil
}

// SearchConfigContent searches for config content info with filters.
func (r *SQLServerRepo) SearchConfigContent(ctx context.Context, filter ConfigContentFilter) ([]ConfigContent, error) {
	// Config content is not stored in DB; return empty list.
	return []ConfigContent{}, nil
}

// GetConfigContent retrieves config content by name.
func (r *SQLServerRepo) GetConfigContent(ctx context.Context, name string) (*ConfigContent, error) {
	// Config content is not stored in DB; return nil.
	return nil, nil
}

// SearchUserGroups retrieves user groups with filters.
func (r *SQLServerRepo) SearchUserGroups(ctx context.Context, filter UserGroupFilter) ([]UserGroup, error) {
	query := "SELECT group_name, username, added_at, added_by, " +
		"CASE WHEN ug.is_active = 1 THEN 'active' ELSE 'disabled' END " +
		"FROM " + r.qualify("flow_api_user_groups") + " ug " +
		"INNER JOIN " + r.qualify("flow_api_users") + " u ON u.username = ug.username "
	where := []string{}
	args := []any{}

	if filter.GroupName != "" {
		where = append(where, "ug.group_name = ?")
		args = append(args, filter.GroupName)
	}
	if filter.UserName != "" {
		where = append(where, "ug.username = ?")
		args = append(args, filter.UserName)
	}

	if len(where) > 0 {
		query += " WHERE " + strings.Join(where, " AND ")
	}

	query += " ORDER BY ug.added_at DESC"

	if filter.Limit > 0 {
		query += fmt.Sprintf(" OFFSET 0 ROWS FETCH NEXT %d ROWS ONLY", filter.Limit)
	}

	rows, err := r.DB.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query user groups: %w", err)
	}
	defer rows.Close()

	var groups []UserGroup
	for rows.Next() {
		var g UserGroup
		err := rows.Scan(
			&g.Group,
			&g.User,
			&g.Source,
			&g.Active,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan user group row: %w", err)
		}
		groups = append(groups, g)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("row iteration error: %w", err)
	}

	return groups, nil
}

// GetUserGroups retrieves all groups for a specific user.
func (r *SQLServerRepo) GetUserGroups(ctx context.Context, username string) ([]UserGroup, error) {
	return r.SearchUserGroups(ctx, UserGroupFilter{UserName: username})
}

// qualify returns a fully qualified table name for the schema.
func (r *SQLServerRepo) qualify(table string) string {
	return r.Schema + "." + table
}

// Close closes the database connection pool.
func (r *SQLServerRepo) Close() error {
	if r.DB != nil {
		return r.DB.Close()
	}
	return nil
}