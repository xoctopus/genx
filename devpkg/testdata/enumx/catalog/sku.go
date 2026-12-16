package catalog

// SKU 商品SKU
// +genx:enum
type SKU int

const (
	SKU_UNKNOWN SKU = 0
)

const (
	_ SKU = SKU(CATEGORY__MEN_TOP)*1000 + iota
	// SKU__TSHIRT T恤
	// @enum cat=CATEGORY__MEN_TOP
	SKU__TSHIRT
	// SKU__JACKET 夹克
	// @enum cat=CATEGORY__MEN_TOP
	SKU__JACKET
)
