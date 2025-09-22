package main

import (
	"github.com/emartech/tflint-ruleset-emarsys-iac-plugin/rules"
	"github.com/terraform-linters/tflint-plugin-sdk/plugin"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
)

func main() {
	plugin.Serve(&plugin.ServeOpts{
		RuleSet: &tflint.BuiltinRuleSet{
			Name:    "emarsys-iac-plugin",
			Version: "0.1.0",
			Rules: []tflint.Rule{
				rules.NewTerraformVersionCheckRule(),
			},
		},
	})
}
