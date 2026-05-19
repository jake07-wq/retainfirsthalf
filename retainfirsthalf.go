package main 

import (
	"fmt"
)

func RetainFirstHalf(str string) string {
	if len(str) <= 1 {
		return str 
	}
	return str [:len (str)/2]
}

func main() {
	fmt.Println(RetainFirstHalf("Hello!")) // Output: Hel
	fmt.Println(RetainFirstHalf("Go"))     // Output: G
	fmt.Println(RetainFirstHalf("A"))      // Output: A
	fmt.Println(RetainFirstHalf(""))       // Output: (empty)
}
