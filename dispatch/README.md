# dispatch

```go
import "github.com/evcorehq/ocpp201/dispatch"
```

Package dispatch answers the CALLs of OCPP 2.0.1 Charging Stations on the CSMS
side.

[Dispatcher.HandleCall] takes a CALL and returns the CALLRESULT or the CALLERROR
that answers it. It checks the request against the spec, asks the Decider of the
CSMS for a business answer where the message needs one, saves what the Charging
Station reported together with its event, and only then answers. So an answered
message is never lost.

A Charging Station whose last BootNotificationResponse was not Accepted gets
CALLERROR SecurityError for the messages that it may not send yet (B01.FR.10,
B02.FR.09, B03.FR.07). Such a message leaves no event. [Dispatcher.Sending]
notes the messages that the CSMS asks for, which the station may send in status
Pending. It refuses the CALLs that the CSMS may not send before it accepted the
station (B02.FR.05, B03.FR.03).

Any other CALL whose payload breaks a rule, or whose Action has no handler, gets
a CALLERROR and leaves an [events.CallRefused] with its payload. The Charging
Station can discard the message, and the CSMS can still find what it reported.

When the Decider gives no answer, the Dispatcher sends the fallback of ADR 0017
in evcorehq/ocpp:

- BootNotification: status Pending, with [BootRetryInterval].
- SignCertificate: status Rejected (A02.FR.12).
- TransactionEvent without an idToken: an empty TransactionEventResponse,
  because every field of it is optional.
- Get15118EVCertificate: status Failed, with an empty exiResponse.
- GetCertificateStatus: status Failed (M06.FR.04).
- NotifyEVChargingNeeds: status Rejected (K15.FR.04).
- DataTransfer when no Decider is set: status UnknownVendorId (P02.FR.06),
  because the CSMS then implements no vendorId.
- Every other message: CALLERROR InternalError. The Charging Station sends a
  TransactionEvent again (E13).

The CSMS gets the charging profiles and the charging limits that a Charging
Station reports (use cases K09 and K12 to K14) as events. The engine does not
keep them: a charging profile belongs to the CSMS that set it.

The one message that a Charging Station sends and that gets CALLERROR
NotSupported is PublishFirmwareStatusNotification, because no certification
profile uses it.

## Example

The Charging Station reports a connector, and the store keeps the report.

```go
ctx := context.Background()
memory := memstore.New()
dispatcher := dispatch.New(dispatch.Config{
    Store: memory, Decider: nil, Now: nil,
})

identity, err := ocpp201j.NewChargingStationIdentity("CS001")
if err != nil {
    fmt.Println(err)

    return
}

messageId, err := ocpp201j.NewMessageId("19223201")
if err != nil {
    fmt.Println(err)

    return
}

call, err := ocpp201j.NewCall(
    messageId, ocpp201j.ActionStatusNotification,
    json.RawMessage(`{"timestamp":"2026-12-25T10:00:00Z",
        "connectorStatus":"Available","evseId":1,"connectorId":1}`),
)
if err != nil {
    fmt.Println(err)

    return
}

answer, err := dispatcher.HandleCall(ctx, identity, call)
if err != nil {
    fmt.Println(err)

    return
}

frame, err := answer.MarshalJSON()
if err != nil {
    fmt.Println(err)

    return
}

station, err := memory.ChargingStation(ctx, identity)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println(string(frame))

for _, report := range station.Statuses() {
    fmt.Println(report.Request.EvseId(), report.Request.ConnectorStatus())
}
```

Output:

```text
[3,"19223201",{}]
1 Available
```

## Config

| Field | Type | What it holds |
| --- | --- | --- |
| `Store` | `store.Store` | Store keeps what the Charging Stations report, and the events. |
| `Decider` | `decider.Decider` | Decider gives the business answers of the CSMS. When it is nil, every business answer is the fallback of the spec. |
| `Now` | `func() time.Time` | Now returns the current time of the CSMS. When it is nil, the Dispatcher uses time.Now. |

## Reference

| Name | What it is |
| --- | --- |
| [`Config`](https://pkg.go.dev/github.com/evcorehq/ocpp201/dispatch#Config) | Config holds what a Dispatcher needs. |
| [`Dispatcher`](https://pkg.go.dev/github.com/evcorehq/ocpp201/dispatch#Dispatcher) | Dispatcher answers the CALLs of Charging Stations. |
| [`New`](https://pkg.go.dev/github.com/evcorehq/ocpp201/dispatch#New) | New returns a Dispatcher with the given Config. |
| [`BootRetryInterval`](https://pkg.go.dev/github.com/evcorehq/ocpp201/dispatch#BootRetryInterval) | BootRetryInterval is the interval, in seconds, of the BootNotificationResponse with status Pending that the Dispatcher sends when the Decider gives no answer: the time before the Charging Station sends the next BootNotificationRequest (B02.FR.08). |
| [`DeciderTimeout`](https://pkg.go.dev/github.com/evcorehq/ocpp201/dispatch#DeciderTimeout) | DeciderTimeout is how long the Dispatcher waits for an answer of the Decider before it sends the fallback. |
| [`ErrNotAccepted`](https://pkg.go.dev/github.com/evcorehq/ocpp201/dispatch#ErrNotAccepted) | ErrNotAccepted reports a CALL that the CSMS may not send, because it has not accepted the Charging Station (B02.FR.05 and B03.FR.03). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp201/dispatch).
This package is part of [`ocpp201`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[BootRetryInterval]: https://pkg.go.dev/github.com/evcorehq/ocpp201/dispatch#BootRetryInterval
[Dispatcher.HandleCall]: https://pkg.go.dev/github.com/evcorehq/ocpp201/dispatch#Dispatcher.HandleCall
[Dispatcher.Sending]: https://pkg.go.dev/github.com/evcorehq/ocpp201/dispatch#Dispatcher.Sending
[events.CallRefused]: https://pkg.go.dev/github.com/evcorehq/ocpp201/events#CallRefused
