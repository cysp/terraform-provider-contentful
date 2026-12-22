package contentfulmanagement

func NewFunctionLink(id string) FunctionLink {
	return FunctionLink{
		Sys: FunctionLinkSys{
			Type:     FunctionLinkSysTypeLink,
			LinkType: FunctionLinkSysLinkTypeFunction,
			ID:       id,
		},
	}
}
