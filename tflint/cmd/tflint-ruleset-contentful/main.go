package main

import (
	"github.com/cysp/terraform-provider-contentful/tflint/rules"
	"github.com/terraform-linters/tflint-plugin-sdk/plugin"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

func main() {
	plugin.Serve(&plugin.ServeOpts{
		RuleSet: &tflint.BuiltinRuleSet{
			Name: "contentful", Version: "0.1.0", Constraint: ">= 0.66.0",
			Rules: rules.ContentTypeFieldValidation(),
		},
	})
}
