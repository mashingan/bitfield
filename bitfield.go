package bitfield

import (
	"iter"

	"golang.org/x/exp/constraints"
)

type Enumerator[E any] interface {
	constraints.Unsigned
	Enums() iter.Seq[E]
}

type Bitfield[E Enumerator[E]] struct {
	value uint32
}

func New[E Enumerator[E]](els ...E) Bitfield[E] {
	var b Bitfield[E]
	for _, el := range els {
		b.value |= (1 << uint(el))
	}
	return b
}

func From[E Enumerator[E]](v uint32) Bitfield[E] {
	b := New[E]()
	b.value = v
	return b
}

func (b Bitfield[E]) Has(e E) bool {
	return (b.value & (1 << uint(e))) != 0
}

func (b Bitfield[E]) Sets() []E {
	var e E
	res := []E{}
	for el := range e.Enums() {
		if b.Has(el) {
			res = append(res, el)
		}

	}
	return res
}

func (b *Bitfield[E]) Include(els ...E) {
	for _, el := range els {
		b.value |= (1 << uint(el))
	}
}

func (b *Bitfield[E]) Exclude(els ...E) {
	for _, el := range els {
		b.value &^= (1 << el)
	}
}

func (b Bitfield[E]) Value() uint32 {
	return b.value
}
