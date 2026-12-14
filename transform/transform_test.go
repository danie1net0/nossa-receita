package transform

import (
	"context"
	"log/slog"
	"os"
	"path/filepath"
	"testing"
)

// recorder keeps the messages logged to it, so that a test can tell whether a
// warning was reported.
type recorder struct {
	messages []string
}

func (handler *recorder) Enabled(context.Context, slog.Level) bool { return true }

func (handler *recorder) Handle(_ context.Context, record slog.Record) error {
	handler.messages = append(handler.messages, record.Message)
	return nil
}

func (handler *recorder) WithAttrs([]slog.Attr) slog.Handler { return handler }

func (handler *recorder) WithGroup(string) slog.Handler { return handler }

func (handler *recorder) logger() *slog.Logger { return slog.New(handler) }

// etlLogs lists the log files the ETL left in the current directory.
func etlLogs(test *testing.T) []string {
	test.Helper()
	found, err := filepath.Glob("minha-receita-etl-*.log")
	if err != nil {
		test.Fatalf("expected no error looking for the log files, got %s", err)
	}
	return found
}

func TestNewETLLogDeletesItselfWhenNothingWasLogged(test *testing.T) {
	test.Chdir(test.TempDir())
	warnings := &recorder{}

	_, closeLog, err := newETLLog(warnings.logger())
	if err != nil {
		test.Fatalf("expected no error creating the log, got %s", err)
	}
	if got := len(etlLogs(test)); got != 1 {
		test.Fatalf("expected the log file to be created, got %d files", got)
	}

	closeLog()

	if got := etlLogs(test); len(got) != 0 {
		test.Errorf("expected the empty log to be deleted, got %v", got)
	}
	if len(warnings.messages) != 0 {
		test.Errorf("expected no warning, got %v", warnings.messages)
	}
}

func TestNewETLLogKeepsWhatWasLogged(test *testing.T) {
	test.Chdir(test.TempDir())
	warnings := &recorder{}

	logger, closeLog, err := newETLLog(warnings.logger())
	if err != nil {
		test.Fatalf("expected no error creating the log, got %s", err)
	}
	logger.Warn("unknown CodigoPais", "code", "42")

	closeLog()

	found := etlLogs(test)
	if len(found) != 1 {
		test.Fatalf("expected the log file to be kept, got %d files", len(found))
	}
	info, err := os.Stat(found[0])
	if err != nil {
		test.Fatalf("expected no error reading %s, got %s", found[0], err)
	}
	if info.Size() == 0 {
		test.Errorf("expected %s to hold what was logged", found[0])
	}
	if len(warnings.messages) != 0 {
		test.Errorf("expected no warning, got %v", warnings.messages)
	}
}

func TestCloseETLLogKeepsTheFileWhenItsSizeIsUnknown(test *testing.T) {
	test.Chdir(test.TempDir())
	warnings := &recorder{}

	name := "minha-receita-etl-20260101000000.log"
	file, err := os.Create(name)
	if err != nil {
		test.Fatalf("expected no error creating %s, got %s", name, err)
	}
	if err := file.Close(); err != nil {
		test.Fatalf("expected no error closing %s, got %s", name, err)
	}

	// Closed already, so neither the size nor a second close can succeed: the
	// log has to be left alone, since deleting it depends on that size.
	closeETLLog(warnings.logger(), file, name)

	if got := etlLogs(test); len(got) != 1 {
		test.Errorf("expected %s to be kept, got %v", name, got)
	}
	want := []string{"could not check log file size", "could not close the log file"}
	if len(warnings.messages) != len(want) {
		test.Fatalf("expected the warnings %v, got %v", want, warnings.messages)
	}
	for index, message := range want {
		if warnings.messages[index] != message {
			test.Errorf("expected warning %d to be %q, got %q", index+1, message, warnings.messages[index])
		}
	}
}

func TestCloseETLLogWarnsWhenTheEmptyFileCannotBeDeleted(test *testing.T) {
	warnings := &recorder{}
	directory := filepath.Join(test.TempDir(), "locked")
	if err := os.Mkdir(directory, 0o700); err != nil {
		test.Fatalf("expected no error creating %s, got %s", directory, err)
	}
	name := filepath.Join(directory, "minha-receita-etl-20260101000000.log")
	file, err := os.Create(name)
	if err != nil {
		test.Fatalf("expected no error creating %s, got %s", name, err)
	}

	// A directory that cannot be written to is what makes the deletion of the
	// empty log fail.
	if err := os.Chmod(directory, 0o500); err != nil {
		test.Fatalf("expected no error changing the mode of %s, got %s", directory, err)
	}
	test.Cleanup(func() {
		if err := os.Chmod(directory, 0o700); err != nil {
			test.Errorf("expected no error restoring the mode of %s, got %s", directory, err)
		}
	})

	closeETLLog(warnings.logger(), file, name)

	if _, err := os.Stat(name); err != nil {
		test.Errorf("expected %s to be left behind, got %s", name, err)
	}
	want := []string{"could not delete empty log file"}
	if len(warnings.messages) != 1 || warnings.messages[0] != want[0] {
		test.Errorf("expected the warnings %v, got %v", want, warnings.messages)
	}
}
