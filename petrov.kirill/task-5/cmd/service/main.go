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
		if (len(str) > 10) {
			if (str[:10] != "decorated:" && str[:10] != "no decorat") {
				str = "decorated: " + str
				out <- str
			} else if (str[:10] == "decorated:") {
				out <- str
			} else if (str[:10] != "decorated:" && len(str) > 11) {
				fmt.Println("err")
			}
		}
		out <- str
	}
}

func main() {
	fmt.Println("GOOOOOOOOOOOOOOOOOOOOOOPHER")
}
