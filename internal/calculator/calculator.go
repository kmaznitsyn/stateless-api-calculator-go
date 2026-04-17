package calculator

import (
	"fmt"
	"math"
	"reflect"
)

type Number interface {
	~int | ~float32 | ~float64
}

func round[T Number](num T) T {
	if reflect.TypeOf(num) == reflect.TypeOf(0) {
		return num
	}
	pow := math.Pow(10, float64(2))
	return (T)(math.Round(float64(num)*pow) / pow)
}

func Add[T Number](a T, b T) T {
	return round(a + b)
}

func Multiply[T Number](a, b T) T {
	return a * b
}

func Divide[T Number](a T, b T) (T, error) {
	if b == 0 {
		return 0, fmt.Errorf("Fehler bei der Division")
	}
	return a / b, nil
}

func Substract[T Number](a, b T) T {
	result := a - b
	if reflect.TypeOf(result) == reflect.TypeOf(0) {
		return result
	}
	return round(result)
}

func DivideWithLeftPart(a int, b int) (int, error) {
	if b == 0 {
		return 0, fmt.Errorf("Fehler bei der Division")
	}
	return a % b, nil
}
