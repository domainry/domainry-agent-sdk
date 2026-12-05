package agentsdk

import (
	"context"
	"time"

	toolsdk "github.com/domainry/domainry-tools-sdk"
)

// Conversation is the durable chat capability, with an optional execution port. It is independent of
// InteractiveRunner (one-shot business routing) and TaskRunner (background work).
const CapabilityConversationV1 = "conversation.v1"
const CapabilityConversationStreamV1 = "conversation.stream.v1"

const (
	ConversationTitleOriginUnset     = "unset"
	ConversationTitleOriginGenerated = "generated"
	ConversationTitleOriginUser      = "user"

	ConversationTitleStatusPending = "pending"
	ConversationTitleStatusReady   = "ready"
	ConversationTitleStatusFailed  = "failed"

	ConversationCompactionKindHistorySummary   = "history_summary"
	ConversationCompactionKindHistoryRebuild   = "history_rebuild"
	ConversationCompactionKindExecutionContext = "execution_context"
)

// ConversationAuthority is the single authenticated Enterprise scope shared
// by conversation and tool boundaries. The pinned Tools SDK contract is
// Tenant-only; it contains no Workspace compatibility field.
type ConversationAuthority = toolsdk.Authority

type Conversation struct {
	Fork             *ConversationForkOrigin     `json:"fork,omitempty"`
	Binding          *ConversationProductBinding `json:"binding,omitempty"`
	DelegationID     string                      `json:"delegation_id,omitempty"`
	AgentID          string                      `json:"agent_id,omitempty"`
	ID               string                      `json:"id"`
	Title            string                      `json:"title"`
	TitleOrigin      string                      `json:"title_origin"`
	TitleStatus      string                      `json:"title_status"`
	RuntimeID        string                      `json:"runtime_id"`
	TenantID         string                      `json:"tenant_id"`
	UserID           string                      `json:"user_id"`
	Archived         bool                        `json:"archived"`
	MemoryEnabled    bool                        `json:"memory_enabled"`
	MemoryPreference AgentMemoryPreference       `json:"memory_preference,omitzero"`
	LastSeq          int64                       `json:"last_seq"`
	ActiveRunID      string                      `json:"active_run_id,omitempty"`
	SummaryID        string                      `json:"summary_id,omitempty"`
	Revision         int64                       `json:"revision"`
	CreatedAt        time.Time                   `json:"created_at"`
	UpdatedAt        time.Time                   `json:"updated_at"`
}

// ConversationProductBinding is a deployment-defined stable product location. Kind
// and Key are opaque to Agent; omitting Binding keeps ordinary conversations
// unbound. One owner has at most one conversation for a binding.
type ConversationProductBinding struct {
	Kind string `json:"kind"`
	Key  string `json:"key"`
}

// Generation identifies one public model response, independently of subsequent
// tools, model steps and retries. Only its own in-flight text may be appended.
type ConversationMessageGeneration struct {
	Step         int    `json:"step"`
	RunAttempt   int    `json:"run_attempt"`
	ModelAttempt int    `json:"model_attempt"`
	Status       string `json:"status"` // generating, completed, interrupted
}

type ConversationMessage struct {
	Generation       *ConversationMessageGeneration `json:"generation,omitempty"`
	PeerEvent        *ConversationPeerEvent         `json:"peer_event,omitempty"`
	Citations        []ConversationCitation         `json:"citations,omitempty"`    // current, authorized read projection
	AccessError      string                         `json:"access_error,omitempty"` // read projection; original content is retained internally
	InteractionID    string                         `json:"interaction_id,omitempty"`
	ID               string                         `json:"id"`
	ConversationID   string                         `json:"conversation_id"`
	RunID            string                         `json:"run_id"`
	Seq              int64                          `json:"seq"`
	Role             string                         `json:"role"`
	Content          string                         `json:"content"`
	ContentBlocks    []ConversationContentBlock     `json:"content_blocks,omitempty"`
	References       []ConversationReference        `json:"references,omitempty"`
	BackgroundTaskID string                         `json:"background_task_id,omitempty"`
	CreatedAt        time.Time                      `json:"created_at"`
}

