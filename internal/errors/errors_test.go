package errors

import (
	goerrors "errors"
	"testing"
)

func TestCliError(t *testing.T) {
	t.Run("default exit code", func(t *testing.T) {
		err := NewCliError("something failed")
		if err.Message != "something failed" {
			t.Errorf("expected message 'something failed', got %q", err.Message)
		}
		if err.ExitCode != 1 {
			t.Errorf("expected exit code 1, got %d", err.ExitCode)
		}
	})

	t.Run("custom exit code", func(t *testing.T) {
		err := NewCliErrorWithCode(2, "fatal")
		if err.ExitCode != 2 {
			t.Errorf("expected exit code 2, got %d", err.ExitCode)
		}
	})

	t.Run("format args", func(t *testing.T) {
		err := NewCliError("not found: %s", "foo")
		if err.Message != "not found: foo" {
			t.Errorf("expected 'not found: foo', got %q", err.Message)
		}
	})

	t.Run("implements error interface", func(t *testing.T) {
		var err error = NewCliError("test")
		if err.Error() != "test" {
			t.Errorf("expected 'test', got %q", err.Error())
		}
	})

	t.Run("errors.As works", func(t *testing.T) {
		var err error = NewCliError("test")
		var cliErr *CliError
		if !goerrors.As(err, &cliErr) {
			t.Error("expected errors.As to match CliError")
		}
	})
}

func TestUserCancelledError(t *testing.T) {
	t.Run("message", func(t *testing.T) {
		err := &UserCancelledError{}
		if err.Error() != "Cancelled by user" {
			t.Errorf("expected 'Cancelled by user', got %q", err.Error())
		}
	})

	t.Run("sentinel", func(t *testing.T) {
		var err error = ErrUserCancelled
		var cancelErr *UserCancelledError
		if !goerrors.As(err, &cancelErr) {
			t.Error("expected errors.As to match UserCancelledError")
		}
	})
}

func TestSilentError(t *testing.T) {
	e := NewSilentError()
	if !e.Silent || e.ExitCode != 1 {
		t.Errorf("unexpected silent error: %+v", e)
	}
}
