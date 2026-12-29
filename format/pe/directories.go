package pe

import (
	"fmt"

	"github.com/wader/fq/pkg/decode"
	"github.com/wader/fq/pkg/scalar"
)

// indexes of data directories
const (
	directoryExport         = 0
	directoryImport         = 1
	directoryResource       = 2
	directoryException      = 3
	directoryCertificate    = 4
	directoryBaseRelocation = 5
	directoryDebug          = 6
	directoryTLS            = 9
	directoryLoadConfig     = 10
	directoryDelayImport    = 13
	directoryCLR            = 14
)

const (
	sectionPageSize       = 4096
	pointerToRawDataAlign = 512
)

// fileRange translates a relative virtual address to an offset in the file and the end of the data it is part of
func (c *coff) fileRange(rva int64, fileSize int64) (start int64, end int64, ok bool) {
	for _, s := range c.sections {
		if rva < s.virtualAddress || rva >= s.virtualAddress+max(s.virtualSize, s.sizeOfRawData) {
			continue
		}
		pointerToRawData := s.pointerToRawData
		if c.sectionAlignment >= sectionPageSize {
			// same as the loader does
			pointerToRawData -= pointerToRawData % pointerToRawDataAlign
		}
		start = pointerToRawData + rva - s.virtualAddress
		end = min(s.pointerToRawData+s.sizeOfRawData, fileSize)
		// the rest of the section is zero filled and not in the file
		return start, end, s.pointerToRawData > 0 && start < end
	}

	end = min(c.sizeOfHeaders, fileSize)
	return rva, end, rva > 0 && rva < end
}

// atRVA decodes at a relative virtual address. end is the bit position where the data it is part of ends. Does nothing
// if the address isn't in the file, common for packed files. d can't be limited as an address can be in any section.
func (c *coff) atRVA(d *decode.D, rva int64, fn func(d *decode.D, end int64)) {
	if start, end, ok := c.fileRange(rva, d.Len()/8); ok {
		d.SeekAbs(start*8, func(d *decode.D) { fn(d, end*8) })
	}
}

func (c *coff) fieldStringAtRVA(d *decode.D, name string, rva int64) {
	c.atRVA(d, rva, func(d *decode.D, _ int64) { d.FieldUTF8Null(name) })
}

func decodeDirectories(d *decode.D, c *coff) {
	for _, t := range []struct {
		index int
		fn    func(d *decode.D, c *coff, dir directory, end int64)
	}{
		{directoryExport, decodeExportTable},
		{directoryImport, decodeImportTable},
		{directoryResource, decodeResourceTable},
		{directoryException, decodeExceptionTable},
		{directoryBaseRelocation, decodeBaseRelocationTable},
		{directoryDebug, decodeDebug},
		{directoryTLS, decodeTLSTable},
		{directoryLoadConfig, decodeLoadConfigTable},
		{directoryDelayImport, decodeDelayImportTable},
		{directoryCLR, decodeCLRHeader},
	} {
		if t.index >= len(c.directories) {
			continue
		}
		dir := c.directories[t.index]
		c.atRVA(d, dir.address, func(d *decode.D, end int64) { t.fn(d, c, dir, end) })
	}

	if directoryCertificate < len(c.directories) {
		// is a file offset and not an address
		dir := c.directories[directoryCertificate]
		if dir.address > 0 && dir.size > 0 && dir.address+dir.size <= d.Len()/8 {
			c.certificates = dir
			d.RangeFn(dir.address*8, dir.size*8, decodeCertificateTable)
		}
	}
}

