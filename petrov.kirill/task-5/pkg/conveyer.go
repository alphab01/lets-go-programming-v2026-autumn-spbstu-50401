package pkg

import (
	"context"
	"errors"
	"sync"
)

func New(size int) con {
	var Con con = con{siz: uint(size), chans: make(map[string]chan string), funcs: nil}
	return Con
}

type con struct {
	siz uint
	chans map[string]chan string
	funcs []func(context.Context) error
}

func (Con *con) RegisterDecorator(fn func(ctx context.Context, inp chan string, out chan string) error, inp string, out string){
	if (Con.chans[inp] == nil) {
		Con.chans[inp] = make(chan string, Con.siz)
	}
	if (Con.chans[out] == nil) {
		Con.chans[out] = make(chan string, Con.siz)
	}
	Con.funcs = append(Con.funcs, func(ctx context.Context) error {return fn(ctx, Con.chans[inp], Con.chans[out])})
}

func (Con *con) RegisterSeparator(fn func(ctx context.Context, inp chan string, out []chan string) error, inp string, out []string) {
	if (Con.chans[inp] == nil){
		Con.chans[inp] = make(chan string, Con.siz)
	}
	var ous []chan string
	for _, m := range out {
		if (Con.chans[m] == nil) {
			Con.chans[m] = make(chan string, Con.siz)
		}
		ous = append(ous, Con.chans[m])
	}
	Con.funcs = append(Con.funcs, func(ctx context.Context) error {return fn(ctx, Con.chans[inp], ous)})
}

func (Con *con) RegisterMultiplexer(fn func(ctx context.Context, inp []chan string, out chan string) error, inp []string, out string){
	if (Con.chans[out] == nil){
		Con.chans[out] = make(chan string, Con.siz)
	}
	var ins []chan string
	for _, m := range inp {
		if (Con.chans[m] == nil) {
			Con.chans[m] = make(chan string, Con.siz)
		}
		ins = append(ins, Con.chans[m])
	}
	Con.funcs = append(Con.funcs, func(ctx context.Context) error {return fn(ctx, ins, Con.chans[out])})
}

func (Con *con) Run(ctx context.Context) error{
	ct2, can := context.WithCancel(ctx)
	defer can()
	stf := make(chan error, 1)
	var wag sync.WaitGroup
	for _, fn := range Con.funcs {
		wag.Add(1)
		go func(fn func(context.Context) error){
			defer wag.Done()
			err := fn(ct2)
			if (err != nil){
				select {
				case stf <- err:
				default:
				}
				can()
			}
		}(fn)
	}
	<- ct2.Done()
	can()
	wag.Wait()
	for _, cha := range Con.chans {
		close(cha)
	}
	select{
		case err := <- stf:
			return err
		default:
			return nil
	}
}

func (Con *con) Send(inp string, dat string) error{
	ret, err := Con.chans[inp]
	if (!err) {
		er2 := errors.New("chan not found")
		return er2
	}
	ret <- dat
	return nil
}

func (Con *con) Recv(out string) (string, error) {
	ret, err := Con.chans[out]
	if (!err){
		er2 := errors.New("chan not found")
		return "", er2
	}
	str, er2 := <- ret
	if (!er2) {
		return "undefined", nil
	}
	return str, nil
}