type ConversationRun struct {
	Agent              *ConversationAgentSnapshot     `json:"agent,omitempty"`
	Lifecycle          *ConversationLifecycleManifest `json:"lifecycle,omitempty"`
	AccessError        string                         `json:"access_error,omitempty"` // source data is withheld from this projection
	ID                 string                         `json:"id"`
	ConversationID     string                         `json:"conversation_id"`
	ClientMessageID    string                         `json:"client_message_id"`
	RequestHash        string                         `json:"-"`
	Status             string                         `json:"status"` // queued, running, completed, failed, cancelled
	UserSeq            int64                          `json:"user_seq"`
	AssistantMessageID string                         `json:"assistant_message_id,omitempty"`
	Attempt            int                            `json:"attempt"`
	// Draft belongs to this attempt. Its public text is also retained under the
	// stable DraftMessageID; a retry allocates a new message, never erasing it.
	DraftText       string                         `json:"draft_text,omitempty"`
	DraftBytes      int                            `json:"draft_bytes"`
	DraftMessageID  string                         `json:"draft_message_id,omitempty"`
	DraftMessageSeq int64                          `json:"draft_message_seq,omitempty"`
	LastEventSeq    int64                          `json:"last_event_seq"`
	Plan            *ConversationRunPlan           `json:"plan,omitempty"`
	Steps           []ConversationStepView         `json:"steps,omitempty"`
	Interaction     *ConversationInteraction       `json:"interaction,omitempty"`
	LastInputSeq    int64                          `json:"last_input_seq,omitempty"`
	WriteScope      *ConversationWriteScope        `json:"write_scope,omitempty"`
	BackgroundTask  *ConversationTaskExecution     `json:"background_task,omitempty"`
	Model           string                         `json:"model,omitempty"`
	Usage           map[string]any                 `json:"usage,omitempty"`
	ModelAttempts   []ConversationModelAttempt     `json:"model_attempts,omitempty"`
	Compactions     []ConversationCompactionNotice `json:"compactions,omitempty"`
	// Context is the safe projection of the initial frozen model input. Tool
	// execution steps expose their refreshed projections independently.
	Context *ConversationContextView `json:"context,omitempty"`
	Memory  *AgentMemoryEvidence     `json:"memory,omitempty"`
	// Audit is a bounded, safe projection of execution facts; it never contains
	// model text, tool arguments/results, credentials, or authorization evidence.
	Metrics                   ConversationRunMetrics      `json:"metrics"`
	Audit                     []ConversationRunAuditEvent `json:"audit,omitempty"`
	AuditComplete             bool                        `json:"audit_complete"`
	StartedAt                 *time.Time                  `json:"started_at,omitempty"`
	CompletedAt               *time.Time                  `json:"completed_at,omitempty"`
	DurationMilliseconds      int64                       `json:"duration_ms"`
	QueueDurationMilliseconds int64                       `json:"queue_duration_ms"`
	ErrorCode                 string                      `json:"error_code,omitempty"`
	CreatedAt                 time.Time                   `json:"created_at"`
	UpdatedAt                 time.Time                   `json:"updated_at"`
}

