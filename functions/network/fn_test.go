package main

import (
	"context"
	"encoding/json"
	"maps"
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"github.com/crossplane/function-sdk-go/logging"
	fnv1 "github.com/crossplane/function-sdk-go/proto/v1"
	"github.com/crossplane/function-sdk-go/resource"
)

func mustStruct(t *testing.T, v any) *fnv1.Resource {
	t.Helper()
	bs, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return &fnv1.Resource{Resource: resource.MustStructJSON(string(bs))}
}

// requestFor is a request for a Network with this spec, in the namespace team-a.
func requestFor(t *testing.T, spec map[string]any) *fnv1.RunFunctionRequest {
	t.Helper()
	return &fnv1.RunFunctionRequest{Observed: &fnv1.State{Composite: mustStruct(t, map[string]any{
		"apiVersion": "aws.platform.upbound.io/v1alpha1",
		"kind":       "Network",
		"metadata":   map[string]any{"name": "payments", "namespace": "team-a"},
		"spec":       spec,
	})}}
}

// withParameters is a spec with the required parameters and these.
func withParameters(parameters map[string]any) map[string]any {
	p := map[string]any{"id": "shop", "region": "eu-central-1"}
	maps.Copy(p, parameters)
	return map[string]any{"parameters": p}
}

func withSubnets(entries ...any) map[string]any {
	return withParameters(map[string]any{"subnets": append([]any{}, entries...)}) // none is an empty list, not null
}

// entry is an entry of spec.parameters.subnets; an empty value is omitted.
func entry(zone, cidrBlock, subnetType string) map[string]any {
	e := map[string]any{}
	for k, v := range map[string]string{"availabilityZone": zone, "cidrBlock": cidrBlock, "type": subnetType} {
		if v != "" {
			e[k] = v
		}
	}
	return e
}

func run(t *testing.T, req *fnv1.RunFunctionRequest) *fnv1.RunFunctionResponse {
	t.Helper()
	rsp, err := (&Function{log: logging.NewNopLogger()}).RunFunction(context.Background(), req)
	if err != nil {
		t.Fatal(err)
	}
	return rsp
}

// succeed runs the function and fails on any result: it has nothing to report.
func succeed(t *testing.T, req *fnv1.RunFunctionRequest) *fnv1.RunFunctionResponse {
	t.Helper()
	rsp := run(t, req)
	if r := rsp.GetResults(); len(r) != 0 {
		t.Fatalf("results: %v", r)
	}
	return rsp
}

func statusIn(rsp *fnv1.RunFunctionResponse) any {
	return rsp.GetDesired().GetComposite().GetResource().AsMap()["status"]
}

// fixedNames are the resources that every Network has.
var fixedNames = []string{"vpc", "igw", "rt", "route", "sg", "sgr-postgres", "sgr-mysql"}

// The names are the identity of a live network: another one deletes and creates
// the resource.
func TestCompositionResourceNames(t *testing.T) {
	first := []any{
		entry("eu-central-1a", "10.0.0.0/24", "private"),
		entry("eu-central-1a", "10.0.1.0/24", "private"),
		entry("eu-central-1a", "10.0.2.0/24", "public"),
		entry("eu-central-1a", "10.0.3.0/24", "public"),
	}
	firstNames := []string{
		"eu-central-1a-10-0-0-0-24-private", "eu-central-1a-10-0-1-0-24-private",
		"eu-central-1a-10-0-2-0-24-public", "eu-central-1a-10-0-3-0-24-public",
	}
	defaults := []string{
		"us-west-2a-192-168-0-0-18-public", "us-west-2b-192-168-64-0-18-public",
		"us-west-2a-192-168-128-0-18-private", "us-west-2b-192-168-192-0-18-private",
	}
	cases := map[string]struct {
		spec map[string]any
		want []string // the suffixes of the subnets' names
	}{
		"NotSet": {withParameters(nil), defaults},
		"Null":   {withParameters(map[string]any{"subnets": nil}), defaults},
		"Empty":  {withSubnets(), nil},
		"One":    {withSubnets(entry("eu-central-1c", "10.0.0.0/24", "private")), []string{"eu-central-1c-10-0-0-0-24-private"}},
		// An omitted field is the one of the default subnet at the same position.
		"OmittedFields": {
			withSubnets(entry("", "10.0.0.0/24", "private"), entry("eu-central-1b", "", "private"), entry("eu-central-1c", "10.0.2.0/24", ""), entry("", "", "")),
			[]string{"us-west-2a-10-0-0-0-24-private", "eu-central-1b-192-168-64-0-18-private", "eu-central-1c-10-0-2-0-24-private", "us-west-2b-192-168-192-0-18-private"},
		},
		// From the fifth subnet on there is no default.
		"FifthWithoutZone": {withSubnets(append(slices.Clone(first), entry("", "10.0.4.0/24", "private"))...), append(slices.Clone(firstNames), "Undefined-10-0-4-0-24-private")},
		"FifthWithoutCIDR": {withSubnets(append(slices.Clone(first), entry("eu-central-1b", "", "private"))...), append(slices.Clone(firstNames), "eu-central-1b--private")},
		"FifthWithoutType": {withSubnets(append(slices.Clone(first), entry("eu-central-1b", "10.0.4.0/24", ""))...), append(slices.Clone(firstNames), "eu-central-1b-10-0-4-0-24-Undefined")},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			want := slices.Clone(fixedNames)
			for _, s := range tc.want {
				want = append(want, "subnet-"+s, "rta-"+s)
			}
			slices.Sort(want)
			resources := succeed(t, requestFor(t, tc.spec)).GetDesired().GetResources()
			if diff := cmp.Diff(want, slices.Sorted(maps.Keys(resources))); diff != "" {
				t.Errorf("composed resources (-want +got):\n%s", diff)
			}
			for n, r := range resources {
				if r.GetReady() != fnv1.Ready_READY_UNSPECIFIED {
					t.Errorf("%s: ready is set, but function-auto-ready judges it", n)
				}
			}
		})
	}
}

