package main

import (
	"context"
	"errors"
	"fmt"
)

func PrefixDecoratorFunc(ctx context.Context, inp chan string, out chan string) error {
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
				er2 := errors.New("can’t be decorated")
				return er2
			}
		}
		out <- str
	}
	return nil
}

func main() {
	fmt.Println("GOOOOOOOOOOOOOOOOOOOOOOPHER")
}
