package enumx_test

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"

	xenumx "github.com/xoctopus/x/enumx"
	"github.com/xoctopus/x/misc/must"
	"github.com/xoctopus/x/testx"

	testdata "github.com/xoctopus/genx/devpkg/testdata/enumx"
	"github.com/xoctopus/genx/devpkg/testdata/enumx/catalog"
	"github.com/xoctopus/genx/pkg/genx"
)

func Example() {
	cwd := must.NoErrorV(os.Getwd())

	entry := filepath.Join(cwd, "..", "testdata", "enumx")

	ctx := genx.NewContext(&genx.Args{
		Entrypoint: []string{entry, filepath.Join(entry, "catalog")},
	})

	if err := ctx.Execute(context.Background(), genx.Get()...); err != nil {
		panic(err)
	}

	// Output:
}

func TestGeneratedMapping(t *testing.T) {
	testx.Expect(t, testdata.PRODUCT_TYPE__MEN_CLOTH.Category(), testx.Equal(testdata.PRODUCT_CATEGORY__CLOTHING))
	testx.Expect(t, testdata.PRODUCT_TYPE__MEN_CLOTH.Status(), testx.Equal(testdata.STATUS__ENABLED))

	testx.Expect(t, testdata.PRODUCT_TYPE__SMART_PHONE.Category(), testx.Equal(testdata.PRODUCT_CATEGORY__3C))
	testx.Expect(t, testdata.PRODUCT_TYPE__SMART_PHONE.Status(), testx.Equal(testdata.STATUS__DISABLED))

	testx.Expect(t, testdata.PRODUCT_TYPE__BOOK.Category(), testx.Equal(testdata.PRODUCT_CATEGORY__3C))
	testx.Expect(t, testdata.PRODUCT_TYPE__BOOK.Status(), testx.Equal(testdata.STATUS_UNKNOWN))

	testx.Expect(t, testdata.PRODUCT_TYPE_UNKNOWN.Category(), testx.Equal(testdata.PRODUCT_CATEGORY_UNKNOWN))
	testx.Expect(t, testdata.PRODUCT_TYPE_UNKNOWN.Status(), testx.Equal(testdata.STATUS_UNKNOWN))
}

func TestParseUnknownFix(t *testing.T) {
	_, err := testdata.ParseProductType("INVALID")
	testx.Expect(t, err, testx.Failed())

	v, err := testdata.ParseProductType("UNKNOWN_99")
	testx.Expect(t, err, testx.Succeed())
	testx.Expect(t, v, testx.Equal(testdata.ProductType(99)))
}