type ConversationRunMetrics struct {
	Steps                    int   `json:"steps"`
	ModelCalls               int   `json:"model_calls"`
	ModelRetries             int   `json:"model_retries"`
	ToolCalls                int   `json:"tool_calls"`
	ToolAttempts             int   `json:"tool_attempts"`
	HumanInterventions       int   `json:"human_interventions"`
	ParallelToolBatches      int   `json:"parallel_tool_batches"`
	ParallelToolCalls        int   `json:"parallel_tool_calls"`
	PeakParallelTools        int   `json:"peak_parallel_tools"`
	AuthorizationChecks      int   `json:"authorization_checks"`
	ConfirmationDecisions    int   `json:"confirmation_decisions"`
	ContextCompactions       int   `json:"context_compactions"`
	HistoryCompactions       int   `json:"history_compactions"`
	HistoryRebuilds          int   `json:"history_rebuilds"`
	CompactedMessages        int   `json:"compacted_messages"`
	RebuiltMessages          int   `json:"rebuilt_messages"`
	CompactedResults         int   `json:"compacted_results"`
	CompactedIntervals       int   `json:"compacted_intervals"`
	PeakContextBytes         int   `json:"peak_context_bytes"`
	ContextLimitBytes        int   `json:"context_limit_bytes"`
	CacheReadInputTokens     int64 `json:"cache_read_input_tokens"`
	CacheCreationInputTokens int64 `json:"cache_creation_input_tokens"`
}

// ConversationCompactionNotice is the safe, durable explanation of one
// context reduction. It deliberately exposes counts and byte sizes, not the
// generated summary or omitted tool content.
type ConversationCompactionNotice struct {
	Kind        string    `json:"kind"` // history_summary, history_rebuild or execution_context
	Step        int       `json:"step"`
	FromSeq     int64     `json:"from_seq,omitempty"`
	ThroughSeq  int64     `json:"through_seq,omitempty"`
	Messages    int       `json:"messages,omitempty"`
	Results     int       `json:"results,omitempty"`
	Intervals   int       `json:"intervals,omitempty"`
	BeforeBytes int       `json:"before_bytes"`
	AfterBytes  int       `json:"after_bytes"`
	Rebuild     bool      `json:"rebuild,omitempty"`
	OccurredAt  time.Time `json:"occurred_at"`
}

// ConversationExecutionLimits are deployment-owned admission limits. Agent
// persistence applies them atomically for the exact runtime/tenant/user
// scope; callers cannot select a different scope through request payloads.
type ConversationExecutionLimits struct {
	MaxQueuedPerUser    int `json:"max_queued_per_user"`
	MaxQueuedPerTenant  int `json:"max_queued_per_tenant"`
	MaxRunningPerUser   int `json:"max_running_per_user"`
	MaxRunningPerTenant int `json:"max_running_per_tenant"`
}

// ConversationExecutionCapacity is a current aggregate. It contains counts
// only and does not expose another user's runs or task contents.
type ConversationExecutionCapacity struct {
	UserQueued    int `json:"user_queued"`
	TenantQueued  int `json:"tenant_queued"`
	UserRunning   int `json:"user_running"`
	TenantRunning int `json:"tenant_running"`
}

type ConversationRunAuditEvent struct {
	Seq                    int64     `json:"seq"`
	Type                   string    `json:"type"` // run, model, tool, authorization, confirmation
	Status                 string    `json:"status"`
	Step                   int       `json:"step"`
	Attempt                int       `json:"attempt,omitempty"`
	ModelAttempt           int       `json:"model_attempt,omitempty"`
	RetryDelayMilliseconds int64     `json:"retry_delay_ms,omitempty"`
	CallID                 string    `json:"call_id,omitempty"`
	Tool                   string    `json:"tool,omitempty"`
	ActionKey              string    `json:"action_key,omitempty"`
	AuthorizationRevision  string    `json:"authorization_revision,omitempty"`
	InteractionID          string    `json:"interaction_id,omitempty"`
	ActorID                string    `json:"actor_id,omitempty"`
	ErrorCode              string    `json:"error_code,omitempty"`
	DurationMilliseconds   int64     `json:"duration_ms,omitempty"`
	OccurredAt             time.Time `json:"occurred_at"`
}

