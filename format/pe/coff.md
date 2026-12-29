Object file from a Windows compiler, usually `.obj` or `.o`. Isn't probed as it has no magic number, use `-d coff`.

### Symbols defined in the file

```sh
$ fq -d coff -r '.symbol_table[] | select(.storage_class == "external" and .section_number != "undefined") | .name | tovalue' file.obj
```

### Relocations of a section

```sh
$ fq -d coff '.sections[] | select(.name == ".text") | .relocations[] | {virtual_address, symbol_table_index, type}' file.obj
```

### References
- https://learn.microsoft.com/en-us/windows/win32/debug/pe-format
