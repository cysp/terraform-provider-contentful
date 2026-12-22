package contentfulmanagement

func NewTeamLink(id string) TeamLink {
	return TeamLink{
		Sys: TeamLinkSys{
			Type:     TeamLinkSysTypeLink,
			LinkType: TeamLinkSysLinkTypeTeam,
			ID:       id,
		},
	}
}
