package cli

import (
	"manage2/internal/cli/opt"
)

type Command struct {
	Path string
	Opts []opt.Option
}
