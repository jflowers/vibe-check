package goadapter

import (
	"errors"
	"fmt"
	"regexp"

	"golang.org/x/tools/go/packages"
)

// errToolchainTooOld indicates that the analyzed module requires a newer Go
// version than this vibe-check binary was built with: the binary's linked
// go/types rejects every package of such a module, so the analysis is a total
// load failure. It is returned — wrapped together with errTotalLoadFailure
// via multiple %w — only on that mismatch path, so the existing
// errors.Is(err, errTotalLoadFailure) contract keeps holding while this
// sentinel gives consumers and tests a precise predicate. Callers may test
// for it with errors.Is.
var errToolchainTooOld = errors.New("toolchain too old")

// toolchainTooNewRe matches go/types' too-new signature — "package requires
// newer Go version go1.27 (application built with go1.26)" (go/types/check.go)
// — capturing the module's required version and the version the application
// was built with. The pattern is unanchored, so the per-file variant ("file
// requires newer Go version ...") matches the same way. A match only selects
// remediation text, never failure classification: without it the generic
// total-load-failure remediation is emitted unchanged. This is an immutable
// package-level regexp, not mutable global state; a compiled Regexp is safe
// for concurrent use.
var toolchainTooNewRe = regexp.MustCompile(`requires newer Go version (go[0-9.]+) \(application built with (go[0-9.]+)\)`)

// toolchainTooNew scans every error of every package in pkgs for the go/types
// too-new signature. It must scan all packages and all their errors — not
// just the first error — because the too-new message need not be the first
// recorded one; the first match wins. Mirroring firstLoadError, it is a pure
// function over the loaded packages.
//
// It returns the analyzed module's required Go version (moduleGo) and the Go
// version the message says the application was built with (binaryGo), both as
// captured from the signature (major.minor precision, e.g. "go1.27" and
// "go1.26"), and whether the signature was found.
func toolchainTooNew(pkgs []*packages.Package) (moduleGo, binaryGo string, found bool) {
	for _, pkg := range pkgs {
		for _, pkgErr := range pkg.Errors {
			if m := toolchainTooNewRe.FindStringSubmatch(pkgErr.Msg); m != nil {
				return m[1], m[2], true
			}
		}
	}
	return "", "", false
}

// toolchainMismatchMessage builds the stale-binary remediation message for
// the total-load-failure error: it names the analyzed module's required Go
// version (moduleGo, captured from the too-new signature) and this
// vibe-check binary's build version (binaryGo), then advises the two
// remediation paths — reinstalling the latest version or using a prebuilt
// release binary. The generic remediation's build advice ("go build ./...",
// "go mod download") does not apply here: the module builds fine, only this
// binary is too old to type-check it. moduleGo and binaryGo are parameters —
// the adapter supplies runtime.Version() for binaryGo, which is more precise
// than the signature's major.minor text — so tests do not depend on the test
// binary's own version.
func toolchainMismatchMessage(moduleGo, binaryGo string) string {
	return fmt.Sprintf("the analyzed module requires %s or newer, but this vibe-check binary was built with %s, so its type checker cannot load the module's packages — reinstall the latest version (go install github.com/zero-dot-force/vibe-check/cmd/vibe-check@latest) or use a prebuilt release binary: https://github.com/zero-dot-force/vibe-check/releases", moduleGo, binaryGo)
}
