package generic

import "strings"

type Name string

func (n Name) IsEmpty() bool {
	return strings.TrimSpace(string(n)) == ""
}

func (n Name) String() string {
	return string(n)
}
