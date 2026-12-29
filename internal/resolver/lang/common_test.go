package lang

import (
	"slices"
	"testing"

	"github.com/roshankumar0036singh/gographctx/internal/graph"
	"github.com/roshankumar0036singh/gographctx/internal/parser"
	"github.com/roshankumar0036singh/gographctx/internal/resolver"
)

func buildTestResolutionContext(t *testing.T, files []*parser.ParsedFile, fn func(rc *resolver.ResolutionContext)) {
	t.Helper()
	g := graph.New()
	for _, pf := range files {
		if err := AddParsedFileToGraph(g, pf); err != nil {
			t.Fatalf("AddParsedFileToGraph(%q) failed: %v", pf.Path, err)
		}
	}
	g.View(func(view *graph.ReadView) {
		rc := &resolver.ResolutionContext{View: view}
		rc.IndexFiles(files)
		fn(rc)
	})
}

func TestInferUnannotatedReturnType(t *testing.T) {
	files := []*parser.ParsedFile{
		{
			Path:     "pkg/types.py",
			Language: "python",
			Package:  "pkg",
			// Mixed type decorations (`*`, `&mut`, `| null`) intentionally exercise language-agnostic StripTypeDecorations.
			Classes: []parser.ParsedClass{
				{Name: "Order", QName: "pkg::Order", Kind: graph.KindClass, Exported: true},
				{Name: "Invoice", QName: "pkg::Invoice", Kind: graph.KindClass, Exported: true},
				{Name: "Service", QName: "pkg::Service", Kind: graph.KindClass, Exported: true},
				{Name: "Repo", QName: "pkg::Repo", Kind: graph.KindClass, Exported: true},
			},
			Functions: []parser.ParsedFunction{
				{
					Name:       "annotated_helper",
					QName:      "pkg::annotated_helper",
					ReturnType: "*Order",
				},
				{
					Name:  "unannotated_helper",
					QName: "pkg::unannotated_helper",
					ReturnExprs: []parser.ParsedLocalVar{
						{InitCallee: "Order", IsConstructor: true},
					},
				},
				{
					Name:         "get_repo",
					QName:        "pkg::Service::get_repo",
					ReceiverType: "Service",
					IsMethod:     true,
					ReturnExprs: []parser.ParsedLocalVar{
						{InitCallee: "Repo", IsConstructor: true},
					},
				},
				{
					Name:       "explicit_typed",
					QName:      "pkg::explicit_typed",
					ReturnType: "Invoice",
				},
				{
					Name:  "empty_returns",
					QName: "pkg::empty_returns",
				},
				{
					Name:  "unanimous_returns",
					QName: "pkg::unanimous_returns",
					ReturnExprs: []parser.ParsedLocalVar{
						{ExplicitType: "*Order | null"},
						{InitCallee: "Order", IsConstructor: true},
					},
				},
				{
					Name:  "conflicting_returns",
					QName: "pkg::conflicting_returns",
					ReturnExprs: []parser.ParsedLocalVar{
						{InitCallee: "Order", IsConstructor: true},
						{InitCallee: "Invoice", IsConstructor: true},
					},
				},
				{
					Name:  "partial_unresolved",
					QName: "pkg::partial_unresolved",
					ReturnExprs: []parser.ParsedLocalVar{
						{InitCallee: "Order", IsConstructor: true},
						{InitCallee: "missing_fn"},
					},
				},
				{
					Name:         "return_self",
					QName:        "pkg::Service::return_self",
					ReceiverType: "*Service",
					IsMethod:     true,
					ReturnExprs: []parser.ParsedLocalVar{
						{InitAlias: "self"},
					},
				},
				{
					Name:  "return_param",
					QName: "pkg::return_param",
					Params: []graph.Param{
						{Name: "repo", Type: "&mut Repo"},
					},
					ReturnExprs: []parser.ParsedLocalVar{
						{InitAlias: "repo"},
					},
				},
				{
					Name:  "return_local_mixin",
					QName: "pkg::return_local_mixin",
					ReturnExprs: []parser.ParsedLocalVar{
						{InitAlias: "obj"},
					},
				},
				{
					Name:  "return_object_only",
					QName: "pkg::return_object_only",
					ReturnExprs: []parser.ParsedLocalVar{
						{InitAlias: "plain"},
					},
				},
				{
					Name:  "return_pkg_func_annotated",
					QName: "pkg::return_pkg_func_annotated",
					ReturnExprs: []parser.ParsedLocalVar{
						{InitCallee: "annotated_helper"},
					},
				},
				{
					Name:  "return_pkg_func_inferred",
					QName: "pkg::return_pkg_func_inferred",
					ReturnExprs: []parser.ParsedLocalVar{
						{InitCallee: "unannotated_helper"},
					},
				},
				{
					Name:         "return_self_method",
					QName:        "pkg::Service::return_self_method",
					ReceiverType: "*Service",
					IsMethod:     true,
					ReturnExprs: []parser.ParsedLocalVar{
						{InitReceiver: "self", InitCallee: "get_repo"},
					},
				},
				{
					Name:  "return_param_method",
					QName: "pkg::return_param_method",
					Params: []graph.Param{
						{Name: "svc", Type: "Service"},
					},
					ReturnExprs: []parser.ParsedLocalVar{
						{InitReceiver: "svc", InitCallee: "get_repo"},
					},
				},
			},
			LocalVars: []parser.ParsedLocalVar{
				{ScopeQName: "pkg::return_local_mixin", Name: "obj", ExplicitType: "Object"},
				{ScopeQName: "pkg::return_local_mixin", Name: "obj", ExplicitType: "Order"},
				{ScopeQName: "pkg::return_object_only", Name: "plain", ExplicitType: "Object"},
			},
		},
		{
			Path:     "web/widget.js",
			Language: "javascript",
			Package:  "web",
			Functions: []parser.ParsedFunction{
				{
					Name:     "createWidget",
					QName:    "web::createWidget",
					Exported: true,
					ReturnExprs: []parser.ParsedLocalVar{
						{InitCallee: "Widget", IsConstructor: true},
					},
				},
			},
		},
		{
			Path:     "web/app.js",
			Language: "javascript",
			Package:  "web",
			Imports: []parser.ParsedImport{
				{Path: "./widget", Alias: "makeWidget", IsRelative: true},
				{Path: "./cfg", Alias: "cfgMod", IsRelative: true},
				{Path: "express", Alias: "express", IsRelative: false},
				{Path: "axios", Names: []string{"Axios"}, IsRelative: false},
				{Path: "dup_pkg", Names: []string{"makeDup"}, Alias: "Dup", IsRelative: false},
			},
			Classes: []parser.ParsedClass{
				{Name: "LocalBox", QName: "web::LocalBox", Kind: graph.KindClass},
			},
			Functions: []parser.ParsedFunction{
				{
					Name:  "ctor_new_receiver",
					QName: "web::ctor_new_receiver",
					ReturnExprs: []parser.ParsedLocalVar{
						{InitCallee: "new", InitReceiver: "*LocalBox", IsConstructor: true},
					},
				},
				{
					Name:         "ctor_this",
					QName:        "web::LocalBox::ctor_this",
					ReceiverType: "LocalBox",
					IsMethod:     true,
					ReturnExprs: []parser.ParsedLocalVar{
						{InitCallee: "this", IsConstructor: true},
					},
				},
				{
					Name:  "js_external_ctor",
					QName: "web::js_external_ctor",
					ReturnExprs: []parser.ParsedLocalVar{
						{InitCallee: "Axios", IsConstructor: true},
					},
				},
				{
					Name:  "js_external_method",
					QName: "web::js_external_method",
					ReturnExprs: []parser.ParsedLocalVar{
						{InitReceiver: "express", InitCallee: "Router"},
					},
				},
				{
					Name:  "rel_module_alias",
					QName: "web::rel_module_alias",
					ReturnExprs: []parser.ParsedLocalVar{
						{InitAlias: "cfgMod"},
					},
				},
				{
					Name:  "rel_module_default_call",
					QName: "web::rel_module_default_call",
					ReturnExprs: []parser.ParsedLocalVar{
						{InitCallee: "makeWidget"},
					},
				},
				{
					Name:  "ambiguous_import_call",
					QName: "web::ambiguous_import_call",
					ReturnExprs: []parser.ParsedLocalVar{
						{InitCallee: "Dup"},
					},
				},
			},
		},
		{
			Path:     "other/a.js",
			Language: "javascript",
			Package:  "other_a",
			Functions: []parser.ParsedFunction{
				{Name: "makeDup", QName: "other_a::makeDup", ReturnType: "Order"},
			},
		},
		{
			Path:     "other/b.js",
			Language: "javascript",
			Package:  "other_b",
			Functions: []parser.ParsedFunction{
				{Name: "makeDup", QName: "other_b::makeDup", ReturnType: "Invoice"},
			},
		},
	}

	buildTestResolutionContext(t, files, func(rc *resolver.ResolutionContext) {
		tests := []struct {
			name   string
			rc     *resolver.ResolutionContext
			fnNode graph.Node
			depth  int
			want   string
		}{
			{
				name:   "nil resolution context",
				rc:     nil,
				fnNode: graph.Node{File: "pkg/types.py", QName: "pkg::unanimous_returns"},
				want:   "",
			},
			{
				name:   "depth limit exceeded",
				rc:     rc,
				fnNode: graph.Node{File: "pkg/types.py", QName: "pkg::unanimous_returns"},
				depth:  3,
				want:   "",
			},
			{
				name:   "missing file or qname",
				rc:     rc,
				fnNode: graph.Node{File: "", QName: "pkg::unanimous_returns"},
				want:   "",
			},
			{
				name:   "unindexed file",
				rc:     rc,
				fnNode: graph.Node{File: "pkg/missing.py", QName: "pkg::foo"},
				want:   "",
			},
			{
				name:   "function not found in file",
				rc:     rc,
				fnNode: graph.Node{File: "pkg/types.py", QName: "pkg::nonexistent"},
				want:   "",
			},
			{
				name:   "explicit return type returned directly",
				rc:     rc,
				fnNode: graph.Node{File: "pkg/types.py", QName: "pkg::explicit_typed"},
				want:   "Invoice",
			},
			{
				name:   "no return expressions",
				rc:     rc,
				fnNode: graph.Node{File: "pkg/types.py", QName: "pkg::empty_returns"},
				want:   "",
			},
			{
				name:   "unanimous multi-return",
				rc:     rc,
				fnNode: graph.Node{File: "pkg/types.py", QName: "pkg::unanimous_returns"},
				want:   "Order",
			},
			{
				name:   "conflicting multi-return abstains",
				rc:     rc,
				fnNode: graph.Node{File: "pkg/types.py", QName: "pkg::conflicting_returns"},
				want:   "",
			},
			{
				name:   "partial unresolved return abstains",
				rc:     rc,
				fnNode: graph.Node{File: "pkg/types.py", QName: "pkg::partial_unresolved"},
				want:   "",
			},
			{
				name:   "return self alias strips decorations",
				rc:     rc,
				fnNode: graph.Node{File: "pkg/types.py", QName: "pkg::Service::return_self"},
				want:   "Service",
			},
			{
				name:   "return typed param alias",
				rc:     rc,
				fnNode: graph.Node{File: "pkg/types.py", QName: "pkg::return_param"},
				want:   "Repo",
			},
			{
				name:   "later local var overrides Object fallback",
				rc:     rc,
				fnNode: graph.Node{File: "pkg/types.py", QName: "pkg::return_local_mixin"},
				want:   "Order",
			},
			{
				name:   "Object fallback used when no later override",
				rc:     rc,
				fnNode: graph.Node{File: "pkg/types.py", QName: "pkg::return_object_only"},
				want:   "Object",
			},
			{
				name:   "same-package annotated callee",
				rc:     rc,
				fnNode: graph.Node{File: "pkg/types.py", QName: "pkg::return_pkg_func_annotated"},
				want:   "Order",
			},
			{
				name:   "same-package unannotated callee recursive",
				rc:     rc,
				fnNode: graph.Node{File: "pkg/types.py", QName: "pkg::return_pkg_func_inferred"},
				depth:  0,
				want:   "Order",
			},
			{
				name:   "same-package unannotated callee hits depth cap",
				rc:     rc,
				fnNode: graph.Node{File: "pkg/types.py", QName: "pkg::return_pkg_func_inferred"},
				depth:  2,
				want:   "",
			},
			{
				name:   "self method call inferred recursively",
				rc:     rc,
				fnNode: graph.Node{File: "pkg/types.py", QName: "pkg::Service::return_self_method"},
				want:   "Repo",
			},
			{
				name:   "typed param method call",
				rc:     rc,
				fnNode: graph.Node{File: "pkg/types.py", QName: "pkg::return_param_method"},
				want:   "Repo",
			},
			{
				name:   "new with InitReceiver",
				rc:     rc,
				fnNode: graph.Node{File: "web/app.js", QName: "web::ctor_new_receiver"},
				want:   "LocalBox",
			},
			{
				name:   "new this resolves to receiver type",
				rc:     rc,
				fnNode: graph.Node{File: "web/app.js", QName: "web::LocalBox::ctor_this"},
				want:   "LocalBox",
			},
			{
				name:   "js external named constructor",
				rc:     rc,
				fnNode: graph.Node{File: "web/app.js", QName: "web::js_external_ctor"},
				want:   "external:axios",
			},
			{
				name:   "js external receiver method",
				rc:     rc,
				fnNode: graph.Node{File: "web/app.js", QName: "web::js_external_method"},
				want:   "external:express",
			},
			{
				name:   "relative module alias",
				rc:     rc,
				fnNode: graph.Node{File: "web/app.js", QName: "web::rel_module_alias"},
				want:   "mod:web/cfg",
			},
			{
				name:   "relative module default function call",
				rc:     rc,
				fnNode: graph.Node{File: "web/app.js", QName: "web::rel_module_default_call"},
				want:   "Widget",
			},
			{
				name:   "ambiguous imported symbol abstains",
				rc:     rc,
				fnNode: graph.Node{File: "web/app.js", QName: "web::ambiguous_import_call"},
				want:   "",
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				got := InferUnannotatedReturnType(tc.rc, tc.fnNode, tc.depth)
				if got != tc.want {
					t.Fatalf("InferUnannotatedReturnType() = %q, want %q", got, tc.want)
				}
			})
		}
	})
}

