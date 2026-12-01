// Package agentsdk defines the deployment-neutral Agent execution protocol.
// Agent owns definitions, conversations, proposals and execution state;
// Runtime retains workflow state plus host authorization and business effects.
package agentsdk

import (
	"context"
	"fmt"
	toolsdk "github.com/domainry/domainry-tools-sdk"
	"strings"
	"time"
)

type Error = toolsdk.Error
type ErrorClass = toolsdk.ErrorClass

const (
	ErrorClassBadRequest  = toolsdk.ErrorClassBadRequest
	ErrorClassForbidden   = toolsdk.ErrorClassForbidden
	ErrorClassNotFound    = toolsdk.ErrorClassNotFound
	ErrorClassConflict    = toolsdk.ErrorClassConflict
	ErrorClassRateLimited = toolsdk.ErrorClassRateLimited
	ErrorClassUnavailable = toolsdk.ErrorClassUnavailable
	ErrorClassInternal    = toolsdk.ErrorClassInternal
)

const ProtocolVersionV2 = "domainry-agent-protocol-v2"

const (
	CapabilityTaskStart        = "task.start"
	CapabilityTaskPoll         = "task.poll"
	CapabilityTaskCancel       = "task.cancel"
	CapabilityInteractiveRun   = "interactive.run"
	CapabilityLifecycleExecute = "lifecycle.execute"
)

type DeploymentMode string

const (
	DeploymentModeModule DeploymentMode = "module"
	DeploymentModeSaaS   DeploymentMode = "saas"
)

type ApplicationRef struct {
	RuntimeID string `json:"runtime_id"`
}

func (r ApplicationRef) Validate() error {
	if strings.TrimSpace(r.RuntimeID) == "" {
		return fmt.Errorf("Agent runtime identity is required")
	}
	return nil
}

type Descriptor struct {
	ProtocolVersion string         `json:"protocol_version"`
	Mode            DeploymentMode `json:"mode"`
	Audience        string         `json:"audience,omitempty"`
	Capabilities    []string       `json:"capabilities"`
}

func (d Descriptor) Validate() error {
	if d.ProtocolVersion != ProtocolVersionV2 {
		return fmt.Errorf("unsupported Agent protocol %q", d.ProtocolVersion)
	}
	if d.Mode != DeploymentModeModule && d.Mode != DeploymentModeSaaS {
		return fmt.Errorf("invalid Agent deployment mode %q", d.Mode)
	}
	if !d.HasCapability(CapabilityTaskStart) && !d.HasCapability(CapabilityInteractiveRun) && !d.HasCapability(CapabilityConversationV1) {
		return fmt.Errorf("Agent must advertise at least one execution capability")
	}
	if d.HasCapability(CapabilityTaskStart) || d.HasCapability(CapabilityTaskPoll) || d.HasCapability(CapabilityTaskCancel) {
		for _, capability := range []string{CapabilityTaskStart, CapabilityTaskPoll, CapabilityTaskCancel} {
			if !d.HasCapability(capability) {
				return fmt.Errorf("Agent task capability %q is required", capability)
			}
		}
	}
	if d.HasCapability(CapabilityConversationCollaborationV1) && !d.HasCapability(CapabilityConversationV1) {
		return fmt.Errorf("conversation collaboration requires persistent conversations")
	}
	if d.HasCapability(CapabilityConversationStreamV1) && !d.HasCapability(CapabilityConversationV1) {
		return fmt.Errorf("conversation streaming requires conversation.v1")
	}
	if d.HasCapability(CapabilityScheduledConversationTask) && !d.HasCapability(CapabilityConversationV1) {
		return fmt.Errorf("scheduled conversation tasks require conversation.v1")
	}
	return nil
}

func (d Descriptor) HasCapability(capability string) bool {
	capability = strings.TrimSpace(capability)
	for _, candidate := range d.Capabilities {
		if strings.TrimSpace(candidate) == capability {
			return true
		}
	}
	return false
}

type PrincipalReference struct {
	UserID                string `json:"user_id"`
	RoleKey               string `json:"role_key"`
	WorkspaceID           string `json:"workspace_id"`
	AuthorizationRevision string `json:"authorization_revision"`
}
type ExecutionIdentity struct {
	Mode                   string             `json:"mode"`
	Initiator              PrincipalReference `json:"initiator"`
	Execution              PrincipalReference `json:"execution"`
	ServicePrincipalKey    string             `json:"service_principal_key,omitempty"`
	ServiceRotationVersion int                `json:"service_rotation_version,omitempty"`
}

type ProviderRunStatus string

