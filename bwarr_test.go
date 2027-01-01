package bwarr

import (
	"math/rand"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNewBWArrInt64(t *testing.T) {
	t.Parallel()
	testNewBWArr(t, int64Cmp)
}

func TestNewBWArrTestStruct(t *testing.T) {
	t.Parallel()
	testNewBWArr(t, testStructCmp)
}

func TestBWArr_Insert(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name         string
		bwaBefore    *BWArr[int64]
		addedElement int64
		bwaAfter     *BWArr[int64]
	}{
		{
			name:         "add to empty",
			bwaBefore:    New(int64Cmp, 0),
			addedElement: 23,
			bwaAfter:     makeInt64BWAFromWhite([][]int64{{23}, {0, 0}}, 1),
		},
		{
			name:         "add having one element",
			bwaBefore:    makeInt64BWAFromWhite([][]int64{{23}, {0, 0}}, 1),
			addedElement: 42,
			bwaAfter:     makeInt64BWAFromWhite([][]int64{{0}, {23, 42}}, 2),
		},
		{
			name:         "add to full",
			bwaBefore:    makeInt64BWAFromWhite([][]int64{{31}, {23, 42}}, 3),
			addedElement: 37,
			bwaAfter:     makeInt64BWAFromWhite([][]int64{{0}, {0, 0}, {23, 31, 37, 42}}, 4),
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tt.bwaBefore.Insert(tt.addedElement)
			validateBWArr(t, tt.bwaBefore)
			bwaEqual(t, tt.bwaAfter, tt.bwaBefore)
		})
	}
}

// A segment deactivated with deleted elements (merged upward, demoted, or retained by Clear)
// must not leak its stale deleted state when reused as an insert destination.
func TestBWArr_InsertIntoReactivatedSegment(t *testing.T) {
	t.Parallel()
	bwa := New(int64Cmp, 0)
	for i := int64(1); i <= 7; i++ {
		bwa.Insert(i) // total=7: rank2={1,2,3,4}, rank1={5,6}, rank0={7}
	}
	// Mark the last element of the rank-2 segment deleted (segment stays active).
	_, found := bwa.Delete(4)
	require.True(t, found)
	// Merge the dirty rank-2 segment upward, deactivating it...
	bwa.Insert(8)
	// ...and grow until it is reactivated as the insert destination.
	for i := int64(9); i <= 12; i++ {
		bwa.Insert(i)
	}
	validateBWArr(t, bwa)

	assert.True(t, bwa.Has(12), "freshly inserted element must be findable")
	assert.Equal(t, 11, bwa.Len(), "12 inserted, 1 deleted")
	visited := 0
	bwa.Ascend(func(int64) bool { visited++; return true })
	assert.Equal(t, 11, visited, "Ascend must visit all live elements")
}

func TestBWArr_InsertAfterClearKeepingSegments(t *testing.T) {
	t.Parallel()
	bwa := New(int64Cmp, 0)
	for i := int64(1); i <= 4; i++ {
		bwa.Insert(i) // rank2={1,2,3,4}
	}
	// The retained rank-2 segment keeps a deleted flag over Clear(false).
	_, found := bwa.Delete(4)
	require.True(t, found)
	bwa.Clear(false)

	for i := int64(101); i <= 104; i++ {
		bwa.Insert(i) // the 4th insert reuses the retained rank-2 segment
	}
	validateBWArr(t, bwa)

	assert.Equal(t, 4, bwa.Len())
	for i := int64(101); i <= 104; i++ {
		assert.Truef(t, bwa.Has(i), "element %d must be findable after Clear(false) and reinsert", i)
	}
}

//nolint:exhaustruct
func TestBWArr_ReplaceOrInsert(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name              string
		toInsertBefore    []testStruct
		toReplaceOrInsert testStruct
		expectedFound     bool
		expectedOld       testStruct
	}{
		{
			name:              "empty",
			toInsertBefore:    []testStruct{},
			toReplaceOrInsert: testStruct{I: 23},
			expectedFound:     false,
		},
		{
			name:              "no match",
			toInsertBefore:    []testStruct{{I: 23}, {I: 42}},
			toReplaceOrInsert: testStruct{I: 37},
			expectedFound:     false,
		},
		{
			name:              "one match",
			toInsertBefore:    []testStruct{{I: 23}, {I: 42, Lbl: "Foo"}, {I: 37}},
			toReplaceOrInsert: testStruct{I: 42, Lbl: "Bar"},
			expectedFound:     true,
			expectedOld:       testStruct{I: 42, Lbl: "Foo"},
		},
		{
			name:              "two matches",
			toInsertBefore:    []testStruct{{I: 23}, {I: 42, Lbl: "Foo"}, {I: 42, Lbl: "Bar"}, {I: 37}},
			toReplaceOrInsert: testStruct{I: 42, Lbl: "Baz"},
			expectedFound:     true,
			expectedOld:       testStruct{I: 42, Lbl: "Foo"},
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			bwa := New(testStructCmp, 0)
			for _, elem := range tt.toInsertBefore {
				bwa.Insert(elem)
			}
			old, found := bwa.ReplaceOrInsert(tt.toReplaceOrInsert)
			validateBWArr(t, bwa)
			assert.Equal(t, tt.expectedFound, found)
			if tt.expectedFound {
				assert.Equal(t, tt.expectedOld, old)
			} else {
				assert.Equal(t, testStruct{}, old)
			}
			assert.True(t, bwa.Has(tt.toReplaceOrInsert))
		})
	}
}

func TestBWArr_HasAndGet(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name            string
		elemsToAdd      []int64
		elementToSearch int64
		want            bool
	}{
		{
			name:            "empty",
			elemsToAdd:      []int64{},
			elementToSearch: 23,
			want:            false,
		},
		{
			name:            "one match",
			elemsToAdd:      []int64{23},
			elementToSearch: 23,
			want:            true,
		},
		{
			name:            "match from two",
			elemsToAdd:      []int64{23, 42},
			elementToSearch: 42,
			want:            true,
		},
		{
			name:            "match from three",
			elemsToAdd:      []int64{23, 42, 37},
			elementToSearch: 37,
			want:            true,
		},
		{
			name:            "match from seven",
			elemsToAdd:      []int64{23, 42, 37, 17, 31, 29, 41},
			elementToSearch: 37,
			want:            true,
		},
		{
			name:            "not match",
			elemsToAdd:      []int64{23, 42, 37, 17, 31, 29, 41},
			elementToSearch: 13,
			want:            false,
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			bwa := New(int64Cmp, 0)
			for _, elem := range tt.elemsToAdd {
				bwa.Insert(elem)
			}
			assert.Equalf(t, tt.want, bwa.Has(tt.elementToSearch), "Contains(%v)", tt.elementToSearch)
			elem, found := bwa.Get(tt.elementToSearch)
			assert.Equal(t, tt.want, found)
			if tt.want {
				assert.Equal(t, tt.elementToSearch, elem)
			}
		})
	}
}

