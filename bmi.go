package main

import (
	"errors"
	"fmt"
	"math"
)

const (
	minWeightKG = 2.0
	maxWeightKG = 500.0
	minHeightCM = 30.0
	maxHeightCM = 305.0
	minWeightLB = 5.0
	maxWeightLB = 1100.0
	minHeightIN = 12.0
	maxHeightIN = 120.0
)

var (
	// ErrWeight marks inputs outside the supported weight range.
	ErrWeight = errors.New("weight out of range")
	// ErrHeight marks inputs outside the supported height range.
	ErrHeight = errors.New("height out of range")
)

// Result is the normalized BMI report returned by the calculation helpers.
type Result struct {
	BMI      float64 `json:"bmi"`
	Category string  `json:"category"`
	WeightKG float64 `json:"weight_kg"`
	HeightCM float64 `json:"height_cm"`
	Imperial bool    `json:"imperial"`
}

// ComputeMetric calculates BMI from kilograms and centimetres.
func ComputeMetric(kg, cm float64) (Result, error) {
	if err := validateWeightKG(kg); err != nil {
		return Result{}, err
	}
	if err := validateHeightCM(cm); err != nil {
		return Result{}, err
	}
	return buildResult(kg, cm, false), nil
}

// ComputeImperial calculates BMI from pounds and inches.
func ComputeImperial(lb, inches float64) (Result, error) {
	if err := validateWeightLB(lb); err != nil {
		return Result{}, err
	}
	if err := validateHeightIN(inches); err != nil {
		return Result{}, err
	}
	kg := lb * 0.45359237
	cm := inches * 2.54
	return buildResult(kg, cm, true), nil
}

func buildResult(kg, cm float64, imperial bool) Result {
	bmi := kg / math.Pow(cm/100, 2)
	return Result{
		BMI:      round1(bmi),
		Category: categorize(bmi),
		WeightKG: round1(kg),
		HeightCM: round1(cm),
		Imperial: imperial,
	}
}

func categorize(bmi float64) string {
	switch {
	case bmi < 18.5:
		return "underweight"
	case bmi < 25:
		return "healthy"
	case bmi < 30:
		return "overweight"
	default:
		return "obese"
	}
}

func round1(value float64) float64 {
	return math.Round(value*10) / 10
}

func validateWeightKG(kg float64) error {
	if !finite(kg) || kg < minWeightKG || kg > maxWeightKG {
		return fmt.Errorf("%w: %.1f kg", ErrWeight, kg)
	}
	return nil
}

func validateHeightCM(cm float64) error {
	if !finite(cm) || cm < minHeightCM || cm > maxHeightCM {
		return fmt.Errorf("%w: %.1f cm", ErrHeight, cm)
	}
	return nil
}

func validateWeightLB(lb float64) error {
	if !finite(lb) || lb < minWeightLB || lb > maxWeightLB {
		return fmt.Errorf("%w: %.1f lb", ErrWeight, lb)
	}
	return nil
}

func validateHeightIN(inches float64) error {
	if !finite(inches) || inches < minHeightIN || inches > maxHeightIN {
		return fmt.Errorf("%w: %.1f in", ErrHeight, inches)
	}
	return nil
}

func finite(value float64) bool {
	return !math.IsNaN(value) && !math.IsInf(value, 0)
}
