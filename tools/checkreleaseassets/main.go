// Command checkreleaseassets validates the exact files selected for attestation and upload.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

var versionPattern = regexp.MustCompile(`^(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)(-[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?(\+[0-9A-Za-z-]+(\.[0-9A-Za-z-]+)*)?$`)
var runtimePattern = regexp.MustCompile(`^(linux|osx|win)-(x64|arm64)$`)

var binaryPlatforms = []string{"linux-amd64", "linux-arm64", "darwin-amd64", "darwin-arm64", "windows-amd64", "windows-arm64"}
var pluginNames = []string{"github-copilot-osf", "claude-osf", "codex-osf", "gemini-osf", "qwen-osf"}

type asset struct {
	name   string
	path   string
	digest string
}

func main() {
	if err := run(os.Args[1:], os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(args []string, stderr io.Writer) error {
	flags := flag.NewFlagSet("checkreleaseassets", flag.ContinueOnError)
	flags.SetOutput(stderr)
	kind := flags.String("kind", "release", "release, mcpb, or plugins")
	directory := flags.String("dir", "dist", "flat directory containing downloaded assets")
	version := flags.String("version", "", "release version without the leading v")
	manifest := flags.String("manifest", "", "SHA-256 subject manifest outside the asset directory")
	paths := flags.String("paths", "", "exact upload path list outside the asset directory")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *manifest == "" || *paths == "" {
		return fmt.Errorf("version, manifest and paths are required; positional arguments are not accepted")
	}
	assets, err := inspect(*directory, *kind, *version)
	if err != nil {
		return err
	}
	if err := writeInventories(assets, *directory, *manifest, *paths); err != nil {
		return err
	}
	return nil
}

func inspect(directory, kind, version string) ([]asset, error) {
	if !versionPattern.MatchString(version) {
		return nil, fmt.Errorf("invalid release version %q", version)
	}
	if kind != "release" && kind != "mcpb" && kind != "plugins" {
		return nil, fmt.Errorf("unknown asset kind %q", kind)
	}
	root, err := filepath.Abs(directory)
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	actual := make(map[string]bool, len(entries))
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			return nil, err
		}
		if entry.Type()&os.ModeSymlink != 0 || !info.Mode().IsRegular() || info.Size() == 0 {
			return nil, fmt.Errorf("asset %q must be a nonempty regular file", entry.Name())
		}
		actual[entry.Name()] = true
	}
	expected, err := expectedNames(actual, kind, version)
	if err != nil {
		return nil, err
	}
	for name := range expected {
		if !actual[name] {
			return nil, fmt.Errorf("missing asset %q", name)
		}
	}
	for name := range actual {
		if !expected[name] {
			return nil, fmt.Errorf("unexpected asset %q", name)
		}
	}
	names := make([]string, 0, len(expected))
	for name := range expected {
		names = append(names, name)
	}
	sort.Strings(names)
	assets := make([]asset, 0, len(names))
	digests := make(map[string]string, len(names))
	for _, name := range names {
		path := filepath.Join(root, name)
		digest, err := hashFile(path)
		if err != nil {
			return nil, err
		}
		assets = append(assets, asset{name: name, path: path, digest: digest})
		digests[name] = digest
	}
	if kind == "release" {
		if err := verifyBinaryChecksums(root, digests); err != nil {
			return nil, err
		}
	}
	return assets, nil
}

func expectedNames(actual map[string]bool, kind, version string) (map[string]bool, error) {
	expected := make(map[string]bool)
	if kind == "release" {
		for _, platform := range binaryPlatforms {
			for _, name := range binaryNames(platform) {
				expected[name] = true
			}
			expected["SHA256SUMS-"+platform+".txt"] = true
		}
		expected["multi-provider-validation-report.md"] = true
	}
	prefix, suffix := "osf-cli-go-"+version+"-", ".mcpb"
	if kind == "plugins" {
		prefix, suffix = "claude-osf-"+version+"-", ".zip"
	}
	runtimes := make(map[string]string)
	for name := range actual {
		if !strings.HasPrefix(name, prefix) || !strings.HasSuffix(name, suffix) {
			continue
		}
		runtime := strings.TrimSuffix(strings.TrimPrefix(name, prefix), suffix)
		match := runtimePattern.FindStringSubmatch(runtime)
		if match == nil {
			return nil, fmt.Errorf("unsupported package runtime %q", runtime)
		}
		family := match[1]
		if prior, exists := runtimes[family]; exists && prior != runtime {
			return nil, fmt.Errorf("multiple package runtimes for %q", family)
		}
		runtimes[family] = runtime
	}
	for _, family := range []string{"linux", "osx", "win"} {
		runtime, ok := runtimes[family]
		if !ok {
			return nil, fmt.Errorf("missing %s package runtime", family)
		}
		if kind != "plugins" {
			expected["osf-cli-go-"+version+"-"+runtime+".mcpb"] = true
		}
		if kind != "mcpb" {
			for _, name := range pluginNames {
				expected[name+"-"+version+"-"+runtime+".zip"] = true
			}
		}
	}
	return expected, nil
}

