package database

import (
	"strings"
	"testing"
)

func TestOpenerForRejectsADialectThisBuildDoesNotCarry(t *testing.T) {
	open, err := openerFor("sqlite")
	if err == nil {
		t.Fatalf("misspelled dialect was accepted, opener is %v", open != nil)
	}
	// The message has to name the alternatives: the reader is looking at a
	// config file and needs to know what to put there.
	for _, want := range supportedDialects() {
		if !strings.Contains(err.Error(), want) {
			t.Errorf("error does not mention the %s dialect: %s", want, err)
		}
	}
}

func TestOpenerForResolvesTheBuiltInDialects(t *testing.T) {
	for _, dialect := range []string{"mysql", "postgres", "sqlserver"} {
		open, err := openerFor(dialect)
		if err != nil {
			t.Fatalf("%s must be available in every build: %s", dialect, err)
		}
		if open == nil {
			t.Fatalf("%s resolved to a nil opener", dialect)
		}
	}
}
