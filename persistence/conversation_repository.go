package persistence

import (
	"context"
	"encoding/json"
	"time"

	agentsdk "github.com/domainry/domainry-agent-sdk"
)

// ConversationDeletionRepository is the optional durable owner-operation port.
// A host can replay the same request after a crash between domain owners.
type ConversationDeletionRepository interface {
	DeleteForRequest(context.Context, string, string, int64, agentsdk.ConversationAuthority) (json.RawMessage, error)
}

// ConversationCapacityRepository is an optional owner port configured before
// workers start. Implementations serialize workspace admission and keep all
// quota decisions inside the transaction that changes queue state.
type ConversationCapacityRepository interface {
	ConfigureConversationExecutionLimits(agentsdk.ConversationExecutionLimits) error
	ConversationExecutionCapacity(context.Context, agentsdk.ConversationAuthority) (agentsdk.ConversationExecutionCapacity, error)
}

type ConversationClaim struct {
	Authority    agentsdk.ConversationAuthority
	Run          agentsdk.ConversationRun
	Owner        string
	Fence        int64
	ExpiresAt    time.Time
	TraceContext json.RawMessage
	EligibleAt   time.Time
}

// Repository methods are atomic owner operations, not a remote mutation bridge
// into Runtime business transactions. All rows include the runtime/workspace/user scope.
type ConversationRepository interface {
	Ready(context.Context) error
	Create(context.Context, agentsdk.ConversationCreate, agentsdk.ConversationAuthority) (agentsdk.Conversation, error)
	List(context.Context, agentsdk.ConversationQuery, agentsdk.ConversationAuthority) (agentsdk.ConversationPage, error)
	Get(context.Context, string, agentsdk.ConversationAuthority) (agentsdk.Conversation, error)
	Update(context.Context, string, agentsdk.ConversationUpdate, agentsdk.ConversationAuthority) (agentsdk.Conversation, error)
	Delete(context.Context, string, int64, agentsdk.ConversationAuthority) error
	Enqueue(context.Context, string, agentsdk.ConversationSend, agentsdk.ConversationAuthority) (agentsdk.ConversationRun, error)
	Messages(context.Context, string, agentsdk.ConversationMessageQuery, agentsdk.ConversationAuthority) (agentsdk.ConversationMessagePage, error)
	History(context.Context, string, int64, int64, int, agentsdk.ConversationAuthority) ([]agentsdk.ConversationMessage, error)
	Run(context.Context, string, string, agentsdk.ConversationAuthority) (agentsdk.ConversationRun, error)
	Events(context.Context, string, string, int64, int, agentsdk.ConversationAuthority) (agentsdk.ConversationEventPage, error)
	Cancel(context.Context, string, string, agentsdk.ConversationAuthority) (agentsdk.ConversationRun, error)
	Resume(context.Context, string, string, agentsdk.ConversationAuthority) (agentsdk.ConversationRun, error)
	Claim(context.Context, string, string, time.Duration) (ConversationClaim, bool, error)
	Heartbeat(context.Context, ConversationClaim, time.Duration) (bool, error)
	Finish(context.Context, ConversationClaim, agentsdk.ConversationModelResult, string) error
	AppendEvent(context.Context, ConversationClaim, string, map[string]any) error
	// Offset is a UTF-8 byte offset within the current attempt. A retry of an
	// already committed identical delta is idempotent; another attempt is fenced.
	AppendDelta(context.Context, ConversationClaim, int, string) error
	Summary(context.Context, string, agentsdk.ConversationAuthority) (agentsdk.ConversationSummary, error)
	SaveSummary(context.Context, ConversationClaim, agentsdk.ConversationSummary) error
	ModelInput(context.Context, ConversationClaim, *agentsdk.ConversationModelRequest) (agentsdk.ConversationModelRequest, bool, error)
	Memories(context.Context, agentsdk.ConversationAuthority) ([]agentsdk.ConversationMemory, error)
	WriteMemory(context.Context, agentsdk.ConversationMemoryWrite, agentsdk.ConversationAuthority) (agentsdk.ConversationMemory, error)
	DeleteMemory(context.Context, string, int64, agentsdk.ConversationAuthority) error
}

// ConversationMemoryHistoryRepository exposes a bounded owner-scoped
// candidate pool for semantic memory ranking. User and assistant turns are
// both evidence: assistant turns may contain facts established or transformed
// during an earlier conversation. This is not a general history browsing API.
type ConversationMemoryHistoryRepository interface {
	RecentMemoryHistory(context.Context, string, int, agentsdk.ConversationAuthority) ([]agentsdk.ConversationHistoryHit, error)
}

// ConversationMemoryEvidenceRepository completes the post-response candidate
// delivery receipt without reopening or rewriting the completed answer.
type ConversationMemoryEvidenceRepository interface {
	RecordConversationMemoryCandidateReceipts(context.Context, string, string, []agentsdk.AgentMemoryCandidateReceipt, agentsdk.ConversationAuthority) (agentsdk.ConversationRun, error)
}

type ConversationMemoryCandidateDelivery struct {
	Run       agentsdk.ConversationRun
	Authority agentsdk.ConversationAuthority
}

// ConversationMemoryCandidateRecoveryRepository discovers only runs whose
// response and candidate proposals committed but whose idempotent candidate
// sinks have not yet produced terminal receipts.
type ConversationMemoryCandidateRecoveryRepository interface {
	PendingConversationMemoryCandidateDeliveries(context.Context, string, int) ([]ConversationMemoryCandidateDelivery, error)
}
