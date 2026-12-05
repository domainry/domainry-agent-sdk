package agentsdk

import "context"

// ConversationExecutionAuthorizationRequest contains trusted owner identifiers,
// never a browser credential or a previously resolved policy bundle. Stage is
// assigned by the application: send, resume, respond, execute, model, summary,
// tool or commit. RunID is empty only before a new run is enqueued.
type ConversationExecutionAuthorizationRequest struct {
	Authority      ConversationAuthority
	ConversationID string
	RunID          string
	Stage          string
}

// ConversationExecutionAuthorization is the current owner authorization
// decision. Revision is mandatory for a grant and changes whenever the host's
// effective authorization bundle changes; model cache and Effect preparation
// use it as an immutable security boundary instead of treating a bool as a
// durable permission snapshot.
type ConversationExecutionAuthorization struct {
	Granted  bool   `json:"granted"`
	Revision string `json:"revision,omitempty"`
}

// ConversationExecutionAuthorizer re-resolves the current owner according to
// the host's execution admission policy, independently of tool access. Current
// conversation send/resume actions require an authenticated active principal;
// response and tool/resource permissions are additional checks. Admission to
// enqueue is not a grant for a later worker attempt.
// Implementations must honor ctx; errors, a denial, or a grant without a
// revision all stop execution.
type ConversationExecutionAuthorizer interface {
	AuthorizeConversationExecution(context.Context, ConversationExecutionAuthorizationRequest) (ConversationExecutionAuthorization, error)
}
