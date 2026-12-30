package bwarr

import (
	"math/rand"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func boolsToLayeredBitSet(bools []bool) *layeredBitSet {
	bs := newLayeredBitSet(len(bools))
	for i, b := range bools {
		if b {
			bs.Set(i)
		}
	}
	return bs
}

//nolint:exhaustruct
func Test_demoteSegment(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		from     segment[int64]
		to       *segment[int64]
		expected *segment[int64]
	}{
		{
			name:     "demote 4 to 2",
			from:     segment[int64]{elements: []int64{23, 0, 0, 42}, deleted: boolsToLayeredBitSet([]bool{false, true, true, false}), deletedNum: 2},
			to:       &segment[int64]{elements: []int64{16, 32}, deleted: boolsToLayeredBitSet([]bool{true, true}), deletedNum: 2},
			expected: &segment[int64]{elements: []int64{23, 42}, deleted: newLayeredBitSet(2), deletedNum: 0},
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			demoteSegment(&tt.from, tt.to)
		})
	}
}

func Test_calculateWhiteSegmentsQuantity(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		capacity  int
		want      int
		wantPanic bool
	}{
		{
			name:      "zero capacity",
			capacity:  0,
			want:      0,
			wantPanic: false,
		},
		{
			name:      "capacity equal to a segment size",
			capacity:  8,
			want:      5, // 1, 2, 3, 5, 8
			wantPanic: false,
		},
		{
			name:      "border capacity",
			capacity:  33,
			want:      7, // 1, 2, 3, 5, 8, 13, 21; the next size is 34
			wantPanic: false,
		},
		{
			name:      "negative capacity",
			capacity:  -1,
			want:      0,
			wantPanic: true,
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			if tt.wantPanic {
				require.Panics(t, func() { calculateWhiteSegmentsQuantity(tt.capacity) })
			} else {
				require.Equal(t, tt.want, calculateWhiteSegmentsQuantity(tt.capacity))
			}
		})
	}
}

//nolint:exhaustruct
func Test_mergeSegments(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		seg1     segment[int64]
		seg2     segment[int64]
		result   *segment[int64]
		expected segment[int64]
	}{
		{
			name:     "two elements",
			seg1:     segment[int64]{elements: []int64{23, 42}, deleted: newLayeredBitSet(2)},
			seg2:     segment[int64]{elements: []int64{17, 37}, deleted: newLayeredBitSet(2)},
			result:   &segment[int64]{elements: make([]int64, 4), deleted: newLayeredBitSet(4)},
			expected: segment[int64]{elements: []int64{17, 23, 37, 42}, deleted: newLayeredBitSet(4)},
		},
		{
			name:     "rewind from first",
			seg1:     segment[int64]{elements: []int64{3, 4}, deleted: newLayeredBitSet(2)},
			seg2:     segment[int64]{elements: []int64{17, 37}, deleted: newLayeredBitSet(2)},
			result:   &segment[int64]{elements: make([]int64, 4), deleted: newLayeredBitSet(4)},
			expected: segment[int64]{elements: []int64{3, 4, 17, 37}, deleted: newLayeredBitSet(4)},
		},
		{
			name:     "two with one deleted element",
			seg1:     segment[int64]{elements: []int64{23, 42}, deleted: newLayeredBitSet(2)},
			seg2:     segment[int64]{elements: []int64{17, 37}, deleted: boolsToLayeredBitSet([]bool{false, true}), deletedNum: 1},
			result:   &segment[int64]{elements: make([]int64, 4), deleted: newLayeredBitSet(4)},
			expected: segment[int64]{elements: []int64{17, 23, 37, 42}, deleted: boolsToLayeredBitSet([]bool{false, false, true, false}), deletedNum: 1},
		},
		{
			name:     "two with two deleted elements",
			seg1:     segment[int64]{elements: []int64{23, 42}, deleted: boolsToLayeredBitSet([]bool{true, false}), deletedNum: 1},
			seg2:     segment[int64]{elements: []int64{17, 37}, deleted: boolsToLayeredBitSet([]bool{false, true}), deletedNum: 1},
			result:   &segment[int64]{elements: make([]int64, 4), deleted: newLayeredBitSet(4)},
			expected: segment[int64]{elements: []int64{17, 23, 37, 42}, deleted: boolsToLayeredBitSet([]bool{false, true, true, false}), deletedNum: 2},
		},
		{
			name:     "if elements are equal, non-deleted must be first",
			seg1:     segment[int64]{elements: []int64{23, 42}, deleted: boolsToLayeredBitSet([]bool{true, false}), deletedNum: 1},
			seg2:     segment[int64]{elements: []int64{23, 42}, deleted: boolsToLayeredBitSet([]bool{false, true}), deletedNum: 1},
			result:   &segment[int64]{elements: make([]int64, 4), deleted: newLayeredBitSet(4)},
			expected: segment[int64]{elements: []int64{23, 23, 42, 42}, deleted: boolsToLayeredBitSet([]bool{false, true, false, true}), deletedNum: 2},
		},
		{
			name:     "blocks of different length",
			seg1:     segment[int64]{elements: []int64{19, 41}, deleted: boolsToLayeredBitSet([]bool{true, false}), deletedNum: 1},
			seg2:     segment[int64]{elements: []int64{17, 23, 42}, deleted: boolsToLayeredBitSet([]bool{false, true, false}), deletedNum: 1},
			result:   &segment[int64]{elements: make([]int64, 5), deleted: newLayeredBitSet(5)},
			expected: segment[int64]{elements: []int64{17, 19, 23, 41, 42}, deleted: boolsToLayeredBitSet([]bool{false, true, true, false, false}), deletedNum: 2},
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// Copy seg2 to the end of result: seg1 goes into the free space in front of it.
			readIdx := len(tt.seg1.elements)
			copy(tt.result.elements[readIdx:], tt.seg2.elements)
			for i := range tt.seg2.elements {
				if tt.seg2.deleted.Get(i) {
					tt.result.deleted.Set(readIdx + i)
				}
			}
			tt.result.deletedNum = tt.seg2.deletedNum
			// Merge seg1 into result, where the block of seg2 starts at readIdx
			mergeSegments(&tt.seg1, tt.result, int64Cmp, readIdx)
			segmentsEqual(t, tt.expected, *tt.result)
		})
	}
}

