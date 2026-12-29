package internal

import (
	"maps"
	"math/big"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
	. "github.com/onsi/gomega"
)

// TestPlanCoordinates plans a geni_profile through the provider server: which
// coordinates a location keeps when the configuration leaves them out.
func TestPlanCoordinates(t *testing.T) {
	village := map[string]tftypes.Value{"city": tfString("Lower Village"), "county": tfString("First County")}
	point := map[string]tftypes.Value{"latitude": tfNumber(55.25), "longitude": tfNumber(41.5)}

	for _, attribute := range []string{"birth", "current_residence"} {
		t.Run(attribute+": the point stays when only something else changes", func(t *testing.T) {
			RegisterTestingT(t)

			planned := planLocation(t, attribute, with(village, point), village)

			Expect(planned["latitude"].Equal(tfNumber(55.25))).To(BeTrue())
			Expect(planned["longitude"].Equal(tfNumber(41.5))).To(BeTrue())
		})

		t.Run(attribute+": the point is dropped when the city changes", func(t *testing.T) {
			RegisterTestingT(t)

			planned := planLocation(t, attribute, with(village, point),
				with(village, map[string]tftypes.Value{"city": tfString("Upper Village")}))

			Expect(planned["latitude"].IsKnown()).To(BeFalse())
			Expect(planned["longitude"].IsKnown()).To(BeFalse())
		})

		t.Run(attribute+": the point is dropped when the same city moves to another county", func(t *testing.T) {
			RegisterTestingT(t)

			planned := planLocation(t, attribute, with(village, point),
				with(village, map[string]tftypes.Value{"county": tfString("Second County")}))

			Expect(planned["latitude"].IsKnown()).To(BeFalse())
			Expect(planned["longitude"].IsKnown()).To(BeFalse())
		})

		t.Run(attribute+": the point is dropped when the city gives way to a place name", func(t *testing.T) {
			RegisterTestingT(t)

			planned := planLocation(t, attribute, with(village, point),
				map[string]tftypes.Value{"place_name": tfString("Lower Village")})

			Expect(planned["latitude"].IsKnown()).To(BeFalse())
			Expect(planned["longitude"].IsKnown()).To(BeFalse())
		})

		t.Run(attribute+": the point is dropped when the new city is not known yet", func(t *testing.T) {
			RegisterTestingT(t)

			planned := planLocation(t, attribute, with(village, point), with(village,
				map[string]tftypes.Value{"city": tftypes.NewValue(tftypes.String, tftypes.UnknownValue)}))

			Expect(planned["latitude"].IsKnown()).To(BeFalse())
			Expect(planned["longitude"].IsKnown()).To(BeFalse())
		})

		t.Run(attribute+": a configured point is planned with the new address", func(t *testing.T) {
			RegisterTestingT(t)

			planned := planLocation(t, attribute, with(village, point), map[string]tftypes.Value{
				"city": tfString("Upper Village"), "latitude": tfNumber(56.5), "longitude": tfNumber(42.5)})

			Expect(planned["latitude"].Equal(tfNumber(56.5))).To(BeTrue())
			Expect(planned["longitude"].Equal(tfNumber(42.5))).To(BeTrue())
		})

		t.Run(attribute+": a location without a point stays without one", func(t *testing.T) {
			RegisterTestingT(t)

			planned := planLocation(t, attribute,
				with(village, map[string]tftypes.Value{"latitude": tfNumber(0), "longitude": tfNumber(0)}),
				with(village, map[string]tftypes.Value{"city": tfString("Upper Village")}))

			Expect(planned["latitude"].Equal(tfNumber(0))).To(BeTrue())
			Expect(planned["longitude"].Equal(tfNumber(0))).To(BeTrue())
		})
	}
}

// planLocation plans an update of a profile whose location goes from prior to
// configured, along with an unrelated change (so that there is an update to
// plan at all), and returns the attributes of the planned location.
func planLocation(t *testing.T, attribute string, prior, configured map[string]tftypes.Value) map[string]tftypes.Value {
	t.Helper()

	server, err := providerserver.NewProtocol6WithError(newProvider(t))()
	Expect(err).ToNot(HaveOccurred())

	schemas, err := server.GetProviderSchema(t.Context(), &tfprotov6.GetProviderSchemaRequest{})
	Expect(err).ToNot(HaveOccurred())
	profileType, ok := schemas.ResourceSchemas["geni_profile"].ValueType().(tftypes.Object)
	Expect(ok).To(BeTrue())

	profile := func(occupation string, location map[string]tftypes.Value, computed any) tftypes.Value {
		return object(profileType, map[string]tftypes.Value{
			"id":         tftypes.NewValue(tftypes.String, computed),
			"occupation": tfString(occupation),
			attribute:    locationValue(profileType.AttributeTypes[attribute], location),
		})
	}
	dynamic := func(value tftypes.Value) *tfprotov6.DynamicValue {
		result, err := tfprotov6.NewDynamicValue(profileType, value)
		Expect(err).ToNot(HaveOccurred())
		return &result
	}

	// Terraform proposes the configuration with the prior value of every
	// computed attribute it leaves out.
	proposed := configured
	for _, name := range []string{"latitude", "longitude"} {
		if _, ok := configured[name]; !ok {
			proposed = with(proposed, map[string]tftypes.Value{name: prior[name]})
		}
	}

	response, err := server.PlanResourceChange(t.Context(), &tfprotov6.PlanResourceChangeRequest{
		TypeName:         "geni_profile",
		PriorState:       dynamic(profile("smith", prior, "profile-1")),
		Config:           dynamic(profile("miller", configured, nil)),
		ProposedNewState: dynamic(profile("miller", proposed, "profile-1")),
	})
	Expect(err).ToNot(HaveOccurred())
	Expect(response.Diagnostics).To(BeEmpty())

	planned, err := response.PlannedState.Unmarshal(profileType)
	Expect(err).ToNot(HaveOccurred())
	attributes := attributesOf(attributesOf(planned)[attribute])
	if location, ok := attributes["location"]; ok {
		attributes = attributesOf(location)
	}
	return attributes
}

// locationValue is a location, or an event at that location, by the type asked for.
func locationValue(of tftypes.Type, location map[string]tftypes.Value) tftypes.Value {
	objectType, ok := of.(tftypes.Object)
	Expect(ok).To(BeTrue())
	inner, isEvent := objectType.AttributeTypes["location"].(tftypes.Object)
	if !isEvent {
		return object(objectType, location)
	}
	return object(objectType, map[string]tftypes.Value{"location": object(inner, location)})
}

// object is a value of the type with every attribute not given null.
func object(of tftypes.Object, given map[string]tftypes.Value) tftypes.Value {
	values := make(map[string]tftypes.Value, len(of.AttributeTypes))
	for name, attributeType := range of.AttributeTypes {
		values[name] = tftypes.NewValue(attributeType, nil)
	}
	return tftypes.NewValue(of, with(values, given))
}

func attributesOf(value tftypes.Value) map[string]tftypes.Value {
	var attributes map[string]tftypes.Value
	Expect(value.As(&attributes)).To(Succeed())
	return attributes
}

func with(base, more map[string]tftypes.Value) map[string]tftypes.Value {
	merged := maps.Clone(base)
	maps.Copy(merged, more)
	return merged
}

func tfString(value string) tftypes.Value {
	return tftypes.NewValue(tftypes.String, value)
}

func tfNumber(value float64) tftypes.Value {
	return tftypes.NewValue(tftypes.Number, big.NewFloat(value))
}
