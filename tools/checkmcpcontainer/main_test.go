package main

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestMutableImageReferencesAreRejectedBeforeDocker(t *testing.T) {
	for _, image := range []string{"", "osf-mcp:ci", "ghcr.io/owner/image:latest", "ghcr.io/owner/image@sha256:" + strings.Repeat("a", 64), "sha256:bad"} {
		t.Run(image, func(t *testing.T) {
			if _, err := run(context.Background(), image, "does-not-exist"); err == nil ||
				!strings.Contains(err.Error(), "immutable local") {
				t.Fatalf("mutable or invalid image reached external operations: %v", err)
			}
		})
	}
}

func TestToolDiscoveryMatchesFrozenNamesAndProperties(t *testing.T) {
	want := []toolContract{{Name: "query", Properties: []string{"limit", "query"}}}
	valid := func() []*mcp.Tool {
		return []*mcp.Tool{{Name: "query", InputSchema: map[string]any{
			"type": "object", "properties": map[string]any{"query": map[string]any{}, "limit": map[string]any{}},
		}}}
	}
	if err := compareTools(valid(), want); err != nil {
		t.Fatalf("property order should not matter: %v", err)
	}
	cases := map[string][]*mcp.Tool{
		"missing tool":  {},
		"repeated tool": {valid()[0], valid()[0]},
		"nil tool":      {nil},
		"renamed tool":  {{Name: "other", InputSchema: valid()[0].InputSchema}},
		"missing property": {{Name: "query", InputSchema: map[string]any{
			"type": "object", "properties": map[string]any{"query": map[string]any{}},
		}}},
		"extra property": {{Name: "query", InputSchema: map[string]any{
			"type": "object", "properties": map[string]any{"query": map[string]any{}, "limit": map[string]any{}, "token": map[string]any{}},
		}}},
		"nonobject schema": {{Name: "query", InputSchema: map[string]any{"type": "string"}}},
	}
	for name, tools := range cases {
		t.Run(name, func(t *testing.T) {
			if err := compareTools(tools, want); err == nil {
				t.Fatal("discovery drift was accepted")
			}
		})
	}
	if err := compareTools([]*mcp.Tool{valid()[0], valid()[0]}, []toolContract{{Name: "query"}, {Name: "query"}}); err == nil {
		t.Fatal("repeated fixture name was accepted")
	}
}

func TestIsolationPolicyRejectsUnsafeRuntime(t *testing.T) {
	image := "sha256:" + strings.Repeat("a", 64)
	valid := func() containerInfo {
		var info containerInfo
		info.Image = image
		info.Config.User = "65532:65532"
		info.Config.OpenStdin = true
		info.Config.StdinOnce = true
		info.HostConfig.NetworkMode = "none"
		info.HostConfig.ReadonlyRootfs = true
		info.HostConfig.CapDrop = []string{"ALL"}
		info.HostConfig.SecurityOpt = []string{"no-new-privileges"}
		info.HostConfig.Memory = 128 * 1024 * 1024
		info.HostConfig.NanoCpus = 1_000_000_000
		info.HostConfig.PidsLimit = 64
		return info
	}
	if err := validateRuntime(valid(), image); err != nil {
		t.Fatalf("reviewed runtime rejected: %v", err)
	}
	changes := map[string]func(*containerInfo){
		"wrong image":          func(i *containerInfo) { i.Image = "sha256:" + strings.Repeat("b", 64) },
		"root user":            func(i *containerInfo) { i.Config.User = "0:0" },
		"network":              func(i *containerInfo) { i.HostConfig.NetworkMode = "bridge" },
		"writable root":        func(i *containerInfo) { i.HostConfig.ReadonlyRootfs = false },
		"capabilities":         func(i *containerInfo) { i.HostConfig.CapDrop = nil },
		"added capability":     func(i *containerInfo) { i.HostConfig.CapAdd = []string{"SYS_ADMIN"} },
		"privileged":           func(i *containerInfo) { i.HostConfig.Privileged = true },
		"privilege escalation": func(i *containerInfo) { i.HostConfig.SecurityOpt = nil },
		"bind mount":           func(i *containerInfo) { i.HostConfig.Binds = []string{"/tmp:/data"} },
		"volume":               func(i *containerInfo) { i.Mounts = []json.RawMessage{json.RawMessage(`{}`)} },
		"memory":               func(i *containerInfo) { i.HostConfig.Memory = 0 },
		"cpu":                  func(i *containerInfo) { i.HostConfig.NanoCpus = 0 },
		"pid limit":            func(i *containerInfo) { i.HostConfig.PidsLimit = 0 },
		"stdin shutdown":       func(i *containerInfo) { i.Config.StdinOnce = false },
		"terminal":             func(i *containerInfo) { i.Config.Tty = true },
	}
	for name, change := range changes {
		t.Run(name, func(t *testing.T) {
			info := valid()
			change(&info)
			if err := validateRuntime(info, image); err == nil {
				t.Fatal("unsafe runtime was accepted")
			}
		})
	}
}