// A subnet without a type is labelled and tagged like a public one, but assigns
// no public addresses. One without a zone has no zone label to be selected by.
func TestSubnetWithoutTypeOrZone(t *testing.T) {
	first := []any{entry("a", "1", "public"), entry("a", "2", "public"), entry("a", "3", "public"), entry("a", "4", "public")}
	cases := map[string]struct {
		entry           map[string]any
		suffix          string
		wantLabels      map[string]any
		wantForProvider map[string]any
	}{
		"NoType": {
			entry("eu-central-1b", "10.0.4.0/24", ""), "eu-central-1b-10-0-4-0-24-Undefined",
			map[string]any{"access": "public", "zone": "eu-central-1b"},
			map[string]any{"availabilityZone": "eu-central-1b", "cidrBlock": "10.0.4.0/24"},
		},
		"NoZone": {
			entry("", "10.0.4.0/24", "public"), "Undefined-10-0-4-0-24-public",
			map[string]any{"access": "public"},
			map[string]any{"cidrBlock": "10.0.4.0/24", "mapPublicIpOnLaunch": true},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			resources := succeed(t, requestFor(t, withSubnets(append(slices.Clone(first), tc.entry)...))).GetDesired().GetResources()

			association := resources["rta-"+tc.suffix].GetResource().AsMap()["spec"].(map[string]any)["forProvider"].(map[string]any)
			if diff := cmp.Diff(map[string]any{"matchControllerRef": true, "matchLabels": tc.wantLabels}, association["subnetIdSelector"]); diff != "" {
				t.Errorf("the association's subnetIdSelector (-want +got):\n%s", diff)
			}

			subnet := resources["subnet-"+tc.suffix].GetResource().AsMap()
			wantLabels := map[string]any{"networks.aws.platform.upbound.io/network-id": "shop"}
			maps.Copy(wantLabels, tc.wantLabels)
			if diff := cmp.Diff(map[string]any{"labels": wantLabels}, subnet["metadata"]); diff != "" {
				t.Errorf("the subnet's metadata (-want +got):\n%s", diff)
			}
			want := map[string]any{
				"region":        "eu-central-1",
				"vpcIdSelector": map[string]any{"matchControllerRef": true},
				"tags": map[string]any{
					"kubernetes.io/role/elb":                      "1",
					"networks.aws.platform.upbound.io/network-id": "shop",
					"upbound.io/ctp-id":                           "shop",
					"upbound.io/ctp-resource":                     "subnet-" + tc.suffix,
				},
			}
			maps.Copy(want, tc.wantForProvider)
			if diff := cmp.Diff(want, subnet["spec"].(map[string]any)["forProvider"]); diff != "" {
				t.Errorf("the subnet's forProvider (-want +got):\n%s", diff)
			}
		})
	}
}

func TestInvalidParameters(t *testing.T) {
	one := entry("eu-central-1c", "10.0.0.0/24", "private")
	cases := map[string]struct {
		spec map[string]any
		want string
	}{
		"NoParameters": {map[string]any{}, "required but not set: spec.parameters.id, spec.parameters.region"},
		"NoRegion":     {map[string]any{"parameters": map[string]any{"id": "shop"}}, "required but not set: spec.parameters.region"},
		"UnknownExternalNames": {
			withParameters(map[string]any{
				"subnets":       []any{one},
				"externalNames": map[string]any{"vpc": "vpc-1", "nat": "nat-1", "eip": "eip-1"},
			}),
			"spec.parameters.externalNames has unknown key(s) [eip nat]; valid keys for this Network are " +
				"[vpc igw rt route sg sgr-postgres sgr-mysql subnet-eu-central-1c-10-0-0-0-24-private rta-eu-central-1c-10-0-0-0-24-private]",
		},
		"SameSubnetTwice": {
			withSubnets(one, entry("eu-central-1c", "10.0.1.0/24", "private"), one),
			"spec.parameters.subnets[2] has the zone, CIDR block and type of subnets[0]",
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			rsp := run(t, requestFor(t, tc.spec))
			var fatals []string
			for _, r := range rsp.GetResults() {
				if r.GetSeverity() == fnv1.Severity_SEVERITY_FATAL {
					fatals = append(fatals, r.GetMessage())
				}
			}
			if diff := cmp.Diff([]string{tc.want}, fatals); diff != "" {
				t.Errorf("fatal results (-want +got):\n%s", diff)
			}
			if n := len(rsp.GetDesired().GetResources()); n != 0 {
				t.Errorf("desired resources: want none, got %d", n)
			}
		})
	}
}