func TestBWArr_GetStability(t *testing.T) {
	t.Parallel()

	bwa := New(stabValCmp, 10)

	// Insert elements with duplicate values but different sequence numbers
	elements := []stabVal{
		{val: 5, seq: 1},
		{val: 3, seq: 2},
		{val: 5, seq: 3}, // duplicate of val=5
		{val: 7, seq: 4},
		{val: 5, seq: 5}, // another duplicate of val=5
		{val: 3, seq: 6}, // duplicate of val=3
	}

	for _, elem := range elements {
		bwa.Insert(elem)
	}
	validateBWArr(t, bwa)

	// Test Get stability: should return the leftmost (first inserted) element
	// For val=5, we inserted seq=1, seq=3, seq=5, so Get should return seq=1
	got, found := bwa.Get(stabVal{val: 5})
	assert.True(t, found, "should find element with val=5")
	assert.Equal(t, 5, got.val, "returned element should have val=5")
	assert.Equal(t, 1, got.seq, "should return the leftmost (first inserted) element with seq=1")

	// For val=3, we inserted seq=2, seq=6, so Get should return seq=2
	got, found = bwa.Get(stabVal{val: 3})
	assert.True(t, found, "should find element with val=3")
	assert.Equal(t, 3, got.val, "returned element should have val=3")
	assert.Equal(t, 2, got.seq, "should return the leftmost (first inserted) element with seq=2")

	// For val=7, only one element with seq=4
	got, found = bwa.Get(stabVal{val: 7})
	assert.True(t, found, "should find element with val=7")
	assert.Equal(t, 7, got.val, "returned element should have val=7")
	assert.Equal(t, 4, got.seq, "should return element with seq=4")

	// For val=99, element doesn't exist
	_, found = bwa.Get(stabVal{val: 99})
	assert.False(t, found, "should not find element with val=99")
}

func TestBWArr_DeleteStability(t *testing.T) {
	t.Parallel()

	bwa := New(stabValCmp, 10)

	// Insert elements with duplicate values but different sequence numbers
	elements := []stabVal{
		{val: 23, seq: 0},
		{val: 23, seq: 1},
		{val: 23, seq: 2},
		{val: 23, seq: 3},
		{val: 23, seq: 4},
		{val: 23, seq: 5},
		{val: 23, seq: 6},
	}

	for _, elem := range elements {
		bwa.Insert(elem)
	}
	validateBWArr(t, bwa)

	// Delete elements one by one and check stability
	for i := range elements {
		deletedElem, found := bwa.Delete(stabVal{val: 23})
		validateBWArr(t, bwa)
		assert.True(t, found, "should find element to delete")
		assert.Equal(t, i, deletedElem.seq, "should delete the leftmost (first inserted) element with seq=%d", i)
	}
}

func TestBWArr_Min(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		elemsToAdd []int64
		want       int64
		found      bool
	}{
		{
			name:       "empty",
			elemsToAdd: []int64{},
			want:       0,
			found:      false,
		},
		{
			name:       "one",
			elemsToAdd: []int64{23},
			want:       23,
			found:      true,
		},
		{
			name:       "two",
			elemsToAdd: []int64{42, 23},
			want:       23,
			found:      true,
		},
		{
			name:       "7",
			elemsToAdd: []int64{24, 42, 23, 27, 23, 7, 61},
			want:       7,
			found:      true,
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			bwa := New(int64Cmp, 0)
			for _, elem := range tt.elemsToAdd {
				bwa.Insert(elem)
			}
			validateBWArr(t, bwa)
			elem, found := bwa.Min()
			validateBWArr(t, bwa)
			assert.Equal(t, tt.found, found)
			assert.Equal(t, tt.want, elem)
		})
	}
}

func TestBWArr_Max(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name       string
		elemsToAdd []int64
		want       int64
		found      bool
	}{
		{
			name:       "empty",
			elemsToAdd: []int64{},
			want:       0,
			found:      false,
		},
		{
			name:       "one",
			elemsToAdd: []int64{23},
			want:       23,
			found:      true,
		},
		{
			name:       "two",
			elemsToAdd: []int64{42, 23},
			want:       42,
			found:      true,
		},
		{
			name:       "61",
			elemsToAdd: []int64{24, 42, 23, 27, 23, 7, 61},
			want:       61,
			found:      true,
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			bwa := New(int64Cmp, 0)
			for _, elem := range tt.elemsToAdd {
				bwa.Insert(elem)
			}
			validateBWArr(t, bwa)
			elem, found := bwa.Max()
			validateBWArr(t, bwa)
			assert.Equal(t, tt.found, found)
			assert.Equal(t, tt.want, elem)
		})
	}
}

func TestBWArr_DelMinStability(t *testing.T) { // Also covers Min stability.
	t.Parallel()
	bwa := New(stabValCmp, 10)

	// Insert elements with duplicate values but different sequence numbers
	elements := []stabVal{
		{val: 23, seq: 0},
		{val: 23, seq: 1},
		{val: 23, seq: 2},
		{val: 23, seq: 3},
		{val: 23, seq: 4},
		{val: 23, seq: 5},
		{val: 23, seq: 6},
	}

	for _, elem := range elements {
		bwa.Insert(elem)
	}
	validateBWArr(t, bwa)

	// Delete elements one by one and check stability
	for i := range elements {
		deletedElem, found := bwa.DeleteMin()
		validateBWArr(t, bwa)
		assert.True(t, found, "should find element to delete")
		assert.Equal(t, i, deletedElem.seq, "should delete the leftmost (first inserted) element with seq=%d", i)
	}
}

func TestBWArr_DelMaxStability(t *testing.T) { // Also covers Max stability.
	t.Parallel()

	bwa := New(stabValCmp, 10)

	// Insert elements with duplicate values but different sequence numbers
	elements := []stabVal{
		{val: 23, seq: 0},
		{val: 23, seq: 1},
		{val: 23, seq: 2},
		{val: 23, seq: 3},
		{val: 23, seq: 4},
		{val: 23, seq: 5},
		{val: 23, seq: 6},
	}

	for _, elem := range elements {
		bwa.Insert(elem)
	}
	validateBWArr(t, bwa)

	// Delete elements one by one and check stability
	for i := range elements {
		deletedElem, found := bwa.DeleteMax()
		validateBWArr(t, bwa)
		assert.True(t, found, "should find element to delete")
		assert.Equal(t, i, deletedElem.seq, "should delete the leftmost (first inserted) element with seq=%d", i)
	}
}

