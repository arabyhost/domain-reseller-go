package domainreseller

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"
)

// Registration is an order for a new name. RequestID is your own number for this purchase, such as an invoice number
// (letters, digits and . _ : -): the API answers the same id with the same order, so nothing is ever bought twice.
type Registration struct {
	Domain      string   `json:"domain"`
	Contact     Contact  `json:"contact"`
	RequestID   string   `json:"request_id"`
	Years       int      `json:"years,omitempty"`       // 1 when left out
	Nameservers []string `json:"nameservers,omitempty"` // or DNS; your default when both are left out
	DNS         *DNS     `json:"dns,omitempty"`
	Privacy     *bool    `json:"privacy,omitempty"` // on when left out
}

// Transfer is an order to move a name in from another registrar.
type Transfer struct {
	Domain      string   `json:"domain"`
	AuthCode    string   `json:"auth_code"`
	Contact     Contact  `json:"contact"`
	RequestID   string   `json:"request_id"`
	Nameservers []string `json:"nameservers,omitempty"`
	DNS         *DNS     `json:"dns,omitempty"`
}

// Account returns your balance, price terms, daily limit and default pointing.
func (c *Client) Account(ctx context.Context) (*Account, error) {
	return get[Account](ctx, c, "/account", nil)
}

// Prices returns your price for every extension, or for the ones you name: "com", "net".
func (c *Client) Prices(ctx context.Context, tlds ...string) (*PriceList, error) {
	query := url.Values{}
	if len(tlds) > 0 {
		query.Set("tld", strings.Join(tlds, ","))
	}

	return get[PriceList](ctx, c, "/prices", query)
}

// Check says whether names can be registered, up to 50 in a call.
func (c *Client) Check(ctx context.Context, domains ...string) ([]Availability, error) {
	var rows []Availability
	_, err := c.call(ctx, "POST", "/domains/check", nil, map[string][]string{"domains": domains}, &rows, callTimeout)

	return rows, err
}

// Register buys a name and takes its price from your balance.
func (c *Client) Register(ctx context.Context, order Registration) (*Placed, error) {
	return c.buy(ctx, "/domains", order.RequestID, order)
}

// Transfer starts a transfer. It usually takes 5 to 7 days: follow it with Domain.
func (c *Client) Transfer(ctx context.Context, order Transfer) (*Placed, error) {
	return c.buy(ctx, "/domains/transfer", order.RequestID, order)
}

// Renew renews a name. Names are never renewed by themselves.
func (c *Client) Renew(ctx context.Context, domain string, years int, requestID string) (*Placed, error) {
	return c.buy(ctx, path(domain, "/renew"), requestID, map[string]any{"years": years, "request_id": requestID})
}

// Domains returns one page of your names. Status may be empty for all of them; pages start at 1.
func (c *Client) Domains(ctx context.Context, status string, page int) ([]Domain, *PageInfo, error) {
	query := url.Values{"page": {strconv.Itoa(page)}, "per_page": {"100"}}
	if status != "" {
		query.Set("status", status)
	}
	var rows []Domain
	info, err := c.call(ctx, "GET", "/domains", query, nil, &rows, callTimeout)

	return rows, info, err
}

// Domain returns one name. With refresh, its dates and lock are read from the registry now.
func (c *Client) Domain(ctx context.Context, domain string, refresh bool) (*Domain, error) {
	query := url.Values{}
	if refresh {
		query.Set("refresh", "1")
	}

	return get[Domain](ctx, c, path(domain, ""), query)
}

// SetNameservers points a name at 2 to 13 nameservers. Its DNS records stop.
func (c *Client) SetNameservers(ctx context.Context, domain string, nameservers ...string) error {
	return c.put(ctx, path(domain, "/nameservers"), map[string][]string{"nameservers": nameservers}, nil)
}

// DNS returns a name's records and forward.
func (c *Client) DNS(ctx context.Context, domain string) (*DNSState, error) {
	return get[DNSState](ctx, c, path(domain, "/dns"), nil)
}

// SetDNS replaces the whole set: send every record the name should have.
func (c *Client) SetDNS(ctx context.Context, domain string, set DNS) (*DNSState, error) {
	records := make([]Record, len(set.Records))
	for i, record := range set.Records {
		record.ID = ""
		records[i] = record
	}
	set.Records = records
	state := new(DNSState)

	return state, c.put(ctx, path(domain, "/dns"), set, state)
}

