package services

import (
	"strings"
	"testing"
)

func TestDefaultAgentToolCatalogDocumentsWhitelistedTools(t *testing.T) {
	catalog := DefaultAgentToolCatalog()

	if len(catalog.Tools) == 0 {
		t.Fatal("expected default agent tool catalog")
	}
	assertCatalogHasTool(t, catalog, "create_mahasiswa", "nim")
	assertCatalogHasTool(t, catalog, "delete_mahasiswa", "nim")
	assertCatalogHasTool(t, catalog, "bulk_delete_mahasiswa", "confirm_all")
	assertCatalogHasTool(t, catalog, "find_duplicate_mahasiswa_names", "")
	assertCatalogHasTool(t, catalog, "cleanup_duplicate_mahasiswa_names", "")
}

func TestAgentSystemPromptUsesRenderedToolCatalog(t *testing.T) {
	prompt := agentSystemPrompt(DefaultAgentToolCatalog())

	if !strings.Contains(prompt, "TOOL CATALOG") {
		t.Fatalf("expected system prompt to include tool catalog, got %q", prompt)
	}
	if !strings.Contains(prompt, "cleanup_duplicate_mahasiswa_names") {
		t.Fatalf("expected duplicate cleanup tool documented in prompt, got %q", prompt)
	}
	if !strings.Contains(prompt, "reply wajib mencantumkan nama, total data, dan NIM") {
		t.Fatalf("expected grounded duplicate lookup instruction in prompt, got %q", prompt)
	}
	if !strings.Contains(prompt, "JSON valid tanpa markdown") {
		t.Fatalf("expected strict JSON instruction in prompt, got %q", prompt)
	}
}

func assertCatalogHasTool(t *testing.T, catalog AgentToolCatalog, name string, requiredField string) {
	t.Helper()
	for _, tool := range catalog.Tools {
		if tool.Name != name {
			continue
		}
		if requiredField == "" {
			return
		}
		for _, field := range tool.RequiredArguments {
			if field == requiredField {
				return
			}
		}
		t.Fatalf("expected tool %s to require %s", name, requiredField)
	}
	t.Fatalf("expected catalog to contain tool %s", name)
}