func TestBWArr_MinMaxDuplicateRun(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		peek   func(*BWArr[stabVal]) (stabVal, bool)
		remove func(*BWArr[stabVal]) (stabVal, bool)
	}{
		{name: "min", peek: (*BWArr[stabVal]).Min, remove: (*BWArr[stabVal]).DeleteMin},
		{name: "max", peek: (*BWArr[stabVal]).Max, remove: (*BWArr[stabVal]).DeleteMax},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			for _, count := range []int{1023, 1024} {
				t.Run(strconv.Itoa(count), func(t *testing.T) {
					t.Parallel()
					bwa := New(stabValCmp, count)
					for i := range count {
						bwa.Insert(stabVal{val: 23, seq: i})
					}
					validateBWArr(t, bwa)

					for i := range count {
						want := stabVal{val: 23, seq: i}
						// Repeated peeks must return the same FIFO element without consuming it.
						for range 2 {
							got, found := tt.peek(bwa)
							require.True(t, found)
							require.Equal(t, want, got)
						}
						got, found := tt.remove(bwa)
						require.True(t, found)
						require.Equal(t, want, got)
						require.Equal(t, count-i-1, bwa.Len())
						validateBWArr(t, bwa)
					}
					_, found := tt.peek(bwa)
					assert.False(t, found)
					_, found = tt.remove(bwa)
					assert.False(t, found)
				})
			}
		})
	}
}

func TestBWArr_DeleteMin(t *testing.T) {
	t.Parallel()
	elems := []int64{87, 42, 23, 27, 23, 29, 61, 17, 51, 50, 11, 90}
	bwa := New(int64Cmp, len(elems))
	for _, elem := range elems {
		bwa.Insert(elem)
	}
	validateBWArr(t, bwa)
	slices.Sort(elems)

	for i := range elems {
		elem, found := bwa.DeleteMin()
		validateBWArr(t, bwa)
		assert.True(t, found)
		assert.Equal(t, elems[i], elem, "DeleteMin() on %d iteration", i)
	}
}

func TestBWArr_DeleteMax(t *testing.T) {
	t.Parallel()
	elems := []int64{87, 42, 23, 27, 23, 29, 61, 17, 51, 50, 11, 90}
	bwa := New(int64Cmp, len(elems))
	for _, elem := range elems {
		bwa.Insert(elem)
	}
	validateBWArr(t, bwa)
	slices.SortFunc(elems, func(a, b int64) int { return int(b - a) })

	for i := range elems {
		elem, found := bwa.DeleteMax()
		validateBWArr(t, bwa)
		assert.True(t, found)
		assert.Equal(t, elems[i], elem, "DeleteMax() on %d iteration", i)
	}
}

func TestBWArr_Delete(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name            string
		before          *BWArr[int64]
		elementToDelete int64
		after           *BWArr[int64]
		expected        bool
	}{
		{
			name:            "not found",
			before:          makeInt64BWAFromWhite([][]int64{{23}}, 1),
			elementToDelete: 42,
			after:           makeInt64BWAFromWhite([][]int64{{23}}, 1),
			expected:        false,
		},
		{
			name:            "remove from first segment",
			before:          makeInt64BWAFromWhite([][]int64{{17}, {23, 42}}, 3),
			elementToDelete: 17,
			after:           makeInt64BWAFromWhite([][]int64{{0}, {23, 42}}, 2),
			expected:        true,
		},
		{
			name:            "remove from second segment with demote to first",
			before:          makeInt64BWAFromWhite([][]int64{{0}, {23, 42}}, 2),
			elementToDelete: 23,
			after:           makeInt64BWAFromWhite([][]int64{{42}, {0, 0}}, 1),
			expected:        true,
		},
		{
			name:            "remove from second segment with merge",
			before:          makeInt64BWAFromWhite([][]int64{{17}, {23, 42}}, 3),
			elementToDelete: 23,
			after:           makeInt64BWAFromWhite([][]int64{{0}, {17, 42}}, 2),
			expected:        true,
		},
		{
			name:            "remove from third without demote",
			before:          makeInt64BWAFromWhite([][]int64{{0}, {0, 0}, {17, 23, 37, 42}}, 4),
			elementToDelete: 23,
			after:           markDel(makeInt64BWAFromWhite([][]int64{{0}, {0, 0}, {17, 23, 37, 42}}, 4), bwaIdx{2, 1}),
			expected:        true,
		},
		{
			name:            "remove from third with demote to second",
			before:          markDel(makeInt64BWAFromWhite([][]int64{{1}, {0, 0}, {17, 23, 37, 42}}, 5), bwaIdx{2, 2}),
			elementToDelete: 23,
			after:           makeInt64BWAFromWhite([][]int64{{1}, {17, 42}, {0, 0, 0, 0}}, 3),
			expected:        true,
		},
		{
			name:            "remove from third with merge with second",
			before:          markDel(makeInt64BWAFromWhite([][]int64{{0}, {19, 41}, {17, 23, 37, 42}}, 6), bwaIdx{2, 2}),
			elementToDelete: 23,
			after:           makeInt64BWAFromWhite([][]int64{{0}, {0, 0}, {17, 19, 41, 42}}, 4),
			expected:        true,
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got, found := tt.before.Delete(tt.elementToDelete)
			assert.Equal(t, tt.expected, found)
			if found {
				assert.Equal(t, tt.elementToDelete, got)
			}
			validateBWArr(t, tt.before)
			bwaEqual(t, tt.after, tt.before)
		})
	}
}

func TestBWArr_DeleteFromEmpty(t *testing.T) {
	t.Parallel()
	bwa := New(int64Cmp, 0)

	elem, found := bwa.DeleteMin()
	assert.False(t, found)
	assert.Equal(t, int64(0), elem)

	elem, found = bwa.DeleteMax()
	assert.False(t, found)
	assert.Equal(t, int64(0), elem)
}

func TestBWArr_RandomDelete(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewSource(42))
	const elements = 63
	bwa := New(int64Cmp, 0)
	toDel := make([]int64, elements)
	for i := range elements {
		toDel[i] = int64(i)
	}
	r.Shuffle(len(toDel), func(i, j int) { toDel[i], toDel[j] = toDel[j], toDel[i] })

	for i := range toDel {
		bwa.Insert(toDel[i])
	}
	r.Shuffle(len(toDel), func(i, j int) { toDel[i], toDel[j] = toDel[j], toDel[i] })

	for i := range toDel {
		if elem, found := bwa.Delete(toDel[i]); !found || elem != toDel[i] {
			t.Logf("failed to delete %d on %d iteration", toDel[i], i)
			t.Fail()
		}
	}
}

