package batchexecute

import (
	"errors"
	"testing"
)

func TestParseResult(t *testing.T) {
	t.Parallel()

	body := ")]}'\n\n107\n" + `[["wrb.fr","Ryxkbe","[\"team@example.com\",[1,2]]",null,null,null,"generic"],["di",42],["af.httprm",41,"123",7]]` + "\n25\n" + `[["e",4,null,null,145]]` + "\n"

	got, err := Parse([]byte(body), "Ryxkbe")
	if err != nil {
		t.Fatal(err)
	}

	if want := `["team@example.com",[1,2]]`; string(got) != want {
		t.Errorf("result = %s, want %s", got, want)
	}
}

func TestParseError(t *testing.T) {
	t.Parallel()

	body := ")]}'\n\n58\n" + `[["wrb.fr","JmKwXc",null,null,null,[3],"generic"]]` + "\n"

	_, err := Parse([]byte(body), "JmKwXc")

	var rpcErr *Error
	if !errors.As(err, &rpcErr) || string(rpcErr.Status) != "[3]" {
		t.Errorf("err = %v, want an Error with status [3]", err)
	}
}
