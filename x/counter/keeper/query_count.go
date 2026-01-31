package keeper

import (
	"context"
	"errors"

	"cosmossdk.io/collections"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"counter/x/counter/types"
)

// GetCount implements the Query.GetCount method.
// It returns the current global counter value.
func (q queryServer) GetCount(ctx context.Context, req *types.QueryGetCountRequest) (*types.QueryGetCountResponse, error) {
	if req == nil {
		return nil, status.Error(codes.InvalidArgument, "invalid request")
	}

	count, err := q.k.Counter.Get(ctx)
	if err != nil && !errors.Is(err, collections.ErrNotFound) {
		return nil, status.Error(codes.Internal, "internal error")
	}

	return &types.QueryGetCountResponse{Count: count}, nil
}