func TestBWArr_Len(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		add  []int64
		del  []int64
		want int
	}{
		{
			name: "add one to empty",
			add:  []int64{23},
			del:  nil,
			want: 1,
		},
		{
			name: "add one, del one",
			add:  []int64{23},
			del:  []int64{23},
			want: 0,
		},
		{
			name: "add four, del one",
			add:  []int64{23, 42, 37, 17},
			del:  []int64{42},
			want: 3,
		},
		{
			name: "add four, del two",
			add:  []int64{23, 42, 37, 17},
			del:  []int64{42, 23},
			want: 2,
		},
		{
			name: "add four, del three",
			add:  []int64{23, 42, 37, 17},
			del:  []int64{42, 23, 17},
			want: 1,
		},
		{
			name: "add four, del all",
			add:  []int64{23, 42, 37, 17},
			del:  []int64{42, 23, 17, 37},
			want: 0,
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			bwa := New(int64Cmp, 0)
			for _, elem := range tt.add {
				bwa.Insert(elem)
			}
			for _, elem := range tt.del {
				bwa.Delete(elem)
			}
			assert.Equal(t, tt.want, bwa.Len())
		})
	}
}

func TestBWArr_Clear(t *testing.T) {
	t.Parallel()
	bwa := New(int64Cmp, 0)
	for i := range 15 {
		bwa.Insert(int64(i))
	}
	validateBWArr(t, bwa)

	bwa.Clear(true)
	validateBWArr(t, bwa)
	assert.Equal(t, 0, bwa.Len())
	assert.Equal(t, 0, bwa.total)
	assert.Empty(t, bwa.whiteSegments)

	for i := range 15 {
		bwa.Insert(int64(i))
	}
	validateBWArr(t, bwa)
}

func TestBWArr_Clone(t *testing.T) {
	t.Parallel()
	bwa := New(int64Cmp, 0)
	for i := range 15 {
		bwa.Insert(int64(i))
	}
	bwa.Delete(3)
	bwa.Delete(11)
	validateBWArr(t, bwa)

	newBwa := bwa.Clone()
	validateBWArr(t, newBwa)
	bwaEqual(t, bwa, newBwa)

	newBwa.Delete(5)
	newBwa.Delete(6)
	newBwa.Delete(7)
	validateBWArr(t, newBwa)

	for i := range 7 {
		newBwa.Insert(int64(i))
	}
	validateBWArr(t, newBwa)
}

func TestBWArr_CloneKeepsOptions(t *testing.T) {
	t.Parallel()
	const keep, elems = 1 << 6, 1 << 10
	for _, release := range []bool{false, true} {
		bwa := NewWithOptions(int64Cmp, 0, Options{ElementsKeepAllocated: keep, ReleaseUnusedSegments: release})
		for i := range int64(elems) {
			bwa.Insert(i)
		}

		clone := bwa.Clone()
		assert.Equal(t, bwa.maxSegmentRankToKeep, clone.maxSegmentRankToKeep)
		assert.Equal(t, release, clone.releaseUnusedSegments)

		// Shrinking the clone must retain segments exactly like the original does.
		for i := range int64(elems) {
			bwa.Delete(i)
			clone.Delete(i)
		}
		for rank := range bwa.whiteSegments {
			assert.Len(t, clone.whiteSegments[rank].elements, len(bwa.whiteSegments[rank].elements),
				"rank %d, release %t", rank, release)
		}
	}
}

// Runs the same random operations on two arrays, one of them with ReleaseUnusedSegments:
// the option must not change any result, and no unused segment above the kept ones may stay allocated
// (validateBWArr checks that).
func TestBWArr_ReleaseUnusedSegments_SameResults(t *testing.T) {
	t.Parallel()
	const keep, ops, maxLen, valRange = 4, 3000, 300, 1000
	r := rand.New(rand.NewSource(42))
	kept := NewWithOptions(int64Cmp, 0, Options{ElementsKeepAllocated: keep})
	released := NewWithOptions(int64Cmp, 0, Options{ElementsKeepAllocated: keep, ReleaseUnusedSegments: true})

	growing, shrinks := true, 0
	for op := range ops {
		// Grow up to maxLen, then shrink to almost empty, and again.
		if growing && kept.Len() >= maxLen {
			growing = false
		} else if !growing && kept.Len() <= 2 {
			growing = true
			shrinks++
		}

		val := int64(r.Intn(valRange))
		insertChance := 70
		if !growing {
			// No inserts while shrinking, and a value that is in the array: the closest one at or above val.
			// A random value misses too often, and the array would never get empty.
			insertChance = 0
			kept.AscendGreaterOrEqual(val, func(v int64) bool { val = v; return false })
		}

		switch choice := r.Intn(100); {
		case choice < insertChance:
			kept.Insert(val)
			released.Insert(val)
		case choice < 90:
			want, wantFound := kept.Delete(val)
			got, found := released.Delete(val)
			require.Equal(t, wantFound, found, "op %d: Delete(%d)", op, val)
			require.Equal(t, want, got, "op %d: Delete(%d)", op, val)
		case choice < 95:
			want, wantFound := kept.DeleteMin()
			got, found := released.DeleteMin()
			require.Equal(t, wantFound, found, "op %d: DeleteMin", op)
			require.Equal(t, want, got, "op %d: DeleteMin", op)
		default:
			want, wantFound := kept.DeleteMax()
			got, found := released.DeleteMax()
			require.Equal(t, wantFound, found, "op %d: DeleteMax", op)
			require.Equal(t, want, got, "op %d: DeleteMax", op)
		}
		require.Equal(t, kept.Len(), released.Len(), "op %d: Len", op)
		require.Equal(t, kept.Has(val), released.Has(val), "op %d: Has(%d)", op, val)
		validateBWArr(t, released)

		if op%100 == 0 {
			var want, got []int64
			kept.Ascend(func(v int64) bool { want = append(want, v); return true })
			released.Ascend(func(v int64) bool { got = append(got, v); return true })
			require.Equal(t, want, got, "op %d: Ascend", op)
		}
	}
	// The schedule must really go through full cycles: segments are released and allocated again in each.
	require.GreaterOrEqual(t, shrinks, 2, "the array must shrink to almost empty more than once")
}

