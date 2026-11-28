package testdata

// DomainCode internal error code has domain name
// +genx:code
// @code domain=DOMAIN_NAME
type DomainCode int8

const (
	DOMAIN_CODE_UNDEFINED DomainCode = iota
	// DOMAIN_CODE__PARSE parse failed
	// @code title
	DOMAIN_CODE__PARSE
	DOMAIN_CODE__HANDLE // handle failed
	// DOMAIN_CODE__PARAMETER invalid parameter
	// @code title=please check the input parameters
	DOMAIN_CODE__PARAMETER
	// DOMAIN_CODE__INTERNAL
	// @code title
	DOMAIN_CODE__INTERNAL
)
