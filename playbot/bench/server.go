// Serverul de joc oficial, construit dintr-o copie a surselor și pornit local.
// Copia ferește directorul target pe care îl folosește IDE-ul.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"time"
)

const (
	adminSecret = "bench-local" // doar pentru serverele pornite de aici
	minJava     = 25
)

// serverSources întoarce fișierele din care se construiește serverul și amprenta lor.
func serverSources(source string) ([]string, string, error) {
	files := []string{"pom.xml"}
	err := filepath.WalkDir(filepath.Join(source, "src"), func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(source, path)
		files = append(files, rel)
		return err
	})
	if err != nil {
		return nil, "", err
	}
	hash := sha256.New()
	for _, f := range files {
		data, err := os.ReadFile(filepath.Join(source, f))
		if err != nil {
			return nil, "", err
		}
		fmt.Fprintf(hash, "%s %d\n", filepath.ToSlash(f), len(data))
		hash.Write(data)
	}
	return files, hex.EncodeToString(hash.Sum(nil))[:12], nil
}

// serverJar întoarce jar-ul pentru sursele actuale, construindu-l la nevoie.
func serverJar(ctx context.Context, dir, java, maven string) (jar, hash string, err error) {
	source := filepath.Join(dir, "..", "game-server")
	files, hash, err := serverSources(source)
	if err != nil {
		return "", "", fmt.Errorf("sursele serverului: %w", err)
	}
	cache := filepath.Join(dir, "bench", ".cache")
	jar = filepath.Join(cache, "server-"+hash+".jar")
	if _, err := os.Stat(jar); err == nil {
		return jar, hash, nil
	}
	if maven == "" {
		if maven, err = findMaven(); err != nil {
			return "", hash, err
		}
	}
	build := filepath.Join(cache, "build-"+hash)
	defer os.RemoveAll(build)
	for _, f := range files {
		data, err := os.ReadFile(filepath.Join(source, f))
		if err != nil {
			return "", hash, err
		}
		target := filepath.Join(build, f)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			return "", hash, err
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return "", hash, err
		}
	}
	fmt.Println("construiesc serverul (o singură dată pentru sursele acestea)...")
	cmd := exec.CommandContext(ctx, maven, "-q", "-B", "-DskipTests", "package")
	cmd.Dir = build
	cmd.Env = append(os.Environ(), "JAVA_HOME="+filepath.Dir(filepath.Dir(java)))
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", hash, fmt.Errorf("maven: %w\n%s", err, out)
	}
	built, err := filepath.Glob(filepath.Join(build, "target", "*.jar"))
	if err != nil || len(built) != 1 {
		return "", hash, fmt.Errorf("maven nu a produs un singur jar: %v", built)
	}
	return jar, hash, os.Rename(built[0], jar)
}

var javaVersion = regexp.MustCompile(`version "(\d+)`)

// findJava caută un Java destul de nou: JAVA_HOME, JDK-urile din IDE, apoi PATH.
func findJava(ctx context.Context) (path, version string, err error) {
	var candidates []string
	if home := os.Getenv("JAVA_HOME"); home != "" {
		candidates = append(candidates, filepath.Join(home, "bin", exe("java")))
	}
	if home, err := os.UserHomeDir(); err == nil {
		found, _ := filepath.Glob(filepath.Join(home, ".jdks", "*", "bin", exe("java")))
		candidates = append(candidates, found...)
	}
	if found, err := exec.LookPath("java"); err == nil {
		candidates = append(candidates, found)
	}
	for _, c := range candidates {
		out, err := exec.CommandContext(ctx, c, "-version").CombinedOutput()
		if err != nil {
			continue
		}
		if m := javaVersion.FindSubmatch(out); m != nil {
			if major, _ := strconv.Atoi(string(m[1])); major >= minJava {
				return c, string(m[1]), nil
			}
		}
	}
	return "", "", fmt.Errorf("nu am găsit Java %d+; dați --java", minJava)
}

func findMaven() (string, error) {
	if path, err := exec.LookPath("mvn"); err == nil {
		return path, nil
	}
	name := "mvn"
	if exe("x") != "x" {
		name = "mvn.cmd"
	}
	patterns := []string{
		filepath.Join(os.Getenv("MAVEN_HOME"), "bin", name),
		filepath.Join(os.Getenv("ProgramFiles"), "JetBrains", "*", "plugins", "maven*", "lib", "maven3", "bin", name),
	}
	for _, p := range patterns {
		if found, _ := filepath.Glob(p); len(found) > 0 && filepath.IsAbs(found[0]) {
			return found[len(found)-1], nil
		}
	}
	return "", fmt.Errorf("nu am găsit maven; dați --mvn sau --server-jar")
}

func freePort() (int, error) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return 0, err
	}
	defer l.Close()
	return l.Addr().(*net.TCPAddr).Port, nil
}

type server struct {
	url string
	cmd *exec.Cmd
	log *os.File
}

// startServer pornește un server nou, cu baza de date în memorie, pe porturi libere.
func startServer(ctx context.Context, java, jar, dir string) (*server, error) {
	port, err := freePort()
	if err != nil {
		return nil, err
	}
	management, err := freePort()
	if err != nil {
		return nil, err
	}
	logFile, err := os.Create(filepath.Join(dir, "server.log"))
	if err != nil {
		return nil, err
	}
	cmd := exec.CommandContext(ctx, java, "-jar", jar,
		"--spring.profiles.active=local",
		"--server.address=127.0.0.1",
		"--server.port="+strconv.Itoa(port),
		"--management.server.port="+strconv.Itoa(management),
		"--spring.devtools.restart.enabled=false")
	cmd.Dir, cmd.Stdout, cmd.Stderr = dir, logFile, logFile
	cmd.Env = append(os.Environ(), "ADMIN_SECRET="+adminSecret)
	cmd.WaitDelay = 5 * time.Second
	if err := cmd.Start(); err != nil {
		logFile.Close()
		return nil, err
	}
	s := &server{url: fmt.Sprintf("http://127.0.0.1:%d", port), cmd: cmd, log: logFile}

	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		if s.get(ctx, "/admin/status", "", nil) == nil {
			return s, nil
		}
		select {
		case <-ctx.Done():
			s.stop()
			return nil, ctx.Err()
		case <-time.After(500 * time.Millisecond):
		}
	}
	s.stop()
	return nil, fmt.Errorf("serverul nu a pornit în 90 s; vedeți %s", logFile.Name())
}

// stop oprește serverul și întoarce cât procesor a folosit.
func (s *server) stop() time.Duration {
	s.cmd.Process.Kill()
	s.cmd.Wait()
	s.log.Close()
	if state := s.cmd.ProcessState; state != nil {
		return state.UserTime() + state.SystemTime()
	}
	return 0
}

// get citește un răspuns JSON; cu key întreabă ca echipă, altfel ca administrator.
func (s *server) get(ctx context.Context, path, key string, out any) error {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, s.url+path, nil)
	if err != nil {
		return err
	}
	if key != "" {
		req.Header.Set("X-Api-Key", key)
	} else {
		req.Header.Set("X-Admin-Secret", adminSecret)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 300 {
		return fmt.Errorf("GET %s: %s", path, resp.Status)
	}
	if out == nil {
		_, err = io.Copy(io.Discard, resp.Body)
		return err
	}
	return json.NewDecoder(resp.Body).Decode(out)
}