const (
	ProviderRunAccepted ProviderRunStatus = "accepted"
	ProviderRunRunning  ProviderRunStatus = "running"
	// ProviderRunWaitingApproval is a durable, non-terminal pause. The
	// provider has created a governed proposal and the task owner must move the
	// task run to its waiting-approval state instead of polling or completing it.
	ProviderRunWaitingApproval ProviderRunStatus = "waiting_approval"
	ProviderRunCompleted       ProviderRunStatus = "completed"
	ProviderRunFailed          ProviderRunStatus = "failed"
	ProviderRunCancelled       ProviderRunStatus = "cancelled"
	ProviderRunUnknown         ProviderRunStatus = "unknown"
)

type TaskRequest struct {
	TaskRunID           string            `json:"task_run_id"`
	ProcessID           string            `json:"process_id,omitempty"`
	NodeInstanceID      string            `json:"node_instance_id,omitempty"`
	WorkspaceID         string            `json:"workspace_id"`
	Task                TaskDefinition    `json:"task"`
	Identity            ExecutionIdentity `json:"identity"`
	Input               map[string]any    `json:"input,omitempty"`
	Attachments         []TaskAttachment  `json:"attachments,omitempty"`
	AllowedObjects      []string          `json:"allowed_objects,omitempty"`
	AllowedActions      []string          `json:"allowed_actions,omitempty"`
	AllowedOutcomes     []string          `json:"allowed_outcomes,omitempty"`
	AllowedTools        []string          `json:"allowed_tools,omitempty"`
	ExecutionCredential string            `json:"execution_credential,omitempty"`
	// IdempotencyKey identifies the durable business intent. It stays stable
	// across provider attempts so replayed tool effects can be deduplicated.
	IdempotencyKey string `json:"idempotency_key"`
	// ProviderAttemptIdempotencyKey identifies one provider execution attempt.
	// The task owner sets it only after durable admission and changes it when an
	// operator deliberately retries the same task. Public task callers leave it
	// empty.
	ProviderAttemptIdempotencyKey string                `json:"provider_attempt_idempotency_key,omitempty"`
	MaxAttempts                   int                   `json:"max_attempts,omitempty"`
	Deadline                      time.Time             `json:"deadline"`
	MemoryPreference              AgentMemoryPreference `json:"memory_preference,omitzero"`

	// ReadTools are supplied by the in-process task host after authorization.
	// A task start payload or external provider cannot register read tools.
	ReadTools []ConversationToolDefinition `json:"-"`
	// MemoryContext is resolved, selected and frozen by Agent after current
	// authorization. Callers and remote task providers cannot supply it.
	MemoryContext *MemoryContextSnapshot `json:"-"`
}

type TaskResult struct {
	ExternalRunID      string                 `json:"external_run_id,omitempty"`
	Status             ProviderRunStatus      `json:"status"`
	ApprovalProposalID string                 `json:"approval_proposal_id,omitempty"`
	Outcome            string                 `json:"outcome,omitempty"`
	Output             map[string]any         `json:"output,omitempty"`
	RawEvidence        []byte                 `json:"raw_evidence,omitempty"`
	Model              string                 `json:"model,omitempty"`
	Usage              map[string]any         `json:"usage,omitempty"`
	MemoryCandidates   []AgentMemoryCandidate `json:"memory_candidates,omitempty"`
	ErrorClass         string                 `json:"error_class,omitempty"`
	ErrorCode          string                 `json:"error_code,omitempty"`
	Retryable          bool                   `json:"retryable,omitempty"`
}

type TaskRunner interface {
	Start(context.Context, TaskRequest) (TaskResult, error)
	Poll(context.Context, string, string) (TaskResult, error)
	Cancel(context.Context, string, string) (TaskResult, error)
}

const AgentRuntimeServiceAudience = "domainry-runtime"

type authorizedServiceActionContextKey struct{}

type authorizedServiceAction struct {
	key      string
	audience string
}

// WithAuthorizedServiceAction carries one host-approved service Action into an
// Agent application call. Only trusted host or credential-verification assembly
// should create this evidence; it never carries a bundle of sibling grants.
func WithAuthorizedServiceAction(ctx context.Context, actionKey, audience string) context.Context {
	return context.WithValue(ctx, authorizedServiceActionContextKey{}, authorizedServiceAction{
		key: strings.TrimSpace(actionKey), audience: strings.TrimSpace(audience),
	})
}

// HasAuthorizedServiceAction accepts only the current exact Action and service
// audience. An authorization for Start cannot authorize Poll or Cancel.
func HasAuthorizedServiceAction(ctx context.Context, actionKey, audience string) bool {
	if ctx == nil {
		return false
	}
	evidence, ok := ctx.Value(authorizedServiceActionContextKey{}).(authorizedServiceAction)
	return ok && evidence.key != "" && evidence.key == strings.TrimSpace(actionKey) && evidence.audience == strings.TrimSpace(audience)
}

const (
	// AgentRouteCandidateKeyMaxBytes bounds every object or field key carried as
	// planning data. Runtime authorization still owns the authoritative schema.
	AgentRouteCandidateKeyMaxBytes = 128
	// AgentRouteCandidateMaxBytes bounds one JSON-encoded candidate, including
	// optional principal-visible schema hints, before it enters model context.
	AgentRouteCandidateMaxBytes = 16 * 1024
)

