package main

// statusOf is the XR's status by field path. Other configurations read the IDs
// from it. The subnets are in the order of spec.parameters.subnets, without the
// ones that have no ID yet. securityGroupIds always has one entry, which is
// empty until the group exists.
func statusOf(in *input) map[string]any {
	all, public, private := []string{}, []string{}, []string{}
	for _, s := range in.subnets {
		id := in.observedExternalName(s.key())
		if id == "" {
			continue
		}
		all = append(all, id)
		if s.isPublic() {
			public = append(public, id)
		}
		if s.isPrivate() {
			private = append(private, id)
		}
	}
	status := map[string]any{
		"status.subnetIds":        all,
		"status.publicSubnetIds":  public,
		"status.privateSubnetIds": private,
		"status.securityGroupIds": []string{in.observedID(keySecurityGroup)},
	}
	if id := in.observedID(keyVPC); id != "" {
		status["status.vpcId"] = id
	}
	return status
}
