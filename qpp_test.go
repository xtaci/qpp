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

import (
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"testing"

	mathrand "math/rand"
	mathrand2 "math/rand/v2"

	"github.com/stretchr/testify/assert"
)

const bibleText = `
1:1 In the beginning God created the heaven and the earth.

1:2 And the earth was without form, and void; and darkness was upon
the face of the deep. And the Spirit of God moved upon the face of the
waters.

1:3 And God said, Let there be light: and there was light.

1:4 And God saw the light, that it was good: and God divided the light
from the darkness.

1:5 And God called the light Day, and the darkness he called Night.
And the evening and the morning were the first day.

1:6 And God said, Let there be a firmament in the midst of the waters,
and let it divide the waters from the waters.

1:7 And God made the firmament, and divided the waters which were
under the firmament from the waters which were above the firmament:
and it was so.

1:8 And God called the firmament Heaven. And the evening and the
morning were the second day.

1:9 And God said, Let the waters under the heaven be gathered together
unto one place, and let the dry land appear: and it was so.

1:10 And God called the dry land Earth; and the gathering together of
the waters called he Seas: and God saw that it was good.

1:11 And God said, Let the earth bring forth grass, the herb yielding
seed, and the fruit tree yielding fruit after his kind, whose seed is
in itself, upon the earth: and it was so.

1:12 And the earth brought forth grass, and herb yielding seed after
his kind, and the tree yielding fruit, whose seed was in itself, after
his kind: and God saw that it was good.

1:13 And the evening and the morning were the third day.

1:14 And God said, Let there be lights in the firmament of the heaven
to divide the day from the night; and let them be for signs, and for
seasons, and for days, and years: 1:15 And let them be for lights in
the firmament of the heaven to give light upon the earth: and it was
so.

1:16 And God made two great lights; the greater light to rule the day,
and the lesser light to rule the night: he made the stars also.

1:17 And God set them in the firmament of the heaven to give light
upon the earth, 1:18 And to rule over the day and over the night, and
to divide the light from the darkness: and God saw that it was good.

1:19 And the evening and the morning were the fourth day.

1:20 And God said, Let the waters bring forth abundantly the moving
creature that hath life, and fowl that may fly above the earth in the
open firmament of heaven.

1:21 And God created great whales, and every living creature that
moveth, which the waters brought forth abundantly, after their kind,
and every winged fowl after his kind: and God saw that it was good.

1:22 And God blessed them, saying, Be fruitful, and multiply, and fill
the waters in the seas, and let fowl multiply in the earth.

1:23 And the evening and the morning were the fifth day.

1:24 And God said, Let the earth bring forth the living creature after
his kind, cattle, and creeping thing, and beast of the earth after his
kind: and it was so.

1:25 And God made the beast of the earth after his kind, and cattle
after their kind, and every thing that creepeth upon the earth after
his kind: and God saw that it was good.

1:26 And God said, Let us make man in our image, after our likeness:
and let them have dominion over the fish of the sea, and over the fowl
of the air, and over the cattle, and over all the earth, and over
every creeping thing that creepeth upon the earth.

1:27 So God created man in his own image, in the image of God created
he him; male and female created he them.

1:28 And God blessed them, and God said unto them, Be fruitful, and
multiply, and replenish the earth, and subdue it: and have dominion
over the fish of the sea, and over the fowl of the air, and over every
living thing that moveth upon the earth.

1:29 And God said, Behold, I have given you every herb bearing seed,
which is upon the face of all the earth, and every tree, in the which
is the fruit of a tree yielding seed; to you it shall be for meat.

1:30 And to every beast of the earth, and to every fowl of the air,
and to every thing that creepeth upon the earth, wherein there is
life, I have given every green herb for meat: and it was so.

1:31 And God saw every thing that he had made, and, behold, it was
very good. And the evening and the morning were the sixth day.
`

