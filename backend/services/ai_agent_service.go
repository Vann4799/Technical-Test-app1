package services

import (
	"context"
	"strings"
)

const (
	AgentModePreview    = "preview"
	AgentModeFullAccess = "full_access"
)

type AgentRequest struct {
	Mode                string `json:"mode"`
	Prompt              string `json:"prompt"`
	ConversationID      string `json:"conversation_id"`
	ConversationContext string `json:"conversation_context,omitempty"`
	FileName            string `json:"file_name,omitempty"`
	FileContent         string `json:"file_content,omitempty"`
}

type AgentAction struct {
	Tool      string         `json:"tool"`
	Arguments map[string]any `json:"arguments,omitempty"`
	Summary   string         `json:"summary,omitempty"`
}

type AgentPlan struct {
	Reply    string        `json:"reply"`
	Actions  []AgentAction `json:"actions"`
	Warnings []string      `json:"warnings"`
}

type AgentExecutionResult struct {
	Created    int              `json:"created"`
	Updated    int              `json:"updated"`
	Deleted    int              `json:"deleted"`
	Failed     int              `json:"failed"`
	Details    []string         `json:"details,omitempty"`
	ExportFile *AgentExportFile `json:"export_file,omitempty"`
}

type AgentExportFile struct {
	Entity   string           `json:"entity"`
	Format   string           `json:"format"`
	Filename string           `json:"filename"`
	Title    string           `json:"title"`
	Rows     []map[string]any `json:"rows"`
}

type AgentResponse struct {
	Reply            string               `json:"reply"`
	RequiresApproval bool                 `json:"requires_approval"`
	ActionPlan       AgentPlan            `json:"action_plan,omitempty"`
	ExecutionResult  AgentExecutionResult `json:"execution_result,omitempty"`
	Warnings         []string             `json:"warnings"`
}

type AgentPlanner interface {
	Plan(ctx context.Context, request AgentRequest) (AgentPlan, error)
}

type AgentExecutor interface {
	Execute(ctx context.Context, plan AgentPlan) (AgentExecutionResult, error)
}

type AgentService struct {
	planner  AgentPlanner
	executor AgentExecutor
}

func NewAgentService(planner AgentPlanner, executor AgentExecutor) *AgentService {
	return &AgentService{planner: planner, executor: executor}
}

func (s *AgentService) Handle(ctx context.Context, request AgentRequest) (AgentResponse, error) {
	request.Mode = normalizeAgentMode(request.Mode)
	request.Prompt = strings.TrimSpace(request.Prompt)
	if request.Prompt == "" {
		return AgentResponse{}, NewValidationError(map[string]string{"prompt": "Prompt wajib diisi"})
	}

	plan, err := s.planner.Plan(ctx, request)
	if err != nil {
		return AgentResponse{}, err
	}
	if err := validateAgentPlan(plan); err != nil {
		return AgentResponse{}, err
	}

	response := AgentResponse{
		Reply:            plan.Reply,
		Warnings:         plan.Warnings,
		ActionPlan:       plan,
		RequiresApproval: request.Mode == AgentModePreview,
	}
	if request.Mode == AgentModePreview {
		return response, nil
	}

	result, err := s.executor.Execute(ctx, plan)
	if err != nil {
		return AgentResponse{}, err
	}
	response.RequiresApproval = false
	response.ExecutionResult = result
	return response, nil
}

func (s *AgentService) ExecuteApprovedPlan(ctx context.Context, plan AgentPlan) (AgentResponse, error) {
	if err := validateAgentPlan(plan); err != nil {
		return AgentResponse{}, err
	}
	result, err := s.executor.Execute(ctx, plan)
	if err != nil {
		return AgentResponse{}, err
	}
	return AgentResponse{
		Reply:            buildExecutionReply(result),
		RequiresApproval: false,
		ActionPlan:       plan,
		ExecutionResult:  result,
		Warnings:         plan.Warnings,
	}, nil
}

func buildExecutionReply(result AgentExecutionResult) string {
	if result.ExportFile != nil {
		prefix := "Action plan berhasil dieksekusi."
		if len(result.Details) > 0 {
			prefix += "\n\n" + strings.Join(result.Details, "\n\n")
		}
		return prefix
	}
	if len(result.Details) == 0 {
		return "Action plan berhasil dieksekusi."
	}
	return "Action plan berhasil dieksekusi.\n\n" + strings.Join(result.Details, "\n\n")
}

func normalizeAgentMode(mode string) string {
	if mode == AgentModeFullAccess {
		return AgentModeFullAccess
	}
	return AgentModePreview
}

func validateAgentPlan(plan AgentPlan) error {
	for _, action := range plan.Actions {
		if !allowedAgentTools[action.Tool] {
			return NewValidationError(map[string]string{"tool": "Tool AI tidak diizinkan: " + action.Tool})
		}
	}
	return nil
}

var allowedAgentTools = map[string]bool{
	"list_jurusan":                      true,
	"search_jurusan":                    true,
	"create_jurusan":                    true,
	"list_mahasiswa":                    true,
	"search_mahasiswa":                  true,
	"create_mahasiswa":                  true,
	"bulk_create_mahasiswa":             true,
	"update_mahasiswa":                  true,
	"delete_mahasiswa":                  true,
	"bulk_delete_mahasiswa":             true,
	"find_duplicate_mahasiswa_names":    true,
	"cleanup_duplicate_mahasiswa_names": true,
	"export_mahasiswa":                  true,
	"export_jurusan":                    true,
	"dashboard_summary":                 true,
	"analyze_uploaded_file":             true,
}
