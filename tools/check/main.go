// Command check runs the portable, offline core of the repository's CI gates.
package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

type check struct {
	name string
	args []string
}

func coreChecks(skipRace bool) []check {
	checks := []check{{"unit tests", []string{"test", "-count=1", "./..."}}}
	if !skipRace {
		checks = append(checks, check{"race tests", []string{"test", "-race", "-count=1", "./..."}})
	}
	checks = append(checks, check{"vet", []string{"vet", "./..."}})
	for _, tool := range []string{"checkstubs", "checkreviews", "checkregistries", "checkfeaturematrix", "checkzenodoapi", "checkproviderrelease", "checkreleasecontract"} {
		checks = append(checks, check{tool, []string{"run", "./tools/" + tool}})
	}
	for _, fuzz := range []struct{ pkg, target, duration string }{
		{"osfapi", "FuzzResolveReference", "10s"},
		{"zenodoapi", "FuzzResolvePagination", "3s"},
		{"zenodoapi", "FuzzDecodeSearchPage", "3s"},
		{"zenodoapi", "FuzzDecodeFiles", "3s"},
		{"zenodooai", "FuzzDecodeEnvelope", "3s"},
	} {
		checks = append(checks, check{fuzz.target, []string{"test", "./internal/" + fuzz.pkg, "-run=^$", "-fuzz=^" + fuzz.target + "$", "-fuzztime=" + fuzz.duration, "-parallel=2"}})
	}
	return append(checks,
		check{"compatibility", []string{"test", "./internal/cli", "./internal/mcpserver", "-run=CompatibilityFixture|RootContractMatchesCompatibilityFixture"}},
		check{"coverage", []string{"test", "-count=1", "./...", "-coverprofile=coverage.out"}},
		check{"coverage summary", []string{"tool", "cover", "-func=coverage.out"}},
	)
}

func runChecks(checks []check, run func(check) error) error {
	for _, c := range checks {
		if err := run(c); err != nil {
			return fmt.Errorf("%s failed: %w", c.name, err)
		}
	}
	return nil
}

func formatted(paths []string, format func(string) ([]byte, error)) error {
	for _, path := range paths {
		out, err := format(path)
		if err != nil {
			return fmt.Errorf("check formatting for %s: %w", path, err)
		}
		if strings.TrimSpace(string(out)) != "" {
			return fmt.Errorf("unformatted Go source: %s (run gofmt explicitly)", strings.TrimSpace(string(out)))
		}
	}
	return nil
}

func run(skipRace bool, output io.Writer) error {
	if _, err := os.Stat("go.mod"); err != nil {
		return fmt.Errorf("run this command from the repository root: %w", err)
	}
	suffix := ""
	if runtime.GOOS == "windows" {
		suffix = ".exe"
	}
	// Resolve the toolchain selected by Go for this repository, then keep go and
	// gofmt paired even when GOTOOLCHAIN selected a downloaded toolchain.
	root, err := exec.Command("go", "env", "GOROOT").Output()
	if err != nil {
		return fmt.Errorf("resolve Go toolchain: %w", err)
	}
	goroot := strings.TrimSpace(string(root))
	if !filepath.IsAbs(goroot) {
		return fmt.Errorf("Go returned a non-absolute toolchain root: %q", goroot)
	}
	goTool := filepath.Join(goroot, "bin", "go"+suffix)
	gofmt := filepath.Join(goroot, "bin", "gofmt"+suffix)
	dirs, err := exec.Command(goTool, "list", "-f", "{{.Dir}}", "./...").Output()
	if err != nil {
		return fmt.Errorf("list repository packages: %w", err)
	}
	var files []string
	for _, dir := range strings.Split(strings.TrimSpace(string(dirs)), "\n") {
		matches, err := filepath.Glob(filepath.Join(strings.TrimSpace(dir), "*.go"))
		if err != nil {
			return err
		}
		files = append(files, matches...)
	}
	if len(files) == 0 {
		return fmt.Errorf("no Go source files found")
	}
	if _, err := fmt.Fprintln(output, "== formatting (read only) =="); err != nil {
		return fmt.Errorf("write formatting progress: %w", err)
	}
	if err := formatted(files, func(path string) ([]byte, error) {
		return exec.Command(gofmt, "-l", path).CombinedOutput()
	}); err != nil {
		return err
	}
	if skipRace {
		if _, err := fmt.Fprintln(output, "LOCAL-ONLY EXCLUSION: race tests explicitly skipped; this is not a complete core validation pass."); err != nil {
			return fmt.Errorf("write race exclusion: %w", err)
		}
	}
	return runChecks(coreChecks(skipRace), func(c check) error {
		if _, err := fmt.Fprintf(output, "\n== %s ==\n", c.name); err != nil {
			return fmt.Errorf("write check progress: %w", err)
		}
		cmd := exec.Command(goTool, c.args...)
		cmd.Stdout, cmd.Stderr = output, output
		return cmd.Run()
	})
}

func main() {
	skipRace := flag.Bool("skip-race", false, "local development only: explicitly exclude race tests when the C toolchain is unavailable")
	flag.Parse()
	if *skipRace && os.Getenv("CI") != "" {
		fmt.Fprintln(os.Stderr, "-skip-race is not allowed in CI")
		os.Exit(1)
	}
	if err := run(*skipRace, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if !*skipRace {
		fmt.Println("Portable core validation passed. Independent hosted checks remain required.")
	}
}
