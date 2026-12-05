// SPDX-FileCopyrightText: The terraform-provider-pasejo Authors
// SPDX-License-Identifier: 0BSD

// Package acceptance runs OpenTofu with the provider against a real pasejo
// store. It runs only with TF_ACC=1 and needs tofu, pasejo and age-keygen on
// PATH; TOFU_BIN and PASEJO_BIN select other executables.
package acceptance

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

const (
	firstLine = "hunter2-in-state-would-be-a-leak"
	username  = "alice"
	lastLine  = "url: https://db.example.com"
	token     = "tok-from-the-other-store"
)

// fixture is a pasejo installation, a provider build and an OpenTofu CLI
// configuration, all inside one temporary directory.
type fixture struct {
	t      *testing.T
	tofu   string
	pasejo string
	config string
	env    []string
}

func executable(t *testing.T, variable, name string) string {
	t.Helper()
	if value := os.Getenv(variable); value != "" {
		name = value
	}
	path, err := exec.LookPath(name)
	if err != nil {
		t.Fatalf("%s is required with TF_ACC=1: %v", name, err)
	}
	return path
}

func run(t *testing.T, env []string, dir string, stdin string, name string, args ...string) (string, string, error) {
	t.Helper()
	command := exec.Command(name, args...)
	command.Env = env
	command.Dir = dir
	command.Stdin = strings.NewReader(stdin)
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	return stdout.String(), stderr.String(), err
}

func must(t *testing.T, env []string, dir string, stdin string, name string, args ...string) string {
	t.Helper()
	stdout, stderr, err := run(t, env, dir, stdin, name, args...)
	if err != nil {
		t.Fatalf("%s %s: %v\nstdout:\n%s\nstderr:\n%s", name, strings.Join(args, " "), err, stdout, stderr)
	}
	return stdout
}

func setup(t *testing.T) *fixture {
	t.Helper()
	if os.Getenv("TF_ACC") != "1" {
		t.Skip("acceptance tests run only with TF_ACC=1")
	}
	if runtime.GOOS == "windows" {
		t.Skip("the configurations under test use a POSIX shell")
	}
	f := &fixture{
		t:      t,
		tofu:   executable(t, "TOFU_BIN", "tofu"),
		pasejo: executable(t, "PASEJO_BIN", "pasejo"),
	}
	keygen := executable(t, "AGE_KEYGEN_BIN", "age-keygen")
	work := t.TempDir()

	pluginDir := filepath.Join(work, "plugins")
	repository, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	must(t, os.Environ(), repository, "", "go", "build", "-o", filepath.Join(pluginDir, "terraform-provider-pasejo"), ".")

	cliConfig := filepath.Join(work, "tofurc")
	writeFile(t, cliConfig, fmt.Sprintf(`provider_installation {
  dev_overrides {
    "registry.opentofu.org/metio/pasejo" = %q
  }
  direct {}
}
`, pluginDir))

	f.config = filepath.Join(work, "pasejo.toml")
	base := []string{}
	for _, entry := range os.Environ() {
		if !strings.HasPrefix(entry, "PASEJO_") && !strings.HasPrefix(entry, "TF_") {
			base = append(base, entry)
		}
	}
	base = append(base,
		"PASEJO_DATA_DIR="+filepath.Join(work, "pasejo-data"),
		"TF_CLI_CONFIG_FILE="+cliConfig,
		"TF_IN_AUTOMATION=1",
		"CHECKPOINT_DISABLE=1",
	)
	// OpenTofu's environment leaves out PASEJO_CONFIG, so the store is found
	// only through the provider's config attribute.
	f.env = base
	setupEnv := append(append([]string{}, base...), "PASEJO_CONFIG="+f.config)

	identity := filepath.Join(work, "identity")
	// age 1.3 generates classic keys unless asked for post-quantum ones, and
	// pasejo refuses classic recipients for a new store.
	must(t, setupEnv, work, "", keygen, "-pq", "-o", identity)
	recipient := strings.TrimSpace(must(t, setupEnv, work, "", keygen, "-y", identity))
	if !strings.HasPrefix(recipient, "age1pq1") {
		t.Fatalf("age-keygen -pq generated %q, not a post-quantum recipient", recipient)
	}
	must(t, setupEnv, work, "", f.pasejo, "identity", "add", "--global", "--file", identity)
	for _, store := range []string{"main", "other"} {
		must(t, setupEnv, work, "", f.pasejo, "store", "add", "--name", store, "--path", filepath.Join(work, store))
		must(t, setupEnv, work, "", f.pasejo, "recipient", "add", "--store", store, "--public-key", recipient)
	}
	must(t, setupEnv, work, firstLine+"\nusername: "+username+"\n"+lastLine+"\n", f.pasejo, "secret", "add", "--store", "main", "database")
	must(t, setupEnv, work, token, f.pasejo, "secret", "add", "--store", "other", "api/token")
	return f
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

// module writes an OpenTofu module whose provider block points at the
// fixture's pasejo and returns its directory.
func (f *fixture) module(body string) string {
	f.t.Helper()
	dir := f.t.TempDir()
	writeFile(f.t, filepath.Join(dir, "main.tf"), fmt.Sprintf(`terraform {
  required_providers {
    pasejo = {
      source = "metio/pasejo"
    }
  }
}

provider "pasejo" {
  binary = %q
  config = %q
  store  = "main"
}
%s`, f.pasejo, f.config, body))
	return dir
}

func (f *fixture) tofuRun(dir string, args ...string) (string, string, error) {
	f.t.Helper()
	return run(f.t, f.env, dir, "", f.tofu, append(args, "-no-color")...)
}

func TestEphemeralSecretReachesProvisionersButNeitherPlanNorState(t *testing.T) {
	f := setup(t)
	dir := f.module(`
ephemeral "pasejo_secret" "firstLine" {
  secret = "database"
}

ephemeral "pasejo_secret" "username" {
  secret = "database"
  field  = "username"
}

ephemeral "pasejo_secret" "last" {
  secret = "database"
  line   = -1
}

ephemeral "pasejo_secret" "token" {
  secret = "api/token"
  store  = "other"
}

resource "terraform_data" "sink" {
  provisioner "local-exec" {
    command = "printf '%s|%s|%s|%s' \"$FIRST_LINE\" \"$USERNAME\" \"$LAST\" \"$TOKEN\" > ephemeral.txt"
    environment = {
      FIRST_LINE = ephemeral.pasejo_secret.firstLine.value
      USERNAME = ephemeral.pasejo_secret.username.value
      LAST     = ephemeral.pasejo_secret.last.value
      TOKEN    = ephemeral.pasejo_secret.token.value
    }
  }
}
`)
	planOut, planErr, err := f.tofuRun(dir, "plan", "-input=false", "-out=plan.tfplan")
	if err != nil {
		t.Fatalf("tofu plan: %v\n%s\n%s", err, planOut, planErr)
	}
	shownPlan, shownErr, err := f.tofuRun(dir, "show", "-json", "plan.tfplan")
	if err != nil {
		t.Fatalf("tofu show: %v\n%s", err, shownErr)
	}
	applyOut, applyErr, err := f.tofuRun(dir, "apply", "-input=false", "plan.tfplan")
	if err != nil {
		t.Fatalf("tofu apply: %v\n%s\n%s", err, applyOut, applyErr)
	}

	written, err := os.ReadFile(filepath.Join(dir, "ephemeral.txt"))
	if err != nil {
		t.Fatal(err)
	}
	if want := strings.Join([]string{firstLine, username, lastLine, token}, "|"); string(written) != want {
		t.Errorf("the provisioner wrote %q, want %q", written, want)
	}

	plan, err := os.ReadFile(filepath.Join(dir, "plan.tfplan"))
	if err != nil {
		t.Fatal(err)
	}
	state, err := os.ReadFile(filepath.Join(dir, "terraform.tfstate"))
	if err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"plan file":    string(plan),
		"plan JSON":    shownPlan,
		"state":        string(state),
		"plan output":  planOut + planErr,
		"apply output": applyOut + applyErr,
	} {
		for _, secret := range []string{firstLine, lastLine, token} {
			if strings.Contains(content, secret) {
				t.Errorf("the %s contains %q", name, secret)
			}
		}
	}
}

