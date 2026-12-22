package contentfulmanagement

func NewEnvironmentLink(id string) EnvironmentLink {
	return EnvironmentLink{
		Sys: EnvironmentLinkSys{
			Type:     EnvironmentLinkSysTypeLink,
			LinkType: EnvironmentLinkSysLinkTypeEnvironment,
			ID:       id,
		},
	}
}
