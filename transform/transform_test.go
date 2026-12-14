package transform

import (
	"os"
	"path/filepath"
	"testing"
)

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

	_, closeLog, err := newETLLog()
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
}

func TestNewETLLogKeepsWhatWasLogged(test *testing.T) {
	test.Chdir(test.TempDir())

	logger, closeLog, err := newETLLog()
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
}

func TestCloseETLLogKeepsTheFileWhenItsSizeIsUnknown(test *testing.T) {
	test.Chdir(test.TempDir())

	name := "minha-receita-etl-20260101000000.log"
	file, err := os.Create(name)
	if err != nil {
		test.Fatalf("expected no error creating %s, got %s", name, err)
	}
	if err := file.Close(); err != nil {
		test.Fatalf("expected no error closing %s, got %s", name, err)
	}

	// Closed already, so the size cannot be read: the log has to be left
	// alone, since deleting it is a decision that depends on that size.
	closeETLLog(file, name)

	if got := etlLogs(test); len(got) != 1 {
		test.Errorf("expected %s to be kept, got %v", name, got)
	}
}

func TestCloseETLLogWarnsWhenTheEmptyFileCannotBeDeleted(test *testing.T) {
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

	closeETLLog(file, name)

	if _, err := os.Stat(name); err != nil {
		test.Errorf("expected %s to be left behind, got %s", name, err)
	}
}
