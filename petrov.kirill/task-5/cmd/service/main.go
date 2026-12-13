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
		_, er3 := <- ctx.Done()
		if (err && !er3) {
			if (err != true) {
				break
			}
			if (strings.Contains(str, "no decorator")) {
				er2 := errors.New("can’t be decorated")
				return er2
			}
			if ((len(str) >= 10 && str[:10] != "decorated:") || len(str) < 10) {
				str = "decorated: " + str
			}
			out <- str
		} else if (!err && er3) {
			break
		}
	}
	return nil
}

func main() {
	fmt.Println("GOOOOOOOOOOOOOOOOOOOOOOPHER")
}
