# generates test.wad
import struct

lumps = [
    (b"MAP01", b""),
    (b"THINGS", struct.pack("<5h", 32, -64, 90, 1, 7)),
    (b"DEMO", b'{"doom": 1}'),
    (b"TEXTURE1", b"\x01\x00\x00\x00"),
]
data = b""
directory = b""
for name, b in lumps:
    directory += struct.pack("<ii8s", 12 + len(data) if b else 0, len(b), name)
    data += b

with open("format/wad/testdata/test.wad", "wb") as f:
    f.write(struct.pack("<4sii", b"PWAD", len(lumps), 12 + len(data)) + data + directory)
