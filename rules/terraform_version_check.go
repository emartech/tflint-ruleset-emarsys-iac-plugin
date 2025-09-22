package rules

import (
	"fmt"

	"github.com/terraform-linters/tflint-plugin-sdk/hclext"
	"github.com/terraform-linters/tflint-plugin-sdk/tflint"
	"github.com/zclconf/go-cty/cty"
)

// TerraformVersionCheckRule checks the version of every module block.
// It warns when the version is inside the allowed range and errors when it is outside.
type TerraformVersionCheckRule struct {
	tflint.DefaultRule
}

// TerraformVersionCheckRule returns a new rule
func NewTerraformVersionCheckRule() *TerraformVersionCheckRule {
	return &TerraformVersionCheckRule{}
}

// Name returns the rule name.
func (r *TerraformVersionCheckRule) Name() string {
	return "terraform_version_check"
}

// Enabled indicates that the rule is always enabled.
func (r *TerraformVersionCheckRule) Enabled() bool {
	return true
}

// Severity is set to Error so that the rule can report both warnings and errors.
func (r *TerraformVersionCheckRule) Severity() tflint.Severity {
	return tflint.ERROR
}

// Run executes the rule against the given Terraform module.
func (r *TerraformVersionCheckRule) Check(runner tflint.Runner) error {

	resources, err := runner.GetResourceContent("github_repository", &hclext.BodySchema{
		Attributes: []hclext.AttributeSchema{
			{Name: "visibility"},
		},
	}, nil)
	if err != nil {
		return err
	}

	// runner.EmitIssue(
	// 	r,
	// 	fmt.Sprintf("Running terraform_version_check on %d blocks", len(resources.Blocks)),
	// 	resources.Blocks[0].DefRange, // just to have a range
	// )

	// Iterate over all blocks in the module.
	for _, block := range resources.Blocks {
		// Get the module name (first label).
		moduleName := "<unknown>"
		if len(block.Labels) > 0 {
			moduleName = block.Labels[1]
		}

		// Retrieve the `visibility` attribute.
		attr := block.Body.Attributes["visibility"]
		if attr == nil {
			// No visibility attribute; throw error.
			return runner.EmitIssue(
				r,
				fmt.Sprintf("Module %q does not specify a visibility and must provide internal/private", moduleName),
				block.DefRange,
			)
		}
		val, _ := attr.Expr.Value(nil)
		if val.Type() != cty.String {
			// Unable to evaluate the expression; skip with a warning.
			return runner.EmitIssue(
				r,
				fmt.Sprintf("Module %q has an invalid visibility attribute", moduleName),
				attr.Expr.Range(),
			)
		}
		if val.AsString() == "public" {
			// Unable to evaluate the expression; skip with a warning.
			return runner.EmitIssue(
				r,
				fmt.Sprintf("Module %q must be internal or private", moduleName),
				attr.Expr.Range(),
			)
		}
	}

	return nil
}
