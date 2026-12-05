// SPDX-FileCopyrightText: The terraform-provider-pasejo Authors
// SPDX-License-Identifier: 0BSD

package pasejo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestInvocationEncodesReferencesInTheShapePasejoReads(t *testing.T) {
	client := Client{}
	invocation, err := client.Invocation(map[string]Reference{
		"first": {Secret: "database"},
		"user":  {Secret: "database", Store: new("work"), Field: new("username")},
		"last":  {Secret: "notes", Line: new(int64(-1))},
	})
	if err != nil {
		t.Fatal(err)
	}
	want := `{"first":{"secret":"database"},` +
		`"last":{"secret":"notes","line":-1},` +
		`"user":{"secret":"database","store":"work","field":"username"}}`
	if string(invocation.Stdin) != want {
		t.Errorf("stdin = %s, want %s", invocation.Stdin, want)
	}
	if invocation.Binary != DefaultBinary {
		t.Errorf("binary = %q, want %q", invocation.Binary, DefaultBinary)
	}
	if !slices.Equal(invocation.Args, []string{"secret", "resolve"}) {
		t.Errorf("args = %q", invocation.Args)
	}
}

func TestInvocationPassesTheConfiguredBinaryAndStore(t *testing.T) {
	client := Client{Binary: "/opt/pasejo", Store: "work"}
	invocation, err := client.Invocation(map[string]Reference{})
	if err != nil {
		t.Fatal(err)
	}
	if invocation.Binary != "/opt/pasejo" {
		t.Errorf("binary = %q", invocation.Binary)
	}
	if !slices.Equal(invocation.Args, []string{"secret", "resolve", "--store", "work"}) {
		t.Errorf("args = %q", invocation.Args)
	}
}

func TestEnvironmentReplacesPasejoConfigOnlyWhenConfigured(t *testing.T) {
	base := []string{"HOME=/home/a", "PASEJO_CONFIG=/old.toml", "PASEJO_CONFIG_EXTRA=x"}
	if got := environment(base, ""); !slices.Equal(got, base) {
		t.Errorf("environment without config = %q", got)
	}
	got := environment(base, "/new.toml")
	want := []string{"HOME=/home/a", "PASEJO_CONFIG_EXTRA=x", "PASEJO_CONFIG=/new.toml"}
	if !slices.Equal(got, want) {
		t.Errorf("environment = %q, want %q", got, want)
	}
}

func TestResolveReturnsTheValuesPasejoPrints(t *testing.T) {
	client := Client{Run: func(context.Context, Invocation) ([]byte, []byte, error) {
		return []byte(`{"first":"hunter2","user":"alice"}` + "\n"), nil, nil
	}}
	values, err := client.Resolve(context.Background(), map[string]Reference{
		"first": {Secret: "database"},
		"user":  {Secret: "database", Field: new("username")},
	})
	if err != nil {
		t.Fatal(err)
	}
	if values["first"] != "hunter2" || values["user"] != "alice" {
		t.Errorf("values = %q", values)
	}
}

func TestResolveRefusesAnAnswerWithoutEveryReference(t *testing.T) {
	client := Client{Run: func(context.Context, Invocation) ([]byte, []byte, error) {
		return []byte(`{"first":"hunter2"}`), nil, nil
	}}
	_, err := client.Resolve(context.Background(), map[string]Reference{
		"first": {Secret: "database"},
		"user":  {Secret: "database", Field: new("username")},
	})
	if err == nil || !strings.Contains(err.Error(), `"user"`) {
		t.Errorf("err = %v, want one naming the missing reference", err)
	}
}

func TestResolveNeverQuotesOutputItCannotParse(t *testing.T) {
	client := Client{Run: func(context.Context, Invocation) ([]byte, []byte, error) {
		return []byte(`hunter2`), nil, nil
	}}
	_, err := client.Resolve(context.Background(), map[string]Reference{"first": {Secret: "database"}})
	if err == nil {
		t.Fatal("Resolve accepted output that is not JSON")
	}
	if strings.Contains(err.Error(), "hunter2") {
		t.Errorf("err = %v quotes the output", err)
	}
}

func TestResolveReportsPasejoErrorMessage(t *testing.T) {
	client := Client{Run: func(context.Context, Invocation) ([]byte, []byte, error) {
		return nil, []byte("Error: could not resolve the value of user\n"), errors.New("exit status 1")
	}}
	_, err := client.Resolve(context.Background(), map[string]Reference{"user": {Secret: "database"}})
	if err == nil {
		t.Fatal("Resolve succeeded although pasejo failed")
	}
	for _, part := range []string{"pasejo secret resolve", "exit status 1", "could not resolve the value of user"} {
		if !strings.Contains(err.Error(), part) {
			t.Errorf("err = %q, want it to contain %q", err, part)
		}
	}
}

// TestHelperProcess stands in for pasejo when the tests start the test
// binary itself as a child process.
func TestHelperProcess(t *testing.T) {
	if os.Getenv("PASEJO_TEST_HELPER") != "1" {
		t.Skip("runs only as a child of TestExecuteRunsAChildProcess")
	}
	input, err := io.ReadAll(os.Stdin)
	if err != nil {
		os.Exit(2)
	}
	var references map[string]Reference
	if err := json.Unmarshal(input, &references); err != nil {
		os.Exit(3)
	}
	answer := map[string]string{}
	for name, reference := range references {
		answer[name] = reference.Secret + "|" + os.Getenv("PASEJO_CONFIG") + "|" + strings.Join(os.Args[len(os.Args)-2:], " ")
	}
	output, err := json.Marshal(answer)
	if err != nil {
		os.Exit(4)
	}
	fmt.Fprintln(os.Stderr, "written to stderr")
	_, _ = os.Stdout.Write(output)
	os.Exit(0)
}

func TestExecuteRunsAChildProcess(t *testing.T) {
	t.Setenv("PASEJO_TEST_HELPER", "1")
	client := Client{Binary: os.Args[0], Config: "/tmp/pasejo.toml"}
	invocation, err := client.Invocation(map[string]Reference{"first": {Secret: "database"}})
	if err != nil {
		t.Fatal(err)
	}
	invocation.Args = append([]string{"-test.run=^TestHelperProcess$", "--"}, invocation.Args...)
	stdout, stderr, err := execute(context.Background(), invocation)
	if err != nil {
		t.Fatalf("execute: %v (stderr %s)", err, stderr)
	}
	values, err := parse(stdout, map[string]Reference{"first": {Secret: "database"}})
	if err != nil {
		t.Fatal(err)
	}
	if want := "database|/tmp/pasejo.toml|secret resolve"; values["first"] != want {
		t.Errorf("value = %q, want %q", values["first"], want)
	}
	if !strings.Contains(string(stderr), "written to stderr") {
		t.Errorf("stderr = %q", stderr)
	}
}
