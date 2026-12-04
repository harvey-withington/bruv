package core

import (
	"errors"
	"fmt"
	"testing"
)

func TestCodeOf(t *testing.T) {
	notFound := Errorf(ErrNotFound, "no card %s", "abc")
	if notFound.Error() != "no card abc" {
		t.Errorf("message = %q", notFound.Error())
	}
	cases := []struct {
		name string
		err  error
		want ErrorCode
	}{
		{"an Error", notFound, ErrNotFound},
		{"a wrapped Error", fmt.Errorf("loading: %w", notFound), ErrNotFound},
		{"any other error", errors.New("disk on fire"), ErrInternal},
	}
	for _, c := range cases {
		if got := CodeOf(c.err); got != c.want {
			t.Errorf("%s: CodeOf = %q, want %q", c.name, got, c.want)
		}
	}
}
