package services

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestDeepSeekPlannerReturnsAIProviderErrorOnTimeout(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(20 * time.Millisecond)
	}))
	defer server.Close()

	planner := NewDeepSeekPlanner("test-key", server.URL, "deepseek-test")
	planner.httpClient.Timeout = 1 * time.Millisecond

	_, err := planner.Plan(context.Background(), AgentRequest{
		Mode:   AgentModePreview,
		Prompt: "buatkan data dummy mahasiswa",
	})

	if !errors.Is(err, ErrAIProvider) {
		t.Fatalf("expected ErrAIProvider, got %v", err)
	}
}

func TestDeepSeekPlannerSendsToolCatalogAndBackendContext(t *testing.T) {
	var received deepSeekChatRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{\"reply\":\"ok\",\"actions\":[],\"warnings\":[]}"}}]}`))
	}))
	defer server.Close()

	planner := NewDeepSeekPlanner("test-key", server.URL, "deepseek-test")
	planner.contextProvider = StaticAgentContextProvider("Jurusan tersedia:\n- ID 2: informatika\nNama mahasiswa duplikat:\n- reno: 2 data (NIM: 1001, 1002)")

	_, err := planner.Plan(context.Background(), AgentRequest{
		Mode:   AgentModePreview,
		Prompt: "hapus dan sisakan satu nama saja agar rapi",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	content := flattenDeepSeekMessages(received.Messages)
	if !strings.Contains(content, "cleanup_duplicate_mahasiswa_names") {
		t.Fatalf("expected tool catalog in DeepSeek request, got %q", content)
	}
	if !strings.Contains(content, "Nama mahasiswa duplikat") || !strings.Contains(content, "1002") {
		t.Fatalf("expected backend context in DeepSeek request, got %q", content)
	}
}

func TestDeepSeekPlannerSendsConversationContextForFollowUpPrompts(t *testing.T) {
	var received deepSeekChatRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{\"reply\":\"ok\",\"actions\":[],\"warnings\":[]}"}}]}`))
	}))
	defer server.Close()

	planner := NewDeepSeekPlanner("test-key", server.URL, "deepseek-test")
	planner.contextProvider = StaticAgentContextProvider("Jurusan tersedia:\n- ID 2: informatika, Sains & Teknologi, S1")

	_, err := planner.Plan(context.Background(), AgentRequest{
		Mode:                AgentModePreview,
		Prompt:              "Sistem Informasi",
		ConversationContext: "user: tambah jurusan Sistem Informasi\nagent: Silakan tentukan fakultas dan jenjangnya.\nuser: fakultas dan jenjang sama seperti jurusan informatika\nagent: Fakultas informatika adalah Sains & Teknologi dan jenjangnya S1.",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	content := flattenDeepSeekMessages(received.Messages)
	if !strings.Contains(content, "CONVERSATION CONTEXT") {
		t.Fatalf("expected conversation context section, got %q", content)
	}
	if !strings.Contains(content, "tambah jurusan Sistem Informasi") || !strings.Contains(content, "Sains & Teknologi") {
		t.Fatalf("expected prior chat details in request, got %q", content)
	}
}

func TestDeepSeekPlannerRaisesMaxTokensForFilePrompts(t *testing.T) {
	var received deepSeekChatRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{\"reply\":\"ok\",\"actions\":[],\"warnings\":[]}"}}]}`))
	}))
	defer server.Close()

	planner := NewDeepSeekPlanner("test-key", server.URL, "deepseek-test")
	_, err := planner.Plan(context.Background(), AgentRequest{
		Mode:        AgentModePreview,
		Prompt:      "masukan data mahasiswa dalam pdf ini",
		FileName:    "data-mahasiswa.pdf",
		FileContent: "NIM Nama Umur Tanggal Lahir Jurusan\nM001 Andi 20 2004-01-01 Informatika",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if received.MaxTokens < 6000 {
		t.Fatalf("expected higher max tokens for file prompt, got %d", received.MaxTokens)
	}
}

func TestDeepSeekPlannerRetriesWhenFileImportOnlyAnalyzesFile(t *testing.T) {
	requestCount := 0
	var secondRequest deepSeekChatRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		var received deepSeekChatRequest
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Fatalf("failed to decode request: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		if requestCount == 1 {
			_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{\"reply\":\"Saya analisis dulu.\",\"actions\":[{\"tool\":\"analyze_uploaded_file\",\"summary\":\"Analisa file\"}],\"warnings\":[]}"}}]}`))
			return
		}
		secondRequest = received
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{\"reply\":\"Saya siapkan import.\",\"actions\":[{\"tool\":\"bulk_create_mahasiswa\",\"summary\":\"Import data\",\"arguments\":{\"items\":[]}}],\"warnings\":[]}"}}]}`))
	}))
	defer server.Close()

	planner := NewDeepSeekPlanner("test-key", server.URL, "deepseek-test")
	plan, err := planner.Plan(context.Background(), AgentRequest{
		Mode:        AgentModePreview,
		Prompt:      "masukan data mahasiswa dalam pdf ini ke app ini",
		FileName:    "data-mahasiswa.pdf",
		FileContent: "NIM Nama Umur Tanggal Lahir Jurusan\nM001 Andi 20 2004-01-01 Informatika",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if requestCount != 2 {
		t.Fatalf("expected retry after analyze-only plan, got %d requests", requestCount)
	}
	if len(plan.Actions) != 1 || plan.Actions[0].Tool != "bulk_create_mahasiswa" {
		t.Fatalf("expected bulk_create_mahasiswa after retry, got %#v", plan.Actions)
	}
	if !strings.Contains(flattenDeepSeekMessages(secondRequest.Messages), "Jangan gunakan analyze_uploaded_file") {
		t.Fatalf("expected strict retry instruction, got %#v", secondRequest.Messages)
	}
}

func TestDeepSeekPlannerNormalizesCleanupDuplicateReplyToAvoidInventedCounts(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"choices":[{"message":{"role":"assistant","content":"{\"reply\":\"Total 21 data akan dihapus.\",\"actions\":[{\"tool\":\"cleanup_duplicate_mahasiswa_names\",\"summary\":\"Cleanup duplikat\"}],\"warnings\":[]}"}}]}`))
	}))
	defer server.Close()

	planner := NewDeepSeekPlanner("test-key", server.URL, "deepseek-test")
	planner.contextProvider = StaticAgentContextProvider("Nama mahasiswa duplikat:\n- reno: 2 data (NIM: 1001, 1002)")

	plan, err := planner.Plan(context.Background(), AgentRequest{
		Mode:   AgentModePreview,
		Prompt: "hapus dan sisakan satu nama saja agar rapi",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if strings.Contains(plan.Reply, "21") {
		t.Fatalf("expected cleanup reply to avoid AI-invented counts, got %q", plan.Reply)
	}
	if !strings.Contains(plan.Reply, "cleanup") {
		t.Fatalf("expected normalized cleanup reply, got %q", plan.Reply)
	}
}

func TestExtractJSONContentAcceptsUppercaseFenceAndAssistantText(t *testing.T) {
	content, err := extractJSONContent("Baik, ini action plan:\n```JSON\n{\"reply\":\"ok\",\"actions\":[],\"warnings\":[]}\n```")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if content != `{"reply":"ok","actions":[],"warnings":[]}` {
		t.Fatalf("unexpected extracted content: %q", content)
	}
}

func flattenDeepSeekMessages(messages []deepSeekMessage) string {
	var builder strings.Builder
	for _, message := range messages {
		builder.WriteString(message.Content)
		builder.WriteString("\n")
	}
	return builder.String()
}