func decodeExportTable(d *decode.D, c *coff, dir directory, end int64) {
	d.FieldStruct("export_table", func(d *decode.D) {
		d.FieldU32("characteristics")
		d.FieldU32("time_date_stamp", timestampMapper)
		d.FieldU16("major_version")
		d.FieldU16("minor_version")
		nameRVA := int64(d.FieldU32("name_rva", scalar.UintHex))
		ordinalBase := d.FieldU32("ordinal_base")
		numberOfFunctions := int64(d.FieldU32("number_of_functions"))
		numberOfNames := int64(d.FieldU32("number_of_names"))
		functionsRVA := int64(d.FieldU32("address_of_functions", scalar.UintHex))
		namesRVA := int64(d.FieldU32("address_of_names", scalar.UintHex))
		ordinalsRVA := int64(d.FieldU32("address_of_name_ordinals", scalar.UintHex))
		c.fieldStringAtRVA(d, "name", nameRVA)

		// a function can have no name or many
		functionNames := map[uint64][]int64{}
		var nameRVAs []int64
		c.atRVA(d, namesRVA, func(d *decode.D, end int64) {
			d.FieldArray("name_pointers", func(d *decode.D) {
				for i := int64(0); i < numberOfNames && d.Pos()+32 <= end; i++ {
					nameRVAs = append(nameRVAs, int64(d.FieldU32("rva", scalar.UintHex)))
				}
			})
		})
		c.atRVA(d, ordinalsRVA, func(d *decode.D, end int64) {
			d.FieldArray("name_ordinals", func(d *decode.D) {
				for i := 0; i < len(nameRVAs) && d.Pos()+16 <= end; i++ {
					// is an index and does not include ordinal base
					index := d.FieldU16("index")
					functionNames[index] = append(functionNames[index], nameRVAs[i])
				}
			})
		})
		c.atRVA(d, functionsRVA, func(d *decode.D, end int64) {
			d.FieldArray("functions", func(d *decode.D) {
				for i := uint64(0); i < uint64(numberOfFunctions) && d.Pos()+32 <= end; i++ {
					d.FieldStruct("function", func(d *decode.D) {
						rva := int64(d.FieldU32("rva", scalar.UintHex))
						d.FieldSynUint("ordinal", ordinalBase+i)
						names := functionNames[i]
						if len(names) > 0 {
							c.fieldStringAtRVA(d, "name", names[0])
						}
						if len(names) > 1 {
							d.FieldArray("aliases", func(d *decode.D) {
								for _, nameRVA := range names[1:] {
									c.fieldStringAtRVA(d, "name", nameRVA)
								}
							})
						}
						if rva >= dir.address && rva < dir.address+dir.size {
							// inside the export table it is the name of a function in another DLL
							c.fieldStringAtRVA(d, "forwarder", rva)
						}
					})
				}
			})
		})
	})
}

// decodeImportLookupTable decodes imported functions, by ordinal or by name
func decodeImportLookupTable(d *decode.D, c *coff, base int64, end int64) {
	entryBits := int64(c.addressBits)
	d.FieldArray("functions", func(d *decode.D) {
		for d.Pos()+entryBits <= end {
			if d.PeekUintBits(c.addressBits) == 0 {
				d.FieldU("end", c.addressBits)
				break
			}
			d.FieldStruct("function", func(d *decode.D) {
				v := d.FieldU("lookup", c.addressBits, scalar.UintHex)
				if v>>(entryBits-1) == 1 {
					d.FieldSynUint("ordinal", v&0xffff)
					return
				}
				c.atRVA(d, int64(v)-base, func(d *decode.D, _ int64) {
					d.FieldU16("hint")
					d.FieldUTF8Null("name")
				})
			})
		}
	})
}

func decodeImportTable(d *decode.D, c *coff, _ directory, end int64) {
	const descriptorBits = 20 * 8
	d.FieldArray("import_table", func(d *decode.D) {
		for last := false; !last && d.Pos()+descriptorBits <= end; {
			d.FieldStruct("import", func(d *decode.D) {
				lookupRVA := int64(d.FieldU32("import_lookup_table_rva", scalar.UintHex))
				d.FieldU32("time_date_stamp", timestampMapper)
				d.FieldU32("forwarder_chain")
				nameRVA := int64(d.FieldU32("name_rva", scalar.UintHex))
				addressRVA := int64(d.FieldU32("import_address_table_rva", scalar.UintHex))
				if nameRVA == 0 || addressRVA == 0 {
					last = true
					return
				}
				c.fieldStringAtRVA(d, "name", nameRVA)
				if lookupRVA == 0 {
					// some linkers only write the address table, is the same until loaded
					lookupRVA = addressRVA
				}
				c.atRVA(d, lookupRVA, func(d *decode.D, end int64) { decodeImportLookupTable(d, c, 0, end) })
			})
		}
	})
}

