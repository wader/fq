package pe

import (
	"encoding/base64"
	"encoding/binary"
	"strconv"
	"strings"
	"time"

	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/scalar"
)

const (
	optionalHeaderPE32     = 0x10b
	optionalHeaderPE32Plus = 0x20b
	optionalHeaderROM      = 0x107
)

var optionalHeaderMagicNames = scalar.UintMapSymStr{
	optionalHeaderPE32:     "pe32",
	optionalHeaderPE32Plus: "pe32+",
	optionalHeaderROM:      "rom",
}

const (
	symbolSize     = 18 // bytes
	relocationSize = 10 // bytes

	// a section with more relocations has the real number in the first one
	maxNumberOfRelocations = 0xffff
)

type section struct {
	name                 string
	virtualAddress       int64
	virtualSize          int64
	sizeOfRawData        int64
	pointerToRawData     int64
	pointerToRelocations int64
	numberOfRelocations  int64
	relocationOverflow   bool
}

type directory struct {
	address int64
	size    int64
}

// coff is what is known about the file so far. Offsets, addresses and sizes are in bytes.
type coff struct {
	machine              uint64
	numberOfSections     int64
	pointerToSymbolTable int64
	numberOfSymbols      int64
	sizeOfOptionalHeader int64

	// images only
	addressBits      int
	imageBase        uint64
	sectionAlignment int64
	sizeOfHeaders    int64
	directories      []directory
	certificates     directory

	sections    []section
	stringTable stringTable
	symbolNames map[uint64]string

	end int64 // end of the last known part
}

func (c *coff) addEnd(end int64) { c.end = max(c.end, end) }

// flags decodes a little endian value with one bool per flag. Names are from the lowest bit and empty if not used.
func flags(d *decode.D, name string, names ...string) {
	d.FieldStruct(name, func(d *decode.D) {
		unused := 0
		for i := range len(names) {
			// lowest byte is first
			bit := i/8*8 + 7 - i%8
			if names[bit] == "" {
				d.FieldU1("unused" + strconv.Itoa(unused))
				unused++
				continue
			}
			d.FieldBool(names[bit])
		}
	})
}

var timestampMapper = scalar.UintActualUnixTimeDescription(time.Second, time.RFC3339)

func coffDecode(d *decode.D) any {
	d.Endian = decode.LittleEndian

	var c coff
	decodeCOFFHeader(d, &c)
	if _, ok := machineNames[c.machine]; !ok {
		d.Fatalf("unknown machine %#x", c.machine)
	}
	if c.sizeOfOptionalHeader > 0 {
		d.FieldRawLen("optional_header", c.sizeOfOptionalHeader*8)
	}
	decodeCOFFSections(d, &c)

	return nil
}

func decodeCOFFHeader(d *decode.D, c *coff) {
	d.FieldStruct("coff_header", func(d *decode.D) {
		c.machine = d.FieldU16("machine", machineNames, scalar.UintHex)
		c.numberOfSections = int64(d.FieldU16("number_of_sections"))
		d.FieldU32("time_date_stamp", timestampMapper)
		c.pointerToSymbolTable = int64(d.FieldU32("pointer_to_symbol_table", scalar.UintHex))
		c.numberOfSymbols = int64(d.FieldU32("number_of_symbols"))
		c.sizeOfOptionalHeader = int64(d.FieldU16("size_of_optional_header"))
		flags(d, "characteristics",
			"relocs_stripped",
			"executable_image",
			"line_nums_stripped",
			"local_syms_stripped",
			"aggressive_ws_trim",
			"large_address_aware",
			"",
			"bytes_reversed_lo",
			"32bit_machine",
			"debug_stripped",
			"removable_run_from_swap",
			"net_run_from_swap",
			"system",
			"dll",
			"up_system_only",
			"bytes_reversed_hi",
		)
	})
}

var directoryNames = []string{
	"export_table",
	"import_table",
	"resource_table",
	"exception_table",
	"certificate_table",
	"base_relocation_table",
	"debug",
	"architecture",
	"global_ptr",
	"tls_table",
	"load_config_table",
	"bound_import",
	"import_address_table",
	"delay_import_table",
	"clr_header",
	"reserved",
}

