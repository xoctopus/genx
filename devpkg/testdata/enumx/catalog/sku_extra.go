package catalog

const (
	_ SKU = SKU(CATEGORY__WOMEN)*1000 + iota
	// SKU__DRESS 连衣裙
	// @enum cat=CATEGORY__WOMEN
	SKU__DRESS
)

const (
	_ SKU = SKU(CATEGORY__PHONE)*1000 + iota
	// SKU__SMART_PHONE 智能手机
	// @enum cat=CATEGORY__PHONE
	SKU__SMART_PHONE
)
