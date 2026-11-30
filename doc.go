// Package addresszen is the Go client for the AddressZen API: US address
// verification, international address autocomplete, email and phone
// validation, and key management.
//
// Create a client with your API key and call one method per API operation:
//
//	client := addresszen.NewClient("ak_test")
//	res, err := client.FindAddress(ctx, &addresszen.FindAddressParams{Query: "1600 Pennsylvania"})
//
// Guides and a page per method: https://docs.addresszen.com/docs/sdks/go
package addresszen
