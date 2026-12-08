package googlegroups

import (
	"bytes"
	"encoding/json"
	"fmt"
	"reflect"
	"strconv"
)

// Messages are JSON arrays with field n at index n-1.

func decode(raw []byte) (any, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()

	var v any
	if err := dec.Decode(&v); err != nil {
		return nil, fmt.Errorf("decode message: %w", err)
	}

	return v, nil
}

func field(msg any, n int) any {
	arr, ok := msg.([]any)
	if !ok {
		return nil
	}

	if n-1 < len(arr) {
		return arr[n-1]
	}

	return nil
}

func path(msg any, fields ...int) any {
	for _, n := range fields {
		msg = field(msg, n)
	}

	return msg
}

func setField(msg []any, n int, v any) []any {
	for len(msg) < n {
		msg = append(msg, nil)
	}

	msg[n-1] = v

	return msg
}

func setPath(root []any, v any, fields ...int) []any {
	if len(fields) == 1 {
		return setField(root, fields[0], v)
	}

	child, _ := field(root, fields[0]).([]any)

	return setField(root, fields[0], setPath(child, v, fields[1:]...))
}

func clone(v any) any {
	arr, ok := v.([]any)
	if !ok {
		return v
	}

	out := make([]any, len(arr))
	for i, e := range arr {
		out[i] = clone(e)
	}

	return out
}

func diff(a, b any) []any {
	av, _ := a.([]any)
	bv, _ := b.([]any)

	out := make([]any, max(len(av), len(bv)))
	for i := range out {
		var x, y any
		if i < len(av) {
			x = av[i]
		}

		if i < len(bv) {
			y = bv[i]
		}

		if !reflect.DeepEqual(x, y) {
			out[i] = y
		}
	}

	for len(out) > 0 && out[len(out)-1] == nil {
		out = out[:len(out)-1]
	}

	return out
}

func number(v int) json.Number {
	return json.Number(strconv.Itoa(v))
}

func toInt(v any) int {
	switch v := v.(type) {
	case json.Number:
		n, _ := strconv.Atoi(v.String())

		return n
	case bool:
		if v {
			return 1
		}
	}

	return 0
}

func toBool(v any) bool {
	switch v := v.(type) {
	case bool:
		return v
	case json.Number:
		return v != "0"
	}

	return false
}
