package keeper_test

import (
	"testing"

	"counter/x/counter/keeper"
	"counter/x/counter/types"
)

func TestGetCount(t *testing.T) {
	f := initFixture(t)
	qs := keeper.NewQueryServerImpl(f.keeper)

	// Test query returns 0 initially
	resp, err := qs.GetCount(f.ctx, &types.QueryGetCountRequest{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Count != 0 {
		t.Errorf("expected count 0, got %d", resp.Count)
	}

	// Set counter to 42 and verify query
	if err := f.keeper.Counter.Set(f.ctx, 42); err != nil {
		t.Fatalf("failed to set counter: %v", err)
	}

	resp, err = qs.GetCount(f.ctx, &types.QueryGetCountRequest{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Count != 42 {
		t.Errorf("expected count 42, got %d", resp.Count)
	}
}

func TestGetCountAfterOperations(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)
	qs := keeper.NewQueryServerImpl(f.keeper)

	// Increment 3 times
	for i := 0; i < 3; i++ {
		_, err := ms.Increment(f.ctx, &types.MsgIncrement{Sender: "cosmos1test"})
		if err != nil {
			t.Fatalf("unexpected error on increment: %v", err)
		}
	}

	// Verify count is 3
	resp, err := qs.GetCount(f.ctx, &types.QueryGetCountRequest{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Count != 3 {
		t.Errorf("expected count 3, got %d", resp.Count)
	}

	// Decrement once
	_, err = ms.Decrement(f.ctx, &types.MsgDecrement{Sender: "cosmos1test"})
	if err != nil {
		t.Fatalf("unexpected error on decrement: %v", err)
	}

	// Verify count is 2
	resp, err = qs.GetCount(f.ctx, &types.QueryGetCountRequest{})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.Count != 2 {
		t.Errorf("expected count 2, got %d", resp.Count)
	}
}
