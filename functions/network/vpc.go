package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	ec2v1beta1 "dev.upbound.io/models/io/upbound/m/aws/ec2/v1beta1"
)

// vpc is the VPC and its internet gateway.
type vpc struct{ noValidate }

func (vpc) Build(in *input) (built, error) {
	resources, err := toComposedResources(map[resource.Name]any{
		keyVPC:             ec2VPC(in),
		keyInternetGateway: internetGateway(in),
	})
	return built{resources: resources}, err
}

func ec2VPC(in *input) *ec2v1beta1.VPC {
	tags := in.identityTags(keyVPC)
	tags["Name"] = in.name
	return &ec2v1beta1.VPC{
		APIVersion: ptr.To(ec2v1beta1.VPCApiVersionec2AwsMUpboundIoV1Beta1),
		Kind:       ptr.To(ec2v1beta1.VPCKindVPC),
		Metadata:   in.metadata(keyVPC),
		Spec: &ec2v1beta1.VPCSpec{
			ManagementPolicies: policies[ec2v1beta1.VPCSpecManagementPoliciesItem](in.parameters),
			ProviderConfigRef:  providerConfigRef[ec2v1beta1.VPCSpecProviderConfigRef](in.parameters),
			ForProvider: &ec2v1beta1.VPCSpecForProvider{
				Region:             ptr.To(in.region),
				Tags:               &tags,
				CidrBlock:          ptr.To(in.vpcCIDRBlock),
				EnableDNSHostnames: ptr.To(true),
				EnableDNSSupport:   ptr.To(true),
			},
		},
	}
}

func internetGateway(in *input) *ec2v1beta1.InternetGateway {
	return &ec2v1beta1.InternetGateway{
		APIVersion: ptr.To(ec2v1beta1.InternetGatewayAPIVersionec2AwsMUpboundIoV1Beta1),
		Kind:       ptr.To(ec2v1beta1.InternetGatewayKindInternetGateway),
		Metadata:   in.metadata(keyInternetGateway),
		Spec: &ec2v1beta1.InternetGatewaySpec{
			ManagementPolicies: policies[ec2v1beta1.InternetGatewaySpecManagementPoliciesItem](in.parameters),
			ProviderConfigRef:  providerConfigRef[ec2v1beta1.InternetGatewaySpecProviderConfigRef](in.parameters),
			ForProvider: &ec2v1beta1.InternetGatewaySpecForProvider{
				Region:        ptr.To(in.region),
				Tags:          ptr.To(in.identityTags(keyInternetGateway)),
				VpcIDSelector: &ec2v1beta1.InternetGatewaySpecForProviderVpcIDSelector{MatchControllerRef: ptr.To(true)},
			},
		},
	}
}
