package main

import (
	"errors"
	"math"
	"testing"
)

func TestComputeMetricHealthy(t *testing.T) {
	result, err := ComputeMetric(70, 175)
	if err != nil {
		t.Fatalf("ComputeMetric returned error: %v", err)
	}
	if result.BMI != 22.9 {
		t.Fatalf("BMI = %v, want 22.9", result.BMI)
	}
	if result.Category != "healthy" {
		t.Fatalf("Category = %q, want healthy", result.Category)
	}
	if result.WeightKG != 70 || result.HeightCM != 175 {
		t.Fatalf("normalized input = %v kg, %v cm", result.WeightKG, result.HeightCM)
	}
	if result.Imperial {
		t.Fatal("metric result marked as imperial")
	}
}

func TestComputeImperial(t *testing.T) {
	result, err := ComputeImperial(154, 69)
	if err != nil {
		t.Fatalf("ComputeImperial returned error: %v", err)
	}
	if result.BMI != 22.7 {
		t.Fatalf("BMI = %v, want 22.7", result.BMI)
	}
	if result.Category != "healthy" {
		t.Fatalf("Category = %q, want healthy", result.Category)
	}
	if !result.Imperial {
		t.Fatal("imperial result not marked as imperial")
	}
	if result.WeightKG != 69.9 || result.HeightCM != 175.3 {
		t.Fatalf("normalized input = %v kg, %v cm", result.WeightKG, result.HeightCM)
	}
}

func TestCategorizeBoundaries(t *testing.T) {
	cases := []struct {
		name string
		bmi  float64
		want string
	}{
		{"underweight", 18.4, "underweight"},
		{"healthy lower", 18.5, "healthy"},
		{"healthy upper", 24.9, "healthy"},
		{"overweight lower", 25, "overweight"},
		{"overweight upper", 29.9, "overweight"},
		{"obese", 30, "obese"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := categorize(tc.bmi); got != tc.want {
				t.Fatalf("categorize(%v) = %q, want %q", tc.bmi, got, tc.want)
			}
		})
	}
}

func TestComputeMetricRejectsInvalid(t *testing.T) {
	cases := []struct {
		name string
		kg   float64
		cm   float64
		want error
	}{
		{"zero weight", 0, 175, ErrWeight},
		{"negative height", 70, -1, ErrHeight},
		{"not a number", math.NaN(), 175, ErrWeight},
		{"too tall", 70, 400, ErrHeight},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ComputeMetric(tc.kg, tc.cm)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestComputeImperialRejectsInvalid(t *testing.T) {
	cases := []struct {
		name   string
		lb     float64
		inches float64
		want   error
	}{
		{"zero weight", 0, 69, ErrWeight},
		{"zero height", 154, 0, ErrHeight},
		{"too heavy", 1200, 69, ErrWeight},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := ComputeImperial(tc.lb, tc.inches)
			if !errors.Is(err, tc.want) {
				t.Fatalf("error = %v, want %v", err, tc.want)
			}
		})
	}
}

func TestRound1(t *testing.T) {
	cases := []struct {
		input float64
		want  float64
	}{
		{22.94, 22.9},
		{22.96, 23.0},
		{0, 0},
	}
	for _, tc := range cases {
		if got := round1(tc.input); got != tc.want {
			t.Fatalf("round1(%v) = %v, want %v", tc.input, got, tc.want)
		}
	}
}
