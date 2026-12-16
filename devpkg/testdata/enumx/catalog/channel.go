package catalog

// Channel 销售渠道
// +genx:enum
type Channel int

const (
	CHANNEL_UNKNOWN Channel = iota
	// CHANNEL__ONLINE 线上
	CHANNEL__ONLINE
	// CHANNEL__OFFLINE 线下
	CHANNEL__OFFLINE
)

// Department 业务部门
// +genx:enum
type Department int

const (
	DEPARTMENT_UNKNOWN Department = iota
	// DEPARTMENT__APPAREL 服饰
	// @enum cat=CHANNEL__ONLINE
	DEPARTMENT__APPAREL
	// DEPARTMENT__ELECTRONICS 数码
	// @enum cat=CHANNEL__OFFLINE
	DEPARTMENT__ELECTRONICS
)

// Store 门店类型
// +genx:enum
type Store int

const (
	STORE_UNKNOWN Store = iota
	// STORE__FLAGSHIP 旗舰店
	// @enum cat=CHANNEL__OFFLINE
	STORE__FLAGSHIP
	// STORE__OUTLET 奥莱店
	STORE__OUTLET
)
