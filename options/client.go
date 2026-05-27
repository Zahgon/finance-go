package options

import (
	"encoding/json"

	finance "github.com/piquette/finance-go"
	"github.com/piquette/finance-go/datetime"
	"github.com/piquette/finance-go/iter"
)

// Client is used to invoke options APIs.
type Client struct {
	B finance.Backend
}

func getC() Client { _ = "STUB: not implemented"; return *new(Client) }

// Params carries a context and chart information.
type Params struct {
	// Context access.
	finance.Params `form:"-"`

	// Accessible fields.
	UnderlyingSymbol string             `form:"-"`
	Expiration       *datetime.Datetime `form:"-"`
	date             int                `form:"date"`
	straddle         bool               `form:"straddle"`
}

// StraddleIter is a structure containing results
// and related metadata for a
// yfin option straddles request.
type StraddleIter struct {
	*iter.Iter
}

// Straddle returns the current straddle in the iter.
func (si *StraddleIter) Straddle() *finance.Straddle { _ = "STUB: not implemented"; return nil }

// Meta returns the metadata associated with the options response.
func (si *StraddleIter) Meta() *finance.OptionsMeta { _ = "STUB: not implemented"; return nil }

// GetStraddle returns options straddles.
// and requires a underlier symbol as an argument.
func GetStraddle(underlier string) *StraddleIter { _ = "STUB: not implemented"; return nil }

// GetStraddleP returns options straddles.
// and requires a params struct as an argument.
func GetStraddleP(params *Params) *StraddleIter { _ = "STUB: not implemented"; return nil }

// GetStraddleP returns options straddles.
// and requires a params struct as an argument.
func (c Client) GetStraddleP(params *Params) *StraddleIter {
	_ = "STUB: not implemented"

	// Construct request from params input.
	// TODO: validate symbol..
	return nil
}

// response is a yfin option response.
type response struct {
	Inner struct {
		Results []*result          `json:"result"`
		Error   *finance.YfinError `json:"error"`
	} `json:"optionChain"`
}

// result is an umbrella struct for options information for a specified underlying symbol.
type result struct {
	UnderlyingSymbol string          `json:"underlyingSymbol"`
	ExpirationDates  []int           `json:"expirationDates"`
	Strikes          []float64       `json:"strikes"`
	HasMiniOptions   bool            `json:"hasMiniOptions"`
	Quote            *finance.Quote  `json:"quote"`
	Options          json.RawMessage `json:"options"`
}

// chain is an options chain of puts/calls.
type chainOptions struct {
	ExpirationDate int                 `json:"expirationDate"`
	HasMiniOptions bool                `json:"hasMiniOptions"`
	Calls          []*finance.Contract `json:"calls"`
	Puts           []*finance.Contract `json:"puts"`
}

// straddles is a list of option straddles.
type straddleOptions struct {
	ExpirationDate int                 `json:"expirationDate"`
	HasMiniOptions bool                `json:"hasMiniOptions"`
	Straddles      []*finance.Straddle `json:"straddles"`
}
