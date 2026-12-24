package paged_test

import (
	"fmt"
	"math/rand/v2"
	"slices"
	"testing"

	"github.com/mdelah/bitsets/bit64"
	"github.com/mdelah/bitsets/internal/paged"
)

var assigns = []struct {
	name string
	fn   func(paged.Slice, paged.Slice)
	word func(*bit64.Set, bit64.Set)
}{
	{"Sub", paged.Slice.AssignSub, (*bit64.Set).AssignSub},
	{"LongSub", paged.Slice.AssignLongSub, (*bit64.Set).AssignSub},
	{"And", paged.Slice.AssignAnd, (*bit64.Set).AssignAnd},
	{"LongAnd", paged.Slice.AssignLongAnd, (*bit64.Set).AssignAnd},
	{"Or", paged.Slice.AssignOr, (*bit64.Set).AssignOr},
	{"LongOr", paged.Slice.AssignLongOr, (*bit64.Set).AssignOr},
	{"Xor", paged.Slice.AssignXor, (*bit64.Set).AssignXor},
	{"LongXor", paged.Slice.AssignLongXor, (*bit64.Set).AssignXor},
	{"Nor", paged.Slice.AssignNor, (*bit64.Set).AssignNor},
	{"LongNor", paged.Slice.AssignLongNor, (*bit64.Set).AssignNor},
	{"Iff", paged.Slice.AssignIff, (*bit64.Set).AssignIff},
	{"LongIff", paged.Slice.AssignLongIff, (*bit64.Set).AssignIff},
	{"Imply", paged.Slice.AssignImply, (*bit64.Set).AssignImply},
	{"LongImply", paged.Slice.AssignLongImply, (*bit64.Set).AssignImply},
}

func words(rng *rand.Rand, n int) paged.Slice {
	s := make(paged.Slice, n)
	for i := range s {
		s[i] = rng.Uint64()
	}
	return s
}

// TestAssign checks every operation against the one-word set's, at every length up to a few of the
// widest vectors, so each split between whole vectors and leftover words is covered. The words either
// side of the slice must be left alone.
func TestAssign(t *testing.T) {
	rng := rand.New(rand.NewPCG(1, 2))
	for _, op := range assigns {
		for n := range 35 {
			buf, other := words(rng, n+2), words(rng, n)
			want, rhs := slices.Clone(buf), slices.Clone(other)
			for i := range n {
				op.word((*bit64.Set)(&want[i+1]), bit64.Set(other[i]))
			}
			op.fn(buf[1:n+1], other)
			if !slices.Equal(buf, want) {
				t.Errorf("Assign%s of %d words = %x, want %x", op.name, n, buf, want)
			}
			if !slices.Equal(other, rhs) {
				t.Errorf("Assign%s of %d words changed its argument", op.name, n)
			}
			// A set may be assigned to itself.
			self := slices.Clone(rhs)
			want = slices.Clone(rhs)
			for i := range n {
				op.word((*bit64.Set)(&want[i]), bit64.Set(rhs[i]))
			}
			op.fn(self, self)
			if !slices.Equal(self, want) {
				t.Errorf("Assign%s of %d words with itself = %x, want %x", op.name, n, self, want)
			}
		}
	}
}

func BenchmarkAssignOr(b *testing.B) {
	for _, n := range []int{2, 4, 16, 32, 64, 128} {
		s, other := make(paged.Slice, n), make(paged.Slice, n)
		b.Run(fmt.Sprintf("%dbit", 64*n), func(b *testing.B) {
			for range b.N {
				s.AssignOr(other)
			}
		})
		b.Run(fmt.Sprintf("Long%dbit", 64*n), func(b *testing.B) {
			for range b.N {
				s.AssignLongOr(other)
			}
		})
	}
}