// ConversationModelAttempt is a safe, durable request-attempt projection.
// Step is -1 for a text-only reply, -2 or lower for one compaction request,
// and non-negative for an execution step.
type ConversationModelAttempt struct {
	Step                   int            `json:"step"`
	RunAttempt             int            `json:"run_attempt"`
	Number                 int            `json:"number"`
	Status                 string         `json:"status"` // started, retry_scheduled, failed, completed
	ErrorCode              string         `json:"error_code,omitempty"`
	RetryAt                *time.Time     `json:"retry_at,omitempty"`
	RetryDelayMilliseconds int64          `json:"retry_delay_ms,omitempty"`
	Usage                  map[string]any `json:"usage,omitempty"`
	StartedAt              time.Time      `json:"started_at"`
	CompletedAt            *time.Time     `json:"completed_at,omitempty"`
}

func (r ConversationRun) Terminal() bool {
	return r.Status == "completed" || r.Status == "failed" || r.Status == "cancelled"
}
func (r ConversationRun) Waiting() bool {
	return r.Status == "waiting_user" || r.Status == "waiting_confirmation" || r.Status == "needs_reconciliation"
}

type ConversationEvent struct {
	RunID     string         `json:"run_id"`
	Seq       int64          `json:"seq"`
	Type      string         `json:"type"`
	Data      map[string]any `json:"data,omitempty"`
	CreatedAt time.Time      `json:"created_at"`
}

// The summary is a replaceable context projection. Original messages remain the
// source of truth, and through_seq is a complete-turn boundary.
type ConversationSummary struct {
	Sources        *ConversationSources       `json:"sources,omitempty"`
	Rebuild        bool                       `json:"rebuild,omitempty"` // trusted worker rebuilds from original messages after source access changes
	FromSeq        int64                      `json:"from_seq"`
	Messages       int                        `json:"messages"`
	BeforeBytes    int                        `json:"before_bytes"`
	AfterBytes     int                        `json:"after_bytes"`
	ID             string                     `json:"id"`
	ConversationID string                     `json:"conversation_id"`
	PreviousID     string                     `json:"previous_id,omitempty"`
	ThroughSeq     int64                      `json:"through_seq"`
	Content        ConversationSummaryContent `json:"content"`
	SourceHash     string                     `json:"source_hash"`
	Model          string                     `json:"model"`
	Version        int                        `json:"version"`
	CreatedAt      time.Time                  `json:"created_at"`
}

type ConversationSummaryContent struct {
	Goal        string   `json:"goal"`
	Constraints []string `json:"constraints"`
	Facts       []string `json:"facts"`
	Decisions   []string `json:"decisions"`
	OpenItems   []string `json:"open_items"`
}

const (
	ConversationMemoryKindUserPreference = "user_preference"
	ConversationMemoryKindProjectFact    = "project_fact"
	ConversationMemoryKindTaskContext    = "task_context"

	ConversationMemoryScopeTenant       = "tenant"
	ConversationMemoryScopeProject      = "project"
	ConversationMemoryScopeConversation = "conversation"
	ConversationMemoryScopeTask         = "task"
)

// ConversationMemoryScope controls where a saved memory may be recalled.
// Tenant scope is still bounded by the authenticated runtime/tenant/user
// owner key. Conversation and task scopes must identify an owned resource.
type ConversationMemoryScope struct {
	Kind           string `json:"kind"`
	ProjectID      string `json:"project_id,omitempty"`
	ConversationID string `json:"conversation_id,omitempty"`
	TaskID         string `json:"task_id,omitempty"`
}

