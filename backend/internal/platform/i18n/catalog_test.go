package i18n

import (
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// messageArg says which argument of a call carries a user-facing message.
var messageArg = map[string]int{
	"NewError": 2, // httpx.NewError(status, code, msg)
	"Fail":     1, // v.Fail(field, msg)
	"Check":    2, // v.Check(ok, field, msg)
	"T":        1, // i18n.T(lang, msg)
	"TC":       1, // i18n.TC(ctx, msg)
}

// TestCatalogCoversAllMessages walks backend/internal and fails for any
// user-facing Uzbek literal without a Russian and English translation.
func TestCatalogCoversAllMessages(t *testing.T) {
	root := filepath.Join("..", "..")
	fset := token.NewFileSet()
	seen := 0
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") || strings.Contains(path, "/sqlc/") {
			return err
		}
		f, err := parser.ParseFile(fset, path, nil, 0)
		if err != nil {
			return err
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			name := ""
			switch fn := call.Fun.(type) {
			case *ast.SelectorExpr:
				name = fn.Sel.Name
			case *ast.Ident:
				name = fn.Name
			}
			check := func(e ast.Expr) {
				lit, ok := e.(*ast.BasicLit)
				if !ok || lit.Kind != token.STRING {
					return
				}
				s, _ := strconv.Unquote(lit.Value)
				seen++
				if _, ok := catalog[s]; !ok {
					t.Errorf("%s: no translation for %q", fset.Position(lit.Pos()), s)
				}
			}
			if i, ok := messageArg[name]; ok && len(call.Args) > i {
				check(call.Args[i])
			}
			// httpx.Validation(map[string]string{"field": "message"})
			if name == "Validation" && len(call.Args) == 1 {
				if cl, ok := call.Args[0].(*ast.CompositeLit); ok {
					for _, el := range cl.Elts {
						if kv, ok := el.(*ast.KeyValueExpr); ok {
							check(kv.Value)
						}
					}
				}
			}
			return true
		})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if seen < 30 {
		t.Fatalf("only %d messages found; is the walker broken?", seen)
	}
	for uz, e := range catalog {
		if e.ru == "" || e.en == "" {
			t.Errorf("incomplete translation for %q", uz)
		}
	}
}

func TestParse(t *testing.T) {
	cases := map[string]Lang{
		"":                        UZ,
		"ru-RU,ru;q=0.9,en;q=0.8": RU,
		"en-US,en;q=0.9":          EN,
		"de-DE,en;q=0.5,ru;q=0.7": RU,
		"uz-Latn-UZ":              UZ,
		"fr":                      UZ,
		"en;q=0.2, uz;q=0.9":      UZ,
	}
	for h, want := range cases {
		if got := Parse(h); got != want {
			t.Errorf("Parse(%q) = %s, want %s", h, got, want)
		}
	}
}

func TestT(t *testing.T) {
	if T(RU, "Juda qisqa") != "Слишком коротко" || T(EN, "Juda qisqa") != "Too short" || T(UZ, "Juda qisqa") != "Juda qisqa" {
		t.Fatal("translation mismatch")
	}
	if T(EN, "noma'lum matn") != "noma'lum matn" {
		t.Fatal("unknown text must fall back to Uzbek")
	}
}
