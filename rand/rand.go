package rand

/*
#include <stdlib.h>
*/
import "C"

// 引用元: [C? Go? Cgo! - The Go Programming Language](https://go.dev/blog/cgo)

// Random returns a pseudo-random number using the C standard library's random() function.
// The returned value is converted from C.long to Go int.
//
// Note: This function relies on CGO to call the C standard library's random() function.
// For cryptographic purposes, use crypto/rand instead.
func Random() int {
	return int(C.random())
}

// Seed initializes the random number generator with the given seed value.
// It sets the starting point for the pseudo-random number sequence.
func Seed(i int) {
	C.srandom(C.uint(i))
}
