# counter

**counter** is a blockchain built using Cosmos SDK and Tendermint and created with [Ignite CLI](https://ignite.com/cli).

## Overview

This is a **Simple Counter Chain** that demonstrates core Cosmos SDK concepts:

- **Module structure** - The module is organized in `x/counter/` with keeper, types, and module packages
- **Keeper pattern** - State management through the Keeper struct using `cosmossdk.io/collections`
- **Message types** - `MsgIncrement` and `MsgDecrement` for modifying the counter
- **State management** - Global counter value stored in KVStore

## Features

- **Increment Counter**: Increase the global counter by 1
- **Decrement Counter**: Decrease the global counter by 1
- **Query Counter**: Get the current counter value

## Get started

```bash
ignite chain serve
```

`serve` command installs dependencies, builds, initializes, and starts your blockchain in development.

### Proto Generation

After modifying .proto files, regenerate Go types:

```bash
ignite generate proto-go --yes
```

> **Note**: Requires Go 1.24.1 or later in your PATH.

### CLI Commands

**Increment the counter:**
```bash
counterd tx counter increment --from alice --chain-id counter
```

**Decrement the counter:**
```bash
counterd tx counter decrement --from alice --chain-id counter
```

**Query the current count:**
```bash
counterd query counter get-count
```

### Web Frontend

Ignite CLI offers a Vue-based frontend scaffolding:

```bash
ignite scaffold vue
```

For more information see the [monorepo for Ignite front-end development](https://github.com/ignite/web).

## Testing

Run unit tests:
```bash
make test-unit
```

Run all tests with race detection:
```bash
make test-race
```

## Project Structure

```
x/counter/
├── keeper/
│   ├── keeper.go           # Keeper struct with Counter collection
│   ├── genesis.go          # Init/Export genesis with counter state
│   ├── msg_server.go       # Message server factory
│   ├── msg_increment.go    # Increment handler
│   ├── msg_decrement.go    # Decrement handler
│   ├── query.go            # Query server factory
│   ├── query_count.go      # GetCount query handler
│   └── *_test.go           # Unit tests
├── types/
│   ├── keys.go             # Store keys including CounterKey
│   ├── genesis.go          # Genesis state with Count field
│   └── *.pb.go             # Generated protobuf types
└── module/
    └── module.go           # AppModule implementation
```

## Code Execution Path

When you run `counterd tx counter increment`, here's how the code flows:

```
CLI Command
    ↓
┌─────────────────────────────────────────────────────────────────┐
│ 1. Transaction Created with MsgIncrement                       │
│    types/tx.pb.go (generated from proto/tx.proto)              │
└─────────────────────────────────────────────────────────────────┘
    ↓
┌─────────────────────────────────────────────────────────────────┐
│ 2. Module Routes Message to Handler                            │
│    module/module.go → RegisterServices()                       │
│    types.RegisterMsgServer(registrar, keeper.NewMsgServerImpl) │
└─────────────────────────────────────────────────────────────────┘
    ↓
┌─────────────────────────────────────────────────────────────────┐
│ 3. MsgServer Receives the Message                              │
│    keeper/msg_server.go → NewMsgServerImpl()                   │
└─────────────────────────────────────────────────────────────────┘
    ↓
┌─────────────────────────────────────────────────────────────────┐
│ 4. Handler Executes Business Logic                             │
│    keeper/msg_increment.go → Increment()                       │
│                                                                 │
│    func (k msgServer) Increment(ctx, msg) {                    │
│        count := k.Counter.Get(ctx)  // Read from KVStore       │
│        newCount := count + 1                                   │
│        k.Counter.Set(ctx, newCount) // Write to KVStore        │
│        return &MsgIncrementResponse{NewCount: newCount}        │
│    }                                                            │
└─────────────────────────────────────────────────────────────────┘
    ↓
┌─────────────────────────────────────────────────────────────────┐
│ 5. State Persisted via Keeper                                  │
│    keeper/keeper.go → Counter collections.Item[int64]          │
│    Uses CounterKey prefix from types/keys.go                   │
└─────────────────────────────────────────────────────────────────┘
    ↓
Transaction Result Returned to CLI
```

**Key files in execution order:**
1. `types/tx.pb.go` - Message definition (generated)
2. `module/module.go` - Routes messages to handler
3. `keeper/msg_server.go` - Creates the server
4. `keeper/msg_increment.go` - **Your business logic**
5. `keeper/keeper.go` - Counter collection (state access)

## Release

Create and push a new tag:

```bash
git tag v0.1
git push origin v0.1
```

## Learn more

- [Ignite CLI](https://ignite.com/cli)
- [Tutorials](https://docs.ignite.com/guide)
- [Ignite CLI docs](https://docs.ignite.com)
- [Cosmos SDK docs](https://docs.cosmos.network)
- [Developer Chat](https://discord.com/invite/ignitecli)
