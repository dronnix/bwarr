package bwarr

import (
	"math"
)

// maxRanks is the number of segment ranks: one bit of BWArr.activeMask for each rank.
const maxRanks = 64

// segmentSizes holds the segment size for every rank: Fibonacci numbers 1, 2, 3, 5, 8, ...
// Each size is the sum of the two previous ones, so two full neighbour segments (ranks r and r+1)
// fill the segment of rank r+2 exactly.
var segmentSizes = makeSegmentSizes() //nolint:gochecknoglobals // Read-only lookup table.

func makeSegmentSizes() [maxRanks]int {
	var sizes [maxRanks]int
	sizes[0], sizes[1] = 1, 2
	for rank := 2; rank < maxRanks; rank++ {
		// The sizes of the highest ranks do not fit into a 32-bit int. Such ranks can never be reached there,
		// so their size is capped: the table must stay sorted for the lookups in it.
		size := min(uint64(sizes[rank-1])+uint64(sizes[rank-2]), math.MaxInt) //nolint:gosec // Sizes are positive.
		sizes[rank] = int(size)                                               //nolint:gosec // Capped by MaxInt.
	}
	return sizes
}

// ranksToFit returns the number of ranks whose segment size does not exceed elements.
func ranksToFit(elements uint64) int {
	rank := 0
	for rank < maxRanks && uint64(segmentSizes[rank]) <= elements { //nolint:gosec // Sizes are positive.
		rank++
	}
	return rank
}

type segment[T any] struct {
	elements   []T            // Stores user's data.
	deleted    *layeredBitSet // Stores whether i-th element is deleted.
	deletedNum int            // Number of deleted elements in the segment.
}

func createSegments[T any](fromRank, toRank int) []segment[T] {
	segments := make([]segment[T], toRank-fromRank)
	for i := fromRank; i < toRank; i++ {
		segments[i-fromRank] = makeSegment[T](i)
	}
	return segments
}

func makeSegment[T any](rank int) segment[T] {
	l := segmentSizes[rank]
	return segment[T]{
		elements:   make([]T, l),
		deleted:    newLayeredBitSet(l),
		deletedNum: 0,
	}
}

// Merge lowSeg and highSeg into highSeg using highSeg free space at the beginning.
// The high block is highSeg.elements[highSegReadIdx:]: it always ends at the end of the segment,
// and it needs len(lowSeg.elements) free slots in front of it. The blocks may differ in length.
func mergeSegments[T any](lowSeg, highSeg *segment[T], cmp CmpFunc[T], highSegReadIdx int) {
	if lowSeg.deletedNum == 0 && highSeg.deletedNum == 0 {
		mergeSegmentsClean(lowSeg, highSeg, cmp, highSegReadIdx)
	} else {
		mergeSegmentsDirty(lowSeg, highSeg, cmp, highSegReadIdx, false)
	}
}

// disjointBlocksMinLen is the smallest block length for which mergeSegmentsClean checks whether the blocks
// interleave at all. Short merges are the most frequent ones, and the check does not pay off for them.
const disjointBlocksMinLen = 8

