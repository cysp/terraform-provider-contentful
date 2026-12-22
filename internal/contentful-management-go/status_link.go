package contentfulmanagement

func NewStatusLink(id string) StatusLink {
	return StatusLink{
		Sys: StatusLinkSys{
			Type:     StatusLinkSysTypeLink,
			LinkType: StatusLinkSysLinkTypeStatus,
			ID:       id,
		},
	}
}