//nolint:exhaustruct
func TestBWArr_ReleaseUnusedSegments_Delete(t *testing.T) {
	t.Parallel()
	t.Run("demoted segment is released even if it is not the top one", func(t *testing.T) {
		t.Parallel()
		bwa := makeInt64BWAFromWhite([][]int64{{0}, {23, 42}, {50, 60, 70, 80}}, 6)
		bwa.releaseUnusedSegments = true
		_, found := bwa.Delete(23)
		require.True(t, found)
		validateBWArr(t, bwa)
		assert.Equal(t, []int64{42}, bwa.whiteSegments[0].elements)
		assert.Empty(t, bwa.whiteSegments[1].elements)
		assert.Nil(t, bwa.whiteSegments[1].deleted)
	})
	t.Run("segment merged into the higher one is released", func(t *testing.T) {
		t.Parallel()
		bwa := markDel(makeInt64BWAFromWhite([][]int64{{0}, {19, 41}, {17, 23, 37, 42}}, 6), bwaIdx{2, 2})
		bwa.releaseUnusedSegments = true
		_, found := bwa.Delete(23)
		require.True(t, found)
		validateBWArr(t, bwa)
		assert.Equal(t, []int64{17, 19, 41, 42}, bwa.whiteSegments[2].elements)
		assert.Empty(t, bwa.whiteSegments[1].elements)
		assert.Nil(t, bwa.whiteSegments[1].deleted)
	})
	t.Run("without the option both segments stay allocated", func(t *testing.T) {
		t.Parallel()
		bwa := makeInt64BWAFromWhite([][]int64{{0}, {23, 42}, {50, 60, 70, 80}}, 6)
		bwa.Delete(23)
		assert.Len(t, bwa.whiteSegments[1].elements, 2)

		bwa = markDel(makeInt64BWAFromWhite([][]int64{{0}, {19, 41}, {17, 23, 37, 42}}, 6), bwaIdx{2, 2})
		bwa.Delete(23)
		assert.Len(t, bwa.whiteSegments[1].elements, 2)
	})
}

func TestBWArr_Ascend(t *testing.T) {
	t.Parallel()
	type testCase struct {
		name    string
		initSeq []int64
	}
	tests := []testCase{
		{name: "empty", initSeq: []int64{}},
		{name: "one", initSeq: []int64{1}},
		{name: "two", initSeq: []int64{11, 7}},
		{name: "three", initSeq: []int64{11, 7, 13}},
		{name: "four", initSeq: []int64{11, 7, 17, 13}},
		{name: "five", initSeq: []int64{11, 17, 13, 19, 7}},
		{name: "six", initSeq: []int64{11, 17, 13, 19, 7, 4}},
		{name: "seven", initSeq: []int64{23, 7, 17, 13, 19, 7, 4}},
		{name: "eight", initSeq: []int64{23, 7, 42, 13, 19, 7, 4, 5}},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			bwa := New(int64Cmp, len(tt.initSeq))
			for _, e := range tt.initSeq {
				bwa.Insert(e)
			}
			expected := make([]int64, len(tt.initSeq))
			copy(expected, tt.initSeq)
			slices.Sort(expected)

			got := make([]int64, 0, len(tt.initSeq))
			iter := func(e int64) bool {
				got = append(got, e)
				return true
			}
			bwa.Ascend(iter)
			assert.Equal(t, expected, got)
		})
	}
}

func TestBWArr_AscendRandom(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewSource(2342))
	const elements = 1023
	bwa := New(int64Cmp, elements)
	for range elements {
		bwa.Insert(int64(r.Intn(100)))
	}

	prev := int64(0)
	iter := func(e int64) bool {
		assert.GreaterOrEqual(t, e, prev)
		prev = e
		return true
	}
	bwa.Ascend(iter)
}

func TestBWArr_AscendWithDeleted(t *testing.T) {
	t.Parallel()
	const elemsNum, toDel = 1023, 241
	elems := make([]int64, elemsNum)
	for i := range elems {
		elems[i] = int64(i)
	}
	rand.Shuffle(len(elems), func(i, j int) { elems[i], elems[j] = elems[j], elems[i] })

	bwa := New(int64Cmp, elemsNum)
	for _, v := range elems {
		bwa.Insert(v)
	}
	rand.Shuffle(len(elems), func(i, j int) { elems[i], elems[j] = elems[j], elems[i] })
	for i := range toDel {
		bwa.Delete(elems[i])
	}

	iter := func(e int64) bool {
		assert.GreaterOrEqual(t, slices.Index(elems[toDel:], e), 0)
		return true
	}
	bwa.Ascend(iter)
}

func TestBWArr_AscendStability(t *testing.T) {
	t.Parallel()
	const elemsNum = 1023

	bwa := New(stabValCmp, elemsNum)
	for i := range elemsNum {
		bwa.Insert(stabVal{val: rand.Intn(7), seq: i + 1})
	}

	seqs := make(map[int]int, elemsNum)
	iter := func(e stabVal) bool {
		ps := seqs[e.val]
		assert.Greater(t, e.seq, ps)
		return true
	}
	bwa.Ascend(iter)
}

func TestBWArr_AscendGreaterOrEqual(t *testing.T) {
	t.Parallel()
	const elemsNum = 1023
	bwa := New(int64Cmp, elemsNum)
	for i := range elemsNum {
		bwa.Insert(int64(i))
	}

	for i := range elemsNum {
		if i%2 != 0 {
			bwa.Delete(int64(i))
		}
	}

	const pivot = 780
	expected := int64(pivot)
	iter := func(e int64) bool {
		assert.Equal(t, expected, e)
		expected += 2
		return true
	}
	bwa.AscendGreaterOrEqual(pivot, iter)
	assert.Equal(t, expected, int64(elemsNum+1))
}

func TestBWArr_AscendLessThan(t *testing.T) {
	t.Parallel()
	const elemsNum = 1023
	const pivot = 780
	bwa := New(int64Cmp, elemsNum)
	for i := range elemsNum {
		bwa.Insert(int64(i))
	}

	for i := range elemsNum {
		if i%2 != 0 {
			bwa.Delete(int64(i))
		}
	}

	expected := int64(0)
	iter := func(e int64) bool {
		assert.Equal(t, expected, e)
		expected += 2
		return true
	}
	bwa.AscendLessThan(pivot, iter)
	assert.Equal(t, expected, int64(pivot))
}

func TestBWArr_AscendRange(t *testing.T) {
	t.Parallel()
	const elemsNum = 1023
	bwa := New(int64Cmp, elemsNum)
	for i := range elemsNum {
		bwa.Insert(int64(i))
	}
	for i := range elemsNum {
		if i%2 == 0 {
			bwa.Delete(int64(i))
		}
	}

	const from, to = int64(233), int64(781)
	expected := from
	iter := func(e int64) bool {
		require.Equal(t, expected, e)
		expected += 2
		return true
	}
	bwa.AscendRange(from, to, iter)
	assert.Equal(t, expected, to)
}

