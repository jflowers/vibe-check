// Package greet is a Go 1.27 fixture: it imports the standard library so
// loading it needs the importer to read the toolchain's export data.
package greet

import "fmt"

// Greeter says hello.
type Greeter struct{ Name string }

// Hello returns a greeting.
func (g Greeter) Hello() string { return fmt.Sprintf("hello, %s", g.Name) }
