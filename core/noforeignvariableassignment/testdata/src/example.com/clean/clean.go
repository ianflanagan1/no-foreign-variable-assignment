// Package clean reads other packages' variables, writes through the pointers and slices they hold, and assigns
// its own variables, and must pass.
package clean

import "example.com/lib"

var own int

// Use reads and assigns.
func Use() int {
	own = lib.V + lib.S.F + lib.Arr[0] + lib.Counter.Get()
	lib.P.F = 1
	lib.P.Set()
	lib.Sl[0] = 1
	s := lib.Sl[:]
	V := 2
	V++
	return own + len(s) + V
}
