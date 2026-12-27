package main

import (
	"fmt"
	"maps"
	"slices"

	"k8s.io/utils/ptr"

	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
	ec2v1beta1 "dev.upbound.io/models/io/upbound/m/aws/ec2/v1beta1"
)

// network holds the values that the resources of one Network are expected to
// carry. The tests write them as literals, so an expectation is never derived
// from the XR it is about.
type network struct {
	xrName             string
	namespace          string
	id                 string
	region             string
	vpcCIDRBlock       string
	managementPolicies []string
	// The name of the ProviderConfig; empty expects no providerConfigRef.
	providerConfig string
	// By composition resource name; a resource not listed expects no external
	// name.
	externalNames map[string]string
	subnets       []subnet
}

// subnet is an expected subnet; key is how it appears in the names of its two
// resources.
type subnet struct {
	key, zone, cidr, access string
}

// resources are the composed resources, and the composite that counts them: no
// other one is composed.
func (n network) resources() []map[string]any {
	composed := []map[string]any{
		n.exactly(n.vpc()),
		n.exactly(n.internetGateway()),
		n.exactly(n.routeTable()),
		n.exactly(n.route()),
		n.exactly(n.securityGroup()),
		n.exactly(n.ingressRule("sgr-postgres", 5432)),
		n.exactly(n.ingressRule("sgr-mysql", 3306)),
	}
	for _, s := range n.subnets {
		composed = append(composed, n.exactly(n.subnet(s)), n.exactly(n.routeTableAssociation(s)))
	}
	composite := map[string]any{
		"apiVersion": "aws.platform.upbound.io/v1alpha1",
		"kind":       "Network",
		"metadata":   map[string]any{"name": n.xrName, "namespace": n.namespace},
		"spec": map[string]any{
			"parameters": map[string]any{"id": n.id, "region": n.region},
			"crossplane": map[string]any{"(length(resourceRefs))": len(composed)},
		},
	}
	return append([]map[string]any{composite}, composed...)
}

// exactly turns a model into an assertion that also refuses a label, an
// annotation or a field of the spec that the model doesn't set. An assertion
// matches a map as a subset; the expression keys compare the names of its keys.
func (n network) exactly(model any) map[string]any {
	resource := toMap(model)
	metadata := resource["metadata"].(map[string]any)
	refuseOtherKeys(metadata["labels"].(map[string]any))
	refuseOtherKeys(resource["spec"].(map[string]any))
	// Beside the annotations, not among them: a key there would switch off
	// matching the resource by its annotations.
	metadata["(sort(keys(annotations)))"] = sortedKeys(metadata["annotations"].(map[string]any))
	// The function names no resource; Crossplane generates every name.
	metadata[fmt.Sprintf("(regex_match('^%s-[0-9a-f]+$', name))", n.xrName)] = true
	return resource
}

// refuseOtherKeys does so in m and every map below it. No list of an EC2
// resource here holds maps.
func refuseOtherKeys(m map[string]any) {
	keys := sortedKeys(m)
	for _, v := range m {
		if child, ok := v.(map[string]any); ok {
			refuseOtherKeys(child)
		}
	}
	m["(sort(keys(@)))"] = keys
}

func sortedKeys(m map[string]any) []string {
	return slices.Sorted(maps.Keys(m))
}

// metadata is what every composed resource carries.
func (n network) metadata(resourceName string, extraLabels map[string]string) *metav1.ObjectMeta {
	annotations := map[string]string{"crossplane.io/composition-resource-name": resourceName}
	if externalName, ok := n.externalNames[resourceName]; ok {
		annotations["crossplane.io/external-name"] = externalName
	}
	labels := map[string]string{
		"crossplane.io/composite":                     n.xrName,
		"networks.aws.platform.upbound.io/network-id": n.id,
	}
	maps.Copy(labels, extraLabels)
	return &metav1.ObjectMeta{
		Annotations:  &annotations,
		GenerateName: ptr.To(n.xrName + "-"),
		Labels:       &labels,
		Namespace:    ptr.To(n.namespace),
	}
}

func (n network) tags(resourceName string, extra map[string]string) *map[string]string {
	tags := map[string]string{
		"upbound.io/ctp-id":       n.id,
		"upbound.io/ctp-resource": resourceName,
	}
	maps.Copy(tags, extra)
	return &tags
}

// policies are the management policies in the type of the model they are used in.
func policies[T ~string](n network) *[]T {
	out := []T{}
	for _, p := range n.managementPolicies {
		out = append(out, T(p))
	}
	return &out
}

// providerConfigRef is in the type of the model it is used in.
func providerConfigRef[T ~struct {
	Kind *string `json:"kind,omitempty"`
	Name *string `json:"name,omitempty"`
}](n network) *T {
	if n.providerConfig == "" {
		return nil
	}
	return &T{Kind: ptr.To("ProviderConfig"), Name: ptr.To(n.providerConfig)}
}

