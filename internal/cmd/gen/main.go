package main

import (
	"fmt"
	"os"
	"path/filepath"
	"text/template"
)

func main() {
	t := template.Must(template.New("").ParseGlob("internal/*.go.tmpl"))
	for _, v := range []Variant{8, 16, 32, 64, 128, 256, 1024, 2048, 4096, 8192, -1} {
		must(os.MkdirAll(v.Pkg(), 0o755))
		for _, fn := range []string{"set.go", "set_test.go"} {
			fp, err := os.Create(filepath.Join(v.Pkg(), fn))
			must(err)
			must(t.ExecuteTemplate(fp, fn+".tmpl", v))
			must(fp.Close())
		}
	}
	for _, fn := range []string{"assign.go", "assign_scalar.go", "assign_simd.go"} {
		fp, err := os.Create(filepath.Join("internal", "paged", fn))
		must(err)
		must(t.ExecuteTemplate(fp, fn+".tmpl", Variant(-1)))
		must(fp.Close())
	}
}

type (
	Variant  int
	Operator struct {
		Name  string
		Expr  string
		Expr2 string
		Desc  string
		// Word and Vector are the operation as internal/paged's loops have it: on words s[i] and
		// other[i], and on simd.Uint64s x and y.
		Word, Vector string
	}
)

func (d Variant) Cap() int       { return int(d) }
func (d Variant) ForcePtr() bool { return d >= 1024 }
func (d Variant) Large() bool    { return d > 64 || d == -1 }
func (d Variant) Dynamic() bool  { return d == -1 }

// Long reports whether the set's Assign methods use vectors where they can. A function using package
// simd costs ~5 ns to enter, which made bit128 and bit256 2-3 times slower and kbit no faster.
func (d Variant) Long() bool { return d >= 2048 }

func (d Variant) PageCount() int { return int(d / 64) }
func (d Variant) LastPage() int  { return d.PageCount() - 1 }

func (d Variant) Max() string {
	if d.Dynamic() {
		return "math.Max"
	}
	return fmt.Sprint(d - 1)
}

func (d Variant) None() string {
	if d.Large() {
		return d.Pkg() + ".None()"
	}
	return d.Pkg() + ".None"
}

func (d Variant) All() string {
	if d.Large() {
		return d.Pkg() + ".All()"
	}
	return d.Pkg() + ".All"
}

func (d Variant) Pkg() string {
	switch {
	case d.Dynamic():
		return "vbit"
	case d == 1024:
		return "kbit"
	case d > 1024:
		return fmt.Sprintf("kbit%d", d/1024)
	default:
		return fmt.Sprintf("bit%d", d)
	}
}

func (d Variant) Operators() []Operator {
	return []Operator{
		{"Sub", "s&^other", "*s&=^other", "values present on the left but not right", "s[i] &^ other[i]", "x.AndNot(y)"},
		{"And", "s&other", "*s&=other", "values common to both sides", "s[i] & other[i]", "x.And(y)"},
		{"Or", "s|other", "*s|=other", "values on either side (or both)", "s[i] | other[i]", "x.Or(y)"},
		{"Xor", "s^other", "*s^=other", "values on exactly one side", "s[i] ^ other[i]", "x.Xor(y)"},
		{"Nor", "^s&^other", "*s=^*s&^other", "values absent from both sides", "^(s[i] | other[i])", "x.Or(y).Not()"},
		{"Iff", "s^^other", "*s^=^other", "values on both sides, or neither", "^(s[i] ^ other[i])", "x.Xor(y).Not()"},
		{"Imply", "^s|other", "*s=^*s|other", "values on the right side, or not the left", "^s[i] | other[i]", "x.Not().Or(y)"},
	}
}

func must(err error) {
	if err != nil {
		panic(err)
	}
}
