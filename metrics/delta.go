package metrics

import (
	"fmt"
	"sort"
	"strings"
)

// EntropyDirection classifies the net architectural-entropy movement of a PR
// relative to its base. It mirrors the [Status] typed-string const style. This
// field is reporting-only: it never affects the [Verdict] (both EntropyImproving
// and EntropyStable map to APPROVE).
type EntropyDirection string

const (
	// EntropyImproving indicates metrics net-improved: no gate was crossed and
	// at least one metric improved by at least the corresponding default gate
	// magnitude (or a cycle was resolved).
	EntropyImproving EntropyDirection = "improving"
	// EntropyStable indicates no material movement in either direction (or
	// offsetting shifts that cross no gate), and is also used whenever the
	// measurement is unreliable.
	EntropyStable EntropyDirection = "stable"
	// EntropyDegrading indicates at least one REQUEST_CHANGES gate was crossed
	// (a new cycle, a rounded ΔInstability ≥ 0.15, ΔDistance ≥ 0.20, or
	// ΔLCOM ≥ 2, or a new package failing the new-package LCOM gate, under the
	// default protected thresholds).
	EntropyDegrading EntropyDirection = "degrading"
)

// Delta captures the per-module change (PR value minus base value) for a module
// present in BOTH the base and PR graphs, matched by [Module.Path]. Raw
// differences are stored unrounded; the 4-decimal rounding rule is applied only
// at comparison time in [DecideVerdict] and direction classification.
type Delta struct {
	// Path is the module import path this delta describes (present in both
	// graphs). It is the match key between the base and PR graphs.
	Path string `json:"path"`
	// Ca is the change in afferent coupling (PR Ca minus base Ca). Unit: signed
	// integer count of dependents.
	Ca int `json:"ca"`
	// Ce is the change in efferent coupling (PR Ce minus base Ce). Unit: signed
	// integer count of dependencies.
	Ce int `json:"ce"`
	// Instability is the change in instability (PR I minus base I). Unit: signed
	// ratio delta in [-1.0, 1.0]; positive means more unstable.
	Instability float64 `json:"instability"`
	// Abstractness is the change in abstractness (PR A minus base A). Unit:
	// signed ratio delta in [-1.0, 1.0]; positive means more abstract.
	Abstractness float64 `json:"abstractness"`
	// Distance is the change in distance from the main sequence (PR D minus base
	// D). Unit: signed ratio delta in [-1.0, 1.0]; positive means farther from
	// the main sequence.
	Distance float64 `json:"distance"`
	// LCOM is the change in LCOM4 cohesion (PR LCOM minus base LCOM). Unit:
	// signed integer; positive means less cohesive.
	LCOM int `json:"lcom"`
}

// NewPackage describes a package present only in the PR graph. A new package
// has no base to take a delta against, so the new-package gate in
// [DecideVerdict] judges its absolute LCOM4. Instability and distance are not
// judged: a new main package (I = 1.0) or a new leaf (I = 0.0, often D = 1.0)
// is extreme by design, so an absolute limit on either would fail sound PRs.
//
// When the package looks like a move or rename of a removed package (see
// [ComputeDelta]), MovedFrom names that package and BaseLCOM carries its
// LCOM4, so the gate does not charge the package for cohesion it already had.
type NewPackage struct {
	// Path is the new package's import path.
	Path string `json:"path"`
	// LCOM is the new package's absolute LCOM4. Unit: non-negative integer
	// count of connected components (0 = no exported methods). Generated files
	// are already excluded from LCOM4 by the Go adapter.
	LCOM int `json:"lcom"`
	// MovedFrom is the import path of the removed package this one is taken to
	// be a move or rename of; empty when no counterpart was found.
	MovedFrom string `json:"movedFrom,omitempty"`
	// BaseLCOM is the LCOM4 of the MovedFrom package in the base graph. Unit:
	// non-negative integer. Meaningful only when MovedFrom is non-empty.
	BaseLCOM int `json:"baseLcom,omitempty"`
}

