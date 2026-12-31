package service

import (
	"context"
	"testing"

	"github.com/your-org/flow-mcp/pkg/repository"
)

func TestNewFlowService(t *testing.T) {
	mockRepo := &repository.MockRepository{}
	service := NewFlowService(mockRepo)

	if service == nil {
		t.Fatal("expected service instance, got nil")
	}
}

func TestSearchRuns(t *testing.T) {
	mockRepo := &repository.MockRepository{
		SearchRunsFunc: func(ctx context.Context, filter repository.RunFilter) ([]repository.PipelineRun, error) {
			return []repository.PipelineRun{
				{
					RunID:  "run-123",
					Status: "SUCCEEDED",
				},
			}, nil
		},
	}

	service := NewFlowService(mockRepo)

	runs, err := service.SearchRuns(context.Background(), repository.RunFilter{Status: "SUCCEEDED"})

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if len(runs) != 1 {
		t.Errorf("expected 1 run, got %d", len(runs))
	}

	if runs[0].RunID != "run-123" {
		t.Errorf("expected run_id 'run-123', got '%s'", runs[0].RunID)
	}

	if runs[0].Status != "SUCCEEDED" {
		t.Errorf("expected status 'SUCCEEDED', got '%s'", runs[0].Status)
	}
}

func TestGetRun(t *testing.T) {
	mockRepo := &repository.MockRepository{
		GetRunByIDFunc: func(ctx context.Context, runID string) (*repository.PipelineRun, error) {
			return &repository.PipelineRun{
				RunID:  runID,
				Status: "SUCCEEDED",
			}, nil
		},
	}

	service := NewFlowService(mockRepo)

	run, err := service.GetRun(context.Background(), "test-run-id")

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if run.RunID != "test-run-id" {
		t.Errorf("expected run_id 'test-run-id', got '%s'", run.RunID)
	}
}

func TestSearchEvents(t *testing.T) {
	mockRepo := &repository.MockRepository{
		SearchEventsFunc: func(ctx context.Context, filter repository.EventFilter) ([]repository.PipelineEvent, error) {
			return []repository.PipelineEvent{
				{
					RunID:    "test-run-id",
					SequenceNum: 1,
					EventType: "run.started",
				},
			}, nil
		},
	}

	service := NewFlowService(mockRepo)

	events, err := service.SearchEvents(context.Background(), repository.EventFilter{RunID: "test-run-id"})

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

func TestGetRunEvents(t *testing.T) {
	mockRepo := &repository.MockRepository{
		GetEventsByRunFunc: func(ctx context.Context, runID string) ([]repository.PipelineEvent, error) {
			return []repository.PipelineEvent{
				{
					RunID:    runID,
					SequenceNum: 1,
					EventType: "run.started",
				},
			}, nil
		},
	}

	service := NewFlowService(mockRepo)

	events, err := service.GetRunEvents(context.Background(), "test-run-id")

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