package addresszen_test

import (
	"context"
	"errors"
	"fmt"
	"log"

	addresszen "go.addresszen.com/sdk"
)

// An HTTP error returns an APIError with the HTTP status and the API's error
// code, such as 4010 for an API key the API does not recognise.
func ExampleAPIError() {
	client := addresszen.NewClient("ak_test")
	res, err := client.AddressVerify(context.Background(), addresszen.AddressVerifyBody{
		Query: "1010 Cauthen Ln, Alamogordo, NM 88310",
	}, nil)

	apiErr, isAPIErr := errors.AsType[*addresszen.APIError](err)
	switch {
	case isAPIErr && apiErr.Code == 4010:
		fmt.Println("Check your API key")
	case isAPIErr:
		fmt.Println(apiErr.StatusCode, apiErr.Code, apiErr.Message)
	case err != nil:
		log.Fatal(err)
	case res.Result.AsUsaVerifyMatch() != nil:
		fmt.Println("Verified")
	default:
		fmt.Println("No match")
	}
}
