package pkg

import "context"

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

