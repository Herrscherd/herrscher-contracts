package plugin

import (
	"encoding/json"
	"errors"
	"testing"
	"testing/fstest"

	contracts "github.com/Herrscherd/herrscher-contracts"
)

func modelCatalog(t *testing.T) fstest.MapFS {
	t.Helper()
	data, err := json.Marshal([]map[string]string{{"id": "model.desc", "other": "desc"}, {"id": "model.role", "other": "role"}})
	if err != nil {
		t.Fatalf("encode catalog: %v", err)
	}
	return fstest.MapFS{"en.json": {Data: data}}
}

func TestModelDescriptionAndRoleAreCatalogKeys(t *testing.T) {
	models := []contracts.ModelSpec{{ID: "opus", Label: "Opus", Arg: "opus", Description: "model.desc", Role: "model.role"}}
	if err := ValidateModelTexts(modelCatalog(t), models); err != nil {
		t.Fatalf("catalog keys refused: %v", err)
	}
}

func TestModelTextsAreOptional(t *testing.T) {
	models := []contracts.ModelSpec{{ID: "opus", Label: "Opus", Arg: "opus"}}
	if err := ValidateModelTexts(nil, models); err != nil {
		t.Fatalf("empty texts refused without a catalog: %v", err)
	}
}

func TestModelDescriptionRefusesHardCodedText(t *testing.T) {
	models := []contracts.ModelSpec{{ID: "opus", Label: "Opus", Arg: "opus", Description: "Le plus capable"}}
	if err := ValidateModelTexts(modelCatalog(t), models); !errors.Is(err, ErrModelText) {
		t.Fatalf("hard-coded description: got %v, want ErrModelText", err)
	}
}

func TestModelRoleRefusesAKeyAbsentFromTheCatalog(t *testing.T) {
	models := []contracts.ModelSpec{{ID: "haiku", Label: "Haiku", Arg: "haiku", Role: "model.missing"}}
	if err := ValidateModelTexts(modelCatalog(t), models); !errors.Is(err, ErrModelText) {
		t.Fatalf("missing role key: got %v, want ErrModelText", err)
	}
}

func TestModelTextWithoutACatalogIsRefused(t *testing.T) {
	models := []contracts.ModelSpec{{ID: "haiku", Label: "Haiku", Arg: "haiku", Role: "model.role"}}
	if err := ValidateModelTexts(nil, models); !errors.Is(err, ErrModelText) {
		t.Fatalf("role without catalog: got %v, want ErrModelText", err)
	}
}
