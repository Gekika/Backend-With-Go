// Measure teh difference between string concatenation and using join

package main

import (
	"fmt"
	"os"
	"strings"
	"time"
)

func main() {
	// Version 1: string concatenation in a loop
	start := time.Now()
	var s, sep string
	for i := 1; i < len(os.Args); i++ {
		s += sep + os.Args[i]
		sep = " "
	}
	fmt.Printf("concat: %v\n", time.Since(start))

	// Version 2: strings.Join
	start = time.Now()
	fmt.Println(strings.Join(os.Args[1:], " "))
	fmt.Printf("join:   %v\n", time.Since(start))
}
