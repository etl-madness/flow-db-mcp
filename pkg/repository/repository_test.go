package repository

import (
	"context"
	"testing"
)

func TestMockRepository_ImplementsInterface(t *testing.T) {
	var repo Repository = &MockRepository{}
	if repo == nil {
		t.Error("MockRepository should implement Repository interface")
	}
}

func TestMockRepository_SearchRuns(t *testing.T) {
	mock := &MockRepository{
		SearchRunsFunc: func(ctx context.Context, filter RunFilter) ([]PipelineRun, error) {
			return []PipelineRun{
				{
					RunID:  "test-run-id",
					Status: "SUCCEEDED",
				},
			}, nil
		},
	}

	runs, err := mock.SearchRuns(context.Background(), RunFilter{Status: "SUCCEEDED"})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if len(runs) != 1 {
		t.Errorf("expected 1 run, got %d", len(runs))
	}

	if runs[0].RunID != "test-run-id" {
		t.Errorf("expected run_id 'test-run-id', got '%s'", runs[0].RunID)
	}
}

func TestMockRepository_GetRunByID(t *testing.T) {
	mock := &MockRepository{
		GetRunByIDFunc: func(ctx context.Context, runID string) (*PipelineRun, error) {
			return &PipelineRun{
				RunID:  runID,
				Status: "SUCCEEDED",
			}, nil
		},
	}

	run, err := mock.GetRunByID(context.Background(), "test-run-id")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if run.RunID != "test-run-id" {
		t.Errorf("expected run_id 'test-run-id', got '%s'", run.RunID)
	}
}

func TestMockRepository_SearchEvents(t *testing.T) {
	mock := &MockRepository{
		SearchEventsFunc: func(ctx context.Context, filter EventFilter) ([]PipelineEvent, error) {
			return []PipelineEvent{
				{
					RunID:    "test-run-id",
					SequenceNum: 1,
					EventType: "run.started",
				},
			}, nil
		},
	}

	events, err := mock.SearchEvents(context.Background(), EventFilter{RunID: "test-run-id"})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if len(events) != 1 {
		t.Errorf("expected 1 event, got %d", len(events))
	}

	if events[0].RunID != "test-run-id" {
		t.Errorf("expected run_id 'test-run-id', got '%s'", events[0].RunID)
	}
}

func TestMockRepository_GetEventsByRun(t *testing.T) {
	mock := &MockRepository{
		GetEventsByRunFunc: func(ctx context.Context, runID string) ([]PipelineEvent, error) {
			return []PipelineEvent{
				{
					RunID:    runID,
					SequenceNum: 1,
					EventType: "run.started",
				},
			}, nil
		},
	}

	events, err := mock.GetEventsByRun(context.Background(), "test-run-id")
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if len(events) != 1 {
		t.Errorf("expected 1 event, got %d", len(events))
	}

	if events[0].RunID != "test-run-id" {
		t.Errorf("expected run_id 'test-run-id', got '%s'", events[0].RunID)
	}
}