// A subnet is reported by its external name, in the order of the spec. One
// without a type is in neither of the lists by type.
func TestStatus(t *testing.T) {
	entries := []any{
		entry("eu-central-1b", "10.0.0.0/24", "private"),
		entry("eu-central-1a", "10.0.1.0/24", "public"),
		entry("eu-central-1a", "10.0.2.0/24", "private"),
		entry("eu-central-1a", "10.0.3.0/24", "public"),
		entry("eu-central-1a", "10.0.4.0/24", ""),
	}
	named := func(name string) *fnv1.Resource {
		return mustStruct(t, map[string]any{"metadata": map[string]any{"annotations": map[string]any{"crossplane.io/external-name": name}}})
	}
	reported := func(id string) *fnv1.Resource {
		return mustStruct(t, map[string]any{"status": map[string]any{"atProvider": map[string]any{"id": id}}})
	}
	cases := map[string]struct {
		observed map[string]*fnv1.Resource
		want     map[string]any
	}{
		"Nothing": {nil, map[string]any{
			"subnetIds": []any{}, "publicSubnetIds": []any{}, "privateSubnetIds": []any{}, "securityGroupIds": []any{""},
		}},
		// The VPC and the security group have an external name before AWS reports them.
		"Partly": {
			map[string]*fnv1.Resource{
				"vpc": named("vpc-1"),
				"sg":  named("sg-1"),
				"subnet-eu-central-1a-10-0-1-0-24-public":  named(""),
				"subnet-eu-central-1a-10-0-2-0-24-private": reported("subnet-3"),
				"subnet-eu-central-1a-10-0-3-0-24-public":  named("subnet-4"),
			},
			map[string]any{
				"subnetIds": []any{"subnet-4"}, "publicSubnetIds": []any{"subnet-4"}, "privateSubnetIds": []any{}, "securityGroupIds": []any{""},
			},
		},
		"Everything": {
			map[string]*fnv1.Resource{
				"vpc": reported("vpc-1"),
				"sg":  reported("sg-1"),
				"subnet-eu-central-1b-10-0-0-0-24-private":   named("subnet-9"),
				"subnet-eu-central-1a-10-0-1-0-24-public":    named("subnet-8"),
				"subnet-eu-central-1a-10-0-2-0-24-private":   named("subnet-7"),
				"subnet-eu-central-1a-10-0-3-0-24-public":    named("subnet-6"),
				"subnet-eu-central-1a-10-0-4-0-24-Undefined": named("subnet-5"),
			},
			map[string]any{
				"vpcId":            "vpc-1",
				"subnetIds":        []any{"subnet-9", "subnet-8", "subnet-7", "subnet-6", "subnet-5"},
				"publicSubnetIds":  []any{"subnet-8", "subnet-6"},
				"privateSubnetIds": []any{"subnet-9", "subnet-7"},
				"securityGroupIds": []any{"sg-1"},
			},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			req := requestFor(t, withSubnets(entries...))
			req.Observed.Resources = tc.observed
			if diff := cmp.Diff(tc.want, statusIn(succeed(t, req))); diff != "" {
				t.Errorf("status (-want +got):\n%s", diff)
			}
		})
	}
}

// What earlier pipeline steps desire stays.
func TestKeepsTheDesiredStateOfEarlierSteps(t *testing.T) {
	req := requestFor(t, withSubnets())
	req.Desired = &fnv1.State{
		Composite: mustStruct(t, map[string]any{"status": map[string]any{"earlier": "step"}}),
		Resources: map[string]*fnv1.Resource{"earlier": mustStruct(t, map[string]any{"apiVersion": "v1", "kind": "ConfigMap"})},
	}
	rsp := succeed(t, req)
	want := slices.Sorted(slices.Values(append(slices.Clone(fixedNames), "earlier")))
	if diff := cmp.Diff(want, slices.Sorted(maps.Keys(rsp.GetDesired().GetResources()))); diff != "" {
		t.Errorf("desired resources (-want +got):\n%s", diff)
	}
	status, _ := statusIn(rsp).(map[string]any)
	if status["earlier"] != "step" || status["securityGroupIds"] == nil {
		t.Errorf("status: want the earlier field and the function's own, got %v", status)
	}
}

func TestTwoComponentsBuildTheSameResource(t *testing.T) {
	in, err := newInput(requestFor(t, withParameters(nil)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := compose(in, []component{vpc{}, vpc{}}, nil); err == nil {
		t.Error("want an error, got none")
	}
}