// ConversationMemorySource records user or policy-approved automatic
// provenance. User-supplied references are validated before persistence;
// automatic candidate provenance is written only by the trusted sink.
type ConversationMemorySource struct {
	Kind            string    `json:"kind"` // manual, user_request, user_correction, task_feedback, automatic_candidate
	ProviderKey     string    `json:"provider_key,omitempty"`
	SourceID        string    `json:"source_id,omitempty"`
	SourceRevision  string    `json:"source_revision,omitempty"`
	URI             string    `json:"uri,omitempty"`
	ConversationID  string    `json:"conversation_id,omitempty"`
	MessageID       string    `json:"message_id,omitempty"`
	RunID           string    `json:"run_id,omitempty"`
	TaskID          string    `json:"task_id,omitempty"`
	ArtifactID      string    `json:"artifact_id,omitempty"`
	ArtifactVersion int64     `json:"artifact_version,omitempty"`
	FeedbackID      string    `json:"feedback_id,omitempty"`
	CapturedAt      time.Time `json:"captured_at"`
}

type ConversationMemoryCorrection struct {
	PreviousRevision int64  `json:"previous_revision"`
	Reason           string `json:"reason"`
}

// Memories are explicit user writes or policy-approved candidates. AppliesTo
// is bounded relevance data; an empty list means the declared scope applies
// without an additional topic.
type ConversationMemory struct {
	ID             string                        `json:"id"`
	Kind           string                        `json:"kind"`
	Title          string                        `json:"title"`
	Content        string                        `json:"content"`
	Enabled        bool                          `json:"enabled"`
	Status         string                        `json:"status"`
	DoNotMention   bool                          `json:"do_not_mention,omitempty"`
	Scope          ConversationMemoryScope       `json:"scope"`
	AppliesTo      []string                      `json:"applies_to"`
	Source         *ConversationMemorySource     `json:"source,omitempty"`
	Correction     *ConversationMemoryCorrection `json:"correction,omitempty"`
	Uncertainty    string                        `json:"uncertainty,omitempty"`
	Importance     float64                       `json:"importance,omitempty"`
	Confidence     float64                       `json:"confidence,omitempty"`
	SupersedesID   string                        `json:"supersedes_id,omitempty"`
	ValidFrom      *time.Time                    `json:"valid_from,omitempty"`
	ValidUntil     *time.Time                    `json:"valid_until,omitempty"`
	LastVerifiedAt *time.Time                    `json:"last_verified_at,omitempty"`
	Revision       int64                         `json:"revision"`
	CreatedAt      time.Time                     `json:"created_at"`
	UpdatedAt      time.Time                     `json:"updated_at"`
}

type ConversationCreate struct {
	AgentID          string                      `json:"agent_id,omitempty"`
	ClientID         string                      `json:"client_id"`
	Title            string                      `json:"title,omitempty"`
	MemoryEnabled    bool                        `json:"memory_enabled"`
	MemoryPreference AgentMemoryPreference       `json:"memory_preference,omitzero"`
	Binding          *ConversationProductBinding `json:"binding,omitempty"`
}
type ConversationUpdate struct {
	ExpectedRevision int64                  `json:"expected_revision"`
	Title            *string                `json:"title,omitempty"`
	Archived         *bool                  `json:"archived,omitempty"`
	MemoryEnabled    *bool                  `json:"memory_enabled,omitempty"`
	MemoryPreference *AgentMemoryPreference `json:"memory_preference,omitempty"`
}
type ConversationSend struct {
	// ExecutionAgent is prepared by the application, never accepted from JSON.
	ExecutionAgent *ConversationAgentSnapshot `json:"-"`
	// ExecutionLifecycle is prepared by the application, never accepted from JSON.
	ExecutionLifecycle *ConversationLifecycleManifest `json:"-"`
	ClientMessageID    string                         `json:"client_message_id"`
	Message            string                         `json:"message"`
	// Content is an additive input contract. Omit it for the legacy Message
	// form. Image inputs contain only attachment_id and optional detail; the
	// Agent resolves and freezes every other image field.
	Content    []ConversationContentBlock `json:"content,omitempty"`
	References []ConversationReference    `json:"references,omitempty"`
	WriteScope *ConversationWriteScope    `json:"write_scope,omitempty"`
}