// mergeSegmentsClean is the fast path for merging segments with no deleted elements.
func mergeSegmentsClean[T any](lowSeg, highSeg *segment[T], cmp CmpFunc[T], highSegReadIdx int) {
	lowSegEnd := len(lowSeg.elements)
	highSegWriteIdx := highSegReadIdx - lowSegEnd
	highSegEnd := len(highSeg.elements)

	// Sub-slice so the compiler can prove loop indices are in bounds (BCE).
	highElems := highSeg.elements[:highSegEnd]
	lowElems := lowSeg.elements[:lowSegEnd]

	// Disjoint blocks: when keys arrive in sorted order the blocks do not interleave,
	// and one or two comparisons replace the merge loop with a plain copy.
	if lowSegEnd >= disjointBlocksMinLen {
		if cmp(highElems[highSegReadIdx], lowElems[lowSegEnd-1]) > 0 { // Every low element goes first.
			copy(highElems[highSegWriteIdx:], lowElems) // The high block is already in place.
			return
		}
		if cmp(highElems[highSegEnd-1], lowElems[0]) <= 0 { // Every high element goes first, equal ones too.
			copy(highElems[highSegWriteIdx:], highElems[highSegReadIdx:])
			copy(highElems[highSegEnd-lowSegEnd:], lowElems)
			return
		}
	}

	lowSegReadIdx := 0

	for highSegReadIdx < len(highElems) && lowSegReadIdx < len(lowElems) {
		if cmp(highElems[highSegReadIdx], lowElems[lowSegReadIdx]) <= 0 {
			highElems[highSegWriteIdx] = highElems[highSegReadIdx]
			highSegReadIdx++
		} else {
			highElems[highSegWriteIdx] = lowElems[lowSegReadIdx]
			lowSegReadIdx++
		}
		highSegWriteIdx++
	}

	copy(highSeg.elements[highSegWriteIdx:], highSeg.elements[highSegReadIdx:highSegEnd])
	copy(highSeg.elements[highSegWriteIdx:], lowSeg.elements[lowSegReadIdx:lowSegEnd])
}

// mergeSegmentsDirty is the slow path for merging segments that have deleted elements.
// FIFO invariants for equal elements: the newer element goes first, except deleted elements,
// which go after non-deleted ones. lowSegIsNewer tells which segment holds the newer elements:
// the high one on insert cascades, the low one on delete consolidation.
func mergeSegmentsDirty[T any](lowSeg, highSeg *segment[T], cmp CmpFunc[T], highSegReadIdx int, lowSegIsNewer bool) {
	lowSegEnd := len(lowSeg.elements)
	highSegWriteIdx := highSegReadIdx - lowSegEnd
	highSegEnd := len(highSeg.elements)

	// Sub-slice so the compiler can prove loop indices are in bounds (BCE).
	highElems := highSeg.elements[:highSegEnd]
	lowElems := lowSeg.elements[:lowSegEnd]

	// Write pointer is always behind the read pointer (gap = remaining lowSeg elements),
	// so writes never overwrite unread positions — safe to read/write in-place.
	lowSegReadIdx := 0

	for highSegReadIdx < len(highElems) && lowSegReadIdx < len(lowElems) {
		var takeLow bool
		cmpResult := cmp(highElems[highSegReadIdx], lowElems[lowSegReadIdx])
		if cmpResult != 0 {
			takeLow = cmpResult > 0
		} else if lowSegIsNewer { // Equal elements: take the newer one, unless it is deleted.
			takeLow = !lowSeg.deleted.Get(lowSegReadIdx)
		} else {
			takeLow = highSeg.deleted.Get(highSegReadIdx)
		}
		if takeLow {
			highElems[highSegWriteIdx] = lowElems[lowSegReadIdx]
			setOrUnset(highSeg.deleted, highSegWriteIdx, lowSeg.deleted.Get(lowSegReadIdx))
			lowSegReadIdx++
		} else {
			highElems[highSegWriteIdx] = highElems[highSegReadIdx]
			setOrUnset(highSeg.deleted, highSegWriteIdx, highSeg.deleted.Get(highSegReadIdx))
			highSegReadIdx++
		}
		highSegWriteIdx++
	}

	// At most one of the tails is non-empty. TODO: Copy tail bits word-wise (needs a shifted bit-range copy).
	copyTailWithBits(highSeg, highSegWriteIdx, highSeg, highSegReadIdx, highSegEnd)
	copyTailWithBits(highSeg, highSegWriteIdx, lowSeg, lowSegReadIdx, lowSegEnd)

	highSeg.deletedNum += lowSeg.deletedNum
}

// copyTailWithBits copies src elements and their deleted bits from [readIdx, end) into dst starting at writeIdx.
func copyTailWithBits[T any](dst *segment[T], writeIdx int, src *segment[T], readIdx, end int) {
	for ; readIdx < end; readIdx++ {
		dst.elements[writeIdx] = src.elements[readIdx]
		setOrUnset(dst.deleted, writeIdx, src.deleted.Get(readIdx))
		writeIdx++
	}
}

