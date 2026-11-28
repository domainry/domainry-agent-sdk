package agentsdk

import (
	"context"
	"time"
)

const (
	AgentMemoryPolicyVersion = "agent-memory-v2"

	AgentMemoryCandidateDisabled = "disabled"
	AgentMemoryCandidateReview   = "review"
	AgentMemoryCandidatePersonal = "auto_personal"

	AgentMemoryStatusCandidate    = "candidate"
	AgentMemoryStatusActive       = "active"
	AgentMemoryStatusSuperseded   = "superseded"
	AgentMemoryStatusContradicted = "contradicted"
	AgentMemoryStatusExpired      = "expired"
	AgentMemoryStatusRetracted    = "retracted"

	AgentMemoryDecisionSelected = "selected"
	AgentMemoryDecisionExcluded = "excluded"

	AgentMemoryCandidateDuplicate      = "duplicate"
	AgentMemoryCandidateAutoApproved   = "auto_approved"
	AgentMemoryCandidateReviewRequired = "review_required"
	AgentMemoryCandidateNotSubmitted   = "not_submitted"
	AgentMemoryCandidateFailed         = "failed"

	AgentMemoryConsumerConversation = "conversation"
	AgentMemoryConsumerTask         = "agent_task"

	AgentMemoryPreferenceInherit            = "inherit"
	AgentMemoryPreferenceDisabled           = "disabled"
	AgentMemoryPreferenceReferenceOnly      = "reference_only"
	AgentMemoryPreferenceReferenceAndCreate = "reference_and_create"

	// Hybrid allows provider-owned vector retrieval and the framework semantic
	// ranker. Lexical is a fail-closed cost/privacy boundary: providers and the
	// framework must use only deterministic exact, lexical and recency signals.
	AgentMemoryRetrievalHybrid  = "hybrid"
	AgentMemoryRetrievalLexical = "lexical"

	AgentMemoryProviderPersonal = "personal"
	AgentMemoryProviderHistory  = "history"

	AgentMemoryMaxItems     = 32
	AgentMemoryMaxBytes     = 32 << 10
	AgentMemoryMaxRankItems = 64
	AgentMemoryMaxRankBytes = 64 << 10
	AgentMemorySummaryItems = 64
)

// AgentMemoryPolicy is the definition-owned upper bound for one Agent task.
// A request may narrow this policy (for example a temporary run that neither
// reads nor creates memory), but it cannot enable a source or write mode the
// task definition did not allow.
type AgentMemoryPolicy struct {
	ContractVersion  string   `json:"contract_version"`
	Enabled          bool     `json:"enabled"`
	ReferenceSaved   bool     `json:"reference_saved"`
	ReferenceHistory bool     `json:"reference_history"`
	ProviderKeys     []string `json:"provider_keys,omitempty"`
	RetrievalMode    string   `json:"retrieval_mode"`
	CandidateMode    string   `json:"candidate_mode"`
	MaxItems         int      `json:"max_items,omitempty"`
	MaxBytes         int      `json:"max_bytes,omitempty"`
}

// AgentMemoryPreference is the caller's per-run privacy choice. It can only
// remove capabilities from AgentMemoryPolicy. ProjectOnly also prevents a
// provider from returning data outside ProjectID. RetrievalMode may narrow a
// hybrid policy to lexical for one task run or conversation, but cannot enable
// semantic/vector retrieval when the definition policy is lexical.
type AgentMemoryPreference struct {
	Mode          string `json:"mode,omitempty"`
	RetrievalMode string `json:"retrieval_mode,omitempty"`
	ProjectOnly   bool   `json:"project_only,omitempty"`
	ProjectID     string `json:"project_id,omitempty"`
}

// EffectiveAgentMemoryRetrievalMode resolves the definition upper bound and a
// caller's optional narrowing preference. Invalid or incomplete policy values
// fail closed to lexical; request validation reports them before execution.
// Product-owned MemoryContextProvider implementations must use this helper and
// must not call embedding, vector search or semantic rank services for lexical
// requests.
func EffectiveAgentMemoryRetrievalMode(policy AgentMemoryPolicy, preference AgentMemoryPreference) string {
	if policy.RetrievalMode != AgentMemoryRetrievalHybrid || preference.RetrievalMode == AgentMemoryRetrievalLexical {
		return AgentMemoryRetrievalLexical
	}
	return AgentMemoryRetrievalHybrid
}

