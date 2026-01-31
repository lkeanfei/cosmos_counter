package keeper_test

import (
	"testing"

	"counter/x/counter/keeper"
	"counter/x/counter/types"
)

func TestIncrement(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)

	// Test increment from 0 to 1
	resp, err := ms.Increment(f.ctx, &types.MsgIncrement{Sender: "cosmos1test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.NewCount != 1 {
		t.Errorf("expected count 1, got %d", resp.NewCount)
	}

	// Test multiple increments
	resp, err = ms.Increment(f.ctx, &types.MsgIncrement{Sender: "cosmos1test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.NewCount != 2 {
		t.Errorf("expected count 2, got %d", resp.NewCount)
	}

	resp, err = ms.Increment(f.ctx, &types.MsgIncrement{Sender: "cosmos1test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.NewCount != 3 {
		t.Errorf("expected count 3, got %d", resp.NewCount)
	}
}

func TestDecrement(t *testing.T) {
	f := initFixture(t)
	ms := keeper.NewMsgServerImpl(f.keeper)

	// Set initial count to 5
	if err := f.keeper.Counter.Set(f.ctx, 5); err != nil {
		t.Fatalf("failed to set counter: %v", err)
	}

	// Test decrement from 5 to 4
	resp, err := ms.Decrement(f.ctx, &types.MsgDecrement{Sender: "cosmos1test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.NewCount != 4 {
		t.Errorf("expected count 4, got %d", resp.NewCount)
	}

	// Test decrement to negative
	if err := f.keeper.Counter.Set(f.ctx, 0); err != nil {
		t.Fatalf("failed to set counter: %v", err)
	}

	resp, err = ms.Decrement(f.ctx, &types.MsgDecrement{Sender: "cosmos1test"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp.NewCount != -1 {
		t.Errorf("expected count -1, got %d", resp.NewCount)
	}
}
