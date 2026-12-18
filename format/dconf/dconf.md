dconf databases are GVDB (GVariant database) files: hash tables of keys pointing
to GVariant serialized values, lists of child items or nested hash tables. This
includes user databases like `~/.config/dconf/user` and system databases compiled
with `dconf compile`, ex in `/etc/dconf/db`.

Each hash item has a synthetic `path` field with the full key, resolved by following
`parent` items. `hash_value` is validated against the hash of `path`. GVariant values
are fully decoded including alignment padding and framing offsets. Zero padding
between 4 or 8 byte aligned chunks in the file shows up as `gap` fields.

### Convert database to JSON object with full key paths and values

```
$ fq -d dconf torepr ~/.config/dconf/user
```

### Get one value

```
$ fq -d dconf 'torepr["/org/gnome/desktop/interface/color-scheme"]' ~/.config/dconf/user
```

### List locked keys in a compiled system database

```
$ fq -d dconf '.root.items[] | select(.path == ".locks") | .table.items[].path' /etc/dconf/db/local
```

### Show GVariant type of all values

```
$ fq -d dconf '.root.items[] | select(.type == "value") | {(.path): .value.type}' file
```

### Torepr value mapping

- Booleans, numbers and strings (including object paths and signatures) as JSON scalars
- Arrays and tuples as JSON arrays
- Dictionaries as JSON objects, non-string keys are converted to strings
- Maybe nothing as `null`, variants are unwrapped

### References

- https://gitlab.gnome.org/GNOME/dconf
- https://gitlab.gnome.org/GNOME/gvdb/-/blob/main/gvdb/gvdb-format.h
- https://docs.gtk.org/glib/struct.Variant.html
