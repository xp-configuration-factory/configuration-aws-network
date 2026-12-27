package main

import (
	"k8s.io/utils/ptr"

	"github.com/crossplane/function-sdk-go/resource"

	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
)

const (
	externalNameAnnotation = "crossplane.io/external-name"

	// Other configurations select the network's resources by this label.
	networkIDLabel = "networks.aws.platform.upbound.io/network-id"

	// The associations select their subnet by these labels, other
	// configurations select subnets by accessLabel.
	accessLabel = "access"
	zoneLabel   = "zone"
)

// metadata is the metadata of a composed resource. Every resource takes its
// external name from here, also the associations and rules: they carry no AWS
// tags and can only be adopted by an identifier the caller supplies.
func (p *parameters) metadata(key resource.Name) *metav1.ObjectMeta {
	m := &metav1.ObjectMeta{Labels: &map[string]string{networkIDLabel: p.id}}
	if name, ok := p.externalNames[string(key)]; ok {
		m.Annotations = &map[string]string{externalNameAnnotation: name}
	}
	return m
}

// identityTags find a resource in AWS without prior state. AWS assigns most of
// the identifiers, so a control plane that holds no state cannot find the
// resources by name. upbound.io/ctp-id says which Network a resource belongs to,
// upbound.io/ctp-resource which composed resource it is. A consumer discovers
// them with the Resource Groups Tagging API and feeds the result back through
// externalNames, to adopt rather than duplicate.
//
// The crossplane-name tag that provider-upjet-aws adds can't serve this purpose:
// its value is the randomly generated name of the managed resource.
func (p *parameters) identityTags(key resource.Name) map[string]string {
	return map[string]string{
		"upbound.io/ctp-id":       p.id,
		"upbound.io/ctp-resource": string(key),
	}
}

// policies converts the management policies to a model's enum type.
func policies[T ~string](p *parameters) *[]T {
	out := make([]T, len(p.managementPolicies))
	for i, m := range p.managementPolicies {
		out[i] = T(m)
	}
	return &out
}

// providerConfigRef refers to the XR's ProviderConfig, in the type of the model
// it is used in.
func providerConfigRef[T ~struct {
	Kind *string `json:"kind,omitempty"`
	Name *string `json:"name,omitempty"`
}](p *parameters) *T {
	if p.providerConfigName == "" {
		return nil
	}
	return &T{Kind: ptr.To("ProviderConfig"), Name: ptr.To(p.providerConfigName)}
}
