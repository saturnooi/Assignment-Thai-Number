package thainum

import "testing"

func TestReadThaiNumber(t *testing.T) {
	tests := []struct {
		input string
		want  string
	}{
		// 1. Basic & Zero
		{"0", "ศูนย์"},
		{"1", "หนึ่ง"},
		{"5", "ห้า"},
		{"9", "เก้า"},

		// 2. Tens & Special Cases (เอ็ด, ยี่)
		{"10", "สิบ"},
		{"11", "สิบเอ็ด"},
		{"20", "ยี่สิบ"},
		{"21", "ยี่สิบเอ็ด"},
		{"22", "ยี่สิบสอง"},
		{"31", "สามสิบเอ็ด"},

		// 3. Hundreds & Thousands with "เอ็ด"
		{"101", "หนึ่งร้อยเอ็ด"},
		{"111", "หนึ่งร้อยสิบเอ็ด"},
		{"1001", "หนึ่งพันเอ็ด"},
		{"1011", "หนึ่งพันสิบเอ็ด"},
		{"1101", "หนึ่งพันหนึ่งร้อยเอ็ด"},

		// 4. Large Numbers with Zeros in between
		{"10000", "หนึ่งหมื่น"},
		{"10001", "หนึ่งหมื่นเอ็ด"},
		{"10203", "หนึ่งหมื่นสองร้อยสาม"},
		{"100000", "หนึ่งแสน"},
		{"100001", "หนึ่งแสนเอ็ด"},

		// 5. Millions & Multi-Million scaling
		{"1000000", "หนึ่งล้าน"},
		{"1000001", "หนึ่งล้านเอ็ด"},
		{"11000001", "สิบเอ็ดล้านเอ็ด"},
		{"21000001", "ยี่สิบเอ็ดล้านเอ็ด"},
		{"1000000000000", "หนึ่งล้านล้าน"},
		{"1000000000001", "หนึ่งล้านล้านเอ็ด"},

		// 6. Boundary & Max Value
		{"99,999,999,999,999", "เก้าสิบเก้าล้านล้านเก้าแสนเก้าหมื่นเก้าพันเก้าร้อยเก้าสิบเก้าล้านเก้าแสนเก้าหมื่นเก้าพันเก้าร้อยเก้าสิบเก้า"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			got, err := ReadThaiNumber(tt.input)
			if err != nil {
				t.Fatalf("unexpected error for %s: %v", tt.input, err)
			}
			if got != tt.want {
				t.Errorf("input %s:\n  expected: %q\n  got     : %q", tt.input, tt.want, got)
			}
		})
	}

	// Error Cases
	errorTests := []struct {
		name  string
		input string
	}{
		{"Exceed Max", "100,000,000,000,000"},
		{"Negative", "-1"},
		{"Not a Number", "123a456"},
		{"Empty", ""},
	}

	for _, tt := range errorTests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ReadThaiNumber(tt.input)
			if err == nil {
				t.Errorf("expected error for input %q, but got nil", tt.input)
			}
		})
	}
}