func (n network) vpc() ec2v1beta1.VPC {
	return ec2v1beta1.VPC{
		APIVersion: ptr.To(ec2v1beta1.VPCApiVersionec2AwsMUpboundIoV1Beta1),
		Kind:       ptr.To(ec2v1beta1.VPCKindVPC),
		Metadata:   n.metadata("vpc", nil),
		Spec: &ec2v1beta1.VPCSpec{
			ManagementPolicies: policies[ec2v1beta1.VPCSpecManagementPoliciesItem](n),
			ProviderConfigRef:  providerConfigRef[ec2v1beta1.VPCSpecProviderConfigRef](n),
			ForProvider: &ec2v1beta1.VPCSpecForProvider{
				CidrBlock:          ptr.To(n.vpcCIDRBlock),
				EnableDNSHostnames: ptr.To(true),
				EnableDNSSupport:   ptr.To(true),
				Region:             ptr.To(n.region),
				Tags:               n.tags("vpc", map[string]string{"Name": n.xrName}),
			},
		},
	}
}

func (n network) internetGateway() ec2v1beta1.InternetGateway {
	return ec2v1beta1.InternetGateway{
		APIVersion: ptr.To(ec2v1beta1.InternetGatewayAPIVersionec2AwsMUpboundIoV1Beta1),
		Kind:       ptr.To(ec2v1beta1.InternetGatewayKindInternetGateway),
		Metadata:   n.metadata("igw", nil),
		Spec: &ec2v1beta1.InternetGatewaySpec{
			ManagementPolicies: policies[ec2v1beta1.InternetGatewaySpecManagementPoliciesItem](n),
			ProviderConfigRef:  providerConfigRef[ec2v1beta1.InternetGatewaySpecProviderConfigRef](n),
			ForProvider: &ec2v1beta1.InternetGatewaySpecForProvider{
				Region:        ptr.To(n.region),
				Tags:          n.tags("igw", nil),
				VpcIDSelector: &ec2v1beta1.InternetGatewaySpecForProviderVpcIDSelector{MatchControllerRef: ptr.To(true)},
			},
		},
	}
}

func (n network) routeTable() ec2v1beta1.RouteTable {
	return ec2v1beta1.RouteTable{
		APIVersion: ptr.To(ec2v1beta1.RouteTableAPIVersionec2AwsMUpboundIoV1Beta1),
		Kind:       ptr.To(ec2v1beta1.RouteTableKindRouteTable),
		Metadata:   n.metadata("rt", nil),
		Spec: &ec2v1beta1.RouteTableSpec{
			ManagementPolicies: policies[ec2v1beta1.RouteTableSpecManagementPoliciesItem](n),
			ProviderConfigRef:  providerConfigRef[ec2v1beta1.RouteTableSpecProviderConfigRef](n),
			ForProvider: &ec2v1beta1.RouteTableSpecForProvider{
				Region:        ptr.To(n.region),
				Tags:          n.tags("rt", nil),
				VpcIDSelector: &ec2v1beta1.RouteTableSpecForProviderVpcIDSelector{MatchControllerRef: ptr.To(true)},
			},
		},
	}
}

func (n network) route() ec2v1beta1.Route {
	return ec2v1beta1.Route{
		APIVersion: ptr.To(ec2v1beta1.RouteAPIVersionec2AwsMUpboundIoV1Beta1),
		Kind:       ptr.To(ec2v1beta1.RouteKindRoute),
		Metadata:   n.metadata("route", nil),
		Spec: &ec2v1beta1.RouteSpec{
			ManagementPolicies: policies[ec2v1beta1.RouteSpecManagementPoliciesItem](n),
			ProviderConfigRef:  providerConfigRef[ec2v1beta1.RouteSpecProviderConfigRef](n),
			ForProvider: &ec2v1beta1.RouteSpecForProvider{
				DestinationCidrBlock: ptr.To("0.0.0.0/0"),
				GatewayIDSelector:    &ec2v1beta1.RouteSpecForProviderGatewayIDSelector{MatchControllerRef: ptr.To(true)},
				Region:               ptr.To(n.region),
				RouteTableIDSelector: &ec2v1beta1.RouteSpecForProviderRouteTableIDSelector{MatchControllerRef: ptr.To(true)},
			},
		},
	}
}

func (n network) securityGroup() ec2v1beta1.SecurityGroup {
	return ec2v1beta1.SecurityGroup{
		APIVersion: ptr.To(ec2v1beta1.SecurityGroupAPIVersionec2AwsMUpboundIoV1Beta1),
		Kind:       ptr.To(ec2v1beta1.SecurityGroupKindSecurityGroup),
		Metadata:   n.metadata("sg", nil),
		Spec: &ec2v1beta1.SecurityGroupSpec{
			ManagementPolicies: policies[ec2v1beta1.SecurityGroupSpecManagementPoliciesItem](n),
			ProviderConfigRef:  providerConfigRef[ec2v1beta1.SecurityGroupSpecProviderConfigRef](n),
			ForProvider: &ec2v1beta1.SecurityGroupSpecForProvider{
				Description:   ptr.To("Allow access to databases"),
				Name:          ptr.To("platform-ref-aws-cluster"),
				Region:        ptr.To(n.region),
				Tags:          n.tags("sg", nil),
				VpcIDSelector: &ec2v1beta1.SecurityGroupSpecForProviderVpcIDSelector{MatchControllerRef: ptr.To(true)},
			},
		},
	}
}