// GraphDelta is the complete, deterministic comparison between a base and a PR
// [ModuleGraph]. All slice fields are emitted in a stable, sorted order.
type GraphDelta struct {
	// Modules holds the per-module deltas for modules present in both graphs,
	// sorted ascending by Path.
	Modules []Delta `json:"modules"`
	// Added lists import paths present only in the PR graph, sorted ascending.
	// It is a report list; the gate input for added packages is NewPackages.
	// It is suppressed (left empty) when Unreliable is true.
	Added []string `json:"added"`
	// Removed lists import paths present only in the base graph, sorted
	// ascending. It is a report list and never feeds any gate on its own
	// (removed packages serve only as move counterparts in NewPackages); it is
	// suppressed (left empty) when Unreliable is true.
	Removed []string `json:"removed"`
	// NewPackages describes every Added package with the absolute LCOM4 the
	// new-package gate judges, plus its move counterpart when one was found
	// (see [ComputeDelta]). Sorted ascending by Path; one entry per Added path.
	// It is suppressed (left empty) when Unreliable is true.
	NewPackages []NewPackage `json:"newPackages"`
	// NewCycles lists cycles present in the PR graph but absent from the base
	// graph, sorted by their member-set key. Members within each cycle are
	// normalized (sorted lexicographically).
	NewCycles []Cycle `json:"newCycles"`
	// ResolvedCycles lists cycles present in the base graph but absent from the
	// PR graph, sorted by their member-set key. Members within each cycle are
	// normalized (sorted lexicographically).
	ResolvedCycles []Cycle `json:"resolvedCycles"`
	// Direction is the reporting-only net-entropy classification. It is
	// EntropyStable whenever Unreliable is true.
	Direction EntropyDirection `json:"direction"`
	// Unreliable is true when either input graph had a non-complete Status or a
	// load-error warning, marking the measurement as untrustworthy. When true,
	// [DecideVerdict] forces COMMENT.
	Unreliable bool `json:"unreliable"`
}

// ComputeDelta computes the per-module and structural delta between a base and a
// PR [ModuleGraph]. It is a PURE, DETERMINISTIC function: no I/O, no globals, no
// error return, and identical inputs always yield identical output.
//
// Behavior:
//   - If either input is nil, it returns a GraphDelta with Unreliable set,
//     Direction EntropyStable, and empty (non-nil) slices — never panicking.
//   - The measurement is marked Unreliable when either graph has
//     Status != StatusComplete or carries any Warning with Code "load-error".
//     When Unreliable, Added/Removed are suppressed and Direction is
//     EntropyStable.
//   - Modules are matched by [Module.Path]: modules in both graphs produce a
//     [Delta] (PR field minus base field); modules only in the PR graph are
//     appended to Added; modules only in the base graph are appended to Removed.
//     Added/Removed modules produce no Delta entry.
//   - Every Added module also produces a [NewPackage] carrying its absolute
//     LCOM4. An added module is paired one-to-one with a removed module it
//     appears to be a move or rename of, trying three keys in order across all
//     modules: the same last import-path element, then the same package name,
//     then the same structural fingerprint (exported types, abstract types,
//     and a non-zero total line count). Within a key, added and removed
//     modules are visited in ascending path order and the first unpaired
//     match wins, so pairing is deterministic.
//   - Cycle identity is the sorted member set (rotation- and order-invariant).
//     NewCycles are in the PR but not the base; ResolvedCycles are in the base
//     but not the PR; cycles in both are pre-existing and excluded from both.
//
// All output slices are emitted in a stable, sorted order.
func ComputeDelta(base, pr *ModuleGraph) GraphDelta {
	if base == nil || pr == nil {
		return GraphDelta{
			Modules:        []Delta{},
			Added:          []string{},
			Removed:        []string{},
			NewPackages:    []NewPackage{},
			NewCycles:      []Cycle{},
			ResolvedCycles: []Cycle{},
			Direction:      EntropyStable,
			Unreliable:     true,
		}
	}

	unreliable := graphUnreliable(base) || graphUnreliable(pr)

	baseByPath := indexModules(base.Modules)
	prByPath := indexModules(pr.Modules)

	modules := make([]Delta, 0, len(prByPath))
	added := make([]string, 0)
	for path, prm := range prByPath {
		bm, ok := baseByPath[path]
		if !ok {
			added = append(added, path)
			continue
		}
		modules = append(modules, Delta{
			Path:         path,
			Ca:           prm.Ca - bm.Ca,
			Ce:           prm.Ce - bm.Ce,
			Instability:  float64(prm.Instability) - float64(bm.Instability),
			Abstractness: float64(prm.Abstractness) - float64(bm.Abstractness),
			Distance:     float64(prm.Distance) - float64(bm.Distance),
			LCOM:         int(prm.LCOM) - int(bm.LCOM),
		})
	}

	removed := make([]string, 0)
	for path := range baseByPath {
		if _, ok := prByPath[path]; !ok {
			removed = append(removed, path)
		}
	}

	newCycles, resolvedCycles := diffCycles(base.Cycles, pr.Cycles)

	// Suppress the package-membership signal entirely when the measurement is
	// unreliable so no downstream consumer treats a build-artifact difference
	// as signal.
	if unreliable {
		added = []string{}
		removed = []string{}
	}

	sort.Slice(modules, func(i, j int) bool { return modules[i].Path < modules[j].Path })
	sort.Strings(added)
	sort.Strings(removed)

	newPackages := newPackageEntries(added, removed, baseByPath, prByPath)

	direction := EntropyStable
	if !unreliable {
		direction = computeDirection(modules, newPackages, newCycles, resolvedCycles)
	}

	return GraphDelta{
		Modules:        modules,
		Added:          added,
		Removed:        removed,
		NewPackages:    newPackages,
		NewCycles:      newCycles,
		ResolvedCycles: resolvedCycles,
		Direction:      direction,
		Unreliable:     unreliable,
	}
}

