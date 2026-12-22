package contentfulmanagement

func NewTaxonomyConceptLink(id string) TaxonomyConceptLink {
	return TaxonomyConceptLink{
		Sys: TaxonomyConceptLinkSys{
			Type:     TaxonomyConceptLinkSysTypeLink,
			LinkType: TaxonomyConceptLinkSysLinkTypeTaxonomyConcept,
			ID:       id,
		},
	}
}
