package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
)

func releaseFixture(t *testing.T, kind string) string {
	t.Helper()
	directory := t.TempDir()
	version := "0.3.2"
	write := func(name, body string) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(directory, name), []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if kind == "release" {
		for _, platform := range []string{"linux-amd64", "linux-arm64", "darwin-amd64", "darwin-arm64", "windows-amd64", "windows-arm64"} {
			suffix := ""
			if strings.HasPrefix(platform, "windows") {
				suffix = ".exe"
			}
			var checksums string
			for _, name := range []string{"osf-" + platform + suffix, "osf-mcp-" + platform + suffix} {
				body := "invented binary bytes for " + name
				write(name, body)
				digest := sha256.Sum256([]byte(body))
				checksums += fmt.Sprintf("%x  %s\n", digest, name)
			}
			write("SHA256SUMS-"+platform+".txt", checksums)
		}
		write("multi-provider-validation-report.md", "Invented provider evidence.\n")
	}
	for _, runtime := range []string{"linux-x64", "osx-arm64", "win-x64"} {
		if kind != "plugins" {
			write("osf-cli-go-"+version+"-"+runtime+".mcpb", "invented MCPB bytes for "+runtime)
		}
		if kind != "mcpb" {
			for _, plugin := range []string{"claude-osf", "codex-osf", "gemini-osf", "github-copilot-osf", "qwen-osf"} {
				write(plugin+"-"+version+"-"+runtime+".zip", "invented package bytes for "+plugin+" "+runtime)
			}
		}
	}
	return directory
}

func TestCompleteInventoriesBindEveryUploadedByte(t *testing.T) {
	for _, tc := range []struct {
		kind  string
		count int
	}{{"release", 37}, {"mcpb", 3}, {"plugins", 15}} {
		t.Run(tc.kind, func(t *testing.T) {
			directory := releaseFixture(t, tc.kind)
			output := t.TempDir()
			manifest, paths := filepath.Join(output, "subjects.sha256"), filepath.Join(output, "upload.list")
			var stderr bytes.Buffer
			err := run([]string{"-kind", tc.kind, "-dir", directory, "-version", "0.3.2", "-manifest", manifest, "-paths", paths}, &stderr)
			if err != nil {
				t.Fatal(err)
			}
			list, err := os.ReadFile(paths)
			if err != nil {
				t.Fatal(err)
			}
			names := strings.Split(strings.TrimSuffix(string(list), "\n"), "\n")
			if len(names) != tc.count || !sort.StringsAreSorted(names) {
				t.Fatalf("upload list has wrong inventory or order: %d", len(names))
			}
			body, err := os.ReadFile(manifest)
			if err != nil {
				t.Fatal(err)
			}
			var expected string
			for _, name := range names {
				if filepath.Dir(name) != directory {
					t.Fatalf("upload escaped fixture directory: %q", name)
				}
				content, err := os.ReadFile(name)
				if err != nil {
					t.Fatal(err)
				}
				digest := sha256.Sum256(content)
				expected += fmt.Sprintf("%x  %s\n", digest, filepath.Base(name))
			}
			if string(body) != expected {
				t.Fatal("attestation digests differ from the exact upload file contents")
			}
		})
	}
}

func TestReleaseInventoryRejectsIncompleteOrAmbiguousAssets(t *testing.T) {
	cases := []struct {
		name   string
		mutate func(string) error
	}{
		{"missing binary", func(d string) error { return os.Remove(filepath.Join(d, "osf-mcp-windows-arm64.exe")) }},
		{"missing checksum", func(d string) error { return os.Remove(filepath.Join(d, "SHA256SUMS-linux-amd64.txt")) }},
		{"missing provider receipt", func(d string) error { return os.Remove(filepath.Join(d, "multi-provider-validation-report.md")) }},
		{"missing package platform", func(d string) error { return os.Remove(filepath.Join(d, "osf-cli-go-0.3.2-win-x64.mcpb")) }},
		{"missing one plugin", func(d string) error { return os.Remove(filepath.Join(d, "qwen-osf-0.3.2-osx-arm64.zip")) }},
		{"empty output", func(d string) error { return os.WriteFile(filepath.Join(d, "osf-linux-amd64"), nil, 0o600) }},
		{"extra file", func(d string) error { return os.WriteFile(filepath.Join(d, "unexpected.zip"), []byte("extra"), 0o600) }},
		{"unexpected directory", func(d string) error { return os.Mkdir(filepath.Join(d, "nested"), 0o700) }},
		{"second runtime for one OS", func(d string) error {
			return os.WriteFile(filepath.Join(d, "osf-cli-go-0.3.2-linux-arm64.mcpb"), []byte("extra"), 0o600)
		}},
		{"wrong package version", func(d string) error {
			return os.Rename(filepath.Join(d, "osf-cli-go-0.3.2-win-x64.mcpb"), filepath.Join(d, "osf-cli-go-0.3.3-win-x64.mcpb"))
		}},
		{"wrong plugin runtime", func(d string) error {
			return os.Rename(filepath.Join(d, "qwen-osf-0.3.2-osx-arm64.zip"), filepath.Join(d, "qwen-osf-0.3.2-osx-x64.zip"))
		}},
		{"modified binary after checksumming", func(d string) error {
			return os.WriteFile(filepath.Join(d, "osf-linux-amd64"), []byte("changed bytes"), 0o600)
		}},
		{"duplicate checksum name", func(d string) error {
			digest := sha256.Sum256([]byte("invented binary bytes for osf-linux-amd64"))
			line := fmt.Sprintf("%x  osf-linux-amd64\n", digest)
			return os.WriteFile(filepath.Join(d, "SHA256SUMS-linux-amd64.txt"), []byte(line+line), 0o600)
		}},
		{"checksum path substitution", func(d string) error {
			return os.WriteFile(filepath.Join(d, "SHA256SUMS-linux-amd64.txt"), []byte(strings.Repeat("0", 64)+"  ../outside\n"+strings.Repeat("0", 64)+"  osf-mcp-linux-amd64\n"), 0o600)
		}},
		{"oversized checksum file", func(d string) error {
			return os.WriteFile(filepath.Join(d, "SHA256SUMS-linux-amd64.txt"), bytes.Repeat([]byte("x"), 4097), 0o600)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			directory := releaseFixture(t, "release")
			if err := tc.mutate(directory); err != nil {
				t.Fatal(err)
			}
			if _, err := inspect(directory, "release", "0.3.2"); err == nil {
				t.Fatal("invalid release inventory was admitted")
			}
		})
	}
}

