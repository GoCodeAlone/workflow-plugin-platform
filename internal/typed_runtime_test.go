package internal

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	goplugin "github.com/GoCodeAlone/go-plugin"
	platformv1 "github.com/GoCodeAlone/workflow-plugin-platform/proto/gen/platform/v1"
	"github.com/GoCodeAlone/workflow/plugin/external"
	pb "github.com/GoCodeAlone/workflow/plugin/external/proto"
	"github.com/hashicorp/go-hclog"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/anypb"
)

func TestPluginProcessExecutesRepresentativeTypedStepOutputs(t *testing.T) {
	client := launchPluginServiceClient(t)
	cases := []struct {
		name     string
		stepType string
		config   proto.Message
		input    proto.Message
		assert   func(*testing.T, *anypb.Any)
	}{
		{
			name:     "template",
			stepType: "step.platform_template",
			config:   &platformv1.PlatformTemplateStepConfig{Template: "deploy {{app}} to {{region}}", Vars: map[string]string{"app": "api"}},
			input:    &platformv1.PlatformTemplateStepInput{Vars: map[string]string{"region": "sfo3"}},
			assert: func(t *testing.T, output *anypb.Any) {
				var out platformv1.PlatformTemplateStepOutput
				unpackTypedOutput(t, output, &out)
				if out.GetStatus() != "rendered" || out.GetRendered() != "deploy api to sfo3" {
					t.Fatalf("template output = %#v", &out)
				}
			},
		},
		{
			name:     "k8s",
			stepType: "step.k8s_apply",
			config:   &platformv1.K8SStepConfig{Module: "cluster", Resource: "deployment/api"},
			input:    &platformv1.K8SStepInput{},
			assert: func(t *testing.T, output *anypb.Any) {
				var out platformv1.K8SStepOutput
				unpackTypedOutput(t, output, &out)
				if out.GetStatus() != "planned" || out.GetResources()["external_effect"] != "none" {
					t.Fatalf("k8s output = %#v", &out)
				}
				assertNoTypedPlaceholder(t, out.GetMessage())
			},
		},
		{
			name:     "do",
			stepType: "step.do_deploy",
			config:   &platformv1.DOStepConfig{Module: "do", AppId: "app-1"},
			input:    &platformv1.DOStepInput{},
			assert: func(t *testing.T, output *anypb.Any) {
				var out platformv1.DOStepOutput
				unpackTypedOutput(t, output, &out)
				if out.GetStatus() != "planned" || !strings.Contains(out.GetMessage(), "workflow-plugin-digitalocean") {
					t.Fatalf("do output = %#v", &out)
				}
				assertNoTypedPlaceholder(t, out.GetMessage())
			},
		},
		{
			name:     "iac",
			stepType: "step.iac_plan",
			config:   &platformv1.IaCStepConfig{Module: "tofu", Resource: "module.app"},
			input:    &platformv1.IaCStepInput{},
			assert: func(t *testing.T, output *anypb.Any) {
				var out platformv1.IaCStepOutput
				unpackTypedOutput(t, output, &out)
				if out.GetStatus() != "planned" || out.GetOutputs()["external_effect"] != "none" {
					t.Fatalf("iac output = %#v", &out)
				}
				assertNoTypedPlaceholder(t, out.GetMessage())
			},
		},
		{
			name:     "app",
			stepType: "step.app_deploy",
			config:   &platformv1.AppStepConfig{Module: "apps", App: "api"},
			input:    &platformv1.AppStepInput{},
			assert: func(t *testing.T, output *anypb.Any) {
				var out platformv1.AppStepOutput
				unpackTypedOutput(t, output, &out)
				if out.GetStatus() != "planned" || out.GetDeploymentId() != "api" {
					t.Fatalf("app output = %#v", &out)
				}
				assertNoTypedPlaceholder(t, out.GetMessage())
			},
		},
		{
			name:     "region",
			stepType: "step.region_promote",
			config:   &platformv1.RegionStepConfig{Module: "regions", Regions: []string{"sfo3"}},
			input:    &platformv1.RegionStepInput{},
			assert: func(t *testing.T, output *anypb.Any) {
				var out platformv1.RegionStepOutput
				unpackTypedOutput(t, output, &out)
				if out.GetStatus() != "planned" || out.GetRegionStatuses()["sfo3"] != "planned" {
					t.Fatalf("region output = %#v", &out)
				}
				if _, ok := out.GetRegionStatuses()[""]; ok {
					t.Fatalf("region output contains empty region key: %#v", out.GetRegionStatuses())
				}
				assertNoTypedPlaceholder(t, out.GetMessage())
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			create, err := client.CreateStep(context.Background(), &pb.CreateStepRequest{
				Type:        tc.stepType,
				Name:        tc.name,
				TypedConfig: mustPackAny(t, tc.config),
			})
			if err != nil {
				t.Fatalf("CreateStep returned rpc error: %v", err)
			}
			if create.GetError() != "" {
				t.Fatalf("CreateStep returned plugin error: %s", create.GetError())
			}
			resp, err := client.ExecuteStep(context.Background(), &pb.ExecuteStepRequest{
				HandleId:   create.GetHandleId(),
				TypedInput: mustPackAny(t, tc.input),
			})
			if err != nil {
				t.Fatalf("ExecuteStep returned rpc error: %v", err)
			}
			if resp.GetError() != "" {
				t.Fatalf("ExecuteStep returned plugin error: %s", resp.GetError())
			}
			if resp.GetTypedOutput() == nil {
				t.Fatal("ExecuteStep returned nil typed output")
			}
			tc.assert(t, resp.GetTypedOutput())
		})
	}
}

func launchPluginServiceClient(t *testing.T) pb.PluginServiceClient {
	t.Helper()
	repoRoot := filepath.Dir(repoFile(t, "go.mod"))
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, "go", "run", "./cmd/workflow-plugin-platform")
	cmd.Dir = repoRoot
	cmd.Env = append(os.Environ(), "GOPRIVATE=github.com/GoCodeAlone/*")
	pluginClient := goplugin.NewClient(&goplugin.ClientConfig{
		HandshakeConfig:  external.Handshake,
		Plugins:          goplugin.PluginSet{"plugin": &external.GRPCPlugin{}},
		Cmd:              cmd,
		AllowedProtocols: []goplugin.Protocol{goplugin.ProtocolGRPC},
		Logger:           hclog.NewNullLogger(),
	})
	t.Cleanup(pluginClient.Kill)

	rpcClient, err := pluginClient.Client()
	if err != nil {
		t.Fatalf("connect plugin client: %v", err)
	}
	raw, err := rpcClient.Dispense("plugin")
	if err != nil {
		t.Fatalf("dispense plugin: %v", err)
	}
	client, ok := raw.(*external.PluginClient)
	if !ok {
		t.Fatalf("dispensed plugin type = %T, want *external.PluginClient", raw)
	}
	return pb.NewPluginServiceClient(client.Conn())
}

func mustPackAny(t *testing.T, msg proto.Message) *anypb.Any {
	t.Helper()
	packed, err := anypb.New(msg)
	if err != nil {
		t.Fatalf("pack %T: %v", msg, err)
	}
	return packed
}

func unpackTypedOutput(t *testing.T, output *anypb.Any, target proto.Message) {
	t.Helper()
	if err := output.UnmarshalTo(target); err != nil {
		t.Fatalf("unpack typed output into %T: %v", target, err)
	}
}