// Compares mergeSegmentsClean with a plain stable merge on blocks that interleave and on blocks that do not,
// for block lengths below and above disjointBlocksMinLen. stabVal.seq tells equal elements apart.
func Test_mergeSegmentsClean_MatchesPlainMerge(t *testing.T) {
	t.Parallel()
	// Value ranges of the low and the high block. The blocks share one value in the "touching" layouts
	// and two values in the "overlapping" ones.
	layouts := []struct {
		name             string
		lowMin, lowMax   int
		highMin, highMax int
	}{
		{name: "interleaved", lowMin: 0, lowMax: 9, highMin: 0, highMax: 9},
		{name: "low block below high block", lowMin: 0, lowMax: 4, highMin: 5, highMax: 9},
		{name: "low block touching high block from below", lowMin: 0, lowMax: 5, highMin: 5, highMax: 9},
		{name: "low block overlapping high block from below", lowMin: 0, lowMax: 6, highMin: 5, highMax: 9},
		{name: "high block below low block", lowMin: 5, lowMax: 9, highMin: 0, highMax: 4},
		{name: "high block touching low block from below", lowMin: 5, lowMax: 9, highMin: 0, highMax: 5},
		{name: "high block overlapping low block from below", lowMin: 5, lowMax: 9, highMin: 0, highMax: 6},
	}
	r := rand.New(rand.NewSource(42))
	seq := 0
	sortedBlock := func(length, minVal, maxVal int) []stabVal {
		block := make([]stabVal, length)
		for i := range block {
			seq++
			block[i] = stabVal{val: minVal + r.Intn(maxVal-minVal+1), seq: seq}
		}
		block[0].val, block[length-1].val = minVal, maxVal // Blocks of two or more elements span the whole range.
		slices.SortStableFunc(block, stabValCmp)
		return block
	}

	// Block lengths: neighbour segment sizes in both orders (the blocks of an insert chain and of a delete
	// consolidation) and equal lengths.
	type blockLens struct{ low, high int }
	var lens []blockLens
	for rank := 1; segmentSizes[rank] <= 4*disjointBlocksMinLen; rank++ {
		small, big := segmentSizes[rank-1], segmentSizes[rank]
		lens = append(lens, blockLens{low: big, high: small}, blockLens{low: small, high: big}, blockLens{low: big, high: big})
	}

	for _, layout := range layouts {
		for _, bl := range lens {
			low := sortedBlock(bl.low, layout.lowMin, layout.lowMax)
			high := sortedBlock(bl.high, layout.highMin, layout.highMax)

			want := make([]stabVal, 0, bl.low+bl.high) // Plain stable merge: the high element goes first on ties.
			l, h := 0, 0
			for l < bl.low && h < bl.high {
				if stabValCmp(high[h], low[l]) <= 0 {
					want = append(want, high[h])
					h++
				} else {
					want = append(want, low[l])
					l++
				}
			}
			want = append(append(want, high[h:]...), low[l:]...)

			// The high block sits at the end of a larger segment, as it does during an insert.
			const freeSpace = 7
			segLen := freeSpace + bl.low + bl.high
			lowSeg := segment[stabVal]{elements: low, deleted: newLayeredBitSet(bl.low), deletedNum: 0}
			highSeg := segment[stabVal]{elements: make([]stabVal, segLen), deleted: newLayeredBitSet(segLen), deletedNum: 0}
			copy(highSeg.elements[freeSpace+bl.low:], high)
			mergeSegmentsClean(&lowSeg, &highSeg, stabValCmp, freeSpace+bl.low)

			require.Equalf(t, want, highSeg.elements[freeSpace:], "%s, block lengths %+v", layout.name, bl)
			require.Equalf(t, make([]stabVal, freeSpace), highSeg.elements[:freeSpace], "%s, block lengths %+v: free space", layout.name, bl)
		}
	}
}

