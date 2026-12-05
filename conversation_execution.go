package agentsdk

import (
	"context"
	"encoding/json"
	toolsdk "github.com/domainry/domainry-tools-sdk"
	"time"
)

// Conversation execution is an optional capability. The existing text-only
// ConversationModel and Interactive/Task contracts retain their semantics.
const CapabilityConversationExecutionV1 = "conversation.execution.v1"

type ConversationExecutionStatusProvider interface{ ConversationExecutionEnabled() bool }

// ConversationModelCapabilities describes the request contract implemented by
// one configured model adapter. A zero context limit is explicitly unknown;
// it is never interpreted as unlimited. Callers may submit image content
// blocks only when ImageInput is true.
type ConversationModelCapabilities struct {
	ContextTokenLimit    int      `json:"context_token_limit,omitempty"`
	ImageInput           bool     `json:"image_input"`
	StructuredOutput     bool     `json:"structured_output"`
	ProtocolContinuation bool     `json:"protocol_continuation"`
	ReasoningEfforts     []string `json:"reasoning_efforts"`
}

type ConversationModelDescriptor struct {
	Key                    string                        `json:"key"`
	Identity               ConversationModelIdentity     `json:"identity"`
	Capabilities           ConversationModelCapabilities `json:"capabilities"`
	DefaultReasoningEffort string                        `json:"default_reasoning_effort,omitempty"`
}

// Optional discovery port. Model credentials and endpoints never enter the
// descriptor. Hosts without it remain usable with unknown conservative
// capabilities and cannot accept a configured reasoning effort.
type ConversationModelCapabilitiesProvider interface {
	ConversationModelCapabilities() ConversationModelCapabilities
	ConversationModelDefaultReasoningEffort() string
}

// ConversationModelFailureDetails is stable retry metadata supplied by a
// provider adapter. Error text and response bodies remain outside persistence.
type ConversationModelFailureDetails struct {
	Retryable  bool           `json:"retryable"`
	RetryAfter time.Duration  `json:"retry_after,omitempty"`
	Usage      map[string]any `json:"usage,omitempty"`
	ErrorCode  string         `json:"error_code,omitempty"`
}

type ConversationModelFailureProvider interface {
	ConversationModelFailureDetails() ConversationModelFailureDetails
}

// Bounded public projections. These never contain model input snapshots,
// policy bundles, credentials, or opaque provider continuation blocks.
type ConversationOutcomeInspectionView struct {
	Status    string    `json:"status"`
	ActorID   string    `json:"actor_id"`
	CheckedAt time.Time `json:"checked_at"`
}

const (
	ConversationRunPlanBindingModel        = "model"
	ConversationRunPlanBindingTool         = "tool"
	ConversationRunPlanBindingToolProgress = "tool_progress"

	ConversationRunProgressPlanned             = "planned"
	ConversationRunProgressStarted             = "started"
	ConversationRunProgressWaitingUser         = "waiting_user"
	ConversationRunProgressWaitingConfirmation = "waiting_confirmation"
	ConversationRunProgressCompleted           = "completed"
	ConversationRunProgressSkipped             = "skipped"
	ConversationRunProgressFailed              = "failed"
)

type ConversationToolProgressView struct {
	Key       string    `json:"key"`
	Label     string    `json:"label"`
	Detail    string    `json:"detail,omitempty"`
	Optional  bool      `json:"optional,omitempty"`
	Index     int       `json:"index"`
	Total     int       `json:"total"`
	Status    string    `json:"status"` // planned, started, completed, skipped or failed
	UpdatedAt time.Time `json:"updated_at"`
}

// ConversationRunPlanBinding is trusted execution metadata produced by the
// Agent planner. It lets the execution owner advance a generic run plan from
// model, tool-progress and tool lifecycle events without teaching the browser
// any business-specific step names.
type ConversationRunPlanBinding struct {
	Kind           string   `json:"kind"` // ConversationRunPlanBinding* constant
	Tools          []string `json:"tools,omitempty"`
	ProgressKey    string   `json:"progress_key,omitempty"`
	AttentionKey   string   `json:"attention_key,omitempty"`
	AttentionScope string   `json:"attention_scope,omitempty"`
}

// ConversationRunPlanStep is both the Agent planner declaration and the
// durable public projection. Planner-provided status/index/timestamps are
// ignored; the execution owner assigns and advances them through
// run.plan.created and run.progress events.
type ConversationRunPlanStep struct {
	Key       string                     `json:"key"`
	Label     string                     `json:"label"`
	Detail    string                     `json:"detail,omitempty"`
	Optional  bool                       `json:"optional,omitempty"`
	Binding   ConversationRunPlanBinding `json:"binding"`
	CallID    string                     `json:"call_id,omitempty"`
	Index     int                        `json:"index"`
	Total     int                        `json:"total"`
	Status    string                     `json:"status"` // ConversationRunProgress* constant
	UpdatedAt time.Time                  `json:"updated_at"`
}