func TestLookupChainedMethodReturnType(t *testing.T) {
	files := []*parser.ParsedFile{
		{
			Path:     "pkgA/models.rs",
			Language: "rust",
			Package:  "pkgA",
			// Mixed type syntax (`Option<*Session>`, `Result<Client, Error>`) intentionally exercises language-agnostic extractPrimaryInnerType.
			Classes: []parser.ParsedClass{
				{Name: "Builder", QName: "pkgA::Builder", Kind: graph.KindStruct},
				{Name: "Client", QName: "pkgA::Client", Kind: graph.KindStruct},
				{Name: "Session", QName: "pkgA::Session", Kind: graph.KindStruct},
			},
			Variables: []parser.ParsedVariable{
				{Name: "non_func", QName: "pkgA::Builder::non_func", Type: "Client"},
			},
			Functions: []parser.ParsedFunction{
				{
					Name:         "build",
					QName:        "pkgA::Builder::build",
					ReceiverType: "Builder",
					IsMethod:     true,
					ReturnType:   "Result<Client, Error>",
				},
				{
					Name:         "infer_client",
					QName:        "pkgA::Builder::infer_client",
					ReceiverType: "Builder",
					IsMethod:     true,
					ReturnExprs: []parser.ParsedLocalVar{
						{InitCallee: "Client", IsConstructor: true},
					},
				},
				{
					Name:         "bare_wrapper",
					QName:        "pkgA::Builder::bare_wrapper",
					ReceiverType: "Builder",
					IsMethod:     true,
					ReturnType:   "Option",
				},
				{
					Name:         "open",
					QName:        "pkgA::Client::open",
					ReceiverType: "Client",
					IsMethod:     true,
					ReturnType:   "Option<*Session>",
				},
				{
					Name:         "ambig_local",
					QName:        "pkgA::Client::ambig_local",
					ReceiverType: "Client",
					IsMethod:     true,
					ReturnType:   "Session",
				},
				{
					Name:         "ambig_local",
					QName:        "pkgA::Alt::ambig_local",
					ReceiverType: "Client",
					IsMethod:     true,
					ReturnType:   "Builder",
				},
			},
		},
		{
			Path:     "pkgB/other.rs",
			Language: "rust",
			Package:  "pkgB",
			Classes: []parser.ParsedClass{
				{Name: "RemoteSession", QName: "pkgB::RemoteSession", Kind: graph.KindStruct},
			},
			Functions: []parser.ParsedFunction{
				{
					Name:         "open",
					QName:        "pkgB::Client::open",
					ReceiverType: "Client",
					IsMethod:     true,
					ReturnType:   "RemoteSession",
				},
				{
					Name:         "cross_only",
					QName:        "pkgB::Client::cross_only",
					ReceiverType: "Client",
					IsMethod:     true,
					ReturnType:   "RemoteSession",
				},
				{
					Name:         "cross_ambig",
					QName:        "pkgB::Client::cross_ambig",
					ReceiverType: "Client",
					IsMethod:     true,
					ReturnType:   "RemoteSession",
				},
			},
		},
		{
			Path:     "pkgC/other.rs",
			Language: "rust",
			Package:  "pkgC",
			Functions: []parser.ParsedFunction{
				{
					Name:         "cross_ambig",
					QName:        "pkgC::Client::cross_ambig",
					ReceiverType: "Client",
					IsMethod:     true,
					ReturnType:   "Session",
				},
			},
		},
		{
			Path:     "flat.py",
			Language: "python",
			Functions: []parser.ParsedFunction{
				{
					Name:         "flat_method",
					QName:        "flat_method",
					ReceiverType: "FlatRecv",
					IsMethod:     true,
					ReturnType:   "FlatOut",
				},
			},
		},
	}

	buildTestResolutionContext(t, files, func(rc *resolver.ResolutionContext) {
		tests := []struct {
			name       string
			rc         *resolver.ResolutionContext
			cur        resolver.TypeInfo
			methodName string
			want       resolver.TypeInfo
			wantOK     bool
		}{
			{
				name:       "nil rc",
				rc:         nil,
				cur:        resolver.TypeInfo{Name: "Builder", QName: "pkgA::Builder"},
				methodName: "build",
				wantOK:     false,
			},
			{
				name:       "empty method name",
				rc:         rc,
				cur:        resolver.TypeInfo{Name: "Builder", QName: "pkgA::Builder"},
				methodName: "",
				wantOK:     false,
			},
			{
				name:       "qname lookup unwraps Result and resolves target QName",
				rc:         rc,
				cur:        resolver.TypeInfo{Name: "Builder", QName: "pkgA::Builder", Package: "pkgA"},
				methodName: "build",
				want:       resolver.TypeInfo{Name: "Client", QName: "pkgA::Client", Package: "pkgA"},
				wantOK:     true,
			},
			{
				name:       "qname lookup infers unannotated method return type",
				rc:         rc,
				cur:        resolver.TypeInfo{Name: "Builder", QName: "pkgA::Builder", Package: "pkgA"},
				methodName: "infer_client",
				want:       resolver.TypeInfo{Name: "Client", QName: "pkgA::Client", Package: "pkgA"},
				wantOK:     true,
			},
			{
				name:       "non-function node at qname ignored",
				rc:         rc,
				cur:        resolver.TypeInfo{Name: "Builder", QName: "pkgA::Builder", Package: "pkgA"},
				methodName: "non_func",
				wantOK:     false,
			},
			{
				name:       "bare wrapper return type yields empty inner type",
				rc:         rc,
				cur:        resolver.TypeInfo{Name: "Builder", QName: "pkgA::Builder", Package: "pkgA"},
				methodName: "bare_wrapper",
				wantOK:     false,
			},
			{
				name:       "same-package method preferred over cross-package homonym",
				rc:         rc,
				cur:        resolver.TypeInfo{Name: "*Client[T]", Package: "pkgA"},
				methodName: "open",
				want:       resolver.TypeInfo{Name: "Session", QName: "pkgA::Session", Package: "pkgA"},
				wantOK:     true,
			},
			{
				name:       "same-package ambiguity abstains",
				rc:         rc,
				cur:        resolver.TypeInfo{Name: "Client", Package: "pkgA"},
				methodName: "ambig_local",
				wantOK:     false,
			},
			{
				name:       "cross-package unique match when package unset",
				rc:         rc,
				cur:        resolver.TypeInfo{Name: "Client"},
				methodName: "cross_only",
				want:       resolver.TypeInfo{Name: "RemoteSession", QName: "pkgB::RemoteSession", Package: "pkgB"},
				wantOK:     true,
			},
			{
				name:       "cross-package ambiguity abstains",
				rc:         rc,
				cur:        resolver.TypeInfo{Name: "Client"},
				methodName: "cross_ambig",
				wantOK:     false,
			},
			{
				name:       "receiver mismatch does not match",
				rc:         rc,
				cur:        resolver.TypeInfo{Name: "Unrelated", Package: "pkgA"},
				methodName: "open",
				wantOK:     false,
			},
			{
				name:       "preserves cur.Package when method QName has no package prefix",
				rc:         rc,
				cur:        resolver.TypeInfo{Name: "FlatRecv", Package: "fallback_pkg"},
				methodName: "flat_method",
				want:       resolver.TypeInfo{Name: "FlatOut", Package: "fallback_pkg"},
				wantOK:     true,
			},
		}

		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				got, ok := lookupChainedMethodReturnType(tc.rc, tc.cur, tc.methodName)
				if ok != tc.wantOK || got != tc.want {
					t.Fatalf("lookupChainedMethodReturnType() = (%+v, %v), want (%+v, %v)", got, ok, tc.want, tc.wantOK)
				}
			})
		}
	})
}

