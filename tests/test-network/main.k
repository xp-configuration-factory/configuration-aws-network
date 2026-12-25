import models.io.upbound.awsm.ec2.v1beta1 as ec2v1beta1
import models.io.upbound.awsm.ec2.v1beta2 as ec2v1beta2
import models.io.upbound.dev.meta.v1alpha1 as metav1alpha1
import models.io.upbound.platform.aws.v1alpha1 as platformawsv1alpha1
import expected

# A test of an XR that no example has, written as a plain dict: the typed model
# would fill in the defaults a test wants to leave to the XRD. It expects every
# composed resource in full, and no other.
_test = lambda name: str, parameters: {str:}, want: expected.Expected -> metav1alpha1.CompositionTest {
    metav1alpha1.CompositionTest{
        metadata.name: "test-network-" + name
        spec= {
            xr: {
                apiVersion = "aws.platform.upbound.io/v1alpha1"
                kind = "Network"
                metadata = {name = want.xrName, namespace = want.namespace}
                spec.parameters = parameters
            }
            assertResources: expected.resources(want)
            compositionPath: "apis/networks/composition.yaml"
            xrdPath: "apis/networks/definition.yaml"
            timeoutSeconds: 60
            validate: False
        }
    }
}
_allExternalNames = {
    vpc = "vpc-0a1"
    igw = "igw-0a2"
    rt = "rtb-0a3"
    route = "r-rtb-0a31080289494"
    sg = "sg-0a4"
    "sgr-postgres" = "sgrule-0a5"
    "sgr-mysql" = "sgrule-0a6"
    "subnet-us-west-2a-192-168-0-0-18-public" = "subnet-0b1"
    "subnet-us-west-2b-192-168-64-0-18-public" = "subnet-0b2"
    "subnet-us-west-2a-192-168-128-0-18-private" = "subnet-0b3"
    "subnet-us-west-2b-192-168-192-0-18-private" = "subnet-0b4"
    "rta-us-west-2a-192-168-0-0-18-public" = "rtbassoc-0c1"
    "rta-us-west-2b-192-168-64-0-18-public" = "rtbassoc-0c2"
    "rta-us-west-2a-192-168-128-0-18-private" = "rtbassoc-0c3"
    "rta-us-west-2b-192-168-192-0-18-private" = "rtbassoc-0c4"
}

_someExternalNames = {
    route = "r-rtb-0d11080289494"
    "subnet-us-west-2b-192-168-64-0-18-public" = "subnet-0d2"
    "rta-us-west-2a-192-168-128-0-18-private" = "rtbassoc-0d3"
}

