// Package lib declares the variables the other fixtures assign.
package lib

// V is an int.
var V int

// S is a struct held in the variable itself.
var S struct {
	F int
	A [2]int
}

// Arr is an array held in the variable itself.
var Arr [3]int

// Sl is a slice, whose elements live outside the variable.
var Sl []int

// T has a method that changes it.
type T struct{ F int }

// Set changes t.
func (t *T) Set() { t.F = 1 }

// Get reads t.
func (t T) Get() int { return t.F }

// Counter is a T held in the variable itself.
var Counter T

// P points to a T held outside the variable.
var P = &T{}
