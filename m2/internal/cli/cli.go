package cli

type CLI struct {
	programName  string
	programBrief string
}

type Spec[T any] func(o T) T

func NewCLI(specs ...Spec[CLI]) CLI {
	cli := CLI{}
	for _, applySpec := range specs {
		cli = applySpec(cli)
	}
	return cli
}

func Name(name string) Spec[CLI] {
	return func(c CLI) CLI {
		c.programName = name
		return c
	}
}

func Brief(brief string) Spec[CLI] {
	return func(c CLI) CLI {
		c.programBrief = brief
		return c
	}
}