func TestGeneratedCatalog(t *testing.T) {
	// Non-catalog enums must not implement enumx.Catalog.
	_, ok := any(testdata.ProductType(0)).(xenumx.Catalog)
	testx.Expect(t, ok, testx.BeFalse())

	_, ok = any(catalog.Channel(0)).(xenumx.Catalog)
	testx.Expect(t, ok, testx.BeFalse())

	// Catalog enums implement enumx.Catalog.
	_, ok = any(catalog.Department(0)).(xenumx.Catalog)
	testx.Expect(t, ok, testx.BeTrue())
	_, ok = any(catalog.Category(0)).(xenumx.Catalog)
	testx.Expect(t, ok, testx.BeTrue())
	_, ok = any(catalog.SKU(0)).(xenumx.Catalog)
	testx.Expect(t, ok, testx.BeTrue())
	_, ok = any(catalog.Store(0)).(xenumx.Catalog)
	testx.Expect(t, ok, testx.BeTrue())

	// Direct Catalog() checks (self-reference, cross-type, cross-file, default nil).
	testx.Expect(t, catalog.DEPARTMENT_UNKNOWN.Catalog(), testx.BeNil[any]())
	testx.Expect(t, catalog.DEPARTMENT__APPAREL.Catalog(), testx.Equal[any](catalog.CHANNEL__ONLINE))
	testx.Expect(t, catalog.CATEGORY__MEN_TOP.Catalog(), testx.Equal[any](catalog.CATEGORY__MEN))
	testx.Expect(t, catalog.SKU__TSHIRT.Catalog(), testx.Equal[any](catalog.CATEGORY__MEN_TOP))
	testx.Expect(t, catalog.SKU__DRESS.Catalog(), testx.Equal[any](catalog.CATEGORY__WOMEN))
	testx.Expect(t, catalog.SKU__SMART_PHONE.Catalog(), testx.Equal[any](catalog.CATEGORY__PHONE))
	testx.Expect(t, catalog.STORE__FLAGSHIP.Catalog(), testx.Equal[any](catalog.CHANNEL__OFFLINE))
	testx.Expect(t, catalog.STORE__OUTLET.Catalog(), testx.BeNil[any]())
	testx.Expect(t, catalog.STORE_UNKNOWN.Catalog(), testx.BeNil[any]())

	// Integration with x/enumx utilities.
	testx.Expect(t, xenumx.Path(catalog.SKU__TSHIRT), testx.Equal([]any{
		catalog.SKU__TSHIRT,
		catalog.CATEGORY__MEN_TOP,
		catalog.CATEGORY__MEN,
		catalog.CATEGORY__CLOTHING,
		catalog.DEPARTMENT__APPAREL,
		catalog.CHANNEL__ONLINE,
	}))

	ch, ok := xenumx.Ancestor[catalog.Channel](catalog.SKU__TSHIRT)
	testx.Expect(t, ok, testx.BeTrue())
	testx.Expect(t, ch, testx.Equal(catalog.CHANNEL__ONLINE))

	dept, ok := xenumx.Ancestor[catalog.Department](catalog.SKU__TSHIRT)
	testx.Expect(t, ok, testx.BeTrue())
	testx.Expect(t, dept, testx.Equal(catalog.DEPARTMENT__APPAREL))

	parentCat, ok := xenumx.Ancestor[catalog.Category](catalog.CATEGORY__MEN_TOP)
	testx.Expect(t, ok, testx.BeTrue())
	testx.Expect(t, parentCat, testx.Equal(catalog.CATEGORY__MEN))

	testx.Expect(t, xenumx.IsDescendantOf(catalog.SKU__DRESS, catalog.CHANNEL__ONLINE), testx.BeTrue())

	tree, err := xenumx.BuildTree(
		catalog.SKU(0),
		catalog.Category(0),
		catalog.Department(0),
		catalog.Channel(0),
	)
	testx.Expect(t, err, testx.Succeed())

	roots := tree.Roots()
	testx.Expect(t, len(roots), testx.Equal(2))
	testx.Expect(t, roots[0].Value, testx.Equal[any](catalog.CHANNEL__ONLINE))
	testx.Expect(t, roots[1].Value, testx.Equal[any](catalog.CHANNEL__OFFLINE))

	testx.Expect(t, tree.Leaves(catalog.CHANNEL__ONLINE), testx.Equal([]any{
		catalog.SKU__TSHIRT,
		catalog.SKU__JACKET,
		catalog.SKU__DRESS,
	}))
	testx.Expect(t, tree.Leaves(catalog.CHANNEL__OFFLINE), testx.Equal([]any{
		catalog.SKU__SMART_PHONE,
	}))
}

