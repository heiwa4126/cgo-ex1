package main
import "fmt"
import "github.com/heiwa4126/cgo-ex1/rand"

func main() {
		fmt.Println("Hello, World!")
		rand.Seed(42)
		fmt.Println("Random number:", rand.Random())
}
