package agentsdk

import (
	"encoding/json"
	"strconv"
	"testing"

	toolschema "github.com/domainry/domainry-tools-sdk/schema"
)

func TestBusinessReadFilterSchemasAreClosedAndOperatorTyped(t *testing.T) {
	definitions := append(BusinessConversationTools(), BusinessRelationConversationTools()...)
	for _, definition := range definitions {
		if definition.Key != "query_records" && definition.Key != "query_related_records" {
			continue
		}
		if definition.Version != "2" {
			t.Fatalf("%s schema changed without a tool version bump: %s", definition.Key, definition.Version)
		}
		var root map[string]any
		if err := json.Unmarshal(definition.InputSchema, &root); err != nil {
			t.Fatalf("%s input schema: %v", definition.Key, err)
		}
		properties, _ := root["properties"].(map[string]any)
		filters, _ := properties["filters"].(map[string]any)
		items, _ := filters["items"].(map[string]any)
		branches, _ := items["oneOf"].([]any)
		if len(branches) != 4 {
			t.Fatalf("%s filter branches=%d, want 4: %s", definition.Key, len(branches), definition.InputSchema)
		}
		for index, raw := range branches {
			branch, _ := raw.(map[string]any)
			branchProperties, _ := branch["properties"].(map[string]any)
			value, _ := branchProperties["value"].(map[string]any)
			if branch["type"] != "object" || branch["additionalProperties"] != false || len(value) == 0 {
				t.Fatalf("%s filter branch %d is open: %#v", definition.Key, index, branch)
			}
		}
		assertNoUnconstrainedBusinessSchema(t, definition.Key, root, "$")

		compiled, err := toolschema.CompileSchema(definition.InputSchema)
		if err != nil {
			t.Fatalf("%s does not compile: %v", definition.Key, err)
		}
		prefix := `{"object_key":"account","filters":[`
		suffix := `]}`
		if definition.Key == "query_related_records" {
			prefix = `{"object_key":"account","record_id":"account-1","relation_key":"forward:owner","filters":[`
		}
		for _, filter := range []string{
			`{"field":"name","operator":"eq","value":"Acme"}`,
			`{"field":"amount","operator":"gte","value":12.5}`,
			`{"field":"active","operator":"ne","value":true}`,
			`{"field":"name","operator":"contains","value":"cm"}`,
			`{"field":"status","operator":"in","value":["open","closed"]}`,
			`{"field":"owner","operator":"is_null","value":null}`,
		} {
			if err := toolschema.ValidateJSON(compiled, []byte(prefix+filter+suffix)); err != nil {
				t.Errorf("%s rejected valid filter %s: %v", definition.Key, filter, err)
			}
		}
		for _, filter := range []string{
			`{"field":"name","operator":"eq","value":null}`,
			`{"field":"name","operator":"eq","value":{"nested":true}}`,
			`{"field":"name","operator":"contains","value":1}`,
			`{"field":"status","operator":"in","value":"open"}`,
			`{"field":"status","operator":"in","value":[]}`,
			`{"field":"owner","operator":"is_null","value":"null"}`,
			`{"field":"name","operator":"unknown","value":"Acme"}`,
			`{"field":"name","operator":"eq","value":"Acme","extra":true}`,
		} {
			if err := toolschema.ValidateJSON(compiled, []byte(prefix+filter+suffix)); err == nil {
				t.Errorf("%s accepted invalid filter %s", definition.Key, filter)
			}
		}
	}
}

func assertNoUnconstrainedBusinessSchema(t *testing.T, key string, value any, path string) {
	t.Helper()
	switch typed := value.(type) {
	case map[string]any:
		if len(typed) == 0 {
			t.Fatalf("%s has unconstrained schema at %s", key, path)
		}
		if typed["type"] == "any" {
			t.Fatalf("%s has type:any at %s", key, path)
		}
		for name, child := range typed {
			assertNoUnconstrainedBusinessSchema(t, key, child, path+"/"+name)
		}
	case []any:
		for index, child := range typed {
			assertNoUnconstrainedBusinessSchema(t, key, child, path+"/"+strconv.Itoa(index))
		}
	}
}