func demoteSegment[T any](from, to *segment[T]) {
	for r, w := from.deleted.FindFirstUnsetBit(), 0; r >= 0; r = from.deleted.FindNextUnsetBit(r) {
		to.elements[w] = from.elements[r]
		w++
	}
	to.deletedNum = 0 // Since demoteSegment is called only when we have exact len(to.elements) undeleted elements in from.
	to.deleted.Reset()
}

// resetDeleted drops all deleted marks, making every element count as live.
func (s *segment[T]) resetDeleted() {
	s.deleted.Reset()
	s.deletedNum = 0
}

// moveNonDeletedValuesToSegmentEnd moves all non-deleted values to the end of the segment, preserving their order.
// It is used when the segment has reached its deleted-elements threshold, as preparation for merging with a lower
// segment: the first seg.deletedNum slots become free space for the merge.
func moveNonDeletedValuesToSegmentEnd[T any](seg *segment[T]) {
	length := len(seg.elements)
	liveFrom := seg.deletedNum
	// Write pointer >= read pointer always, so reads see original bits.
	// Every position from length-1 down to liveFrom is written exactly once (Unset).
	writePointer := length - 1
	readPointer := length - 1
	for writePointer >= liveFrom {
		if !seg.deleted.Get(readPointer) {
			seg.elements[writePointer] = seg.elements[readPointer]
			seg.deleted.Unset(writePointer)
			writePointer--
		}
		readPointer--
	}
}

func setOrUnset(bs *layeredBitSet, idx int, value bool) {
	if value {
		bs.Set(idx)
	} else {
		bs.Unset(idx)
	}
}

// midpointSkewShift moves the split point of the binary searches below the centre of the range:
// the range is split as 3/8 : 5/8 instead of 1/2 : 1/2.
// Measured on 3,524,577 random int64 keys: lookups of existing keys are 8-9% faster than with exact halves,
// lookups of missing keys 1-2% faster, and a search makes about 3% more comparisons.
// A smaller skew (7/16 : 9/16) gives 3-4% on existing keys for about 1% more comparisons.
// The skew comes from the layout with segments of a power of two of elements, where it gave 30-40%: there
// the first probes of exact halves (1/2, 1/4, 3/4, ...) compete for the same cache sets.
const midpointSkewShift = 2

// returns index of the rightmost element equal to val that is not deleted.
func (s *segment[T]) findRightmostNotDeleted(cmp CmpFunc[T], val T) int {
	maxNonDel := s.maxNonDeletedIndex()
	if maxNonDel < 0 {
		return -1
	}
	// Sub-slice for BCE: the compiler tracks len(elems) through e's mutations.
	elems := s.elements[:maxNonDel+1]
	b := s.minNonDeletedIndex()
	e := len(elems)
	// Range probes: two comparisons reject a segment whose live keys are all below or all above val.
	// Segments do not share key ranges when keys arrive in sorted order, so a lookup skips
	// most of them without a binary search.
	cmpRes := cmp(val, elems[maxNonDel])
	if cmpRes > 0 {
		return -1
	}
	if cmpRes == 0 { // The last live element is the rightmost live element equal to val.
		return maxNonDel
	}
	if cmp(val, elems[b]) < 0 {
		return -1
	}
	// The search could skip the last live element, but e = maxNonDel costs 1-2% on random keys (measured).
	for b < e {
		half := (e - b) >> 1
		m := b + half - half>>midpointSkewShift
		cmpRes = cmp(val, elems[m])
		switch {
		case cmpRes < 0:
			e = m
		case cmpRes > 0:
			b = m + 1
		default: // elements are equal - follow invariant: deleted elements are to the right (higher index) of non-deleted ones.
			if !s.deleted.Get(m) {
				b = m + 1
				continue
			}
			// m is a deleted equal element. Equal elements are contiguous and the live ones sit left of the
			// deleted ones, so the rightmost live equal element, if it exists, is the closest live element
			// below m. If that element is not equal to val, no live equal element exists.
			idx := s.deleted.FindPrevUnsetBit(m)
			if idx < 0 || cmp(elems[idx], val) != 0 {
				return -1
			}
			return idx
		}
	}

	// The first live element is not greater than val, so the search has moved b past it: b > 0.
	idx := b - 1
	if s.deleted.Get(idx) {
		return -1
	}
	if cmp(elems[idx], val) != 0 {
		return -1
	}
	return idx
}

