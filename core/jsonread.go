package core

import (
	"bytes"
	"encoding/json/jsontext"
	"errors"
	"fmt"
	"io"
	"math"
)

// reader reads JSON token by token with jsontext. encoding/json would fill the
// structs by itself, but it does so through reflection, which made tessera.wasm
// three times bigger. Each type gets a small read function instead.
//
// It is stricter than encoding/json: field names must match exactly, a name may
// not appear twice in one object, strings must be valid UTF-8 and nothing may
// follow the value. Like encoding/json, null leaves a field at its zero value.
type reader struct {
	d *jsontext.Decoder
}

func newReader(data []byte) *reader {
	return &reader{d: jsontext.NewDecoder(bytes.NewReader(data))}
}

// fail returns an error that says where in the JSON it happened: "/blocks/text/props".
func (r *reader) fail(format string, args ...any) error {
	where := string(r.d.StackPointer())
	if where == "" {
		where = "/"
	}
	return fmt.Errorf("%s: %s", where, fmt.Sprintf(format, args...))
}

func (r *reader) unknown(name string) error {
	return r.fail("unknown field %q", name)
}

// end checks that nothing but whitespace follows the value.
func (r *reader) end() error {
	_, err := r.d.ReadToken()
	if err == io.EOF {
		return nil
	}
	if err == nil {
		return errors.New("unexpected data after the JSON value")
	}
	return err
}

// null reads a null if one comes next.
func (r *reader) null() (bool, error) {
	if r.d.PeekKind() != 'n' {
		return false, nil
	}
	_, err := r.d.ReadToken()
	return true, err
}

// token reads one value that is not an object or a list, and checks its kind.
func (r *reader) token(kind jsontext.Kind, want string) (jsontext.Token, error) {
	t, err := r.d.ReadToken()
	if err != nil {
		return t, err
	}
	if t.Kind() != kind && !(kind == 't' && t.Kind() == 'f') {
		return t, r.fail("want %s, got %s", want, kindName(t.Kind()))
	}
	return t, nil
}

func kindName(k jsontext.Kind) string {
	switch k {
	case '"':
		return "a string"
	case '0':
		return "a number"
	case 't', 'f':
		return "true or false"
	case 'n':
		return "null"
	case '{':
		return "an object"
	case '[':
		return "a list"
	}
	return "nothing"
}

// object reads an object and calls field with each name; field reads the value.
func (r *reader) object(field func(name string) error) error {
	if isNull, err := r.null(); isNull || err != nil {
		return err
	}
	if _, err := r.token('{', "an object"); err != nil {
		return err
	}
	for r.d.PeekKind() != '}' {
		name, err := r.d.ReadToken()
		if err != nil {
			return err
		}
		if err := field(name.String()); err != nil {
			return err
		}
	}
	_, err := r.d.ReadToken()
	return err
}

// array reads a list and calls item once per element; item reads it.
func (r *reader) array(item func() error) error {
	if isNull, err := r.null(); isNull || err != nil {
		return err
	}
	if _, err := r.token('[', "a list"); err != nil {
		return err
	}
	for r.d.PeekKind() != ']' {
		if err := item(); err != nil {
			return err
		}
	}
	_, err := r.d.ReadToken()
	return err
}

func (r *reader) str() (string, error) {
	if isNull, err := r.null(); isNull || err != nil {
		return "", err
	}
	t, err := r.token('"', "a string")
	return t.String(), err
}

func (r *reader) boolean() (bool, error) {
	if isNull, err := r.null(); isNull || err != nil {
		return false, err
	}
	t, err := r.token('t', "true or false")
	return t.Kind() == 't', err
}

// integer reads a whole number: 2 and 2.0 are fine, 2.5 is not.
func (r *reader) integer() (int, error) {
	if isNull, err := r.null(); isNull || err != nil {
		return 0, err
	}
	t, err := r.token('0', "a whole number")
	if err != nil {
		return 0, err
	}
	f, err := t.Float()
	if err != nil {
		return 0, r.fail("%v", err)
	}
	if f != math.Trunc(f) || math.Abs(f) > 1<<53 {
		return 0, r.fail("want a whole number, got %v", f)
	}
	return int(f), nil
}

// intPtr reads a number that may be left out: nil means no limit.
func (r *reader) intPtr() (*int, error) {
	if isNull, err := r.null(); isNull || err != nil {
		return nil, err
	}
	n, err := r.integer()
	return &n, err
}

func (r *reader) strs() ([]string, error) {
	return readList(r, (*reader).str)
}

// value reads any JSON value the way encoding/json reads it into an any:
// map[string]any, []any, string, float64, bool or nil.
func (r *reader) value() (any, error) {
	switch r.d.PeekKind() {
	case '{':
		m := map[string]any{}
		err := r.object(func(name string) error {
			v, err := r.value()
			m[name] = v
			return err
		})
		return m, err
	case '[':
		list := []any{}
		err := r.array(func() error {
			v, err := r.value()
			list = append(list, v)
			return err
		})
		return list, err
	}
	t, err := r.d.ReadToken()
	if err != nil {
		return nil, err
	}
	switch t.Kind() {
	case '"':
		return t.String(), nil
	case '0':
		f, err := t.Float()
		if err != nil {
			return nil, r.fail("%v", err)
		}
		return f, nil
	case 't', 'f':
		return t.Bool(), nil
	}
	return nil, nil // null
}

// readList reads a list whose items read is able to read; null gives nil.
func readList[T any](r *reader, read func(*reader) (T, error)) ([]T, error) {
	if isNull, err := r.null(); isNull || err != nil {
		return nil, err
	}
	list := []T{}
	err := r.array(func() error {
		item, err := read(r)
		list = append(list, item)
		return err
	})
	return list, err
}

// readMap reads an object whose values read is able to read; null gives nil.
func readMap[T any](r *reader, read func(*reader) (T, error)) (map[string]T, error) {
	if isNull, err := r.null(); isNull || err != nil {
		return nil, err
	}
	m := map[string]T{}
	err := r.object(func(name string) error {
		v, err := read(r)
		m[name] = v
		return err
	})
	return m, err
}
