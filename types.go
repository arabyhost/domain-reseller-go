package domainreseller

// Money is an amount as a string with two decimals, such as "13.37", so no rounding reaches your system.
type Money = string

// Account is your balance and terms.
type Account struct {
	Name     string `json:"name"`
	Currency string `json:"currency"`
	Balance  Money  `json:"balance"`
	Pricing  struct {
		MarkupPercent      float64 `json:"markup_percent"`
		MarkupFixedPerYear Money   `json:"markup_fixed_per_year"`
		// USDRate is pounds to the dollar today; nil for accounts in dollars.
		USDRate *string `json:"usd_rate"`
	} `json:"pricing"`
	DailyLimit *Money    `json:"daily_limit"`
	SpentToday Money     `json:"spent_today"`
	Defaults   *Pointing `json:"defaults"`
}

// PriceList is your price for each extension, per year.
type PriceList struct {
	Currency string     `json:"currency"`
	TLDs     []TLDPrice `json:"tlds"`
}

// TLDPrice is one extension of a PriceList.
type TLDPrice struct {
	TLD      string `json:"tld"`
	Register Money  `json:"register"`
	Renew    Money  `json:"renew"`
	Transfer Money  `json:"transfer"`
	MinYears int    `json:"min_years"`
	MaxYears int    `json:"max_years"`
}

// Availability says whether a name can be registered, and at what price.
type Availability struct {
	Domain    string `json:"domain"`
	Available bool   `json:"available"`
	Premium   bool   `json:"premium"`
	// Reason is why the name cannot be sold: not_available, premium, taken, tld_unsupported or try_again.
	Reason string `json:"reason"`
	Price  *Price `json:"price"`
}

// Price is what a name costs you.
type Price struct {
	Register Money  `json:"register"`
	Renew    Money  `json:"renew"`
	Transfer Money  `json:"transfer"`
	Currency string `json:"currency"`
}

// Contact is the owner of a name: your customer, not you.
type Contact struct {
	Name    string `json:"name"`
	Email   string `json:"email"`
	PhoneCC string `json:"phone_cc"` // the calling code, such as +20
	Phone   string `json:"phone"`
	Address string `json:"address"`
	City    string `json:"city"`
	Zip     string `json:"zip"`
	Country string `json:"country"` // two letters, such as EG
	// EmailVerified: your system has already confirmed this email with a link or a code.
	EmailVerified bool `json:"email_verified,omitempty"`
}

// Record is a DNS record. Types: A, AAAA, CNAME, MX and TXT. Host is "@" for the name itself.
type Record struct {
	// ID comes with every record the API returns, for RemoveRecord. It is never sent.
	ID       string `json:"id,omitempty"`
	Type     string `json:"type"`
	Host     string `json:"host"`
	Value    string `json:"value"`
	Priority *int   `json:"priority,omitempty"` // MX only
}

// Forward sends the visitors of a name to an address.
type Forward struct {
	URL       string `json:"url"`
	Permanent bool   `json:"permanent"`
}

// DNS is a set of records, with or without a forward.
type DNS struct {
	Records []Record `json:"records"`
	Forward *Forward `json:"forward"`
}

// DNSState is what a name's DNS holds now. Active is false when the name uses nameservers.
type DNSState struct {
	Domain      string   `json:"domain"`
	Active      bool     `json:"active"`
	Records     []Record `json:"records"`
	Forward     *Forward `json:"forward"`
	Nameservers []string `json:"nameservers"`
}

// Pointing is where new names point when an order does not say: Mode "nameservers" or "dns".
type Pointing struct {
	Mode        string   `json:"mode"`
	Nameservers []string `json:"nameservers,omitempty"`
	Records     []Record `json:"records,omitempty"`
	Forward     *Forward `json:"forward,omitempty"`
}

// Domain is a name of yours. Status: registering, active, transfer_pending, expired or gone.
type Domain struct {
	Domain       string   `json:"domain"`
	Status       string   `json:"status"`
	ExpiresAt    string   `json:"expires_at"` // 2027-12-10, empty while it is not known
	RegisteredAt string   `json:"registered_at"`
	Nameservers  []string `json:"nameservers"`
	DNS          *DNS     `json:"dns"`
	Locked       *bool    `json:"locked"`
	Privacy      *bool    `json:"privacy"`
}

// Order is a purchase. Status: pending, done or failed. A failed order's charge was given back.
type Order struct {
	ID        int64  `json:"id"`
	Action    string `json:"action"`
	Domain    string `json:"domain"`
	Years     int    `json:"years"`
	Status    string `json:"status"`
	RequestID string `json:"request_id"`
	Currency  string `json:"currency"`
	Charged   Money  `json:"charged"`
	Paid      Money  `json:"paid"`
	Settled   bool   `json:"settled"`
	Error     string `json:"error"`
	CreatedAt string `json:"created_at"`
}

// Placed is the answer to a purchase.
type Placed struct {
	Order    Order    `json:"order"`
	Domain   *Domain  `json:"domain"`
	Balance  Money    `json:"balance"`
	Warnings []string `json:"warnings"`
}

// Pending is true when the registry has not answered yet: follow the order with Client.Order, do not buy again.
func (p *Placed) Pending() bool { return p.Order.Status == "pending" }

// PageInfo tells which page of a list this is.
type PageInfo struct {
	Page     int `json:"page"`
	PerPage  int `json:"per_page"`
	Total    int `json:"total"`
	LastPage int `json:"last_page"`
}
