package forex

import (
	finance "github.com/piquette/finance-go"
	"github.com/piquette/finance-go/iter"
)

// Client is used to invoke quote APIs.
type Client struct {
	B finance.Backend
}

func getC() Client { _ = "STUB: not implemented"; return *new(Client) }

// Params carries a context and symbols information.
type Params struct {
	finance.Params `form:"-"`
	// Symbols are the symbols for which a
	// quote is requested.
	Symbols []string `form:"-"`
	sym     string   `form:"symbols"`
}

// Iter is an iterator for a list of quotes.
// The embedded Iter carries methods with it;
// see its documentation for details.
type Iter struct {
	*iter.Iter
}

// ForexPair returns the most recent ForexPair
// visited by a call to Next.
func (i *Iter) ForexPair() *finance.ForexPair { _ = "STUB: not implemented"; return nil }

// Get returns an ForexPair quote that matches the parameters specified.
func Get(symbol string) (*finance.ForexPair, error) { _ = "STUB: not implemented"; return nil, nil }

// List returns several quotes.
func List(symbols []string) *Iter { _ = "STUB: not implemented"; return nil }

// ListP returns a quote iterator and requires a params
// struct as an argument.
func ListP(params *Params) *Iter { _ = "STUB: not implemented"; return nil }

// ListP returns a quote iterator.
func (c Client) ListP(params *Params) *Iter { _ = "STUB: not implemented"; return nil }

// Validate input.
// TODO: validate symbols..

// response is a yfin quote response.
type response struct {
	Inner struct {
		Result []*finance.ForexPair `json:"result"`
		Error  *finance.YfinError   `json:"error"`
	} `json:"quoteResponse"`
}
