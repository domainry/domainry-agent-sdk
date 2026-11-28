package agentsdk

import "testing"

func TestEffectiveAgentMemoryRetrievalModeFailsClosedAndAllowsNarrowing(t *testing.T) {
	tests := []struct {
		name       string
		policy     string
		preference string
		want       string
	}{
		{name: "hybrid inherited", policy: AgentMemoryRetrievalHybrid, want: AgentMemoryRetrievalHybrid},
		{name: "hybrid narrowed", policy: AgentMemoryRetrievalHybrid, preference: AgentMemoryRetrievalLexical, want: AgentMemoryRetrievalLexical},
		{name: "lexical inherited", policy: AgentMemoryRetrievalLexical, want: AgentMemoryRetrievalLexical},
		{name: "lexical cannot be widened", policy: AgentMemoryRetrievalLexical, preference: AgentMemoryRetrievalHybrid, want: AgentMemoryRetrievalLexical},
		{name: "missing policy fails closed", want: AgentMemoryRetrievalLexical},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := EffectiveAgentMemoryRetrievalMode(
				AgentMemoryPolicy{RetrievalMode: test.policy},
				AgentMemoryPreference{RetrievalMode: test.preference},
			)
			if got != test.want {
				t.Fatalf("mode=%q want=%q", got, test.want)
			}
		})
	}
}
