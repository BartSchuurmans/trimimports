package trimimports

import (
	"testing"

	"gotest.tools/v3/assert"
)

var valid = []struct {
	desc     string
	input    string
	expected string
}{
	{
		desc:     "basic formatting",
		input:    "package main",
		expected: "package main\n",
	},
	{
		desc:     "remove unused imports",
		input:    "package main\n\nimport \"fmt\"\n",
		expected: "package main\n",
	},
	{
		desc: "sort and group imports",
		input: `package main

import "os"
import "example.com/mypkg"
import "fmt"

func main() {
	mypkg.Func()
	fmt.Println("foo")
	os.Exit(1)
}
`,
		expected: `package main

import (
	"fmt"
	"os"

	"example.com/mypkg"
)

func main() {
	mypkg.Func()
	fmt.Println("foo")
	os.Exit(1)
}
`,
	},
}

func TestValid(t *testing.T) {
	for _, tc := range valid {
		t.Run(tc.desc, func(t *testing.T) {
			b, err := TrimAndReformat([]byte(tc.input))
			if err != nil {
				t.Fatalf("TrimAndReformat returned error: %v", err)
			}
			got := string(b)
			assert.Equal(t, tc.expected, got)
		})
	}
}
