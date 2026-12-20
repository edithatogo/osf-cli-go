// Command checkmcpcontainer exercises an already-built local image over MCP stdio.
// It uses the supported SDK client and calls only local capability descriptors.
package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/edithatogo/osf-cli-go/internal/repository"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

var imageIDPattern = regexp.MustCompile(`^sha256:[0-9a-f]{64}$`)

type toolContract struct {
	Name       string   `json:"name"`
	Properties []string `json:"properties"`
}

type fixture struct {
	SchemaVersion int            `json:"schemaVersion"`
	Tools         []toolContract `json:"tools"`
}

type imageInfo struct {
	ID           string `json:"Id"`
	OS           string `json:"Os"`
	Architecture string
	Config       struct {
		Entrypoint []string
		User       string
		Labels     map[string]string
	}
}

type containerInfo struct {
	Image  string
	Mounts []json.RawMessage
	Config struct {
		User      string
		OpenStdin bool
		StdinOnce bool
		Tty       bool
	}
	HostConfig struct {
		NetworkMode    string
		ReadonlyRootfs bool
		CapDrop        []string
		CapAdd         []string
		SecurityOpt    []string
		Privileged     bool
		Binds          []string
		Memory         int64
		NanoCpus       int64
		PidsLimit      int64
	}
	State struct {
		Status    string
		Running   bool
		ExitCode  int
		OOMKilled bool
	}
}

type profileReport struct {
	ProtocolVersion string         `json:"protocol_version"`
	ServerVersion   string         `json:"server_version,omitempty"`
	ToolCount       int            `json:"tool_count"`
	Capabilities    []string       `json:"capabilities,omitempty"`
	Runtime         *containerInfo `json:"runtime,omitempty"`
	Cleanup         string         `json:"cleanup"`
}

type report struct {
	ImageID   string          `json:"image_id"`
	Platform  string          `json:"platform"`
	Profiles  []profileReport `json:"profiles"`
	ElapsedMS int64           `json:"elapsed_ms"`
	Passed    bool            `json:"passed"`
	Error     string          `json:"error,omitempty"`
}

func main() {
	image := flag.String("image", "", "immutable local Docker image ID (sha256:...)")
	fixturePath := flag.String("fixture", "internal/mcpserver/testdata/compatibility/mcp-tools.json", "reviewed tool contract")
	reportPath := flag.String("report", "container-runtime.json", "JSON evidence output")
	flag.Parse()
	started := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	result, err := run(ctx, *image, *fixturePath)
	cancel()
	result.ElapsedMS = time.Since(started).Milliseconds()
	result.Passed = err == nil
	if err != nil {
		result.Error = err.Error()
	}
	payload, marshalErr := json.MarshalIndent(result, "", "  ")
	if marshalErr == nil {
		marshalErr = os.MkdirAll(filepath.Dir(*reportPath), 0755)
	}
	if marshalErr == nil {
		marshalErr = os.WriteFile(*reportPath, append(payload, '\n'), 0600)
	}
	err = errors.Join(err, marshalErr)
	if err != nil {
		_, _ = fmt.Fprintf(os.Stderr, "MCP container qualification: %v\n", err)
		os.Exit(1)
	}
	_, _ = fmt.Printf("MCP container %s passed both protocol profiles with 23 tools; evidence: %s\n", *image, *reportPath)
}

func run(ctx context.Context, image, fixturePath string) (report, error) {
	result := report{ImageID: image, Platform: "linux/amd64"}
	if !imageIDPattern.MatchString(image) {
		return result, errors.New("use an immutable local sha256 image ID, not a mutable tag or registry reference")
	}
	payload, err := os.ReadFile(fixturePath)
	if err != nil {
		return result, fmt.Errorf("read compatibility fixture: %w", err)
	}
	var contract fixture
	if err := json.Unmarshal(payload, &contract); err != nil {
		return result, fmt.Errorf("decode compatibility fixture: %w", err)
	}
	if contract.SchemaVersion != 1 || len(contract.Tools) != 23 {
		return result, errors.New("expected schema 1 with the frozen 23-tool contract")
	}
	data, err := dockerOutput(ctx, "image", "inspect", image)
	if err != nil {
		return result, err
	}
	var images []imageInfo
	if err := json.Unmarshal(data, &images); err != nil || len(images) != 1 {
		return result, errors.New("expected one inspectable local image")
	}
	info := images[0]
	if info.ID != image || info.OS != "linux" || info.Architecture != "amd64" ||
		!slices.Equal(info.Config.Entrypoint, []string{"/osf-mcp"}) ||
		(info.Config.User != "nonroot:nonroot" && info.Config.User != "65532:65532") {
		return result, errors.New("image identity, platform, entrypoint or packaged nonroot user differs from the contract")
	}
	version := info.Config.Labels["org.opencontainers.image.version"]
	if version == "" {
		return result, errors.New("image has no embedded version label")
	}
	for _, protocol := range []string{"2026-07-28", "2025-11-25"} {
		profile, err := checkProfile(ctx, image, version, protocol, contract.Tools)
		result.Profiles = append(result.Profiles, profile)
		if err != nil {
			return result, fmt.Errorf("profile %s: %w", protocol, err)
		}
	}
	return result, nil
}

