package services

import (
	"errors"
	"strings"
)

func ConvertLength(value float64, fromUnit, toUnit string) (float64, error) {
	unitsToMeters := map[string]float64{
		"millimeters": 0.001,
		"centimeters": 0.01,
		"meters":      1,
		"kilometers":  1000,
		"inch":        0.0254,
		"feet":        0.3048,
		"yard":        0.9144,
		"mile":        1609.34,
	}

	from := strings.ToLower(fromUnit)
	to := strings.ToLower(toUnit)

	fromRate, fromExist := unitsToMeters[from]
	toRate, toExist := unitsToMeters[to]

	if !fromExist || !toExist {
		return 0, errors.New("Unsupported unit provided")
	}

	return (value * fromRate) / toRate, nil
}

func ConvertWeight(value float64, fromUnit, toUnit string) (float64, error) {
	weightToGrams := map[string]float64{
		"milligrams": 0.001,
		"grams":      1,
		"kilograms":  1000,
		"ounce":      28.3495,
		"pound":      453.592,
	}

	from := strings.ToLower(fromUnit)
	to := strings.ToLower(toUnit)

	fromRate, fromExist := weightToGrams[from]
	toRate, toExist := weightToGrams[to]

	if !fromExist || !toExist {
		return 0, errors.New("Unsupported unit provided")
	}

	return (value * fromRate) / toRate, nil
}

func ConvertTemperature(value float64, fromUnit, toUnit string) (float64, error) {
	from := strings.ToLower(fromUnit)
	to := strings.ToLower(toUnit)

	if from == to {
		return value, nil
	}

	var valueInCelsius float64

	switch from {
	case "celsius":
		valueInCelsius = value
	case "fahrenheit":
		valueInCelsius = (value - 32) * 5 / 9
	case "kelvin":
		valueInCelsius = value - 273.15
	default:
		return 0, errors.New("Unsupported unit provided")
	}

	switch to {
	case "celsius":
		return valueInCelsius, nil
	case "fahrenheit":
		return (valueInCelsius * 9 / 5) + 32, nil
	case "kelvin":
		return valueInCelsius + 273.15, nil
	default:
		return 0, errors.New("Unsupported unit provided")
	}
}