func TestPads(t *testing.T) {
	numPads := uint16(8)
	seed := make([]byte, 32)
	io.ReadFull(rand.Reader, seed)
	qpp := NewQPP(seed, numPads)
	matrixBytes := 1 << 8
	t.Log(qpp.pads)
	t.Log(qpp.rpads)
	assert.Equal(t, len(qpp.pads), len(qpp.rpads), "pads not equal")

	for i := 0; i < int(numPads); i++ {
		pad := qpp.pads[i*matrixBytes : (i+1)*matrixBytes]
		rpad := qpp.rpads[i*matrixBytes : (i+1)*matrixBytes]

		for j := range matrixBytes {
			assert.Equal(t, rpad[pad[j]], byte(j), "not reservable")
		}
	}
}

func TestShuffleDeterministic(t *testing.T) {
	qpp := NewQPP([]byte("shuffle compatibility vector"), 1)
	got := fmt.Sprintf("%x", sha256.Sum256(qpp.pads))
	assert.Equal(t, "ca09f59821079d43d49bf4a907174816fe1bd25b7325abf1fd2ce4c587642160", got)
}

func TestEncryption(t *testing.T) {
	seed := make([]byte, 32)
	io.ReadFull(rand.Reader, seed)

	sender := NewQPP(seed, 1024)
	receiver := NewQPP(seed, 1024)

	original := make([]byte, 65536)
	io.ReadFull(rand.Reader, original)
	msg := make([]byte, len(original))
	copy(msg, original)
	sender.Encrypt(msg)
	assert.NotEqual(t, original, msg, "not encrypted")
	receiver.Decrypt(msg)
	assert.Equal(t, original, msg, "not equal")
}

func TestEncryption2(t *testing.T) {
	seed := make([]byte, 32)
	io.ReadFull(rand.Reader, seed)

	qpp := NewQPP(seed, 1024)

	original := make([]byte, 65536)
	io.ReadFull(rand.Reader, original)
	msg := make([]byte, len(original))
	copy(msg, original)
	qpp.Encrypt(msg)
	assert.NotEqual(t, original, msg, "not encrypted")
	qpp.Decrypt(msg)
	assert.Equal(t, original, msg, "not equal")
}

func TestEncryption3(t *testing.T) {
	seed := make([]byte, 32)
	io.ReadFull(rand.Reader, seed)

	sender := NewQPP(seed, 1024)
	receiver := NewQPP(seed, 1024)

	original := make([]byte, 12)
	io.ReadFull(rand.Reader, original)
	msg := make([]byte, len(original))
	copy(msg, original)

	// 12 == 3 + 5 + 4
	sender.Encrypt(msg[:3])
	sender.Encrypt(msg[3:8])
	sender.Encrypt(msg[8:])
	//sender.Encrypt(msg)
	assert.NotEqual(t, original, msg, "not encrypted")

	// 12 = 9 + 1 + 2
	receiver.Decrypt(msg[:9])
	receiver.Decrypt(msg[9:10])
	receiver.Decrypt(msg[10:])
	//receiver.Decrypt(msg)
	assert.Equal(t, original, msg, "not equal")
}

// This function test chi-square test for randomness with differnt number of pads by calling testChiSquare
func TestEncryptionChiSquare(t *testing.T) {
	// open a temporary csv file
	tempDir := t.TempDir()
	f, err := os.CreateTemp(tempDir, "chi-square-*.csv")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()

	// 1 MB structured data
	original := make([]byte, 1024*1024)
	msg := original

	// fill original with bible text
	for len(msg) > 0 {
		n := copy(msg, bibleText)
		msg = msg[n:]
	}

	t.Logf("Orignal text Chi-squared, %f:", chiSquare(original))
	// write header to csv
	f.WriteString("pads,chi-square\n")

	// test chi-square for 1 to 255 pads, and output the result to a CSV file
	for i := 1; i < 256; i++ {
		chi := testChiSquare(t, original, uint16(i))
		f.WriteString(fmt.Sprintf("%d,%f\n", i, chi))
	}

	t.Logf("chi-squared output written to %s", f.Name())

	// Read and output the entire file content
	f.Close() // Close the file first to ensure all content is written
	data, err := os.ReadFile(f.Name())
	if err != nil {
		t.Fatalf("failed to read chi-square file: %v", err)
	}
	t.Logf("\n==== chi-square file content ====")
	t.Logf("%s", data)
}

