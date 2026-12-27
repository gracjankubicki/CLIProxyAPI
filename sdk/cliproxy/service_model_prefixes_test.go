package cliproxy

import (
	"testing"

	"github.com/router-for-me/CLIProxyAPI/v8/sdk/cliproxy/modelcatalog/publication"
)

func TestApplyModelPrefixesKeepsPrefixRequiredModelsAccountSpecific(t *testing.T) {
	models := []*ModelInfo{
		{ID: "shared-model"},
		{ID: "account-specific-model", RequireModelPrefix: true},
	}

	out := publication.ApplyModelPrefixes(models, "account-1", false)
	got := make(map[string]struct{}, len(out))
	for _, model := range out {
		if model != nil {
			got[model.ID] = struct{}{}
		}
	}

	for _, want := range []string{"shared-model", "account-1/shared-model", "account-1/account-specific-model"} {
		if _, ok := got[want]; !ok {
			t.Fatalf("publication.ApplyModelPrefixes() IDs = %v, want %q", got, want)
		}
	}
	if _, ok := got["account-specific-model"]; ok {
		t.Fatalf("publication.ApplyModelPrefixes() exposed prefix-required model without an account prefix: %v", got)
	}
}

func TestApplyModelPrefixesHidesPrefixRequiredModelsWithoutAccountPrefix(t *testing.T) {
	models := []*ModelInfo{
		{ID: "shared-model"},
		{ID: "account-specific-model", RequireModelPrefix: true},
	}

	out := publication.ApplyModelPrefixes(models, "", false)
	if len(out) != 1 || out[0] == nil || out[0].ID != "shared-model" {
		t.Fatalf("publication.ApplyModelPrefixes() without account prefix = %#v, want only shared-model", out)
	}
}