// MemoryContextRequest is source-neutral. Providers authorize the declared
// owner and scope themselves and return data only; a memory never grants an
// Agent permission to perform an external action.
type MemoryContextRequest struct {
	Consumer              string                `json:"consumer"`
	RuntimeID             string                `json:"runtime_id,omitempty"`
	WorkspaceID           string                `json:"workspace_id"`
	UserID                string                `json:"user_id"`
	RoleKey               string                `json:"role_key,omitempty"`
	AuthorizationRevision string                `json:"authorization_revision,omitempty"`
	ProjectID             string                `json:"project_id,omitempty"`
	ConversationID        string                `json:"conversation_id,omitempty"`
	TaskID                string                `json:"task_id,omitempty"`
	RunID                 string                `json:"run_id"`
	Query                 string                `json:"query"`
	Policy                AgentMemoryPolicy     `json:"policy"`
	Preference            AgentMemoryPreference `json:"preference"`
}

type AgentMemorySource struct {
	ProviderKey    string    `json:"provider_key"`
	SourceID       string    `json:"source_id,omitempty"`
	SourceRevision string    `json:"source_revision,omitempty"`
	Kind           string    `json:"kind,omitempty"`
	URI            string    `json:"uri,omitempty"`
	CapturedAt     time.Time `json:"captured_at,omitempty"`
}

