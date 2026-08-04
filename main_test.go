package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRunMetricText(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--kg", "70", "--cm", "175"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	output := stdout.String()
	if !strings.Contains(output, "BMI: 22.9") {
		t.Fatalf("output missing BMI: %q", output)
	}
	if !strings.Contains(output, "Category: healthy") {
		t.Fatalf("output missing category: %q", output)
	}
}

func TestRunImperialJSON(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--lb", "154", "--in", "69", "--json"}, &stdout, &stderr)
	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %q", code, stderr.String())
	}
	var result Result
	if err := json.Unmarshal(stdout.Bytes(), &result); err != nil {
		t.Fatalf("decode JSON: %v", err)
	}
	if result.BMI != 22.7 {
		t.Fatalf("BMI = %v, want 22.7", result.BMI)
	}
	if !result.Imperial {
		t.Fatal("JSON result not marked as imperial")
	}
}

func TestRunRejectsMixedUnits(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--kg", "70", "--cm", "175", "--lb", "154", "--in", "69"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "mix metric and imperial") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunRequiresCompleteInput(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--kg", "70"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "both --kg and --cm") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunRejectsPositionalArguments(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--kg", "70", "--cm", "175", "extra"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "unexpected arguments") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}

func TestRunRejectsOutOfRange(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run([]string{"--kg", "1", "--cm", "175"}, &stdout, &stderr)
	if code != 2 {
		t.Fatalf("exit code = %d, want 2", code)
	}
	if !strings.Contains(stderr.String(), "weight out of range") {
		t.Fatalf("stderr = %q", stderr.String())
	}
}
