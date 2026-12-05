// SPDX-FileCopyrightText: The terraform-provider-pasejo Authors
// SPDX-License-Identifier: 0BSD

// Package pasejo runs `pasejo secret resolve` and reads its answer.
package pasejo

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// DefaultBinary is the executable looked up on PATH when no binary is configured.
const DefaultBinary = "pasejo"

// Reference names one value inside a secret, in the shape `pasejo secret
// resolve` reads: the secret, optionally its store, and at most one of line
// or field. Without line or field pasejo selects line 1.
type Reference struct {
	Secret string  `json:"secret"`
	Store  *string `json:"store,omitempty"`
	Line   *int64  `json:"line,omitempty"`
	Field  *string `json:"field,omitempty"`
}

// Invocation is one run of an external command.
type Invocation struct {
	Binary string
	Args   []string
	Env    []string
	Stdin  []byte
}

// Runner runs an invocation and returns its stdout and stderr.
type Runner func(ctx context.Context, invocation Invocation) (stdout, stderr []byte, err error)

// Client resolves references through a pasejo binary.
type Client struct {
	// Binary is the pasejo executable, a path or a name looked up on PATH.
	Binary string
	// Config is the pasejo configuration file, passed as PASEJO_CONFIG.
	// Empty inherits the variable from the environment.
	Config string
	// Store is the store of references that name none, passed as --store.
	// Empty leaves the choice to pasejo.
	Store string
	// Run runs pasejo; nil runs it as a child process.
	Run Runner
}

// Invocation returns the command that resolves the references.
func (c *Client) Invocation(references map[string]Reference) (Invocation, error) {
	// The "secret" key holds the path of a secret, never its value.
	input, err := json.Marshal(references) // #nosec G117
	if err != nil {
		return Invocation{}, fmt.Errorf("encoding the references: %w", err)
	}
	binary := c.Binary
	if binary == "" {
		binary = DefaultBinary
	}
	args := []string{"secret", "resolve"}
	if c.Store != "" {
		args = append(args, "--store", c.Store)
	}
	return Invocation{
		Binary: binary,
		Args:   args,
		Env:    environment(os.Environ(), c.Config),
		Stdin:  input,
	}, nil
}

// Resolve returns the value of every reference under the same name. pasejo
// answers all or nothing, so an error means no value was read.
func (c *Client) Resolve(ctx context.Context, references map[string]Reference) (map[string]string, error) {
	invocation, err := c.Invocation(references)
	if err != nil {
		return nil, err
	}
	run := c.Run
	if run == nil {
		run = execute
	}
	stdout, stderr, err := run(ctx, invocation)
	if err != nil {
		return nil, failure(invocation, err, stderr)
	}
	return parse(stdout, references)
}

// environment replaces PASEJO_CONFIG in base when config is set.
func environment(base []string, config string) []string {
	if config == "" {
		return base
	}
	env := make([]string, 0, len(base)+1)
	for _, entry := range base {
		if !strings.HasPrefix(entry, "PASEJO_CONFIG=") {
			env = append(env, entry)
		}
	}
	return append(env, "PASEJO_CONFIG="+config)
}

// parse reads pasejo's answer and checks that it holds every reference.
func parse(stdout []byte, references map[string]Reference) (map[string]string, error) {
	var values map[string]string
	if err := json.Unmarshal(stdout, &values); err != nil {
		// The output holds secret values, so the error must not quote it.
		return nil, errors.New("pasejo secret resolve printed something other than a JSON object of strings")
	}
	for name := range references {
		if _, ok := values[name]; !ok {
			return nil, fmt.Errorf("pasejo secret resolve printed no value for %q", name)
		}
	}
	return values, nil
}

// failure describes a failed run with pasejo's own error message.
func failure(invocation Invocation, err error, stderr []byte) error {
	command := strings.Join(append([]string{invocation.Binary}, invocation.Args...), " ")
	message := strings.TrimSpace(string(stderr))
	if message == "" {
		return fmt.Errorf("%s: %w", command, err)
	}
	return fmt.Errorf("%s: %w\n%s", command, err, message)
}

// execute runs the invocation as a child process. pasejo reads its
// references from stdin, so stdin carries no terminal.
func execute(ctx context.Context, invocation Invocation) ([]byte, []byte, error) {
	// The binary is the provider's own configuration, chosen by whoever
	// writes the OpenTofu configuration.
	command := exec.CommandContext(ctx, invocation.Binary, invocation.Args...) // #nosec G204
	command.Env = invocation.Env
	command.Stdin = bytes.NewReader(invocation.Stdin)
	var stdout, stderr bytes.Buffer
	command.Stdout = &stdout
	command.Stderr = &stderr
	err := command.Run()
	return stdout.Bytes(), stderr.Bytes(), err
}