func TestBWArr_AscendRangeOutOfBounds(t *testing.T) {
	t.Parallel()
	const elemsNum = 15
	bwa := New(int64Cmp, elemsNum)
	for i := range elemsNum {
		bwa.Insert(int64(i))
	}

	const from, to = int64(17), int64(23)
	iter := func(_ int64) bool {
		t.Fail()
		return true
	}
	bwa.AscendRange(from, to, iter)
}

// The range falls in a gap between a segment's elements: no element of the segment is in [from, to).
func TestBWArr_AscendRangeInSegmentGap(t *testing.T) {
	t.Parallel()
	bwa := New(int64Cmp, 0)
	bwa.Insert(3)
	bwa.Insert(7) // rank1={3,7} straddles [4, 6)
	bwa.Insert(1) // rank0={1}

	var got []int64
	iter := func(v int64) bool { got = append(got, v); return true }
	bwa.AscendRange(4, 6, iter)
	assert.Empty(t, got, "no elements fall in [4, 6)")

	// Boundary: a single element of the straddling segment in range must still be emitted.
	bwa.AscendRange(5, 8, iter)
	assert.Equal(t, []int64{7}, got)
}

func TestBWArr_Descend(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		initSeq []int64
	}{
		{name: "empty", initSeq: []int64{}},
		{name: "one", initSeq: []int64{1}},
		{name: "two", initSeq: []int64{11, 7}},
		{name: "three", initSeq: []int64{11, 7, 13}},
		{name: "four", initSeq: []int64{11, 7, 13, 5}},
		{name: "five", initSeq: []int64{11, 7, 13, 5, 9}},
		{name: "six", initSeq: []int64{11, 7, 13, 5, 9, 3}},
		{name: "seven", initSeq: []int64{24, 42, 23, 27, 23, 7, 61}},
		{name: "eight", initSeq: []int64{24, 42, 23, 27, 23, 7, 61, 15}},
		{name: "nine", initSeq: []int64{24, 42, 23, 27, 23, 7, 61, 15, 19}},
		{name: "ten", initSeq: []int64{24, 42, 23, 27, 23, 7, 61, 15, 19, 31}},
		{name: "eleven", initSeq: []int64{24, 42, 23, 27, 23, 7, 61, 15, 19, 31, 29}},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			bwa := New(int64Cmp, len(tt.initSeq))
			for _, e := range tt.initSeq {
				bwa.Insert(e)
			}
			expected := make([]int64, len(tt.initSeq))
			copy(expected, tt.initSeq)
			sort.Slice(expected, func(i, j int) bool { return expected[i] > expected[j] })

			got := make([]int64, 0, len(tt.initSeq))
			iter := func(e int64) bool {
				got = append(got, e)
				return true
			}
			bwa.Descend(iter)
			assert.Equal(t, expected, got)
		})
	}
}

func TestBWArr_DescendRandom(t *testing.T) {
	t.Parallel()
	r := rand.New(rand.NewSource(2342))
	const elements = 1023
	bwa := New(int64Cmp, elements)
	for range elements {
		bwa.Insert(int64(r.Intn(100)))
	}

	prev := int64(100)
	iter := func(e int64) bool {
		assert.LessOrEqual(t, e, prev)
		prev = e
		return true
	}
	bwa.Descend(iter)
}

func TestBWArr_DescendWithDeleted(t *testing.T) {
	t.Parallel()
	const elemsNum, toDel = 1023, 241
	elems := make([]int64, elemsNum)
	for i := range elems {
		elems[i] = int64(i)
	}
	rand.Shuffle(len(elems), func(i, j int) { elems[i], elems[j] = elems[j], elems[i] })

	bwa := New(int64Cmp, elemsNum)
	for _, v := range elems {
		bwa.Insert(v)
	}
	rand.Shuffle(len(elems), func(i, j int) { elems[i], elems[j] = elems[j], elems[i] })
	for i := range toDel {
		bwa.Delete(elems[i])
	}

	iter := func(e int64) bool {
		assert.GreaterOrEqual(t, slices.Index(elems[toDel:], e), 0)
		return true
	}
	bwa.Descend(iter)
}

func TestBWArr_DescendStability(t *testing.T) {
	t.Parallel()
	const elemsNum = 1023

	bwa := New(stabValCmp, elemsNum)
	for i := range elemsNum {
		bwa.Insert(stabVal{val: rand.Intn(7), seq: i + 1})
	}

	seqs := make(map[int]int, elemsNum)
	iter := func(e stabVal) bool {
		ps := seqs[e.val]
		assert.Greater(t, e.seq, ps)
		return true
	}
	bwa.Descend(iter)
}

func TestBWArr_DescendGreaterOrEqual(t *testing.T) {
	t.Parallel()
	const elemsNum = 1023
	bwa := New(int64Cmp, elemsNum)
	for i := 8; i < elemsNum; i++ {
		bwa.Insert(int64(i))
	}

	const pivot = 622
	expected := int64(elemsNum - 1)
	iter := func(e int64) bool {
		assert.Equal(t, expected, e)
		expected--
		return true
	}
	bwa.DescendGreaterOrEqual(pivot, iter)
	assert.Equal(t, expected, int64(pivot-1))
}

func TestBWArr_DescendLessThan(t *testing.T) {
	t.Parallel()
	const elemsNum = 1023
	bwa := New(int64Cmp, elemsNum)
	for i := range elemsNum - 8 {
		bwa.Insert(int64(i))
	}

	const pivot = 822
	expected := int64(pivot - 1)
	iter := func(e int64) bool {
		assert.Equal(t, expected, e)
		expected--
		return true
	}
	bwa.DescendLessThan(pivot, iter)
	assert.Equal(t, expected, int64(-1))
}

func TestBWArr_DescendRange(t *testing.T) {
	t.Parallel()
	const elemsNum = 1023
	bwa := New(int64Cmp, elemsNum)
	for i := range elemsNum {
		bwa.Insert(int64(i))
	}
	for i := range elemsNum {
		if i%2 == 0 {
			bwa.Delete(int64(i))
		}
	}

	const from, to = int64(23), int64(977)
	expected := to - 2
	iter := func(e int64) bool {
		require.Equal(t, expected, e)
		expected -= 2
		return true
	}
	bwa.DescendRange(from, to, iter)
	assert.Equal(t, expected, from-2)
}