func testChiSquare(t *testing.T, plaintext []byte, pads uint16) float64 {
	seed := make([]byte, 32)
	io.ReadFull(rand.Reader, seed)
	sender := NewQPP(seed, pads)

	// make a copy of plaintext
	msg := make([]byte, len(plaintext))
	copy(msg, plaintext)

	// encrypt and calc
	sender.Encrypt(msg)
	chi := chiSquare(msg)
	return chi
}

// a function to calculate the chi-square value
func chiSquare(msg []byte) float64 {
	// chi-square test
	// 1. calculate frequency
	freq := make([]int, 256)
	for _, b := range msg {
		freq[b]++
	}
	// 2. calculate expected frequency
	expected := float64(len(msg)) / 256
	// 3. calculate chi-square
	chi := 0.0
	for _, f := range freq {
		chi += (float64(f) - expected) * (float64(f) - expected) / expected
	}
	return chi

}

func TestEncryptionRandLength(t *testing.T) {
	seed := make([]byte, 32)
	io.ReadFull(rand.Reader, seed)

	sender := NewQPP(seed, 1024)
	receiver := NewQPP(seed, 1024)

	original := make([]byte, 1024*1024*1024)
	io.ReadFull(rand.Reader, original)
	msg := make([]byte, len(original))
	copy(msg, original)

	// 12 == 3 + 5 + 4
	start := msg
	for len(start) > 0 {
		l := mathrand.Intn(len(start)+1) % 257
		sender.Encrypt(start[:l])
		start = start[l:]
	}
	//sender.Encrypt(msg)
	assert.NotEqual(t, original, msg, "not encrypted")

	// 12 = 9 + 1 + 2
	start = msg
	for len(start) > 0 {
		l := mathrand.Intn(len(start)+1) % 313
		receiver.Decrypt(start[:l])
		start = start[l:]
	}
	//receiver.Decrypt(msg)
	assert.Equal(t, original, msg, "not equal")
}

func TestEncryptionMixedPRNG(t *testing.T) {
	seed := make([]byte, 32)
	io.ReadFull(rand.Reader, seed)

	qpp := NewQPP(seed, 1024)

	original := make([]byte, 65536)
	io.ReadFull(rand.Reader, original)
	msg := make([]byte, len(original))
	copy(msg, original)

	rand_enc := CreatePRNG(seed)
	qpp.EncryptWithPRNG(msg, rand_enc)
	assert.NotEqual(t, original, msg, "not encrypted")

	rand_dec := CreatePRNG(seed)
	qpp.DecryptWithPRNG(msg, rand_dec)
	assert.Equal(t, original, msg, "not equal")
}

func TestEncryptionBlockBoundaries(t *testing.T) {
	seed := []byte("block boundary test seed")
	qpp := NewQPP(seed, 15)

	for size := 0; size <= 33; size++ {
		original := make([]byte, size)
		for i := range original {
			original[i] = byte(i*31 + size)
		}
		msg := make([]byte, len(original))
		copy(msg, original)
		encRand := CreatePRNG(seed)
		decRand := CreatePRNG(seed)

		initialState := *encRand
		qpp.EncryptWithPRNG(msg, encRand)
		assert.Equal(t, uint8(size%PAD_SWITCH), encRand.count, "size=%d", size)
		if size == 0 {
			assert.Equal(t, initialState, *encRand, "empty encryption changed PRNG state")
		}

		qpp.DecryptWithPRNG(msg, decRand)
		assert.Equal(t, original, msg, "size=%d", size)
		assert.Equal(t, *encRand, *decRand, "size=%d: PRNG states differ", size)
	}
}

func TestEncryptionStreamingBoundaries(t *testing.T) {
	seed := []byte("streaming boundary test seed")
	qpp := NewQPP(seed, 15)
	original := make([]byte, 40)
	for i := range original {
		original[i] = byte(i*17 + 3)
	}
	msg := append([]byte(nil), original...)
	encRand := CreatePRNG(seed)
	decRand := CreatePRNG(seed)

	offset := 0
	for _, size := range []int{3, 5, 0, 1, 7, 8, 16} {
		qpp.EncryptWithPRNG(msg[offset:offset+size], encRand)
		offset += size
	}
	assert.Equal(t, len(msg), offset)

	offset = 0
	for _, size := range []int{9, 0, 15, 2, 14} {
		qpp.DecryptWithPRNG(msg[offset:offset+size], decRand)
		offset += size
	}

	assert.Equal(t, len(msg), offset)
	assert.Equal(t, original, msg)
	assert.Equal(t, *encRand, *decRand)
}