func TestDataSourceSecretLandsInState(t *testing.T) {
	f := setup(t)
	dir := f.module(`
data "pasejo_secret" "username" {
  secret = "database"
  field  = "username"
}

data "pasejo_secret" "token" {
  secret = "api/token"
  store  = "other"
}

output "username" {
  value     = data.pasejo_secret.username.value
  sensitive = true
}

output "token" {
  value     = data.pasejo_secret.token.value
  sensitive = true
}
`)
	applyOut, applyErr, err := f.tofuRun(dir, "apply", "-input=false", "-auto-approve")
	if err != nil {
		t.Fatalf("tofu apply: %v\n%s\n%s", err, applyOut, applyErr)
	}
	if strings.Contains(applyOut+applyErr, token) {
		t.Errorf("the apply output shows the sensitive value")
	}
	for output, want := range map[string]string{"username": username, "token": token} {
		got, stderr, err := f.tofuRun(dir, "output", "-raw", output)
		if err != nil {
			t.Fatalf("tofu output %s: %v\n%s", output, err, stderr)
		}
		if got != want {
			t.Errorf("output %s = %q, want %q", output, got, want)
		}
	}
	state, err := os.ReadFile(filepath.Join(dir, "terraform.tfstate"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(state), token) {
		t.Errorf("the state does not hold the data source's value, which the documentation says it does")
	}
}

func TestMissingFieldFailsWithPasejoError(t *testing.T) {
	f := setup(t)
	dir := f.module(`
ephemeral "pasejo_secret" "port" {
  secret = "database"
  field  = "port"
}

resource "terraform_data" "sink" {
  provisioner "local-exec" {
    command     = "true"
    environment = { PORT = ephemeral.pasejo_secret.port.value }
  }
}
`)
	stdout, stderr, err := f.tofuRun(dir, "plan", "-input=false")
	if err == nil {
		t.Fatalf("tofu plan succeeded although the field does not exist\n%s", stdout)
	}
	output := stdout + stderr
	for _, part := range []string{`Could not read secret "database"`, "port"} {
		if !strings.Contains(output, part) {
			t.Errorf("the error does not contain %q:\n%s", part, output)
		}
	}
	if strings.Contains(output, firstLine) {
		t.Errorf("the error shows the secret's firstLine")
	}
}
