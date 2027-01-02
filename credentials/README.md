# credentials

```go
import "github.com/evcorehq/ocpp201/credentials"
```

Package credentials follows the changes of the password and of the security
profile of a Charging Station that the CSMS makes over OCPP (Part 2, use cases
A01 and A05).

The CSMS sets the password with SetVariables, on the Variable BasicAuthPassword
of the Component SecurityCtrlr. Only that Variable counts: one of the same name
with an instance, or in a Component with an instance or an EVSE, is another
value. The CSMS sets a higher security profile with SetNetworkProfile, which the
station uses once it connects with the new network profile. The CSMS and the
station must then agree on which credentials are right, also when an answer is
lost. So a change has two steps:

1. [Sending] stores the change in the [Store], under the message ID of the CALL,
   before the CALL goes out.
2. [Answered] reads the answer. Accepted ends the change with Store.Accept, and
   a refusal with Store.Discard.

Until the second step the change is open: the station may use the old or the new
password. RebootRequired and no answer at all leave it open. The connection of
the station then shows which password it has.

The package keeps only a hash of a password (A01.FR.08), and never puts a
password in an error (A01.FR.09).

## Example

End a change with the answer of the Charging Station.

```go
package main

import (
    "context"
    "fmt"

    "github.com/evcorehq/ocpp201/credentials"
    "github.com/evcorehq/ocpp201j"
)

// printStore prints each change that it accepts. A real store keeps the
// changes in a database.
type printStore struct {
    credentials.Store
}

func (printStore) Accept(
    _ context.Context,
    _ ocpp201j.ChargingStationIdentity,
    messageId string,
) error {
    fmt.Println("accept", messageId)

    return nil
}

// End a change with the answer of the Charging Station.
func main() {
    identity, err := ocpp201j.NewChargingStationIdentity("CS001")
    if err != nil {
        fmt.Println(err)

        return
    }

    answer, err := ocpp201j.Parse(
        []byte(`[3,"19223201",{"status":"Accepted"}]`),
    )
    if err != nil {
        fmt.Println(err)

        return
    }

    answered := credentials.Answered(printStore{Store: nil})

    err = answered(
        context.Background(), identity,
        ocpp201j.ActionSetNetworkProfile, "19223201", answer,
    )
    fmt.Println(err)
}
```

Output:

```text
accept 19223201
<nil>
```

## Reference

| Name | What it is |
| --- | --- |
| [`Answered`](https://pkg.go.dev/github.com/evcorehq/ocpp201/credentials#Answered) | Answered returns the function that ends each change in store with the answer of the Charging Station. |
| [`Sending`](https://pkg.go.dev/github.com/evcorehq/ocpp201/credentials#Sending) | Sending returns the function that opens each change in store. |
| [`Store`](https://pkg.go.dev/github.com/evcorehq/ocpp201/credentials#Store) | Store keeps the password hash and the security profile of each Charging Station, with the changes that are still open. |
| [`ErrInvalidValue`](https://pkg.go.dev/github.com/evcorehq/ocpp201/credentials#ErrInvalidValue) | ErrInvalidValue reports a password or a security profile that the spec does not allow. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp201/credentials).
This package is part of [`ocpp201`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[Answered]: https://pkg.go.dev/github.com/evcorehq/ocpp201/credentials#Answered
[Sending]: https://pkg.go.dev/github.com/evcorehq/ocpp201/credentials#Sending
[Store]: https://pkg.go.dev/github.com/evcorehq/ocpp201/credentials#Store
