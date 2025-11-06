package crypto

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
)

const SizeOf8 = 8

const alphabet = "abcdefghijklmnopqrstuvwxyz123456789"

func GenerateSecureRandomString(entropy uint, discard byte) (r string) {
	if entropy % 8 != 0 {
		panic("`entropy` must be divisible by 8 (8 bits per byte)")
	}

	if discard > 7 {
		panic("`discard` must be between 0 and 7")
	}

	// For a general purpose ID and secret, it requires at least 120 bits of 
	// entropy.
	// With 120 bits of entropy, one can generate 1,000,000 IDs / second without '
	// worrying about collisions and not constantly concern concern about brute 
	// force attacks.

	// Generate a 24 bytes width of secure random string
	// 24 bytes -> 8 bit / byte * 24 byte * 1 / entropy = 192 bit / entropy
	
	bytes := make([]byte, entropy / SizeOf8)

	n, err := rand.Read(bytes[:])
	if n != len(bytes) {
		panic("generate secure random string: rand.Read return unexpected # of bytes")
	}
	if err != nil {
		panic(fmt.Sprintf("generate secure random string: rand.Read: %v", err))
	}

	r = ""
	for i := range bytes {
		// >> 3 "removes" the right-most 3 bits of the byte
		r += string(alphabet[bytes[i] >> byte(discard)])
	}

	return
}

// DO NOT USE THE FOLLOWING TO DO ENCRYPTION.
// It's meant to hash results from `GenerateSecureRandomString`
func HashSecret(secret string) (r []byte) {
	hashing := sha256.New()
	hashing.Write([]byte(secret))
	r = hashing.Sum(nil)
	return
}

func GenerateRandomState(byteLen uint) string {
	randomValues := make([]byte, byteLen)

	n, err := rand.Read(randomValues)
	if n != len(randomValues) {
		panic("generate secure random string: rand.Read return unexpected # of bytes")
	}
	if err != nil {
		panic(fmt.Sprintf("generate secure random string: rand.Read: %v", err))
	}

	return base64.StdEncoding.EncodeToString(randomValues)
}
