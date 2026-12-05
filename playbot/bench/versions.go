// Versiunile botului: construirea binarelor și păstrarea celor de referință.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Version este o versiune a botului, cu tot ce trebuie ca să o recunoaștem.
type Version struct {
	Name    string    `json:"name"`
	Created time.Time `json:"created"`
	Commit  string    `json:"commit"`
	Dirty   bool      `json:"dirty"` // erau modificări necomise în playbot
	SHA256  string    `json:"sha256"`
	Go      string    `json:"go"`
	System  string    `json:"system"`
	Note    string    `json:"note,omitempty"`
	Micro   []Micro   `json:"micro,omitempty"`
}

// Variant este o versiune așa cum joacă într-o rulare: binar plus opțiuni.
type Variant struct {
	Label   string   `json:"label"`
	Args    []string `json:"args,omitempty"`
	Version Version  `json:"version"`
	binary  string
}

// Micro este un rând din "go test -bench -benchmem".
type Micro struct {
	Name   string  `json:"name"`
	NsOp   float64 `json:"nsPerOp"`
	BOp    float64 `json:"bytesPerOp"`
	Allocs float64 `json:"allocsPerOp"`
}

func exe(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func goTool() string {
	if path, err := exec.LookPath("go"); err == nil {
		return path
	}
	return filepath.Join(runtime.GOROOT(), "bin", exe("go"))
}

// output rulează o comandă în dir și întoarce tot ce a scris.
func output(ctx context.Context, dir, name string, args ...string) (string, error) {
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Dir = dir
	out, err := cmd.CombinedOutput()
	if err != nil {
		return string(out), fmt.Errorf("%s %s: %w", filepath.Base(name), strings.Join(args, " "), err)
	}
	return string(out), nil
}

func goBuild(ctx context.Context, dir, target, pkg string) error {
	out, err := output(ctx, dir, goTool(), "build", "-trimpath", "-o", target, pkg)
	if err != nil {
		return fmt.Errorf("%w\n%s", err, out)
	}
	return nil
}

func fileSHA256(path string) (string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:]), nil
}

// buildCurrent construiește botul din directorul de lucru și îl descrie.
func buildCurrent(ctx context.Context, dir, name, target string) (Version, error) {
	v := Version{Name: name, Created: time.Now().Truncate(time.Second), System: runtime.GOOS + "/" + runtime.GOARCH}
	if err := goBuild(ctx, dir, target, "./cmd/mybot"); err != nil {
		return v, err
	}
	var err error
	if v.SHA256, err = fileSHA256(target); err != nil {
		return v, err
	}
	if out, err := output(ctx, dir, "git", "rev-parse", "--short", "HEAD"); err == nil {
		v.Commit = strings.TrimSpace(out)
	}
	// Doar codul care intră în bot; CSV-urile de meci nu fac versiunea „murdară”.
	if out, err := output(ctx, dir, "git", "status", "--porcelain", "--", "cmd", "internal", "go.mod"); err == nil {
		v.Dirty = strings.TrimSpace(out) != ""
	}
	if out, err := output(ctx, dir, goTool(), "env", "GOVERSION"); err == nil {
		v.Go = strings.TrimSpace(out)
	}
	return v, nil
}

var microLine = regexp.MustCompile(`(?m)^Benchmark(\S+?)(?:-\d+)?\s+\d+\s+([\d.]+) ns/op(?:\s+([\d.]+) B/op\s+([\d.]+) allocs/op)?`)

func parseMicro(text string) []Micro {
	var all []Micro
	for _, m := range microLine.FindAllStringSubmatch(text, -1) {
		number := func(s string) float64 { v, _ := strconv.ParseFloat(s, 64); return v }
		all = append(all, Micro{m[1], number(m[2]), number(m[3]), number(m[4])})
	}
	return all
}

func runMicro(ctx context.Context, dir string) ([]Micro, string, error) {
	out, err := output(ctx, dir, goTool(), "test", "-run", "^$", "-bench", ".", "-benchmem", "./internal/brain")
	return parseMicro(out), out, err
}

func baselineDir(dir, name string) string { return filepath.Join(dir, "bench", "baselines", name) }

