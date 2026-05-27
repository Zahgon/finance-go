package finance

import (
	"context"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/piquette/finance-go/form"
)

// Printfer is an interface to be implemented by Logger.
type Printfer interface {
	Printf(format string, v ...interface{})
}

// init sets initial logger defaults.
func init() {
	Logger = log.New(os.Stderr, "", log.LstdFlags)
}

const (
	// YFinBackend is a constant representing the yahoo service backend.
	YFinBackend SupportedBackend = "yahoo"
	// YFinURL is the URL of the yahoo service backend.
	YFinURL string = "https://query1.finance.yahoo.com"
	// BATSBackend is a constant representing the uploads service backend.
	BATSBackend SupportedBackend = "bats"
	// BATSURL is the URL of the uploads service backend.
	BATSURL string = ""

	// Private constants.
	// ------------------

	defaultHTTPTimeout = 80 * time.Second
	yFinURL            = "https://query1.finance.yahoo.com"
	batsURL            = ""

	crumbURL  = yFinURL + "/v1/test/getcrumb"
	cookieURL = "https://login.yahoo.com"
	userAgent = "Mozilla/5.0 (Windows NT 10.0; Win64; x64; rv:109.0) Gecko/20100101 Firefox/113.0"
)

var (
	// LogLevel is the logging level for this library.
	// 0: no logging
	// 1: errors only
	// 2: errors + informational (default)
	// 3: errors + informational + debug
	LogLevel = 0

	// Logger controls how this library performs logging at a package level. It is useful
	// to customise if you need it prefixed for your application to meet other
	// requirements
	Logger Printfer

	// Private vars.
	// -------------

	httpClient = &http.Client{Timeout: defaultHTTPTimeout}
	backends   Backends
)

// SupportedBackend is an enumeration of supported api endpoints.
type SupportedBackend string

// Backends are the currently supported endpoints.
type Backends struct {
	YFin, Bats Backend
	mu         sync.RWMutex
}

// BackendConfiguration is the internal implementation for making HTTP calls.
type BackendConfiguration struct {
	Type       SupportedBackend
	URL        string
	HTTPClient *http.Client
}

// yahooConfiguration is a specialization that includes a crumb and cookies for the yahoo API
type yahooConfiguration struct {
	BackendConfiguration
	expiry  time.Time
	cookies string
	crumb   string
}

// Backend is an interface for making calls against an api service.
// This interface exists to enable mocking for during testing if needed.
type Backend interface {
	Call(path string, body *form.Values, ctx *context.Context, v interface{}) error
}

// SetHTTPClient overrides the default HTTP client.
// This is useful if you're running in a Google AppEngine environment
// where the http.DefaultClient is not available.
func SetHTTPClient(client *http.Client) { _ = "STUB: not implemented"; return }

// NewBackends creates a new set of backends with the given HTTP client. You
// should only need to use this for testing purposes or on App Engine.
func NewBackends(httpClient *http.Client) *Backends { _ = "STUB: not implemented"; return nil }

// GetBackend returns the currently used backend in the binding.
func GetBackend(backend SupportedBackend) Backend { _ = "STUB: not implemented"; return *new(Backend) }

// SetBackend sets the backend used in the binding.
func SetBackend(backend SupportedBackend, b Backend) { _ = "STUB: not implemented"; return }

func fetchCookies() (string, time.Time, error) {
	_ = "STUB: not implemented"
	return "", *new(time.Time), nil
}

// create a variable expiry that is ten years in the future

// set expiry to the latest cookie expiry if smaller than the current expiry

func fetchCrumb(cookies string) (string, error) { _ = "STUB: not implemented"; return "", nil }

func (s *yahooConfiguration) refreshCrumb() error { _ = "STUB: not implemented"; return nil }

// Call is the Backend.Call implementation for invoking market data APIs, using the Yahoo specialization
func (s *yahooConfiguration) Call(path string, form *form.Values, ctx *context.Context, v interface{}) error {
	_ = "STUB: not implemented"
	// Check if the cookies have expired.
	return nil
}

// Refresh the cookies and crumb.

// Call is the Backend.Call implementation for invoking market data APIs.
func (s *BackendConfiguration) Call(path string, form *form.Values, ctx *context.Context, v interface{}) error {
	_ = "STUB: not implemented"
	return nil
}

func (s *yahooConfiguration) newRequest(method, path string, ctx *context.Context) (*http.Request, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

func (s *BackendConfiguration) newRequest(method, path string, ctx *context.Context) (*http.Request, error) {
	_ = "STUB: not implemented"
	return nil, nil
}

// do is used by Call to execute an API request and parse the response. It uses
// the backend's HTTP client to execute the request and unmarshals the response
// into v. It also handles unmarshaling errors returned by the API.
func (s *BackendConfiguration) do(req *http.Request, v interface{}) error {
	_ = "STUB: not implemented"
	return nil
}