func TestBWArr_DescendRangeOutOfBounds(t *testing.T) {
	t.Parallel()
	const elemsNum = 15
	bwa := New(int64Cmp, elemsNum)
	for i := range elemsNum {
		bwa.Insert(int64(i))
	}

	const from, to = int64(17), int64(23)
	iter := func(_ int64) bool {
		t.Fail()
		return true
	}
	bwa.DescendRange(from, to, iter)
}

// The range falls in a gap between a segment's elements: no element of the segment is in [from, to).
func TestBWArr_DescendRangeInSegmentGap(t *testing.T) {
	t.Parallel()
	bwa := New(int64Cmp, 0)
	bwa.Insert(3)
	bwa.Insert(7) // rank1={3,7} straddles [4, 6)
	bwa.Insert(1) // rank0={1}

	var got []int64
	iter := func(v int64) bool { got = append(got, v); return true }
	bwa.DescendRange(4, 6, iter)
	assert.Empty(t, got, "no elements fall in [4, 6)")

	// Boundary: a single element of the straddling segment in range must still be emitted.
	bwa.DescendRange(5, 8, iter)
	assert.Equal(t, []int64{7}, got)
}

func TestBWArr_AscIteratorsShouldStop(t *testing.T) {
	t.Parallel()
	const elemsNum = 15
	bwa := New(int64Cmp, elemsNum)
	for i := range elemsNum {
		bwa.Insert(int64(i))
	}
	iter := func(e int64) bool {
		require.Equal(t, int64(0), e)
		return false
	}
	bwa.Ascend(iter)
	bwa.AscendGreaterOrEqual(0, iter)
	bwa.AscendLessThan(7, iter)
	bwa.AscendRange(0, 7, iter)
}

func TestBWArr_DescIteratorsShouldStop(t *testing.T) {
	t.Parallel()
	const elemsNum = 15
	bwa := New(int64Cmp, elemsNum)
	for i := range elemsNum {
		bwa.Insert(int64(i))
	}
	iter := func(e int64) bool {
		require.Equal(t, int64(elemsNum-1), e)
		return false
	}
	bwa.Descend(iter)
	bwa.DescendGreaterOrEqual(5, iter)
	bwa.DescendLessThan(elemsNum, iter)
	bwa.DescendRange(7, elemsNum, iter)
}

func TestBWArr_Compact(t *testing.T) {
	t.Parallel()

	bwa := New(int64Cmp, 0)
	bwa.Compact()
	validateBWArr(t, bwa)

	const elemsNum = 16
	toInsert := make([]int64, elemsNum)
	for i := range elemsNum {
		toInsert[i] = int64(i)
	}
	rand.Shuffle(len(toInsert), func(i, j int) { toInsert[i], toInsert[j] = toInsert[j], toInsert[i] })
	for i := range elemsNum {
		bwa.Insert(toInsert[i])
		validateBWArr(t, bwa)
	}
}

func TestBWArr_UnorderedWalk(t *testing.T) {
	t.Parallel()

	t.Run("empty array", func(t *testing.T) {
		t.Parallel()
		bwa := New(int64Cmp, 0)
		called := false
		bwa.UnorderedWalk(func(_ int64) bool {
			called = true
			return true
		})
		assert.False(t, called, "iterator should not be called on empty array")
	})

	t.Run("single element", func(t *testing.T) {
		t.Parallel()
		bwa := New(int64Cmp, 1)
		bwa.Insert(42)

		var elements []int64
		bwa.UnorderedWalk(func(item int64) bool {
			elements = append(elements, item)
			return true
		})
		assert.Equal(t, []int64{42}, elements)
	})

	t.Run("multiple elements across segments", func(t *testing.T) {
		t.Parallel()
		// Insert enough elements to span multiple segments
		bwa := New(int64Cmp, 15)
		expected := []int64{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15}
		for _, v := range expected {
			bwa.Insert(v)
		}

		collected := make([]int64, 0, 15)
		bwa.UnorderedWalk(func(item int64) bool {
			collected = append(collected, item)
			return true
		})

		// UnorderedWalk doesn't guarantee order, so sort before comparing
		slices.Sort(collected)
		assert.Equal(t, expected, collected)
	})

	t.Run("early termination", func(t *testing.T) {
		t.Parallel()
		bwa := New(int64Cmp, 10)
		for i := int64(1); i <= 10; i++ {
			bwa.Insert(i)
		}

		count := 0
		maxCount := 3
		bwa.UnorderedWalk(func(_ int64) bool {
			count++
			return count < maxCount
		})
		assert.Equal(t, maxCount, count, "iterator should stop after returning false")
	})

	t.Run("with deleted elements", func(t *testing.T) {
		t.Parallel()
		bwa := New(int64Cmp, 10)
		for i := int64(1); i <= 10; i++ {
			bwa.Insert(i)
		}

		// Delete some elements
		bwa.Delete(3)
		bwa.Delete(7)
		bwa.Delete(10)

		collected := make([]int64, 0, 7)
		bwa.UnorderedWalk(func(item int64) bool {
			collected = append(collected, item)
			return true
		})

		// Should not include deleted elements
		slices.Sort(collected)
		assert.Equal(t, []int64{1, 2, 4, 5, 6, 8, 9}, collected)
	})

	t.Run("large dataset", func(t *testing.T) {
		t.Parallel()
		const elemsNum = 1023
		bwa := New(int64Cmp, elemsNum)

		// Insert random elements
		r := rand.New(rand.NewSource(42))
		inserted := make([]int64, 0, elemsNum)
		for range elemsNum {
			val := int64(r.Intn(10000))
			bwa.Insert(val)
			inserted = append(inserted, val)
		}

		// Collect all elements via UnorderedWalk
		collected := make([]int64, 0, elemsNum)
		bwa.UnorderedWalk(func(item int64) bool {
			collected = append(collected, item)
			return true
		})

		assert.Len(t, collected, elemsNum, "should visit all inserted elements")

		// Sort both slices for comparison
		slices.Sort(inserted)
		slices.Sort(collected)
		assert.Equal(t, inserted, collected, "should collect same elements as inserted")
	})

	t.Run("iterator returning false immediately", func(t *testing.T) {
		t.Parallel()
		bwa := New(int64Cmp, 5)
		for i := int64(1); i <= 5; i++ {
			bwa.Insert(i)
		}

		count := 0
		bwa.UnorderedWalk(func(_ int64) bool {
			count++
			return false // Always return false
		})
		assert.Equal(t, 1, count, "should call iterator exactly once")
	})
}

