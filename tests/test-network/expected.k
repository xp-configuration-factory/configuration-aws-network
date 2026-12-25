"""
What a Network composes: every resource, with exactly the fields, tags, labels
and annotations it carries. `resources` takes the expected values as literals,
so a test never derives them from the XR it renders.
"""

schema Subnet:
    """A subnet; `key` is how it appears in the names of its two resources."""
    key: str
    zone: str
    cidr: str
    access: "public" | "private"

schema Expected:
    """The values the composed resources of one Network are expected to carry."""
    xrName: str
    namespace: str
    id: str
    region: str
    vpcCidrBlock: str = "192.168.0.0/16"
    managementPolicies: [str] = ["*"]
    # The name of the ProviderConfig; None expects no providerConfigRef.
    providerConfig?: str = "default"
    # By composition resource name; a resource not listed expects no external name.
    externalNames: {str:str} = {}
    subnets: [Subnet]

# The subnets of a Network that doesn't set any.
defaultSubnets: [Subnet] = [
    Subnet {key = "us-west-2a-192-168-0-0-18-public", zone = "us-west-2a", cidr = "192.168.0.0/18", access = "public"}
    Subnet {key = "us-west-2b-192-168-64-0-18-public", zone = "us-west-2b", cidr = "192.168.64.0/18", access = "public"}
    Subnet {key = "us-west-2a-192-168-128-0-18-private", zone = "us-west-2a", cidr = "192.168.128.0/18", access = "private"}
    Subnet {key = "us-west-2b-192-168-192-0-18-private", zone = "us-west-2b", cidr = "192.168.192.0/18", access = "private"}
]

# Assertions match maps as subsets; the expression key also refuses a key the
# expectation doesn't name.
_exact = lambda m: {str:} -> {str:} {
    m | {"(sort(keys(@)))" = sorted([k for k in m])}
}

_controllerRef = _exact({matchControllerRef = True})

_composed = lambda e: Expected, resourceKind: str, resourceName: str, extraLabels: {str:}, fields: {str:} -> {str:} {
    _annotations = {
        "crossplane.io/composition-resource-name" = resourceName
        if resourceName in e.externalNames:
            "crossplane.io/external-name" = e.externalNames[resourceName]
    }
    {
        apiVersion = "ec2.aws.m.upbound.io/v1beta1"
        kind = resourceKind
        metadata = {
            namespace = e.namespace
            annotations = _annotations
            # Beside the annotations, not among them: a key there would switch
            # off matching the resource by its annotations.
            "(sort(keys(annotations)))" = sorted([k for k in _annotations])
            # The function names no resource; Crossplane generates every name.
            "(regex_match('^${e.xrName}-[0-9a-f]+$', name))" = True
            labels = _exact({
                "crossplane.io/composite" = e.xrName
                "networks.aws.platform.upbound.io/network-id" = e.id
            } | extraLabels)
        }
        spec = _exact({
            managementPolicies = e.managementPolicies
            if e.providerConfig:
                providerConfigRef = _exact({kind = "ProviderConfig", name = e.providerConfig})
            forProvider = _exact({region = e.region} | fields)
        })
    }
}

_tags = lambda e: Expected, resourceName: str, extraTags: {str:} -> {str:} {
    _exact({
        "upbound.io/ctp-id" = e.id
        "upbound.io/ctp-resource" = resourceName
    } | extraTags)
}

_ingress = lambda port: int -> {str:} {
    {
        cidrBlocks = ["0.0.0.0/0"]
        description = "Everywhere"
        fromPort = port
        toPort = port
        "protocol" = "tcp"
        "type" = "ingress"
        securityGroupIdSelector = _controllerRef
    }
}

_subnet = lambda e: Expected, s: Subnet -> {str:} {
    _name = "subnet-" + s.key
    _composed(e, "Subnet", _name, {access = s.access, zone = s.zone}, {
        availabilityZone = s.zone
        cidrBlock = s.cidr
        vpcIdSelector = _controllerRef
        if s.access == "public":
            mapPublicIpOnLaunch = True
            tags = _tags(e, _name, {
                "kubernetes.io/role/elb" = "1"
                "networks.aws.platform.upbound.io/network-id" = e.id
            })
        else:
            tags = _tags(e, _name, {"kubernetes.io/role/internal-elb" = "1"})
    })
}

_association = lambda e: Expected, s: Subnet -> {str:} {
    _composed(e, "RouteTableAssociation", "rta-" + s.key, {}, {
        routeTableIdSelector = _controllerRef
        subnetIdSelector = _exact({
            matchControllerRef = True
            matchLabels = _exact({access = s.access, zone = s.zone})
        })
    })
}

resources = lambda e: Expected -> [{str:}] {
    """The composed resources, and the composite that counts them: no other one is composed."""
    _resources = [
        _composed(e, "VPC", "vpc", {}, {
            cidrBlock = e.vpcCidrBlock
            enableDnsHostnames = True
            enableDnsSupport = True
            tags = _tags(e, "vpc", {Name = e.xrName})
        })
        _composed(e, "InternetGateway", "igw", {}, {
            vpcIdSelector = _controllerRef
            tags = _tags(e, "igw", {})
        })
        _composed(e, "RouteTable", "rt", {}, {
            vpcIdSelector = _controllerRef
            tags = _tags(e, "rt", {})
        })
        _composed(e, "Route", "route", {}, {
            destinationCidrBlock = "0.0.0.0/0"
            gatewayIdSelector = _controllerRef
            routeTableIdSelector = _controllerRef
        })
        _composed(e, "SecurityGroup", "sg", {}, {
            description = "Allow access to databases"
            name = "platform-ref-aws-cluster"
            vpcIdSelector = _controllerRef
            tags = _tags(e, "sg", {})
        })
        _composed(e, "SecurityGroupRule", "sgr-postgres", {}, _ingress(5432))
        _composed(e, "SecurityGroupRule", "sgr-mysql", {}, _ingress(3306))
    ] + [_subnet(e, s) for s in e.subnets] + [_association(e, s) for s in e.subnets]
    [
        {
            apiVersion = "aws.platform.upbound.io/v1alpha1"
            kind = "Network"
            metadata = {name = e.xrName, namespace = e.namespace}
            spec.crossplane = {"(length(resourceRefs))" = len(_resources)}
        }
    ] + _resources
}
