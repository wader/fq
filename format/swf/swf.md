Supports uncompressed (FWS) and zlib compressed (CWS) files. For LZMA compressed (ZWS) files only the header is decoded.

### List tags

```sh
$ fq '.body.tags | map(.code) | count' file.swf
```

### Extract embedded binary data

```sh
$ fq '.body.tags[] | select(.code == "define_binary_data") | .data | tobytes' file.swf > data
```

### References
- https://open-flash.github.io/mirrors/swf-spec-19.pdf
