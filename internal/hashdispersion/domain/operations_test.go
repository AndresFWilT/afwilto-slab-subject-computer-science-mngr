package domain_test

import (
	"errors"
	"testing"

	"github.com/afwilto/computer-science-mngr/internal/hashdispersion/domain"
)

// ── IsPrime ───────────────────────────────────────────────────────────────────

func TestIsPrime(t *testing.T) {
	cases := []struct{ n int; want bool }{
		{0, false}, {1, false}, {2, true}, {3, true},
		{4, false}, {7, true}, {9, false}, {11, true}, {25, false},
	}
	for _, c := range cases {
		if got := domain.IsPrime(c.n); got != c.want {
			t.Errorf("IsPrime(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}

// ── Disperse ──────────────────────────────────────────────────────────────────

func TestDisperse_FourKeys(t *testing.T) {
	entries := []domain.Entry{
		{Key: 45, Value: "ab"}, {Key: 17, Value: "cd"},
		{Key: 99, Value: "ef"}, {Key: 12, Value: "gh"},
	}
	table, err := domain.Disperse(7, entries)
	if err != nil {
		t.Fatal(err)
	}
	if table.Modulus != 7 {
		t.Errorf("modulus: got %d, want 7", table.Modulus)
	}
	if table.Capacity != 8 { // 4 + 4 overflow
		t.Errorf("capacity: got %d, want 8", table.Capacity)
	}
	if len(table.DataArray) != 8 {
		t.Errorf("dataArray length: got %d, want 8", len(table.DataArray))
	}
	if table.NextAvailable != 5 {
		t.Errorf("nextAvailable: got %d, want 5", table.NextAvailable)
	}

	// Verify bucket assignments
	bucketMap := make(map[int]domain.BucketHead)
	for _, bh := range table.BucketHeads {
		bucketMap[bh.Module] = bh
	}
	if bh, ok := bucketMap[3]; !ok {
		t.Error("bucket 3 should exist (45%7=3, 17%7=3)")
	} else if len(bh.Chain) != 2 {
		t.Errorf("bucket 3 chain length: got %d, want 2", len(bh.Chain))
	}
	if _, ok := bucketMap[1]; !ok {
		t.Error("bucket 1 should exist (99%7=1)")
	}
	if _, ok := bucketMap[5]; !ok {
		t.Error("bucket 5 should exist (12%7=5)")
	}
}

func TestDisperse_CollisionChain(t *testing.T) {
	// All three keys hash to bucket 3
	entries := []domain.Entry{
		{Key: 3, Value: "a"}, {Key: 10, Value: "b"}, {Key: 17, Value: "c"},
	}
	table, err := domain.Disperse(7, entries)
	if err != nil {
		t.Fatal(err)
	}
	if len(table.BucketHeads) != 1 {
		t.Errorf("expected 1 bucket head, got %d", len(table.BucketHeads))
	}
	bh := table.BucketHeads[0]
	if bh.Module != 3 {
		t.Errorf("expected bucket 3, got %d", bh.Module)
	}
	if len(bh.Chain) != 3 {
		t.Errorf("chain length: got %d, want 3", len(bh.Chain))
	}
	// chain order must be insertion order: [3, 10, 17]
	want := []int{3, 10, 17}
	for i, k := range want {
		if bh.Chain[i] != k {
			t.Errorf("chain[%d]: got %d, want %d", i, bh.Chain[i], k)
		}
	}
	// Cursor chain: pos1 → pos2 → pos3 → 0
	if table.DataArray[0].NextCursor != 2 {
		t.Errorf("pos1.next: got %d, want 2", table.DataArray[0].NextCursor)
	}
	if table.DataArray[1].NextCursor != 3 {
		t.Errorf("pos2.next: got %d, want 3", table.DataArray[1].NextCursor)
	}
	if table.DataArray[2].NextCursor != 0 {
		t.Errorf("pos3.next: got %d, want 0", table.DataArray[2].NextCursor)
	}
}

func TestDisperse_NonPrime(t *testing.T) {
	_, err := domain.Disperse(4, []domain.Entry{{Key: 1, Value: "a"}})
	if !errors.Is(err, domain.ErrNotPrime) {
		t.Errorf("expected ErrNotPrime, got %v", err)
	}
}

func TestDisperse_DuplicateKey(t *testing.T) {
	_, err := domain.Disperse(7, []domain.Entry{
		{Key: 5, Value: "a"}, {Key: 5, Value: "b"},
	})
	if !errors.Is(err, domain.ErrDuplicateKey) {
		t.Errorf("expected ErrDuplicateKey, got %v", err)
	}
}

// ── Remove ────────────────────────────────────────────────────────────────────

func baseTable(t *testing.T) domain.DispersionTable {
	t.Helper()
	table, err := domain.Disperse(7, []domain.Entry{
		{Key: 3, Value: "a"}, {Key: 10, Value: "b"}, {Key: 17, Value: "c"},
	})
	if err != nil {
		t.Fatal(err)
	}
	return table
}

func TestRemove_HeadOfChain(t *testing.T) {
	table := baseTable(t)
	updated, err := domain.Remove(table, 3) // key 3 is at pos 1, chain head
	if err != nil {
		t.Fatal(err)
	}
	bh := updated.BucketHeads[0]
	if bh.HeadPosition == 1 {
		t.Error("bucket head should no longer be pos 1 after removing key 3")
	}
	if bh.HeadPosition != 2 {
		t.Errorf("bucket head should be pos 2 (key 10), got %d", bh.HeadPosition)
	}
	if len(bh.Chain) != 2 {
		t.Errorf("chain length after head removal: got %d, want 2", len(bh.Chain))
	}
}

func TestRemove_TailOfChain(t *testing.T) {
	table := baseTable(t)
	updated, err := domain.Remove(table, 17) // key 17 is at pos 3, tail
	if err != nil {
		t.Fatal(err)
	}
	bh := updated.BucketHeads[0]
	if len(bh.Chain) != 2 {
		t.Errorf("chain length after tail removal: got %d, want 2", len(bh.Chain))
	}
	// pos 2 (key 10) should now point to 0 (end of chain)
	if updated.DataArray[1].NextCursor != 0 {
		t.Errorf("pos2.next after tail removal: got %d, want 0", updated.DataArray[1].NextCursor)
	}
}

func TestRemove_MidChain(t *testing.T) {
	table := baseTable(t)
	updated, err := domain.Remove(table, 10) // key 10 is at pos 2, middle
	if err != nil {
		t.Fatal(err)
	}
	bh := updated.BucketHeads[0]
	if len(bh.Chain) != 2 {
		t.Errorf("chain after mid removal: got %d, want 2", len(bh.Chain))
	}
	// pos 1 (key 3) should now skip pos 2 and point to pos 3 (key 17)
	if updated.DataArray[0].NextCursor != 3 {
		t.Errorf("pos1.next after mid removal: got %d, want 3", updated.DataArray[0].NextCursor)
	}
}

func TestRemove_KeyNotFound(t *testing.T) {
	table := baseTable(t)
	_, err := domain.Remove(table, 999)
	if !errors.Is(err, domain.ErrKeyNotFound) {
		t.Errorf("expected ErrKeyNotFound, got %v", err)
	}
}

func TestRemove_UpdatesNextAvailable(t *testing.T) {
	table := baseTable(t)
	updated, _ := domain.Remove(table, 3)
	if updated.NextAvailable != 1 {
		t.Errorf("nextAvailable after removing pos1: got %d, want 1", updated.NextAvailable)
	}
}

// ── Search ────────────────────────────────────────────────────────────────────

func TestSearch_Found(t *testing.T) {
	table := baseTable(t)
	result := domain.Search(table, 17) // in chain: 3 → 10 → 17
	if !result.Found {
		t.Error("expected key 17 to be found")
	}
	if result.BucketModule != 3 {
		t.Errorf("bucket module: got %d, want 3", result.BucketModule)
	}
	if len(result.TraversalPath) != 3 {
		t.Errorf("traversal path length: got %d, want 3 (visits 3 slots)", len(result.TraversalPath))
	}
	if result.SlotPosition != 3 {
		t.Errorf("slot position: got %d, want 3", result.SlotPosition)
	}
}

func TestSearch_NotFound(t *testing.T) {
	table := baseTable(t)
	result := domain.Search(table, 99)
	if result.Found {
		t.Error("key 99 should not be found in this table")
	}
}

func TestSearch_EmptyBucket(t *testing.T) {
	table := baseTable(t)
	result := domain.Search(table, 100) // 100%7=2, bucket 2 is empty
	if result.Found {
		t.Error("should not find key in empty bucket")
	}
	if len(result.TraversalPath) != 0 {
		t.Errorf("traversal path for empty bucket should be empty, got %v", result.TraversalPath)
	}
}
