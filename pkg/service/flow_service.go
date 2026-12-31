package service

import (
	"context"

	"github.com/your-org/flow-mcp/pkg/repository"
)

// FlowService defines the contract for the orchestrator.
type FlowService interface {
	// Search runs
	SearchRuns(ctx context.Context, filter repository.RunFilter) ([]repository.PipelineRun, error)
	GetRun(ctx context.Context, runID string) (*repository.PipelineRun, error)

	// Search events
	SearchEvents(ctx context.Context, filter repository.EventFilter) ([]repository.PipelineEvent, error)
	GetRunEvents(ctx context.Context, runID string) ([]repository.PipelineEvent, error)

	// Search audit events
	SearchAuditEvents(ctx context.Context, filter repository.AuditFilter) ([]repository.APIEvent, error)

	// Search users
	SearchUsers(ctx context.Context, filter repository.UserFilter) ([]repository.APIUser, error)
	GetUser(ctx context.Context, username string) (*repository.APIUser, error)

	// Search groups
	SearchGroups(ctx context.Context, filter repository.GroupFilter) ([]repository.APIGroup, error)
	GetGroup(ctx context.Context, groupName string) (*repository.APIGroup, error)

	// Search group members
	SearchGroupMembers(ctx context.Context, filter repository.GroupMemberFilter) ([]repository.GroupMember, error)

	// Search pipeline groups
	SearchPipelineGroups(ctx context.Context, filter repository.PipelineGroupFilter) ([]repository.PipelineGroup, error)
	GetPipelineGroup(ctx context.Context, groupName string) (*repository.PipelineGroup, error)

	// Search pipeline group members
	SearchPipelineGroupMembers(ctx context.Context, filter repository.PipelineGroupMemberFilter) ([]repository.PipelineGroupMember, error)

	// Search ACL rules
	SearchACLs(ctx context.Context, filter repository.ACLFilter) ([]repository.ACLRules, error)

	// Search locks
	SearchLocks(ctx context.Context, filter repository.LockFilter) ([]repository.Lock, error)

	// Search templates
	SearchTemplates(ctx context.Context, filter repository.TemplateFilter) ([]repository.Template, error)
	GetTemplate(ctx context.Context, templateID string) (*repository.Template, error)

	// Search token state
	SearchTokenState(ctx context.Context, filter repository.TokenFilter) ([]repository.TokenState, error)

	// Search pipeline content
	SearchPipelineContent(ctx context.Context, filter repository.PipelineContentFilter) ([]repository.PipelineContent, error)
	GetPipelineContent(ctx context.Context, name string) (*repository.PipelineContent, error)

	// Search options content
	SearchOptionsContent(ctx context.Context, filter repository.OptionsContentFilter) ([]repository.OptionsContent, error)
	GetOptionsContent(ctx context.Context, name string) (*repository.OptionsContent, error)

	// Search config content
	SearchConfigContent(ctx context.Context, filter repository.ConfigContentFilter) ([]repository.ConfigContent, error)
	GetConfigContent(ctx context.Context, name string) (*repository.ConfigContent, error)

	// Search user groups
	SearchUserGroups(ctx context.Context, filter repository.UserGroupFilter) ([]repository.UserGroup, error)
	GetUserGroups(ctx context.Context, username string) ([]repository.UserGroup, error)
}

// FlowServiceImpl implements the business logic.
type FlowServiceImpl struct {
	Repo repository.Repository
}

// NewFlowService creates a new instance of the orchestration service.
func NewFlowService(repo repository.Repository) FlowService {
	return &FlowServiceImpl{Repo: repo}
}

// SearchRuns searches for pipeline runs with filters.
func (s *FlowServiceImpl) SearchRuns(ctx context.Context, filter repository.RunFilter) ([]repository.PipelineRun, error) {
	runs, err := s.Repo.SearchRuns(ctx, filter)
	if err != nil {
		return nil, err
	}
	return runs, nil
}

