package persistence

import (
	"context"

	agentmodel "github.com/domainry/domainry-agent-sdk/state"
)

type AgentStateRepository interface {
	List(ctx context.Context, tenantID, kind, userID, roleKey string) ([]agentmodel.AgentStateRecord, error)
	Get(ctx context.Context, tenantID, kind, key string) (agentmodel.AgentStateRecord, bool, error)
	Put(ctx context.Context, tenantID string, value agentmodel.AgentStateRecord) error
	PutBatch(ctx context.Context, tenantID string, values []agentmodel.AgentStateRecord) error
	CompareAndSwap(ctx context.Context, tenantID string, value agentmodel.AgentStateRecord, expectedUpdatedAt int64) (bool, error)
}