type ConversationRunPlan struct {
	Key       string                    `json:"key"`
	Label     string                    `json:"label"`
	Steps     []ConversationRunPlanStep `json:"steps"`
	CreatedAt time.Time                 `json:"created_at"`
	UpdatedAt time.Time                 `json:"updated_at"`
}

// ConversationRunPlanningRequest is the trusted, server-assembled input for a
// replaceable run planner. The planner may decide the visible semantic plan,
// but it never authorizes a tool, confirms an effect or advances persisted
// progress. The execution owner validates and normalizes every returned plan.
type ConversationRunPlanningRequest struct {
	Authority      ConversationAuthority        `json:"-"`
	ConversationID string                       `json:"conversation_id"`
	RunID          string                       `json:"run_id"`
	Attempt        int                          `json:"attempt"`
	Input          ConversationModelRequest     `json:"input"`
	Tools          []ConversationToolDefinition `json:"tools"`
}

// ConversationRunPlanner is selected by trusted product composition. Products
// may wrap or replace Agent's default planner without taking ownership of run
// persistence, progress transitions, authorization or recovery.
type ConversationRunPlanner interface {
	PlanConversationRun(context.Context, ConversationRunPlanningRequest) (ConversationRunPlan, error)
}

type ConversationToolView struct {
	ParentCallID         string                             `json:"parent_call_id,omitempty"`
	DispatchIndex        int                                `json:"dispatch_index,omitempty"`
	Subcalls             []ConversationToolView             `json:"subcalls,omitempty"`
	AccessError          string                             `json:"access_error,omitempty"`
	ReusedFrom           *ConversationResultReference       `json:"reused_from,omitempty"`
	OutcomeInspection    *ConversationOutcomeInspectionView `json:"outcome_inspection,omitempty"`
	Progress             []ConversationToolProgressView     `json:"progress,omitempty"`
	Effect               string                             `json:"effect,omitempty"`     // trusted registration: read or write
	Completion           string                             `json:"completion,omitempty"` // accepted: invocation acknowledged; business work remains pending
	Citations            []ConversationCitation             `json:"citations,omitempty"`
	ID                   string                             `json:"id"`
	Name                 string                             `json:"name"`
	Arguments            string                             `json:"arguments"`
	Status               string                             `json:"status"`
	ErrorCode            string                             `json:"error_code,omitempty"`
	ResourceID           string                             `json:"resource_id,omitempty"`
	ResultPreview        string                             `json:"result_preview,omitempty"`
	ResultTruncated      bool                               `json:"result_truncated,omitempty"`
	ResultReference      *ConversationResultReference       `json:"result_reference,omitempty"`
	Authorization        *ConversationAuthorizationView     `json:"authorization,omitempty"`
	Confirmation         *ConversationConfirmationView      `json:"confirmation,omitempty"`
	StartedAt            *time.Time                         `json:"started_at,omitempty"`
	CompletedAt          *time.Time                         `json:"completed_at,omitempty"`
	DurationMilliseconds int64                              `json:"duration_ms"`
}
type ConversationStepView struct {
	MessageID              string                   `json:"message_id,omitempty"`
	MessageSeq             int64                    `json:"message_seq,omitempty"`
	Number                 int                      `json:"number"`
	Attempt                int                      `json:"attempt"`
	Status                 string                   `json:"status"`
	Text                   string                   `json:"text"`
	Calls                  []ConversationToolView   `json:"calls"`
	ToolExecution          string                   `json:"tool_execution,omitempty"`
	ParallelToolCalls      int                      `json:"parallel_tool_calls,omitempty"`
	Usage                  map[string]any           `json:"usage,omitempty"`
	ModelAttempts          int                      `json:"model_attempts"`
	RetryAt                *time.Time               `json:"retry_at,omitempty"`
	RetryDelayMilliseconds int64                    `json:"retry_delay_ms,omitempty"`
	LastModelError         string                   `json:"last_model_error,omitempty"`
	Context                *ConversationContextView `json:"context,omitempty"`
	StartedAt              *time.Time               `json:"started_at,omitempty"`
	CompletedAt            *time.Time               `json:"completed_at,omitempty"`
	DurationMilliseconds   int64                    `json:"duration_ms"`
}

