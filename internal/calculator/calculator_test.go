package calculator

import "testing"

type testStruct[T Number] struct {
	a, b     T
	expected T
}

func testSlices[T Number](t *testing.T, tests []testStruct[T], calcFunc func(T, T) T) {
	t.Helper()
	for _, tt := range tests {
		result := calcFunc(tt.a, tt.b)
		if result != tt.expected {
			t.Errorf("Substract(%v, %v) = %v, want %v", tt.a, tt.b, result, tt.expected)
		}
	}
}

func testSlicesWithError[T Number](t *testing.T, tests []testStruct[T], calcFunc func(T, T) (T, error)) {
	t.Helper()
	for _, tt := range tests {
		result, _ := calcFunc(tt.a, tt.b)
		if result != tt.expected {
			t.Errorf("Substract(%v, %v) = %v, want %v", tt.a, tt.b, result, tt.expected)
		}
	}
}

func TestAdd(t *testing.T) {
	if got := Add(1, 2); got != 3 {
		t.Errorf("Add(1,2) = %v, want 3", got)
	}

	if got := Add(122.3, 2123.4); got != 2245.7 {
		t.Errorf("Add(122.3, 2123.4) = %v, want 2245.7", got)
	}

	if got := Add(123132.444123, 88812389.3); got != 8.893552174e+07 {
		t.Errorf("Add(123132.444123, 88812389.3) = %v, want 8.893552174e+07", got)
	}
}

func TestSubstract(t *testing.T) {
	tests := []testStruct[float64]{
		{1, 2, -1},
		{1234, 100, 1134},
		{0, -2, 2},
		{1.21, 2.21, -1},
		{1234.21, 100.31, 1133.9},
		{0, -2.25, 2.25},
		{0, -2.32, 2.32},
	}

	testSlices(t, tests, Substract)
}

func TestMultiply(t *testing.T) {
	tests := []testStruct[float64]{
		{1, 2, 2},
		{0, -2, 0},
		{1.2, 22.4, 26.88},
	}

	testSlices(t, tests, Multiply)
}

func TestDivision(t *testing.T) {
	tests := []testStruct[float64]{
		{1, 2, 0.5},
		{0, -2, 0},
		{100, 10, 10},
	}

	testSlicesWithError(t, tests, Divide)

	_, err := Divide(10, 0)
	if err == nil {
		t.Error("expected error by division by zero, got nil")
	}
}

func TestDivisionWithLeftPart(t *testing.T) {
	tests := []testStruct[int]{
		{1, 2, 1},
		{12, 4, 0},
		{17, 7, 3},
	}

	testSlicesWithError(t, tests, DivideWithLeftPart)

	_, err := DivideWithLeftPart(10, 0)
	if err == nil {
		t.Error("expected error by division with left part by zero, got nil")
	}
}
