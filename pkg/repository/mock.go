package repository

import (
	"context"
	"sync"
)

// MockRepository is a thread-safe mock implementation of the Repository interface for testing
type MockRepository struct {
	mu sync.RWMutex

	SearchRunsFunc              func(ctx context.Context, filter RunFilter) ([]PipelineRun, error)
	GetRunByIDFunc              func(ctx context.Context, runID string) (*PipelineRun, error)
	SearchEventsFunc            func(ctx context.Context, filter EventFilter) ([]PipelineEvent, error)
	GetEventsByRunFunc          func(ctx context.Context, runID string) ([]PipelineEvent, error)
	SearchAuditEventsFunc       func(ctx context.Context, filter AuditFilter) ([]APIEvent, error)
	SearchUsersFunc             func(ctx context.Context, filter UserFilter) ([]APIUser, error)
	GetUserFunc                 func(ctx context.Context, username string) (*APIUser, error)
	SearchGroupsFunc            func(ctx context.Context, filter GroupFilter) ([]APIGroup, error)
	GetGroupFunc                func(ctx context.Context, groupName string) (*APIGroup, error)
	SearchGroupMembersFunc      func(ctx context.Context, filter GroupMemberFilter) ([]GroupMember, error)
	SearchPipelineGroupsFunc    func(ctx context.Context, filter PipelineGroupFilter) ([]PipelineGroup, error)
	GetPipelineGroupFunc        func(ctx context.Context, groupName string) (*PipelineGroup, error)
	SearchPipelineGroupMembersFunc func(ctx context.Context, filter PipelineGroupMemberFilter) ([]PipelineGroupMember, error)
	SearchACLsFunc              func(ctx context.Context, filter ACLFilter) ([]ACLRules, error)
	SearchLocksFunc             func(ctx context.Context, filter LockFilter) ([]Lock, error)
	SearchTemplatesFunc         func(ctx context.Context, filter TemplateFilter) ([]Template, error)
	GetTemplateFunc              func(ctx context.Context, templateID string) (*Template, error)
	SearchTokenStateFunc         func(ctx context.Context, filter TokenFilter) ([]TokenState, error)
	SearchPipelineContentFunc   func(ctx context.Context, filter PipelineContentFilter) ([]PipelineContent, error)
	GetPipelineContentFunc      func(ctx context.Context, name string) (*PipelineContent, error)
	SearchOptionsContentFunc    func(ctx context.Context, filter OptionsContentFilter) ([]OptionsContent, error)
	GetOptionsContentFunc       func(ctx context.Context, name string) (*OptionsContent, error)
	SearchConfigContentFunc     func(ctx context.Context, filter ConfigContentFilter) ([]ConfigContent, error)
	GetConfigContentFunc        func(ctx context.Context, name string) (*ConfigContent, error)
	SearchUserGroupsFunc        func(ctx context.Context, filter UserGroupFilter) ([]UserGroup, error)
	GetUserGroupsFunc           func(ctx context.Context, username string) ([]UserGroup, error)
}

func (m *MockRepository) SearchRuns(ctx context.Context, filter RunFilter) ([]PipelineRun, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.SearchRunsFunc != nil {
		return m.SearchRunsFunc(ctx, filter)
	}
	return nil, nil
}

func (m *MockRepository) GetRunByID(ctx context.Context, runID string) (*PipelineRun, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.GetRunByIDFunc != nil {
		return m.GetRunByIDFunc(ctx, runID)
	}
	return nil, nil
}

func (m *MockRepository) SearchEvents(ctx context.Context, filter EventFilter) ([]PipelineEvent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.SearchEventsFunc != nil {
		return m.SearchEventsFunc(ctx, filter)
	}
	return nil, nil
}

func (m *MockRepository) GetEventsByRun(ctx context.Context, runID string) ([]PipelineEvent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.GetEventsByRunFunc != nil {
		return m.GetEventsByRunFunc(ctx, runID)
	}
	return nil, nil
}

func (m *MockRepository) SearchAuditEvents(ctx context.Context, filter AuditFilter) ([]APIEvent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.SearchAuditEventsFunc != nil {
		return m.SearchAuditEventsFunc(ctx, filter)
	}
	return nil, nil
}

func (m *MockRepository) SearchUsers(ctx context.Context, filter UserFilter) ([]APIUser, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.SearchUsersFunc != nil {
		return m.SearchUsersFunc(ctx, filter)
	}
	return nil, nil
}

func (m *MockRepository) GetUser(ctx context.Context, username string) (*APIUser, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.GetUserFunc != nil {
		return m.GetUserFunc(ctx, username)
	}
	return nil, nil
}

func (m *MockRepository) SearchGroups(ctx context.Context, filter GroupFilter) ([]APIGroup, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.SearchGroupsFunc != nil {
		return m.SearchGroupsFunc(ctx, filter)
	}
	return nil, nil
}

func (m *MockRepository) GetGroup(ctx context.Context, groupName string) (*APIGroup, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.GetGroupFunc != nil {
		return m.GetGroupFunc(ctx, groupName)
	}
	return nil, nil
}

