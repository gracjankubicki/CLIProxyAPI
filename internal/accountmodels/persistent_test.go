package accountmodels

import (
	"slices"
	"testing"

	codexmodels "github.com/router-for-me/CLIProxyAPI/v8/internal/client/codex/models"
	"github.com/router-for-me/CLIProxyAPI/v8/internal/registry"
)

// OpenAI returns this shape only to clients that identify as Codex 0.177 or newer.
func TestDiscoveredPersistentModeReachesCodexCatalog(t *testing.T) {
	const id = "gpt-6.3-astra"
	raw := `{"models":[{"slug":"` + id + `","context_window":272000,"max_context_window":872000,"default_reasoning_level":"medium","supported_reasoning_levels":[{"effort":"low"},{"effort":"medium"},{"effort":"ultra"},{"effort":"persistent"}],"input_modalities":["text","image","audio"],"visibility":"list","model_messages":{"persistent_instructions":"Keep working.","persistent_turn_budget":{"budget_seconds":86400,"instructions":"Use the budget.","deadline_template":"{{ deadline }}"}}}]}`
	models, err := Parse("codex", []byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	r := registry.GetGlobalRegistry()
	r.RegisterClient("persistent-test", "codex", []*registry.ModelInfo{models[0].Info("codex")})
	t.Cleanup(func() { r.UnregisterClient("persistent-test") })

	out := codexmodels.BuildResponseForClient(r.GetAvailableModels("openai"), func(string) []string { return []string{"codex"} }, true, ClientVersion)
	for _, entry := range out["models"].([]map[string]any) {
		if entry["slug"] != id {
			continue
		}
		var efforts []string
		for _, level := range entry["supported_reasoning_levels"].([]any) {
			efforts = append(efforts, level.(map[string]any)["effort"].(string))
		}
		if !slices.Equal(efforts, []string{"low", "medium", "ultra", "persistent"}) {
			t.Fatalf("efforts = %v", efforts)
		}
		t.Logf("input_modalities = %v", entry["input_modalities"])
		return
	}
	t.Fatal("model missing from Codex catalog")
}
