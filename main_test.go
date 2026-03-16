package main

import (
	"math"
	"testing"
)

func presqueEgal(a, b float64) bool {
	const epsilon = 1e-9
	return math.Abs(a-b) < epsilon
}

func TestOperationsDeBase(t *testing.T) {
	tests := []struct {
		expr string
		want float64
	}{
		{"1+2", 3},
		{"5-3", 2},
		{"4*3", 12},
		{"8/2", 4},
		{"10%3", 1},
		{"2^3", 8},
	}

	for _, tt := range tests {
		got, err := evaluer(tt.expr)
		if err != nil {
			t.Fatalf("erreur inattendue pour %s : %v", tt.expr, err)
		}
		if !presqueEgal(got, tt.want) {
			t.Fatalf("%s = %v, attendu %v", tt.expr, got, tt.want)
		}
	}
}

func TestPriorites(t *testing.T) {
	tests := []struct {
		expr string
		want float64
	}{
		{"1+2*3", 7},
		{"(1+2)*3", 9},
		{"2^3^2", 512},
		{"4+3*2^2", 16},
	}

	for _, tt := range tests {
		got, err := evaluer(tt.expr)
		if err != nil {
			t.Fatalf("erreur inattendue pour %s : %v", tt.expr, err)
		}
		if !presqueEgal(got, tt.want) {
			t.Fatalf("%s = %v, attendu %v", tt.expr, got, tt.want)
		}
	}
}

func TestMoinsUnaire(t *testing.T) {
	tests := []struct {
		expr string
		want float64
	}{
		{"-5", -5},
		{"-5+2", -3},
		{"-(2+3)", -5},
		{"-2^2", -4},
	}

	for _, tt := range tests {
		got, err := evaluer(tt.expr)
		if err != nil {
			t.Fatalf("erreur inattendue pour %s : %v", tt.expr, err)
		}
		if !presqueEgal(got, tt.want) {
			t.Fatalf("%s = %v, attendu %v", tt.expr, got, tt.want)
		}
	}
}

func TestFonctions(t *testing.T) {
	tests := []struct {
		expr string
		want float64
	}{
		{"sqrt(9)", 3},
		{"abs(-5)", 5},
		{"floor(2.9)", 2},
		{"ceil(2.1)", 3},
		{"round(2.5)", 3},
		{"sin(0)", 0},
		{"cos(0)", 1},
		{"log(e)", 1},
	}

	for _, tt := range tests {
		got, err := evaluer(tt.expr)
		if err != nil {
			t.Fatalf("erreur inattendue pour %s : %v", tt.expr, err)
		}
		if !presqueEgal(got, tt.want) {
			t.Fatalf("%s = %v, attendu %v", tt.expr, got, tt.want)
		}
	}
}

func TestConstantes(t *testing.T) {
	tests := []struct {
		expr string
		want float64
	}{
		{"pi", math.Pi},
		{"e", math.E},
		{"sin(pi/2)", 1},
	}

	for _, tt := range tests {
		got, err := evaluer(tt.expr)
		if err != nil {
			t.Fatalf("erreur inattendue pour %s : %v", tt.expr, err)
		}
		if !presqueEgal(got, tt.want) {
			t.Fatalf("%s = %v, attendu %v", tt.expr, got, tt.want)
		}
	}
}

func TestErreurs(t *testing.T) {
	tests := []string{
		"1/0",
		"(1+2",
		"1+",
		"abc",
	}

	for _, expr := range tests {
		_, err := evaluer(expr)
		if err == nil {
			t.Fatalf("erreur attendue pour %s", expr)
		}
	}
}