func Test_mergeSegmentsForDel(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		seg1     segment[int64]
		seg2     segment[int64]
		result   *segment[int64]
		expected segment[int64]
	}{
		{
			name:     "two elements",
			seg1:     segment[int64]{elements: []int64{23, 42}, deleted: newLayeredBitSet(2)},
			seg2:     segment[int64]{elements: []int64{17, 37}, deleted: newLayeredBitSet(2)},
			result:   &segment[int64]{elements: make([]int64, 4), deleted: newLayeredBitSet(4)},
			expected: segment[int64]{elements: []int64{17, 23, 37, 42}, deleted: newLayeredBitSet(4)},
		},
		{
			name:     "rewind from first",
			seg1:     segment[int64]{elements: []int64{3, 4}, deleted: newLayeredBitSet(2)},
			seg2:     segment[int64]{elements: []int64{17, 37}, deleted: newLayeredBitSet(2)},
			result:   &segment[int64]{elements: make([]int64, 4), deleted: newLayeredBitSet(4)},
			expected: segment[int64]{elements: []int64{3, 4, 17, 37}, deleted: newLayeredBitSet(4)},
		},
		{
			name:     "two with one deleted element",
			seg1:     segment[int64]{elements: []int64{23, 42}, deleted: newLayeredBitSet(2)},
			seg2:     segment[int64]{elements: []int64{17, 37}, deleted: boolsToLayeredBitSet([]bool{false, true}), deletedNum: 1},
			result:   &segment[int64]{elements: make([]int64, 4), deleted: newLayeredBitSet(4)},
			expected: segment[int64]{elements: []int64{17, 23, 37, 42}, deleted: boolsToLayeredBitSet([]bool{false, false, true, false}), deletedNum: 1},
		},
		{
			name:     "two with two deleted elements",
			seg1:     segment[int64]{elements: []int64{23, 42}, deleted: boolsToLayeredBitSet([]bool{true, false}), deletedNum: 1},
			seg2:     segment[int64]{elements: []int64{17, 37}, deleted: boolsToLayeredBitSet([]bool{false, true}), deletedNum: 1},
			result:   &segment[int64]{elements: make([]int64, 4), deleted: newLayeredBitSet(4)},
			expected: segment[int64]{elements: []int64{17, 23, 37, 42}, deleted: boolsToLayeredBitSet([]bool{false, true, true, false}), deletedNum: 2},
		},
		{
			name:     "if elements are equal, non-deleted must be first",
			seg1:     segment[int64]{elements: []int64{23, 42}, deleted: boolsToLayeredBitSet([]bool{true, false}), deletedNum: 1},
			seg2:     segment[int64]{elements: []int64{23, 42}, deleted: boolsToLayeredBitSet([]bool{false, true}), deletedNum: 1},
			result:   &segment[int64]{elements: make([]int64, 4), deleted: newLayeredBitSet(4)},
			expected: segment[int64]{elements: []int64{23, 23, 42, 42}, deleted: boolsToLayeredBitSet([]bool{false, true, false, true}), deletedNum: 2},
		},
		{
			name:     "blocks of different length",
			seg1:     segment[int64]{elements: []int64{19, 41}, deleted: boolsToLayeredBitSet([]bool{true, false}), deletedNum: 1},
			seg2:     segment[int64]{elements: []int64{17, 23, 42}, deleted: boolsToLayeredBitSet([]bool{false, true, false}), deletedNum: 1},
			result:   &segment[int64]{elements: make([]int64, 5), deleted: newLayeredBitSet(5)},
			expected: segment[int64]{elements: []int64{17, 19, 23, 41, 42}, deleted: boolsToLayeredBitSet([]bool{false, true, true, false, false}), deletedNum: 2},
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			// Copy seg2 to the end of result: seg1 goes into the free space in front of it.
			readIdx := len(tt.seg1.elements)
			copy(tt.result.elements[readIdx:], tt.seg2.elements)
			for i := range tt.seg2.elements {
				if tt.seg2.deleted.Get(i) {
					tt.result.deleted.Set(readIdx + i)
				}
			}
			tt.result.deletedNum = tt.seg2.deletedNum
			// Merge seg1 into result, where the block of seg2 starts at readIdx
			mergeSegmentsDirty(&tt.seg1, tt.result, int64Cmp, readIdx, true)
			segmentsEqual(t, tt.expected, *tt.result)
		})
	}
}

