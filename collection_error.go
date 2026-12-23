package pflag

import (
	"errors"
	"fmt"
	"strconv"
)

// collectionValueError reports the invalid element without exposing the
// parser's implementation details, while retaining its error for callers.
type collectionValueError struct {
	value string
	hint  string
	cause error
}

func (e *collectionValueError) Error() string {
	hint := e.hint
	if errors.Is(e.cause, strconv.ErrRange) {
		hint = "is out of range"
	}
	return fmt.Sprintf("%q %s", e.value, hint)
}

func (e *collectionValueError) Unwrap() error { return e.cause }