func TestFastPRNG(t *testing.T) {
	seed := []byte("fast prng test seed")
	first := FastPRNG(seed)
	second := FastPRNG(seed)
	other := FastPRNG([]byte("different seed"))
	assert.Equal(t, *first, *second)
	assert.NotEqual(t, *first, *other)

	qpp := NewQPP(seed, 15)
	original := []byte("fast PRNG round-trip across a full block")
	msg := append([]byte(nil), original...)
	encRand := FastPRNG(seed)
	decRand := FastPRNG(seed)
	qpp.EncryptWithPRNG(msg, encRand)
	qpp.DecryptWithPRNG(msg, decRand)
	assert.Equal(t, original, msg)
	assert.Equal(t, *encRand, *decRand)
}

func TestSeedToChunk(t *testing.T) {
	for _, size := range []int{0, 5, 31, 32, 64} {
		seed := make([]byte, size)
		for i := range seed {
			seed[i] = byte(i)
		}

		chunks := seedToChunks(seed, QUBITS)
		assert.Len(t, chunks, QPPMinimumPads(QUBITS), "seed size=%d", size)
		for _, chunk := range chunks {
			assert.Len(t, chunk, 32, "seed size=%d", size)
		}
		assert.Equal(t, chunks, seedToChunks(seed, QUBITS), "seed size=%d", size)
	}
}

func TestQPPMinimumSeedLength(t *testing.T) {
	tests := []struct {
		qubits     uint8
		seedLength int
		minPads    int
	}{
		{qubits: 0, seedLength: 1, minPads: 1},
		{qubits: 1, seedLength: 1, minPads: 1},
		{qubits: 2, seedLength: 1, minPads: 1},
		{qubits: 8, seedLength: 211, minPads: 7},
	}
	for _, tt := range tests {
		assert.Equal(t, tt.seedLength, QPPMinimumSeedLength(tt.qubits), "qubits=%d", tt.qubits)
		assert.Equal(t, tt.minPads, QPPMinimumPads(tt.qubits), "qubits=%d", tt.qubits)
	}
}

func BenchmarkQPP(b *testing.B) {
	seed := make([]byte, 32)
	io.ReadFull(rand.Reader, seed)

	sender := NewQPP(seed, 64)
	msg := make([]byte, 512)
	io.ReadFull(rand.Reader, msg)

	b.ResetTimer()
	b.SetBytes(int64(len(msg)))
	for i := 0; i < b.N; i++ {
		sender.Encrypt(msg)
	}
}

func BenchmarkNewQPP(b *testing.B) {
	seed := make([]byte, 32)
	for i := range seed {
		seed[i] = byte(i)
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = NewQPP(seed, 64)
	}
}

func BenchmarkRand(b *testing.B) {
	encSource := mathrand.NewSource(0xff00ff00)
	encRand := mathrand.New(encSource)
	b.SetBytes(1)
	for i := 0; i < b.N; i++ {
		_ = encRand.Uint32()
	}
}

type randSource uint64

func (rs randSource) Uint64() uint64 {
	return uint64(rs)
}

func BenchmarkRandV2(b *testing.B) {
	encRand := mathrand2.New(mathrand2.NewPCG(0xff00, 0x00ff))
	//encRand := mathrand2.New(randSource(0xff00ff00))
	b.SetBytes(1)
	for i := 0; i < b.N; i++ {
		//println(encRand.Uint32())
		_ = encRand.Uint32()
	}
}

func BenchmarkCreatePRNG(b *testing.B) {
	seed := make([]byte, 32)
	io.ReadFull(rand.Reader, seed)
	for i := 0; i < b.N; i++ {
		_ = CreatePRNG(seed)
	}
}
func BenchmarkFastPRNG(b *testing.B) {
	seed := make([]byte, 32)
	io.ReadFull(rand.Reader, seed)
	for i := 0; i < b.N; i++ {
		_ = FastPRNG(seed)
	}
}
