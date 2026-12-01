package agentsdk

import (
	"encoding/json"
	"testing"

	toolschema "github.com/domainry/domainry-tools-sdk/schema"
)

func TestToolJSONSchemaUsesExplicitRecursiveJSONValues(t *testing.T) {
	type envelope struct {
		Data   json.RawMessage `json:"data"`
		Values map[string]any  `json:"values"`
	}
	raw, err := json.Marshal(toolJSONSchemaForGoValue(envelope{}))
	if err != nil {
		t.Fatal(err)
	}
	compiled, err := toolschema.CompileSchema(raw)
	if err != nil {
		t.Fatalf("recursive JSON value schema does not compile: %v\n%s", err, raw)
	}
	for _, input := range []string{
		`{"data":null,"values":{}}`,
		`{"data":{"nested":[true,1,"text",null]},"values":{"array":[{"deep":2}]}}`,
	} {
		if err := toolschema.ValidateJSON(compiled, []byte(input)); err != nil {
			t.Errorf("explicit JSON value schema rejected %s: %v", input, err)
		}
	}
	if err := toolschema.ValidateJSON(compiled, []byte(`{"data":{"nested":[]},"values":{},"extra":true}`)); err == nil {
		t.Fatal("closed envelope accepted an undeclared field")
	}
}
