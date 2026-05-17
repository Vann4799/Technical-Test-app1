package services

import (
	"context"
	"errors"
	"strings"
	"testing"
)

type fakeAgentPlanner struct {
	result AgentPlan
	err    error
}

func (f fakeAgentPlanner) Plan(ctx context.Context, request AgentRequest) (AgentPlan, error) {
	return f.result, f.err
}

type fakeAgentExecutor struct {
	executed bool
	result   AgentExecutionResult
	err      error
}

func (f *fakeAgentExecutor) Execute(ctx context.Context, plan AgentPlan) (AgentExecutionResult, error) {
	f.executed = true
	return f.result, f.err
}

func TestAgentServicePreviewModeReturnsPlanWithoutExecuting(t *testing.T) {
	executor := &fakeAgentExecutor{}
	service := NewAgentService(fakeAgentPlanner{
		result: AgentPlan{
			Reply: "Saya siapkan rencana tambah data.",
			Actions: []AgentAction{
				{Tool: "bulk_create_mahasiswa", Arguments: map[string]any{"items": []any{}}},
			},
		},
	}, executor)

	response, err := service.Handle(context.Background(), AgentRequest{
		Mode:   AgentModePreview,
		Prompt: "Buatkan 20 mahasiswa Teknik Informatika",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !response.RequiresApproval {
		t.Fatal("preview mode must require approval")
	}
	if executor.executed {
		t.Fatal("preview mode must not execute action plan")
	}
	if len(response.ActionPlan.Actions) != 1 {
		t.Fatalf("expected one action, got %d", len(response.ActionPlan.Actions))
	}
}

func TestAgentServiceFullAccessExecutesWhitelistedPlan(t *testing.T) {
	executor := &fakeAgentExecutor{
		result: AgentExecutionResult{Created: 2},
	}
	service := NewAgentService(fakeAgentPlanner{
		result: AgentPlan{
			Reply:   "Saya buatkan datanya.",
			Actions: []AgentAction{{Tool: "bulk_create_mahasiswa"}},
		},
	}, executor)

	response, err := service.Handle(context.Background(), AgentRequest{
		Mode:   AgentModeFullAccess,
		Prompt: "Langsung buatkan 2 mahasiswa",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if response.RequiresApproval {
		t.Fatal("full access mode should not require approval for whitelisted plan")
	}
	if !executor.executed {
		t.Fatal("full access mode must execute whitelisted action plan")
	}
	if response.ExecutionResult.Created != 2 {
		t.Fatalf("expected 2 created records, got %d", response.ExecutionResult.Created)
	}
}

func TestAgentServiceRejectsUnknownTool(t *testing.T) {
	service := NewAgentService(fakeAgentPlanner{
		result: AgentPlan{
			Reply:   "Saya akan menjalankan perintah.",
			Actions: []AgentAction{{Tool: "raw_sql"}},
		},
	}, &fakeAgentExecutor{})

	_, err := service.Handle(context.Background(), AgentRequest{
		Mode:   AgentModeFullAccess,
		Prompt: "hapus semuanya pakai SQL",
	})

	if !errors.Is(err, ErrValidation) {
		t.Fatalf("expected validation error, got %v", err)
	}
}

func TestAgentServiceExecuteApprovedPlanIncludesReadDetailsInReply(t *testing.T) {
	service := NewAgentService(fakeAgentPlanner{}, &fakeAgentExecutor{
		result: AgentExecutionResult{
			Details: []string{"Total mahasiswa: 2\n- SI001 - Andi Pratama"},
		},
	})

	response, err := service.ExecuteApprovedPlan(context.Background(), AgentPlan{
		Actions: []AgentAction{{Tool: "list_mahasiswa"}},
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if !strings.Contains(response.Reply, "Total mahasiswa: 2") {
		t.Fatalf("expected details in reply, got %q", response.Reply)
	}
}
