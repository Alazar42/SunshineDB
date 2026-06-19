package storage

import "encoding/gob"

func init() {
	// Register the concrete types that will be stored inside []interface{}
	gob.Register(int64(0))
	gob.Register("")
	// Register the structs themselves (optional, but good practice)
	gob.Register(&Table{})
	gob.Register(&Row{})
	gob.Register(&Schema{})
	gob.Register(&Column{})
}
