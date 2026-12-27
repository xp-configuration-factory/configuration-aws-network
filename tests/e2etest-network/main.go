// Package main generates the E2ETest for the Network composition: apply a
// Network, wait for Ready, delete everything. The ProviderConfig authenticates
// by web identity; the output holds no secret.
package main

import (
	"encoding/json"
	"fmt"
	"os"

	"k8s.io/utils/ptr"
	"sigs.k8s.io/yaml"

	apiextensionsv1alpha1 "dev.upbound.io/models/io/crossplane/apiextensions/v1alpha1"
	metav1 "dev.upbound.io/models/io/k8s/meta/v1"
	metav1alpha1 "dev.upbound.io/models/io/upbound/dev/meta/v1alpha1"
	awsv1beta1 "dev.upbound.io/models/io/upbound/m/aws/v1beta1"
	platformawsv1alpha1 "dev.upbound.io/models/io/upbound/platform/aws/v1alpha1"
)

func main() {
	test := metav1alpha1.E2ETest{
		APIVersion: ptr.To(metav1alpha1.E2ETestAPIVersionmetaDevUpboundIoV1Alpha1),
		Kind:       ptr.To(metav1alpha1.E2ETestKindE2ETest),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To("e2e-test-network")},
		Spec: &metav1alpha1.E2ETestSpec{
			Crossplane: &metav1alpha1.E2ETestSpecCrossplane{
				AutoUpgrade: &metav1alpha1.E2ETestSpecCrossplaneAutoUpgrade{
					Channel: ptr.To(metav1alpha1.E2ETestSpecCrossplaneAutoUpgradeChannelNone),
				},
				State:   ptr.To(metav1alpha1.E2ETestSpecCrossplaneStateRunning),
				Version: ptr.To("2.5.0-up.2"),
			},
			DefaultConditions:     &[]string{"Ready"},
			InitResources:         &[]metav1alpha1.E2ETestSpecInitResourcesItem{toMap(activationPolicy())},
			Manifests:             &[]metav1alpha1.E2ETestSpecManifestsItem{toMap(network())},
			ExtraResources:        &[]metav1alpha1.E2ETestSpecExtraResourcesItem{toMap(providerConfig())},
			SkipDelete:            ptr.To(false),
			SetupTimeoutSeconds:   ptr.To(600),
			TimeoutSeconds:        ptr.To(4500),
			CleanupTimeoutSeconds: ptr.To(600),
		},
	}
	out, err := yaml.Marshal(map[string]any{"items": []any{test}})
	if err != nil {
		fmt.Fprintf(os.Stderr, "encoding YAML: %v\n", err)
		os.Exit(1)
	}
	fmt.Print(string(out))
}

// activationPolicy disables the default ManagedResourceActivationPolicy, to
// enable only the required CRDs via the configuration's own.
func activationPolicy() apiextensionsv1alpha1.ManagedResourceActivationPolicy {
	return apiextensionsv1alpha1.ManagedResourceActivationPolicy{
		APIVersion: ptr.To(apiextensionsv1alpha1.ManagedResourceActivationPolicyAPIVersionapiextensionsCrossplaneIoV1Alpha1),
		Kind:       ptr.To(apiextensionsv1alpha1.ManagedResourceActivationPolicyKindManagedResourceActivationPolicy),
		Metadata:   &metav1.ObjectMeta{Name: ptr.To("default")},
		Spec:       &apiextensionsv1alpha1.ManagedResourceActivationPolicySpec{Activate: &[]string{""}},
	}
}

func network() platformawsv1alpha1.Network {
	return platformawsv1alpha1.Network{
		APIVersion: ptr.To(platformawsv1alpha1.NetworkAPIVersionawsPlatformUpboundIoV1Alpha1),
		Kind:       ptr.To(platformawsv1alpha1.NetworkKindNetwork),
		Metadata: &metav1.ObjectMeta{
			Name:      ptr.To("configuration-aws-network"),
			Namespace: ptr.To("default"),
		},
		Spec: &platformawsv1alpha1.NetworkSpec{
			Parameters: &platformawsv1alpha1.NetworkSpecParameters{
				ID:                 ptr.To("configuration-aws-network"),
				Region:             ptr.To("us-west-2"),
				ManagementPolicies: &[]platformawsv1alpha1.NetworkSpecParametersManagementPoliciesItem{"*"},
				ProviderConfigName: ptr.To("default"),
				VpcCidrBlock:       ptr.To("192.168.0.0/16"),
				Subnets: &[]platformawsv1alpha1.NetworkSpecParametersSubnetsItem{
					subnet("us-west-2a", platformawsv1alpha1.NetworkSpecParametersSubnetsItemTypepublic, "192.168.0.0/18"),
					subnet("us-west-2b", platformawsv1alpha1.NetworkSpecParametersSubnetsItemTypepublic, "192.168.64.0/18"),
					subnet("us-west-2a", platformawsv1alpha1.NetworkSpecParametersSubnetsItemTypeprivate, "192.168.128.0/18"),
					subnet("us-west-2b", platformawsv1alpha1.NetworkSpecParametersSubnetsItemTypeprivate, "192.168.192.0/18"),
				},
			},
		},
	}
}

func subnet(zone string, access platformawsv1alpha1.NetworkSpecParametersSubnetsItemType, cidr string) platformawsv1alpha1.NetworkSpecParametersSubnetsItem {
	return platformawsv1alpha1.NetworkSpecParametersSubnetsItem{
		AvailabilityZone: ptr.To(zone),
		CidrBlock:        ptr.To(cidr),
		Type:             ptr.To(access),
	}
}

func providerConfig() awsv1beta1.ProviderConfig {
	return awsv1beta1.ProviderConfig{
		APIVersion: ptr.To(awsv1beta1.ProviderConfigAPIVersionawsMUpboundIoV1Beta1),
		Kind:       ptr.To(awsv1beta1.ProviderConfigKindProviderConfig),
		Metadata: &metav1.ObjectMeta{
			Name:      ptr.To("default"),
			Namespace: ptr.To("default"),
		},
		Spec: &awsv1beta1.ProviderConfigSpec{
			Credentials: &awsv1beta1.ProviderConfigSpecCredentials{
				Source: ptr.To(awsv1beta1.ProviderConfigSpecCredentialsSourceUpbound),
				Upbound: &awsv1beta1.ProviderConfigSpecCredentialsUpbound{
					WebIdentity: &awsv1beta1.ProviderConfigSpecCredentialsUpboundWebIdentity{
						RoleARN: ptr.To("arn:aws:iam::609897127049:role/solutions-e2e-provider-aws"),
					},
				},
			},
		},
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