func TestCatalogValidationErrors(t *testing.T) {
	run := func(t *testing.T, files map[string]string, wantErr string) {
		t.Helper()
		dir := t.TempDir()
		err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/cattest\n\ngo 1.27\n"), 0o644)
		testx.Expect(t, err, testx.Succeed())

		for rel, content := range files {
			full := filepath.Join(dir, rel)
			testx.Expect(t, os.MkdirAll(filepath.Dir(full), 0o755), testx.Succeed())
			testx.Expect(t, os.WriteFile(full, []byte(content), 0o644), testx.Succeed())
		}

		ctx := genx.NewContext(&genx.Args{
			Workdir:    dir,
			Entrypoint: []string{"."},
		})
		defer func() {
			r := recover()
			if r == nil {
				t.Fatalf("expected panic containing %q, got none", wantErr)
			}
			if !strings.Contains(fmt.Sprint(r), wantErr) {
				t.Fatalf("expected panic containing %q, got: %v", wantErr, r)
			}
		}()
		_ = ctx.Execute(context.Background(), genx.Get()...)
	}

	t.Run("MultipleCatAnnotations", func(t *testing.T) {
		run(t, map[string]string{
			"enum.go": `package cattest

// +genx:enum
type Item int

const (
	ITEM_UNKNOWN Item = iota
	// @enum cat=ITEM__B
	// @enum cat=ITEM__B
	ITEM__A
	ITEM__B
)
`,
		}, "multiple @enum cat")
	})

	t.Run("EmptyCatTarget", func(t *testing.T) {
		run(t, map[string]string{
			"enum.go": `package cattest

// +genx:enum
type Item int

const (
	ITEM_UNKNOWN Item = iota
	// @enum cat=
	ITEM__A
)
`,
		}, "empty @enum cat target")
	})

	t.Run("UnknownConstantAnnotated", func(t *testing.T) {
		run(t, map[string]string{
			"enum.go": `package cattest

// +genx:enum
type Item int

const (
	// @enum cat=ITEM__A
	ITEM_UNKNOWN Item = iota
	ITEM__A
)
`,
		}, "unknown/zero constant")
	})

	t.Run("ZeroValueExpressionAnnotated", func(t *testing.T) {
		run(t, map[string]string{
			"enum.go": `package cattest

// +genx:enum
type Item int

const (
	ITEM_UNKNOWN Item = iota
	// @enum cat=ITEM__A
	ITEM__ZERO Item = 1 - 1
	ITEM__A    Item = 1
)
`,
		}, "value is zero")
	})

	t.Run("ParentNotFound", func(t *testing.T) {
		run(t, map[string]string{
			"enum.go": `package cattest

// +genx:enum
type Item int

const (
	ITEM_UNKNOWN Item = iota
	// @enum cat=ITEM__MISSING
	ITEM__A
)
`,
		}, "not found")
	})

	t.Run("ParentNotIntegerConstant", func(t *testing.T) {
		run(t, map[string]string{
			"enum.go": `package cattest

const NonInt = "abc"

// +genx:enum
type Item int

const (
	ITEM_UNKNOWN Item = iota
	// @enum cat=NonInt
	ITEM__A
)
`,
		}, "must be an integer constant")
	})

	t.Run("ParentZeroValue", func(t *testing.T) {
		run(t, map[string]string{
			"enum.go": `package cattest

// +genx:enum
type Item int

const (
	ITEM_UNKNOWN Item = iota
	// @enum cat=ITEM_UNKNOWN
	ITEM__A
)
`,
		}, "cannot have zero value")
	})

	t.Run("CrossPackageTargetRejected", func(t *testing.T) {
		run(t, map[string]string{
			"other/other.go": `package other

type Region int

const REGION__NORTH Region = 1
`,
			"enum.go": `package cattest

import "example.com/cattest/other"

var _ = other.REGION__NORTH

// +genx:enum
type Store int

const (
	STORE_UNKNOWN Store = iota
	// @enum cat=other.REGION__NORTH
	STORE__A
)
`,
		}, "same package")
	})

	t.Run("SelfCycle", func(t *testing.T) {
		run(t, map[string]string{
			"enum.go": `package cattest

// +genx:enum
type Category int

const (
	CATEGORY_UNKNOWN Category = iota
	// @enum cat=CATEGORY__A
	CATEGORY__A
)
`,
		}, "catalog cycle detected")
	})

	t.Run("MultiHopSameEnumCycle", func(t *testing.T) {
		run(t, map[string]string{
			"enum.go": `package cattest

// +genx:enum
type Category int

const (
	CATEGORY_UNKNOWN Category = iota
	// @enum cat=CATEGORY__B
	CATEGORY__A
	// @enum cat=CATEGORY__C
	CATEGORY__B
	// @enum cat=CATEGORY__A
	CATEGORY__C
)
`,
		}, "catalog cycle detected")
	})

	t.Run("CrossEnumCycle", func(t *testing.T) {
		run(t, map[string]string{
			"enum.go": `package cattest

// +genx:enum
type Alpha int

const (
	ALPHA_UNKNOWN Alpha = iota
	// @enum cat=BETA__B
	ALPHA__A
)

// +genx:enum
type Beta int

const (
	BETA_UNKNOWN Beta = iota
	// @enum cat=ALPHA__A
	BETA__B
)
`,
		}, "catalog cycle detected")
	})
}
