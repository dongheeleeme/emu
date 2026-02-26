package errors

import "fmt"

type CliError struct {
	Message  string
	ExitCode int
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