func binaryNames(platform string) []string {
	suffix := ""
	if strings.HasPrefix(platform, "windows-") {
		suffix = ".exe"
	}
	return []string{"osf-" + platform + suffix, "osf-mcp-" + platform + suffix}
}

func hashFile(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	hash := sha256.New()
	_, copyErr := io.Copy(hash, file)
	closeErr := file.Close()
	if copyErr != nil {
		return "", copyErr
	}
	if closeErr != nil {
		return "", closeErr
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func verifyBinaryChecksums(directory string, digests map[string]string) error {
	for _, platform := range binaryPlatforms {
		path := filepath.Join(directory, "SHA256SUMS-"+platform+".txt")
		info, err := os.Stat(path)
		if err != nil {
			return err
		}
		if info.Size() > 4096 {
			return fmt.Errorf("binary checksum manifest is too large")
		}
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		lines := strings.Split(strings.TrimSuffix(string(body), "\n"), "\n")
		if len(lines) != 2 {
			return fmt.Errorf("checksum manifest for %q must contain exactly two binaries", platform)
		}
		wanted := make(map[string]bool)
		for _, name := range binaryNames(platform) {
			wanted[name] = true
		}
		for _, line := range lines {
			digest, name, ok := strings.Cut(strings.TrimSuffix(line, "\r"), "  ")
			if !ok || !wanted[name] || digest != digests[name] {
				return fmt.Errorf("invalid binary checksum entry for %q", platform)
			}
			delete(wanted, name)
		}
		if len(wanted) != 0 {
			return fmt.Errorf("incomplete binary checksums for %q", platform)
		}
	}
	return nil
}

func writeInventories(assets []asset, directory, manifestPath, pathsPath string) error {
	root, err := filepath.EvalSymlinks(directory)
	if err != nil {
		return err
	}
	root, err = filepath.Abs(root)
	if err != nil {
		return err
	}
	outputs := make([]string, 0, 2)
	for _, output := range []string{manifestPath, pathsPath} {
		parent, err := filepath.EvalSymlinks(filepath.Dir(output))
		if err != nil {
			return err
		}
		resolved, err := filepath.Abs(filepath.Join(parent, filepath.Base(output)))
		if err != nil {
			return err
		}
		relative, err := filepath.Rel(root, resolved)
		if err != nil {
			return err
		}
		if relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
			return fmt.Errorf("inventory outputs must be outside the asset directory")
		}
		if info, err := os.Lstat(resolved); err == nil {
			if !info.Mode().IsRegular() {
				return fmt.Errorf("inventory output must be a regular file")
			}
		} else if !os.IsNotExist(err) {
			return err
		}
		outputs = append(outputs, resolved)
	}
	if outputs[0] == outputs[1] {
		return fmt.Errorf("manifest and upload list must use different paths")
	}
	var manifest, paths string
	for _, item := range assets {
		manifest += fmt.Sprintf("%s  %s\n", item.digest, item.name)
		paths += item.path + "\n"
	}
	if err := atomicWrite(outputs[0], manifest); err != nil {
		return err
	}
	return atomicWrite(outputs[1], paths)
}

func atomicWrite(path, body string) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".release-assets-*")
	if err != nil {
		return err
	}
	temporary := file.Name()
	defer func() { _ = os.Remove(temporary) }()
	_, writeErr := io.WriteString(file, body)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(temporary, path)
}