var validName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9._-]*$`)

// snapshot păstrează versiunea curentă. O versiune păstrată nu se suprascrie.
func snapshot(ctx context.Context, dir string, args []string) error {
	if len(args) == 0 || !validName.MatchString(args[0]) || args[0] == "curent" {
		return fmt.Errorf("dați un nume (litere, cifre, . _ -), altul decât \"curent\"")
	}
	name := args[0]
	f := flag.NewFlagSet("snapshot", flag.ContinueOnError)
	note := f.String("nota", "", "ce conține versiunea")
	micro := f.Bool("micro", true, "păstrează și microbenchmark-urile")
	if err := f.Parse(args[1:]); err != nil {
		return err
	}
	target := baselineDir(dir, name)
	if _, err := os.Stat(target); err == nil {
		return fmt.Errorf("versiunea %q există deja; alegeți alt nume", name)
	}
	if err := os.MkdirAll(target, 0o755); err != nil {
		return err
	}
	v, err := buildCurrent(ctx, dir, name, filepath.Join(target, exe("mybot")))
	v.Note = *note
	if err == nil && *micro {
		v.Micro, _, err = runMicro(ctx, dir)
	}
	if err == nil {
		err = writeJSON(filepath.Join(target, "manifest.json"), v)
	}
	if err != nil {
		os.RemoveAll(target)
		return err
	}
	fmt.Printf("păstrat %s: commit %s, modificări necomise %v, sha256 %.12s\n", name, v.Commit, v.Dirty, v.SHA256)
	return nil
}

func list(dir string) error {
	entries, err := os.ReadDir(filepath.Join(dir, "bench", "baselines"))
	if os.IsNotExist(err) {
		fmt.Println("nicio versiune păstrată")
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range entries {
		var v Version
		if readJSON(filepath.Join(baselineDir(dir, e.Name()), "manifest.json"), &v) != nil {
			continue
		}
		fmt.Printf("%-20s %s  commit %s  modificări %-5v sha %.12s  %s\n",
			e.Name(), v.Created.Format("2006-01-02 15:04"), v.Commit, v.Dirty, v.SHA256, v.Note)
	}
	return nil
}

// loadVariant pregătește binarul unei variante în bin, ca rularea să nu depindă
// de ce se schimbă între timp în depozit.
func loadVariant(ctx context.Context, dir, spec, bin string, number int, built map[string]Version) (Variant, error) {
	name, extra, _ := strings.Cut(spec, ":")
	v := Variant{Label: spec, Args: strings.Fields(extra), binary: filepath.Join(bin, exe(fmt.Sprintf("bot%d", number)))}
	if name == "curent" {
		version, err := buildCurrent(ctx, dir, name, v.binary)
		if err != nil {
			return v, err
		}
		v.Version = version
		built[name] = version
	} else {
		source := baselineDir(dir, name)
		if err := readJSON(filepath.Join(source, "manifest.json"), &v.Version); err != nil {
			return v, fmt.Errorf("nu există versiunea păstrată %q (go run ./bench list): %w", name, err)
		}
		data, err := os.ReadFile(filepath.Join(source, exe("mybot")))
		if err != nil {
			return v, err
		}
		if err := os.WriteFile(v.binary, data, 0o755); err != nil {
			return v, err
		}
		if sum, err := fileSHA256(v.binary); err != nil || sum != v.Version.SHA256 {
			return v, fmt.Errorf("binarul versiunii %q nu mai corespunde cu manifestul", name)
		}
	}
	help, _ := output(ctx, dir, v.binary, "-h")
	if !strings.Contains(help, "-metrics") {
		return v, fmt.Errorf("versiunea %q nu știe --metrics", name)
	}
	// O opțiune greșită ar opri botul abia în meci, iar meciul ar aștepta degeaba.
	if len(v.Args) > 0 {
		out, err := output(ctx, dir, v.binary, append(slices.Clone(v.Args), "-h")...)
		if err != nil {
			first, _, _ := strings.Cut(out, "\n")
			return v, fmt.Errorf("varianta %q: opțiuni greșite: %s", spec, strings.TrimSpace(first))
		}
	}
	return v, nil
}

func writeJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", " ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func readJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	return json.Unmarshal(data, v)
}
