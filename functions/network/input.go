package main

import (
	"github.com/crossplane/function-sdk-go/errors"
	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/request"
	"github.com/crossplane/function-sdk-go/resource"

	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

// input is everything a run needs, read once from the request and never
// changed.
type input struct {
	*parameters

	name     string // the XR's
	observed map[resource.Name]resource.ObservedComposed
}

func newInput(req *fnv1.RunFunctionRequest) (*input, error) {
	oxr, err := request.GetObservedCompositeResource(req)
	if err != nil {
		return nil, errors.Wrap(err, "cannot get observed composite resource")
	}
	var xr platformawsv1alpha1.Network
	if err := convertViaJSON(&xr, oxr.Resource); err != nil {
		return nil, errors.Wrap(err, "cannot convert composite resource")
	}
	p, err := parseParameters(&xr)
	if err != nil {
		return nil, err
	}
	observed, err := request.GetObservedComposedResources(req)
	if err != nil {
		return nil, errors.Wrap(err, "cannot get observed composed resources")
	}
	return &input{parameters: p, name: oxr.Resource.GetName(), observed: observed}, nil
}

// observedID is the ID the provider reports for a resource, empty until then.
func (in *input) observedID(name resource.Name) string {
	o, ok := in.observed[name]
	if !ok {
		return ""
	}
	id, _ := o.Resource.GetString("status.atProvider.id")
	return id
}

// observedExternalName is empty until the resource has an external name.
func (in *input) observedExternalName(name resource.Name) string {
	o, ok := in.observed[name]
	if !ok {
		return ""
	}
	return o.Resource.GetAnnotations()[externalNameAnnotation]
}
