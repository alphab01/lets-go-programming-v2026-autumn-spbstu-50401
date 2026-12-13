package main

import (
	"context"
	"fmt"
)

func PrefixDecoratorFunc(ctx context.Context, inp chan string, out chan string) {
	for {
		str, err := <- inp
		if (err != true) {
			break
		}
		out <- str

	}
}

func main() {
	fmt.Println("GOOOOOOOOOOOOOOOOOOOOOOPHER")
}