func checkProfile(parent context.Context, image, version, protocol string, want []toolContract) (result profileReport, err error) {
	result.ProtocolVersion = protocol
	ctx, cancel := context.WithTimeout(parent, 30*time.Second)
	defer cancel()
	name := fmt.Sprintf("osf-mcp-smoke-%d-%d", os.Getpid(), time.Now().UnixNano())
	_, err = dockerOutput(ctx, "create", "--name", name, "--pull", "never",
		"--interactive", "--attach", "stdin", "--attach", "stdout", "--attach", "stderr",
		"--network", "none", "--read-only", "--user", "65532:65532",
		"--cap-drop", "ALL", "--security-opt", "no-new-privileges",
		"--pids-limit", "64", "--memory", "128m", "--cpus", "1",
		"--env", "GOMAXPROCS=2", image)
	if err != nil {
		return result, err
	}
	defer func() {
		cleanupCtx, cleanupCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cleanupCancel()
		if _, cleanupErr := dockerOutput(cleanupCtx, "rm", "--force", name); cleanupErr != nil {
			result.Cleanup = "failed"
			err = errors.Join(err, fmt.Errorf("remove owned container: %w", cleanupErr))
		} else {
			result.Cleanup = "removed"
		}
	}()
	before, err := inspectContainer(ctx, name)
	if err != nil {
		return result, err
	}
	result.Runtime = &before
	if err := validateRuntime(before, image); err != nil {
		return result, err
	}
	command := exec.CommandContext(ctx, "docker", "start", "--attach", "--interactive", name)
	command.Stderr = os.Stderr
	command.WaitDelay = 2 * time.Second
	client := mcp.NewClient(&mcp.Implementation{Name: "osf-container-qualification", Version: "1"}, nil)
	session, err := client.Connect(ctx, &mcp.CommandTransport{
		Command: command, TerminateDuration: 2 * time.Second, MaxLineLength: 1 << 20,
	}, &mcp.ClientSessionOptions{ProtocolVersion: protocol})
	if err != nil {
		return result, fmt.Errorf("connect SDK stdio client: %w", err)
	}
	closed := false
	defer func() {
		if !closed {
			err = errors.Join(err, session.Close())
		}
	}()
	initialized := session.InitializeResult()
	if initialized == nil || initialized.ProtocolVersion != protocol || initialized.ServerInfo == nil ||
		initialized.ServerInfo.Name != "osf-cli-go" || initialized.ServerInfo.Version != version {
		return result, errors.New("negotiated protocol or running server identity differs from the built image")
	}
	result.ServerVersion = initialized.ServerInfo.Version
	var tools []*mcp.Tool
	for tool, listErr := range session.Tools(ctx, nil) {
		if listErr != nil {
			return result, fmt.Errorf("discover tools: %w", listErr)
		}
		tools = append(tools, tool)
	}
	if err := compareTools(tools, want); err != nil {
		return result, err
	}
	result.ToolCount = len(tools)
	for _, expected := range []repository.Contract{repository.OSFContract(), repository.ZenodoContract()} {
		called, callErr := session.CallTool(ctx, &mcp.CallToolParams{
			Name: "repository_capabilities_get", Arguments: map[string]string{"provider": string(expected.Provider)},
		})
		if callErr != nil {
			return result, fmt.Errorf("read local %s capability descriptor: %w", expected.Provider, callErr)
		}
		if called == nil || called.IsError {
			return result, errors.New("local capability descriptor returned a tool error")
		}
		data, encodeErr := json.Marshal(called.StructuredContent)
		if encodeErr != nil {
			return result, encodeErr
		}
		var actual struct {
			Contract repository.Contract `json:"contract"`
		}
		if err := json.Unmarshal(data, &actual); err != nil {
			return result, fmt.Errorf("decode local capability descriptor: %w", err)
		}
		if err := actual.Contract.Validate(); err != nil {
			return result, err
		}
		if !reflect.DeepEqual(actual.Contract, expected) {
			return result, fmt.Errorf("%s descriptor differs from the reviewed source contract", expected.Provider)
		}
		result.Capabilities = append(result.Capabilities, string(expected.Provider))
	}
	closed = true
	if err := session.Close(); err != nil {
		return result, fmt.Errorf("graceful stdio shutdown: %w", err)
	}
	after, err := inspectContainer(ctx, name)
	if err != nil {
		return result, err
	}
	result.Runtime = &after
	if after.State.Running || after.State.Status != "exited" || after.State.ExitCode != 0 || after.State.OOMKilled {
		return result, errors.New("container did not exit cleanly after closing MCP stdin")
	}
	return result, nil
}

