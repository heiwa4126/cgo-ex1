package rand
/*
#include <stdlib.h>
*/
import "C"

// 引用元: [C? Go? Cgo! - The Go Programming Language](https://go.dev/blog/cgo)


func Random() int {
    return int(C.random())
}

func Seed(i int) {
    C.srandom(C.uint(i))
}
