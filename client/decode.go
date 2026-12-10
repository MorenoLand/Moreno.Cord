package client

import (
	"io"
	"reflect"

	"github.com/diamondburned/arikawa/v3/utils/json"
)

type ownedDriver struct{ json.DefaultDriver }

func (d ownedDriver) DecodeStream(r io.Reader, v any) error {
	if p := reflect.ValueOf(v); p.Kind() == reflect.Pointer && p.Elem().Kind() == reflect.Struct {
		if data := p.Elem().FieldByName("Data"); data.CanSet() && data.Kind() == reflect.Slice {
			data.SetZero()
		}
	}
	return d.DefaultDriver.DecodeStream(r, v)
}

func init() { json.Default = ownedDriver{} }
