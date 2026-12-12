package opt

// ArgIsShortOpts returns True if arg is a short-opt or sequence of short-opts,
// such as -a or -abc.
func ArgIsShortOpts(arg string) bool {
	return len(arg) > 1 && arg[0] == '-' && arg[1] != '-'
}

// ArgIsLongOpt returns True if arg is a long-opt such as --option.
func ArgIsLongOpt(arg string) bool {
	return len(arg) > 2 && arg[0:2] == "--"
}
