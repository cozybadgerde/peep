package main

import (
	"fmt"
	"io"
)

// fprintf and fprintln write to the CLI's stdout/stderr. A failed write to the
// terminal is unrecoverable and not worth surfacing, so the error is ignored
// here rather than at every call site.
func fprintf(w io.Writer, format string, a ...any) { _, _ = fmt.Fprintf(w, format, a...) }
func fprintln(w io.Writer, a ...any)               { _, _ = fmt.Fprintln(w, a...) }