type RouteCandidate struct {
	RouteType      string         `json:"route_type"`
	TargetKey      string         `json:"target_key"`
	Version        string         `json:"version,omitempty"`
	ObjectKey      string         `json:"object_key,omitempty"`
	ReadableFields []string       `json:"readable_fields,omitempty"`
	InputSchema    map[string]any `json:"input_schema,omitempty"`
}
type GlobalContext struct {
	ContractVersion     string             `json:"contract_version"`
	ContextRevision     string             `json:"context_revision"`
	EntrypointKey       string             `json:"entrypoint_key"`
	AgentKey            string             `json:"agent_key"`
	RouteKey            string             `json:"route_key"`
	ObjectKey           string             `json:"object_key,omitempty"`
	RecordID            string             `json:"record_id,omitempty"`
	SelectedRecordIDs   []string           `json:"selected_record_ids,omitempty"`
	Locale              string             `json:"locale,omitempty"`
	Timezone            string             `json:"timezone,omitempty"`
	Principal           PrincipalReference `json:"principal"`
	AllowedTaskKeys     []string           `json:"allowed_task_keys"`
	AllowedWorkflowKeys []string           `json:"allowed_workflow_keys"`
	AvailableOperations []string           `json:"available_operation_ids"`
}
type InteractiveRequest struct {
	RunID               string           `json:"run_id"`
	SessionID           string           `json:"session_id"`
	Context             GlobalContext    `json:"context"`
	Message             string           `json:"message"`
	ExecutionCredential string           `json:"execution_credential,omitempty"`
	IdempotencyKey      string           `json:"idempotency_key"`
	Candidates          []RouteCandidate `json:"candidates,omitempty"`
	// ReadableFields is the complete, principal-visible field set for the
	// current Context.ObjectKey when that bounded set is available. It is a
	// planning hint only; the host still reauthorizes every business read.
	ReadableFields []string `json:"readable_fields,omitempty"`
	// OutputSchema is the host-authorized structured result contract. It is
	// copied from the selected Agent definition, never accepted from an end user.
	OutputSchema map[string]any `json:"output_schema,omitempty"`
	MaxSteps     int            `json:"max_steps,omitempty"`
	MaxToolCalls int            `json:"max_tool_calls,omitempty"`
	Deadline     time.Time      `json:"deadline"`
}
type RouteResult struct {
	RouteType      string         `json:"route_type"`
	TargetKey      string         `json:"target_key"`
	TargetVersion  string         `json:"target_version,omitempty"`
	Input          map[string]any `json:"input,omitempty"`
	Reason         string         `json:"reason,omitempty"`
	IdempotencyKey string         `json:"idempotency_key,omitempty"`
}

// InteractiveCitationReference is the data-minimized identity of one source
// cited by an interactive answer. The authorized Conversation projection owns
// titles, excerpts and URLs; the interactive response exposes only immutable
// binding fields so it cannot leak source content that Message intentionally
// withholds.
type InteractiveCitationReference struct {
	ID              string `json:"id"`
	Provider        string `json:"provider,omitempty"`
	Operation       string `json:"operation"`
	ObjectKey       string `json:"object_key,omitempty"`
	RecordID        string `json:"record_id,omitempty"`
	DocumentID      string `json:"doc_id,omitempty"`
	PageID          string `json:"page_id,omitempty"`
	PageVersion     int64  `json:"page_version,omitempty"`
	ChunkID         string `json:"chunk_id,omitempty"`
	DocumentVersion int64  `json:"document_version,omitempty"`
	ContentSHA256   string `json:"content_sha256,omitempty"`
	SourceRevision  string `json:"source_revision,omitempty"`
}

type InteractiveResult struct {
	RunID         string         `json:"run_id,omitempty"`
	ExternalRunID string         `json:"external_run_id,omitempty"`
	Status        string         `json:"status"`
	Message       string         `json:"message,omitempty"`
	Structured    map[string]any `json:"structured,omitempty"`
	Model         string         `json:"model,omitempty"`
	Usage         map[string]any `json:"usage,omitempty"`
	Route         *RouteResult   `json:"route,omitempty"`
	Handoff       *Handoff       `json:"handoff,omitempty"`
	// Citations are the current authorized identities of the exact sources cited
	// by Message. They bind an answer to source records without returning source
	// excerpts, tool arguments, tool results, or host proofs.
	Citations []InteractiveCitationReference `json:"citations,omitempty"`
}
type InteractiveRunner interface {
	Run(context.Context, InteractiveRequest) (InteractiveResult, error)
}

type Binding interface {
	Descriptor() Descriptor
	TaskRunner() TaskRunner
	InteractiveRunner() InteractiveRunner
	Close(context.Context) error
}
type Factory interface {
	Open(context.Context, ApplicationRef) (Binding, error)
}
