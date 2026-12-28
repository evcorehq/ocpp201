# memstore

```go
import "github.com/evcorehq/ocpp201/memstore"
```

Package memstore is an in-memory adapter of the store port.

Use it in tests, and in projects that embed the engine and keep no state between
two runs. It is safe for concurrent use. It also reads its state for the Data
API (package grpc201/data of evcorehq/ocpp).

## Example

Save a Charging Station and load it again. Identities are case-insensitive, so
"cs001" finds "CS001".

```go
ctx := context.Background()
memory := memstore.New()

identity, err := ocpp201j.NewChargingStationIdentity("CS001")
if err != nil {
    fmt.Println(err)

    return
}

err = memory.SaveChargingStation(ctx, chargingstation.New(identity))
if err != nil {
    fmt.Println(err)

    return
}

other, err := ocpp201j.NewChargingStationIdentity("cs001")
if err != nil {
    fmt.Println(err)

    return
}

station, err := memory.ChargingStation(ctx, other)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println(station.Identity())
```

Output:

```text
CS001
```

## Reference

| Name | What it is |
| --- | --- |
| [`Store`](https://pkg.go.dev/github.com/evcorehq/ocpp201/memstore#Store) | Store keeps everything in memory. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/ocpp201/memstore#New) | New returns an empty Store. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp201/memstore).
This package is part of [`ocpp201`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
