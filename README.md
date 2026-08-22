# CryoVac

CryoVac models semiconductor process vacuum chamber control: cryogenic pump regeneration,
ion gauge monitoring, roughing valve interlocks, and high-vacuum chamber management.

## Key flows

- `app.RequestRegen` → `purge.Coordinator.RunRegen` → `cryopump.Controller.Start`
- `fsm.PumpMachine.Transition` emits via `cryopump.Emitter` only on legal transitions
- `store.ChamberStore.Snapshot` deep-copies via `model.ChamberState.Clone`
- Regen hold window uses `config.RegenHoldWindow` and `clock.ProcessClock`
- Pump leases use `interlock.Pumps.Acquire` with `defer lease.Release()`

## Build

```bash
go build ./...
go test ./...
go run ./cmd/cryovac
```

Operator panel: `http://localhost:8742/`
