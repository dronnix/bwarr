package bwarr

import (
	"math/rand"
	"slices"
	"strconv"
	"testing"

	"github.com/stretchr/testify/require"
)

// bwaModel is a plain reference implementation for stabVal elements: for every value it keeps
// the queue of live elements in insertion order (the oldest one first).
type bwaModel struct {
	queues [][]int // queues[val] holds the seq numbers of the live elements with this value.
	size   int
}

func (m *bwaModel) insert(e stabVal) {
	m.queues[e.val] = append(m.queues[e.val], e.seq)
	m.size++
}

// oldest returns the first inserted live element with the given value.
func (m *bwaModel) oldest(val int) (stabVal, bool) {
	if val < 0 || len(m.queues[val]) == 0 { // minVal and maxVal return -1 for an empty model.
		return stabVal{}, false
	}
	return stabVal{val: val, seq: m.queues[val][0]}, true
}

func (m *bwaModel) deleteOldest(val int) {
	m.queues[val] = m.queues[val][1:]
	m.size--
}

func (m *bwaModel) minVal() int {
	for val := range m.queues {
		if len(m.queues[val]) > 0 {
			return val
		}
	}
	return -1
}

func (m *bwaModel) maxVal() int {
	for val, queue := range slices.Backward(m.queues) {
		if len(queue) > 0 {
			return val
		}
	}
	return -1
}

// values returns the live values from the range [from, to) in ascending order.
func (m *bwaModel) values(from, to int) []int {
	res := make([]int, 0, m.size)
	for val := max(from, 0); val < min(to, len(m.queues)); val++ {
		for range m.queues[val] {
			res = append(res, val)
		}
	}
	return res
}

func reversed(vals []int) []int {
	res := make([]int, len(vals))
	for i, v := range vals {
		res[len(vals)-1-i] = v
	}
	return res
}

// Runs random operations on a BWArr and on the reference model and compares every result.
// Duplicate values check the FIFO rules: Get, Delete, DeleteMin, DeleteMax, Min, Max and ReplaceOrInsert
// always work with the first inserted element among the equal ones.
func TestBWArr_ModelRandomOps(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		valRange int // Values are taken from [0, valRange): a small range gives many duplicates.
		ops      int
		maxLen   int // The test stops growing around this number of elements.
	}{
		{name: "many duplicates", valRange: 40, ops: 12000, maxLen: 1500},
		{name: "some duplicates", valRange: 1000, ops: 12000, maxLen: 1500},
		{name: "rare duplicates", valRange: 20000, ops: 12000, maxLen: 2000},
	}
	for seed := range int64(2) {
		for _, tt := range tests {
			t.Run(tt.name+", seed "+strconv.FormatInt(seed, 10), func(t *testing.T) {
				t.Parallel()
				runModelOps(t, rand.New(rand.NewSource(seed)), tt.valRange, tt.ops, tt.maxLen)
			})
		}
	}
}

