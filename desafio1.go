package main

import "fmt"

func main() {
	for i := 0; i <= 100; i++ {
		if i%3 == 0 {
			fmt.Printf("Divizivel por 3: %d\n", i)
		}
	}

	for i := 0; i <= 100; i++ {
		if i%3 == 0 && !(i%5 == 0) {
			fmt.Printf("Pin\n")
		} else if i%5 == 0 && !(i%3 == 0) {
			fmt.Printf("Pan\n")
		} else if i%3 == 0 && i%5 == 0 {
			fmt.Printf("PinPan\n")
		} else {
			fmt.Printf("%d\n", i)
		}
	}
}
