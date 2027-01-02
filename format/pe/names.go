package pe

import (
	"github.com/wader/fq/pkg/scalar"
)

const (
	machineI386  = 0x14c
	machineARMNT = 0x1c4
	machineAMD64 = 0x8664
	machineARM64 = 0xaa64
)

var machineNames = scalar.UintMapSymStr{
	0x0:          "unknown",
	machineI386:  "i386",
	0x166:        "r4000",
	0x169:        "wcemipsv2",
	0x184:        "alpha",
	0x1a2:        "sh3",
	0x1a3:        "sh3dsp",
	0x1a6:        "sh4",
	0x1a8:        "sh5",
	0x1c0:        "arm",
	0x1c2:        "thumb",
	machineARMNT: "armnt",
	0x1d3:        "am33",
	0x1f0:        "powerpc",
	0x1f1:        "powerpcfp",
	0x200:        "ia64",
	0x266:        "mips16",
	0x284:        "alpha64",
	0x366:        "mipsfpu",
	0x466:        "mipsfpu16",
	0xebc:        "ebc",
	0x5032:       "riscv32",
	0x5064:       "riscv64",
	0x5128:       "riscv128",
	0x6232:       "loongarch32",
	0x6264:       "loongarch64",
	machineAMD64: "amd64",
	0x9041:       "m32r",
	0xa641:       "arm64ec",
	0xa64e:       "arm64x",
	machineARM64: "arm64",
}

var subsystemNames = scalar.UintMapSymStr{
	0:  "unknown",
	1:  "native",
	2:  "windows_gui",
	3:  "windows_cui",
	5:  "os2_cui",
	7:  "posix_cui",
	8:  "native_windows",
	9:  "windows_ce_gui",
	10: "efi_application",
	11: "efi_boot_service_driver",
	12: "efi_runtime_driver",
	13: "efi_rom",
	14: "xbox",
	16: "windows_boot_application",
}

var sectionAlignNames = scalar.UintMapSymStr{
	1:  "1bytes",
	2:  "2bytes",
	3:  "4bytes",
	4:  "8bytes",
	5:  "16bytes",
	6:  "32bytes",
	7:  "64bytes",
	8:  "128bytes",
	9:  "256bytes",
	10: "512bytes",
	11: "1024bytes",
	12: "2048bytes",
	13: "4096bytes",
	14: "8192bytes",
}

var symbolSectionNames = scalar.SintMapSymStr{
	0:  "undefined",
	-1: "absolute",
	-2: "debug",
}

var symbolClassNames = scalar.UintMapSymStr{
	0:                       "null",
	1:                       "automatic",
	symbolClassExternal:     "external",
	symbolClassStatic:       "static",
	4:                       "register",
	5:                       "external_def",
	6:                       "label",
	7:                       "undefined_label",
	8:                       "member_of_struct",
	9:                       "argument",
	10:                      "struct_tag",
	11:                      "member_of_union",
	12:                      "union_tag",
	13:                      "type_definition",
	14:                      "undefined_static",
	15:                      "enum_tag",
	16:                      "member_of_enum",
	17:                      "register_param",
	18:                      "bit_field",
	100:                     "block",
	symbolClassFunction:     "function",
	102:                     "end_of_struct",
	symbolClassFile:         "file",
	104:                     "section",
	symbolClassWeakExternal: "weak_external",
	107:                     "clr_token",
	0xff:                    "end_of_function",
}

var symbolBaseTypeNames = scalar.UintMapSymStr{
	0:  "null",
	1:  "void",
	2:  "char",
	3:  "short",
	4:  "int",
	5:  "long",
	6:  "float",
	7:  "double",
	8:  "struct",
	9:  "union",
	10: "enum",
	11: "moe",
	12: "byte",
	13: "word",
	14: "uint",
	15: "dword",
}

var symbolComplexTypeNames = scalar.UintMapSymStr{
	0:                         "null",
	1:                         "pointer",
	symbolComplexTypeFunction: "function",
	3:                         "array",
}

var weakExternalNames = scalar.UintMapSymStr{
	1: "search_nolibrary",
	2: "search_library",
	3: "search_alias",
	4: "anti_dependency",
}

var comdatSelectionNames = scalar.UintMapSymStr{
	1: "noduplicates",
	2: "any",
	3: "same_size",
	4: "exact_match",
	5: "associative",
	6: "largest",
}