// Fully deleted segments cannot be active in a BWArr (occupancy invariant), but the
// find methods guard against them so they stay safe for any segment state.
//
//nolint:exhaustruct
func Test_findsOnFullyDeletedSegment(t *testing.T) {
	t.Parallel()
	seg := segment[int64]{elements: []int64{23, 42}, deleted: boolsToLayeredBitSet([]bool{true, true}), deletedNum: 2} //nolint:exhaustruct
	assert.Equal(t, -1, seg.findRightmostNotDeleted(int64Cmp, 23))
	assert.Equal(t, -1, seg.findGTOE(int64Cmp, 23))
	assert.Equal(t, -1, seg.findLess(int64Cmp, 43))
}

// Exercises the defensive guard in the duplicate-handling branch of the binary search:
// reachable only when the bitset's firstUnset cache understates the first live element.
func Test_findRightmostNotDeletedCorruptedCache(t *testing.T) {
	t.Parallel()
	seg := segment[int64]{elements: []int64{7, 7, 7, 9}, deleted: boolsToLayeredBitSet([]bool{true, true, true, false}), deletedNum: 3} //nolint:exhaustruct
	seg.deleted.firstUnset = 0                                                                                                          // Below the real first live element (3).
	assert.Equal(t, -1, seg.findRightmostNotDeleted(int64Cmp, 7))
}

func Test_findRightmostNotDeleted(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		seg  segment[int64]
		val  int64
		want int
	}{
		{
			name: "one match",
			seg:  segment[int64]{elements: []int64{23}, deleted: newLayeredBitSet(1)},
			val:  23,
			want: 0,
		},
		{
			name: "one not match",
			seg:  segment[int64]{elements: []int64{23}, deleted: newLayeredBitSet(1)},
			val:  42,
			want: -1,
		},
		{
			name: "in the middle",
			seg: segment[int64]{
				elements: []int64{17, 23, 37, 42},
				deleted:  newLayeredBitSet(4),
			},
			val:  23,
			want: 1,
		},
		{
			name: "in the beginning",
			seg: segment[int64]{
				elements: []int64{17, 23, 37, 42},
				deleted:  newLayeredBitSet(4),
			},
			val:  17,
			want: 0,
		},
		{
			name: "in the end",
			seg: segment[int64]{
				elements: []int64{17, 23, 37, 42},
				deleted:  newLayeredBitSet(4),
			},
			val:  42,
			want: 3,
		},
		{
			name: "with deleted",
			seg: segment[int64]{
				elements: []int64{17, 23, 37, 42},
				deleted:  boolsToLayeredBitSet([]bool{true, true, false, true}),
			},
			val:  37,
			want: 2,
		},
		{
			name: "with deleted not match",
			seg: segment[int64]{
				elements: []int64{17, 23, 37, 42},
				deleted:  boolsToLayeredBitSet([]bool{false, true, false, false}),
			},
			val:  23,
			want: -1,
		},
		{
			name: "with deleted postfix",
			seg: segment[int64]{
				elements: []int64{17, 23, 37, 42, 49, 51, 69, 88},
				deleted:  boolsToLayeredBitSet([]bool{false, false, false, true, true, true, true, true}),
			},
			val:  37,
			want: 2,
		},
		{
			name: "should find rightmost",
			seg: segment[int64]{
				elements: []int64{17, 23, 23, 23, 37, 42, 49, 51},
				deleted:  newLayeredBitSet(8),
			},
			val:  23,
			want: 3,
		},
		{
			name: "should find rightmost not deleted",
			seg: segment[int64]{
				elements: []int64{17, 23, 23, 23, 37, 42, 49, 51},
				deleted:  boolsToLayeredBitSet([]bool{false, false, true, true, false, false, false, false}),
			},
			val:  23,
			want: 1,
		},
		{
			name: "should find rightmost not deleted in the middle",
			seg: segment[int64]{
				elements: []int64{17, 23, 23, 23, 37, 42, 49, 51},
				deleted:  boolsToLayeredBitSet([]bool{false, true, false, true, false, false, false, false}),
			},
			val:  23,
			want: 2,
		},
		{
			name: "live equal before a long deleted equal run",
			seg: segment[int64]{
				elements: []int64{1, 2, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 5, 9, 9},
				deleted: boolsToLayeredBitSet([]bool{
					false, false, false, false, true, true, true, true, true, true, true, true, true, true, false, false,
				}),
				deletedNum: 10,
			},
			val:  5,
			want: 3,
		},
		{
			name: "only smaller live before a deleted equal run",
			seg: segment[int64]{
				elements: []int64{1, 2, 5, 5, 5, 5, 5, 5, 9, 9},
				deleted: boolsToLayeredBitSet([]bool{
					false, false, true, true, true, true, true, true, false, false,
				}),
				deletedNum: 6,
			},
			val:  5,
			want: -1,
		},
		{
			name: "deleted equal run at the very beginning",
			seg: segment[int64]{
				elements:   []int64{5, 5, 5, 5, 9, 9, 9, 9},
				deleted:    boolsToLayeredBitSet([]bool{true, true, true, true, false, false, false, false}),
				deletedNum: 4,
			},
			val:  5,
			want: -1,
		},
		{
			name: "live equal, deleted smaller, then deleted equal run",
			seg: segment[int64]{
				elements:   []int64{4, 5, 5, 5, 5, 5, 5, 8},
				deleted:    boolsToLayeredBitSet([]bool{true, false, true, true, true, true, true, false}),
				deletedNum: 6,
			},
			val:  5,
			want: 1,
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equalf(t, tt.want, tt.seg.findRightmostNotDeleted(int64Cmp, tt.val), "searchInSegment(%v, %v)", tt.seg, tt.val)
		})
	}
}

