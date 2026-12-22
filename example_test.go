package domainreseller_test

import (
	"context"
	"fmt"
	"log"
	"os"

	domainreseller "github.com/arabyhost/domain-reseller-go"
)

func Example() {
	client, err := domainreseller.New(os.Getenv("ARABYHOST_DOMAIN_KEY"))
	if err != nil {
		log.Fatal(err)
	}

	ctx := context.Background()
	names, err := client.Check(ctx, "example.com")
	if err != nil {
		log.Fatal(err)
	}
	if !names[0].Available {
		return
	}

	placed, err := client.Register(ctx, domainreseller.Registration{
		Domain:    "example.com",
		RequestID: "invoice-10452",
		Contact: domainreseller.Contact{
			Name: "Omar Said", Email: "omar@example.org", PhoneCC: "+20", Phone: "1001234567",
			Address: "12 Tahrir St", City: "Cairo", Zip: "11511", Country: "EG",
		},
	})
	if domainreseller.Code(err) == "insufficient_balance" {
		log.Fatal("top up the balance first")
	}
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(placed.Order.Status, placed.Balance)
}
