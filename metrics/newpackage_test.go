package metrics

import (
	"reflect"
	"strings"
	"testing"
)

// pkgMod builds a ModuleResult for new-package tests with an explicit package
// name and structural fingerprint (exported types, abstract types, lines).
func pkgMod(path, name string, exported, abstract, lines, lcom int, inst, dist float64) ModuleResult {
	return ModuleResult{
		Module: Module{
			Path:          path,
			Name:          name,
			ExportedTypes: exported,
			AbstractTypes: abstract,
		},
		Instability:  Instability(inst),
		Distance:     Distance(dist),
		LCOM:         LCOM(lcom),
		Zone:         ZoneNormal,
		TotalLines:   lines,
		Duplications: []Duplication{},
	}
}

func TestComputeDelta_NewPackagesPairing(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		base []ModuleResult
		pr   []ModuleResult
		want []NewPackage
	}{
		{
			name: "no_counterpart",
			base: []ModuleResult{pkgMod("ex/keep", "keep", 1, 0, 10, 1, 0, 0)},
			pr: []ModuleResult{
				pkgMod("ex/keep", "keep", 1, 0, 10, 1, 0, 0),
				pkgMod("ex/fresh", "fresh", 2, 0, 50, 3, 0, 0),
			},
			want: []NewPackage{{Path: "ex/fresh", LCOM: 3}},
		},
		{
			name: "moved_same_last_element",
			base: []ModuleResult{pkgMod("ex/internal/store", "store", 3, 0, 300, 15, 0, 0)},
			pr:   []ModuleResult{pkgMod("ex/pkg/store", "store", 3, 0, 301, 15, 0, 0)},
			want: []NewPackage{{Path: "ex/pkg/store", LCOM: 15, MovedFrom: "ex/internal/store", BaseLCOM: 15}},
		},
		{
			name: "renamed_directory_same_package_name",
			base: []ModuleResult{pkgMod("ex/oldname", "store", 3, 0, 300, 15, 0, 0)},
			pr:   []ModuleResult{pkgMod("ex/newname", "store", 4, 0, 320, 15, 0, 0)},
			want: []NewPackage{{Path: "ex/newname", LCOM: 15, MovedFrom: "ex/oldname", BaseLCOM: 15}},
		},
		{
			name: "renamed_everything_same_fingerprint",
			base: []ModuleResult{pkgMod("ex/foo", "foo", 3, 1, 300, 15, 0, 0)},
			pr:   []ModuleResult{pkgMod("ex/bar", "bar", 3, 1, 300, 15, 0, 0)},
			want: []NewPackage{{Path: "ex/bar", LCOM: 15, MovedFrom: "ex/foo", BaseLCOM: 15}},
		},
		{
			name: "zero_lines_fingerprint_never_pairs",
			base: []ModuleResult{pkgMod("ex/foo", "foo", 0, 0, 0, 0, 0, 0)},
			pr:   []ModuleResult{pkgMod("ex/bar", "bar", 0, 0, 0, 15, 0, 0)},
			want: []NewPackage{{Path: "ex/bar", LCOM: 15}},
		},
		{
			name: "one_to_one_stronger_key_first",
			// ex/a/store would match ex/old by package name, but the last-element
			// pass runs first over every package and gives ex/old/store to
			// ex/a/store; ex/b/cache then takes ex/old by package name, and
			// ex/c/store finds nothing left.
			base: []ModuleResult{
				pkgMod("ex/old", "cache", 1, 0, 40, 1, 0, 0),
				pkgMod("ex/old/store", "store", 1, 0, 50, 14, 0, 0),
			},
			pr: []ModuleResult{
				pkgMod("ex/a/store", "store", 1, 0, 50, 14, 0, 0),
				pkgMod("ex/b/cache", "cache", 9, 0, 99, 2, 0, 0),
				pkgMod("ex/c/store", "store", 7, 0, 70, 20, 0, 0),
			},
			want: []NewPackage{
				{Path: "ex/a/store", LCOM: 14, MovedFrom: "ex/old/store", BaseLCOM: 14},
				{Path: "ex/b/cache", LCOM: 2, MovedFrom: "ex/old", BaseLCOM: 1},
				{Path: "ex/c/store", LCOM: 20},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			gd := ComputeDelta(completeGraph(t, tt.base...), completeGraph(t, tt.pr...))
			if !reflect.DeepEqual(gd.NewPackages, tt.want) {
				t.Errorf("NewPackages: got %+v, want %+v", gd.NewPackages, tt.want)
			}
		})
	}
}