func TestBWArr_DeleteAutoCompact(t *testing.T) {
	t.Parallel()
	testArray := makeInt64BWAFromWhite([][]int64{{17}, {23, 42}}, 3)
	assert.Equal(t, 1, testArray.maxRank())
	testArray.Delete(23)
	assert.Equal(t, 1, testArray.maxRank())
	testArray.Delete(42)
	assert.Equal(t, 0, testArray.maxRank())
	assert.Len(t, testArray.whiteSegments[0].elements, 1)
	// Segment with rank 1 is deleted
	assert.Empty(t, testArray.whiteSegments[1].elements)
	assert.Nil(t, testArray.whiteSegments[1].deleted)
}

func TestBWArr_DeleteAutoCompactNoEffect(t *testing.T) {
	t.Parallel()
	testArray := makeInt64BWAFromWhite([][]int64{{17}, {23, 42}}, 3)
	testArray.maxSegmentRankToKeep = 1
	assert.Equal(t, 1, testArray.maxRank())
	testArray.Delete(23)
	assert.Equal(t, 1, testArray.maxRank())
	testArray.Delete(42)
	assert.Equal(t, 0, testArray.maxRank())
	assert.Len(t, testArray.whiteSegments[0].elements, 1)
	// Segment with rank 1 is preserved
	assert.Len(t, testArray.whiteSegments[1].elements, 2)
	assert.NotNil(t, testArray.whiteSegments[1].deleted)
}

func int64Cmp(a, b int64) int {
	return int(a - b)
}

type testStruct struct {
	I   int
	S   string
	Arr []int
	Lbl string // Non-comparable label to distinguish elements
}

func testStructCmp(a, b testStruct) int {
	iCmp := a.I - b.I
	if iCmp != 0 {
		return iCmp
	}

	sCmp := strings.Compare(a.S, b.S)
	if sCmp != 0 {
		return sCmp
	}

	lArrCmp := len(a.Arr) - len(b.Arr)
	if lArrCmp != 0 {
		return lArrCmp
	}
	for i := range a.Arr {
		arrCmp := a.Arr[i] - b.Arr[i]
		if arrCmp != 0 {
			return arrCmp
		}
	}
	return 0
}

type stabVal struct { // For checking stability
	val int
	seq int
}

func stabValCmp(a, b stabVal) int {
	return a.val - b.val
}

func testNewBWArr[T any](t *testing.T, cmp CmpFunc[T]) {
	tests := []struct {
		name              string
		capacity          int
		wantWhiteSegments int
	}{
		{
			name:              "zero capacity",
			capacity:          0,
			wantWhiteSegments: 0,
		},
		{
			name:              "capacity = 7",
			capacity:          7,
			wantWhiteSegments: 3,
		},
		{
			name:              "capacity = 8",
			capacity:          8,
			wantWhiteSegments: 4,
		},
	}
	for _, tt := range tests { //nolint:paralleltest
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			bwa := New(cmp, tt.capacity)
			require.Len(t, bwa.whiteSegments, tt.wantWhiteSegments)
			validateBWArr[T](t, bwa)
		})
	}
}

func validateBWArr[T any](t *testing.T, bwa *BWArr[T]) {
	deleted := 0
	for i := range bwa.whiteSegments {
		if bwa.active(i) {
			deleted += bwa.whiteSegments[i].deletedNum
		}
	}
	require.Equal(t, deleted, bwa.deletedTotal, "deletedTotal must equal the sum of active segments' deletedNum")

	if bwa.releaseUnusedSegments {
		for rank := bwa.maxSegmentRankToKeep + 1; rank < len(bwa.whiteSegments); rank++ {
			if !bwa.active(rank) {
				require.Empty(t, bwa.whiteSegments[rank].elements, "unused segment %d must be released", rank)
			}
		}
	}

	if len(bwa.whiteSegments) == 0 || bwa.total == 0 {
		return
	}

	for i := range bwa.whiteSegments {
		if bwa.total&(1<<i) == 0 {
			continue
		}
		require.Len(t, bwa.whiteSegments[i].elements, 1<<i)
		// Occupancy invariant: an active segment is always more than half live
		// (consolidation fires at 50%), so it always has live elements to iterate.
		require.LessOrEqual(t, bwa.whiteSegments[i].deletedNum, (1<<i-1)/2,
			"active segment %d violates the occupancy invariant", i)
		validateSegment(t, bwa.whiteSegments[i], bwa.cmp)
	}
}

//nolint:exhaustruct
func makeInt64BWAFromWhite(segs [][]int64, total int) *BWArr[int64] {
	bwa := BWArr[int64]{
		whiteSegments: make([]segment[int64], len(segs)),
		cmp:           int64Cmp,
		total:         total,
	}
	for i, seg := range segs {
		l := len(seg)
		bwa.whiteSegments[i] = segment[int64]{elements: seg, deleted: newLayeredBitSet(l)}
	}
	return &bwa
}

func bwaEqual[T any](t *testing.T, expected, actual *BWArr[T]) {
	require.GreaterOrEqual(t, len(expected.whiteSegments), len(actual.whiteSegments))
	require.Equal(t, expected.total, actual.total)
	require.Equal(t, expected.deletedTotal, actual.deletedTotal)
	for seg := range expected.whiteSegments {
		if expected.total&(1<<seg) == 0 {
			continue
		}
		segmentsEqual(t, expected.whiteSegments[seg], actual.whiteSegments[seg])
	}
}

type bwaIdx struct {
	segNum int
	idx    int
}

func markDel[T any](bwa *BWArr[T], toDel ...bwaIdx) *BWArr[T] {
	for i := range toDel {
		bwa.whiteSegments[toDel[i].segNum].deleted.Set(toDel[i].idx)
		bwa.whiteSegments[toDel[i].segNum].deletedNum++
		if bwa.active(toDel[i].segNum) {
			bwa.deletedTotal++
		}
	}
	return bwa
}

func TestNewWithOptions_KeepSegments(t *testing.T) {
	t.Parallel()
	type testCase struct {
		name                  string
		ElementsKeepAllocated uint64
		wantKeepSegmentRank   int
	}
	tests := []testCase{
		{
			name:                  "0 means the default: 1024 elements",
			ElementsKeepAllocated: 0,
			wantKeepSegmentRank:   10,
		},
		{
			name:                  "keep 1 element",
			ElementsKeepAllocated: 1,
			wantKeepSegmentRank:   0,
		},
		{
			name:                  "keep 7 elements",
			ElementsKeepAllocated: 7,
			wantKeepSegmentRank:   2,
		},
		{
			name:                  "keep 8 elements",
			ElementsKeepAllocated: 8,
			wantKeepSegmentRank:   3,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			bwa := NewWithOptions(int64Cmp, 0, Options{ElementsKeepAllocated: tt.ElementsKeepAllocated})
			require.Equal(t, tt.wantKeepSegmentRank, bwa.maxSegmentRankToKeep)
		})
	}
}
