# 0001. One domain event for every message

- Status: Accepted
- Date: 2026-12-25

## Context

The Events API tells the CSMS what each Charging Station reported (ADR 0014
in evcorehq/ocpp). `ocpp16` has one Go type per domain event, and converts
each one by hand. OCPP 2.0.1 has 14 messages that give an event, and their
payloads are much larger: a TransactionEventRequest alone has over 40 fields.
One Go type and one conversion for each would copy the spec a third time,
after `ocpp201messages` and the proto files of `ocppapi`. A field that one
copy misses would be lost without an error.

OCPP 2.0.1 does not define events: they are a choice of the engine. The spec
only defines the messages.

## Decision

A message gives one domain event, `events.MessageReceived`. It holds the
Action, and the request and the response as the JSON of the spec.

- `Connected` and `Disconnected` tell of the connection, because no message
  reports it.
- `CallRefused` keeps a message that got a CALLERROR because its payload breaks
  a rule or its Action has no handler. The station can discard that message, so
  the event holds the payload as it came.
- Heartbeat, Authorize, SignCertificate, Get15118EVCertificate and
  GetCertificateStatus give no event. The first says nothing new, and the CSMS
  itself answered the others through the Decider port.
- The gRPC adapters convert between the JSON of the spec and the proto
  messages by the name of each field, in `grpc201` of evcorehq/ocpp. The options
  `spec_value` and `encoding` of the proto files say where the two differ.
- `ocpp201j` validates every payload, in both directions.

## Consequences

- An event cannot lose a field: a test sends every field of every message
  through the APIs and compares the JSON.
- A new message needs its proto message and one line in a handler, and no
  conversion code.
- A Go program that embeds the module decodes the JSON with
  `ocpp201j.DecodeRequest` before it reads a field.
- The conversion uses reflection, which is slower than code written by hand.
  No measurement shows yet that this matters.