// GetRun retrieves a specific run by ID.
func (s *FlowServiceImpl) GetRun(ctx context.Context, runID string) (*repository.PipelineRun, error) {
	run, err := s.Repo.GetRunByID(ctx, runID)
	if err != nil {
		return nil, err
	}
	return run, nil
}

// SearchEvents searches for pipeline events with filters.
func (s *FlowServiceImpl) SearchEvents(ctx context.Context, filter repository.EventFilter) ([]repository.PipelineEvent, error) {
	events, err := s.Repo.SearchEvents(ctx, filter)
	if err != nil {
		return nil, err
	}
	return events, nil
}

// GetRunEvents retrieves all events for a specific run.
func (s *FlowServiceImpl) GetRunEvents(ctx context.Context, runID string) ([]repository.PipelineEvent, error) {
	events, err := s.Repo.GetEventsByRun(ctx, runID)
	if err != nil {
		return nil, err
	}
	return events, nil
}

// SearchAuditEvents searches for audit events with filters.
func (s *FlowServiceImpl) SearchAuditEvents(ctx context.Context, filter repository.AuditFilter) ([]repository.APIEvent, error) {
	events, err := s.Repo.SearchAuditEvents(ctx, filter)
	if err != nil {
		return nil, err
	}
	return events, nil
}

// SearchUsers searches for users with filters.
func (s *FlowServiceImpl) SearchUsers(ctx context.Context, filter repository.UserFilter) ([]repository.APIUser, error) {
	users, err := s.Repo.SearchUsers(ctx, filter)
	if err != nil {
		return nil, err
	}
	return users, nil
}

// GetUser retrieves a specific user by username.
func (s *FlowServiceImpl) GetUser(ctx context.Context, username string) (*repository.APIUser, error) {
	user, err := s.Repo.GetUser(ctx, username)
	if err != nil {
		return nil, err
	}
	return user, nil
}

// SearchGroups searches for groups with filters.
func (s *FlowServiceImpl) SearchGroups(ctx context.Context, filter repository.GroupFilter) ([]repository.APIGroup, error) {
	groups, err := s.Repo.SearchGroups(ctx, filter)
	if err != nil {
		return nil, err
	}
	return groups, nil
}

// GetGroup retrieves a specific group by name.
func (s *FlowServiceImpl) GetGroup(ctx context.Context, groupName string) (*repository.APIGroup, error) {
	group, err := s.Repo.GetGroup(ctx, groupName)
	if err != nil {
		return nil, err
	}
	return group, nil
}

// SearchGroupMembers retrieves all members of a group.
func (s *FlowServiceImpl) SearchGroupMembers(ctx context.Context, filter repository.GroupMemberFilter) ([]repository.GroupMember, error) {
	members, err := s.Repo.SearchGroupMembers(ctx, filter)
	if err != nil {
		return nil, err
	}
	return members, nil
}

// SearchPipelineGroups searches for pipeline groups with filters.
func (s *FlowServiceImpl) SearchPipelineGroups(ctx context.Context, filter repository.PipelineGroupFilter) ([]repository.PipelineGroup, error) {
	groups, err := s.Repo.SearchPipelineGroups(ctx, filter)
	if err != nil {
		return nil, err
	}
	return groups, nil
}

// GetPipelineGroup retrieves a specific pipeline group by name.
func (s *FlowServiceImpl) GetPipelineGroup(ctx context.Context, groupName string) (*repository.PipelineGroup, error) {
	group, err := s.Repo.GetPipelineGroup(ctx, groupName)
	if err != nil {
		return nil, err
	}
	return group, nil
}

// SearchPipelineGroupMembers retrieves all members of a pipeline group.
func (s *FlowServiceImpl) SearchPipelineGroupMembers(ctx context.Context, filter repository.PipelineGroupMemberFilter) ([]repository.PipelineGroupMember, error) {
	members, err := s.Repo.SearchPipelineGroupMembers(ctx, filter)
	if err != nil {
		return nil, err
	}
	return members, nil
}

// SearchACLs searches for ACL rules with filters.
func (s *FlowServiceImpl) SearchACLs(ctx context.Context, filter repository.ACLFilter) ([]repository.ACLRules, error) {
	rules, err := s.Repo.SearchACLs(ctx, filter)
	if err != nil {
		return nil, err
	}
	return rules, nil
}

