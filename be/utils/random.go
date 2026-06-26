package utils

import (
	"crypto/rand"
	"math/big"
)

// randomInt mengembalikan angka random [0, max) menggunakan crypto/rand
// (lebih aman daripada math/rand untuk hal yang perlu unik seperti kode room)
func randomInt(max int) int {
	n, err := rand.Int(rand.Reader, big.NewInt(int64(max)))
	if err != nil {
		// fallback yang sangat jarang terjadi; tetap kembalikan nilai valid
		return 0
	}
	return int(n.Int64())
}