func TestComputeDelta_UnreliableSuppressesNewPackages(t *testing.T) {
	t.Parallel()

	base := completeGraph(t, pkgMod("ex/keep", "keep", 1, 0, 10, 1, 0, 0))
	pr := mustGraph(t, StatusPartial, []ModuleResult{
		pkgMod("ex/keep", "keep", 1, 0, 10, 1, 0, 0),
		pkgMod("ex/sprawl", "sprawl", 1, 0, 200, 30, 0, 0),
	}, nil, []Warning{{Code: "load-error", Message: "x"}})

	gd := ComputeDelta(base, pr)
	if got := len(gd.NewPackages); got != 0 {
		t.Errorf("len(NewPackages): got %d, want 0 when unreliable", got)
	}
	if gd.NewPackages == nil {
		t.Error("NewPackages: got nil, want empty non-nil slice")
	}
}

func TestDecideVerdict_NewPackageLCOM(t *testing.T) {
	t.Parallel()

	keep := pkgMod("ex/keep", "keep", 1, 0, 10, 1, 0.5, 0.5)
	tests := []struct {
		name        string
		base        []ModuleResult
		added       []ModuleResult
		wantVerdict Verdict
		wantReasons []string
		wantDir     EntropyDirection
	}{
		{
			// The issue's package: one struct with 30 fields and 30 methods that
			// each touch one field (LCOM4 = 30), importing many packages.
			name:        "incohesive_new_package_fails",
			added:       []ModuleResult{pkgMod("ex/sprawl", "sprawl", 1, 0, 400, 30, 1.0, 0.0)},
			wantVerdict: VerdictRequestChanges,
			wantReasons: []string{`new-package-lcom: new module "ex/sprawl" lcom 30 >= threshold 12`},
			wantDir:     EntropyDegrading,
		},
		{
			name:        "at_threshold_is_inclusive",
			added:       []ModuleResult{pkgMod("ex/edge", "edge", 1, 0, 100, 12, 0.5, 0.5)},
			wantVerdict: VerdictRequestChanges,
			wantReasons: []string{`new-package-lcom: new module "ex/edge" lcom 12 >= threshold 12`},
			wantDir:     EntropyDegrading,
		},
		{
			name:        "below_threshold_passes",
			added:       []ModuleResult{pkgMod("ex/edge", "edge", 1, 0, 100, 11, 0.5, 0.5)},
			wantVerdict: VerdictApprove,
			wantDir:     EntropyStable,
		},
		{
			name:        "small_cohesive_package_passes",
			added:       []ModuleResult{pkgMod("ex/tidy", "tidy", 2, 1, 80, 1, 0.5, 0.17)},
			wantVerdict: VerdictApprove,
			wantDir:     EntropyStable,
		},
		{
			// A new main package is maximally unstable and far from the main
			// sequence by design; neither is judged for a new package.
			name:        "new_main_package_passes",
			added:       []ModuleResult{pkgMod("ex/cmd/tool", "main", 0, 0, 60, 0, 1.0, 0.0)},
			wantVerdict: VerdictApprove,
			wantDir:     EntropyStable,
		},
		{
			// A new leaf (I = 0, A = 0) sits at D = 1 by design.
			name:        "new_leaf_in_zone_of_pain_passes",
			added:       []ModuleResult{pkgMod("ex/consts", "consts", 3, 0, 30, 0, 0.0, 1.0)},
			wantVerdict: VerdictApprove,
			wantDir:     EntropyStable,
		},
		{
			name:        "renamed_high_lcom_package_passes",
			base:        []ModuleResult{pkgMod("ex/foo", "foo", 3, 1, 300, 20, 0.5, 0.5)},
			added:       []ModuleResult{pkgMod("ex/bar", "bar", 3, 1, 300, 20, 0.5, 0.5)},
			wantVerdict: VerdictApprove,
			wantDir:     EntropyStable,
		},
		{
			name:        "moved_package_with_small_growth_passes",
			base:        []ModuleResult{pkgMod("ex/internal/store", "store", 3, 0, 300, 20, 0.5, 0.5)},
			added:       []ModuleResult{pkgMod("ex/pkg/store", "store", 3, 0, 320, 21, 0.5, 0.5)},
			wantVerdict: VerdictApprove,
			wantDir:     EntropyStable,
		},
		{
			name:        "moved_package_that_grew_fails",
			base:        []ModuleResult{pkgMod("ex/internal/store", "store", 3, 0, 300, 11, 0.5, 0.5)},
			added:       []ModuleResult{pkgMod("ex/pkg/store", "store", 3, 0, 380, 13, 0.5, 0.5)},
			wantVerdict: VerdictRequestChanges,
			wantReasons: []string{`new-package-lcom: new module "ex/pkg/store" lcom 13 >= threshold 12 (moved from "ex/internal/store", lcom delta 2 >= threshold 2)`},
			wantDir:     EntropyDegrading,
		},
		{
			name: "reasons_sorted_by_path",
			added: []ModuleResult{
				pkgMod("ex/zz", "zz", 1, 0, 100, 13, 0.5, 0.5),
				pkgMod("ex/aa", "aa", 1, 0, 101, 14, 0.5, 0.5),
			},
			wantVerdict: VerdictRequestChanges,
			wantReasons: []string{
				`new-package-lcom: new module "ex/aa" lcom 14 >= threshold 12`,
				`new-package-lcom: new module "ex/zz" lcom 13 >= threshold 12`,
			},
			wantDir: EntropyDegrading,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			base := completeGraph(t, append([]ModuleResult{keep}, tt.base...)...)
			pr := completeGraph(t, append([]ModuleResult{keep}, tt.added...)...)
			gd := ComputeDelta(base, pr)

			verdict, reasons := DecideVerdict(gd, DefaultVerdictThresholds())
			if verdict != tt.wantVerdict {
				t.Errorf("verdict: got %v, want %v (reasons %v)", verdict, tt.wantVerdict, reasons)
			}
			if !reflect.DeepEqual(reasons, tt.wantReasons) {
				t.Errorf("reasons: got %#v, want %#v", reasons, tt.wantReasons)
			}
			if gd.Direction != tt.wantDir {
				t.Errorf("direction: got %v, want %v", gd.Direction, tt.wantDir)
			}
		})
	}
}

