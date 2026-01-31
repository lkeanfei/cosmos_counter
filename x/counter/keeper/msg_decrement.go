package keeper

import (
	"context"
	"errors"

	"cosmossdk.io/collections"

	"counter/x/counter/types"
)

// Decrement implements the MsgServer.Decrement method.
// It decrements the global counter by 1 and returns the new count.
func (k msgServer) Decrement(ctx context.Context, msg *types.MsgDecrement) (*types.MsgDecrementResponse, error) {
	count, err := k.Counter.Get(ctx)
	if err != nil && !errors.Is(err, collections.ErrNotFound) {
		return nil, err
	}

	newCount := count - 1
	if err := k.Counter.Set(ctx, newCount); err != nil {
		return nil, err
	}

	return &types.MsgDecrementResponse{NewCount: newCount}, nil
}
