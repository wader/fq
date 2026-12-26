# generates test_fws.swf, test_cws.swf and test_zws.swf
import lzma
import struct
import zlib


def tag(code, data=b"", long=False):
    if long or len(data) >= 0x3F:
        return struct.pack("<HI", code << 6 | 0x3F, len(data)) + data
    return struct.pack("<H", code << 6 | len(data)) + data


def rect(nbits, *values):
    bits = f"{nbits:05b}" + "".join(f"{v & (1 << nbits) - 1:0{nbits}b}" for v in values)
    bits += "0" * (-len(bits) % 8)
    return int(bits, 2).to_bytes(len(bits) // 8, "big")


body = b"".join(
    [
        rect(15, 0, 11000, 0, 8000),
        struct.pack("<HH", 24 << 8, 1),  # frame rate, frame count
        tag(69, b"\x19\x00\x00\x00"),
        tag(77, b"<rdf/>\0"),
        tag(9, b"\xff\x80\x00"),
        tag(87, struct.pack("<HI", 1, 0) + b'{"a": 1}'),
        tag(39, struct.pack("<HH", 2, 1) + tag(43, b"start\0") + tag(1) + tag(0)),
        tag(76, struct.pack("<HH", 1, 0) + b"Main\0"),
        tag(82, b"\x01\x00\x00\x00", long=True),
        tag(1),
        tag(0),
    ]
)


def write(name, signature, data):
    with open(f"format/swf/testdata/{name}.swf", "wb") as f:
        f.write(signature + struct.pack("<BI", 14, 8 + len(body)) + data)


write("test_fws", b"FWS", body)
write("test_cws", b"CWS", zlib.compress(body))
# .lzma is properties (5 bytes), uncompressed size (8 bytes) and then the data
lz = lzma.compress(body, format=lzma.FORMAT_ALONE)
write("test_zws", b"ZWS", struct.pack("<I", len(lz) - 13) + lz[:5] + lz[13:])