// A scope is explicitly submitted by the authenticated user and frozen on one
// run. It never grants Identity permissions or access to another owner's data.
// PersonalMemory covers creating, updating, disabling and deleting personal
// memories for this request; it does not authorize unrelated business effects.
type ConversationWriteScope struct {
	PersonalMemory    bool `json:"personal_memory"`
	PersonalArtifacts bool `json:"personal_artifacts,omitempty"`
	BackgroundTasks   bool `json:"background_tasks,omitempty"`
}

// Grants are resource-specific. A memory grant must never authorize an
// unrelated future write tool merely because it is registered as personal.
func (s *ConversationWriteScope) Allows(tool string) bool {
	if s == nil {
		return false
	}
	switch tool {
	case "memory_save", "memory_forget":
		return s.PersonalMemory
	case "artifact_create", "artifact_edit", "artifact_export":
		return s.PersonalArtifacts
	case "task_start", "task_cancel", "task_resume", "task_update", "task_review", "plan_update", "completion_submit":
		return s.BackgroundTasks
	default:
		return false
	}
}

type ConversationQuery struct {
	Search          string `json:"search,omitempty"`
	IncludeArchived bool   `json:"include_archived,omitempty"`
	BeforeID        string `json:"before_id,omitempty"`
	Limit           int    `json:"limit,omitempty"`
	BindingKind     string `json:"binding_kind,omitempty"`
	BindingKey      string `json:"binding_key,omitempty"`
}
type ConversationMessageQuery struct {
	BeforeSeq int64 `json:"before_seq,omitempty"`
	AfterSeq  int64 `json:"after_seq,omitempty"`
	Limit     int   `json:"limit,omitempty"`
}
type ConversationPage struct {
	Items      []Conversation `json:"items"`
	NextCursor string         `json:"next_cursor,omitempty"`
}
type ConversationMessagePage struct {
	Items         []ConversationMessage `json:"items"`
	NextBeforeSeq int64                 `json:"next_before_seq,omitempty"`
	NextAfterSeq  int64                 `json:"next_after_seq,omitempty"`
}
type ConversationEventPage struct {
	Items    []ConversationEvent `json:"items"`
	NextSeq  int64               `json:"next_seq"`
	Terminal bool                `json:"terminal"`
}
type ConversationMemoryWrite struct {
	ID               string                    `json:"id,omitempty"`
	Kind             string                    `json:"kind,omitempty"`
	Title            string                    `json:"title"`
	Content          string                    `json:"content"`
	Enabled          bool                      `json:"enabled"`
	Status           string                    `json:"status,omitempty"`
	DoNotMention     bool                      `json:"do_not_mention,omitempty"`
	Scope            ConversationMemoryScope   `json:"scope,omitempty"`
	AppliesTo        []string                  `json:"applies_to,omitempty"`
	Source           *ConversationMemorySource `json:"source,omitempty"`
	Uncertainty      string                    `json:"uncertainty,omitempty"`
	Importance       float64                   `json:"importance,omitempty"`
	Confidence       float64                   `json:"confidence,omitempty"`
	SupersedesID     string                    `json:"supersedes_id,omitempty"`
	ValidFrom        *time.Time                `json:"valid_from,omitempty"`
	ValidUntil       *time.Time                `json:"valid_until,omitempty"`
	LastVerifiedAt   *time.Time                `json:"last_verified_at,omitempty"`
	CorrectionReason string                    `json:"correction_reason,omitempty"`
	ExpectedRevision int64                     `json:"expected_revision"`
}

