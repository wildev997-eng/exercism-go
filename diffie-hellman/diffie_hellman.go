package diffiehellman

import (
	"crypto/rand"
	"math/big"
)

// Diffie-Hellman-Merkle key exchange
// Private keys should be generated randomly.

func PrivateKey(p *big.Int) *big.Int {
	max := new(big.Int).Sub(p, big.NewInt(2))

	private, err := rand.Int(rand.Reader, max)
	if err != nil {
		panic(err)
	}

	private.Add(private, big.NewInt(2))

	return private
}

func PublicKey(private, p *big.Int, g int64) *big.Int {
	result := new(big.Int).Exp(big.NewInt(g), private, p)
	return result
}

func NewPair(p *big.Int, g int64) (*big.Int, *big.Int) {
	pvt := PrivateKey(p)
	pbc := PublicKey(pvt, p, g)
	return pvt, pbc
}

func SecretKey(private1, public2, p *big.Int) *big.Int {
	result := new(big.Int).Exp(public2, private1, p)
	return result
}