// Covers every outcome of the range probes that findRightmostNotDeleted makes before the binary search.
func Test_findRightmostNotDeleted_RangeProbes(t *testing.T) {
	t.Parallel()
	elements := []int64{10, 10, 20, 30, 30, 40, 50, 60, 70, 80, 90, 100, 110, 120, 130, 140, 140, 150, 150, 160}
	deleted := make([]bool, len(elements))
	for _, i := range []int{0, 1, 18, 19} {
		deleted[i] = true
	}
	seg := segment[int64]{elements: elements, deleted: boolsToLayeredBitSet(deleted), deletedNum: 4}
	validateSegment(t, seg, int64Cmp)

	tests := []struct {
		name string
		val  int64
		want int
	}{
		{name: "above the last live element", val: 155, want: -1},
		{name: "above the last live element, equal to a deleted one", val: 160, want: -1},
		{name: "equal to the last live element, a deleted equal one follows", val: 150, want: 17},
		{name: "gap right below the last live element", val: 145, want: -1},
		{name: "duplicates right below the last live element", val: 140, want: 16},
		{name: "gap inside the range", val: 95, want: -1},
		{name: "duplicates inside the range", val: 30, want: 4},
		{name: "equal to the first live element", val: 20, want: 2},
		{name: "below the first live element", val: 15, want: -1},
		{name: "below the first live element, equal to a deleted one", val: 10, want: -1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, seg.findRightmostNotDeleted(int64Cmp, tt.val))
		})
	}
}

// Compares findRightmostNotDeleted with a linear scan on random segments.
func Test_findRightmostNotDeleted_MatchesLinearScan(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewSource(42))
	for range 2000 {
		seg, maxVal := randomSegment(t, r, 1+r.Intn(64))

		for v := int64(0); v <= maxVal+1; v++ {
			want := -1
			for i, el := range seg.elements {
				if el == v && !seg.deleted.Get(i) {
					want = i
				}
			}
			require.Equalf(t, want, seg.findRightmostNotDeleted(int64Cmp, v), "val %d in %v, deleted %v", v, seg.elements, seg.deleted.layers[0])
		}
	}
}

// Compares findGTOE and findLess with a linear scan. The off-centre midpoint differs from the centre only
// for ranges of 8 elements and more, so the segments are both smaller and much larger than that.
// The values to search for start below the minimum and end above the maximum of the segment.
func Test_segment_findGTOEAndFindLess_MatchLinearScan(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewSource(42))
	for range 2000 {
		seg, maxVal := randomSegment(t, r, 1+r.Intn(200))

		for v := int64(0); v <= maxVal+1; v++ {
			wantGTOE, wantLess := -1, -1
			for i, el := range seg.elements {
				if seg.deleted.Get(i) {
					continue
				}
				if el < v {
					wantLess = i // The rightmost live element less than v.
				} else if wantGTOE < 0 {
					wantGTOE = i // The leftmost live element greater than or equal to v.
				}
			}
			require.Equalf(t, wantGTOE, seg.findGTOE(int64Cmp, v), "findGTOE(%d) in %v, deleted %v", v, seg.elements, seg.deleted.layers[0])
			require.Equalf(t, wantLess, seg.findLess(int64Cmp, v), "findLess(%d) in %v, deleted %v", v, seg.elements, seg.deleted.layers[0])
		}
	}
}