type ConversationService interface {
	Create(context.Context, ConversationCreate, ConversationAuthority) (Conversation, error)
	List(context.Context, ConversationQuery, ConversationAuthority) (ConversationPage, error)
	Get(context.Context, string, ConversationAuthority) (Conversation, error)
	Update(context.Context, string, ConversationUpdate, ConversationAuthority) (Conversation, error)
	Delete(context.Context, string, int64, ConversationAuthority) error
	Send(context.Context, string, ConversationSend, ConversationAuthority) (ConversationRun, error)
	Messages(context.Context, string, ConversationMessageQuery, ConversationAuthority) (ConversationMessagePage, error)
	Run(context.Context, string, string, ConversationAuthority) (ConversationRun, error)
	Events(context.Context, string, string, int64, int, ConversationAuthority) (ConversationEventPage, error)
	Cancel(context.Context, string, string, ConversationAuthority) (ConversationRun, error)
	Resume(context.Context, string, string, ConversationAuthority) (ConversationRun, error)
	Memories(context.Context, ConversationAuthority) ([]ConversationMemory, error)
	WriteMemory(context.Context, ConversationMemoryWrite, ConversationAuthority) (ConversationMemory, error)
	DeleteMemory(context.Context, string, int64, ConversationAuthority) error
}

// Optional extension: existing Binding implementations need not implement it.
type ConversationBinding interface{ Conversations() ConversationService }

type ConversationModelMessage struct {
	Role          string                     `json:"role"`
	Content       string                     `json:"content"`
	ContentBlocks []ConversationContentBlock `json:"content_blocks,omitempty"`
	// Server-only assembly key. Context manifests preserve it across recovery;
	// provider adapters never receive it.
	ContextSourceKey string `json:"-"`
}
type ConversationModelRequest struct {
	// ConversationID is server-owned provider routing metadata. It is populated
	// immediately before a model call and is never persisted or sent in the
	// protocol request body.
	ConversationID    string                        `json:"-"`
	Sources           *ConversationSources          `json:"sources,omitempty"` // server-only; providers receive Messages
	Context           *ConversationContextManifest  `json:"context,omitempty"`
	ContextWindow     *ConversationContextWindow    `json:"context_window,omitempty"`
	MemoryContext     *MemoryContextSnapshot        `json:"memory_context,omitempty"`
	Messages          []ConversationModelMessage    `json:"messages"`
	ModelIdentity     ConversationModelIdentity     `json:"model_identity,omitempty"`
	ModelCapabilities ConversationModelCapabilities `json:"model_capabilities,omitzero"`
	ReasoningEffort   string                        `json:"reasoning_effort,omitempty"`
	Purpose           string                        `json:"purpose"` // reply, summary, or memory; none permits tools
	IdempotencyKey    string                        `json:"idempotency_key"`
	MaxOutputBytes    int                           `json:"max_output_bytes"`
}
type ConversationModelResult struct {
	Content string               `json:"content"`
	Model   string               `json:"model,omitempty"`
	Usage   map[string]any       `json:"usage,omitempty"`
	Memory  *AgentMemoryEvidence `json:"memory,omitempty"`
}
type ConversationModel interface {
	GenerateConversation(context.Context, ConversationModelRequest) (ConversationModelResult, error)
}

// ConversationFactory lets a host discover explicit conversation configuration
// before opening modules. Persistent conversations do not require a legacy
// Agent, Task, Skill or entrypoint definition in the business manifest.
type ConversationFactory interface {
	ConversationEnabled() bool
}

// Optional extension for reply generation. The callback is synchronous and
// sequential. Implementations must stop on cancellation or callback error and
// return the exact concatenation of accepted deltas only on normal completion.
// Summarization continues to use GenerateConversation.
type ConversationStreamingModel interface {
	StreamConversation(context.Context, ConversationModelRequest, func(string) error) (ConversationModelResult, error)
}

// Readiness does not call a paid model endpoint. It checks local configuration,
// persistence and worker lifecycle; generation failures remain run failures.
type ConversationStatusProvider interface {
	ConversationReady(context.Context) error
	ConversationStreaming() bool
}

// ConversationCapacityProvider is optional so older hosts can keep the base
// conversation contract. Production Agent stores implement this projection.
type ConversationCapacityProvider interface {
	ConversationExecutionCapacity(context.Context, ConversationAuthority) (ConversationExecutionCapacity, error)
}
