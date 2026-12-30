package dconf

// dconf database, a GVDB (GVariant database) file with GVariant values
// https://gitlab.gnome.org/GNOME/dconf
// https://gitlab.gnome.org/GNOME/gvdb/-/blob/main/gvdb/gvdb-format.h

import (
	"embed"

	"github.com/wader/fq/format"
	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/interp"
	"github.com/wader/fq/pkg/scalar"
)

//go:embed dconf.jq
//go:embed dconf.md
var dconfFS embed.FS

func init() {
	interp.RegisterFormat(
		format.Dconf,
		&decode.Format{
			Description: "dconf database (GVDB)",
			Groups:      []*decode.Group{format.Probe},
			DecodeFn:    decodeDconf,
			Functions:   []string{"torepr"},
		})
	interp.RegisterFS(dconfFS)
}

const (
	signatureLE = "GVariant"
	// signature of a big endian file, each 32 bit word byte swapped
	signatureBE = "raVGtnai"

	headerSize    = 24
	hashItemSize  = 24
	maxTableDepth = 64

	noParent = 0xffff_ffff
)

const (
	itemTypeValue = 'v'
	itemTypeList  = 'L'
	itemTypeHash  = 'H'
)

var itemTypeMap = scalar.UintMap{
	itemTypeValue: {Sym: "value", Description: "GVariant value"},
	itemTypeList:  {Sym: "list", Description: "List of child items"},
	itemTypeHash:  {Sym: "hash", Description: "Nested hash table"},
}

// djb hash as used by gvdb, note that chars are signed
func djbHash(s string) uint32 {
	h := uint32(5381)
	for i := 0; i < len(s); i++ {
		h = h*33 + uint32(int32(int8(s[i])))
	}
	return h
}

type pointer struct {
	start, end int64
}

func fieldPointer(d *decode.D, name string) pointer {
	var p pointer
	d.FieldStruct(name, func(d *decode.D) {
		p.start = int64(d.FieldU32("start"))
		p.end = int64(d.FieldU32("end"))
	})
	return p
}

type hashItem struct {
	hashValue uint32
	parent    uint32
	keyStart  int64
	keySize   int64
	typ       byte
	value     pointer
	key       string
	path      string
}

type decoder struct {
	fileSize int64 // in bytes
	tables   map[int64]bool
}

func (dc *decoder) validPointer(p pointer) bool {
	return p.start <= p.end && p.end <= dc.fileSize
}

// readItems reads all items without adding fields so that full paths can be
// resolved before decoding, parents can come after children.
func (dc *decoder) readItems(d *decode.D, itemsStart int64, n int64) []hashItem {
	items := make([]hashItem, n)
	for i := range items {
		it := &items[i]
		d.SeekAbs((itemsStart+int64(i)*hashItemSize)*8, func(d *decode.D) {
			it.hashValue = uint32(d.U32())
			it.parent = uint32(d.U32())
			it.keyStart = int64(d.U32())
			it.keySize = int64(d.U16())
			it.typ = byte(d.U8())
			d.U8() // unused
			it.value.start = int64(d.U32())
			it.value.end = int64(d.U32())
		})
		if it.keyStart+it.keySize <= dc.fileSize {
			it.key = string(d.BytesRange(it.keyStart*8, int(it.keySize)))
		}
	}

	// resolve full paths, parents can be anywhere in the table
	const (
		unresolved = iota
		resolving
		resolved
	)
	state := make([]int, n)
	var resolve func(i uint32) string
	resolve = func(i uint32) string {
		it := &items[i]
		switch state[i] {
		case resolved:
			return it.path
		case resolving:
			d.Fatalf("item %d has a parent loop", i)
		}
		state[i] = resolving
		path := it.key
		if it.parent != noParent && int64(it.parent) < n {
			path = resolve(it.parent) + it.key
		}
		it.path = path
		state[i] = resolved
		return path
	}
	for i := range items {
		resolve(uint32(i))
	}

	return items
}

