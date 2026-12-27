package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	ec2v1beta1 "dev.upbound.io/models/io/upbound/m/aws/ec2/v1beta1"
)

// routing is the route table of every subnet and its route to the internet.
//
// There is no MainRouteTableAssociation: it added no routing, since every subnet
// is associated explicitly, and on re-apply it left the route table as the VPC's
// main one, which AWS refuses to disassociate. That leaked the route table and
// the VPC.
type routing struct{ noValidate }

func (routing) Build(in *input) (built, error) {
	resources, err := toComposedResources(map[resource.Name]any{
		keyRouteTable: routeTable(in),
		keyRoute:      internetRoute(in),
	})
	return built{resources: resources}, err
}

func routeTable(in *input) *ec2v1beta1.RouteTable {
	return &ec2v1beta1.RouteTable{
		APIVersion: ptr.To(ec2v1beta1.RouteTableAPIVersionec2AwsMUpboundIoV1Beta1),
		Kind:       ptr.To(ec2v1beta1.RouteTableKindRouteTable),
		Metadata:   in.metadata(keyRouteTable),
		Spec: &ec2v1beta1.RouteTableSpec{
			ManagementPolicies: policies[ec2v1beta1.RouteTableSpecManagementPoliciesItem](in.parameters),
			ProviderConfigRef:  providerConfigRef[ec2v1beta1.RouteTableSpecProviderConfigRef](in.parameters),
			ForProvider: &ec2v1beta1.RouteTableSpecForProvider{
				Region:        ptr.To(in.region),
				Tags:          ptr.To(in.identityTags(keyRouteTable)),
				VpcIDSelector: &ec2v1beta1.RouteTableSpecForProviderVpcIDSelector{MatchControllerRef: ptr.To(true)},
			},
		},
	}
}

func internetRoute(in *input) *ec2v1beta1.Route {
	return &ec2v1beta1.Route{
		APIVersion: ptr.To(ec2v1beta1.RouteAPIVersionec2AwsMUpboundIoV1Beta1),
		Kind:       ptr.To(ec2v1beta1.RouteKindRoute),
		Metadata:   in.metadata(keyRoute),
		Spec: &ec2v1beta1.RouteSpec{
			ManagementPolicies: policies[ec2v1beta1.RouteSpecManagementPoliciesItem](in.parameters),
			ProviderConfigRef:  providerConfigRef[ec2v1beta1.RouteSpecProviderConfigRef](in.parameters),
			ForProvider: &ec2v1beta1.RouteSpecForProvider{
				Region:               ptr.To(in.region),
				DestinationCidrBlock: ptr.To("0.0.0.0/0"),
				GatewayIDSelector:    &ec2v1beta1.RouteSpecForProviderGatewayIDSelector{MatchControllerRef: ptr.To(true)},
				RouteTableIDSelector: &ec2v1beta1.RouteSpecForProviderRouteTableIDSelector{MatchControllerRef: ptr.To(true)},
			},
		},
	}
}