func decodeDelayImportTable(d *decode.D, c *coff, _ directory, end int64) {
	const descriptorBits = 32 * 8
	d.FieldArray("delay_import_table", func(d *decode.D) {
		for last := false; !last && d.Pos()+descriptorBits <= end; {
			d.FieldStruct("import", func(d *decode.D) {
				// old linkers used virtual addresses
				var base int64
				if d.FieldU32("attributes", scalar.UintHex)&1 == 0 {
					base = int64(c.imageBase)
				}
				nameRVA := int64(d.FieldU32("name_rva", scalar.UintHex))
				d.FieldU32("module_handle_rva", scalar.UintHex)
				d.FieldU32("import_address_table_rva", scalar.UintHex)
				lookupRVA := int64(d.FieldU32("import_name_table_rva", scalar.UintHex))
				d.FieldU32("bound_import_address_table_rva", scalar.UintHex)
				d.FieldU32("unload_information_table_rva", scalar.UintHex)
				d.FieldU32("time_date_stamp", timestampMapper)
				if nameRVA == 0 {
					last = true
					return
				}
				c.fieldStringAtRVA(d, "name", nameRVA-base)
				c.atRVA(d, lookupRVA-base, func(d *decode.D, end int64) { decodeImportLookupTable(d, c, base, end) })
			})
		}
	})
}

func decodeExceptionTable(d *decode.D, c *coff, dir directory, end int64) {
	end = min(end, d.Pos()+dir.size*8)

	switch c.machine {
	case machineAMD64:
		d.FieldArray("exception_table", func(d *decode.D) {
			for d.Pos()+3*32 <= end {
				d.FieldStruct("function", func(d *decode.D) {
					d.FieldU32("begin_rva", scalar.UintHex)
					d.FieldU32("end_rva", scalar.UintHex)
					d.FieldU32("unwind_info_rva", scalar.UintHex)
				})
			}
		})
	case machineARM64, machineARMNT:
		d.FieldArray("exception_table", func(d *decode.D) {
			for d.Pos()+2*32 <= end {
				d.FieldStruct("function", func(d *decode.D) {
					d.FieldU32("begin_rva", scalar.UintHex)
					// packed or an address, lowest two bits tells which
					d.FieldU32("unwind_data", scalar.UintHex)
				})
			}
		})
	default:
		// different for each machine
	}
}

func decodeCertificateTable(d *decode.D) {
	const headerSize = 8
	d.FieldArray("certificate_table", func(d *decode.D) {
		for d.BitsLeft() > headerSize*8 {
			valid := true
			d.FieldStruct("certificate", func(d *decode.D) {
				length := int64(d.FieldU32("length"))
				d.FieldU16("revision", certificateRevisionNames, scalar.UintHex)
				typ := d.FieldU16("type", certificateTypeNames)
				dataBits := (length - headerSize) * 8
				if dataBits < 0 || dataBits > d.BitsLeft() {
					valid = false
					return
				}
				if typ == certificateTypePKCSSignedData {
					d.FieldFormatOrRawLen("data", dataBits, &asn1BERGroup, nil)
				} else {
					d.FieldRawLen("data", dataBits)
				}
				if n := min(int64(d.AlignBits(64)), d.BitsLeft()); n > 0 {
					d.FieldRawLen("padding", n)
				}
			})
			if !valid {
				break
			}
		}
	})
}

func decodeBaseRelocationTable(d *decode.D, _ *coff, dir directory, end int64) {
	const headerSize = 8
	end = min(end, d.Pos()+dir.size*8)

	d.FieldArray("base_relocation_table", func(d *decode.D) {
		for d.Pos()+headerSize*8 <= end {
			valid := true
			d.FieldStruct("block", func(d *decode.D) {
				start := d.Pos()
				pageRVA := d.FieldU32("page_rva", scalar.UintHex)
				size := int64(d.FieldU32("size"))
				if size < headerSize || start+size*8 > end {
					valid = false
					return
				}
				d.FieldArray("entries", func(d *decode.D) {
					for range (size - headerSize) / 2 {
						// 4 bit type and 12 bit offset
						d.FieldU16("entry", scalar.UintHex, scalar.UintFn(func(s scalar.Uint) (scalar.Uint, error) {
							typ := s.Actual >> 12
							name, ok := baseRelocationTypeNames[typ]
							switch {
							case typ == 0:
								s.Description = name
							case ok:
								s.Description = fmt.Sprintf("%s at %#x", name, pageRVA+s.Actual&0xfff)
							}
							return s, nil
						}))
					}
				})
				d.SeekAbs(start + size*8)
			})
			if !valid {
				break
			}
		}
	})
}