func (n network) ingressRule(resourceName string, port float32) ec2v1beta1.SecurityGroupRule {
	return ec2v1beta1.SecurityGroupRule{
		APIVersion: ptr.To(ec2v1beta1.SecurityGroupRuleAPIVersionec2AwsMUpboundIoV1Beta1),
		Kind:       ptr.To(ec2v1beta1.SecurityGroupRuleKindSecurityGroupRule),
		Metadata:   n.metadata(resourceName, nil),
		Spec: &ec2v1beta1.SecurityGroupRuleSpec{
			ManagementPolicies: policies[ec2v1beta1.SecurityGroupRuleSpecManagementPoliciesItem](n),
			ProviderConfigRef:  providerConfigRef[ec2v1beta1.SecurityGroupRuleSpecProviderConfigRef](n),
			ForProvider: &ec2v1beta1.SecurityGroupRuleSpecForProvider{
				CidrBlocks:              &[]string{"0.0.0.0/0"},
				Description:             ptr.To("Everywhere"),
				FromPort:                ptr.To(port),
				Protocol:                ptr.To("tcp"),
				Region:                  ptr.To(n.region),
				SecurityGroupIDSelector: &ec2v1beta1.SecurityGroupRuleSpecForProviderSecurityGroupIDSelector{MatchControllerRef: ptr.To(true)},
				ToPort:                  ptr.To(port),
				Type:                    ptr.To("ingress"),
			},
		},
	}
}

func (n network) subnet(s subnet) ec2v1beta1.Subnet {
	resourceName := "subnet-" + s.key
	var mapPublicIP *bool
	roleTags := map[string]string{"kubernetes.io/role/internal-elb": "1"}
	if s.access == "public" {
		mapPublicIP = ptr.To(true)
		roleTags = map[string]string{
			"kubernetes.io/role/elb":                      "1",
			"networks.aws.platform.upbound.io/network-id": n.id,
		}
	}
	return ec2v1beta1.Subnet{
		APIVersion: ptr.To(ec2v1beta1.SubnetAPIVersionec2AwsMUpboundIoV1Beta1),
		Kind:       ptr.To(ec2v1beta1.SubnetKindSubnet),
		Metadata:   n.metadata(resourceName, map[string]string{"access": s.access, "zone": s.zone}),
		Spec: &ec2v1beta1.SubnetSpec{
			ManagementPolicies: policies[ec2v1beta1.SubnetSpecManagementPoliciesItem](n),
			ProviderConfigRef:  providerConfigRef[ec2v1beta1.SubnetSpecProviderConfigRef](n),
			ForProvider: &ec2v1beta1.SubnetSpecForProvider{
				AvailabilityZone:    ptr.To(s.zone),
				CidrBlock:           ptr.To(s.cidr),
				MapPublicIPOnLaunch: mapPublicIP,
				Region:              ptr.To(n.region),
				Tags:                n.tags(resourceName, roleTags),
				VpcIDSelector:       &ec2v1beta1.SubnetSpecForProviderVpcIDSelector{MatchControllerRef: ptr.To(true)},
			},
		},
	}
}

func (n network) routeTableAssociation(s subnet) ec2v1beta1.RouteTableAssociation {
	return ec2v1beta1.RouteTableAssociation{
		APIVersion: ptr.To(ec2v1beta1.RouteTableAssociationAPIVersionec2AwsMUpboundIoV1Beta1),
		Kind:       ptr.To(ec2v1beta1.RouteTableAssociationKindRouteTableAssociation),
		Metadata:   n.metadata("rta-"+s.key, nil),
		Spec: &ec2v1beta1.RouteTableAssociationSpec{
			ManagementPolicies: policies[ec2v1beta1.RouteTableAssociationSpecManagementPoliciesItem](n),
			ProviderConfigRef:  providerConfigRef[ec2v1beta1.RouteTableAssociationSpecProviderConfigRef](n),
			ForProvider: &ec2v1beta1.RouteTableAssociationSpecForProvider{
				Region:               ptr.To(n.region),
				RouteTableIDSelector: &ec2v1beta1.RouteTableAssociationSpecForProviderRouteTableIDSelector{MatchControllerRef: ptr.To(true)},
				SubnetIDSelector: &ec2v1beta1.RouteTableAssociationSpecForProviderSubnetIDSelector{
					MatchControllerRef: ptr.To(true),
					MatchLabels:        &map[string]string{"access": s.access, "zone": s.zone},
				},
			},
		},
	}
}