// randomSegment builds a sorted segment of the given size with runs of equal elements, gaps between
// the values, and deleted elements. It returns the segment and its largest value; the smallest value
// is at least 1. The segment may have no live elements at all.
func randomSegment(t *testing.T, r *rand.Rand, size int) (segment[int64], int64) {
	seg := segment[int64]{elements: make([]int64, size), deleted: newLayeredBitSet(size), deletedNum: 0}
	val, live := int64(0), true
	for i := range seg.elements {
		if i == 0 || r.Intn(3) == 0 { // Start a new run of equal elements, sometimes with a gap before it.
			val += 1 + r.Int63n(2)
			live = true
		}
		seg.elements[i] = val
		if live && r.Intn(3) == 0 { // Inside a run, deleted elements go after the live ones.
			live = false
		}
		if !live {
			seg.deleted.Set(i)
			seg.deletedNum++
		}
	}
	if seg.deletedNum < size { // validateSegment does not support segments without live elements.
		validateSegment(t, seg, int64Cmp)
	}
	return seg, val
}

//nolint:exhaustruct
func Test_segment_findGTOE(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		seg  segment[int64]
		val  int64
		want int
	}{
		{
			name: "one match",
			seg:  segment[int64]{elements: []int64{23}, deleted: newLayeredBitSet(1)},
			val:  23,
			want: 0,
		},
		{
			name: "one greater",
			seg:  segment[int64]{elements: []int64{23}, deleted: newLayeredBitSet(1)},
			val:  11,
			want: 0,
		},
		{
			name: "first",
			seg:  segment[int64]{elements: []int64{17, 23, 37, 42}, deleted: newLayeredBitSet(4)},
			val:  11,
			want: 0,
		},
		{
			name: "last",
			seg:  segment[int64]{elements: []int64{17, 23, 37, 42}, deleted: newLayeredBitSet(4)},
			val:  42,
			want: 3,
		},
		{
			name: "in the middle",
			seg:  segment[int64]{elements: []int64{17, 23, 37, 42}, deleted: newLayeredBitSet(4)},
			val:  30,
			want: 2,
		},
		{
			name: "in the middle with deleted",
			seg:  segment[int64]{elements: []int64{17, 23, 37, 42}, deleted: boolsToLayeredBitSet([]bool{false, false, true, false})},
			val:  30,
			want: 3,
		},
		{
			name: "all less",
			seg:  segment[int64]{elements: []int64{17, 23, 37, 42}, deleted: newLayeredBitSet(4)},
			val:  101,
			want: -1,
		},
	}

	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equalf(t, tt.want, tt.seg.findGTOE(int64Cmp, tt.val), "searchInSegment(%v, %v)", tt.seg, tt.val)
		})
	}
}

//nolint:exhaustruct
func Test_segment_findLess(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		seg  segment[int64]
		val  int64
		want int
	}{
		{
			name: "one equal",
			seg:  segment[int64]{elements: []int64{23}, deleted: newLayeredBitSet(1)},
			val:  23,
			want: -1,
		},
		{
			name: "one less",
			seg:  segment[int64]{elements: []int64{23}, deleted: newLayeredBitSet(1)},
			val:  42,
			want: 0,
		},
		{
			name: "one greater",
			seg:  segment[int64]{elements: []int64{23}, deleted: newLayeredBitSet(1)},
			val:  11,
			want: -1,
		},
		{
			name: "last",
			seg:  segment[int64]{elements: []int64{17, 23, 37, 42}, deleted: newLayeredBitSet(4)},
			val:  77,
			want: 3,
		},
		{
			name: "first",
			seg:  segment[int64]{elements: []int64{17, 23, 37, 42}, deleted: newLayeredBitSet(4)},
			val:  11,
			want: -1,
		},
		{
			name: "last2",
			seg:  segment[int64]{elements: []int64{17, 23, 37, 42}, deleted: newLayeredBitSet(4)},
			val:  77,
			want: 3,
		},
		{
			name: "in the middle",
			seg:  segment[int64]{elements: []int64{17, 23, 37, 42}, deleted: newLayeredBitSet(4)},
			val:  30,
			want: 1,
		},
		{
			name: "in the middle with deleted",
			seg:  segment[int64]{elements: []int64{17, 23, 37, 42}, deleted: boolsToLayeredBitSet([]bool{false, true, false, false})},
			val:  30,
			want: 0,
		},
		{
			name: "all deleted",
			seg:  segment[int64]{elements: []int64{17, 23, 37, 42}, deleted: boolsToLayeredBitSet([]bool{true, true, true, true})},
			val:  23,
			want: -1,
		},
	}

	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equalf(t, tt.want, tt.seg.findLess(int64Cmp, tt.val), "searchInSegment(%v, %v)", tt.seg, tt.val)
		})
	}
}

