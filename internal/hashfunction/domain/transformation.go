package domain

import (
	"fmt"
	"strconv"
	"strings"
)

// TransformationResult is the output of the Base Transformation hash method.
type TransformationResult struct {
	HashIndex          int
	Key                int
	Base               int
	BaseRepresentation string
	DigitBinaries      []string
	BinaryConcat       string
	DecimalBeforeMod   int
	ArraySize          int
	Computation        string
}

// Transformation converts key to the given base, converts each digit to binary,
// concatenates the binary representations, interprets as decimal, then applies % arraySize.
func Transformation(key, base, arraySize int) (TransformationResult, error) {
	if key < 0 {
		return TransformationResult{}, ErrNegativeKey
	}
	if base < 2 || base > 16 {
		return TransformationResult{}, ErrInvalidBase
	}
	if arraySize <= 0 {
		return TransformationResult{}, ErrInvalidArraySize
	}

	// strconv.FormatInt uses 'a'-'z' for digits 10-35.
	baseRep := strconv.FormatInt(int64(key), base)

	var digitBinaries []string
	for _, ch := range baseRep {
		var digitVal int
		if ch >= '0' && ch <= '9' {
			digitVal = int(ch - '0')
		} else {
			digitVal = int(ch-'a') + 10
		}
		digitBinaries = append(digitBinaries, strconv.FormatInt(int64(digitVal), 2))
	}

	binaryConcat := strings.Join(digitBinaries, "")

	// ParseInt with bitSize=64 handles up to 63 bits; safe for educational inputs.
	decimalVal, _ := strconv.ParseInt(binaryConcat, 2, 64)
	decimalBeforeMod := int(decimalVal)
	hashIndex := decimalBeforeMod % arraySize

	return TransformationResult{
		HashIndex:          hashIndex,
		Key:                key,
		Base:               base,
		BaseRepresentation: baseRep,
		DigitBinaries:      digitBinaries,
		BinaryConcat:       binaryConcat,
		DecimalBeforeMod:   decimalBeforeMod,
		ArraySize:          arraySize,
		Computation: fmt.Sprintf("%d base %d = %s → digits to binary → concat: %s → decimal: %d → %d %% %d = %d",
			key, base, baseRep, binaryConcat, decimalBeforeMod, decimalBeforeMod, arraySize, hashIndex),
	}, nil
}
