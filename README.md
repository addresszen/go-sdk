<img src="https://docs.addresszen.com/img/sdks/go.svg" alt="" width="72">

# AddressZen Go SDK

Typed calls to the AddressZen API, on the standard library alone. Go 1.26 or later.

```bash
go get go.addresszen.com/sdk
```

```go
package main

import (
	"context"
	"fmt"
	"log"

	addresszen "go.addresszen.com/sdk"
)

func main() {
	ctx := context.Background()
	client := addresszen.NewClient("ak_test")

	verified, err := client.AddressVerify(ctx, addresszen.AddressVerifyBody{
		Query: "1010 Cauthen Ln, Alamogordo, NM 88310",
	}, nil)
	if err != nil {
		log.Fatal(err)
	}
	if m := verified.Result.AsUsaVerifyMatch(); m != nil {
		fmt.Printf("%s, %s, %s %s\n", m.AddressLineOne, m.City, m.State, m.ZipCode)
	}

	suggestions, err := client.FindAddress(ctx, &addresszen.FindAddressParams{Query: "1010 Cauthen Ln"})
	if err != nil {
		log.Fatal(err)
	}
	for _, hit := range suggestions.Result.Hits {
		fmt.Println(hit.Suggestion)
	}
}
```

Each API operation is one method on the client, named from its operation ID, such as `AddressVerify()`, `FindAddress()` or `KeyUsage()`. Every method takes a `context.Context` first, then path parameters and required query parameters as strings, then a body struct where the operation has one and a `*Params` struct for optional query parameters, or nil. Response fields the API may leave out or send as null are pointers, a field that holds one of several shapes has `As<Variant>()` accessors, and `RawJSON()` returns the body as received.

An HTTP error returns `*addresszen.APIError`, with the HTTP status and the API error code:

```go
if apiErr, ok := errors.AsType[*addresszen.APIError](err); ok && apiErr.Code == 4010 {
	fmt.Println("Invalid API key")
}
```

Key, licensee and configuration operations need your Management Key: pass `addresszen.WithManagementKey(...)` to `NewClient`. Keep it on your server.

[Documentation](https://docs.addresszen.com/docs/sdks/go) covers setup, address verification, autocomplete, email and phone validation, keys, licensees, responses, errors and a reference page for every operation. Coding agents can install the `azn-go-sdk` skill with `npx skills add addresszen/skills`.

## License

SEE LICENSE IN LICENSE