func Test_segment_nextNonDeletedAfter(t *testing.T) {
	t.Parallel()
	seg := segment[int64]{ // nolint:exhaustruct
		elements: []int64{17, 23, 23, 23, 37, 42, 49, 51},
		deleted:  boolsToLayeredBitSet([]bool{false, true, false, true, false, false, false, false}),
	}
	tests := []struct {
		name string
		idx  int
		want int
	}{
		{
			name: "zero",
			idx:  -1,
			want: 0,
		},
		{
			name: "zero to second",
			idx:  0,
			want: 2,
		},
		{
			name: "first to second",
			idx:  1,
			want: 2,
		},
		{
			name: "second to forth",
			idx:  2,
			want: 4,
		},
		{
			name: "third to forth",
			idx:  3,
			want: 4,
		},
		{
			name: "the very last",
			idx:  7,
			want: 8,
		},
		{
			name: "after the very last",
			idx:  8,
			want: 8,
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, seg.nextNonDeletedAfter(tt.idx))
		})
	}
}

func Test_segment_AllDeleted(t *testing.T) {
	t.Parallel()
	seg := segment[int64]{ // nolint:exhaustruct
		elements: []int64{17, 23, 42, 51},
		deleted:  boolsToLayeredBitSet([]bool{true, true, true, true}),
	}
	assert.Equal(t, -1, seg.minNonDeletedIndex())
	assert.Equal(t, -1, seg.maxNonDeletedIndex())
}

//nolint:exhaustruct
func Test_segment_min(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		seg  segment[int64]
		want int
	}{
		{
			name: "all deleted",
			seg: segment[int64]{
				elements: []int64{17, 23, 37, 42},
				deleted:  boolsToLayeredBitSet([]bool{true, true, true, true}),
			},
			want: -1,
		},
		{
			name: "single element",
			seg: segment[int64]{
				elements: []int64{42},
				deleted:  newLayeredBitSet(1),
			},
			want: 0,
		},
		{
			name: "two elements - first is min",
			seg: segment[int64]{
				elements: []int64{17, 42},
				deleted:  newLayeredBitSet(2),
			},
			want: 0,
		},
		{
			name: "two equal elements - should return rightmost (FIFO)",
			seg: segment[int64]{
				elements: []int64{23, 23},
				deleted:  newLayeredBitSet(2),
			},
			want: 1,
		},
		{
			name: "three equal elements - should return rightmost",
			seg: segment[int64]{
				elements: []int64{23, 23, 23},
				deleted:  newLayeredBitSet(3),
			},
			want: 2,
		},
		{
			name: "equal elements with deleted after - should return last non-deleted",
			seg: segment[int64]{
				elements: []int64{23, 23, 23},
				deleted:  boolsToLayeredBitSet([]bool{false, false, true}),
			},
			want: 1,
		},
		{
			name: "equal elements with multiple deleted after - should return last non-deleted",
			seg: segment[int64]{
				elements: []int64{23, 23, 23, 23},
				deleted:  boolsToLayeredBitSet([]bool{false, false, true, true}),
			},
			want: 1,
		},
		{
			name: "sorted array - minimum is first",
			seg: segment[int64]{
				elements: []int64{17, 23, 37, 42},
				deleted:  newLayeredBitSet(4),
			},
			want: 0,
		},
		{
			name: "sorted array with equal minimums",
			seg: segment[int64]{
				elements: []int64{17, 17, 23, 37, 42},
				deleted:  newLayeredBitSet(5),
			},
			want: 1,
		},
		{
			name: "sorted array with equal minimums and deleted after",
			seg: segment[int64]{
				elements: []int64{17, 17, 17, 23, 37, 42},
				deleted:  boolsToLayeredBitSet([]bool{false, false, true, false, false, false}),
			},
			want: 1,
		},
		{
			name: "sorted array with larger elements after equal mins",
			seg: segment[int64]{
				elements: []int64{5, 5, 5, 10, 20, 30},
				deleted:  newLayeredBitSet(6),
			},
			want: 2,
		},
		{
			name: "first element deleted - min is second",
			seg: segment[int64]{
				elements: []int64{17, 23, 37, 42},
				deleted:  boolsToLayeredBitSet([]bool{true, false, false, false}),
			},
			want: 1,
		},
		{
			name: "sparse deleted elements",
			seg: segment[int64]{
				elements: []int64{17, 23, 37, 42},
				deleted:  boolsToLayeredBitSet([]bool{true, false, true, false}),
			},
			want: 1,
		},
		{
			name: "all equal non-deleted with deleted suffix",
			seg: segment[int64]{
				elements: []int64{10, 10, 10, 10, 10},
				deleted:  boolsToLayeredBitSet([]bool{false, false, false, true, true}),
			},
			want: 2,
		},
		{
			name: "complex case - equal mins, then deleted, then larger values",
			seg: segment[int64]{
				elements: []int64{5, 5, 5, 5, 10, 15, 20},
				deleted:  boolsToLayeredBitSet([]bool{false, false, false, true, false, false, false}),
			},
			want: 2,
		},
		{
			name: "single non-deleted in middle of deleted",
			seg: segment[int64]{
				elements: []int64{17, 23, 37, 42},
				deleted:  boolsToLayeredBitSet([]bool{true, true, false, true}),
			},
			want: 2,
		},
		{
			name: "equal elements at start with larger after",
			seg: segment[int64]{
				elements: []int64{1, 1, 2, 3, 4},
				deleted:  newLayeredBitSet(5),
			},
			want: 1,
		},
		{
			name: "invariant test - deleted only after equal non-deleted",
			seg: segment[int64]{
				elements: []int64{10, 10, 10, 10, 20, 30},
				deleted:  boolsToLayeredBitSet([]bool{false, false, true, true, false, false}),
			},
			want: 1,
		},
	}

	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := tt.seg.min(int64Cmp)
			assert.Equalf(t, tt.want, got, "min() returned index %d, want %d", got, tt.want)

			// Verify the returned index is not deleted
			if got >= 0 && got < len(tt.seg.elements) {
				assert.Falsef(t, tt.seg.deleted.Get(got), "min() returned deleted element at index %d", got)
			}
		})
	}
}

