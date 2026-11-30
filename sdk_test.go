package agentsdk

import (
	"bytes"
	"context"
	"encoding/json"
	"testing"
)

func TestDescriptorAndApplicationValidation(t *testing.T) {
	if err := (ApplicationRef{}).Validate(); err == nil {
		t.Fatal("empty application accepted")
	}
	for _, mode := range []DeploymentMode{DeploymentModeModule, DeploymentModeSaaS} {
		descriptor := Descriptor{ProtocolVersion: ProtocolVersionV2, Mode: mode, Capabilities: []string{CapabilityTaskStart, CapabilityTaskPoll, CapabilityTaskCancel, CapabilityInteractiveRun, CapabilityLifecycleExecute}}
		if err := descriptor.Validate(); err != nil {
			t.Fatal(err)
		}
		if !descriptor.HasCapability(CapabilityLifecycleExecute) {
			t.Fatal("lifecycle capability was not disclosed")
		}
	}
	if err := (Descriptor{ProtocolVersion: "old", Mode: DeploymentModeModule}).Validate(); err == nil {
		t.Fatal("old protocol accepted")
	}
}

func TestServiceActionAuthorizationIsExactAndAudienceBound(t *testing.T) {
	ctx := WithAuthorizedServiceAction(t.Context(), ActionAgentTaskExecutionStart, AgentRuntimeServiceAudience)
	if !HasAuthorizedServiceAction(ctx, ActionAgentTaskExecutionStart, AgentRuntimeServiceAudience) {
		t.Fatal("exact service Action evidence was rejected")
	}
	if HasAuthorizedServiceAction(ctx, ActionAgentTaskExecutionPoll, AgentRuntimeServiceAudience) {
		t.Fatal("Start service Action authorized Poll")
	}
	if HasAuthorizedServiceAction(ctx, ActionAgentTaskExecutionStart, "other-runtime") {
		t.Fatal("service Action escaped its audience")
	}
	if HasAuthorizedServiceAction(context.Background(), ActionAgentTaskExecutionStart, AgentRuntimeServiceAudience) {
		t.Fatal("missing service Action evidence was accepted")
	}
}

func TestDescriptorSupportsIndependentConversationCapabilities(t *testing.T) {
	for _, capabilities := range [][]string{
		{CapabilityConversationV1},
		{CapabilityConversationV1, CapabilityConversationStreamV1},
		{CapabilityInteractiveRun},
		{CapabilityTaskStart, CapabilityTaskPoll, CapabilityTaskCancel},
	} {
		descriptor := Descriptor{ProtocolVersion: ProtocolVersionV2, Mode: DeploymentModeSaaS, Capabilities: capabilities}
		if err := descriptor.Validate(); err != nil {
			t.Fatalf("valid capability subset %v: %v", capabilities, err)
		}
	}
	for _, capabilities := range [][]string{
		{}, {CapabilityConversationStreamV1}, {CapabilityTaskPoll},
		{CapabilityTaskStart, CapabilityTaskCancel},
		{CapabilityConversationV1, CapabilityTaskStart},
		{CapabilityInteractiveRun, CapabilityConversationStreamV1},
	} {
		descriptor := Descriptor{ProtocolVersion: ProtocolVersionV2, Mode: DeploymentModeSaaS, Capabilities: capabilities}
		if err := descriptor.Validate(); err == nil {
			t.Fatalf("invalid capability dependencies accepted: %v", capabilities)
		}
	}
}

func TestConversationRunMetricsPublishHumanInterventions(t *testing.T) {
	raw, err := json.Marshal(ConversationRunMetrics{HumanInterventions: 2})
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Contains(raw, []byte(`"human_interventions":2`)) {
		t.Fatalf("conversation metrics omitted durable human interventions: %s", raw)
	}
}
