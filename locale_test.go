package ruta_test

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/infoma-tech/ruta"
)

func TestLocalesAreComplete(t *testing.T) {
	for _, loc := range []ruta.Locale{ruta.English, ruta.Ukrainian} {
		v := reflect.ValueOf(loc)
		for i := range v.NumField() {
			f := v.Field(i)
			name := v.Type().Field(i).Name
			switch f.Kind() {
			case reflect.String:
				require.NotEmpty(t, f.String(), "%s.%s", loc.Lang, name)
			case reflect.Func:
				require.False(t, f.IsNil(), "%s.%s", loc.Lang, name)
			}
		}
	}
}
