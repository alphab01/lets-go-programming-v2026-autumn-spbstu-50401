package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
)

func PrefixDecoratorFunc(ctx context.Context, inp chan string, out chan string) error {
	for {
		select {
			case <- ctx.Done():
				return nil
			case str, err := <- inp:
				if (!err) {
					return nil
				}
				if (strings.Contains(str, "no decorator")) {
					er2 := errors.New("can’t be decorated")
					return er2
				}
				if ((len(str) >= 10 && str[:10] != "decorated:") || len(str) < 10) {
					str = "decorated: " + str
				}
				select {
					case out <- str:
					case <- ctx.Done():
						return nil
				}
		}
	}
}

func SeparatorFunc(ctx context.Context, inp chan string, out []chan string) error {
	var ite int = 0
	for {
		str, err := <- inp
		if (!err) {
			return nil
		}
		out[ite] <- str
		ite++
		if (ite == len(out) - 1) {
			ite = 0
		}
	}
	return nil
}

func main() {
	fmt.Println("GOOOOOOOOOOOOOOOOOOOOOOPHER")
}