// MemoryContextItem is the common projection injected into a model. Content
// must be bounded plain data; providers keep business payloads in their own
// stores and expose a stable source reference for later inspection.
type MemoryContextItem struct {
	ID              string            `json:"id"`
	ProviderKey     string            `json:"provider_key"`
	Revision        string            `json:"revision"`
	Kind            string            `json:"kind"`
	Scope           string            `json:"scope"`
	ScopeID         string            `json:"scope_id,omitempty"`
	Title           string            `json:"title"`
	Content         string            `json:"content"`
	AppliesTo       []string          `json:"applies_to,omitempty"`
	SupersedesID    string            `json:"supersedes_id,omitempty"`
	Status          string            `json:"status"`
	DoNotMention    bool              `json:"do_not_mention,omitempty"`
	Importance      float64           `json:"importance,omitempty"`
	Confidence      float64           `json:"confidence,omitempty"`
	Relevance       float64           `json:"relevance,omitempty"`
	RelevanceSource string            `json:"relevance_source,omitempty"`
	Uncertainty     string            `json:"uncertainty,omitempty"`
	ValidFrom       *time.Time        `json:"valid_from,omitempty"`
	ValidUntil      *time.Time        `json:"valid_until,omitempty"`
	LastVerifiedAt  *time.Time        `json:"last_verified_at,omitempty"`
	Source          AgentMemorySource `json:"source"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

// MemoryContextReceipt explains the deterministic selection decision without
// copying the memory content. ContentHash binds the receipt to the exact value
// used for a run even if the provider later updates the source.
type MemoryContextReceipt struct {
	ProviderKey string   `json:"provider_key"`
	MemoryID    string   `json:"memory_id"`
	Revision    string   `json:"revision"`
	Decision    string   `json:"decision"`
	Reasons     []string `json:"reasons"`
	Score       float64  `json:"score"`
	ContentHash string   `json:"content_hash"`
}

type MemoryContextResult struct {
	ProviderKey string                 `json:"provider_key"`
	Revision    string                 `json:"revision"`
	Items       []MemoryContextItem    `json:"items"`
	Receipts    []MemoryContextReceipt `json:"receipts,omitempty"`
}

// MemoryContextSnapshot is immutable run input. Agent persists it before the
// first model call; retries, replay and audit use the same item revisions and
// selection receipts instead of resolving memory again.
type MemoryContextSnapshot struct {
	ID          string                        `json:"id"`
	Consumer    string                        `json:"consumer"`
	QueryHash   string                        `json:"query_hash"`
	ContentHash string                        `json:"content_hash"`
	Items       []MemoryContextItem           `json:"items"`
	Receipts    []MemoryContextReceipt        `json:"receipts"`
	Ranking     *MemoryContextRankingEvidence `json:"ranking,omitempty"`
	FrozenAt    time.Time                     `json:"frozen_at"`
}

type MemoryContextRankingEvidence struct {
	Ranker         string         `json:"ranker,omitempty"`
	CandidateCount int            `json:"candidate_count"`
	ScoreCount     int            `json:"score_count"`
	ScoresHash     string         `json:"scores_hash,omitempty"`
	Usage          map[string]any `json:"usage,omitempty"`
	DegradedReason string         `json:"degraded_reason,omitempty"`
}

type AgentMemoryEvidence struct {
	SnapshotID        string                        `json:"snapshot_id"`
	ContentHash       string                        `json:"content_hash"`
	ItemCount         int                           `json:"item_count"`
	Receipts          []MemoryContextReceipt        `json:"receipts,omitempty"`
	Ranking           *MemoryContextRankingEvidence `json:"ranking,omitempty"`
	Candidates        []AgentMemoryCandidate        `json:"candidates,omitempty"`
	CandidateReceipts []AgentMemoryCandidateReceipt `json:"candidate_receipts,omitempty"`
}

// AgentMemorySummary is an owner-scoped management projection. It is derived
// from current memory records and binds every displayed statement to the exact
// memory revision that produced it; it is not an additional source of truth.
type AgentMemorySummary struct {
	Revision    string                    `json:"revision"`
	Groups      []AgentMemorySummaryGroup `json:"groups"`
	ItemCount   int                       `json:"item_count"`
	Omitted     int                       `json:"omitted"`
	GeneratedAt time.Time                 `json:"generated_at"`
}

type AgentMemorySummaryGroup struct {
	Kind  string                   `json:"kind"`
	Items []AgentMemorySummaryItem `json:"items"`
}

type AgentMemorySummaryItem struct {
	MemoryID      string            `json:"memory_id"`
	Revision      int64             `json:"revision"`
	Title         string            `json:"title"`
	Content       string            `json:"content"`
	Scope         string            `json:"scope"`
	ScopeID       string            `json:"scope_id,omitempty"`
	Status        string            `json:"status"`
	DoNotMention  bool              `json:"do_not_mention,omitempty"`
	Importance    float64           `json:"importance,omitempty"`
	Confidence    float64           `json:"confidence,omitempty"`
	Source        AgentMemorySource `json:"source"`
	LastUpdatedAt time.Time         `json:"last_updated_at"`
}

// MemoryContextProvider is implemented by personal, project-history or
// product-owned business memory sources. The Agent framework merges and
// freezes their results; providers never mutate Agent run state.
type MemoryContextProvider interface {
	ResolveMemoryContext(context.Context, MemoryContextRequest) (MemoryContextResult, error)
}

// MemoryContextProviderRegistry lets one host expose independently owned
// sources such as history, project files, connected applications and business
// knowledge without flattening their identities into one synthetic provider.
// The ordered registry is startup configuration and must remain stable while
// workers are running.
type MemoryContextProviderRegistry interface {
	MemoryContextProviders() []MemoryContextProvider
}

// MemoryContextRanker supplies semantic relevance for already authorized,
// scope-filtered candidate projections. It cannot add items, change content or
// grant access; Agent accepts only scores bound to an exact provider/id/revision.
type MemoryContextRanker interface {
	RankMemoryContext(context.Context, MemoryContextRankRequest) (MemoryContextRankResult, error)
}

type MemoryContextRankRequest struct {
	Context MemoryContextRequest `json:"context"`
	Items   []MemoryContextItem  `json:"items"`
}

type MemoryContextRankScore struct {
	ProviderKey string  `json:"provider_key"`
	MemoryID    string  `json:"memory_id"`
	Revision    string  `json:"revision"`
	Relevance   float64 `json:"relevance"`
}

type MemoryContextRankResult struct {
	Ranker string                   `json:"ranker,omitempty"`
	Usage  map[string]any           `json:"usage,omitempty"`
	Scores []MemoryContextRankScore `json:"scores"`
}

type AgentMemoryCandidate struct {
	ID             string            `json:"id"`
	Kind           string            `json:"kind"`
	Scope          string            `json:"scope"`
	ScopeID        string            `json:"scope_id,omitempty"`
	Title          string            `json:"title"`
	Content        string            `json:"content"`
	AppliesTo      []string          `json:"applies_to,omitempty"`
	Confidence     float64           `json:"confidence"`
	Source         AgentMemorySource `json:"source"`
	RequiresReview bool              `json:"requires_review"`
}

type AgentMemoryCandidateRequest struct {
	Context    MemoryContextRequest   `json:"context"`
	Candidates []AgentMemoryCandidate `json:"candidates"`
}

type AgentMemoryCandidateReceipt struct {
	CandidateID string `json:"candidate_id"`
	Disposition string `json:"disposition"`
	MemoryID    string `json:"memory_id,omitempty"`
	Revision    string `json:"revision,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

// AgentMemoryCandidateSink owns policy, deduplication, contradiction checks
// and review/approval. A model proposes candidates; it never writes durable
// memory directly.
type AgentMemoryCandidateSink interface {
	SubmitMemoryCandidates(context.Context, AgentMemoryCandidateRequest) ([]AgentMemoryCandidateReceipt, error)
}