func decodeOptionalHeader(d *decode.D, c *coff) {
	magic := d.FieldU16("magic", optionalHeaderMagicNames, scalar.UintHex)
	switch magic {
	case optionalHeaderPE32:
		c.addressBits = 32
	case optionalHeaderPE32Plus:
		c.addressBits = 64
	default:
		d.FieldRawLen("data", d.BitsLeft())
		return
	}

	d.FieldU8("major_linker_version")
	d.FieldU8("minor_linker_version")
	d.FieldU32("size_of_code")
	d.FieldU32("size_of_initialized_data")
	d.FieldU32("size_of_uninitialized_data")
	d.FieldU32("address_of_entry_point", scalar.UintHex)
	d.FieldU32("base_of_code", scalar.UintHex)
	if magic == optionalHeaderPE32 {
		d.FieldU32("base_of_data", scalar.UintHex)
	}
	c.imageBase = d.FieldU("image_base", c.addressBits, scalar.UintHex)
	c.sectionAlignment = int64(d.FieldU32("section_alignment"))
	d.FieldU32("file_alignment")
	d.FieldU16("major_operating_system_version")
	d.FieldU16("minor_operating_system_version")
	d.FieldU16("major_image_version")
	d.FieldU16("minor_image_version")
	d.FieldU16("major_subsystem_version")
	d.FieldU16("minor_subsystem_version")
	d.FieldU32("win32_version_value")
	d.FieldU32("size_of_image")
	c.sizeOfHeaders = int64(d.FieldU32("size_of_headers"))
	c.addEnd(c.sizeOfHeaders)
	d.FieldU32("check_sum", scalar.UintHex)
	d.FieldU16("subsystem", subsystemNames)
	flags(d, "dll_characteristics",
		"",
		"",
		"",
		"",
		"",
		"high_entropy_va",
		"dynamic_base",
		"force_integrity",
		"nx_compat",
		"no_isolation",
		"no_seh",
		"no_bind",
		"appcontainer",
		"wdm_driver",
		"guard_cf",
		"terminal_server_aware",
	)
	d.FieldU("size_of_stack_reserve", c.addressBits)
	d.FieldU("size_of_stack_commit", c.addressBits)
	d.FieldU("size_of_heap_reserve", c.addressBits)
	d.FieldU("size_of_heap_commit", c.addressBits)
	d.FieldU32("loader_flags")
	numberOfDirectories := int(d.FieldU32("number_of_rva_and_sizes"))
	d.FieldStruct("data_directories", func(d *decode.D) {
		// the number can be larger, only the known ones are used
		for i := 0; i < numberOfDirectories && i < len(directoryNames) && d.BitsLeft() >= 64; i++ {
			d.FieldStruct(directoryNames[i], func(d *decode.D) {
				c.directories = append(c.directories, directory{
					address: int64(d.FieldU32("virtual_address", scalar.UintHex)),
					size:    int64(d.FieldU32("size")),
				})
			})
		}
	})
}

// stringTable is the whole table including the size. Offsets are from the start of it.
type stringTable string

func (t stringTable) lookup(offset uint64) (string, bool) {
	if offset < 4 || offset >= uint64(len(t)) {
		return "", false
	}
	s, _, _ := strings.Cut(string(t[offset:]), "\x00")
	return s, true
}

// sectionName translates a long section name, "/" and a decimal offset or "//" and a base64 offset
func (t stringTable) sectionName(name string) (string, bool) {
	var offset uint64
	if s, ok := strings.CutPrefix(name, "//"); ok {
		b, err := base64.RawStdEncoding.DecodeString(strings.Repeat("A", max(0, 8-len(s))) + s)
		if err != nil || len(b) != 6 {
			return "", false
		}
		offset = binary.BigEndian.Uint64(append([]byte{0, 0}, b...))
	} else if s, ok := strings.CutPrefix(name, "/"); ok {
		n, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			return "", false
		}
		offset = n
	} else {
		return "", false
	}

	return t.lookup(offset)
}

func (t stringTable) MapStr(s scalar.Str) (scalar.Str, error) {
	if n, ok := t.sectionName(s.Actual); ok {
		s.Sym = n
	}
	return s, nil
}

// readSymbolName reads the 8 byte name, a short one is stored as is and a long one is an offset in the string table
func readSymbolName(d *decode.D, t stringTable) string {
	if d.PeekUintBits(32) != 0 {
		s, _, _ := strings.Cut(string(d.BytesLen(8)), "\x00")
		return s
	}
	d.U32()
	s, _ := t.lookup(d.U32())
	return s
}

