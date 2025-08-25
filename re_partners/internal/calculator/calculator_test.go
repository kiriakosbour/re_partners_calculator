package calculator

import (
	"reflect"
	"testing"
)

func TestCalculate(t *testing.T) {
	s := NewService()
	defaultPacks := []int{250, 500, 1000, 2000, 5000}

	testCases := []struct {
		name      string
		order     int
		packSizes []int
		want      map[int]int
		wantErr   bool
	}{
		{
			name:      "Order for 1 item",
			order:     1,
			packSizes: defaultPacks,
			want:      map[int]int{250: 1},
			wantErr:   false,
		},
		{
			name:      "Order for 250 items",
			order:     250,
			packSizes: defaultPacks,
			want:      map[int]int{250: 1},
			wantErr:   false,
		},
		{
			name:      "Order for 251 items",
			order:     251,
			packSizes: defaultPacks,
			want:      map[int]int{500: 1},
			wantErr:   false,
		},
		{
			name:      "Order for 501 items",
			order:     501,
			packSizes: defaultPacks,
			want:      map[int]int{250: 1, 500: 1},
			wantErr:   false,
		},
		{
			name:      "Order for 12001 items",
			order:     12001,
			packSizes: defaultPacks,
			want:      map[int]int{5000: 2, 2000: 1, 250: 1},
			wantErr:   false,
		},
		{
			name:      "Edge case from feedback",
			order:     500000,
			packSizes: []int{23, 31, 53},
			want:      map[int]int{23: 2, 31: 7, 53: 9429},
			wantErr:   false,
		},
		{
			name:      "Zero order",
			order:     0,
			packSizes: defaultPacks,
			want:      map[int]int{},
			wantErr:   false,
		},
		{
			name:      "Empty pack sizes",
			order:     100,
			packSizes: []int{},
			want:      nil,
			wantErr:   true,
		},
		{
			name:      "Complex case",
			order:     489,
			packSizes: []int{100, 240, 250},
			want:      map[int]int{250: 2},
			wantErr:   false,
		},
		{
			name:      "Feedback case: order 14, packs 5 and 12",
			order:     14,
			packSizes: []int{5, 12},
			want:      map[int]int{5: 3},
			wantErr:   false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := s.Calculate(tc.order, tc.packSizes)
			if (err != nil) != tc.wantErr {
				t.Errorf("Calculate() error = %v, wantErr %v", err, tc.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("Calculate() got = %v, want %v", got, tc.want)
			}
		})
	}
}
