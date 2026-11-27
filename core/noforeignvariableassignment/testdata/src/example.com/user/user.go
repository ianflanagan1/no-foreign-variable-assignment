// Package user gives another package's variables new values.
package user

import (
	"io"

	. "example.com/dotlib"
	"example.com/lib"
)

// Assign gives each variable a new value.
func Assign() {
	lib.V = 1           // want `assigns lib.V`
	lib.V += 1          // want `assigns lib.V`
	lib.V++             // want `assigns lib.V`
	lib.S.F = 2         // want `assigns lib.S`
	lib.S.A[0] = 1      // want `assigns lib.S`
	lib.Arr[1] = 1      // want `assigns lib.Arr`
	io.EOF = nil        // want `assigns io.EOF`
	W = 1               // want `assigns dotlib.W`
	var x int
	lib.V, x = 1, x // want `assigns lib.V`
	for lib.V = range 3 { // want `assigns lib.V`
	}
	_ = x
}

// Address takes the address of each variable, or of part of it, through which code could assign it.
func Address() {
	p := &lib.V      // want `takes the address of lib.V`
	q := &lib.S.F    // want `takes the address of lib.S`
	s := lib.Arr[:]  // want `takes the address of lib.Arr`
	lib.Counter.Set() // want `takes the address of lib.Counter`
	f := lib.Counter.Set // want `takes the address of lib.Counter`
	_, _, _, _ = p, q, s, f
}
