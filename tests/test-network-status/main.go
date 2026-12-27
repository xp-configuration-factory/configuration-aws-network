// Package main generates the composition tests of the Network's status: the IDs
// it reports, and when it becomes ready, by what is observed.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"k8s.io/utils/ptr"
	"sigs.k8s.io/yaml"

	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

const (
	exampleXRPath = "examples/networks/configuration-aws-network.yaml"

	readyStatus = "(conditions[?type == 'Ready'] | [0].status)"
)

func main() {
	payments := toMap(paymentsXR())
	tests := []metav1alpha1.CompositionTest{
		compositionTest("test-network-status", nil, exampleObserved(), toMap(exampleWithStatus())),
		// The lists are there from the start, empty; the VPC has no ID yet.
		compositionTest("test-network-status-nothing-observed", payments, nil, paymentsStatus(map[string]any{
			"(vpcId == null)":  true,
			"subnetIds":        []string{},
			"publicSubnetIds":  []string{},
			"privateSubnetIds": []string{},
			"securityGroupIds": []string{""},
			readyStatus:        "False",
		})),
		// Subnets are reported once they have an external name, the VPC and the
		// security group once status.atProvider has their ID. The last subnet is
		// not observed at all.
		compositionTest("test-network-status-partly-observed", payments, []map[string]any{
			observed{kind: "VPC", resourceName: "vpc", externalName: ptr.To("vpc-0f1")}.resource(),
			observed{kind: "SecurityGroup", resourceName: "sg", externalName: ptr.To("sg-0f2")}.resource(),
			observed{kind: "Subnet", resourceName: "subnet-eu-central-1a-10-20-1-0-24-public", externalName: ptr.To("subnet-0a4")}.resource(),
			observed{kind: "Subnet", resourceName: "subnet-eu-central-1a-10-20-16-0-20-private", id: "subnet-0a3"}.resource(),
			observed{kind: "Subnet", resourceName: "subnet-eu-central-1b-10-20-2-0-25-public", externalName: ptr.To("")}.resource(),
			observed{kind: "Subnet", resourceName: "subnet-eu-central-1c-10-20-32-0-20-private", externalName: ptr.To("subnet-0a9")}.resource(),
		}, paymentsStatus(map[string]any{
			"(vpcId == null)":  true,
			"subnetIds":        []string{"subnet-0a9", "subnet-0a4"},
			"publicSubnetIds":  []string{"subnet-0a4"},
			"privateSubnetIds": []string{"subnet-0a9"},
			"securityGroupIds": []string{""},
			readyStatus:        "False",
		})),
		compositionTest("test-network-status-all-observed", payments, []map[string]any{
			created("VPC", "vpc", "vpc-0e1"),
			created("InternetGateway", "igw", "igw-0e2"),
			created("RouteTable", "rt", "rtb-0e3"),
			created("Route", "route", "r-rtb-0e31080289494"),
			created("SecurityGroup", "sg", "sg-0e4"),
			created("SecurityGroupRule", "sgr-postgres", "sgrule-0e5"),
			created("SecurityGroupRule", "sgr-mysql", "sgrule-0e6"),
			created("Subnet", "subnet-eu-central-1c-10-20-32-0-20-private", "subnet-0b9"),
			created("Subnet", "subnet-eu-central-1b-10-20-2-0-25-public", "subnet-0b8"),
			created("Subnet", "subnet-eu-central-1a-10-20-16-0-20-private", "subnet-0b7"),
			created("Subnet", "subnet-eu-central-1a-10-20-1-0-24-public", "subnet-0b4"),
			created("Subnet", "subnet-eu-central-1a-10-20-0-0-24-public", "subnet-0b5"),
			created("RouteTableAssociation", "rta-eu-central-1c-10-20-32-0-20-private", "rtbassoc-0c1"),
			created("RouteTableAssociation", "rta-eu-central-1b-10-20-2-0-25-public", "rtbassoc-0c2"),
			created("RouteTableAssociation", "rta-eu-central-1a-10-20-16-0-20-private", "rtbassoc-0c3"),
			created("RouteTableAssociation", "rta-eu-central-1a-10-20-1-0-24-public", "rtbassoc-0c4"),
			created("RouteTableAssociation", "rta-eu-central-1a-10-20-0-0-24-public", "rtbassoc-0c5"),
		}, paymentsStatus(map[string]any{
			"vpcId":            "vpc-0e1",
			"subnetIds":        []string{"subnet-0b9", "subnet-0b8", "subnet-0b7", "subnet-0b4", "subnet-0b5"},
			"publicSubnetIds":  []string{"subnet-0b8", "subnet-0b4", "subnet-0b5"},
			"privateSubnetIds": []string{"subnet-0b9", "subnet-0b7"},
			"securityGroupIds": []string{"sg-0e4"},
			readyStatus:        "True",
		})),
	}
	out, err := yaml.Marshal(map[string]any{"items": tests})
	if err != nil {
		fmt.Fprintf(os.Stderr, "encoding YAML: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(string(out))
}

// compositionTest renders the XR, or the shipped example if it is nil.
func compositionTest(name string, xr map[string]any, observed []map[string]any, want map[string]any) metav1alpha1.CompositionTest {
	spec := &metav1alpha1.CompositionTestSpec{
		AssertResources: &[]metav1alpha1.CompositionTestSpecAssertResourcesItem{want},
		CompositionPath: ptr.To("apis/networks/composition.yaml"),
		XrdPath:         ptr.To("apis/networks/definition.yaml"),
		TimeoutSeconds:  ptr.To(60),
		Validate:        ptr.To(false),
	}
	if xr == nil {
		spec.XrPath = ptr.To(exampleXRPath)
	} else {
		spec.Xr = &xr
	}
	if len(observed) > 0 {
		spec.ObservedResources = &observed
	}
	return metav1alpha1.CompositionTest{
		APIVersion: ptr.To(metav1alpha1.CompositionTestAPIVersionmetaDevUpboundIoV1Alpha1),
		Kind:       ptr.To(metav1alpha1.CompositionTestKindCompositionTest),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To(name)},
		Spec:       spec,
	}
}

func network(name string, namespace *string, parameters platformawsv1alpha1.NetworkSpecParameters) platformawsv1alpha1.Network {
	return platformawsv1alpha1.Network{
		APIVersion: ptr.To(platformawsv1alpha1.NetworkAPIVersionawsPlatformUpboundIoV1Alpha1),
		Kind:       ptr.To(platformawsv1alpha1.NetworkKindNetwork),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To(name), Namespace: namespace},
		Spec:       &platformawsv1alpha1.NetworkSpec{Parameters: &parameters},
	}
}

func subnet(zone, access, cidr string) platformawsv1alpha1.NetworkSpecParametersSubnetsItem {
	return platformawsv1alpha1.NetworkSpecParametersSubnetsItem{
		AvailabilityZone: ptr.To(zone),
		CidrBlock:        ptr.To(cidr),
		Type:             ptr.To(platformawsv1alpha1.NetworkSpecParametersSubnetsItemType(access)),
	}
}

func toMap(model any) map[string]any {
	var out map[string]any
	bs, err := json.Marshal(model)
	if err == nil {
		err = json.Unmarshal(bs, &out)
	}
	if err != nil {
		panic(fmt.Sprintf("converting %T: %v", model, err))
	}
	return out
}
