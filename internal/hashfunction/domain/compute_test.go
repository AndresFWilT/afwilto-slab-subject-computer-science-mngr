package domain_test

import (
	"errors"
	"testing"

	"github.com/afwilto/computer-science-mngr/internal/hashfunction/domain"
)

// ── IsPrime ───────────────────────────────────────────────────────────────────

func TestIsPrime(t *testing.T) {
	cases := []struct{ n int; want bool }{
		{0, false}, {1, false}, {2, true}, {3, true},
		{4, false}, {7, true}, {9, false}, {11, true},
	}
	for _, c := range cases {
		if got := domain.IsPrime(c.n); got != c.want {
			t.Errorf("IsPrime(%d) = %v, want %v", c.n, got, c.want)
		}
	}
}

// ── Division ──────────────────────────────────────────────────────────────────

func TestDivision_Basic(t *testing.T) {
	res, err := domain.Division(145, 7)
	if err != nil {
		t.Fatal(err)
	}
	if res.HashIndex != 5 {
		t.Errorf("145 %% 7: got %d, want 5", res.HashIndex)
	}
}

func TestDivision_ZeroKey(t *testing.T) {
	res, err := domain.Division(0, 7)
	if err != nil {
		t.Fatal(err)
	}
	if res.HashIndex != 0 {
		t.Errorf("0 %% 7: got %d, want 0", res.HashIndex)
	}
}

func TestDivision_NonPrime(t *testing.T) {
	_, err := domain.Division(10, 4)
	if !errors.Is(err, domain.ErrNotPrime) {
		t.Errorf("expected ErrNotPrime, got %v", err)
	}
}

func TestDivision_NegativeKey(t *testing.T) {
	_, err := domain.Division(-1, 7)
	if !errors.Is(err, domain.ErrNegativeKey) {
		t.Errorf("expected ErrNegativeKey, got %v", err)
	}
}

// ── MidSquare ─────────────────────────────────────────────────────────────────

func TestMidSquare_Basic(t *testing.T) {
	// 13² = 169 = "10101001" (8 bits), mid=4, start=2, end=6 → "1010" = 10
	res, err := domain.MidSquare(13, 4)
	if err != nil {
		t.Fatal(err)
	}
	if res.Squared != 169 {
		t.Errorf("squared: got %d, want 169", res.Squared)
	}
	if res.ExtractedBits != "1010" {
		t.Errorf("extractedBits: got %q, want %q", res.ExtractedBits, "1010")
	}
	if res.HashIndex != 10 {
		t.Errorf("hashIndex: got %d, want 10", res.HashIndex)
	}
}

func TestMidSquare_LargeKey_NoOverflow(t *testing.T) {
	// 50000² = 2,500,000,000 — exceeds int32 max; requires int64.
	res, err := domain.MidSquare(50000, 8)
	if err != nil {
		t.Fatal(err)
	}
	if res.Squared != 2_500_000_000 {
		t.Errorf("squared: got %d, want 2500000000", res.Squared)
	}
}

func TestMidSquare_InvalidBitWidth(t *testing.T) {
	_, err := domain.MidSquare(10, 0)
	if !errors.Is(err, domain.ErrInvalidBitWidth) {
		t.Errorf("expected ErrInvalidBitWidth, got %v", err)
	}
}

// ── Folding ───────────────────────────────────────────────────────────────────

func TestFolding_Basic(t *testing.T) {
	// 57 = "111001" (6 bits) → padded "00111001" → chunks ["0011","1001"]
	// XOR: 3 ^ 9 = 10 = "1010"
	res, err := domain.Folding(57, 4)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Chunks) != 2 {
		t.Errorf("chunks length: got %d, want 2", len(res.Chunks))
	}
	if res.HashIndex != 10 {
		t.Errorf("hashIndex: got %d, want 10", res.HashIndex)
	}
}

func TestFolding_SingleChunk(t *testing.T) {
	// 9 = "1001" → one 4-bit chunk → XOR = 9 → no XOR steps
	res, err := domain.Folding(9, 4)
	if err != nil {
		t.Fatal(err)
	}
	if res.HashIndex != 9 {
		t.Errorf("hashIndex: got %d, want 9", res.HashIndex)
	}
	if len(res.XORSteps) != 0 {
		t.Errorf("XOR steps for single chunk should be empty, got %v", res.XORSteps)
	}
}

func TestFolding_InvalidBitWidth(t *testing.T) {
	_, err := domain.Folding(10, 33)
	if !errors.Is(err, domain.ErrInvalidBitWidth) {
		t.Errorf("expected ErrInvalidBitWidth, got %v", err)
	}
}

// ── Transformation ────────────────────────────────────────────────────────────

func TestTransformation_Base2(t *testing.T) {
	// key=5, base=2, arraySize=4
	// 5 in base 2 = "101" → digits [1,0,1] → binary ["1","0","1"] → concat "101" = 5 → 5%4 = 1
	res, err := domain.Transformation(5, 2, 4)
	if err != nil {
		t.Fatal(err)
	}
	if res.BaseRepresentation != "101" {
		t.Errorf("baseRep: got %q, want %q", res.BaseRepresentation, "101")
	}
	if res.BinaryConcat != "101" {
		t.Errorf("binaryConcat: got %q, want %q", res.BinaryConcat, "101")
	}
	if res.DecimalBeforeMod != 5 {
		t.Errorf("decimalBeforeMod: got %d, want 5", res.DecimalBeforeMod)
	}
	if res.HashIndex != 1 {
		t.Errorf("hashIndex: got %d, want 1", res.HashIndex)
	}
}

func TestTransformation_Base3(t *testing.T) {
	// key=5, base=3 → 5 = 1*3+2 = "12" → digits [1,2] → binary ["1","10"] → concat "110" = 6 → 6%7 = 6
	res, err := domain.Transformation(5, 3, 7)
	if err != nil {
		t.Fatal(err)
	}
	if res.BaseRepresentation != "12" {
		t.Errorf("baseRep: got %q, want %q", res.BaseRepresentation, "12")
	}
	if res.BinaryConcat != "110" {
		t.Errorf("binaryConcat: got %q, want %q", res.BinaryConcat, "110")
	}
	if res.HashIndex != 6 {
		t.Errorf("hashIndex: got %d, want 6", res.HashIndex)
	}
}

func TestTransformation_InvalidBase(t *testing.T) {
	_, err := domain.Transformation(10, 1, 100)
	if !errors.Is(err, domain.ErrInvalidBase) {
		t.Errorf("expected ErrInvalidBase, got %v", err)
	}
}

func TestTransformation_InvalidArraySize(t *testing.T) {
	_, err := domain.Transformation(10, 2, 0)
	if !errors.Is(err, domain.ErrInvalidArraySize) {
		t.Errorf("expected ErrInvalidArraySize, got %v", err)
	}
}
