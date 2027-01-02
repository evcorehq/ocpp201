# Changelog

All notable changes to this project are listed in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
with the section names of Conventional Changelog. The project follows
[Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### ⚠ BREAKING CHANGES

- `store.Store` has the new method `Transaction`, which returns a transaction
  with its events. `memstore.Store` has it already. The Dispatcher reads the
  transaction of a TransactionEventRequest without an EVSE, when the Charging
  Station is pending.
  ([#103](https://github.com/evcorehq/ocpp201/issues/103))
- `chargingstation.Instruction` has the new field `Events`, a slice of
  `chargingstation.Event`, and `chargingstation.Message` has `TransactionId`. A
  store must keep them. An instruction that an older version stored still loads.
  `Events` replaces the field `Transactions`, which no release has.
  ([#68](https://github.com/evcorehq/ocpp201/issues/68),
  [#91](https://github.com/evcorehq/ocpp201/issues/91))
- `chargingstation.Instruction` has the new field `Done`, and a store must keep
  it. `Done` is a slice, so Go code can no longer compare two values of
  `Instruction` with `==`.
  ([#47](https://github.com/evcorehq/ocpp201/pull/47))
- `chargingstation.Message` has the new field `CertificateType`. A store
  must keep it. An instruction that an older version stored still loads.
  ([#57](https://github.com/evcorehq/ocpp201/pull/57))

### Bug Fixes

- A pending Charging Station cannot answer a trigger for one EVSE with an
  event of a transaction that the CSMS knows on another EVSE (B02.FR.09).
  Before, an event that left out its EVSE (E01.FR.16) counted for the trigger
  of any EVSE, also when an earlier event of the transaction had named its
  EVSE before the status Pending. The transaction that the CSMS did ask then
  got `SecurityError`. An event that names another EVSE than the one that
  the CSMS knows for its transaction gets `SecurityError` too. A repeat of
  an event stays as the Charging Station sent it (E13.FR.02). The new method
  `chargingstation.ChargingStation.Repeats` says whether a message is one.
  ([#103](https://github.com/evcorehq/ocpp201/issues/103))
- `chargingstation.ChargingStation.MaySend` holds a transaction to one EVSE.
  Before, a pending Charging Station with triggers for EVSE 1 and 2 could send
  two events of one transaction, when those left out the EVSE (E01.FR.16). The
  second one got an answer, and the event of the other EVSE got
  `SecurityError` (B02.FR.09, B02.FR.02). An event that the Charging Station
  sent before the status Pending no longer uses up the trigger for another
  EVSE than the one that its transaction names later. The search for the
  EVSE of each transaction has at most 1,024 steps, first with the
  transactions in the order in which they joined the search, then with the
  one that has the most events first. Some cases with dozens of triggers need
  more, and their event is refused: the CSMS cannot check it.
  `chargingstation.Event` has the new field `Free` for such an event. A store
  must keep it. An event that an older version stored still loads.
  ([#100](https://github.com/evcorehq/ocpp201/issues/100))
- A trigger for one EVSE also gets free when the event that names another
  EVSE for the transaction ends a trigger for every EVSE. Before, the event
  from before the status Pending kept the trigger, and the event that the
  trigger asked for got `SecurityError` (B02.FR.02).
  ([#105](https://github.com/evcorehq/ocpp201/issues/105))
- A trigger that gets free is also free for the events that came in between.
  An event that a Charging Station sent before the status Pending holds the
  trigger of an EVSE until its transaction names another EVSE. Before, an
  event that came in between could not move to that trigger, so the event
  that the other trigger asked for got `SecurityError` (B02.FR.02). The
  trigger takes every event since the Charging Station accepted it. The
  earlier event goes when an event that a trigger asked for has its last
  place, so that one can still come again (E13.FR.02).
  `chargingstation.Instruction` has the new field `Since` for that. A store
  must keep it. An instruction that an older version stored still loads: it
  takes only the events after the one that held it.
  ([#104](https://github.com/evcorehq/ocpp201/issues/104))
- The instructions of a pending Charging Station keep every event that they
  may have asked for. The limit of 256 events, which no release has, forgot
  the oldest ones, so a transaction could send a second event for a trigger
  for every EVSE (B02.FR.09).
  ([#101](https://github.com/evcorehq/ocpp201/issues/101))
- Only the Variable `BasicAuthPassword` of the Component `SecurityCtrlr`, each
  without an instance, is the password of the Charging Station. Before, a
  Variable of that name in a Component with an instance or an EVSE counted too,
  and the package `credentials` read only the first one. So the CSMS could keep
  the old password after the Charging Station accepted the new one (A01.FR.03).
  `credentials.Sending` also refuses a request that sets the password twice
  (B05.FR.13).
  ([#98](https://github.com/evcorehq/ocpp201/issues/98))
- The search for the place of an event of a pending Charging Station no
  longer grows with each TransactionEventRequest that a trigger asked for. An
  instruction keeps an event only when it can be the one that asked for it,
  and the events that can have one place only stay out of the search. Before,
  64 triggers for the events of 4 transactions cost 366 ms for each message
  and 395 KB for the Charging Station. Now they cost less than 2 ms and 17 KB.
  The kept events still add up: the state of a pending Charging Station, and
  the time to read it, grow with the events that it sends for its triggers. A
  Charging Station that sends only what the CSMS asked for gets the same
  answers.
  ([#95](https://github.com/evcorehq/ocpp201/issues/95))
- `chargingstation.ChargingStation.MaySend` allows a repeat of a
  TransactionEventRequest that a trigger asked for. A pending Charging Station
  sends it again when the answer got lost (E13.FR.02), also after other
  messages (Part 2, E, section 1.3.2). Before, the repeat got `SecurityError`,
  which B02.FR.09 has only for a message that the CSMS did not ask for.
  `chargingstation.Message` and `chargingstation.Event` have the new field
  `SeqNo`. `Triggered` also returns the instructions that an event completed,
  each with that event. A store must keep them. They end when a
  BootNotificationRequest gets another status than Pending.
  ([#93](https://github.com/evcorehq/ocpp201/issues/93))
- `chargingstation.ChargingStation.MaySend` refuses an event of an EVSE that no
  trigger named (B02.FR.09). Before, a pending Charging Station with triggers
  for EVSE 1 and 2 could send an event of EVSE 3, after an event without its
  EVSE. `Sent` now keeps every trigger that an event may have completed, so a
  requested event is never refused (B02.FR.02).
  ([#91](https://github.com/evcorehq/ocpp201/issues/91))
- A pending Charging Station can send every TransactionEventRequest that two
  triggers asked for (B02.FR.02). Before, an event without its EVSE could count
  for the trigger of another EVSE, and a later event got `SecurityError`.
  ([#89](https://github.com/evcorehq/ocpp201/issues/89))
- `Dispatcher.Sending` refuses an `ocppCsmsUrl` with a user or a password, such
  as `wss://user:password@csms.example.com`. A WebSocket URL has no place for
  them (RFC 6455, section 3).
  ([#87](https://github.com/evcorehq/ocpp201/issues/87))
- `Dispatcher.Sending` refuses an `ocppCsmsUrl` that is no URL of RFC 3986, such
  as `wss://csms.example.com:notaport/ocpp`, or that has a fragment (Datatypes,
  section 2.35; Part 4, section 3.1.1). Before, it checked only the scheme and
  the start of the host.
  ([#85](https://github.com/evcorehq/ocpp201/issues/85))
- `Dispatcher.Sending` refuses a SetNetworkProfile whose `preferredNetwork` is
  not a mobile country code and a mobile network code, such as `20404`
  (Datatypes, section 2.3).
  ([#82](https://github.com/evcorehq/ocpp201/issues/82))
- `Dispatcher.Sending` refuses an identity that no Charging Station can connect
  with, such as `CS:1` or an empty one: in SetVariables, for
  SecurityCtrlr.Identity (Part 4, section 3.1.1).
  ([#80](https://github.com/evcorehq/ocpp201/issues/80))
- `Dispatcher.Sending` refuses an `ocppCsmsUrl` without a host, such as `wss:`,
  or with a scheme other than `ws` and `wss` (Datatypes, section 2.35; Part 4,
  section 3.1.1).
  ([#78](https://github.com/evcorehq/ocpp201/issues/78))
- The CSMS no longer sends a language that is no language tag of RFC 5646, such
  as `en_US`, or a message with format URI whose content is no URI (C01.FR.17,
  O01.FR.17 and O02.FR.12; Enumerations, section 3.51). `Dispatcher.Sending`
  refuses the request, and an answer of the Decider counts as no answer.
  ([#74](https://github.com/evcorehq/ocpp201/issues/74))
- An answer to GetCertificateStatus whose `ocspResult` is no OCSPResponse, DER
  and then base64 encoded, counts as no answer. The Charging Station gets
  status Failed (M06.FR.08 and M06.FR.09). The same holds for status Accepted
  with an OCSPResponse that is only an error (M06.FR.04).
  ([#75](https://github.com/evcorehq/ocpp201/issues/75))
- `Dispatcher.Sending` refuses an `ocppCsmsUrl` without the scheme of a URL, and
  a firmware signature that is not base64 encoded (Datatypes, sections 2.35 and
  2.24). An `exiResponse` that is not base64 encoded counts as no answer
  (Messages, section 1.16.2).
  ([#76](https://github.com/evcorehq/ocpp201/issues/76))
- The CSMS reads an integer such as `1.0` or `1e0` in the message of a pending
  station, and in the answer to a request for variables or monitors. Before, it
  answered SecurityError to a message that it had asked for (B02.FR.02), and
  `dispatch.CheckAnswer` returned `ErrWrongAnswer`.
  ([#72](https://github.com/evcorehq/ocpp201/issues/72))
- `Dispatcher.Sending` refuses a checksum that is not 32 hexadecimal digits in
  PublishFirmwareRequest and UnpublishFirmwareRequest (Messages, sections
  1.41.1 and 1.63.1).
  ([#70](https://github.com/evcorehq/ocpp201/issues/70))
- A trigger for the TransactionEvent of every EVSE lets a pending station send
  each transaction only once, also when the event has no `evse`. Before, it
  could send the events of one transaction without end (B02.FR.09). Each EVSE
  still sends one event, and a trigger for one EVSE still ends with it.
  ([#68](https://github.com/evcorehq/ocpp201/issues/68))
- `Dispatcher.Sending` refuses a location that does not begin with the scheme of
  a URI in GetLogRequest, PublishFirmwareRequest and UpdateFirmwareRequest
  (Datatypes, sections 2.24
  and 2.29; Messages, section 1.41.1).
  ([#65](https://github.com/evcorehq/ocpp201/issues/65))
- `Dispatcher.Sending` refuses a certificate that is not PEM encoded in
  CertificateSignedRequest, InstallCertificateRequest and UpdateFirmwareRequest
  (A00.FR.507). It also refuses a
  PEM block that is no certificate, such as a private key, also when its lines
  are indented.
  ([#63](https://github.com/evcorehq/ocpp201/issues/63),
  [#66](https://github.com/evcorehq/ocpp201/issues/66))
- `Dispatcher.Sending` refuses a SetVariablesRequest that sets a variable twice,
  also when only one of the entries has an empty instance (B05.FR.13).
  ([#60](https://github.com/evcorehq/ocpp201/issues/60))
- `Dispatcher.Sending` refuses an UpdateFirmwareRequest that has a signature
  without a signingCertificate, or the reverse (L01.FR.09 and L01.FR.11). An
  update that has neither is use case L02, and is still allowed.
  ([#61](https://github.com/evcorehq/ocpp201/issues/61))
- A trigger for every EVSE lets each of them send one message while the status
  is Pending (F06.FR.11, B02.FR.09). Before, it let them send without end. A
  TransactionEventRequest may leave out its evse (E01.FR.16), and then it does
  not tell which EVSE sends, so the limit does not cover it.
  ([#47](https://github.com/evcorehq/ocpp201/pull/47))
- A trigger that the Charging Station completed before its status became Pending
  no longer lets it send the message again (B02.FR.09).
  ([#47](https://github.com/evcorehq/ocpp201/pull/47))
- A `Decider` that returns an answer without a required field, and no error,
  gives no answer. The Charging Station then gets the fallback of the spec, such
  as Rejected (A02.FR.12). Before, it got InternalError.
  ([#47](https://github.com/evcorehq/ocpp201/pull/47))
- A report without characteristics keeps those that an earlier report gave to the
  variable. Before, a SummaryInventory deleted the data type, the limits and the
  allowed values of a FullInventory.
  ([#53](https://github.com/evcorehq/ocpp201/issues/53))
- `dispatch.CheckAnswer` takes an absent instance and an empty one as the same
  (B06.FR.15). Before, such an answer was for another request.
  ([#54](https://github.com/evcorehq/ocpp201/issues/54))
- An idToken of type NoAuthorization is accepted also when the answer of the
  `Decider` has no JSON form (C02.FR.02).
  ([#55](https://github.com/evcorehq/ocpp201/issues/55))
- `chargingstation.ChargingStation.RecordMeterValues` keeps the last request that
  arrived, as `ReportStatus` does. Before, a Charging Station that set a fast
  clock back kept old values until the clock caught up.
  ([ocpp16#65](https://github.com/evcorehq/ocpp16/issues/65))
- `dispatch.CheckAnswer` also checks the answer to a signed CALL, such as
  SetVariables-Signed. Before, it returned nil.
  ([#47](https://github.com/evcorehq/ocpp201/pull/47))
- `chargingstation.ChargingStation.ReportStatus` keeps the last report that
  arrived. Before, it dropped each report with an older timestamp, so a Charging
  Station that set a fast clock back kept an old status until the clock caught
  up.
  ([#49](https://github.com/evcorehq/ocpp201/pull/49))
- A trigger for every EVSE ends when an accepted Charging Station sends the
  message. Before, it stayed, and after a reboot into Pending the other EVSEs
  could send a message that nobody asked for since (B02.FR.09). When the
  Charging Station did not answer the trigger before the reboot, it still counts
  after it.
  ([#57](https://github.com/evcorehq/ocpp201/pull/57))
- A trigger for one certificate lets a pending Charging Station send a
  SignCertificateRequest for that certificateType only (A02.FR.13 and
  B02.FR.09). A request without a certificateType fits each trigger, and
  SignCombinedCertificate allows every type.
  ([#57](https://github.com/evcorehq/ocpp201/pull/57))

### Documentation

- The testing guide names PostgreSQL 16, the oldest version that EVCore supports,
  in place of 19.

## [v0.8.1] - 2027-01-01

### Bug Fixes

- `dispatch.Dispatcher.Answered` takes a trigger as accepted only when the
  answer is valid. An answer such as `{"STATUS":"Accepted"}`, or one with an
  unknown field, let a pending station send the message (B02.FR.09).
- `dispatch.Dispatcher.HandleCall` saves the end of a trigger before it handles
  the message. When the store cannot save it, the Charging Station gets
  InternalError and can send the message again. Before, it got the CALLRESULT,
  and could send the message of one trigger twice (B02.FR.09).
- The time of a leap second with a fraction, such as `23:59:60.9Z`, no longer
  comes after a later time.

## [v0.8.0] - 2026-12-31

### Features

- `dispatch.CheckAnswer` finds an answer that does not belong to its request: a
  SetVariables, GetVariables or SetVariableMonitoring response with too few or
  too many results, or with results for other variables (B05.FR.01 to B05.FR.03,
  B06.FR.01 to B06.FR.03, N04.FR.01, N04.FR.02), and a ClearVariableMonitoring
  response without a result for each id (N06.FR.05).

### Bug Fixes

- `Dispatcher.Sending` refuses a charging profile with a `recurrencyKind` whose
  `chargingProfileKind` is not Recurring ("Only when chargingProfileKind of a
  ChargingProfile is Recurring", K01.FR.60).
- `memstore.Store.Transactions` gives no transaction for a negative limit. It
  did panic.
- `Dispatcher.Sending` refuses each request with a missing or wrong field, and a
  message that the CSMS does not send, with `ErrInvalidCall`. Before, it checked
  only the messages that have a rule for the CSMS.
- **BREAKING:** In status Pending, a Charging Station may send the message of a
  TriggerMessage, a GetBaseReport or a GetReport only after it accepted that
  CALL (B02.FR.09, F06.FR.04), and only once when the CALL asks for one message.
  Before, a CALL that the station refused, or that never went out, let it send
  the message without end. Call the new `Dispatcher.Answered` with each answer
  of the station. `ChargingStation.Triggered` returns the new type
  `Instruction`, and a store must keep all of its fields.
- **BREAKING:** `ChargingStation.MaySend` takes the new type `Message`. A
  trigger for one connector does not let the station send the message of another
  one, and a report needs the `requestId` of the CSMS.
- A message that was triggered stays allowed when the station boots again and
  gets the status Pending again. Before, the rest of a report got SecurityError.
- A message that a TriggerMessage, a GetBaseReport or a GetReport asked for is
  taken in status Pending also when that CALL went out before the CSMS answered
  Pending (B02.FR.02, B02.FR.09). Before, it got SecurityError.
- The new `Dispatcher.Discard` ends the instruction of a CALL that never went
  out. Before, an answer with its message ID let the station send the message.
- `Dispatcher.HandleCall` and `Dispatcher.Sending` handle a signed CALL as the
  normal message in it ("it SHALL extract the encapsulated normal message", Part
  4, section 7.2). Before, a signed BootNotification got NotImplemented, and a
  signed CALL of the CSMS went round the rules for the CSMS.
- The rules of `ocpp201j` v1.2.3 apply. A
  PublishFirmwareStatusNotificationRequest with status Published needs a
  location (Part 2, Messages, section 1.42.1), and a dateTime can have a leap
  second (RFC 3339, section 5.7). A signed message with a wrong JWS Unprotected
  Header is refused (Part 4, section 7.1).

### Build System

- Each pull request runs the strictness suite of `ocpp-conformance`: rules of the
  OCPP spec against the real engine, built with the change. `AGENTS.md` says what
  to do when a rule fails.
- CI keeps the Go modules and the compiled code between runs, and skips its jobs
  on `main` when a pull request passed with the same files.
- `govulncheck` runs in the Test job of a pull request. The Security workflow
  runs every Sunday only.
- `scripts/release.sh` does not fuzz again: Full tests did it for the same files.

## [v0.7.0] - 2026-12-30

### Features

- `dispatch.Config.ReceivedAt` says when the message arrived. The events carry
  that time, and the answers carry the current time.

### Documentation

- The doc of `credentials.Store` says that the store refuses a lower security
  profile (A05.FR.07).
- `CONTRIBUTING.md` says when the module path needs the major version, such as
  `/v2`.

### Build System

- CI shows the last diagnostic of a tool also when its output has no line break
  at the end.
- `scripts/release.sh` also stops for an untracked file, and removes the local
  tag when a hook or a rule declines it at every push address of origin, so the
  release can run again.
- `make api-diff`, the check for a breaking change in CI and the annotations of
  CI handle a base without a `go.mod`, a long list of commits and a file name
  with a comma.

## [v0.6.0] - 2026-12-29

### ⚠ BREAKING CHANGES

- `Dispatcher.Sending` returns `ErrInvalidCall` for each CALL that breaks a rule
  of the use cases in Part 2, for example a TxProfile without a transactionId
  (K01.FR.03). It checked only K10.FR.02 before. The package documentation lists
  the rules.
- An answer of the Decider that breaks a rule of the spec counts as no answer:
  the Charging Station gets the fallback, or CALLERROR InternalError. The rules
  are for the answers to Authorize (C01.FR.22 and C07.FR.13 to C07.FR.17) and
  TransactionEvent (C02.FR.02).
- `Dispatcher.HandleCall` returns the error of the Decider next to the fallback.
  Before, that error was lost. A caller must send the message also when the
  error is not nil, as before.

### Build System

- `make test-fuzz` fails when a package does not compile. Before, it left out the
  fuzz targets of that package and passed.
- CI also shows the compile errors of `go vet` at their line in the pull request.

## [v0.5.1] - 2026-12-29

### Bug Fixes

- A TransactionEventRequest with an idToken of type NoAuthorization, for example
  a start by button, gets status Accepted when the Decider gives no answer (Part
  2, C02.FR.02). It got CALLERROR InternalError. The other fields of an answer
  without `idTokenInfo` still go to the Charging Station.

### Build System

- On macOS too, `make test-coverage` fails when a test fails, and
  `make test-bench` when a benchmark fails.

## [v0.5.0] - 2026-12-29

### ⚠ BREAKING CHANGES

- `Dispatcher.Sending` refuses a ClearChargingProfileRequest that breaks a rule
  of the CSMS, with `dispatch.ErrInvalidCall`. The request must have either
  `chargingProfileId`, or `chargingProfileCriteria` with `evseId`,
  `chargingProfilePurpose` or `stackLevel` (Part 2, K10.FR.02).

### Features

- `dispatch.ErrInvalidCall` reports a CALL that breaks a rule that the spec
  gives to the CSMS, beyond the fields of the message.

## [v0.4.0] - 2026-12-29

### Features

- Package `dispatch` answers PublishFirmwareStatusNotification, which a Local
  Controller sends while it publishes firmware (use case L03), and keeps it as an
  event. Before, it answered with CALLERROR NotSupported.

### Build System

- `scripts/release.sh` stops when the Full tests workflow did not pass for the
  files that it releases.
- CI and the Weekly workflow run the tests on the latest stable Go only. The
  other CI jobs still compile the module with the minimum version in `go.mod`.
- CI runs the short checks in one job. The Weekly workflow runs on Sundays and on
  `release/` branches, not on each merge to `main`. The Dependency Review
  workflow is removed; `govulncheck` still checks each pull request.
- The workflow Weekly is now Full tests, and Weekly Security is now Security.

## [v0.3.0] - 2026-12-28

### ⚠ BREAKING CHANGES

- The package `session` is gone. Use `github.com/evcorehq/ocpp/session`. A
  version engine holds only what the spec defines for its version (ADR 0042 in
  evcorehq/ocpp).
- The packages under `grpc` are gone. Use `github.com/evcorehq/ocpp/grpc201`. The
  module no longer needs `ocppapi`, gRPC or protobuf.
- `credentials.Sending` returns a plain function type.
- The function that `credentials.Answered` returns takes the Action and the
  message ID of the CALL, in place of an `ocppcore.PendingCall`.
- The example `examples/csms` moved to `github.com/evcorehq/ocpp/examples/csms201`,
  next to the session that it runs.

### Documentation

- Each package has a README with its overview, its examples if it has any, and an
  index. `make readmes` writes them from the Go doc comments, and CI checks
  them.
- New examples: the whole engine for one message on the module page, a Decider
  with a list of tokens, the store port and the outbox.

## [v0.2.0] - 2026-12-28

### ⚠ BREAKING CHANGES

- `decider.Decider` has four new methods, one for each new message.

### Features

- ISO 15118: the Dispatcher asks the CSMS for the answer to
  Get15118EVCertificate, GetCertificateStatus, NotifyEVChargingNeeds and
  NotifyEVChargingSchedule. The last two give an event, with the answer.

### Build System

- A release tag must have a signature of the maintainer again.
- `scripts/annotate-go-diagnostics.sh` also works with bash 3.2, the version of
  macOS. Its tests failed there, so `scripts/release.sh` stopped before the tag.
- Dependabot looks for new versions on the first day of every other month, at
  00:00 UTC, and no longer every Monday.

## [v0.1.0] - 2026-12-26

The first release. The API can change in any version before v1.0.0.

### ⚠ BREAKING CHANGES

- `store.Store` replaces the port of each aggregate. `chargingstation`,
  `transaction` and `devicemodel` take and give the messages of the spec, so
  their old methods are gone.
- `events.MessageReceived` replaces the events port `Publisher`.
- The package `postgres` is gone.

### Features

- Smart charging: the Command API sends ClearChargingProfile,
  GetChargingProfiles, GetCompositeSchedule and SetChargingProfile, and the
  Dispatcher answers ClearedChargingLimit, NotifyChargingLimit and
  ReportChargingProfiles. Each of these three gives an event.
- `events.CallRefused`: the event of a CALL that got a CALLERROR because its
  payload breaks a rule or its Action has no handler. It keeps the payload, so
  the CSMS can find what a discarded TransactionEventRequest reported. The
  Dispatcher saves it, and the Events API sends it as `CallRefused`.
- `examples/csms`: a whole CSMS in one process, without a database. Start
  it with `go run github.com/evcorehq/ocpp201/examples/csms@latest`.
- Answer every message that a Charging Station sends in the Core and
  Advanced Security profiles (`dispatch`), run the CALLs of a connection
  (`session`), serve the Command, Events and Data APIs and ask the Decider
  over gRPC (`grpc/...`). A message gives one domain event with the JSON of
  the spec ([ADR 0001](docs/adr/0001-one-event-per-message.md)). The store
  port adds to a transaction and to a device model instead of replacing
  them. The package `postgres` is gone: the tables belong to
  `evcorehq/ocpp`.
- Send no CALL to a Charging Station whose last BootNotificationResponse was
  Rejected (B03.FR.03), and no RequestStartTransaction or
  RequestStopTransaction in status Pending (B02.FR.05).
  `ChargingStation.MayReceive` decides it, `Dispatcher.Sending` returns
  `dispatch.ErrNotAccepted`, and the Command API answers FailedPrecondition
  (`command.ErrNotAccepted`).
- Add the package `credentials`: a new password (SetVariables,
  BasicAuthPassword) and a higher security profile (SetNetworkProfile) take
  effect with the answer or the connection of the Charging Station (A01, A05).
- Add the package skeleton: the Charging Station and Transaction
  aggregates, the device model, the store, Decider and events ports and the
  in-memory store.

### Build System

- A release tag needs no signature for now.
- Require the released versions of the modules: `ocpp201j` v1.2.0, and v0.1.0 of
  `ocppapi`, `ocppcore`, `ocppj-ws` and `ocppsecurity`.
- Add bats tests of the release scripts (`scripts/*.bats`, from the shared
  template), the `make test-scripts` target and the CI job "Script tests",
  which the required checks now include.
- Add the shared tooling of the evcore Go repositories: CI (lint, tests with
  the race detector, API diff), Makefile, release script, docs layout,
  AGENTS.md and the license files.
- Restore the Dependency Review workflow: it checks the dependencies a pull
  request adds or changes, now that the dependency graph is on.
- Rename the PostgreSQL test setting `DATABASE_URL` to
  `OCPP_DATABASE_URL` in the Makefile and CI, the name the other evcore
  repositories use.
- Adopt the testing policy in [docs/testing.md](docs/testing.md): each test
  file has one level (unit, functional or integration) set by its name and
  build constraint. CI runs every level under `-race`, holds each package
  to 70% coverage and checks the level of each test file. New `make`
  targets: `check`, `test-unit`, `test-functional`, `test-integration`,
  `test-coverage-html`, `lint-levels`. The `postgres`, `race`, `fuzz` and
  `bench` build tags, `make test-postgres`, `make test-all` and the
  "PostgreSQL 19 tests" CI job are gone: integration tests will start
  PostgreSQL 19 with Testcontainers, through `testdb` of
  `github.com/evcorehq/testkit`.
  ([#7](https://github.com/evcorehq/ocpp201/pull/7))

### Documentation

- Add the README, AGENTS.md and package documentation: the CSMS side of
  OCPP 2.0.1, what it does and never does, and the OCPP 2.0.1 terminology.
