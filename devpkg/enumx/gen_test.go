package enumx_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/xoctopus/x/misc/must"
	"github.com/xoctopus/x/testx"

	testdata "github.com/xoctopus/genx/devpkg/testdata/enumx"
	"github.com/xoctopus/genx/pkg/genx"
)

func Example() {
	cwd := must.NoErrorV(os.Getwd())

	entry := filepath.Join(cwd, "..", "testdata", "enumx")

	ctx := genx.NewContext(&genx.Args{
		Entrypoint: []string{entry},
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
