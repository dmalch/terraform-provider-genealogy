package event

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// addressAttributes are the attributes of a location that say where it is in
// words; latitude and longitude say it as a point.
var addressAttributes = []string{
	"city",
	"country",
	"county",
	"place_name",
	"state",
	"street_address1",
	"street_address2",
	"street_address3",
}

// useStateForSameAddress keeps a coordinate the configuration leaves out as
// long as the address beside it stays the same. Once the address changes, the
// point Geni holds belongs to the place left behind, so the coordinate is
// planned as unknown: the update then sends 0, as a create does, instead of
// repeating the old point.
func useStateForSameAddress() planmodifier.Float64 {
	return useStateForSameAddressModifier{}
}

type useStateForSameAddressModifier struct{}

// Description returns a human-readable description of the plan modifier.
func (m useStateForSameAddressModifier) Description(_ context.Context) string {
	return "Once set, the value of this attribute in state will not change until the address of the location does."
}

// MarkdownDescription returns a markdown description of the plan modifier.
func (m useStateForSameAddressModifier) MarkdownDescription(ctx context.Context) string {
	return m.Description(ctx)
}

// PlanModifyFloat64 implements the plan modification logic.
func (m useStateForSameAddressModifier) PlanModifyFloat64(ctx context.Context, req planmodifier.Float64Request, resp *planmodifier.Float64Response) {
	// The first three conditions are those of float64planmodifier.UseStateForUnknown:
	// a resource being created, a configured coordinate, an unknown configuration.
	if req.State.Raw.IsNull() || !req.PlanValue.IsUnknown() || req.ConfigValue.IsUnknown() {
		return
	}

	// Without a point in state there is nothing to outlive its address. Geni
	// reports a location without one as 0.
	if req.StateValue.IsNull() || req.StateValue.ValueFloat64() == 0 {
		resp.PlanValue = req.StateValue
		return
	}

	var state, plan types.Object
	resp.Diagnostics.Append(req.State.GetAttribute(ctx, req.Path.ParentPath(), &state)...)
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, req.Path.ParentPath(), &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if sameAddress(state, plan) {
		resp.PlanValue = req.StateValue
	}
}

// sameAddress tells whether two locations have the same address. An empty
// string is the same as no value; an address not known yet is not the same.
func sameAddress(state, plan types.Object) bool {
	for _, name := range addressAttributes {
		stateValue, _ := state.Attributes()[name].(types.String)
		planValue, _ := plan.Attributes()[name].(types.String)
		if planValue.IsUnknown() || stateValue.ValueString() != planValue.ValueString() {
			return false
		}
	}
	return true
}
