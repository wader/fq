package nano

// https://docs.nano.org/integration-guides/the-basics/#blocks-specifications
// https://github.com/nanocurrency/nano-node/blob/develop/nano/lib/blocks.cpp

import (
	"embed"
	"fmt"
	"math/big"

	"github.com/wader/fq/format"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/interp"
	"github.com/wader/fq/pkg/scalar"
	"golang.org/x/crypto/blake2b"
)

//go:embed nano_block.md
var nanoFS embed.FS

func init() {
	interp.RegisterFormat(
		format.Nano_Block,
		&decode.Format{
			Description: "Nano (XNO) state block",
			DecodeFn:    decodeNanoBlock,
		})
	interp.RegisterFS(nanoFS)
}

const (
	stateBlockHashablesLen = 32 + 32 + 32 + 16 + 32
	stateBlockLen          = stateBlockHashablesLen + 64 + 8
	// block_type::state, used as last byte of the 32 byte hash preamble
	blockTypeState = 6
)

const addressAlphabet = "13456789abcdefghijkmnopqrstuwxyz"

// encodeBase32 encodes the low nBits of b (big endian) as nano base32,
// 5 bits per character starting from the most significant bits.
func encodeBase32(b []byte, nBits int) string {
	nChars := (nBits + 4) / 5
	out := make([]byte, nChars)
	totalBits := len(b) * 8
	for i := 0; i < nChars; i++ {
		var v byte
		for j := 0; j < 5; j++ {
			bitFromEnd := nChars*5 - 1 - (i*5 + j)
			if bitFromEnd >= nBits {
				continue
			}
			bitPos := totalBits - 1 - bitFromEnd
			if b[bitPos/8]&(0x80>>(bitPos%8)) != 0 {
				v |= 1 << (4 - j)
			}
		}
		out[i] = addressAlphabet[v]
	}
	return string(out)
}

// Address returns the nano_ address for a 32 byte public key
func Address(publicKey []byte) string {
	h, _ := blake2b.New(5, nil)
	h.Write(publicKey)
	checksum := h.Sum(nil)
	// checksum is encoded in reverse byte order
	for i, j := 0, len(checksum)-1; i < j; i, j = i+1, j-1 {
		checksum[i], checksum[j] = checksum[j], checksum[i]
	}
	return "nano_" + encodeBase32(publicKey, 256) + encodeBase32(checksum, 40)
}

var rawAddress = scalar.BitBufFn(func(s scalar.BitBuf) (scalar.BitBuf, error) {
	return scalar.RawSym(s, 32, Address)
})

// 1 XNO = 10^30 raw
var rawPerXNO = new(big.Int).Exp(big.NewInt(10), big.NewInt(30), nil)

var rawToXNO = scalar.BigIntFn(func(s scalar.BigInt) (scalar.BigInt, error) {
	if s.Actual == nil {
		return s, nil
	}
	whole, frac := new(big.Int).QuoRem(s.Actual, rawPerXNO, new(big.Int))
	fs := fmt.Sprintf("%030s", frac.String())
	for len(fs) > 0 && fs[len(fs)-1] == '0' {
		fs = fs[:len(fs)-1]
	}
	if fs == "" {
		s.Description = whole.String() + " XNO"
	} else {
		s.Description = whole.String() + "." + fs + " XNO"
	}
	return s, nil
})

func decodeNanoBlock(d *decode.D) any {
	if d.BitsLeft() != stateBlockLen*8 {
		d.Fatalf("state block must be %d bytes (%d bits), got %d bits", stateBlockLen, stateBlockLen*8, d.BitsLeft())
	}

	// state blocks are serialized big endian, including work
	d.Endian = decode.BigEndian

	hashables := d.PeekBytes(stateBlockHashablesLen)

	d.FieldRawLen("account", 32*8, rawAddress)
	d.FieldRawLen("previous", 32*8, scalar.RawHex)
	d.FieldRawLen("representative", 32*8, rawAddress)
	d.FieldUBigInt("balance", 128, rawToXNO)
	d.FieldRawLen("link", 32*8, scalar.RawHex)
	d.FieldRawLen("signature", 64*8, scalar.RawHex)
	d.FieldU64("work", scalar.UintHex)

	h, _ := blake2b.New256(nil)
	var preamble [32]byte
	preamble[31] = blockTypeState
	h.Write(preamble[:])
	h.Write(hashables)
	d.FieldSynStr("hash", fmt.Sprintf("%x", h.Sum(nil)))

	return nil
}
