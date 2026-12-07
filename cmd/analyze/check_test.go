package main

import (
	"archive/zip"
	"bytes"
	"testing"
)

func TestCheck(t *testing.T) {
	good := "package main\nfunc main(){}"
	for _, tc := range []struct {
		name, src string
		ok        bool
	}{
		{"main.go", good, true},
		{"main_test.go", good, false},
		{"empty.go", "", false},
		{"broken.go", "package main\nfunc main(", false},
		{"comment.go", "package main\n// func main() {}", false},
		{"lib.go", "package lib\nfunc main(){}", false},
		{"invalid.zip", "text", false},
	} {
		got, _ := check(tc.name, []byte(tc.src))
		if got != tc.ok {
			t.Errorf("%s: got %t", tc.name, got)
		}
	}
	for _, tc := range []struct {
		name  string
		files map[string]string
		ok    bool
	}{
		{"nested", map[string]string{"app/go.mod": "module demo", "app/cmd/main.go": good}, true},
		{"only readme", map[string]string{"README.md": "hello"}, false},
		{"unrelated module", map[string]string{"other/go.mod": "module demo", "main.go": good}, false},
		{"test only", map[string]string{"go.mod": "module demo", "main_test.go": good}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			z := zip.NewWriter(&buf)
			for name, src := range tc.files {
				w, err := z.Create(name)
				if err != nil {
					t.Fatal(err)
				}
				if _, err = w.Write([]byte(src)); err != nil {
					t.Fatal(err)
				}
			}
			if err := z.Close(); err != nil {
				t.Fatal(err)
			}
			got, _ := check("project.zip", buf.Bytes())
			if got != tc.ok {
				t.Errorf("got %t", got)
			}
		})
	}
}