// readSymbols finds the string table and names of symbols as sections and relocations refer to them
func readSymbols(d *decode.D, c *coff) {
	size := d.Len() / 8
	stringTableStart := c.pointerToSymbolTable + c.numberOfSymbols*symbolSize
	if c.pointerToSymbolTable == 0 || stringTableStart > size {
		// removed or not valid, is not needed to run an image
		c.pointerToSymbolTable = 0
		return
	}

	if stringTableStart+4 <= size {
		d.SeekAbs(stringTableStart*8, func(d *decode.D) {
			n := int64(d.U32())
			if n >= 4 && stringTableStart+n <= size {
				c.stringTable = stringTable(d.BytesRange(stringTableStart*8, int(n)))
			}
		})
	}

	c.symbolNames = map[uint64]string{}
	d.SeekAbs(c.pointerToSymbolTable*8, func(d *decode.D) {
		for i := int64(0); i < c.numberOfSymbols; i++ {
			c.symbolNames[uint64(i)] = readSymbolName(d, c.stringTable)
			d.SeekRel(9 * 8)
			numberOfAux := int64(d.U8())
			numberOfAux = min(numberOfAux, c.numberOfSymbols-i-1)
			d.SeekRel(numberOfAux * symbolSize * 8)
			i += numberOfAux
		}
	})
}

func decodeCOFFSections(d *decode.D, c *coff) {
	readSymbols(d, c)

	d.FieldArray("sections", func(d *decode.D) {
		for range c.numberOfSections {
			d.FieldStruct("section", func(d *decode.D) {
				s := decodeSectionHeader(d, c.stringTable)
				c.sections = append(c.sections, s)
				decodeSectionData(d, c, s)
			})
		}
	})

	if c.pointerToSymbolTable != 0 {
		d.SeekAbs(c.pointerToSymbolTable*8, func(d *decode.D) {
			d.FieldArray("symbol_table", func(d *decode.D) {
				for i := int64(0); i < c.numberOfSymbols; i++ {
					d.FieldStruct("symbol", func(d *decode.D) {
						i += decodeSymbol(d, c, c.numberOfSymbols-i-1)
					})
				}
			})
			if len(c.stringTable) > 0 {
				d.FieldStruct("string_table", func(d *decode.D) {
					d.FieldU32("size")
					d.FieldArray("strings", func(d *decode.D) {
						for s := string(c.stringTable[4:]); s != ""; {
							before, after, found := strings.Cut(s, "\x00")
							if found {
								d.FieldUTF8Null("string")
							} else {
								d.FieldUTF8("string", len(before))
							}
							s = after
						}
					})
				})
			}
			c.addEnd(d.Pos() / 8)
		})
	}
}

func decodeSectionHeader(d *decode.D, t stringTable) section {
	var s section

	s.name = d.FieldUTF8NullFixedLen("name", 8, t)
	s.virtualSize = int64(d.FieldU32("virtual_size"))
	s.virtualAddress = int64(d.FieldU32("virtual_address", scalar.UintHex))
	s.sizeOfRawData = int64(d.FieldU32("size_of_raw_data"))
	s.pointerToRawData = int64(d.FieldU32("pointer_to_raw_data", scalar.UintHex))
	s.pointerToRelocations = int64(d.FieldU32("pointer_to_relocations", scalar.UintHex))
	d.FieldU32("pointer_to_line_numbers", scalar.UintHex)
	s.numberOfRelocations = int64(d.FieldU16("number_of_relocations"))
	d.FieldU16("number_of_line_numbers")
	// 32 bit little endian flags
	d.FieldStruct("characteristics", func(d *decode.D) {
		d.FieldBool("cnt_uninitialized_data")
		d.FieldBool("cnt_initialized_data")
		d.FieldBool("cnt_code")
		d.FieldU1("unused0")
		d.FieldBool("type_no_pad")
		d.FieldU3("unused1")

		d.FieldBool("gprel")
		d.FieldBool("no_defer_spec_exc")
		d.FieldU1("unused2")
		d.FieldBool("lnk_comdat")
		d.FieldBool("lnk_remove")
		d.FieldU1("unused3")
		d.FieldBool("lnk_info")
		d.FieldBool("lnk_other")

		d.FieldU4("align", sectionAlignNames)
		d.FieldBool("mem_preload")
		d.FieldBool("mem_locked")
		d.FieldBool("mem_purgeable")
		d.FieldU1("unused4")

		d.FieldBool("mem_write")
		d.FieldBool("mem_read")
		d.FieldBool("mem_execute")
		d.FieldBool("mem_shared")
		d.FieldBool("mem_not_paged")
		d.FieldBool("mem_not_cached")
		d.FieldBool("mem_discardable")
		s.relocationOverflow = d.FieldBool("lnk_nreloc_ovfl")
	})

	return s
}

