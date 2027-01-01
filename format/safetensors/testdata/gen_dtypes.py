# Writes dtypes.safetensors with struct, so the float8 values are exact bytes
# and torch is not needed. The float8 values:
# e4m3: 0x00 0, 0x38 1, 0xb8 -1, 0x01 2^-9 (smallest), 0x7e 448 (largest), 0x7f NaN
# e5m2: 0x00 0, 0x3c 1, 0xc0 -2, 0x01 2^-16 (smallest), 0x7b 57344 (largest), 0x7c inf
import json
import struct

tensors = [
    ("u16", "U16", [3], struct.pack("<3H", 0, 1, 0xFFFF)),
    ("u32", "U32", [2], struct.pack("<2I", 1, 0xFFFFFFFF)),
    ("u64", "U64", [2], struct.pack("<2Q", 1, 0xFFFFFFFFFFFFFFFF)),
    ("f8_e4m3", "F8_E4M3", [2, 3], bytes([0x00, 0x38, 0xB8, 0x01, 0x7E, 0x7F])),
    ("f8_e5m2", "F8_E5M2", [6], bytes([0x00, 0x3C, 0xC0, 0x01, 0x7B, 0x7C])),
    ("scalar", "F32", [], struct.pack("<f", 2.5)),
]

header = {}
data = b""
for name, dtype, shape, raw in tensors:
    header[name] = {"dtype": dtype, "shape": shape, "data_offsets": [len(data), len(data) + len(raw)]}
    data += raw

header_json = json.dumps(header, separators=(",", ":")).encode()
# like safetensors, pad the header with spaces so the data is 8 byte aligned
header_json += b" " * (-len(header_json) % 8)

with open("format/safetensors/testdata/dtypes.safetensors", "wb") as f:
    f.write(struct.pack("<Q", len(header_json)) + header_json + data)