// SearchLocks searches for locks with filters.
func (s *FlowServiceImpl) SearchLocks(ctx context.Context, filter repository.LockFilter) ([]repository.Lock, error) {
	locks, err := s.Repo.SearchLocks(ctx, filter)
	if err != nil {
		return nil, err
	}
	return locks, nil
}

// SearchTemplates searches for templates with filters.
func (s *FlowServiceImpl) SearchTemplates(ctx context.Context, filter repository.TemplateFilter) ([]repository.Template, error) {
	templates, err := s.Repo.SearchTemplates(ctx, filter)
	if err != nil {
		return nil, err
	}
	return templates, nil
}

// GetTemplate retrieves a specific template by ID.
func (s *FlowServiceImpl) GetTemplate(ctx context.Context, templateID string) (*repository.Template, error) {
	template, err := s.Repo.GetTemplate(ctx, templateID)
	if err != nil {
		return nil, err
	}
	return template, nil
}

// SearchTokenState searches for token state with filters.
func (s *FlowServiceImpl) SearchTokenState(ctx context.Context, filter repository.TokenFilter) ([]repository.TokenState, error) {
	states, err := s.Repo.SearchTokenState(ctx, filter)
	if err != nil {
		return nil, err
	}
	return states, nil
}

// SearchPipelineContent searches for pipeline content info with filters.
func (s *FlowServiceImpl) SearchPipelineContent(ctx context.Context, filter repository.PipelineContentFilter) ([]repository.PipelineContent, error) {
	contents, err := s.Repo.SearchPipelineContent(ctx, filter)
	if err != nil {
		return nil, err
	}
	return contents, nil
}

// GetPipelineContent retrieves a specific pipeline content by name.
func (s *FlowServiceImpl) GetPipelineContent(ctx context.Context, name string) (*repository.PipelineContent, error) {
	content, err := s.Repo.GetPipelineContent(ctx, name)
	if err != nil {
		return nil, err
	}
	return content, nil
}

// SearchOptionsContent searches for options content with filters.
func (s *FlowServiceImpl) SearchOptionsContent(ctx context.Context, filter repository.OptionsContentFilter) ([]repository.OptionsContent, error) {
	contents, err := s.Repo.SearchOptionsContent(ctx, filter)
	if err != nil {
		return nil, err
	}
	return contents, nil
}

// GetOptionsContent retrieves options content by name.
func (s *FlowServiceImpl) GetOptionsContent(ctx context.Context, name string) (*repository.OptionsContent, error) {
	content, err := s.Repo.GetOptionsContent(ctx, name)
	if err != nil {
		return nil, err
	}
	return content, nil
}

// SearchConfigContent searches for config content with filters.
func (s *FlowServiceImpl) SearchConfigContent(ctx context.Context, filter repository.ConfigContentFilter) ([]repository.ConfigContent, error) {
	contents, err := s.Repo.SearchConfigContent(ctx, filter)
	if err != nil {
		return nil, err
	}
	return contents, nil
}

// GetConfigContent retrieves config content by name.
func (s *FlowServiceImpl) GetConfigContent(ctx context.Context, name string) (*repository.ConfigContent, error) {
	content, err := s.Repo.GetConfigContent(ctx, name)
	if err != nil {
		return nil, err
	}
	return content, nil
}

// SearchUserGroups retrieves user groups with filters.
func (s *FlowServiceImpl) SearchUserGroups(ctx context.Context, filter repository.UserGroupFilter) ([]repository.UserGroup, error) {
	groups, err := s.Repo.SearchUserGroups(ctx, filter)
	if err != nil {
		return nil, err
	}
	return groups, nil
}

// GetUserGroups retrieves all groups for a specific user.
func (s *FlowServiceImpl) GetUserGroups(ctx context.Context, username string) ([]repository.UserGroup, error) {
	groups, err := s.Repo.GetUserGroups(ctx, username)
	if err != nil {
		return nil, err
	}
	return groups, nil
}