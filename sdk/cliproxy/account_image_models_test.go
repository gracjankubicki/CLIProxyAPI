package cliproxy

import "testing"

func TestDiscoveredCodexModelsKeepImageEndpoints(t *testing.T) {
	models := withDiscoveredImageModels("codex", []*ModelInfo{{ID: "gpt-6-luna"}, {ID: "gpt-image-1.5"}})
	count := map[string]int{}
	for _, model := range models {
		count[model.ID]++
	}
	// Codex requests gpt-image-2 from its image generation tool.
	if count["gpt-image-2"] != 1 || count["gpt-image-1.5"] != 1 || count["gpt-6-luna"] != 1 {
		t.Fatalf("models = %v", count)
	}
	if count["gpt-6-astra"] != 0 {
		t.Fatal("chat model added without account discovery")
	}
	if got := withDiscoveredImageModels("claude", nil); len(got) != 0 {
		t.Fatalf("claude models = %v", got)
	}
}
