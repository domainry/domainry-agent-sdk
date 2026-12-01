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
		if tool.Key == "agent_delegate" && (tool.Version != "3" || !bytes.Contains(tool.InputSchema, []byte(`"$defs"`))) {
			t.Fatalf("dynamic JSON contract was not versioned for %s: version=%s", tool.Key, tool.Version)
		}
		if tool.Key == "delegation_update" && (tool.Version != "4" || !bytes.Contains(tool.InputSchema, []byte(`"oneOf"`))) {
			t.Fatalf("delegation update action union was not versioned: version=%s schema=%s", tool.Version, tool.InputSchema)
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

func TestDelegationUpdateSchemaSeparatesControlActionsFromLifecyclePayloads(t *testing.T) {
	var definition ConversationToolDefinition
	for _, candidate := range ConversationCollaborationTools() {
		if candidate.Key == "delegation_update" {
			definition = candidate
		}
	}
	compiled, err := toolschema.CompileSchema(definition.InputSchema)
	if err != nil {
		t.Fatalf("delegation update schema does not compile: %v\n%s", err, definition.InputSchema)
	}
	for _, valid := range []string{
		`{"id":"delegation-1","update":{"expected_revision":1,"action":"pause","reason":"Pause exact work"}}`,
		`{"id":"delegation-1","update":{"expected_revision":1,"action":"cancel","reason":"User withdrew exact work"}}`,
		`{"id":"delegation-1","update":{"expected_revision":1,"action":"resume","reason":"Dependencies reviewed"}}`,
		`{"id":"delegation-1","update":{"expected_revision":1,"action":"request_changes","reason":"Missing evidence"}}`,
	} {
		if err := toolschema.ValidateJSON(compiled, []byte(valid)); err != nil {
			t.Fatalf("valid delegation update rejected: %v\n%s", err, valid)
		}
	}
	invalid := `{"id":"delegation-1","update":{"expected_revision":1,"action":"cancel","reason":"User withdrew exact work","participants":[]}}`
	if err := toolschema.ValidateJSON(compiled, []byte(invalid)); err == nil {
		t.Fatal("cancel accepted unrelated lifecycle payload")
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
	valid := `{"agent_id":"worker-1","purpose":"Inspect SAFE-42","brief":{"version":1,"goal":"Inspect SAFE-42","deliverable":"A checklist result","audience":"The manager","constraints":["SAFE-42 only"],"completion_conditions":["Return one result"],"assumptions":[],"explicit_fields":["goal","constraints","completion_conditions"]},"input":"Inspect only SAFE-42","budget":{"max_steps":4,"max_tool_calls":6,"max_output_bytes":8192,"timeout_seconds":300}}`
	if err := toolschema.ValidateJSON(compiled, []byte(valid)); err != nil {
		t.Fatalf("valid bounded delegation rejected: %v", err)
	}
	for name, invalid := range map[string]string{
		"brief provenance value":    strings.Replace(valid, `"explicit_fields":["goal","constraints","completion_conditions"]`, `"explicit_fields":["SAFE-42"]`, 1),
		"redundant inferred fields": strings.Replace(valid, `"explicit_fields":["goal","constraints","completion_conditions"]`, `"explicit_fields":["goal","constraints","completion_conditions"],"inferred_fields":["deliverable","audience","assumptions"]`, 1),
		"deployment output limit":   strings.Replace(valid, `"max_output_bytes":8192`, `"max_output_bytes":20000`, 1),
	} {
		if err := toolschema.ValidateJSON(compiled, []byte(invalid)); err == nil {
			t.Errorf("%s was accepted by the model-facing schema", name)
		}
	}
	if _, err := ConversationCollaborationToolsForTaskBudget(ConversationTaskBudget{MaxSteps: 4, MaxToolCalls: 6, MaxOutputBytes: 128, TimeoutSeconds: 300}); err == nil {
		t.Fatal("an impossible deployment task budget produced a collaboration catalog")
	}
}

func TestCollaborationToolPermissionIdentityAcceptsOnlyCanonicalBudgetSpecialization(t *testing.T) {
	limits := ConversationTaskBudget{MaxSteps: 4, MaxToolCalls: 6, MaxOutputBytes: 8192, TimeoutSeconds: 300}
	definitions, err := ConversationCollaborationToolsForTaskBudget(limits)
	if err != nil {
		t.Fatal(err)
	}
	for _, definition := range definitions {
		identity, ok := ConversationCollaborationToolPermissionIdentity(definition)
		if !ok || identity.Key != definition.Key {
			t.Fatalf("canonical runtime definition lost permission identity: %s", definition.Key)
		}
		if definition.Key == "agent_delegate" && bytes.Equal(identity.InputSchema, definition.InputSchema) {
			t.Fatal("bounded execution schema replaced the stable permission identity")
		}
	}

	var delegation ConversationToolDefinition
	for _, definition := range definitions {
		if definition.Key == "agent_delegate" {
			delegation = definition
		}
	}
	for name, mutate := range map[string]func(ConversationToolDefinition) ConversationToolDefinition{
		"widened budget": func(value ConversationToolDefinition) ConversationToolDefinition {
			value.InputSchema = bytes.Replace(value.InputSchema, []byte(`"max_steps":{"maximum":4`), []byte(`"max_steps":{"maximum":33`), 1)
			return value
		},
		"changed action": func(value ConversationToolDefinition) ConversationToolDefinition {
			value.ActionKey = "agent.conversation_tools.other"
			return value
		},
		"changed effect": func(value ConversationToolDefinition) ConversationToolDefinition {
			value.Effect = "read"
			return value
		},
		"changed output": func(value ConversationToolDefinition) ConversationToolDefinition {
			value.OutputSchema = json.RawMessage(`{"type":"string"}`)
			return value
		},
	} {
		if _, ok := ConversationCollaborationToolPermissionIdentity(mutate(delegation)); ok {
			t.Errorf("%s retained collaboration permission identity", name)
		}
	}
	if _, ok := ConversationCollaborationToolPermissionIdentity(ConversationToolDefinition{Key: "unknown"}); ok {
		t.Fatal("unknown tool gained collaboration permission identity")
	}
}
