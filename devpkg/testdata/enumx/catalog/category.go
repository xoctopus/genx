package catalog

// Category 商品类目
// +genx:enum
type Category int

const (
	CATEGORY_UNKNOWN Category = iota
	// CATEGORY__CLOTHING 服饰
	// @enum cat=DEPARTMENT__APPAREL
	CATEGORY__CLOTHING
	// CATEGORY__MEN 男装
	// @enum cat=CATEGORY__CLOTHING
	CATEGORY__MEN
	// CATEGORY__MEN_TOP 男士上装
	// @enum cat=CATEGORY__MEN
	CATEGORY__MEN_TOP
	// CATEGORY__WOMEN 女装
	// @enum cat=CATEGORY__CLOTHING
	CATEGORY__WOMEN
	// CATEGORY__PHONE 手机
	// @enum cat=DEPARTMENT__ELECTRONICS
	CATEGORY__PHONE
)