func TestDecideVerdict_NewPackageLCOMTightened(t *testing.T) {
	t.Parallel()

	base := completeGraph(t, pkgMod("ex/keep", "keep", 1, 0, 10, 1, 0, 0))
	pr := completeGraph(t,
		pkgMod("ex/keep", "keep", 1, 0, 10, 1, 0, 0),
		pkgMod("ex/mid", "mid", 1, 0, 90, 5, 0, 0),
	)
	gd := ComputeDelta(base, pr)

	if verdict, _ := DecideVerdict(gd, DefaultVerdictThresholds()); verdict != VerdictApprove {
		t.Errorf("default verdict: got %v, want %v", verdict, VerdictApprove)
	}

	tightened := DefaultVerdictThresholds()
	tightened.MaxNewPackageLCOM = 5
	verdict, reasons := DecideVerdict(gd, tightened)
	if verdict != VerdictRequestChanges {
		t.Errorf("tightened verdict: got %v, want %v", verdict, VerdictRequestChanges)
	}
	if len(reasons) != 1 || !strings.Contains(reasons[0], `"ex/mid" lcom 5 >= threshold 5`) {
		t.Errorf("tightened reasons: got %v, want one naming ex/mid", reasons)
	}
}

func TestDecideVerdict_NewPackageReasonsFollowModuleReasons(t *testing.T) {
	t.Parallel()

	base := completeGraph(t, pkgMod("ex/zz", "zz", 1, 0, 10, 1, 0, 0))
	pr := completeGraph(t,
		pkgMod("ex/zz", "zz", 1, 0, 10, 1, 0.5, 0),
		pkgMod("ex/aa", "aa", 1, 0, 90, 30, 0, 0),
	)
	_, reasons := DecideVerdict(ComputeDelta(base, pr), DefaultVerdictThresholds())
	if len(reasons) != 2 {
		t.Fatalf("reasons: got %v, want 2", reasons)
	}
	if !strings.HasPrefix(reasons[0], "instability:") || !strings.HasPrefix(reasons[1], "new-package-lcom:") {
		t.Errorf("reason order: got %v, want module reasons before new-package reasons", reasons)
	}
}
