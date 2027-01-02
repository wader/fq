### List lumps

```sh
$ fq -r '.lumps[] | [.name, .size] | @tsv' file.wad
```

### Extract a lump

```sh
$ fq '.lumps[] | select(.name == "PLAYPAL") | .data | tobytes' file.wad > playpal
```

### References
- https://doomwiki.org/wiki/WAD