// AddRecord adds one record and leaves the others as they are, such as the TXT record a certificate needs. The same
// record sent again is not added twice. The answer carries its ID.
func (c *Client) AddRecord(ctx context.Context, domain string, record Record) (*Record, error) {
	record.ID = ""
	var added struct {
		Record *Record `json:"record"`
	}
	if _, err := c.call(ctx, "POST", path(domain, "/dns/records"), nil, record, &added, callTimeout); err != nil {
		return nil, err
	}

	return added.Record, nil
}

// RemoveRecord removes one record by its ID. The last record of a set cannot be removed on its own.
func (c *Client) RemoveRecord(ctx context.Context, domain, id string) error {
	_, err := c.call(ctx, "DELETE", path(domain, "/dns/records/"+url.PathEscape(id)), nil, nil, nil, callTimeout)

	return err
}

// Contact returns the owner's details as you last sent them.
func (c *Client) Contact(ctx context.Context, domain string) (*Contact, error) {
	var got struct {
		Contact Contact `json:"contact"`
	}
	_, err := c.call(ctx, "GET", path(domain, "/contact"), nil, nil, &got, callTimeout)

	return &got.Contact, err
}

// SetContact changes the owner's details.
func (c *Client) SetContact(ctx context.Context, domain string, contact Contact) error {
	return c.put(ctx, path(domain, "/contact"), map[string]Contact{"contact": contact}, nil)
}

// SetPrivacy turns WHOIS privacy on or off.
func (c *Client) SetPrivacy(ctx context.Context, domain string, enabled bool) error {
	return c.put(ctx, path(domain, "/privacy"), map[string]bool{"enabled": enabled}, nil)
}

// Lock locks a name against transfer.
func (c *Client) Lock(ctx context.Context, domain string) error {
	_, err := c.call(ctx, "POST", path(domain, "/lock"), nil, struct{}{}, nil, callTimeout)

	return err
}

// AuthCode returns the code that moves a name to another registrar. Asking for it unlocks the name.
func (c *Client) AuthCode(ctx context.Context, domain string) (string, error) {
	var got struct {
		AuthCode string `json:"auth_code"`
	}
	_, err := c.call(ctx, "GET", path(domain, "/auth-code"), nil, nil, &got, callTimeout)

	return got.AuthCode, err
}

// Orders returns one page of your orders, of one name when domain is not empty.
func (c *Client) Orders(ctx context.Context, domain string, page int) ([]Order, *PageInfo, error) {
	query := url.Values{"page": {strconv.Itoa(page)}}
	if domain != "" {
		query.Set("domain", domain)
	}
	var rows []Order
	info, err := c.call(ctx, "GET", "/orders", query, nil, &rows, callTimeout)

	return rows, info, err
}

// Order returns one order.
func (c *Client) Order(ctx context.Context, id int64) (*Order, error) {
	return get[Order](ctx, c, "/orders/"+strconv.FormatInt(id, 10), nil)
}

// SetDefaults sets where new names point when an order does not say. Nil clears it. Account returns the one in use.
func (c *Client) SetDefaults(ctx context.Context, pointing *Pointing) error {
	if pointing == nil {
		return c.put(ctx, "/defaults", map[string]any{"mode": nil}, nil)
	}

	return c.put(ctx, "/defaults", pointing, nil)
}

func (c *Client) buy(ctx context.Context, path, requestID string, body any) (*Placed, error) {
	if strings.TrimSpace(requestID) == "" {
		return nil, errors.New("domainreseller: a purchase needs your own request id: without one, a call that is sent again could buy twice")
	}
	placed := new(Placed)
	if _, err := c.call(ctx, "POST", path, nil, body, placed, purchaseTimeout); err != nil {
		return nil, err
	}

	return placed, nil
}

func (c *Client) put(ctx context.Context, path string, body, into any) error {
	_, err := c.call(ctx, "PUT", path, nil, body, into, callTimeout)

	return err
}

func get[T any](ctx context.Context, c *Client, path string, query url.Values) (*T, error) {
	into := new(T)
	if _, err := c.call(ctx, "GET", path, query, nil, into, callTimeout); err != nil {
		return nil, err
	}

	return into, nil
}

func path(domain, action string) string { return "/domains/" + url.PathEscape(domain) + action }
