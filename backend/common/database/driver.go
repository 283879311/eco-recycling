package database

import (
	"fmt"
	"sort"
	"strings"

	"gorm.io/gorm"
)

// openerFor resolves the gorm dialector registered for dialect.
//
// Which dialects exist depends on how the binary was built: sqlite3 needs cgo
// and is only compiled in under the sqlite3 build tag. A configuration naming a
// dialect this build does not carry used to reach gorm.Open with a nil function,
// which is a nil dereference deep in the stack rather than an answer.
func openerFor(dialect string) (func(string) gorm.Dialector, error) {
	open, ok := opens[dialect]
	if !ok {
		// sqlite3 is the dialect people reach for first, and the one a default
		// build leaves out. Say how to get it rather than only what is missing.
		if dialect == "sqlite3" {
			return nil, fmt.Errorf("database dialect %q is not in this build, rebuild with -tags sqlite3 (this build supports %s)",
				dialect, strings.Join(supportedDialects(), ", "))
		}
		return nil, fmt.Errorf("unsupported database dialect %q, this build supports %s",
			dialect, strings.Join(supportedDialects(), ", "))
	}
	return open, nil
}

// supportedDialects lists what this build can open, in a stable order.
func supportedDialects() []string {
	names := make([]string, 0, len(opens))
	for name := range opens {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
