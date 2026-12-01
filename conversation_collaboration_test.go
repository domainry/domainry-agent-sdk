package agentsdk

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	toolschema "github.com/domainry/domainry-tools-sdk/schema"
)

func TestDependencySourceReaderKeepsSavedVersionOneAndExposesOnlyCurrentSchema(t *testing.T) {
	for _, version := range []string{"1", "2"} {
		definition, found := ConversationDelegationSourceReadDefinition(version)
		if !found || definition.Version != version {
			t.Fatal("missing source reader definition", version)
		}
		var schema struct {
			Properties map[string]json.RawMessage `json:"properties"`
			Required   []string                   `json:"required"`
		}
		if err := json.Unmarshal(definition.InputSchema, &schema); err != nil {
			t.Fatal(err)
		}
		if _, present := schema.Properties["dependency_id"]; present != (version == "2") {
			t.Fatal("saved and current argument schemas were confused", version)
		}
		for _, required := range schema.Required {
			if required == "dependency_id" {
				t.Fatal("direct admitted source reading requires an upstream dependency")
			}
		}
		definition.InputSchema[0] = '!'
		fresh, _ := ConversationDelegationSourceReadDefinition(version)
		if !json.Valid(fresh.InputSchema) {
			t.Fatal("source reader definition mutation reached shared catalog", version)
		}
	}
	if _, found := ConversationDelegationSourceReadDefinition("unknown"); found {
		t.Fatal("unknown source reader version became trusted provenance")
	}
	for _, definition := range ConversationCollaborationTools() {
		if definition.Key == "delegation_source_read" && definition.Version != "2" {
			t.Fatal("legacy provenance definition was exposed for new model invocation")
		}
	}
}

func TestCollaborationToolsPreserveSourceReferencesAndOwnTheirSchemas(t *testing.T) {
	first := ConversationCollaborationTools()
	if len(first) != 11 {
		t.Fatal("incomplete peer protocol")
	}
	for _, tool := range first {
		if bytes.Contains(tool.InputSchema, []byte(`"client_id"`)) || bytes.Contains(tool.InputSchema, []byte(`"ToolRequest"`)) {
			t.Fatalf("server identity exposed: %s", tool.Key)
		}
		if tool.Key == "delegation_update" && !bytes.Contains(tool.InputSchema, []byte(`"conversation_id"`)) {
			t.Fatal("delivery evidence lost its conversation reference")
		}
		if bytes.Contains(tool.InputSchema, []byte(`:{}`)) || bytes.Contains(tool.InputSchema, []byte(`"type":"any"`)) {
			t.Fatalf("model-facing collaboration schema is unconstrained: %s %s", tool.Key, tool.InputSchema)
		}
		if (tool.Key == "agent_delegate" || tool.Key == "delegation_update") && (tool.Version != "2" || !bytes.Contains(tool.InputSchema, []byte(`"$defs"`))) {
			t.Fatalf("dynamic JSON contract was not versioned for %s: version=%s", tool.Key, tool.Version)
		}
	}
	original := append([]byte(nil), first[1].InputSchema...)
	first[1].InputSchema[0] = '!'
	first[1].Description = "changed"
	next := ConversationCollaborationTools()
	if !bytes.Equal(next[1].InputSchema, original) || next[1].Description == "changed" {
		t.Fatal("caller mutated the trusted cached protocol")
	}
	for _, call := range []ConversationToolCall{{Name: "agent_delegate"}, {Name: "delegation_update", Arguments: `{"update":{"action":"accept_delivery"}}`}, {Name: "delegation_update", Arguments: `{"update":{"action":"resume"}}`}} {
		if ConversationPeerCommunication(call) {
			t.Fatal("management action gained communication scope", call)
		}
	}
	if !ConversationPeerCommunication(ConversationToolCall{Name: "agent_message"}) || !ConversationPeerCommunication(ConversationToolCall{Name: "delegation_update", Arguments: `{"update":{"action":"deliver"}}`}) {
		t.Fatal("accepted communication requires unrelated management scope")
	}
}

func TestDelegationToolSchemaMatchesBriefAndDeploymentBudgetValidation(t *testing.T) {
	limits := ConversationTaskBudget{MaxSteps: 4, MaxToolCalls: 6, MaxOutputBytes: 8192, TimeoutSeconds: 300}
	tools, err := ConversationCollaborationToolsForTaskBudget(limits)
	if err != nil {
		t.Fatal(err)
	}
	var definition ConversationToolDefinition
	for _, candidate := range tools {
		if candidate.Key == "agent_delegate" {
			definition = candidate
		}
	}
	compiled, err := toolschema.CompileSchema(definition.InputSchema)
	if err != nil {
		t.Fatalf("bounded delegation schema does not compile: %v\n%s", err, definition.InputSchema)
	}
	valid := `{"agent_id":"worker-1","purpose":"Inspect SAFE-42","brief":{"version":1,"goal":"Inspect SAFE-42","deliverable":"A checklist result","audience":"The manager","constraints":["SAFE-42 only"],"completion_conditions":["Return one result"],"assumptions":[],"explicit_fields":["goal","constraints","completion_conditions"],"inferred_fields":["deliverable","audience","assumptions"]},"input":"Inspect only SAFE-42","budget":{"max_steps":4,"max_tool_calls":6,"max_output_bytes":8192,"timeout_seconds":300}}`
	if err := toolschema.ValidateJSON(compiled, []byte(valid)); err != nil {
		t.Fatalf("valid bounded delegation rejected: %v", err)
	}
	for name, invalid := range map[string]string{
		"brief provenance value":  strings.Replace(valid, `"explicit_fields":["goal","constraints","completion_conditions"]`, `"explicit_fields":["SAFE-42"]`, 1),
		"deployment output limit": strings.Replace(valid, `"max_output_bytes":8192`, `"max_output_bytes":20000`, 1),
	} {
		if err := toolschema.ValidateJSON(compiled, []byte(invalid)); err == nil {
			t.Errorf("%s was accepted by the model-facing schema", name)
		}
	}
	if _, err := ConversationCollaborationToolsForTaskBudget(ConversationTaskBudget{MaxSteps: 4, MaxToolCalls: 6, MaxOutputBytes: 128, TimeoutSeconds: 300}); err == nil {
		t.Fatal("an impossible deployment task budget produced a collaboration catalog")
	}
}
