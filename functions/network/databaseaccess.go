package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	ec2v1beta1 "dev.upbound.io/models/io/upbound/m/aws/ec2/v1beta1"
)

// databaseAccess is the security group that lets PostgreSQL and MySQL traffic
// in, from everywhere.
type databaseAccess struct{ noValidate }

func (databaseAccess) Build(in *input) (built, error) {
	resources, err := toComposedResources(map[resource.Name]any{
		keySecurityGroup: securityGroup(in),
		keyPostgresRule:  ingressRule(in, keyPostgresRule, 5432),
		keyMySQLRule:     ingressRule(in, keyMySQLRule, 3306),
	})
	return built{resources: resources}, err
}

func securityGroup(in *input) *ec2v1beta1.SecurityGroup {
	return &ec2v1beta1.SecurityGroup{
		APIVersion: ptr.To(ec2v1beta1.SecurityGroupAPIVersionec2AwsMUpboundIoV1Beta1),
		Kind:       ptr.To(ec2v1beta1.SecurityGroupKindSecurityGroup),
		Metadata:   in.metadata(keySecurityGroup),
		Spec: &ec2v1beta1.SecurityGroupSpec{
			ManagementPolicies: policies[ec2v1beta1.SecurityGroupSpecManagementPoliciesItem](in.parameters),
			ProviderConfigRef:  providerConfigRef[ec2v1beta1.SecurityGroupSpecProviderConfigRef](in.parameters),
			ForProvider: &ec2v1beta1.SecurityGroupSpecForProvider{
				Region:        ptr.To(in.region),
				Tags:          ptr.To(in.identityTags(keySecurityGroup)),
				Name:          ptr.To("platform-ref-aws-cluster"),
				Description:   ptr.To("Allow access to databases"),
				VpcIDSelector: &ec2v1beta1.SecurityGroupSpecForProviderVpcIDSelector{MatchControllerRef: ptr.To(true)},
			},
		},
	}
}

func ingressRule(in *input, key resource.Name, port float32) *ec2v1beta1.SecurityGroupRule {
	return &ec2v1beta1.SecurityGroupRule{
		APIVersion: ptr.To(ec2v1beta1.SecurityGroupRuleAPIVersionec2AwsMUpboundIoV1Beta1),
		Kind:       ptr.To(ec2v1beta1.SecurityGroupRuleKindSecurityGroupRule),
		Metadata:   in.metadata(key),
		Spec: &ec2v1beta1.SecurityGroupRuleSpec{
			ManagementPolicies: policies[ec2v1beta1.SecurityGroupRuleSpecManagementPoliciesItem](in.parameters),
			ProviderConfigRef:  providerConfigRef[ec2v1beta1.SecurityGroupRuleSpecProviderConfigRef](in.parameters),
			ForProvider: &ec2v1beta1.SecurityGroupRuleSpecForProvider{
				Region:                  ptr.To(in.region),
				Type:                    ptr.To("ingress"),
				Protocol:                ptr.To("tcp"),
				FromPort:                ptr.To(port),
				ToPort:                  ptr.To(port),
				CidrBlocks:              &[]string{"0.0.0.0/0"},
				Description:             ptr.To("Everywhere"),
				SecurityGroupIDSelector: &ec2v1beta1.SecurityGroupRuleSpecForProviderSecurityGroupIDSelector{MatchControllerRef: ptr.To(true)},
			},
		},
	}
}
