// Package main generates the composition tests of the Network's composed
// resources. The tests of its status are in tests/test-network-status.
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

const exampleXRPath = "examples/networks/configuration-aws-network.yaml"

func main() {
	var tests []metav1alpha1.CompositionTest
	for _, c := range testCases() {
		tests = append(tests, c.compositionTest())
	}
	out, err := yaml.Marshal(map[string]any{"items": tests})
	if err != nil {
		fmt.Fprintf(os.Stderr, "encoding YAML: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(string(out))
}

// A testCase renders an XR and expects every composed resource in full, and no
// other.
type testCase struct {
	name string
	// parameters of the XR; nil renders the shipped example. A field left out
	// here is left to the XRD's default.
	parameters *platformawsv1alpha1.NetworkSpecParameters
	want       network
}

func (c testCase) compositionTest() metav1alpha1.CompositionTest {
	spec := &metav1alpha1.CompositionTestSpec{
		AssertResources: ptr.To(c.want.resources()),
		CompositionPath: ptr.To("apis/networks/composition.yaml"),
		XrdPath:         ptr.To("apis/networks/definition.yaml"),
		TimeoutSeconds:  ptr.To(60),
		Validate:        ptr.To(false),
	}
	if c.parameters == nil {
		spec.XrPath = ptr.To(exampleXRPath)
	} else {
		spec.Xr = ptr.To(toMap(platformawsv1alpha1.Network{
			APIVersion: ptr.To(platformawsv1alpha1.NetworkAPIVersionawsPlatformUpboundIoV1Alpha1),
			Kind:       ptr.To(platformawsv1alpha1.NetworkKindNetwork),
			Metadata:   &metav1.ObjectMeta{Name: ptr.To(c.want.xrName), Namespace: ptr.To(c.want.namespace)},
			Spec:       &platformawsv1alpha1.NetworkSpec{Parameters: c.parameters},
		}))
	}
	return metav1alpha1.CompositionTest{
		APIVersion: ptr.To(metav1alpha1.CompositionTestAPIVersionmetaDevUpboundIoV1Alpha1),
		Kind:       ptr.To(metav1alpha1.CompositionTestKindCompositionTest),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To(c.name)},
		Spec:       spec,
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