func TestFilterUniqueFunctionMatches(t *testing.T) {
	fnA := graph.Node{UID: graph.GenerateNodeUID(graph.KindFunction, "a::Run", 0), Kind: graph.KindFunction, Name: "Run", File: "a.go"}
	fnB := graph.Node{UID: graph.GenerateNodeUID(graph.KindFunction, "b::Run", 0), Kind: graph.KindFunction, Name: "Run", File: "b.go"}
	cls := graph.Node{UID: graph.GenerateNodeUID(graph.KindClass, "a::Runner", 0), Kind: graph.KindClass, Name: "Runner"}
	ifaceMethod := graph.Node{
		UID:        graph.GenerateNodeUID(graph.KindFunction, "a::Iface::Run", 0),
		Kind:       graph.KindFunction,
		Name:       "Run",
		Decorators: []string{"go:interface_method"},
	}
	traitMethod := graph.Node{
		UID:        graph.GenerateNodeUID(graph.KindFunction, "a::Trait::Run", 0),
		Kind:       graph.KindFunction,
		Name:       "Run",
		Decorators: []string{"rust:trait_method"},
	}

	sortedAB := []graph.UID{fnA.UID, fnB.UID}
	slices.SortFunc(sortedAB, func(a, b graph.UID) int { return a.Compare(b) })

	tests := []struct {
		name         string
		nodes        []graph.Node
		concreteOnly bool
		pred         func(graph.Node) bool
		wantUID      graph.UID
		wantOK       bool
		wantCands    []graph.UID
	}{
		{
			name:         "nil slice",
			nodes:        nil,
			concreteOnly: true,
			wantOK:       false,
			wantCands:    nil,
		},
		{
			name:         "ignores non-function nodes",
			nodes:        []graph.Node{cls, fnA},
			concreteOnly: true,
			wantUID:      fnA.UID,
			wantOK:       true,
			wantCands:    []graph.UID{fnA.UID},
		},
		{
			name:         "concreteOnly excludes interface and trait methods",
			nodes:        []graph.Node{ifaceMethod, traitMethod, fnA},
			concreteOnly: true,
			wantUID:      fnA.UID,
			wantOK:       true,
			wantCands:    []graph.UID{fnA.UID},
		},
		{
			name:         "concreteOnly false retains interface methods",
			nodes:        []graph.Node{ifaceMethod},
			concreteOnly: false,
			wantUID:      ifaceMethod.UID,
			wantOK:       true,
			wantCands:    []graph.UID{ifaceMethod.UID},
		},
		{
			name:         "predicate narrows multiple concrete functions to unique match",
			nodes:        []graph.Node{fnA, fnB},
			concreteOnly: true,
			pred:         func(n graph.Node) bool { return n.File == "b.go" },
			wantUID:      fnB.UID,
			wantOK:       true,
			wantCands:    []graph.UID{fnB.UID},
		},
		{
			name:         "multiple concrete matches return sorted candidate UIDs",
			nodes:        []graph.Node{fnB, fnA, ifaceMethod},
			concreteOnly: true,
			wantOK:       false,
			wantCands:    sortedAB,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, ok, cands := FilterUniqueFunctionMatches(tc.nodes, tc.concreteOnly, tc.pred)
			if ok != tc.wantOK {
				t.Fatalf("ok = %v, want %v (got=%+v, cands=%v)", ok, tc.wantOK, got, cands)
			}
			if got.UID != tc.wantUID {
				t.Fatalf("unique.UID = %v, want %v", got.UID, tc.wantUID)
			}
			if !slices.Equal(cands, tc.wantCands) {
				t.Fatalf("candidateUIDs = %v, want %v", cands, tc.wantCands)
			}
		})
	}
}
