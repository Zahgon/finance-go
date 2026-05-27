package chart

import (
	finance "github.com/piquette/finance-go"
	"github.com/piquette/finance-go/datetime"
	"github.com/piquette/finance-go/iter"
)

// Client is used to invoke chart APIs.
type Client struct {
	B finance.Backend
}

func getC() Client { _ = "STUB: not implemented"; return *new(Client) }

// Params carries a context and chart information.
type Params struct {
	// Context access.
	finance.Params `form:"-"`

	// Accessible fields.
	Symbol   string             `form:"-"`
	Start    *datetime.Datetime `form:"-"`
	End      *datetime.Datetime `form:"-"`
	Interval datetime.Interval  `form:"-"`

	IncludeExt bool `form:"includePrePost"`

	// Internal request fields.
	interval string `form:"interval"`
	start    int    `form:"period1"`
	end      int    `form:"period2"`
}

// Iter is a structure containing results
// and related metadata for a
// yfin chart request.
type Iter struct {
	*iter.Iter
}

// Bar returns the next Bar
// visited by a call to Next.
func (i *Iter) Bar() *finance.ChartBar { _ = "STUB: not implemented"; return nil }

// Meta returns the chart metadata
// related to a chart response.
func (i *Iter) Meta() finance.ChartMeta { _ = "STUB: not implemented"; return *new(finance.ChartMeta) }

// Get returns a historical chart.
// and requires a params
// struct as an argument.
func Get(params *Params) *Iter { _ = "STUB: not implemented"; return nil }

// Get returns a historical chart.
func (c Client) Get(params *Params) *Iter {
	_ = "STUB: not implemented"

	// Construct request from params input.
	// TODO: validate symbol..
	return nil
}

// Start and End times

// Parse interval.

// Build request.

// Set request meta data.

// Process chart response
// and chart meta data.

// response is a yfin chart response.
type response struct {
	Inner struct {
		Results []*result          `json:"result"`
		Error   *finance.YfinError `json:"error"`
	} `json:"chart"`
}

// result is an umbrella object for chart results.
type result struct {
	Meta       finance.ChartMeta `json:"meta"`
	Timestamp  []int             `json:"timestamp"`
	Indicators *struct {
		Quote []*struct {
			Open   []float64 `json:"open"`
			Low    []float64 `json:"low"`
			High   []float64 `json:"high"`
			Close  []float64 `json:"close"`
			Volume []int     `json:"volume"`
		} `json:"quote"`
		Adjclose []*struct {
			Adjclose []float64 `json:"adjclose"`
		} `json:"adjclose"`
	} `json:"indicators"`
}