func (dc *decoder) decodeHashTable(d *decode.D, p pointer, depth int) {
	if depth > maxTableDepth {
		d.Fatalf("hash tables nested too deep")
	}
	if dc.tables[p.start] {
		d.Fatalf("hash table at %d already decoded", p.start)
	}
	dc.tables[p.start] = true

	if !dc.validPointer(p) {
		d.Fatalf("hash table pointer %d-%d outside file", p.start, p.end)
	}
	size := p.end - p.start
	if size < 8 {
		d.Fatalf("hash table size %d too small", size)
	}

	d.SeekAbs(p.start*8, func(d *decode.D) {
		var nBloomWords, nBuckets int64
		d.FieldStruct("header", func(d *decode.D) {
			bloomHeader := d.FieldU32("bloom_header", scalar.UintHex)
			d.FieldSynUint("bloom_shift", bloomHeader>>27)
			nBloomWords = int64(bloomHeader & (1<<27 - 1))
			d.FieldSynUint("n_bloom_words", uint64(nBloomWords))
			nBuckets = int64(d.FieldU32("n_buckets"))
		})

		left := size - 8
		if nBloomWords*4 > left {
			d.Fatalf("bloom filter outside hash table")
		}
		left -= nBloomWords * 4
		if nBuckets*4 > left {
			d.Fatalf("buckets outside hash table")
		}
		left -= nBuckets * 4
		nItems := left / hashItemSize

		d.FieldArray("bloom_words", func(d *decode.D) {
			for range nBloomWords {
				d.FieldU32("word", scalar.UintHex)
			}
		})
		d.FieldArray("buckets", func(d *decode.D) {
			for range nBuckets {
				d.FieldU32("bucket", d.UintAssertRange(0, uint64(nItems)))
			}
		})

		itemsStart := d.Pos() / 8
		items := dc.readItems(d, itemsStart, nItems)

		indexToPath := scalar.UintMapSymStr{}
		for i, it := range items {
			indexToPath[uint64(i)] = it.path
		}
		indexToPath[noParent] = "none"

		d.FieldArray("items", func(d *decode.D) {
			for i := range items {
				it := &items[i]
				d.FieldStruct("item", func(d *decode.D) {
					dc.decodeHashItem(d, it, items, indexToPath, depth)
				})
			}
		})

		if left%hashItemSize != 0 {
			d.FieldRawLen("unknown", (left%hashItemSize)*8)
		}
	})
}

func (dc *decoder) decodeHashItem(d *decode.D, it *hashItem, items []hashItem, indexToPath scalar.UintMapSymStr, depth int) {
	d.FieldU32("hash_value", d.UintValidate(uint64(djbHash(it.path))), scalar.UintHex)
	d.FieldU32("parent", indexToPath)
	d.FieldU32("key_start")
	d.FieldU16("key_size")
	typ := d.FieldU8("type", itemTypeMap, scalar.UintHex)
	d.FieldU8("unused")
	value := fieldPointer(d, "value_pointer")

	if it.keyStart+it.keySize <= dc.fileSize {
		d.SeekAbs(it.keyStart*8, func(d *decode.D) {
			d.FieldUTF8("key", int(it.keySize))
		})
	}
	d.FieldSynStr("path", it.path)

	switch typ {
	case itemTypeValue, itemTypeList, itemTypeHash:
		if !dc.validPointer(value) {
			d.Fatalf("item %q value pointer %d-%d outside file", it.path, value.start, value.end)
		}
	default:
		// unknown type, ex dconf compile of an empty directory leaves the type
		// and value pointer of the root item uninitialized
		return
	}

	// gvdb writes an item's value, list or table right after its key, aligned
	// to 8 or 4 bytes, so the zero padding in between belongs to the item
	keyEnd := it.keyStart + it.keySize
	if pad := value.start - keyEnd; pad > 0 && pad < 8 {
		d.SeekAbs(keyEnd*8, func(d *decode.D) {
			d.FieldRawLen("key_padding", pad*8, d.BitBufIsZero())
		})
	}

	switch typ {
	case itemTypeValue:
		t, _ := gvParseSingleType("v")
		gvDecodeValue(d, "value", t, value.start, value.end, 0)
	case itemTypeList:
		size := value.end - value.start
		if size%4 != 0 {
			d.Fatalf("item %q list size %d not a multiple of 4", it.path, size)
		}
		d.FieldArray("children", func(d *decode.D) {
			d.SeekAbs(value.start*8, func(d *decode.D) {
				for range size / 4 {
					d.FieldU32("child", indexToPath, d.UintValidateRange(0, uint64(len(items)-1)))
				}
			})
		})
	case itemTypeHash:
		d.FieldStruct("table", func(d *decode.D) {
			dc.decodeHashTable(d, value, depth+1)
		})
	}
}

func decodeDconf(d *decode.D) any {
	switch string(d.PeekBytes(8)) {
	case signatureLE:
		d.Endian = decode.LittleEndian
	case signatureBE:
		d.Endian = decode.BigEndian
	default:
		d.Fatalf("invalid signature")
	}

	dc := &decoder{
		fileSize: d.Len() / 8,
		tables:   map[int64]bool{},
	}

	var root pointer
	d.FieldStruct("header", func(d *decode.D) {
		d.FieldUTF8("signature", 8, scalar.StrMapDescription{
			signatureLE: "Little endian",
			signatureBE: "Big endian",
		})
		d.FieldU32("version")
		d.FieldU32("options")
		root = fieldPointer(d, "root")
	})
	if !dc.validPointer(root) || root.start < headerSize {
		d.Fatalf("invalid root pointer %d-%d", root.start, root.end)
	}

	d.FieldStruct("root", func(d *decode.D) {
		dc.decodeHashTable(d, root, 0)
	})

	return nil
}