func compareTools(actual []*mcp.Tool, want []toolContract) error {
	if len(actual) != len(want) {
		return fmt.Errorf("discovered %d tools, want %d", len(actual), len(want))
	}
	expected := make(map[string][]string, len(want))
	for _, tool := range want {
		if _, exists := expected[tool.Name]; exists || tool.Name == "" {
			return errors.New("compatibility fixture contains a missing or repeated tool name")
		}
		expected[tool.Name] = tool.Properties
	}
	seen := make(map[string]bool, len(actual))
	for _, tool := range actual {
		if tool == nil {
			return errors.New("discovery returned a nil tool")
		}
		properties, ok := expected[tool.Name]
		if !ok || seen[tool.Name] {
			return fmt.Errorf("unexpected or repeated discovered tool %q", tool.Name)
		}
		seen[tool.Name] = true
		data, err := json.Marshal(tool.InputSchema)
		if err != nil {
			return err
		}
		var schema struct {
			Type       string                     `json:"type"`
			Properties map[string]json.RawMessage `json:"properties"`
		}
		if err := json.Unmarshal(data, &schema); err != nil || schema.Type != "object" {
			return fmt.Errorf("tool %q has no object input schema", tool.Name)
		}
		var names []string
		for name := range schema.Properties {
			names = append(names, name)
		}
		wantedNames := slices.Clone(properties)
		slices.Sort(names)
		slices.Sort(wantedNames)
		if !slices.Equal(names, wantedNames) {
			return fmt.Errorf("tool %q properties %v differ from reviewed %v", tool.Name, names, wantedNames)
		}
	}
	return nil
}

func validateRuntime(info containerInfo, image string) error {
	host := info.HostConfig
	noNewPrivileges := slices.Contains(host.SecurityOpt, "no-new-privileges") ||
		slices.Contains(host.SecurityOpt, "no-new-privileges:true")
	if info.Image != image || info.Config.User != "65532:65532" ||
		!info.Config.OpenStdin || !info.Config.StdinOnce || info.Config.Tty ||
		host.NetworkMode != "none" || !host.ReadonlyRootfs || host.Privileged ||
		!slices.Equal(host.CapDrop, []string{"ALL"}) || len(host.CapAdd) != 0 ||
		!noNewPrivileges || len(host.Binds) != 0 || len(info.Mounts) != 0 ||
		host.Memory != 128*1024*1024 || host.NanoCpus != 1_000_000_000 || host.PidsLimit != 64 {
		return errors.New("container runtime does not enforce the reviewed isolation and resource limits")
	}
	return nil
}

func inspectContainer(ctx context.Context, name string) (containerInfo, error) {
	data, err := dockerOutput(ctx, "container", "inspect", name)
	if err != nil {
		return containerInfo{}, err
	}
	var infos []containerInfo
	if err := json.Unmarshal(data, &infos); err != nil || len(infos) != 1 {
		return containerInfo{}, errors.New("expected exactly one owned container")
	}
	return infos[0], nil
}

func dockerOutput(ctx context.Context, args ...string) ([]byte, error) {
	command := exec.CommandContext(ctx, "docker", args...)
	command.WaitDelay = 2 * time.Second
	output, err := command.CombinedOutput()
	if err != nil {
		return nil, fmt.Errorf("docker %s: %w: %s", strings.Join(args, " "), err, strings.TrimSpace(string(output)))
	}
	return output, nil
}