func readGUID(d *decode.D) string {
	a, b, c := d.U32(), d.U16(), d.U16()
	e := d.BytesLen(8)
	return fmt.Sprintf("%08x-%04x-%04x-%x-%x", a, b, c, e[:2], e[2:])
}

const (
	codeViewPDB70 = "RSDS"
	codeViewPDB20 = "NB10"
)

func decodeDebug(d *decode.D, _ *coff, dir directory, end int64) {
	const entrySize = 28
	end = min(end, d.Pos()+dir.size*8)

	d.FieldArray("debug", func(d *decode.D) {
		for d.Pos()+entrySize*8 <= end {
			d.FieldStruct("entry", func(d *decode.D) {
				d.FieldU32("characteristics")
				d.FieldU32("time_date_stamp", timestampMapper)
				d.FieldU16("major_version")
				d.FieldU16("minor_version")
				typ := d.FieldU32("type", debugTypeNames)
				size := int64(d.FieldU32("size_of_data"))
				d.FieldU32("address_of_raw_data", scalar.UintHex)
				offset := int64(d.FieldU32("pointer_to_raw_data", scalar.UintHex))
				if offset == 0 || size == 0 || offset+size > d.Len()/8 {
					return
				}

				d.RangeFn(offset*8, size*8, func(d *decode.D) {
					magic := ""
					if typ == debugTypeCodeView && size > 4 {
						magic = string(d.PeekBytes(4))
					}
					switch {
					case magic == codeViewPDB70 && size > 24:
						d.FieldStruct("codeview", func(d *decode.D) {
							d.FieldUTF8("signature", 4)
							d.FieldStrFn("guid", readGUID)
							d.FieldU32("age")
							d.FieldUTF8NullFixedLen("path", int(d.BitsLeft()/8))
						})
					case magic == codeViewPDB20 && size > 16:
						d.FieldStruct("codeview", func(d *decode.D) {
							d.FieldUTF8("signature", 4)
							d.FieldU32("offset")
							d.FieldU32("time_date_stamp", timestampMapper)
							d.FieldU32("age")
							d.FieldUTF8NullFixedLen("path", int(d.BitsLeft()/8))
						})
					default:
						d.FieldRawLen("data", d.BitsLeft())
					}
				})
			})
		}
	})
}

func decodeTLSTable(d *decode.D, c *coff, _ directory, _ int64) {
	d.FieldStruct("tls_table", func(d *decode.D) {
		// all are virtual addresses and not relative
		d.FieldU("raw_data_start_va", c.addressBits, scalar.UintHex)
		d.FieldU("raw_data_end_va", c.addressBits, scalar.UintHex)
		d.FieldU("address_of_index", c.addressBits, scalar.UintHex)
		callbacks := d.FieldU("address_of_callbacks", c.addressBits, scalar.UintHex)
		d.FieldU32("size_of_zero_fill")
		d.FieldU32("characteristics", scalar.UintHex)
		if callbacks <= c.imageBase {
			return
		}
		c.atRVA(d, int64(callbacks-c.imageBase), func(d *decode.D, end int64) {
			d.FieldArray("callbacks", func(d *decode.D) {
				for d.Pos()+int64(c.addressBits) <= end {
					if d.FieldU("va", c.addressBits, scalar.UintHex) == 0 {
						break
					}
				}
			})
		})
	})
}

func decodeLoadConfigTable(d *decode.D, c *coff, dir directory, end int64) {
	// size of directory is not always correct, first field is the one used
	var size int64
	d.SeekRel(0, func(d *decode.D) { size = int64(d.U32()) })
	if size == 0 {
		size = dir.size
	}
	bits := min(size*8, end-d.Pos())

	type field struct {
		name string
		bits int
	}
	fields := []field{
		{"major_version", 16},
		{"minor_version", 16},
		{"global_flags_clear", 32},
		{"global_flags_set", 32},
		{"critical_section_default_timeout", 32},
		{"de_commit_free_block_threshold", c.addressBits},
		{"de_commit_total_free_threshold", c.addressBits},
		{"lock_prefix_table", c.addressBits},
		{"maximum_allocation_size", c.addressBits},
		{"virtual_memory_threshold", c.addressBits},
	}
	if c.addressBits == 32 {
		fields = append(fields, field{"process_heap_flags", 32}, field{"process_affinity_mask", 32})
	} else {
		fields = append(fields, field{"process_affinity_mask", 64}, field{"process_heap_flags", 32})
	}
	fields = append(fields,
		field{"csd_version", 16},
		field{"dependent_load_flags", 16},
		field{"edit_list", c.addressBits},
		field{"security_cookie", c.addressBits},
		field{"se_handler_table", c.addressBits},
		field{"se_handler_count", c.addressBits},
		field{"guard_cf_check_function_pointer", c.addressBits},
		field{"guard_cf_dispatch_function_pointer", c.addressBits},
		field{"guard_cf_function_table", c.addressBits},
		field{"guard_cf_function_count", c.addressBits},
		field{"guard_flags", 32},
	)

	d.FieldStruct("load_config_table", func(d *decode.D) {
		d.FramedFn(bits, func(d *decode.D) {
			d.FieldU32("size")
			d.FieldU32("time_date_stamp", timestampMapper)
			for _, f := range fields {
				// each version of Windows has added fields at the end
				if d.BitsLeft() < int64(f.bits) {
					break
				}
				d.FieldU(f.name, f.bits, scalar.UintHex)
			}
			if d.NotEnd() {
				d.FieldRawLen("rest", d.BitsLeft())
			}
		})
	})
}

