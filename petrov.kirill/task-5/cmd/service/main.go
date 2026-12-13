package main

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"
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
		select {
		case str, err := <- inp:
			if (!err) {
				return nil
			}
			select {
			case out[ite] <- str:
			case <- ctx.Done():
				return nil
			}
			ite++
			if (ite == len(out)) {
				ite = 0
			}
		case <- ctx.Done():
			return nil
		}
	}
}

func MultiplexerFunc(ctx context.Context, inp []chan string, out chan string) error {
	var wag sync.WaitGroup
	var ite int = 0
	for {
		select {
			case str, err := <- inp[ite]:
				if (!err) {
					return nil
				}
				if (!strings.Contains(str, "no multiplexer")) {
					wag.Add(1)
					go func() {
						defer wag.Done()
						select {
							case out <- str:
							case <- ctx.Done():
								return
						}
					} ()
				}
			case <- ctx.Done():
				return nil
		}
	}
	wag.Wait()
}

func main() {
	fmt.Println("GOOOOOOOOOOOOOOOOOOOOOOPHER")
}