// newPackageEntries builds one [NewPackage] per added path (added and removed
// must be sorted ascending) and pairs each with at most one removed module it
// appears to be a move or rename of. The keys are tried in order — last
// import-path element, package name, structural fingerprint — each over every
// still-unpaired module, so a stronger key always claims a counterpart before
// a weaker one. The result is sorted by Path and is non-nil.
func newPackageEntries(added, removed []string, baseByPath, prByPath map[string]ModuleResult) []NewPackage {
	out := make([]NewPackage, len(added))
	for i, path := range added {
		out[i] = NewPackage{Path: path, LCOM: int(prByPath[path].LCOM)}
	}

	keys := []func(ModuleResult) string{
		func(m ModuleResult) string { return lastPathElement(m.Path) },
		func(m ModuleResult) string { return m.Name },
		func(m ModuleResult) string {
			if m.TotalLines == 0 {
				return "" // no source measured: the fingerprint carries no identity
			}
			return fmt.Sprintf("%d/%d/%d", m.ExportedTypes, m.AbstractTypes, m.TotalLines)
		},
	}
	paired := make(map[string]bool, len(removed))
	for _, key := range keys {
		for i := range out {
			if out[i].MovedFrom != "" {
				continue
			}
			k := key(prByPath[out[i].Path])
			if k == "" {
				continue
			}
			for _, r := range removed {
				if paired[r] || key(baseByPath[r]) != k {
					continue
				}
				paired[r] = true
				out[i].MovedFrom = r
				out[i].BaseLCOM = int(baseByPath[r].LCOM)
				break
			}
		}
	}
	return out
}

// lastPathElement returns the final "/"-separated element of an import path.
func lastPathElement(path string) string {
	if i := strings.LastIndex(path, "/"); i >= 0 {
		return path[i+1:]
	}
	return path
}

// graphUnreliable reports whether a graph indicates an unreliable measurement:
// a non-complete Status or any load-error warning.
func graphUnreliable(g *ModuleGraph) bool {
	if g.Status != StatusComplete {
		return true
	}
	for _, w := range g.Warnings {
		if w.Code == "load-error" {
			return true
		}
	}
	return false
}