func decodeCLRHeader(d *decode.D, c *coff, _ directory, _ int64) {
	var metadata directory
	fieldDirectory := func(d *decode.D, name string) directory {
		var dir directory
		d.FieldStruct(name, func(d *decode.D) {
			dir.address = int64(d.FieldU32("virtual_address", scalar.UintHex))
			dir.size = int64(d.FieldU32("size"))
		})
		return dir
	}

	d.FieldStruct("clr_header", func(d *decode.D) {
		d.FieldU32("size")
		d.FieldU16("major_runtime_version")
		d.FieldU16("minor_runtime_version")
		metadata = fieldDirectory(d, "metadata")
		d.FieldStruct("flags", func(d *decode.D) {
			// 32 bit little endian flags
			d.FieldU3("unused0")
			d.FieldBool("native_entrypoint")
			d.FieldBool("strong_name_signed")
			d.FieldBool("il_library")
			d.FieldBool("32bit_required")
			d.FieldBool("il_only")
			d.FieldU7("unused1")
			d.FieldBool("track_debug_data")
			d.FieldU6("unused2")
			d.FieldBool("32bit_preferred")
			d.FieldU1("unused3")
			d.FieldU8("unused4")
		})
		d.FieldU32("entry_point_token", scalar.UintHex)
		fieldDirectory(d, "resources")
		fieldDirectory(d, "strong_name_signature")
		fieldDirectory(d, "code_manager_table")
		fieldDirectory(d, "vtable_fixups")
		fieldDirectory(d, "export_address_table_jumps")
		fieldDirectory(d, "managed_native_header")
	})

	c.atRVA(d, metadata.address, func(d *decode.D, end int64) {
		start := d.Pos()
		end = min(end, start+metadata.size*8)
		// protected files can have broken metadata
		if start+20*8 > end || string(d.PeekBytes(4)) != "BSJB" {
			return
		}
		d.FieldStruct("clr_metadata", func(d *decode.D) {
			d.FieldU32("signature", scalar.UintHex, scalar.UintSym("BSJB"))
			d.FieldU16("major_version")
			d.FieldU16("minor_version")
			d.FieldU32("reserved")
			versionLength := int64(d.FieldU32("version_length"))
			if d.Pos()+(versionLength+4)*8 > end {
				return
			}
			d.FieldUTF8NullFixedLen("version", int(versionLength))
			d.FieldU16("flags")
			numberOfStreams := d.FieldU16("number_of_streams")
			d.FieldArray("streams", func(d *decode.D) {
				for i := uint64(0); i < numberOfStreams && d.Pos()+12*8 <= end; i++ {
					d.FieldStruct("stream", func(d *decode.D) {
						offset := int64(d.FieldU32("offset", scalar.UintHex))
						size := int64(d.FieldU32("size"))
						nameStart := d.Pos()
						d.FieldUTF8Null("name")
						// name is padded to 4 bytes
						if n := (32 - (d.Pos()-nameStart)%32) % 32; n > 0 {
							d.FieldRawLen("padding", n)
						}
						if size > 0 && start+(offset+size)*8 <= end {
							d.SeekAbs(start+offset*8, func(d *decode.D) { d.FieldRawLen("data", size*8) })
						}
					})
				}
			})
		})
	})
}
