@def CodeType
@def CodeKeyCases
-- CodeKey
// CodeKey returns the unique key of the code
func (e #CodeType#) CodeKey() string {
	switch e {
	default:
		return ""
	#CodeKeyCases#
	}
}
