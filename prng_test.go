// # Copyright (c) 2024 xtaci
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package qpp

import "testing"

func TestXorShiftKnownVectors(t *testing.T) {
	tests := []struct {
		name string
		got  uint64
		want uint64
	}{
		{name: "xorshift64star", got: xorshift64star(1), want: 5180492295206395165},
		{name: "xorshift32", got: uint64(xorshift32(1)), want: 270369},
		{name: "xorshift16", got: uint64(xorshift16(1)), want: 33153},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.got != tt.want {
				t.Fatalf("got %d, want %d", tt.got, tt.want)
			}
		})
	}

	if xorshift64star(0) != 0 || xorshift32(0) != 0 || xorshift16(0) != 0 {
		t.Fatal("zero state should remain zero")
	}
}

func TestXoshiro256ssKnownVector(t *testing.T) {
	state := [4]uint64{1, 2, 3, 4}
	if got, want := xoshiro256ss(&state), uint64(11520); got != want {
		t.Fatalf("output = %d, want %d", got, want)
	}
	if want := [4]uint64{7, 0, 262146, 211106232532992}; state != want {
		t.Fatalf("state = %v, want %v", state, want)
	}
}

func BenchmarkXorShiftStar(b *testing.B) {
	state := uint64(10)
	b.SetBytes(1)
	for i := 0; i < b.N; i++ {
		state = xorshift64star(state)
	}
}
func BenchmarkXorShift32(b *testing.B) {
	state := uint32(10)
	b.SetBytes(1)
	for i := 0; i < b.N; i++ {
		state = xorshift32(state)
	}
}
