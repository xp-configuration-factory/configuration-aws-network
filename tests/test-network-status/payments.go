package main

import (
	"k8s.io/utils/ptr"

	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

// paymentsXR has subnets that are neither sorted nor grouped by type: the status
// keeps this order.
func paymentsXR() platformawsv1alpha1.Network {
	return network("payments", ptr.To("payments-team"), platformawsv1alpha1.NetworkSpecParameters{
		ID:     ptr.To("payments-id"),
		Region: ptr.To("eu-central-1"),
		Subnets: &[]platformawsv1alpha1.NetworkSpecParametersSubnetsItem{
			subnet("eu-central-1c", "private", "10.20.32.0/20"),
			subnet("eu-central-1b", "public", "10.20.2.0/25"),
			subnet("eu-central-1a", "private", "10.20.16.0/20"),
			subnet("eu-central-1a", "public", "10.20.1.0/24"),
			subnet("eu-central-1a", "public", "10.20.0.0/24"),
		},
	})
}

// paymentsStatus expects the status on the XR. It is a map, not a model, for its
// expression keys.
func paymentsStatus(status map[string]any) map[string]any {
	return map[string]any{
		"apiVersion": "aws.platform.upbound.io/v1alpha1",
		"kind":       "Network",
		"metadata":   map[string]any{"name": "payments", "namespace": "payments-team"},
		"status":     status,
	}
}

// observed is a resource of the payments XR that exists and is ready.
type observed struct {
	kind         string
	resourceName string
	externalName *string // nil leaves out the annotation
	id           string  // what status.atProvider reports; empty leaves it out
}

// created is an observed resource that has its external name and its ID.
func created(kind, resourceName, id string) map[string]any {
	return observed{kind: kind, resourceName: resourceName, externalName: ptr.To(id), id: id}.resource()
}

func (o observed) resource() map[string]any {
	annotations := map[string]any{"crossplane.io/composition-resource-name": o.resourceName}
	if o.externalName != nil {
		annotations["crossplane.io/external-name"] = *o.externalName
	}
	status := map[string]any{"conditions": []any{
		condition("Ready", "Available"),
		condition("Synced", "ReconcileSuccess"),
	}}
	if o.id != "" {
		status["atProvider"] = map[string]any{"id": o.id}
	}
	return map[string]any{
		"apiVersion": "ec2.aws.m.upbound.io/v1beta1",
		"kind":       o.kind,
		"metadata": map[string]any{
			"name":        "payments-" + o.resourceName,
			"namespace":   "payments-team",
			"annotations": annotations,
		},
		"spec":   map[string]any{"forProvider": map[string]any{"region": "eu-central-1"}},
		"status": status,
	}
}

func condition(conditionType, reason string) map[string]any {
	return map[string]any{
		"type":               conditionType,
		"status":             "True",
		"reason":             reason,
		"lastTransitionTime": "2026-01-01T00:00:00Z",
	}
}
