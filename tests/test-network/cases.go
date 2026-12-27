package main

import (
	"k8s.io/utils/ptr"

	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

type (
	parameters = platformawsv1alpha1.NetworkSpecParameters
	policyItem = platformawsv1alpha1.NetworkSpecParametersManagementPoliciesItem
	subnetItem = platformawsv1alpha1.NetworkSpecParametersSubnetsItem
)

// What a Network that doesn't set the parameter is expected to get.
const (
	defaultVPCCIDRBlock   = "192.168.0.0/16"
	defaultProviderConfig = "default"
)

var (
	defaultManagementPolicies = []string{"*"}
	defaultSubnets            = []subnet{
		{key: "us-west-2a-192-168-0-0-18-public", zone: "us-west-2a", cidr: "192.168.0.0/18", access: "public"},
		{key: "us-west-2b-192-168-64-0-18-public", zone: "us-west-2b", cidr: "192.168.64.0/18", access: "public"},
		{key: "us-west-2a-192-168-128-0-18-private", zone: "us-west-2a", cidr: "192.168.128.0/18", access: "private"},
		{key: "us-west-2b-192-168-192-0-18-private", zone: "us-west-2b", cidr: "192.168.192.0/18", access: "private"},
	}
)

var allExternalNames = map[string]string{
	"vpc":          "vpc-0a1",
	"igw":          "igw-0a2",
	"rt":           "rtb-0a3",
	"route":        "r-rtb-0a31080289494",
	"sg":           "sg-0a4",
	"sgr-postgres": "sgrule-0a5",
	"sgr-mysql":    "sgrule-0a6",
	"subnet-us-west-2a-192-168-0-0-18-public":    "subnet-0b1",
	"subnet-us-west-2b-192-168-64-0-18-public":   "subnet-0b2",
	"subnet-us-west-2a-192-168-128-0-18-private": "subnet-0b3",
	"subnet-us-west-2b-192-168-192-0-18-private": "subnet-0b4",
	"rta-us-west-2a-192-168-0-0-18-public":       "rtbassoc-0c1",
	"rta-us-west-2b-192-168-64-0-18-public":      "rtbassoc-0c2",
	"rta-us-west-2a-192-168-128-0-18-private":    "rtbassoc-0c3",
	"rta-us-west-2b-192-168-192-0-18-private":    "rtbassoc-0c4",
}

var someExternalNames = map[string]string{
	"route": "r-rtb-0d11080289494",
	"subnet-us-west-2b-192-168-64-0-18-public": "subnet-0d2",
	"rta-us-west-2a-192-168-128-0-18-private":  "rtbassoc-0d3",
}

func subnetParameters(zone, access, cidr string) subnetItem {
	return subnetItem{
		AvailabilityZone: ptr.To(zone),
		CidrBlock:        ptr.To(cidr),
		Type:             ptr.To(platformawsv1alpha1.NetworkSpecParametersSubnetsItemType(access)),
	}
}

func testCases() []testCase {
	return []testCase{
		{
			// The shipped example.
			name: "test-network",
			want: network{
				xrName:             "configuration-aws-network",
				namespace:          "network-team",
				id:                 "configuration-aws-network",
				region:             "us-west-2",
				vpcCIDRBlock:       defaultVPCCIDRBlock,
				managementPolicies: defaultManagementPolicies,
				providerConfig:     defaultProviderConfig,
				subnets:            defaultSubnets,
			},
		},
		{
			// An injected external-name makes Crossplane observe the existing AWS
			// object instead of creating a duplicate. AWS assigns VPC and subnet
			// ids, so a control plane with no prior state has no other way to
			// adopt them. Unlisted resources are unaffected. The defaults of the
			// other parameters are written out here.
			name: "test-network-external-names",
			parameters: &parameters{
				ID:     ptr.To("configuration-aws-network"),
				Region: ptr.To("us-west-2"),
				ExternalNames: &map[string]string{
					"vpc": "vpc-08a368fd767569aed",
					"igw": "igw-086295b0369e2ab86",
				},
				ManagementPolicies: &[]policyItem{"*"},
				ProviderConfigName: ptr.To("default"),
				Subnets: &[]subnetItem{
					subnetParameters("us-west-2a", "public", "192.168.0.0/18"),
					subnetParameters("us-west-2b", "public", "192.168.64.0/18"),
					subnetParameters("us-west-2a", "private", "192.168.128.0/18"),
					subnetParameters("us-west-2b", "private", "192.168.192.0/18"),
				},
				VpcCidrBlock: ptr.To("192.168.0.0/16"),
			},
			want: network{
				xrName:             "configuration-aws-network",
				namespace:          "network-team",
				id:                 "configuration-aws-network",
				region:             "us-west-2",
				vpcCIDRBlock:       defaultVPCCIDRBlock,
				managementPolicies: defaultManagementPolicies,
				providerConfig:     defaultProviderConfig,
				externalNames: map[string]string{
					"vpc": "vpc-08a368fd767569aed",
					"igw": "igw-086295b0369e2ab86",
				},
				subnets: defaultSubnets,
			},
		},
		{
			// Only the required parameters: everything else is a default.
			name: "test-network-minimal",
			parameters: &parameters{
				ID:     ptr.To("minimal-id"),
				Region: ptr.To("eu-west-1"),
			},
			want: network{
				xrName:             "minimal",
				namespace:          "default",
				id:                 "minimal-id",
				region:             "eu-west-1",
				vpcCIDRBlock:       defaultVPCCIDRBlock,
				managementPolicies: defaultManagementPolicies,
				providerConfig:     defaultProviderConfig,
				subnets:            defaultSubnets,
			},
		},
		{
			// Every parameter at a value that is neither its default nor the
			// example's, with two subnets of one type in one zone.
			name: "test-network-parameters",
			parameters: &parameters{
				ID:                 ptr.To("payments-id"),
				Region:             ptr.To("eu-central-1"),
				VpcCidrBlock:       ptr.To("10.20.0.0/16"),
				ProviderConfigName: ptr.To("network-admin"),
				ManagementPolicies: &[]policyItem{"Create", "Observe", "Update", "LateInitialize"},
				Subnets: &[]subnetItem{
					subnetParameters("eu-central-1c", "private", "10.20.32.0/20"),
					subnetParameters("eu-central-1a", "public", "10.20.0.0/24"),
					subnetParameters("eu-central-1a", "public", "10.20.1.0/24"),
					subnetParameters("eu-central-1a", "private", "10.20.16.0/20"),
					subnetParameters("eu-central-1b", "public", "10.20.2.0/25"),
				},
			},
			want: network{
				xrName:             "payments",
				namespace:          "payments-team",
				id:                 "payments-id",
				region:             "eu-central-1",
				vpcCIDRBlock:       "10.20.0.0/16",
				managementPolicies: []string{"Create", "Observe", "Update", "LateInitialize"},
				providerConfig:     "network-admin",
				subnets: []subnet{
					{key: "eu-central-1c-10-20-32-0-20-private", zone: "eu-central-1c", cidr: "10.20.32.0/20", access: "private"},
					{key: "eu-central-1a-10-20-0-0-24-public", zone: "eu-central-1a", cidr: "10.20.0.0/24", access: "public"},
					{key: "eu-central-1a-10-20-1-0-24-public", zone: "eu-central-1a", cidr: "10.20.1.0/24", access: "public"},
					{key: "eu-central-1a-10-20-16-0-20-private", zone: "eu-central-1a", cidr: "10.20.16.0/20", access: "private"},
					{key: "eu-central-1b-10-20-2-0-25-public", zone: "eu-central-1b", cidr: "10.20.2.0/25", access: "public"},
				},
			},
		},
		// Subnets of one type only.
		{
			name: "test-network-public-only",
			parameters: &parameters{
				ID:     ptr.To("edge-id"),
				Region: ptr.To("ap-southeast-2"),
				Subnets: &[]subnetItem{
					subnetParameters("ap-southeast-2b", "public", "192.168.8.0/22"),
					subnetParameters("ap-southeast-2a", "public", "192.168.4.0/22"),
					subnetParameters("ap-southeast-2c", "public", "192.168.12.0/22"),
					subnetParameters("ap-southeast-2a", "public", "192.168.0.0/22"),
				},
			},
			want: network{
				xrName:             "edge",
				namespace:          "edge-team",
				id:                 "edge-id",
				region:             "ap-southeast-2",
				vpcCIDRBlock:       defaultVPCCIDRBlock,
				managementPolicies: defaultManagementPolicies,
				providerConfig:     defaultProviderConfig,
				subnets: []subnet{
					{key: "ap-southeast-2b-192-168-8-0-22-public", zone: "ap-southeast-2b", cidr: "192.168.8.0/22", access: "public"},
					{key: "ap-southeast-2a-192-168-4-0-22-public", zone: "ap-southeast-2a", cidr: "192.168.4.0/22", access: "public"},
					{key: "ap-southeast-2c-192-168-12-0-22-public", zone: "ap-southeast-2c", cidr: "192.168.12.0/22", access: "public"},
					{key: "ap-southeast-2a-192-168-0-0-22-public", zone: "ap-southeast-2a", cidr: "192.168.0.0/22", access: "public"},
				},
			},
		},
		{
			name: "test-network-private-only",
			parameters: &parameters{
				ID:     ptr.To("data-id"),
				Region: ptr.To("us-east-1"),
				Subnets: &[]subnetItem{
					subnetParameters("us-east-1d", "private", "192.168.16.0/21"),
					subnetParameters("us-east-1b", "private", "192.168.24.0/21"),
					subnetParameters("us-east-1d", "private", "192.168.32.0/21"),
					subnetParameters("us-east-1a", "private", "192.168.40.0/21"),
				},
			},
			want: network{
				xrName:             "data",
				namespace:          "data-team",
				id:                 "data-id",
				region:             "us-east-1",
				vpcCIDRBlock:       defaultVPCCIDRBlock,
				managementPolicies: defaultManagementPolicies,
				providerConfig:     defaultProviderConfig,
				subnets: []subnet{
					{key: "us-east-1d-192-168-16-0-21-private", zone: "us-east-1d", cidr: "192.168.16.0/21", access: "private"},
					{key: "us-east-1b-192-168-24-0-21-private", zone: "us-east-1b", cidr: "192.168.24.0/21", access: "private"},
					{key: "us-east-1d-192-168-32-0-21-private", zone: "us-east-1d", cidr: "192.168.32.0/21", access: "private"},
					{key: "us-east-1a-192-168-40-0-21-private", zone: "us-east-1a", cidr: "192.168.40.0/21", access: "private"},
				},
			},
		},
		// Fewer subnets than the XRD's default has: none of the default ones is
		// added.
		{
			name: "test-network-one-public-subnet",
			parameters: &parameters{
				ID:     ptr.To("bastion-id"),
				Region: ptr.To("ap-southeast-2"),
				Subnets: &[]subnetItem{
					subnetParameters("ap-southeast-2c", "public", "192.168.48.0/22"),
				},
			},
			want: network{
				xrName:             "bastion",
				namespace:          "bastion-team",
				id:                 "bastion-id",
				region:             "ap-southeast-2",
				vpcCIDRBlock:       defaultVPCCIDRBlock,
				managementPolicies: defaultManagementPolicies,
				providerConfig:     defaultProviderConfig,
				subnets: []subnet{
					{key: "ap-southeast-2c-192-168-48-0-22-public", zone: "ap-southeast-2c", cidr: "192.168.48.0/22", access: "public"},
				},
			},
		},
		{
			name: "test-network-one-private-subnet",
			parameters: &parameters{
				ID:     ptr.To("batch-id"),
				Region: ptr.To("ca-central-1"),
				Subnets: &[]subnetItem{
					subnetParameters("ca-central-1b", "private", "192.168.56.0/21"),
				},
			},
			want: network{
				xrName:             "batch",
				namespace:          "batch-team",
				id:                 "batch-id",
				region:             "ca-central-1",
				vpcCIDRBlock:       defaultVPCCIDRBlock,
				managementPolicies: defaultManagementPolicies,
				providerConfig:     defaultProviderConfig,
				subnets: []subnet{
					{key: "ca-central-1b-192-168-56-0-21-private", zone: "ca-central-1b", cidr: "192.168.56.0/21", access: "private"},
				},
			},
		},
		{
			// An empty list is a choice too, unlike a list that isn't set.
			name: "test-network-no-subnets",
			parameters: &parameters{
				ID:      ptr.To("empty-id"),
				Region:  ptr.To("sa-east-1"),
				Subnets: &[]subnetItem{},
			},
			want: network{
				xrName:             "empty",
				namespace:          "empty-team",
				id:                 "empty-id",
				region:             "sa-east-1",
				vpcCIDRBlock:       defaultVPCCIDRBlock,
				managementPolicies: defaultManagementPolicies,
				providerConfig:     defaultProviderConfig,
				subnets:            nil,
			},
		},
		{
			// A subnet that omits its type has the one of the default subnet at
			// its position, here the third. The type is part of the subnet's name,
			// so another one would delete and create the subnet.
			name: "test-network-subnet-without-type",
			parameters: &parameters{
				ID:     ptr.To("untyped-id"),
				Region: ptr.To("eu-north-1"),
				Subnets: &[]subnetItem{
					subnetParameters("eu-north-1a", "public", "192.168.64.0/22"),
					subnetParameters("eu-north-1b", "public", "192.168.68.0/22"),
					{AvailabilityZone: ptr.To("eu-north-1c"), CidrBlock: ptr.To("192.168.72.0/22")},
				},
			},
			want: network{
				xrName:             "untyped",
				namespace:          "untyped-team",
				id:                 "untyped-id",
				region:             "eu-north-1",
				vpcCIDRBlock:       defaultVPCCIDRBlock,
				managementPolicies: defaultManagementPolicies,
				providerConfig:     defaultProviderConfig,
				subnets: []subnet{
					{key: "eu-north-1a-192-168-64-0-22-public", zone: "eu-north-1a", cidr: "192.168.64.0/22", access: "public"},
					{key: "eu-north-1b-192-168-68-0-22-public", zone: "eu-north-1b", cidr: "192.168.68.0/22", access: "public"},
					{key: "eu-north-1c-192-168-72-0-22-private", zone: "eu-north-1c", cidr: "192.168.72.0/22", access: "private"},
				},
			},
		},
		// Empty management policies mean the default, an empty provider config
		// name means no reference at all.
		{
			name: "test-network-empty-management-policies",
			parameters: &parameters{
				ID:                 ptr.To("policies-id"),
				Region:             ptr.To("eu-west-3"),
				ManagementPolicies: &[]policyItem{},
			},
			want: network{
				xrName:             "policies",
				namespace:          "default",
				id:                 "policies-id",
				region:             "eu-west-3",
				vpcCIDRBlock:       defaultVPCCIDRBlock,
				managementPolicies: []string{"*"},
				providerConfig:     defaultProviderConfig,
				subnets:            defaultSubnets,
			},
		},
		{
			name: "test-network-empty-provider-config-name",
			parameters: &parameters{
				ID:                 ptr.To("provider-id"),
				Region:             ptr.To("eu-west-2"),
				ProviderConfigName: ptr.To(""),
			},
			want: network{
				xrName:             "provider",
				namespace:          "default",
				id:                 "provider-id",
				region:             "eu-west-2",
				vpcCIDRBlock:       defaultVPCCIDRBlock,
				managementPolicies: defaultManagementPolicies,
				providerConfig:     "",
				subnets:            defaultSubnets,
			},
		},
		{
			// Every composed resource can be adopted, with or without tags.
			name: "test-network-external-names-all",
			parameters: &parameters{
				ID:            ptr.To("adopted-id"),
				Region:        ptr.To("us-west-2"),
				ExternalNames: &allExternalNames,
			},
			want: network{
				xrName:             "adopted",
				namespace:          "default",
				id:                 "adopted-id",
				region:             "us-west-2",
				vpcCIDRBlock:       defaultVPCCIDRBlock,
				managementPolicies: defaultManagementPolicies,
				providerConfig:     defaultProviderConfig,
				externalNames:      allExternalNames,
				subnets:            defaultSubnets,
			},
		},
		{
			// Some are adopted: the others get no external name.
			name: "test-network-external-names-some",
			parameters: &parameters{
				ID:            ptr.To("partly-adopted-id"),
				Region:        ptr.To("us-west-2"),
				ExternalNames: &someExternalNames,
			},
			want: network{
				xrName:             "partly-adopted",
				namespace:          "default",
				id:                 "partly-adopted-id",
				region:             "us-west-2",
				vpcCIDRBlock:       defaultVPCCIDRBlock,
				managementPolicies: defaultManagementPolicies,
				providerConfig:     defaultProviderConfig,
				externalNames:      someExternalNames,
				subnets:            defaultSubnets,
			},
		},
	}
}
