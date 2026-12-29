package provider_test

import (
	"context"
	"errors"
	"fmt"

	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

var errUnexpectedTerraformPlan = errors.New("unexpected Terraform plan")

// Read Change.Before so numeric values retain the json.Number representation
// required by knownvalue checks. Plan.PriorState decodes them as float64.
type priorValue struct {
	address string
	path    tfjsonpath.Path
	want    knownvalue.Check
}

func expectPriorValue(address string, path tfjsonpath.Path, want knownvalue.Check) priorValue {
	return priorValue{address: address, path: path, want: want}
}

func (c priorValue) CheckPlan(_ context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	if req.Plan == nil {
		resp.Error = fmt.Errorf("%w: plan is nil", errUnexpectedTerraformPlan)

		return
	}

	for _, change := range req.Plan.ResourceChanges {
		if change.Address != c.address {
			continue
		}

		value, err := tfjsonpath.Traverse(change.Change.Before, c.path)
		if err == nil {
			err = c.want.CheckValue(value)
		}

		if err != nil {
			resp.Error = fmt.Errorf("prior value of %s.%s: %w", c.address, c.path.String(), err)
		}

		return
	}

	resp.Error = fmt.Errorf("%w: resource %s is absent", errUnexpectedTerraformPlan, c.address)
}

// testAccPriorState runs typed checks on the state Core read before the next
// apply. CLI import and RefreshState steps do not execute ConfigStateChecks.
type testAccPriorState struct {
	check statecheck.StateCheck
}

func (c testAccPriorState) CheckPlan(ctx context.Context, req plancheck.CheckPlanRequest, resp *plancheck.CheckPlanResponse) {
	if req.Plan == nil {
		resp.Error = fmt.Errorf("%w: plan is nil", errUnexpectedTerraformPlan)

		return
	}

	var result statecheck.CheckStateResponse
	c.check.CheckState(ctx, statecheck.CheckStateRequest{State: req.Plan.PriorState}, &result)
	resp.Error = result.Error
}
