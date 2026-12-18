package kid

// Compile-time assertions for the interfaces the package doc claims ID
// implements. The list must match that doc exactly: nothing here is asserted
// that the doc does not claim.
//
// "encoding" is aliased because package kid declares a package-level const of
// that name, which a plain import would collide with.

import (
	"database/sql"
	"database/sql/driver"
	stdenc "encoding"
	"encoding/json"
)

var (
	_ stdenc.TextMarshaler     = ID{}
	_ stdenc.TextUnmarshaler   = (*ID)(nil)
	_ stdenc.TextAppender      = ID{}
	_ stdenc.BinaryAppender    = ID{}
	_ stdenc.BinaryMarshaler   = ID{}
	_ stdenc.BinaryUnmarshaler = (*ID)(nil)
	_ json.Marshaler           = ID{}
	_ json.Unmarshaler         = (*ID)(nil)
	_ driver.Valuer            = ID{}
	_ sql.Scanner              = (*ID)(nil)
)
