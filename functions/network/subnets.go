package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/errors"
	"github.com/crossplane/function-sdk-go/resource"

	ec2v1beta1 "dev.upbound.io/models/io/upbound/m/aws/ec2/v1beta1"
)

// subnets are the subnets the XR lists, each associated with the route table.
type subnets struct{}

func (subnets) Validate(in *input) error {
	var invalid []error
	first := map[resource.Name]int{}
	for i, s := range in.subnets {
		if j, ok := first[s.key()]; ok {
			invalid = append(invalid, errors.Errorf("spec.parameters.subnets[%d] has the zone, CIDR block and type of subnets[%d]", i, j))
			continue
		}
		first[s.key()] = i
	}
	return errors.Join(invalid...)
}

func (subnets) Build(in *input) (built, error) {
	models := map[resource.Name]any{}
	for _, s := range in.subnets {
		models[s.key()] = ec2Subnet(in, s)
		models[s.associationKey()] = routeTableAssociation(in, s)
	}
	resources, err := toComposedResources(models)
	return built{resources: resources}, err
}

// subnetLabels are the labels by which an association selects its subnet.
func subnetLabels(s subnet) map[string]string {
	labels := map[string]string{accessLabel: s.access()}
	if s.availabilityZone != nil {
		labels[zoneLabel] = *s.availabilityZone
	}
	return labels
}

func ec2Subnet(in *input, s subnet) *ec2v1beta1.Subnet {
	metadata := in.metadata(s.key())
	for k, v := range subnetLabels(s) {
		(*metadata.Labels)[k] = v
	}
	tags := in.identityTags(s.key())
	if s.isPrivate() {
		tags["kubernetes.io/role/internal-elb"] = "1"
	} else {
		tags["kubernetes.io/role/elb"] = "1"
		tags[networkIDLabel] = in.id
	}
	var mapPublicIP *bool
	if s.isPublic() {
		mapPublicIP = ptr.To(true)
	}
	return &ec2v1beta1.Subnet{
		APIVersion: ptr.To(ec2v1beta1.SubnetAPIVersionec2AwsMUpboundIoV1Beta1),
		Kind:       ptr.To(ec2v1beta1.SubnetKindSubnet),
		Metadata:   metadata,
		Spec: &ec2v1beta1.SubnetSpec{
			ManagementPolicies: policies[ec2v1beta1.SubnetSpecManagementPoliciesItem](in.parameters),
			ProviderConfigRef:  providerConfigRef[ec2v1beta1.SubnetSpecProviderConfigRef](in.parameters),
			ForProvider: &ec2v1beta1.SubnetSpecForProvider{
				Region:              ptr.To(in.region),
				Tags:                &tags,
				AvailabilityZone:    s.availabilityZone,
				CidrBlock:           s.cidrBlock,
				MapPublicIPOnLaunch: mapPublicIP,
				VpcIDSelector:       &ec2v1beta1.SubnetSpecForProviderVpcIDSelector{MatchControllerRef: ptr.To(true)},
			},
		},
	}
}

func routeTableAssociation(in *input, s subnet) *ec2v1beta1.RouteTableAssociation {
	return &ec2v1beta1.RouteTableAssociation{
		APIVersion: ptr.To(ec2v1beta1.RouteTableAssociationAPIVersionec2AwsMUpboundIoV1Beta1),
		Kind:       ptr.To(ec2v1beta1.RouteTableAssociationKindRouteTableAssociation),
		Metadata:   in.metadata(s.associationKey()),
		Spec: &ec2v1beta1.RouteTableAssociationSpec{
			ManagementPolicies: policies[ec2v1beta1.RouteTableAssociationSpecManagementPoliciesItem](in.parameters),
			ProviderConfigRef:  providerConfigRef[ec2v1beta1.RouteTableAssociationSpecProviderConfigRef](in.parameters),
			ForProvider: &ec2v1beta1.RouteTableAssociationSpecForProvider{
				Region:               ptr.To(in.region),
				RouteTableIDSelector: &ec2v1beta1.RouteTableAssociationSpecForProviderRouteTableIDSelector{MatchControllerRef: ptr.To(true)},
				SubnetIDSelector: &ec2v1beta1.RouteTableAssociationSpecForProviderSubnetIDSelector{
					MatchControllerRef: ptr.To(true),
					MatchLabels:        ptr.To(subnetLabels(s)),
				},
			},
		},
	}
}
