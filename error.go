package finance

const (
	// apiErrorCode denotes an error caught by finance-go
	// stemming from invalid user inputs.
	apiErrorCode = "api-error"

	// remoteErrorCode denotes an error
	// communicated in a reponse from a
	// remote api source.
	remoteErrorCode = "remote-error"
)

// CreateArgumentError returns an error
// with a message about missing arguments.
func CreateArgumentError() error { _ = "STUB: not implemented"; return nil }

// CreateChartTimeError returns an error
// with a message improper chart arguments.
func CreateChartTimeError() error { _ = "STUB: not implemented"; return nil }

// CreateRemoteError returns an error
// with a message about a remote api problem.
func CreateRemoteError(e error) error { _ = "STUB: not implemented"; return nil }

// CreateRemoteErrorS returns an error
// with a message about a remote api problem.
func CreateRemoteErrorS(str string) error { _ = "STUB: not implemented"; return nil }
