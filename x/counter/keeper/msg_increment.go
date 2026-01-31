package keeper

import (
	"context"
	"errors"

	"cosmossdk.io/collections"

	"counter/x/counter/types"
)

// Increment implements the MsgServer.Increment method.
// It increments the global counter by 1 and returns the new count.
func (k msgServer) Increment(ctx context.Context, msg *types.MsgIncrement) (*types.MsgIncrementResponse, error) {
	count, err := k.Counter.Get(ctx)
	if err != nil && !errors.Is(err, collections.ErrNotFound) {
		return nil, err
	}

	newCount := count + 1
	if err := k.Counter.Set(ctx, newCount); err != nil {
		return nil, err
	}

	return &types.MsgIncrementResponse{NewCount: newCount}, nil
}
