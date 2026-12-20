// Package fileurl wraps (*licenses.Library).FileURL without exposing its internal source.Client parameter.
package fileurl

import (
	"context"
	"net/http"
	"reflect"

	"github.com/google/go-licenses/v2/licenses"
)

// This entire package is a huge hack and shouldn't be needed.
// Please bump https://github.com/google/go-licenses/issues/256.

var libraryFunc = reflect.ValueOf((*licenses.Library).FileURL)
var sourceClientTyp = libraryFunc.Type().In(2).Elem() // reflect.TypeFor[source.Client]

// FileURL behaves like (*licenses.Library).FileURL, taking a standard *http.Client
// instead of go-licenses' internal source.Client.
func FileURL(lib *licenses.Library, ctx context.Context, client *http.Client, file string) (string, error) {
	if client == nil {
		client = http.DefaultClient
	}
	result := libraryFunc.Call([]reflect.Value{
		reflect.ValueOf(lib),
		reflect.ValueOf(ctx),
		newSourceClient(client),
		reflect.ValueOf(file),
	})

	str := result[0].String()
	err, _ := result[1].Interface().(error)
	return str, err
}

// like source.NewClient, but not internal.
func newSourceClient(client *http.Client) reflect.Value {
	sourceClient := reflect.New(sourceClientTyp)

	// get the httpClient field
	// and forget that it was retrieved by means of an unexported field
	httpClientField := sourceClient.Elem().FieldByName("httpClient")
	httpClientField = reflect.NewAt(httpClientField.Type(), httpClientField.Addr().UnsafePointer()).Elem()
	httpClientField.Set(reflect.ValueOf(client))

	return sourceClient
}
