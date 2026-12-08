package googlegroups

import (
	"encoding/json"
	"errors"
	"testing"
)

const nulls31 = "null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null,null"

const fixture = `["team@example.com",
["Team","","example.com","team",true,null,"111","222",1,true,[1]],
[` + nulls31 + `,
 [[2,null,[2,1]],[[2,null,[2,1]],1,2],[3,null,[2,3,1]],[3,null,[2,3,1]],[3,null,[2,3,1]],null,[2,null,[2,1]],[2,null,[2,1]],[4,null,[2,4,3,1]],[4,null,[3,2,1,4]],[6],[2,null,[2,1]],[2,null,[2,1]],[3],[2,null,[2,1]],[3,null,[3,2,1]]],
 [[null,false,false,null,null,"","en_US",[null,""],true,true],[null,1],["",false,true,1,true,false,1,2,""],null,[2]]
]]`

func read(t *testing.T) *Settings {
	t.Helper()

	raw, err := decode([]byte(fixture))
	if err != nil {
		t.Fatal(err)
	}

	s, err := parse("team@example.com", raw)
	if err != nil {
		t.Fatal(err)
	}

	return s
}

func requestJSON(t *testing.T, s *Settings) string {
	t.Helper()

	b, err := json.Marshal(s.request())
	if err != nil {
		t.Fatal(err)
	}

	return string(b)
}

func TestParseRejectsUnknownShape(t *testing.T) {
	t.Parallel()

	raw, err := decode([]byte(`["team@example.com",["Team","","example.com","team",true,null,"111","222"],[]]`))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := parse("team@example.com", raw); !errors.Is(err, ErrUnexpectedResponse) {
		t.Errorf("err = %v, want ErrUnexpectedResponse", err)
	}
}

func TestRequestSendsOnlyChanges(t *testing.T) {
	t.Parallel()

	s := read(t)
	s.SubjectPrefix = "[team]"

	want := `["team@example.com",[],[` + nulls31 + `,[],[[],[],["[team]"],null,[]]],"222"]`
	if got := requestJSON(t, s); got != want {
		t.Errorf("request =\n%s\nwant\n%s", got, want)
	}
}
