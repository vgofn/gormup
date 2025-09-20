package mock

import (
	"database/sql/driver"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
)

type argMatchFn func(v driver.Value) bool

func (fn argMatchFn) Match(v driver.Value) bool {
	if fn == nil {
		return true
	}
	return fn(v)
}

func ArgMatch(fn argMatchFn) sqlmock.Argument {
	return fn
}

func ArgTimeAfter(in time.Time) sqlmock.Argument {
	return ArgMatch(func(v driver.Value) bool {
		t, ok := v.(time.Time)
		if !ok {
			return false
		}
		return t.After(in)
	})
}

func AnyArgs(num int) []driver.Value {
	args := make([]driver.Value, num)
	for i := range args {
		args[i] = sqlmock.AnyArg()
	}
	return args
}
