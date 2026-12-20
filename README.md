# ocpp201

[![CI](https://github.com/evcorehq/ocpp201/actions/workflows/ci.yml/badge.svg)](https://github.com/evcorehq/ocpp201/actions/workflows/ci.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/evcorehq/ocpp201.svg)](https://pkg.go.dev/github.com/evcorehq/ocpp201)
[![Go version](https://img.shields.io/github/go-mod/go-version/evcorehq/ocpp201?logo=go)](#requirements)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

`ocpp201` is the CSMS side of OCPP 2.0.1 as an embeddable Go library.

> **Status:** in development, before v1.0.0. The API can change in any
> commit. Other repositories pin this module by commit until v1.0.0.
> [CHANGELOG.md](CHANGELOG.md) lists each change.

## Overview

OCPP 2.0.1 calls the two actors the Charging Station and the Charging
Station Management System (CSMS). `ocpp201` does at the protocol level what
the spec says a CSMS does, and nothing more. It follows OCPP 2.0.1 Edition 4.

It answers the messages that a Charging Station initiates, such as
BootNotification, Authorize and TransactionEvent. It sends the messages that
a CSMS initiates, such as RequestStartTransaction and SetVariables. It keeps
the protocol state that each Charging Station reports: its EVSEs and
connectors, its transactions and its device model. An in-memory store comes
with the module. The PostgreSQL adapter and the gRPC servers are
sub-packages, so an embedder that does not use them does not import them.

| It does | It never does |
| --- | --- |
| The CSMS side of each OCPP 2.0.1 message, with its spec requirement ids | Decide a business answer, such as whether an IdToken may charge: the CSMS answers through the Decider port |
| Keep the protocol state each Charging Station reports, behind a store port | Store IdTokens, users, tariffs or billing data: they belong to the CSMS |
| Keep the device model (Components and Variables) as a package | Open a WebSocket or hold a connection: [`ocppj-ws`](https://github.com/evcorehq/ocppj-ws) and the gateway do |
| Emit domain events through the events port | Track a pending CALL or apply a timeout: [`ocppcore`](https://github.com/evcorehq/ocppcore) does |
| Use the spec's words for every name | Check a rule of a datatype, a message or OCPP-J: [`ocpp201types`](https://github.com/evcorehq/ocpp201types), [`ocpp201messages`](https://github.com/evcorehq/ocpp201messages) and [`ocpp201j`](https://github.com/evcorehq/ocpp201j) do |
| Stay its own bounded context | Know OCPP 1.6 or OCPP 2.1: [`ocpp16`](https://github.com/evcorehq/ocpp16), [`ocpp21`](https://github.com/evcorehq/ocpp21) do |

`ocpp201` is one piece of the evcore OCPP engine. Every piece can be used
alone, by any project.

## Requirements

- Go 1.26 or later.

## Install

```sh
go get github.com/evcorehq/ocpp201
```

## Usage

None yet. The module is a skeleton and has no public API. The package
layout comes in the next change.

## Dependencies

The standard library comes first. This module uses only these outside
modules:

| Module | Why |
| --- | --- |
| None yet | The skeleton has no code. The OCPP 2.0.1 primitive libraries and `ocppcore` come in with the first code that imports them. |

## Spec

The OCPP 2.0.1 spec is in
[aasanchez/ocpp.md](https://github.com/aasanchez/ocpp.md): `OCPP201.md`, with
OCPP-J 2.0.1 as Part 4.

## Documentation

- [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp201): the API
  reference and the runnable examples.
- [docs/](docs/README.md): design notes and architecture decision records.
- [AGENTS.md](AGENTS.md): the commands and rules for people and coding
  agents who change this repository.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). By opening a pull request you accept
the [Contributor License Agreement](CLA.md).

## License

[MIT](LICENSE), copyright Alexis Sánchez.