// indexModules builds a path-keyed lookup of module results. On duplicate paths
// (which a well-formed graph does not contain) the last entry wins.
func indexModules(mods []ModuleResult) map[string]ModuleResult {
	byPath := make(map[string]ModuleResult, len(mods))
	for _, m := range mods {
		byPath[m.Path] = m
	}
	return byPath
}

// diffCycles classifies cycles into those new in the PR graph and those
// resolved relative to the base graph, comparing by rotation-invariant member
// set. Returned slices are non-nil, de-duplicated by key, carry
// member-normalized cycles, and are sorted by their member-set key.
func diffCycles(baseCycles, prCycles []Cycle) (newCycles, resolvedCycles []Cycle) {
	baseKeys := cycleKeySet(baseCycles)
	prKeys := cycleKeySet(prCycles)

	newCycles = make([]Cycle, 0)
	seenNew := make(map[string]bool)
	for _, c := range prCycles {
		k := cycleKey(c)
		if !baseKeys[k] && !seenNew[k] {
			seenNew[k] = true
			newCycles = append(newCycles, normalizedCycle(c))
		}
	}

	resolvedCycles = make([]Cycle, 0)
	seenResolved := make(map[string]bool)
	for _, c := range baseCycles {
		k := cycleKey(c)
		if !prKeys[k] && !seenResolved[k] {
			seenResolved[k] = true
			resolvedCycles = append(resolvedCycles, normalizedCycle(c))
		}
	}

	sort.Slice(newCycles, func(i, j int) bool { return cycleKey(newCycles[i]) < cycleKey(newCycles[j]) })
	sort.Slice(resolvedCycles, func(i, j int) bool { return cycleKey(resolvedCycles[i]) < cycleKey(resolvedCycles[j]) })
	return newCycles, resolvedCycles
}

// cycleKeySet returns the set of member-set keys for a slice of cycles.
func cycleKeySet(cycles []Cycle) map[string]bool {
	keys := make(map[string]bool, len(cycles))
	for _, c := range cycles {
		keys[cycleKey(c)] = true
	}
	return keys
}

// cycleKey returns the rotation- and order-invariant identity of a cycle: its
// members sorted lexicographically and joined with a NUL ("\x00") separator so
// that member strings cannot collide across boundaries.
func cycleKey(c Cycle) string {
	members := append([]string(nil), c...)
	sort.Strings(members)
	return strings.Join(members, "\x00")
}

// normalizedCycle returns a copy of the cycle with members sorted
// lexicographically, matching the [Cycle] contract of a sorted membership set.
func normalizedCycle(c Cycle) Cycle {
	members := append([]string(nil), c...)
	sort.Strings(members)
	return Cycle(members)
}

// computeDirection derives the reporting-only [EntropyDirection] from the
// per-module deltas, the new packages, and cycle changes using the default
// protected thresholds and the shared 4-decimal round-half-away-from-zero rule. A crossed gate wins
// (degrading); otherwise a sufficiently large improvement or a resolved cycle
// yields improving; otherwise stable.
func computeDirection(modules []Delta, newPackages []NewPackage, newCycles, resolvedCycles []Cycle) EntropyDirection {
	t := DefaultVerdictThresholds()

	gateCrossed := len(newCycles) > 0
	for _, p := range newPackages {
		if newPackageFails(p, t) {
			gateCrossed = true
		}
	}
	improved := len(resolvedCycles) > 0

	for _, m := range modules {
		ri := roundTo4(m.Instability)
		rd := roundTo4(m.Distance)
		if ri >= t.MaxInstabilityDelta || rd >= t.MaxDistanceDelta || m.LCOM >= t.MaxLCOMDelta {
			gateCrossed = true
		}
		if ri <= -t.MaxInstabilityDelta || rd <= -t.MaxDistanceDelta || m.LCOM <= -t.MaxLCOMDelta {
			improved = true
		}
	}

	switch {
	case gateCrossed:
		return EntropyDegrading
	case improved:
		return EntropyImproving
	default:
		return EntropyStable
	}
}