const certificateTypePKCSSignedData = 2

var certificateRevisionNames = scalar.UintMapSymStr{
	0x100: "1.0",
	0x200: "2.0",
}

var certificateTypeNames = scalar.UintMapSymStr{
	1:                             "x509",
	certificateTypePKCSSignedData: "pkcs_signed_data",
	3:                             "reserved",
	4:                             "ts_stack_signed",
}

// 5, 7, 8 and 9 have a different meaning for each machine
var baseRelocationTypeNames = map[uint64]string{
	0:  "absolute",
	1:  "high",
	2:  "low",
	3:  "highlow",
	4:  "highadj",
	5:  "machine_specific_5",
	7:  "machine_specific_7",
	8:  "machine_specific_8",
	9:  "machine_specific_9",
	10: "dir64",
}

const debugTypeCodeView = 2

var debugTypeNames = scalar.UintMapSymStr{
	0:                 "unknown",
	1:                 "coff",
	debugTypeCodeView: "codeview",
	3:                 "fpo",
	4:                 "misc",
	5:                 "exception",
	6:                 "fixup",
	7:                 "omap_to_src",
	8:                 "omap_from_src",
	9:                 "borland",
	10:                "reserved10",
	11:                "clsid",
	12:                "vc_feature",
	13:                "pogo",
	14:                "iltcg",
	15:                "mpx",
	16:                "repro",
	17:                "embedded_portable_pdb",
	19:                "pdb_checksum",
	20:                "ex_dllcharacteristics",
}

var versionFileOSNames = scalar.UintMapSymStr{
	0x00000: "unknown",
	0x00001: "windows16",
	0x00004: "windows32",
	0x10000: "dos",
	0x10001: "dos_windows16",
	0x10004: "dos_windows32",
	0x20000: "os216",
	0x30000: "os232",
	0x40000: "nt",
	0x40004: "nt_windows32",
}

var versionFileTypeNames = scalar.UintMapSymStr{
	0: "unknown",
	1: "app",
	2: "dll",
	3: "drv",
	4: "font",
	5: "vxd",
	7: "static_lib",
}

var relocationTypeNames = map[uint64]scalar.UintMapSymStr{
	machineI386: {
		0x0:  "absolute",
		0x1:  "dir16",
		0x2:  "rel16",
		0x6:  "dir32",
		0x7:  "dir32nb",
		0x9:  "seg12",
		0xa:  "section",
		0xb:  "secrel",
		0xc:  "token",
		0xd:  "secrel7",
		0x14: "rel32",
	},
	machineAMD64: {
		0x0:  "absolute",
		0x1:  "addr64",
		0x2:  "addr32",
		0x3:  "addr32nb",
		0x4:  "rel32",
		0x5:  "rel32_1",
		0x6:  "rel32_2",
		0x7:  "rel32_3",
		0x8:  "rel32_4",
		0x9:  "rel32_5",
		0xa:  "section",
		0xb:  "secrel",
		0xc:  "secrel7",
		0xd:  "token",
		0xe:  "srel32",
		0xf:  "pair",
		0x10: "sspan32",
	},
	machineARM64: {
		0x0:  "absolute",
		0x1:  "addr32",
		0x2:  "addr32nb",
		0x3:  "branch26",
		0x4:  "pagebase_rel21",
		0x5:  "rel21",
		0x6:  "pageoffset_12a",
		0x7:  "pageoffset_12l",
		0x8:  "secrel",
		0x9:  "secrel_low12a",
		0xa:  "secrel_high12a",
		0xb:  "secrel_low12l",
		0xc:  "token",
		0xd:  "section",
		0xe:  "addr64",
		0xf:  "branch19",
		0x10: "branch14",
		0x11: "rel32",
	},
	machineARMNT: {
		0x0:  "absolute",
		0x1:  "addr32",
		0x2:  "addr32nb",
		0x3:  "branch24",
		0x4:  "branch11",
		0xa:  "rel32",
		0xe:  "section",
		0xf:  "secrel",
		0x10: "mov32",
		0x11: "thumb_mov32",
		0x12: "thumb_branch20",
		0x14: "thumb_branch24",
		0x15: "thumb_blx23",
		0x16: "pair",
	},
}
