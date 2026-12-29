Supports Windows and UEFI executables, DLLs and drivers, both PE32 and PE32+. Object files can be decoded with the `coff` format.

A relative virtual address (RVA) in a table is followed if it's stored in the file, so names and strings are part of the entry that refers to them. Tables whose address isn't in the file, common for packed executables, are skipped.

### Imported functions grouped by DLL

```sh
$ fq '[.import_table[] | select(.name) | {key: .name, value: [.functions[] | .name // .ordinal | values]}] | from_entries' file.exe
```

### Exported functions

```sh
$ fq -r '.export_table.functions[] | [.ordinal, .name, .forwarder] | @tsv' file.dll
```

### Version information

```sh
$ fq '[.. | select(.key? and .type? == "text" and .value?) | {(.key): .value}] | add' file.exe
```

### Extract manifest

```sh
$ fq -r '.. | .manifest? // empty | tovalue' file.exe
```

### Path and GUID of the PDB file with debug symbols

```sh
$ fq '.debug[].codeview | select(.) | {path, guid, age}' file.exe
```

### Extract signature, for example to look at it with OpenSSL

```sh
$ fq '.certificate_table[0].data | tobytes' file.exe | openssl pkcs7 -inform DER -print_certs
```

### References
- https://learn.microsoft.com/en-us/windows/win32/debug/pe-format
- https://learn.microsoft.com/en-us/windows/win32/menu/version-information
- https://bytepointer.com/articles/the_microsoft_rich_header.htm
