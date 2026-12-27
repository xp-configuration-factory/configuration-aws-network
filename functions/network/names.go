package main

import (
	"fmt"
	"strings"

	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"
)

// The composition resource names. Renaming one deletes the live resource and
// creates another, in a network that clusters and databases run in.
const (
	keyVPC             resource.Name = "vpc"
	keyInternetGateway resource.Name = "igw"
	keyRouteTable      resource.Name = "rt"
	keyRoute           resource.Name = "route"
	keySecurityGroup   resource.Name = "sg"
	keyPostgresRule    resource.Name = "sgr-postgres"
	keyMySQLRule       resource.Name = "sgr-mysql"
)

func (s subnet) key() resource.Name            { return resource.Name("subnet-" + s.nameSuffix()) }
func (s subnet) associationKey() resource.Name { return resource.Name("rta-" + s.nameSuffix()) }

// nameSuffix identifies the subnet by its zone, CIDR block and type. "Undefined"
// stands for a zone or type that is neither set nor has a default: live subnets
// have it in their names.
func (s subnet) nameSuffix() string {
	const undefined = "Undefined"
	cidr := strings.NewReplacer(".", "-", "/", "-").Replace(ptr.Deref(s.cidrBlock, ""))
	return fmt.Sprintf("%s-%s-%s", ptr.Deref(s.availabilityZone, undefined), cidr, ptr.Deref(s.subnetType, undefined))
}

// externalNameKeys are the composition resource names that
// spec.parameters.externalNames may name.
func externalNameKeys(p *parameters) []resource.Name {
	keys := []resource.Name{
		keyVPC,
		keyInternetGateway,
		keyRouteTable,
		keyRoute,
		keySecurityGroup,
		keyPostgresRule,
		keyMySQLRule,
	}
	for _, s := range p.subnets {
		keys = append(keys, s.key())
	}
	for _, s := range p.subnets {
		keys = append(keys, s.associationKey())
	}
	return keys
}
