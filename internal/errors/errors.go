package errors

import "fmt"

type CliError struct {
	Message  string
	ExitCode int
	// Silent means the details were already printed; main only sets the exit code.
	Silent bool
}

// NewSilentError returns an error that makes the process exit with code 1
// without printing anything further (the caller already reported details).
func NewSilentError() *CliError {
	return &CliError{ExitCode: 1, Silent: true}
}

func (e *CliError) Error() string {
	return e.Message
}

func NewCliError(format string, args ...any) *CliError {
	return &CliError{
		Message:  fmt.Sprintf(format, args...),
		ExitCode: 1,
	}
}

func NewCliErrorWithCode(exitCode int, format string, args ...any) *CliError {
	return &CliError{
		Message:  fmt.Sprintf(format, args...),
		ExitCode: exitCode,
	}
}

type UserCancelledError struct{}

func (e *UserCancelledError) Error() string {
	return "Cancelled by user"
}

var ErrUserCancelled = &UserCancelledError{}
