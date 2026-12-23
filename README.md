# ArabyHost domain reseller API for Go

[![Tests](https://github.com/arabyhost/domain-reseller-go/actions/workflows/tests.yml/badge.svg)](https://github.com/arabyhost/domain-reseller-go/actions/workflows/tests.yml)
[![Go Reference](https://pkg.go.dev/badge/github.com/arabyhost/domain-reseller-go.svg)](https://pkg.go.dev/github.com/arabyhost/domain-reseller-go)

Sell domain names from your own Go service. This is the official client of the [ArabyHost domain reseller API](https://arabyhost.com/en/domain-reseller/): check names, register, transfer and renew them, point them with nameservers or DNS records, and manage the owner, the lock and WHOIS privacy.

- Standard library only. Go 1.21 or newer.
- **A purchase is never made twice.** Every purchase carries your own invoice number. If the connection drops, the client sends it again and the API answers with the same order.
- Prices and balance in **Egyptian pounds or US dollars**. Prepaid balance, no monthly fee.

```bash
go get github.com/arabyhost/domain-reseller-go
```

## Get a key

1. Ask for reseller access on [arabyhost.com/en/domain-reseller](https://arabyhost.com/en/domain-reseller/). Requests are reviewed within one working day.
2. Create a key on the **Domain API** page of your panel. It starts with `ahdp_` and is shown once.
3. Hold the key to your server's IP address there, and keep it in an environment variable, never in code.

## Use it

```go
client, err := domainreseller.New(os.Getenv("ARABYHOST_DOMAIN_KEY"))

names, err := client.Check(ctx, "example.com")
if err == nil && names[0].Available {
	fmt.Println(names[0].Price.Register, names[0].Price.Currency)
}

placed, err := client.Register(ctx, domainreseller.Registration{
	Domain:    "example.com",
	RequestID: "invoice-10452",
	Contact: domainreseller.Contact{
		Name: "Omar Said", Email: "omar@example.org", PhoneCC: "+20", Phone: "1001234567",
		Address: "12 Tahrir St", City: "Cairo", Zip: "11511", Country: "EG",
	},
})
```

The contact is the owner of the name: your customer, not you. `RequestID` is your own number for this purchase. Send the same number again and you get the first order back, without a second charge.

When the registry has not answered yet, `placed.Pending()` is true: follow the order with `client.Order`, and do not buy the name again meanwhile.

The rest: `Account`, `Prices`, `Transfer`, `Renew`, `Domains`, `Domain`, `SetNameservers`, `DNS`, `SetDNS`, `AddRecord`, `RemoveRecord`, `Contact`, `SetContact`, `SetPrivacy`, `Lock`, `AuthCode`, `Orders`, `Order` and `SetDefaults`. They are described on [pkg.go.dev](https://pkg.go.dev/github.com/arabyhost/domain-reseller-go) and in the [API documentation](https://arabyhost.com/en/domain-reseller/docs/).

## Errors

```go
if domainreseller.Code(err) == "insufficient_balance" {
	// top up, then send the same order again
}
```

Decide by the code, never by the message. An error with no code means no answer arrived: a purchase can be sent again safely with the same `RequestID`.

## Also

[PHP and Laravel package](https://github.com/arabyhost/domain-reseller-php), [WHMCS registrar module](https://github.com/arabyhost/whmcs-domain-registrar), [FOSSBilling registrar module](https://github.com/arabyhost/fossbilling-domain-registrar).

Questions: [support@arabyhost.com](mailto:support@arabyhost.com). MIT license.
