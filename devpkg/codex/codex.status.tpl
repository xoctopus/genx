@def CodeType
@def CodeStatusCases
-- CodeStatus
// CodeStatus returns the status code associated with the code
func (e #CodeType#) CodeStatus() int {
	switch e {
	default:
		return 0
	#CodeStatusCases#
	}
}