func runModelOps(t *testing.T, r *rand.Rand, valRange, ops, maxLen int) {
	bwa := New(stabValCmp, 0)
	model := &bwaModel{queues: make([][]int, valRange), size: 0}
	seq := 0
	growing := true

	collect := func(dst *[]int) IteratorFunc[stabVal] {
		return func(e stabVal) bool {
			*dst = append(*dst, e.val)
			return true
		}
	}

	for op := range ops {
		// Grow up to maxLen, then shrink to almost empty, and again.
		if model.size >= maxLen {
			growing = false
		} else if model.size <= 2 {
			growing = true
		}
		insertChance := 35
		if growing {
			insertChance = 65
		}

		val := r.Intn(valRange)
		switch choice := r.Intn(100); {
		case choice < insertChance:
			seq++
			e := stabVal{val: val, seq: seq}
			bwa.Insert(e)
			model.insert(e)
		case choice < 80:
			want, wantFound := model.oldest(val)
			got, found := bwa.Delete(stabVal{val: val})
			require.Equal(t, wantFound, found, "op %d: Delete(%d)", op, val)
			require.Equal(t, want, got, "op %d: Delete(%d)", op, val)
			if found {
				model.deleteOldest(val)
			}
		case choice < 84:
			want, wantFound := model.oldest(model.minVal())
			peek, peekFound := bwa.Min()
			got, found := bwa.DeleteMin()
			require.Equal(t, wantFound, found, "op %d: DeleteMin", op)
			require.Equal(t, want, got, "op %d: DeleteMin", op)
			require.Equal(t, wantFound, peekFound, "op %d: Min", op)
			require.Equal(t, want, peek, "op %d: Min", op)
			if found {
				model.deleteOldest(got.val)
			}
		case choice < 88:
			want, wantFound := model.oldest(model.maxVal())
			peek, peekFound := bwa.Max()
			got, found := bwa.DeleteMax()
			require.Equal(t, wantFound, found, "op %d: DeleteMax", op)
			require.Equal(t, want, got, "op %d: DeleteMax", op)
			require.Equal(t, wantFound, peekFound, "op %d: Max", op)
			require.Equal(t, want, peek, "op %d: Max", op)
			if found {
				model.deleteOldest(got.val)
			}
		case choice < 92:
			seq++
			e := stabVal{val: val, seq: seq}
			want, wantFound := model.oldest(val)
			got, found := bwa.ReplaceOrInsert(e)
			require.Equal(t, wantFound, found, "op %d: ReplaceOrInsert(%d)", op, val)
			require.Equal(t, want, got, "op %d: ReplaceOrInsert(%d)", op, val)
			if found {
				model.queues[val][0] = seq // The oldest element is replaced in place.
			} else {
				model.insert(e)
			}
		case choice < 98:
			want, wantFound := model.oldest(val)
			got, found := bwa.Get(stabVal{val: val})
			require.Equal(t, wantFound, found, "op %d: Get(%d)", op, val)
			require.Equal(t, want, got, "op %d: Get(%d)", op, val)
			require.Equal(t, wantFound, bwa.Has(stabVal{val: val}), "op %d: Has(%d)", op, val)
		case choice < 99:
			bwa = bwa.Clone()
		default:
			bwa.Compact()
		}

		require.Equal(t, model.size, bwa.Len(), "op %d: Len", op)
		if model.size < 200 || op%50 == 0 {
			validateBWArr(t, bwa)
		}
		if op%100 != 0 {
			continue
		}

		from, to := r.Intn(valRange), r.Intn(valRange)
		if from > to {
			from, to = to, from
		}
		fromElem, toElem := stabVal{val: from}, stabVal{val: to}
		walks := []struct {
			name string
			walk func(IteratorFunc[stabVal])
			want []int
		}{
			{"Ascend", bwa.Ascend, model.values(0, valRange)},
			{"AscendGreaterOrEqual", func(f IteratorFunc[stabVal]) { bwa.AscendGreaterOrEqual(fromElem, f) }, model.values(from, valRange)},
			{"AscendLessThan", func(f IteratorFunc[stabVal]) { bwa.AscendLessThan(toElem, f) }, model.values(0, to)},
			{"AscendRange", func(f IteratorFunc[stabVal]) { bwa.AscendRange(fromElem, toElem, f) }, model.values(from, to)},
			{"Descend", bwa.Descend, reversed(model.values(0, valRange))},
			{"DescendGreaterOrEqual", func(f IteratorFunc[stabVal]) { bwa.DescendGreaterOrEqual(fromElem, f) }, reversed(model.values(from, valRange))},
			{"DescendLessThan", func(f IteratorFunc[stabVal]) { bwa.DescendLessThan(toElem, f) }, reversed(model.values(0, to))},
			{"DescendRange", func(f IteratorFunc[stabVal]) { bwa.DescendRange(fromElem, toElem, f) }, reversed(model.values(from, to))},
		}
		for _, w := range walks {
			got := make([]int, 0, len(w.want))
			w.walk(collect(&got))
			require.Equal(t, w.want, got, "op %d: %s [%d, %d)", op, w.name, from, to)
		}

		unordered := 0
		bwa.UnorderedWalk(func(stabVal) bool {
			unordered++
			return true
		})
		require.Equal(t, model.size, unordered, "op %d: UnorderedWalk", op)
	}
}
