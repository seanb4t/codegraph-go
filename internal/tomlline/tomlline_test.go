package tomlline

import "testing"

func TestLineReaders(t *testing.T) {
	for _, tc := range []struct {
		line, key, value, text string
		isString               bool
	}{
		{`name = "a-b"`, "name", `"a-b"`, "a-b", true},
		{`name = 'a#b' # the name`, "name", `'a#b'`, "a#b", true},
		{` lib . "path" = "x.rs"`, "lib.path", `"x.rs"`, "x.rs", true},
		{`name = "a\"b"`, "name", `"a\"b"`, `a"b`, true},
		{`name = """a"""`, "name", `"""a"""`, "", false},
		{`name = "a`, "name", `"a`, "", false},
		{`name = "`, "name", `"`, "", false},
		{`lib = { path = "x.rs" }`, "lib", `{ path = "x.rs" }`, "", false},
	} {
		key, value, ok := KeyValue(tc.line)
		if !ok || key != tc.key || value != tc.value {
			t.Errorf("KeyValue(%q) = %q, %q, %v, want %q, %q", tc.line, key, value, ok, tc.key, tc.value)
		}
		if text, ok := String(value); ok != tc.isString || text != tc.text {
			t.Errorf("String(%q) = %q, %v, want %q, %v", value, text, ok, tc.text, tc.isString)
		}
	}
	for _, line := range []string{"", "# a = 1", "= 1", `"a = b"`} {
		if key, _, ok := KeyValue(line); ok {
			t.Errorf("KeyValue(%q) gives the key %q, want none", line, key)
		}
	}
	for line, want := range map[string]string{
		"[package] # the printer": "package",
		`  [ "a" . b ]`:           "a.b",
		"[[bin]]\r":               "bin",
	} {
		if got := HeaderPath(line); !IsHeader(line) || got != want {
			t.Errorf("HeaderPath(%q) = %q, want %q", line, got, want)
		}
	}
}

func TestStateSkipsValuesOnSeveralLines(t *testing.T) {
	var state State
	var headers []string
	for _, line := range Split(BOM + "[a]\nx = \"\"\"\n[no]\n\"\"\"\ny = [\n[1],\n]\n[b]") {
		if state.Neutral() && IsHeader(line.Text) {
			headers = append(headers, HeaderPath(line.Text))
		}
		state.Scan(line.Text)
	}
	if len(headers) != 2 || headers[0] != "a" || headers[1] != "b" {
		t.Errorf("headers = %q, want a and b", headers)
	}
}
