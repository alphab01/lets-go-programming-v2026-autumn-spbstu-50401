package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

func PrefixDecoratorFunc(ctx context.Context, inp chan string, out chan string) error {
	for {
		str, err := <- inp
		if (err != true) {
			break
		}
		if (len(str) >= 10) {
			if (str[:10] != "decorated:" && strings.Contains(str, "no decorator")) {
				str = "decorated: " + str
			} else {
				er2 := errors.New("can’t be decorated")
				return er2
			}
		} else {
			str = "decorated: " + str
		}
		out <- str
	}
	return nil
}

func main() {
	fmt.Println("GOOOOOOOOOOOOOOOOOOOOOOPHER")
}
