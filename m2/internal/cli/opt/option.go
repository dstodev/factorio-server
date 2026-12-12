package opt

type Option struct {
	Short     rune
	Long      string
	Help      string
	MaxValues int // value >= 0
}

// Match Short and Long against args[0]. If either matches, returns
// the matching option with any values. Else, return (nil, args).
//
// Matching Short requires args[0] to start with one '-' followed by:
//
//   - Short; Return: (args[:MaxValues], args[1+MaxValues:]). e.g.,
//
//     Short=a, MaxValues=1, args=[-a b c]
//     -> return=([-a b], [c])
//
//   - string beginning with Short; Remove first Short from args[0] and return:
//     (["-" + Short, args[1:1+MaxValues]...], [updatedArgs[0], args[1+MaxValues:]...]).
//     e.g.,
//
//     Short=a, MaxValues=1, args=[-ab c d]
//     -> return=([-a c], [-b d])
//
// Matching Long requires args[0] to start with '--' followed by Long. Return
// (args[:MaxValues], args[1+MaxValues:]). e.g.,
//
// Long=a, MaxValues=1, args=[--a b c]
// -> return=([--a b], [c])
func (o Option) Match(args []string) (matchValues, remainingArgs []string) {
	// TODO: Accept validator function to reject invalid values from match:
	// end matching for values if any rejected, but still match the opt &
	// values match so far.
	remainingArgs = args
	if len(args) == 0 {
		return
	}
	arg := args[0]
	maxVals := min(o.MaxValues, len(args)-1)

	var tmpMatchVals, tmpRemArgs []string
	if o.Short != 0 && ArgIsShortOpts(arg) {
		tmpMatchVals, tmpRemArgs = matchShort(o.Short, maxVals, args)
	} else if o.Long != "" && ArgIsLongOpt(arg) {
		tmpMatchVals, tmpRemArgs = matchLong(o.Long, maxVals, args)
	}
	if tmpMatchVals != nil {
		matchValues = tmpMatchVals
		remainingArgs = tmpRemArgs
	}
	return
}

func matchShort(
	short rune,
	maxValues int,
	args []string,
) (
	matchValues []string,
	remainingArgs []string,
) {
	arg := args[0]
	shortMatches := rune(arg[1]) == short // ArgIsShortOpts() asserts len(arg)>1
	if shortMatches {
		matchValues = make([]string, 1+maxValues)
		matchValues[0] = arg[:2]
		if maxValues > 0 {
			copy(matchValues[1:], args[1:1+maxValues])
		}
		arg = "-" + arg[2:] // remove first-matched short opt, preserve dash
		processedAllOpts := arg == "-"
		if processedAllOpts {
			// exclude depleted args[0] from remainingArgs
			if len(args[1+maxValues:]) > 0 {
				remainingArgs = make([]string, len(args)-1-maxValues)
				copy(remainingArgs, args[1+maxValues:])
			} else {
				remainingArgs = nil
			}
		} else {
			// return updated args[0] as remainingArgs[0]
			remainingArgs = make([]string, len(args)-maxValues)
			remainingArgs[0] = arg
			copy(remainingArgs[1:], args[1+maxValues:])
		}
	}
	return
}

func matchLong(
	long string,
	maxValues int,
	args []string,
) (
	matchValues []string,
	remainingArgs []string,
) {
	arg := args[0]
	longMatches := arg[2:] == long
	if longMatches {
		matchValues = make([]string, 1+maxValues)
		matchValues[0] = arg
		if maxValues > 0 {
			copy(matchValues[1:], args[1:1+maxValues])
		}
		if len(args[1+maxValues:]) > 0 {
			remainingArgs = make([]string, len(args)-1-maxValues)
			copy(remainingArgs, args[1+maxValues:])
		} else {
			remainingArgs = nil
		}
	}
	return
}