func TestPackageOnlyInventoriesRemainStrict(t *testing.T) {
	for _, kind := range []string{"mcpb", "plugins"} {
		t.Run(kind, func(t *testing.T) {
			directory := releaseFixture(t, kind)
			extra := filepath.Join(directory, "unrelated-artifact.json")
			if err := os.WriteFile(extra, []byte("{}"), 0o600); err != nil {
				t.Fatal(err)
			}
			if _, err := inspect(directory, kind, "0.3.2"); err == nil {
				t.Fatal("unrelated output admitted to package inventory")
			}
			if err := os.Remove(extra); err != nil {
				t.Fatal(err)
			}
			missing := "osf-cli-go-0.3.2-linux-x64.mcpb"
			if kind == "plugins" {
				missing = "claude-osf-0.3.2-linux-x64.zip"
			}
			if err := os.Remove(filepath.Join(directory, missing)); err != nil {
				t.Fatal(err)
			}
			if _, err := inspect(directory, kind, "0.3.2"); err == nil {
				t.Fatal("missing platform admitted to package inventory")
			}
		})
	}
}

func TestSymlinkAssetsAreRejected(t *testing.T) {
	directory := releaseFixture(t, "mcpb")
	name := filepath.Join(directory, "osf-cli-go-0.3.2-linux-x64.mcpb")
	target := filepath.Join(t.TempDir(), "outside")
	if err := os.WriteFile(target, []byte("outside bytes"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(name); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, name); err != nil {
		t.Skipf("host does not permit creating a symlink: %v", err)
	}
	if _, err := inspect(directory, "mcpb", "0.3.2"); err == nil {
		t.Fatal("symlink admitted as an upload subject")
	}
}

func TestInvalidArgumentsDoNotWriteInventories(t *testing.T) {
	directory := releaseFixture(t, "mcpb")
	for _, version := range []string{"", "v0.3.2", "../0.3.2", "0.3.2\nextra", "00.3.2"} {
		if _, err := inspect(directory, "mcpb", version); err == nil {
			t.Fatalf("invalid version accepted: %q", version)
		}
	}
	if _, err := inspect(directory, "unknown", "0.3.2"); err == nil {
		t.Fatal("unknown inventory kind accepted")
	}
	var stderr bytes.Buffer
	if err := run([]string{"-kind", "mcpb", "-dir", directory, "-version", "0.3.2"}, &stderr); err == nil {
		t.Fatal("missing output arguments accepted")
	}
	assets, err := inspect(directory, "mcpb", "0.3.2")
	if err != nil {
		t.Fatal(err)
	}
	output := filepath.Join(t.TempDir(), "manifest")
	if err := writeInventories(assets, directory, output, output); err == nil {
		t.Fatal("aliased inventory outputs accepted")
	}
	if _, err := os.Stat(output); !os.IsNotExist(err) {
		t.Fatal("invalid output arguments wrote an inventory")
	}
	original := filepath.Join(directory, "osf-cli-go-0.3.2-linux-x64.mcpb")
	before, err := os.ReadFile(original)
	if err != nil {
		t.Fatal(err)
	}
	if err := writeInventories(assets, directory, original, output); err == nil {
		t.Fatal("inventory output was allowed to overwrite an asset")
	}
	after, err := os.ReadFile(original)
	if err != nil || !bytes.Equal(before, after) {
		t.Fatal("asset bytes changed during rejected inventory write")
	}
}

func TestSHA256ManifestUsesFullDigests(t *testing.T) {
	directory := releaseFixture(t, "mcpb")
	assets, err := inspect(directory, "mcpb", "0.3.2")
	if err != nil {
		t.Fatal(err)
	}
	for _, item := range assets {
		digest, err := hex.DecodeString(item.digest)
		if err != nil || len(digest) != sha256.Size {
			t.Fatal("subject digest is not a complete SHA-256 value")
		}
	}
}