// returns minimum element index with respect to FIFO constraint: if we have
// several equal minimum elements, finds the rightmost one in O(log N) time.
func (s *segment[T]) min(cmp CmpFunc[T]) int {
	minIdx := s.minNonDeletedIndex()
	if minIdx < 0 {
		// Direct callers may supply an all-deleted segment; active BWArr segments always have live elements.
		return -1
	}
	// Skip binary search when no live equal element follows.
	// A deleted neighbour is enough to stop: deleted equal elements always sit right of live ones.
	nextIdx := minIdx + 1
	if nextIdx == len(s.elements) || s.deleted.Get(nextIdx) || cmp(s.elements[nextIdx], s.elements[minIdx]) != 0 {
		return minIdx
	}
	return s.findRightmostNotDeleted(cmp, s.elements[minIdx])
}

// returns index of the leftmost element that is greater or equal to val and is not deleted.
// If all elements are less than val, returns -1.
func (s *segment[T]) findGTOE(cmp CmpFunc[T], val T) int {
	maxNonDel := s.maxNonDeletedIndex()
	if maxNonDel < 0 {
		return -1
	}
	elems := s.elements[:maxNonDel+1]
	b := s.minNonDeletedIndex()
	e := len(elems)
	for b < e {
		half := (e - b) >> 1
		m := b + half - half>>midpointSkewShift
		cmpRes := cmp(val, elems[m])
		if cmpRes <= 0 {
			e = m
		} else {
			b = m + 1
		}
	}
	if b > maxNonDel {
		return -1
	}
	return s.nextNonDeletedAfter(b - 1)
}

// returns index of the rightmost element that is less than val and is not deleted.
// If all elements are greater or equal to val, returns -1.
func (s *segment[T]) findLess(cmp CmpFunc[T], val T) int {
	maxNonDel := s.maxNonDeletedIndex()
	if maxNonDel < 0 {
		return -1
	}
	elems := s.elements[:maxNonDel+1]
	b, e := s.minNonDeletedIndex()-1, maxNonDel
	for b < e {
		half := (e - b) >> 1
		m := b + half + 1 - half>>midpointSkewShift
		cmpRes := cmp(val, elems[m])
		if cmpRes > 0 {
			b = m
		} else {
			e = m - 1
		}
	}
	return s.prevNonDeletedBefore(e + 1)
}

func (s *segment[T]) minNonDeletedIndex() int {
	return s.deleted.FindFirstUnsetBit()
}

func (s *segment[T]) maxNonDeletedIndex() int {
	return s.deleted.FindLastUnsetBit()
}

func (s *segment[T]) nextNonDeletedAfter(index int) int {
	var r int
	if index < 0 {
		r = s.deleted.FindFirstUnsetBit()
	} else {
		r = s.deleted.FindNextUnsetBit(index)
	}
	if r < 0 {
		return len(s.elements)
	}
	return r
}

func (s *segment[T]) prevNonDeletedBefore(index int) int {
	if index >= len(s.elements) {
		return s.deleted.FindLastUnsetBit()
	}
	return s.deleted.FindPrevUnsetBit(index)
}

func (s *segment[T]) deepCopy() segment[T] {
	newSeg := segment[T]{
		elements:   make([]T, len(s.elements)),
		deleted:    s.deleted.DeepCopy(),
		deletedNum: s.deletedNum,
	}
	copy(newSeg.elements, s.elements)
	return newSeg
}

func calculateWhiteSegmentsQuantity(capacity int) int {
	if capacity < 0 {
		panic("negative capacity")
	}
	return ranksToFit(uint64(capacity)) // Rank of the highest segment needed for `capacity` elements, plus one.
}