_items = [
    metav1alpha1.CompositionTest{
        metadata.name: "test-network"
        spec= {
            assertResources: [
                {
                    apiVersion = "aws.platform.upbound.io/v1alpha1"
                    kind = "Network"
                    metadata = {
                        name = "configuration-aws-network"
                    }
                    spec = {
                        parameters = {
                            id = "configuration-aws-network"
                            region = "us-west-2"
                        }
                        # The resources below, and no other.
                        crossplane = {"(length(resourceRefs))" = 15}
                    }
                }
                ec2v1beta1.SecurityGroup{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "sg"
                        }
                        generateName = "configuration-aws-network-"
                        labels = {
                            "crossplane.io/composite" = "configuration-aws-network"
                            "networks.aws.platform.upbound.io/network-id" = "configuration-aws-network"
                        }
                    }
                    spec = {
                        forProvider = {
                            description = "Allow access to databases"
                            name = "platform-ref-aws-cluster"
                            region = "us-west-2"
                            tags = {
                                "upbound.io/ctp-id" = "configuration-aws-network"
                                "upbound.io/ctp-resource" = "sg"
                            }
                            vpcIdSelector = {
                                matchControllerRef = True
                            }
                        }
                        managementPolicies = [
                            "*"
                        ]
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                    }
                }
                ec2v1beta1.SecurityGroupRule{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "sgr-mysql"
                        }
                        generateName = "configuration-aws-network-"
                        labels = {
                            "crossplane.io/composite" = "configuration-aws-network"
                            "networks.aws.platform.upbound.io/network-id" = "configuration-aws-network"
                        }
                    }
                    spec = {
                        forProvider = {
                            cidrBlocks = [
                                "0.0.0.0/0"
                            ]
                            description = "Everywhere"
                            fromPort = 3306
                            $protocol = "tcp"
                            region = "us-west-2"
                            securityGroupIdSelector = {
                                matchControllerRef = True
                            }
                            toPort = 3306
                            $type = "ingress"
                        }
                        managementPolicies = [
                            "*"
                        ]
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                    }
                }
                ec2v1beta1.SecurityGroupRule{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "sgr-postgres"
                        }
                        generateName = "configuration-aws-network-"
                        labels = {
                            "crossplane.io/composite" = "configuration-aws-network"
                            "networks.aws.platform.upbound.io/network-id" = "configuration-aws-network"
                        }
                    }
                    spec = {
                        forProvider = {
                            cidrBlocks = [
                                "0.0.0.0/0"
                            ]
                            description = "Everywhere"
                            fromPort = 5432
                            $protocol = "tcp"
                            region = "us-west-2"
                            securityGroupIdSelector = {
                                matchControllerRef = True
                            }
                            toPort = 5432
                            $type = "ingress"
                        }
                        managementPolicies = [
                            "*"
                        ]
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                    }
                }
                ec2v1beta1.Subnet{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "subnet-us-west-2a-192-168-0-0-18-public"
                        }
                        generateName = "configuration-aws-network-"
                        labels = {
                            access = "public"
                            "crossplane.io/composite" = "configuration-aws-network"
                            "networks.aws.platform.upbound.io/network-id" = "configuration-aws-network"
                            zone = "us-west-2a"
                        }
                    }
                    spec = {
                        forProvider = {
                            availabilityZone = "us-west-2a"
                            cidrBlock = "192.168.0.0/18"
                            mapPublicIpOnLaunch = True
                            region = "us-west-2"
                            tags = {
                                "kubernetes.io/role/elb" = "1"
                                "networks.aws.platform.upbound.io/network-id" = "configuration-aws-network"
                                "upbound.io/ctp-id" = "configuration-aws-network"
                                "upbound.io/ctp-resource" = "subnet-us-west-2a-192-168-0-0-18-public"
                            }
                            vpcIdSelector = {
                                matchControllerRef = True
                            }
                        }
                        managementPolicies = [
                            "*"
                        ]
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                    }
                }
                ec2v1beta1.Subnet{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "subnet-us-west-2a-192-168-128-0-18-private"
                        }
                        generateName = "configuration-aws-network-"
                        labels = {
                            access = "private"
                            "crossplane.io/composite" = "configuration-aws-network"
                            "networks.aws.platform.upbound.io/network-id" = "configuration-aws-network"
                            zone = "us-west-2a"
                        }
                    }
                    spec = {
                        forProvider = {
                            availabilityZone = "us-west-2a"
                            cidrBlock = "192.168.128.0/18"
                            region = "us-west-2"
                            tags = {
                                "kubernetes.io/role/internal-elb" = "1"
                                "upbound.io/ctp-id" = "configuration-aws-network"
                                "upbound.io/ctp-resource" = "subnet-us-west-2a-192-168-128-0-18-private"
                            }
                            vpcIdSelector = {
                                matchControllerRef = True
                            }
                        }
                        managementPolicies = [
                            "*"
                        ]
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                    }
                }
                ec2v1beta1.Subnet{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "subnet-us-west-2b-192-168-192-0-18-private"
                        }
                        generateName = "configuration-aws-network-"
                        labels = {
                            access = "private"
                            "crossplane.io/composite" = "configuration-aws-network"
                            "networks.aws.platform.upbound.io/network-id" = "configuration-aws-network"
                            zone = "us-west-2b"
                        }
                    }
                    spec = {
                        forProvider = {
                            availabilityZone = "us-west-2b"
                            cidrBlock = "192.168.192.0/18"
                            region = "us-west-2"
                            tags = {
                                "kubernetes.io/role/internal-elb" = "1"
                                "upbound.io/ctp-id" = "configuration-aws-network"
                                "upbound.io/ctp-resource" = "subnet-us-west-2b-192-168-192-0-18-private"
                            }
                            vpcIdSelector = {
                                matchControllerRef = True
                            }
                        }
                        managementPolicies = [
                            "*"
                        ]
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                    }
                }
                ec2v1beta1.Subnet{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "subnet-us-west-2b-192-168-64-0-18-public"
                        }
                        generateName = "configuration-aws-network-"
                        labels = {
                            access = "public"
                            "crossplane.io/composite" = "configuration-aws-network"
                            "networks.aws.platform.upbound.io/network-id" = "configuration-aws-network"
                            zone = "us-west-2b"
                        }
                    }
                    spec = {
                        forProvider = {
                            availabilityZone = "us-west-2b"
                            cidrBlock = "192.168.64.0/18"
                            mapPublicIpOnLaunch = True
                            region = "us-west-2"
                            tags = {
                                "kubernetes.io/role/elb" = "1"
                                "networks.aws.platform.upbound.io/network-id" = "configuration-aws-network"
                                "upbound.io/ctp-id" = "configuration-aws-network"
                                "upbound.io/ctp-resource" = "subnet-us-west-2b-192-168-64-0-18-public"
                            }
                            vpcIdSelector = {
                                matchControllerRef = True
                            }
                        }
                        managementPolicies = [
                            "*"
                        ]
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                    }
                }
                ec2v1beta1.VPC{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "vpc"
                        }
                        generateName = "configuration-aws-network-"
                        labels = {
                            "crossplane.io/composite" = "configuration-aws-network"
                            "networks.aws.platform.upbound.io/network-id" = "configuration-aws-network"
                        }
                    }
                    spec = {
                        forProvider = {
                            cidrBlock = "192.168.0.0/16"
                            enableDnsHostnames = True
                            enableDnsSupport = True
                            region = "us-west-2"
                            tags = {
                                Name = "configuration-aws-network"
                                "upbound.io/ctp-id" = "configuration-aws-network"
                                "upbound.io/ctp-resource" = "vpc"
                            }
                        }
                        managementPolicies = [
                            "*"
                        ]
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                    }
                }
                ec2v1beta1.InternetGateway{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "igw"
                        }
                        generateName = "configuration-aws-network-"
                        labels = {
                            "crossplane.io/composite" = "configuration-aws-network"
                            "networks.aws.platform.upbound.io/network-id" = "configuration-aws-network"
                        }
                    }
                    spec = {
                        forProvider = {
                            region = "us-west-2"
                            tags = {
                                "upbound.io/ctp-id" = "configuration-aws-network"
                                "upbound.io/ctp-resource" = "igw"
                            }
                            vpcIdSelector = {
                                matchControllerRef = True
                            }
                        }
                        managementPolicies = [
                            "*"
                        ]
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                    }
                }
                ec2v1beta1.Route{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "route"
                        }
                        generateName = "configuration-aws-network-"
                        labels = {
                            "crossplane.io/composite" = "configuration-aws-network"
                            "networks.aws.platform.upbound.io/network-id" = "configuration-aws-network"
                        }
                    }
                    spec = {
                        forProvider = {
                            destinationCidrBlock = "0.0.0.0/0"
                            gatewayIdSelector = {
                                matchControllerRef = True
                            }
                            region = "us-west-2"
                            routeTableIdSelector = {
                                matchControllerRef = True
                            }
                        }
                        managementPolicies = [
                            "*"
                        ]
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                    }
                }
                ec2v1beta1.RouteTable{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "rt"
                        }
                        generateName = "configuration-aws-network-"
                        labels = {
                            "crossplane.io/composite" = "configuration-aws-network"
                            "networks.aws.platform.upbound.io/network-id" = "configuration-aws-network"
                        }
                    }
                    spec = {
                        forProvider = {
                            region = "us-west-2"
                            tags = {
                                "upbound.io/ctp-id" = "configuration-aws-network"
                                "upbound.io/ctp-resource" = "rt"
                            }
                            vpcIdSelector = {
                                matchControllerRef = True
                            }
                        }
                        managementPolicies = [
                            "*"
                        ]
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                    }
                }
                ec2v1beta1.RouteTableAssociation{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "rta-us-west-2a-192-168-0-0-18-public"
                        }
                        generateName = "configuration-aws-network-"
                        labels = {
                            "crossplane.io/composite" = "configuration-aws-network"
                            "networks.aws.platform.upbound.io/network-id" = "configuration-aws-network"
                        }
                    }
                    spec = {
                        forProvider = {
                            region = "us-west-2"
                            routeTableIdSelector = {
                                matchControllerRef = True
                            }
                            subnetIdSelector = {
                                matchControllerRef = True
                                matchLabels = {
                                    access = "public"
                                    zone = "us-west-2a"
                                }
                            }
                        }
                        managementPolicies = [
                            "*"
                        ]
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                    }
                }
                ec2v1beta1.RouteTableAssociation{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "rta-us-west-2a-192-168-128-0-18-private"
                        }
                        generateName = "configuration-aws-network-"
                        labels = {
                            "crossplane.io/composite" = "configuration-aws-network"
                            "networks.aws.platform.upbound.io/network-id" = "configuration-aws-network"
                        }
                    }
                    spec = {
                        forProvider = {
                            region = "us-west-2"
                            routeTableIdSelector = {
                                matchControllerRef = True
                            }
                            subnetIdSelector = {
                                matchControllerRef = True
                                matchLabels = {
                                    access = "private"
                                    zone = "us-west-2a"
                                }
                            }
                        }
                        managementPolicies = [
                            "*"
                        ]
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                    }
                }
                ec2v1beta1.RouteTableAssociation{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "rta-us-west-2b-192-168-192-0-18-private"
                        }
                        generateName = "configuration-aws-network-"
                        labels = {
                            "crossplane.io/composite" = "configuration-aws-network"
                            "networks.aws.platform.upbound.io/network-id" = "configuration-aws-network"
                        }
                    }
                    spec = {
                        forProvider = {
                            region = "us-west-2"
                            routeTableIdSelector = {
                                matchControllerRef = True
                            }
                            subnetIdSelector = {
                                matchControllerRef = True
                                matchLabels = {
                                    access = "private"
                                    zone = "us-west-2b"
                                }
                            }
                        }
                        managementPolicies = [
                            "*"
                        ]
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                    }
                }
                ec2v1beta1.RouteTableAssociation{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "rta-us-west-2b-192-168-64-0-18-public"
                        }
                        generateName = "configuration-aws-network-"
                        labels = {
                            "crossplane.io/composite" = "configuration-aws-network"
                            "networks.aws.platform.upbound.io/network-id" = "configuration-aws-network"
                        }
                    }
                    spec = {
                        forProvider = {
                            region = "us-west-2"
                            routeTableIdSelector = {
                                matchControllerRef = True
                            }
                            subnetIdSelector = {
                                matchControllerRef = True
                                matchLabels = {
                                    access = "public"
                                    zone = "us-west-2b"
                                }
                            }
                        }
                        managementPolicies = [
                            "*"
                        ]
                        providerConfigRef = {
                            kind = "ProviderConfig"
                            name = "default"
                        }
                    }
                }
            ]
            compositionPath: "apis/networks/composition.yaml"
            xrPath: "examples/networks/configuration-aws-network.yaml"
            xrdPath: "apis/networks/definition.yaml"
            timeoutSeconds: 60
            validate: False
        }
    }
    metav1alpha1.CompositionTest{
        metadata.name: "test-network-external-names"
        spec= {
            # An injected external-name makes Crossplane observe the existing AWS
            # object instead of creating a duplicate. AWS assigns VPC and subnet
            # ids, so a control plane with no prior state has no other way to
            # adopt them. Unlisted resources are unaffected.
            xr: platformawsv1alpha1.Network{
                metadata = {
                    name = "configuration-aws-network"
                    namespace = "network-team"
                }
                spec.parameters = {
                    id = "configuration-aws-network"
                    region = "us-west-2"
                    externalNames = {
                        vpc = "vpc-08a368fd767569aed"
                        igw = "igw-086295b0369e2ab86"
                    }
                }
            }
            assertResources: [
                ec2v1beta1.VPC{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "vpc"
                            "crossplane.io/external-name" = "vpc-08a368fd767569aed"
                        }
                    }
                    spec.forProvider.region = "us-west-2"
                }
                ec2v1beta1.InternetGateway{
                    metadata = {
                        annotations = {
                            "crossplane.io/composition-resource-name" = "igw"
                            "crossplane.io/external-name" = "igw-086295b0369e2ab86"
                        }
                    }
                    spec.forProvider.region = "us-west-2"
                }
            ]
            compositionPath: "apis/networks/composition.yaml"
            xrdPath: "apis/networks/definition.yaml"
            timeoutSeconds: 60
            validate: False
        }
    }
    # Only the required parameters: everything else is a default.
    _test("minimal", {
        id = "minimal-id"
        region = "eu-west-1"
    }, expected.Expected{
        xrName = "minimal"
        namespace = "default"
        id = "minimal-id"
        region = "eu-west-1"
        subnets = expected.defaultSubnets
    })
    # Every parameter at a value that is neither its default nor the example's,
    # with two subnets of one type in one zone.
    _test("parameters", {
        id = "payments-id"
        region = "eu-central-1"
        vpcCidrBlock = "10.20.0.0/16"
        providerConfigName = "network-admin"
        managementPolicies = ["Create", "Observe", "Update", "LateInitialize"]
        subnets = [
            {availabilityZone = "eu-central-1c", type = "private", cidrBlock = "10.20.32.0/20"}
            {availabilityZone = "eu-central-1a", type = "public", cidrBlock = "10.20.0.0/24"}
            {availabilityZone = "eu-central-1a", type = "public", cidrBlock = "10.20.1.0/24"}
            {availabilityZone = "eu-central-1a", type = "private", cidrBlock = "10.20.16.0/20"}
            {availabilityZone = "eu-central-1b", type = "public", cidrBlock = "10.20.2.0/25"}
        ]
    }, expected.Expected{
        xrName = "payments"
        namespace = "payments-team"
        id = "payments-id"
        region = "eu-central-1"
        vpcCidrBlock = "10.20.0.0/16"
        providerConfig = "network-admin"
        managementPolicies = ["Create", "Observe", "Update", "LateInitialize"]
        subnets = [
            {key = "eu-central-1c-10-20-32-0-20-private", zone = "eu-central-1c", cidr = "10.20.32.0/20", access = "private"}
            {key = "eu-central-1a-10-20-0-0-24-public", zone = "eu-central-1a", cidr = "10.20.0.0/24", access = "public"}
            {key = "eu-central-1a-10-20-1-0-24-public", zone = "eu-central-1a", cidr = "10.20.1.0/24", access = "public"}
            {key = "eu-central-1a-10-20-16-0-20-private", zone = "eu-central-1a", cidr = "10.20.16.0/20", access = "private"}
            {key = "eu-central-1b-10-20-2-0-25-public", zone = "eu-central-1b", cidr = "10.20.2.0/25", access = "public"}
        ]
    })
    # Subnets of one type only.
    _test("public-only", {
        id = "edge-id"
        region = "ap-southeast-2"
        subnets = [
            {availabilityZone = "ap-southeast-2b", type = "public", cidrBlock = "192.168.8.0/22"}
            {availabilityZone = "ap-southeast-2a", type = "public", cidrBlock = "192.168.4.0/22"}
            {availabilityZone = "ap-southeast-2c", type = "public", cidrBlock = "192.168.12.0/22"}
            {availabilityZone = "ap-southeast-2a", type = "public", cidrBlock = "192.168.0.0/22"}
        ]
    }, expected.Expected{
        xrName = "edge"
        namespace = "edge-team"
        id = "edge-id"
        region = "ap-southeast-2"
        subnets = [
            {key = "ap-southeast-2b-192-168-8-0-22-public", zone = "ap-southeast-2b", cidr = "192.168.8.0/22", access = "public"}
            {key = "ap-southeast-2a-192-168-4-0-22-public", zone = "ap-southeast-2a", cidr = "192.168.4.0/22", access = "public"}
            {key = "ap-southeast-2c-192-168-12-0-22-public", zone = "ap-southeast-2c", cidr = "192.168.12.0/22", access = "public"}
            {key = "ap-southeast-2a-192-168-0-0-22-public", zone = "ap-southeast-2a", cidr = "192.168.0.0/22", access = "public"}
        ]
    })
    _test("private-only", {
        id = "data-id"
        region = "us-east-1"
        subnets = [
            {availabilityZone = "us-east-1d", type = "private", cidrBlock = "192.168.16.0/21"}
            {availabilityZone = "us-east-1b", type = "private", cidrBlock = "192.168.24.0/21"}
            {availabilityZone = "us-east-1d", type = "private", cidrBlock = "192.168.32.0/21"}
            {availabilityZone = "us-east-1a", type = "private", cidrBlock = "192.168.40.0/21"}
        ]
    }, expected.Expected{
        xrName = "data"
        namespace = "data-team"
        id = "data-id"
        region = "us-east-1"
        subnets = [
            {key = "us-east-1d-192-168-16-0-21-private", zone = "us-east-1d", cidr = "192.168.16.0/21", access = "private"}
            {key = "us-east-1b-192-168-24-0-21-private", zone = "us-east-1b", cidr = "192.168.24.0/21", access = "private"}
            {key = "us-east-1d-192-168-32-0-21-private", zone = "us-east-1d", cidr = "192.168.32.0/21", access = "private"}
            {key = "us-east-1a-192-168-40-0-21-private", zone = "us-east-1a", cidr = "192.168.40.0/21", access = "private"}
        ]
    })
    # Fewer subnets than the XRD's default has: none of the default ones is added.
    _test("one-public-subnet", {
        id = "bastion-id"
        region = "ap-southeast-2"
        subnets = [
            {availabilityZone = "ap-southeast-2c", type = "public", cidrBlock = "192.168.48.0/22"}
        ]
    }, expected.Expected{
        xrName = "bastion"
        namespace = "bastion-team"
        id = "bastion-id"
        region = "ap-southeast-2"
        subnets = [
            {key = "ap-southeast-2c-192-168-48-0-22-public", zone = "ap-southeast-2c", cidr = "192.168.48.0/22", access = "public"}
        ]
    })
    _test("one-private-subnet", {
        id = "batch-id"
        region = "ca-central-1"
        subnets = [
            {availabilityZone = "ca-central-1b", type = "private", cidrBlock = "192.168.56.0/21"}
        ]
    }, expected.Expected{
        xrName = "batch"
        namespace = "batch-team"
        id = "batch-id"
        region = "ca-central-1"
        subnets = [
            {key = "ca-central-1b-192-168-56-0-21-private", zone = "ca-central-1b", cidr = "192.168.56.0/21", access = "private"}
        ]
    })
    # An empty list is a choice too, unlike a list that isn't set.
    _test("no-subnets", {
        id = "empty-id"
        region = "sa-east-1"
        subnets = []
    }, expected.Expected{
        xrName = "empty"
        namespace = "empty-team"
        id = "empty-id"
        region = "sa-east-1"
        subnets = []
    })
    # A subnet that omits its type has the one of the default subnet at its
    # position, here the third. The type is part of the subnet's name, so another
    # one would delete and create the subnet.
    _test("subnet-without-type", {
        id = "untyped-id"
        region = "eu-north-1"
        subnets = [
            {availabilityZone = "eu-north-1a", type = "public", cidrBlock = "192.168.64.0/22"}
            {availabilityZone = "eu-north-1b", type = "public", cidrBlock = "192.168.68.0/22"}
            {availabilityZone = "eu-north-1c", cidrBlock = "192.168.72.0/22"}
        ]
    }, expected.Expected{
        xrName = "untyped"
        namespace = "untyped-team"
        id = "untyped-id"
        region = "eu-north-1"
        subnets = [
            {key = "eu-north-1a-192-168-64-0-22-public", zone = "eu-north-1a", cidr = "192.168.64.0/22", access = "public"}
            {key = "eu-north-1b-192-168-68-0-22-public", zone = "eu-north-1b", cidr = "192.168.68.0/22", access = "public"}
            {key = "eu-north-1c-192-168-72-0-22-private", zone = "eu-north-1c", cidr = "192.168.72.0/22", access = "private"}
        ]
    })
    # Empty management policies mean the default, an empty provider config name
    # means no reference at all.
    _test("empty-management-policies", {
        id = "policies-id"
        region = "eu-west-3"
        managementPolicies = []
    }, expected.Expected{
        xrName = "policies"
        namespace = "default"
        id = "policies-id"
        region = "eu-west-3"
        managementPolicies = ["*"]
        subnets = expected.defaultSubnets
    })
    _test("empty-provider-config-name", {
        id = "provider-id"
        region = "eu-west-2"
        providerConfigName = ""
    }, expected.Expected{
        xrName = "provider"
        namespace = "default"
        id = "provider-id"
        region = "eu-west-2"
        providerConfig = None
        subnets = expected.defaultSubnets
    })
    # Every composed resource can be adopted, with or without tags.
    _test("external-names-all", {
        id = "adopted-id"
        region = "us-west-2"
        externalNames = _allExternalNames
    }, expected.Expected{
        xrName = "adopted"
        namespace = "default"
        id = "adopted-id"
        region = "us-west-2"
        externalNames = _allExternalNames
        subnets = expected.defaultSubnets
    })
    # Some are adopted: the others get no external name.
    _test("external-names-some", {
        id = "partly-adopted-id"
        region = "us-west-2"
        externalNames = _someExternalNames
    }, expected.Expected{
        xrName = "partly-adopted"
        namespace = "default"
        id = "partly-adopted-id"
        region = "us-west-2"
        externalNames = _someExternalNames
        subnets = expected.defaultSubnets
    })
]
items= _items
