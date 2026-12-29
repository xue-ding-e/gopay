// Command paycheck runs offline checks for the payment providers in this fork.
// Run it from the module root. The upstream examples that send real HTTP
// requests are exercised separately in a network-isolated container.
package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
)

const prefix = "github.com/go-pay/gopay/"

var packages = []string{".", "yeepay", "huiju", "huifu", "shouxinyi", "shouxinyi/utils", "cmd/gopay", "internal/gopaycli", "internal/paycheck", "internal/paywire"}
var stages = []string{"mod-verify", "fmt-check", "vet", "build", "test", "race"}

func main() {
	stage := "ci"
	if len(os.Args) == 2 {
		stage = os.Args[1]
	}
	if len(os.Args) > 2 || (stage != "ci" && !slices.Contains(stages, stage)) {
		fmt.Fprintln(os.Stderr, "usage: go run ./internal/paycheck [ci|mod-verify|fmt-check|vet|build|test|race]")
		os.Exit(2)
	}
	for k, v := range map[string]string{"GOPROXY": "off", "GOWORK": "off", "GOTOOLCHAIN": "local", "GOFLAGS": "", "GOENV": "off"} {
		if err := os.Setenv(k, v); err != nil {
			panic(err)
		}
	}
	fmt.Println("toolchain", runtime.Version(), runtime.GOOS, runtime.GOARCH)
	for _, s := range stages {
		if s != stage && stage != "ci" {
			continue
		}
		fmt.Println("gate", s)
		if err := run(s); err != nil {
			fmt.Fprintln(os.Stderr, s, err)
			os.Exit(1)
		}
	}
}

func run(stage string) error {
	switch stage {
	case "fmt-check":
		cmd := exec.Command("gofmt", "-l", "body_map.go", "body_map_test.go", "constant.go", "error.go", "gopay_test.go", "cmd/gopay", "yeepay", "huiju", "huifu", "shouxinyi", "internal/gopaycli", "internal/paycheck", "internal/paywire")
		cmd.Stderr = os.Stderr
		b, err := cmd.Output()
		if err != nil {
			return err
		}
		if len(b) > 0 {
			return fmt.Errorf("gofmt required:\n%s", b)
		}
	case "mod-verify":
		if err := goRun("mod", "verify"); err != nil {
			return err
		}
		cmd := exec.Command("go", "list", "-mod=readonly", "-deps", "-test", "./...")
		cmd.Stderr = os.Stderr
		return cmd.Run()
	case "vet", "build":
		return goRun(stage, "-mod=readonly", "./...")
	case "test", "race":
		args := []string{"test", "-json", "-mod=readonly", "-shuffle=on", "-count=1", "-timeout=2m"}
		if stage == "race" {
			args = append(args, "-race")
		} else {
			args = append(args, "-cover")
		}
		for _, p := range packages {
			args = append(args, packageGoPath(p))
		}
		var buf bytes.Buffer
		cmd := exec.Command("go", args...)
		cmd.Stderr = os.Stderr
		cmd.Stdout = &buf
		err := cmd.Run()
		return errors.Join(err, report(&buf, packages))
	}
	return nil
}

func goRun(args ...string) error {
	cmd := exec.Command("go", args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	return cmd.Run()
}

type event struct{ Action, Package, Test, Output string }
type counts struct {
	ran, passed, skipped, failed int
	done                         bool
	coverage, seed               string
}

// A package exit code alone cannot distinguish a working suite from an
// early TestMain return. Count actual top-level events and reject all skips.
func report(r io.Reader, paths []string) error {
	results := make(map[string]*counts)
	for _, p := range paths {
		results[packageImportPath(p)] = new(counts)
	}
	decoder := json.NewDecoder(r)
	for {
		var e event
		if err := decoder.Decode(&e); err != nil {
			if err == io.EOF {
				break
			}
			return errors.New("invalid go test JSON stream")
		}
		c := results[e.Package]
		if c == nil {
			continue
		}
		if e.Action == "output" {
			out := strings.TrimSpace(e.Output)
			if strings.HasPrefix(out, "coverage: ") {
				c.coverage = out
			}
			if strings.HasPrefix(out, "-test.shuffle ") {
				c.seed = out
			}
			continue
		}
		switch e.Action {
		case "fail", "skip":
			if e.Action == "fail" {
				c.failed++
			} else {
				c.skipped++
			}
			fmt.Fprintf(os.Stderr, "%s %s %s\n", e.Action, e.Package, e.Test)
		case "run":
			if !strings.Contains(e.Test, "/") {
				c.ran++
			}
		case "pass":
			if e.Test == "" {
				c.done = true
			} else if !strings.Contains(e.Test, "/") {
				c.passed++
			}
		}
	}
	var err error
	for _, p := range paths {
		c := results[packageImportPath(p)]
		fmt.Printf("package %s ran=%d passed=%d skipped=%d failed=%d %s %s\n", p, c.ran, c.passed, c.skipped, c.failed, c.coverage, c.seed)
		if !c.done || c.ran == 0 || c.passed != c.ran || c.skipped+c.failed != 0 {
			err = errors.Join(err, fmt.Errorf("%s: incomplete or unsuccessful tests", p))
		}
	}
	return err
}

func packageGoPath(path string) string {
	if path == "." {
		return "."
	}
	return "./" + path
}

func packageImportPath(path string) string {
	if path == "." {
		return strings.TrimSuffix(prefix, "/")
	}
	return prefix + path
}