func (m *MockRepository) SearchGroupMembers(ctx context.Context, filter GroupMemberFilter) ([]GroupMember, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.SearchGroupMembersFunc != nil {
		return m.SearchGroupMembersFunc(ctx, filter)
	}
	return nil, nil
}

func (m *MockRepository) SearchPipelineGroups(ctx context.Context, filter PipelineGroupFilter) ([]PipelineGroup, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.SearchPipelineGroupsFunc != nil {
		return m.SearchPipelineGroupsFunc(ctx, filter)
	}
	return nil, nil
}

func (m *MockRepository) GetPipelineGroup(ctx context.Context, groupName string) (*PipelineGroup, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.GetPipelineGroupFunc != nil {
		return m.GetPipelineGroupFunc(ctx, groupName)
	}
	return nil, nil
}

func (m *MockRepository) SearchPipelineGroupMembers(ctx context.Context, filter PipelineGroupMemberFilter) ([]PipelineGroupMember, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.SearchPipelineGroupMembersFunc != nil {
		return m.SearchPipelineGroupMembersFunc(ctx, filter)
	}
	return nil, nil
}

func (m *MockRepository) SearchACLs(ctx context.Context, filter ACLFilter) ([]ACLRules, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.SearchACLsFunc != nil {
		return m.SearchACLsFunc(ctx, filter)
	}
	return nil, nil
}

func (m *MockRepository) SearchLocks(ctx context.Context, filter LockFilter) ([]Lock, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.SearchLocksFunc != nil {
		return m.SearchLocksFunc(ctx, filter)
	}
	return nil, nil
}

func (m *MockRepository) SearchTemplates(ctx context.Context, filter TemplateFilter) ([]Template, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.SearchTemplatesFunc != nil {
		return m.SearchTemplatesFunc(ctx, filter)
	}
	return nil, nil
}

func (m *MockRepository) GetTemplate(ctx context.Context, templateID string) (*Template, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.GetTemplateFunc != nil {
		return m.GetTemplateFunc(ctx, templateID)
	}
	return nil, nil
}

func (m *MockRepository) SearchTokenState(ctx context.Context, filter TokenFilter) ([]TokenState, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.SearchTokenStateFunc != nil {
		return m.SearchTokenStateFunc(ctx, filter)
	}
	return nil, nil
}

func (m *MockRepository) SearchPipelineContent(ctx context.Context, filter PipelineContentFilter) ([]PipelineContent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.SearchPipelineContentFunc != nil {
		return m.SearchPipelineContentFunc(ctx, filter)
	}
	return nil, nil
}

func (m *MockRepository) GetPipelineContent(ctx context.Context, name string) (*PipelineContent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.GetPipelineContentFunc != nil {
		return m.GetPipelineContentFunc(ctx, name)
	}
	return nil, nil
}

func (m *MockRepository) SearchOptionsContent(ctx context.Context, filter OptionsContentFilter) ([]OptionsContent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.SearchOptionsContentFunc != nil {
		return m.SearchOptionsContentFunc(ctx, filter)
	}
	return nil, nil
}

func (m *MockRepository) GetOptionsContent(ctx context.Context, name string) (*OptionsContent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.GetOptionsContentFunc != nil {
		return m.GetOptionsContentFunc(ctx, name)
	}
	return nil, nil
}

func (m *MockRepository) SearchConfigContent(ctx context.Context, filter ConfigContentFilter) ([]ConfigContent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.SearchConfigContentFunc != nil {
		return m.SearchConfigContentFunc(ctx, filter)
	}
	return nil, nil
}

func (m *MockRepository) GetConfigContent(ctx context.Context, name string) (*ConfigContent, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.GetConfigContentFunc != nil {
		return m.GetConfigContentFunc(ctx, name)
	}
	return nil, nil
}

func (m *MockRepository) SearchUserGroups(ctx context.Context, filter UserGroupFilter) ([]UserGroup, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.SearchUserGroupsFunc != nil {
		return m.SearchUserGroupsFunc(ctx, filter)
	}
	return nil, nil
}

func (m *MockRepository) GetUserGroups(ctx context.Context, username string) ([]UserGroup, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if m.GetUserGroupsFunc != nil {
		return m.GetUserGroupsFunc(ctx, username)
	}
	return nil, nil
}

// CreateTestRun creates a test pipeline run
func CreateTestRun(runID string) *PipelineRun {
	return &PipelineRun{
		RunID:      runID,
		File:       "test.xml",
		Config:     "test.yaml",
		Status:     "SUCCEEDED",
		DurationMs: 250,
		TaskCount:  3,
	}
}

// CreateTestEvent creates a test pipeline event
func CreateTestEvent(runID string, seq int, eventType string) PipelineEvent {
	return PipelineEvent{
		RunID:       runID,
		SequenceNum: int64(seq),
		EventType:   eventType,
		NodeID:      "node-1",
		NodeKind:    "test",
		Status:      "RUNNING",
	}
}