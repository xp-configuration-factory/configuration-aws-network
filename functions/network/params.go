package main

import (
	"slices"
	"strings"

	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/errors"
	"github.com/crossplane/function-sdk-go/resource"

	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

// The defaults of the XRD.
const (
	defaultProviderConfigName = "default"
	defaultVPCCIDRBlock       = "192.168.0.0/16"
)

var defaultSubnets = []subnet{
	{ptr.To("us-west-2a"), ptr.To("192.168.0.0/18"), ptr.To(typePublic)},
	{ptr.To("us-west-2b"), ptr.To("192.168.64.0/18"), ptr.To(typePublic)},
	{ptr.To("us-west-2a"), ptr.To("192.168.128.0/18"), ptr.To(typePrivate)},
	{ptr.To("us-west-2b"), ptr.To("192.168.192.0/18"), ptr.To(typePrivate)},
}

// The types of a subnet.
const (
	typePublic  = "public"
	typePrivate = "private"
)

// parameters are the XR's spec.parameters, validated and defaulted.
type parameters struct {
	id                 string
	region             string
	vpcCIDRBlock       string
	subnets            []subnet
	providerConfigName string // empty: the provider's default
	managementPolicies []string
	externalNames      map[string]string
}

// subnet is an entry of spec.parameters.subnets. A field is nil when it is
// neither set nor has a default.
type subnet struct {
	availabilityZone *string
	cidrBlock        *string
	subnetType       *string
}

func (s subnet) isPublic() bool  { return ptr.Deref(s.subnetType, "") == typePublic }
func (s subnet) isPrivate() bool { return ptr.Deref(s.subnetType, "") == typePrivate }

// access is the value of the subnet's access label: everything that isn't
// private is public, a subnet without a type as well.
func (s subnet) access() string {
	if s.isPrivate() {
		return typePrivate
	}
	return typePublic
}

func parseParameters(xr *platformawsv1alpha1.Network) (*parameters, error) {
	var in platformawsv1alpha1.NetworkSpecParameters
	if xr.Spec != nil && xr.Spec.Parameters != nil {
		in = *xr.Spec.Parameters
	}
	var missing []string
	if in.ID == nil {
		missing = append(missing, "spec.parameters.id")
	}
	if in.Region == nil {
		missing = append(missing, "spec.parameters.region")
	}
	if len(missing) > 0 {
		return nil, errors.Errorf("required but not set: %s", strings.Join(missing, ", "))
	}

	p := &parameters{
		id:                 *in.ID,
		region:             *in.Region,
		vpcCIDRBlock:       ptr.Deref(in.VpcCidrBlock, defaultVPCCIDRBlock),
		subnets:            defaultSubnets,
		providerConfigName: ptr.Deref(in.ProviderConfigName, defaultProviderConfigName),
		externalNames:      ptr.Deref(in.ExternalNames, nil),
	}
	if in.Subnets != nil {
		p.subnets = parseSubnets(*in.Subnets)
	}
	for _, m := range ptr.Deref(in.ManagementPolicies, nil) {
		p.managementPolicies = append(p.managementPolicies, string(m))
	}
	if len(p.managementPolicies) == 0 {
		p.managementPolicies = []string{"*"}
	}
	return p, p.validateExternalNames()
}

// parseSubnets takes a field that an entry omits from the default subnet at the
// same position. All three are part of the subnet's name, so another value would
// delete and create it.
func parseSubnets(entries []platformawsv1alpha1.NetworkSpecParametersSubnetsItem) []subnet {
	subnets := make([]subnet, len(entries))
	for i, e := range entries {
		var s subnet
		if i < len(defaultSubnets) {
			s = defaultSubnets[i]
		}
		if e.AvailabilityZone != nil {
			s.availabilityZone = e.AvailabilityZone
		}
		if e.CidrBlock != nil {
			s.cidrBlock = e.CidrBlock
		}
		if e.Type != nil {
			s.subnetType = ptr.To(string(*e.Type))
		}
		subnets[i] = s
	}
	return subnets
}

// validateExternalNames rejects a key that names no composed resource. Ignoring
// it would leave that resource unadopted and create a duplicate in AWS, the
// exact failure adoption prevents. The XRD can't enumerate the keys, since the
// names of the subnets and their associations depend on spec.parameters.subnets.
func (p *parameters) validateExternalNames() error {
	valid := externalNameKeys(p)
	var unknown []string
	for k := range p.externalNames {
		if !slices.Contains(valid, resource.Name(k)) {
			unknown = append(unknown, k)
		}
	}
	if len(unknown) == 0 {
		return nil
	}
	slices.Sort(unknown)
	return errors.Errorf("spec.parameters.externalNames has unknown key(s) %v; valid keys for this Network are %v", unknown, valid)
}
