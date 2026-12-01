package agentsdk

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestAgentContractsStrictDecodeRejectsSemanticAndStructuralEscalation(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		out  any
		want string
	}{
		{name: "identity mode", raw: `{"mode":"root"}`, out: &AgentTaskIdentity{}, want: "unsupported Agent Task identity mode"},
		{name: "identity privilege field", raw: `{"mode":"inherit","role_key":"admin"}`, out: &AgentTaskIdentity{}, want: "unknown field"},
		{name: "side effect mode", raw: `{"side_effect_mode":"direct_write","allowed_outcomes":["success"]}`, out: &AgentTaskDefinition{}, want: "unsupported Agent Task side_effect_mode"},
		{name: "outcome", raw: `{"side_effect_mode":"analysis_only","allowed_outcomes":["admin"]}`, out: &AgentTaskDefinition{}, want: "unsupported Agent Task outcome"},
		{name: "task privilege field", raw: `{"side_effect_mode":"analysis_only","allowed_outcomes":["success"],"run_as":"admin"}`, out: &AgentTaskDefinition{}, want: "unknown field"},
		{name: "context hint", raw: `{"allowed_hint_fields":["principal"]}`, out: &GlobalAgentContextContract{}, want: "unsupported Global Agent context hint"},
		{name: "context privilege field", raw: `{"allowed_hint_fields":["route_key"],"workspace_id":"other"}`, out: &GlobalAgentContextContract{}, want: "unknown field"},
		{name: "route type", raw: `{"allowed_route_types":["admin"]}`, out: &AgentRoutingContract{}, want: "unsupported Agent route type"},
		{name: "routing privilege field", raw: `{"allowed_route_types":["agent_task"],"allowed_roles":["admin"]}`, out: &AgentRoutingContract{}, want: "unknown field"},
		{name: "handoff route", raw: `{"route_type":"interactive_query"}`, out: &InteractiveAgentHandoff{}, want: "unsupported durable handoff route_type"},
		{name: "handoff privilege field", raw: `{"route_type":"agent_task","run_as":"admin"}`, out: &InteractiveAgentHandoff{}, want: "unknown field"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := json.Unmarshal([]byte(test.raw), test.out)
			if err == nil || !strings.Contains(err.Error(), test.want) {
				t.Fatalf("error = %v, want substring %q", err, test.want)
			}
		})
	}
}

func TestAgentContractsStrictDecodeAcceptsPublishedValues(t *testing.T) {
	for _, test := range []struct {
		raw string
		out any
	}{
		{raw: `{"mode":"inherit"}`, out: &AgentTaskIdentity{}},
		{raw: `{"side_effect_mode":"analysis_only","allowed_outcomes":["success","error"]}`, out: &AgentTaskDefinition{}},
		{raw: `{"allowed_hint_fields":["route_key","record_id"]}`, out: &GlobalAgentContextContract{}},
		{raw: `{"allowed_route_types":["interactive_query","agent_task","workflow","proposal"]}`, out: &AgentRoutingContract{}},
		{raw: `{"route_type":"workflow"}`, out: &InteractiveAgentHandoff{}},
	} {
		if err := json.Unmarshal([]byte(test.raw), test.out); err != nil {
			t.Fatalf("published Agent contract rejected for %s: %v", test.raw, err)
		}
	}
}

func TestBusinessCatalogDescriptionShortCircuitsDeniedReadDiscovery(t *testing.T) {
	tools := BusinessConversationTools()
	if len(tools) == 0 || tools[0].Key != "business_catalog" {
		t.Fatalf("first business tool = %+v, want business_catalog", tools)
	}
	description := tools[0].Description
	for _, required := range []string{
		"exact keys, readable fields, and input schemas supplied by context or a route candidate",
		"query only missing catalog detail",
		"advertised proposal route already binds its action and schema",
		"never rediscover them",
		"Validate only missing source object or record fields",
		"requested object or field is absent",
		"absence is the access boundary: deny directly",
		"do not enumerate actions or workflows to log, explain, or bypass the denied read",
	} {
		if !strings.Contains(description, required) {
			t.Fatalf("business_catalog description is missing access-boundary rule %q: %q", required, description)
		}
	}
	if len(description) > 1_400 {
		t.Fatalf("business_catalog description is %d bytes, want at most 1400", len(description))
	}
	var queryDescription, getDescription string
	for _, tool := range tools {
		switch tool.Key {
		case "query_records":
			queryDescription = tool.Description
		case "get_record":
			getDescription = tool.Description
		}
	}
	for _, required := range []string{"business reference, external key, code, or name", "no actual opaque record_id", "uniquely matches", "do not call get_record only to repeat the same read"} {
		if !strings.Contains(queryDescription, required) {
			t.Fatalf("query_records description is missing convergence rule %q: %q", required, queryDescription)
		}
	}
	for _, required := range []string{"actual opaque record_id returned by trusted host context or a prior tool result", "user-facing reference, external key, code, or name is not a record_id", "never trial-call get_record", "use query_records instead"} {
		if !strings.Contains(getDescription, required) {
			t.Fatalf("get_record description is missing identifier-boundary rule %q: %q", required, getDescription)
		}
	}
}

func TestRouteCandidatePublishesAuthorizedSchemaHints(t *testing.T) {
	raw, err := json.Marshal(RouteCandidate{
		RouteType: AgentRouteProposal, TargetKey: "quota.topup", ObjectKey: "quota_account",
		ReadableFields: []string{"account", "limit"},
		InputSchema:    map[string]any{"type": "object", "properties": map[string]any{"amount": map[string]any{"type": "integer"}}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) > AgentRouteCandidateMaxBytes {
		t.Fatalf("route candidate is %d bytes, want at most %d", len(raw), AgentRouteCandidateMaxBytes)
	}
	text := string(raw)
	for _, required := range []string{`"object_key":"quota_account"`, `"readable_fields":["account","limit"]`, `"input_schema":{"properties"`} {
		if !strings.Contains(text, required) {
			t.Fatalf("route candidate is missing %s: %s", required, text)
		}
	}
}

func TestInteractiveRequestPublishesCurrentReadableFields(t *testing.T) {
	raw, err := json.Marshal(InteractiveRequest{
		Context:        GlobalContext{ObjectKey: "change_request"},
		ReadableFields: []string{"approval_status", "evidence_id", "reference"},
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, required := range []string{`"object_key":"change_request"`, `"readable_fields":["approval_status","evidence_id","reference"]`} {
		if !strings.Contains(string(raw), required) {
			t.Fatalf("interactive request is missing %s: %s", required, raw)
		}
	}
}
