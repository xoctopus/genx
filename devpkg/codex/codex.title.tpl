@def CodeType
@def CodeTitleCases
-- CodeTitle
// CodeTitle returns the title of the code, which can be presented to users
func (e #CodeType#) CodeTitle() string {
	switch e {
	default:
		return ""
	#CodeTitleCases#
	}
}
