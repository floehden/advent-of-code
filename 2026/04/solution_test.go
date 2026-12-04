package day04

import (
	"strings"
	"testing"
)

const example = "rgbrgbrgbr\n?rv\no??v???y\n??bg?v??\n??b?????\n???"

func TestExamplePerBarcode(t *testing.T) {
	want := []int{3, 2, 5, 4, 1, 1}
	for i, barcode := range strings.Split(example, "\n") {
		if got := minInstructions(barcode); got != want[i] {
			t.Errorf("minInstructions(%q) = %d; want %d", barcode, got, want[i])
		}
	}
}

func TestExamplePart1(t *testing.T) {
	got, err := Part1(example)
	if err != nil || *got != 16 {
		t.Errorf("Part1 = %v, %v; want 16", got, err)
	}
}

func TestExamplePart2(t *testing.T) {
	document := "rro??\n?g\n?g???\n??r?????\n??g?\n??\nyy?v?o\n???v\nb?g??\n" +
		"?y??v?or\n????r?o\n??\n?????\n?r??v?r"
	got, err := Part2(document)
	if err != nil || *got != 16 {
		t.Errorf("Part2 = %v, %v; want 16", got, err)
	}
}
