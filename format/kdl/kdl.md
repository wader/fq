KDL documents are decoded the way XML is: a node name is the key and its body is an object.

- `node` is `{"node": {}}`
- `node 1 "b"` is `{"node": {"#arg": [1, "b"]}}`
- `node key="value"` is `{"node": {"key": "value"}}`
- `node { child 1 }` is `{"node": {"#child": {"child": {"#arg": [1]}}}}`
- two children with the same name become an array, as repeated XML elements do
- `(type)node` and `(type)1` keep the annotation as `#type`

```sh
$ printf 'package name="hello" { dep "fq" }\n' | fq -d kdl
{
  "package": {
    "#child": {
      "dep": {
        "#arg": [
          "fq"
        ]
      }
    },
    "name": "hello"
  }
}
```