func decodeSectionData(d *decode.D, c *coff, s section) {
	size := d.Len() / 8

	// a section with only uninitialized data has a size but no data
	if s.pointerToRawData > 0 && s.sizeOfRawData > 0 && s.pointerToRawData < size {
		// last section can be cut, is zero filled when loaded
		n := min(s.sizeOfRawData, size-s.pointerToRawData)
		d.SeekAbs(s.pointerToRawData*8, func(d *decode.D) {
			d.FieldRawLen("data", n*8)
		})
		c.addEnd(s.pointerToRawData + n)
	}

	if s.pointerToRelocations > 0 && s.numberOfRelocations > 0 && s.pointerToRelocations < size {
		d.SeekAbs(s.pointerToRelocations*8, func(d *decode.D) {
			d.FieldArray("relocations", func(d *decode.D) {
				n := s.numberOfRelocations
				for i := int64(0); i < n && d.BitsLeft() >= relocationSize*8; i++ {
					d.FieldStruct("relocation", func(d *decode.D) {
						if i == 0 && n == maxNumberOfRelocations && s.relocationOverflow {
							n = int64(d.FieldU32("number_of_relocations"))
							d.FieldRawLen("unused", 48)
							return
						}
						d.FieldU32("virtual_address", scalar.UintHex)
						d.FieldU32("symbol_table_index", scalar.UintFn(func(s scalar.Uint) (scalar.Uint, error) {
							if n, ok := c.symbolNames[s.Actual]; ok {
								s.Sym = n
							}
							return s, nil
						}))
						d.FieldU16("type", relocationTypeNames[c.machine], scalar.UintHex)
					})
				}
			})
			c.addEnd(d.Pos() / 8)
		})
	}
}

const (
	symbolClassExternal     = 2
	symbolClassStatic       = 3
	symbolClassFunction     = 101
	symbolClassFile         = 103
	symbolClassWeakExternal = 105

	symbolComplexTypeFunction = 2
)

// decodeSymbol decodes a symbol and its auxiliary symbols and returns the number of auxiliary symbols
func decodeSymbol(d *decode.D, c *coff, maxAux int64) int64 {
	name := d.FieldStrFn("name", func(d *decode.D) string { return readSymbolName(d, c.stringTable) })
	value := d.FieldU32("value", scalar.UintHex)
	sectionNumber := d.FieldS16("section_number", symbolSectionNames)
	var complexType uint64
	d.FieldStruct("type", func(d *decode.D) {
		complexType = d.FieldU4("complex_type", symbolComplexTypeNames)
		d.FieldU4("base_type", symbolBaseTypeNames)
		d.FieldU8("unused")
	})
	class := d.FieldU8("storage_class", symbolClassNames)
	numberOfAux := min(int64(d.FieldU8("number_of_aux_symbols")), maxAux)
	if numberOfAux == 0 {
		return 0
	}

	if class == symbolClassFile {
		// uses all auxiliary symbols for one name
		d.FieldUTF8NullFixedLen("file_name", int(numberOfAux*symbolSize))
		return numberOfAux
	}

	d.FieldArray("aux_symbols", func(d *decode.D) {
		for range numberOfAux {
			d.FieldStruct("aux_symbol", func(d *decode.D) {
				d.FramedFn(symbolSize*8, func(d *decode.D) {
					switch {
					case class == symbolClassWeakExternal,
						class == symbolClassExternal && sectionNumber == 0 && value == 0:
						d.FieldU32("tag_index")
						d.FieldU32("characteristics", weakExternalNames)
					case complexType == symbolComplexTypeFunction && sectionNumber > 0:
						d.FieldU32("tag_index")
						d.FieldU32("total_size")
						d.FieldU32("pointer_to_line_number", scalar.UintHex)
						d.FieldU32("pointer_to_next_function")
					case class == symbolClassFunction && (name == ".bf" || name == ".ef"):
						d.FieldU32("unused0")
						d.FieldU16("line_number")
						d.FieldRawLen("unused1", 6*8)
						d.FieldU32("pointer_to_next_function")
					case class == symbolClassStatic:
						d.FieldU32("length")
						d.FieldU16("number_of_relocations")
						d.FieldU16("number_of_line_numbers")
						d.FieldU32("check_sum", scalar.UintHex)
						d.FieldU16("number")
						d.FieldU8("selection", comdatSelectionNames)
					}
					if d.NotEnd() {
						d.FieldRawLen("unused", d.BitsLeft())
					}
				})
			})
		}
	})

	return numberOfAux
}