// ConversationContextView is the bounded public projection of a frozen step.
// Source content, model input, tool schemas and provider continuation remain
// internal. Cache counters are actual provider-reported token counts.
type ConversationContextView struct {
	Window                   *ConversationContextWindow        `json:"window,omitempty"`
	Sources                  []ConversationContextSourceView   `json:"sources,omitempty"`
	Changes                  []ConversationContextSourceChange `json:"changes,omitempty"`
	Compaction               *ConversationContextCompaction    `json:"compaction,omitempty"`
	CacheReadInputTokens     int64                             `json:"cache_read_input_tokens,omitempty"`
	CacheCreationInputTokens int64                             `json:"cache_creation_input_tokens,omitempty"`
}

type ConversationContextSourceView struct {
	Key          string    `json:"key"`
	Kind         string    `json:"kind"`
	Scope        string    `json:"scope"`
	Refresh      string    `json:"refresh"`
	Version      string    `json:"version"`
	Order        int       `json:"order"`
	StablePrefix bool      `json:"stable_prefix,omitempty"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type ConversationAuthorizationView struct {
	Status   string `json:"status"` // granted, confirmation_required, denied or failed
	Revision string `json:"revision,omitempty"`
	Checks   int    `json:"checks"`
}

type ConversationConfirmationView struct {
	ID          string     `json:"id"`
	Status      string     `json:"status"`
	RespondedBy string     `json:"responded_by,omitempty"`
	RespondedAt *time.Time `json:"responded_at,omitempty"`
}

// Tool definitions come from trusted host registration. A model chooses a key
// and arguments; it cannot supply the authorization, effect or retry policy.
type ConversationToolDefinition = toolsdk.Definition

type ConversationToolCall = toolsdk.Call

// ConversationSourceAttachment is server-owned provenance for a user
// attachment frozen into the current Agent run.
type ConversationSourceAttachment = toolsdk.SourceAttachment

// ConversationParallelReadWidth returns the bounded worker count for a model
// step. Empty/legacy declarations, mixed batches and every write stay serial.
func ConversationParallelReadWidth(definitions []ConversationToolDefinition, calls []ConversationToolCall, limit int) int {
	if len(calls) < 2 || limit < 2 {
		return 1
	}
	byKey := make(map[string]ConversationToolDefinition, len(definitions))
	for _, definition := range definitions {
		byKey[definition.Key] = definition
	}
	for _, call := range calls {
		definition, exists := byKey[call.Name]
		if !exists || definition.Effect != "read" || definition.Parallelism != toolsdk.ToolParallelismIndependentRead {
			return 1
		}
	}
	return min(len(calls), limit)
}

// ProviderState carries protocol continuation blocks (e.g. signed thinking or
// encrypted reasoning). It is server-side execution state, never a browser
// input, tool result, memory, or user-visible reasoning transcript.
type ConversationStepMessage struct {
	Role          string                     `json:"role"`
	Content       string                     `json:"content"`
	ContentBlocks []ConversationContentBlock `json:"content_blocks,omitempty"`
	ToolCalls     []ConversationToolCall     `json:"tool_calls,omitempty"`
	ToolCallID    string                     `json:"tool_call_id,omitempty"`
	IsError       bool                       `json:"is_error,omitempty"`
	ProviderState json.RawMessage            `json:"provider_state,omitempty"`
	// ContextSourceKey is server-owned assembly metadata. Provider adapters use
	// only Role/Content and never send this field to a model API.
	ContextSourceKey string `json:"context_source_key,omitempty"`
	// Server-created linkage for compaction. Providers receive only Content;
	// model output must never supply or overwrite this field.
	ResultReference *ConversationResultReference `json:"result_reference,omitempty"`
}

type ConversationModelIdentity struct {
	Provider    string `json:"provider"`
	Protocol    string `json:"protocol"`
	Model       string `json:"model"`
	Fingerprint string `json:"fingerprint"` // Non-secret configuration identity for recovery.
}

// Optional pure sizing port for the exact serialized model request body.
// Internal authorization, provenance and receipt metadata stay in the frozen
// execution snapshot but do not count as input when the provider omits them.
// Implementations must use the same encoding as StreamConversationStep and
// must not perform network calls or effects. Hosts without this port retain
// conservative sizing of the complete SDK request.
type ConversationStepInputSizer interface {
	ConversationStepInputBytes(ConversationStepRequest) (int, error)
}

// ConversationModelOutputLimiter exposes the exact provider-side token cap so
// a delegated work ledger can reserve the same bound before a model call.
type ConversationModelOutputLimiter interface {
	ConversationModelMaxOutputTokens() int
}

type ConversationStepRequest struct {
	// ConversationID is server-owned provider routing metadata. It is populated
	// immediately before a model call and is never persisted or sent in the
	// protocol request body.
	ConversationID string `json:"-"`
	// ContextSources records server-assembled context provenance for later authorization checks.
	ContextSources  []ConversationRunReference   `json:"context_sources,omitempty"`
	Context         *ConversationContextManifest `json:"context,omitempty"`
	ContextWindow   *ConversationContextWindow   `json:"context_window,omitempty"`
	InboxMessageIDs []string                     `json:"inbox_message_ids,omitempty"`
	Messages        []ConversationStepMessage    `json:"messages"`
	Tools           []ConversationToolDefinition `json:"tools"`
	// RequireToolCall is a frozen host protocol constraint. Providers must
	// require at least one native tool call for this step instead of accepting a
	// plain-text stop; the selected tool and its arguments remain model-chosen.
	RequireToolCall   bool                          `json:"require_tool_call,omitempty"`
	ModelIdentity     ConversationModelIdentity     `json:"model_identity"`
	ModelCapabilities ConversationModelCapabilities `json:"model_capabilities,omitzero"`
	ReasoningEffort   string                        `json:"reasoning_effort,omitempty"`
	IdempotencyKey    string                        `json:"idempotency_key"`
	MaxOutputBytes    int                           `json:"max_output_bytes"`
	MaxOutputTokens   int                           `json:"max_output_tokens,omitempty"`
	MaxArgumentBytes  int                           `json:"max_argument_bytes"`
	MaxToolCalls      int                           `json:"max_tool_calls"`
	// Server-owned execution limit. Zero in an older frozen step means serial.
	MaxParallelTools int `json:"max_parallel_tools,omitempty"`
	// OutputCorrection identifies one server-owned, format-only continuation
	// after a model stop. It never grants tools or another business operation.
	OutputCorrection *ConversationOutputCorrection  `json:"output_correction,omitempty"`
	Compaction       *ConversationContextCompaction `json:"compaction,omitempty"`
}

const ConversationOutputCorrectionInteractiveContract = "interactive_output_contract"

type ConversationOutputCorrection struct {
	Kind         string `json:"kind"`
	Attempt      int    `json:"attempt"`
	PreviousStep int    `json:"previous_step"`
}

type ConversationStepResult struct {
	Message      ConversationStepMessage `json:"message"`
	FinishReason string                  `json:"finish_reason"` // stop or tool_calls
	Model        string                  `json:"model"`
	Usage        map[string]any          `json:"usage,omitempty"`
}

// Events are previews of one model step, not authorization to execute a tool.
// Only a normally completed StepResult can be submitted to the tool executor.
// Offset counts UTF-8 bytes within Text or this tool's argument stream.
type ConversationModelEvent struct {
	Type   string `json:"type"` // text.delta, tool.started, tool.arguments.delta
	Index  int    `json:"index,omitempty"`
	CallID string `json:"call_id,omitempty"`
	Name   string `json:"name,omitempty"`
	Offset int    `json:"offset"`
	Delta  string `json:"delta,omitempty"`
}

// Callbacks are sequential and synchronous; a callback failure cancels the
// request. Incomplete/truncated streams must return an error and no result.
type ConversationAgentModel interface {
	ConversationModelIdentity() ConversationModelIdentity
	StreamConversationStep(context.Context, ConversationStepRequest, func(ConversationModelEvent) error) (ConversationStepResult, error)
}

// Execution authority is resolved by the host on each call, including resume.
// Granted means authorized now, and ConfirmationRequired is a separate policy
// decision; neither can be inferred from a tool's visibility in the catalog.
type ConversationToolAuthorization = toolsdk.Authorization

type ConversationToolRequest = toolsdk.Request

type ConversationToolResult = toolsdk.Result

// Narrow execution port for Conversation. It does not require a Workflow or
// an existing TaskDefinition; concrete business effects remain host-owned.
type ConversationToolHost interface {
	ConversationTools(context.Context, ConversationAuthority) ([]ConversationToolDefinition, error)
	AuthorizeConversationTool(context.Context, ConversationToolRequest) (ConversationToolAuthorization, error)
	InvokeConversationTool(context.Context, ConversationToolRequest) (ConversationToolResult, error)
	ReconcileConversationTool(context.Context, ConversationToolRequest) (ConversationToolResult, error)
}

type ConversationOutcomeInspector = toolsdk.OutcomeInspector

// Independent source-owned authorization of a persisted, released result.
// Access to its containing collaboration delivery must be authorized separately.
type ConversationToolResultReadAuthorizer = toolsdk.ResultReadAuthorizer
