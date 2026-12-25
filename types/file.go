package types

import "io"

// File is read once during upload. The caller owns and closes Reader.
type File struct {
	Name   string
	Reader io.Reader
}
