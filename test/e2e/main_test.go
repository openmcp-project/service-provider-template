//go:generate opencontrolplane-gen
package e2e

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	"k8s.io/klog/v2"
	"sigs.k8s.io/e2e-framework/pkg/env"
	"sigs.k8s.io/e2e-framework/pkg/envconf"

	"github.com/openmcp-project/openmcp-testing/pkg/discovery"
	"github.com/openmcp-project/openmcp-testing/pkg/platformservices"
	"github.com/openmcp-project/openmcp-testing/pkg/providers"
	"github.com/openmcp-project/openmcp-testing/pkg/setup"
	"github.com/openmcp-project/openmcp-testing/pkg/setup/extensions"
	"github.com/openmcp-project/openmcp-testing/pkg/setup/extensions/fluxcd"

	// opencontrolplane-gen:replace github.com/openmcp-project/service-provider-template=MODULE
	apiv1alpha1 "github.com/openmcp-project/service-provider-template/api/v1alpha1"
)

const (
	sampleVersion  = "v1.0.0"
	sampleChartURL = "ghcr.io/openmcp-project/charts/sample:1.0.0"
)

var testenv env.Environment

func TestMain(m *testing.M) {
	initLogging()
	version := mustVersion()
	openmcp := setup.OpenMCPSetup{
		Namespace: "openmcp-system",
		Operator: setup.OpenMCPOperatorSetup{
			Name: "openmcp-operator",
			// renovate: datasource=docker depName=ghcr.io/openmcp-project/images/openmcp-operator
			Image:        "ghcr.io/openmcp-project/images/openmcp-operator:v1.4.6",
			Environment:  "debug",
			PlatformName: "platform",
		},
		ClusterProviders: []providers.ClusterProviderSetup{
			{
				Name: "kind",
				// renovate: datasource=docker depName=ghcr.io/openmcp-project/images/cluster-provider-kind
				Image: "ghcr.io/openmcp-project/images/cluster-provider-kind:v0.7.6",
			},
		},
		// opencontrolplane-gen:if WEBHOOK=true
		PlatformServices: []platformservices.PlatformServiceSetup{
			{
				Name: "gateway",
				// renovate: datasource=docker depName=ghcr.io/openmcp-project/images/platform-service-gateway
				Image:                     "ghcr.io/openmcp-project/images/platform-service-gateway:v0.2.9",
				PlatformServiceConfigsDir: "gateway",
			},
		},
		// opencontrolplane-gen:fi
		Discovery: []discovery.DiscoverySetup{
			{
				// opencontrolplane-gen:replace foo=PROVIDER_NAME
				Provider: "foo",
				Discoveries: map[string]discovery.DiscoveryEntry{
					// opencontrolplane-gen:replace Foo=KIND
					apiv1alpha1.DiscoveryIDFoo: {
						Components: []discovery.ComponentInput{{
							Version:        sampleVersion,
							ChartAccessURL: sampleChartURL,
						}},
					},
				},
			},
		},
		ServiceProviders: []providers.ServiceProviderSetup{
			{
				// opencontrolplane-gen:replace foo=PROVIDER_NAME
				Name: "foo",
				// opencontrolplane-gen:replace template=PROVIDER_NAME
				Image:              fmt.Sprintf("ghcr.io/openmcp-project/images/service-provider-template:%s", version),
				LoadImageToCluster: true,
			},
		},
		Extensions: []extensions.Extension{
			&fluxcd.FluxCD{},
		},
	}
	testenv = env.NewWithConfig(envconf.New().WithNamespace(openmcp.Namespace))
	openmcp.Bootstrap(testenv)
	os.Exit(testenv.Run(m))
}

func mustVersion() string {
	cmd := exec.Command("../../hack/common/get-version.sh")
	version, err := cmd.Output()
	if err != nil {
		panic(err)
	}
	return strings.TrimSpace(string(version))
}

func initLogging() {
	klog.InitFlags(nil)
	if err := flag.Set("v", "2"); err != nil {
		panic(err)
	}
	flag.Parse()
}
