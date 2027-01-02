#!/usr/bin/env python3
# Generate small invalid GVDB files to test that the decoder fails cleanly.
# These can't be made with the real dconf tools, valid files are made by
# generate.sh. Run from this directory: python3 generate_invalid.py
import struct


def db(items, blob):
    # header, hash table with one bucket and the items, then blob
    table_start = 24
    items_start = table_start + 8 + 4
    table_end = items_start + 24 * len(items)
    blob_start = (table_end + 7) // 8 * 8
    data = b"GVariant" + struct.pack("<IIII", 0, 0, table_start, table_end)
    data += struct.pack("<III", 5 << 27, 1, 0)
    for parent, key_start, key_size, typ, value_start, value_end in items:
        data += struct.pack(
            "<IIIHBBII", 0, parent, blob_start + key_start, key_size,
            ord(typ), 0, blob_start + value_start, blob_start + value_end)
    return data + b"\0" * (blob_start - len(data)) + blob


NO_PARENT = 0xFFFFFFFF

# two items that are each other's parent
with open("invalid_parent_loop.db", "wb") as f:
    f.write(db([(1, 0, 2, "L", 0, 0), (0, 2, 2, "L", 0, 0)], b"a/b/"))