func Test_segment_min_ComparisonCount(t *testing.T) {
	t.Parallel()
	const rank = 16
	const size = 1 << rank
	// The binary search with its neighbour and equality checks, plus the two range probes of findRightmostNotDeleted.
	const maxSearchComparisons = rank + 1 + 2 + 2
	tests := []struct {
		name           string
		minBegin       int
		minEnd         int
		liveEnd        int
		maxComparisons int
	}{
		{name: "all equal", minEnd: size, liveEnd: size, maxComparisons: maxSearchComparisons},
		{name: "equal minimum prefix", minEnd: size / 2, liveEnd: size / 2, maxComparisons: maxSearchComparisons},
		{name: "deleted prefix and equal suffix", minBegin: 128, minEnd: size/2 + 128, liveEnd: size / 4, maxComparisons: maxSearchComparisons},
		{name: "unique minimum", minBegin: 128, minEnd: 129, liveEnd: 129, maxComparisons: 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			seg := segment[int64]{elements: make([]int64, size), deleted: newLayeredBitSet(size), deletedNum: 0}
			for i := range seg.elements {
				switch {
				case i < tt.minBegin:
					seg.elements[i] = 0
				case i < tt.minEnd:
					seg.elements[i] = 1
				default:
					seg.elements[i] = 2
				}
				if i < tt.minBegin || (i >= tt.liveEnd && i < tt.minEnd) {
					seg.deleted.Set(i)
					seg.deletedNum++
				}
			}
			validateSegment(t, seg, int64Cmp)

			comparisons := 0
			cmp := func(a, b int64) int {
				comparisons++
				return int64Cmp(a, b)
			}
			// Repeated queries must preserve both the result and the comparison bound.
			for range 2 {
				comparisons = 0
				assert.Equal(t, tt.liveEnd-1, seg.min(cmp))
				assert.LessOrEqual(t, comparisons, tt.maxComparisons)
			}
		})
	}
}

func validateSegment[T any](t *testing.T, seg segment[T], cmp CmpFunc[T]) {
	deleted, firstNonDelIdx, lastNonDelIdx := 0, 0, len(seg.elements)-1
	metNonDel := false
	for i := range seg.elements {
		if seg.deleted.Get(i) {
			deleted++
			continue
		}
		// If elements are equal, deleted must be after non-deleted;
		if i != 0 && cmp(seg.elements[i-1], seg.elements[i]) == 0 {
			if seg.deleted.Get(i - 1) {
				assert.Failf(t, "Order constraint", "at index %d and %d: equal elements %d, but deleted comes before non-deleted", i-1, i, seg.elements[i])
			}
		}
		lastNonDelIdx = i
		if !metNonDel {
			firstNonDelIdx = i
			metNonDel = true
		}

		if i >= len(seg.elements)-1 || seg.deleted.Get(i+1) {
			continue
		}
		assert.LessOrEqual(t, cmp(seg.elements[i], seg.elements[i+1]), 0)
	}
	assert.Equal(t, deleted, seg.deletedNum)
	assert.GreaterOrEqual(t, firstNonDelIdx, seg.minNonDeletedIndex())
	assert.LessOrEqual(t, lastNonDelIdx, seg.maxNonDeletedIndex())
}

func segmentsEqual[T any](t *testing.T, expected, actual segment[T]) {
	require.Len(t, actual.elements, len(expected.elements))
	require.Equal(t, expected.deletedNum, actual.deletedNum)
	for i := range expected.elements {
		assert.Equal(t, expected.deleted.Get(i), actual.deleted.Get(i))
		if !expected.deleted.Get(i) {
			assert.Equal(t, expected.elements[i], actual.elements[i])
		}
	}
}
