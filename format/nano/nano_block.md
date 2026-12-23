### Decode a state block file

A state block is 216 bytes: account, previous, representative, balance (128 bit, in raw, 1 XNO = 10^30 raw), link, signature and work. The block hash is not part of the serialization, it is computed as blake2b-256 over a 32 byte preamble ending in the state block type (6) followed by the account, previous, representative, balance and link fields.

```
$ fq -d nano_block dd block.bin
```

### Decode a state block from hex

```
$ echo '511ac43730543f18c07836bb2f61032b16eda46f10779ca0f330c9b663881060d09f8b74cc4907c1662bcd8f89e94844cec018cf914cb29ad1554efbb665ad3474a987c87532671d6a577658e125f7b7dcb8ba35eedc17c095fe49289723cadd000016c5a1bea0b3a90a833920e343c7a34e99771a5d7ac914385ff8cd1cee4b1aa1a3f9538450b86fad5c6d4cbb61779ed6bc13a2d697e79c3de6c579f09c93c54c837f568e6dce95f0bc1e6dc7a521c16aebaabbd846ab76520950e1b866b72bc0fc7197653071b9c27e7799ae8206db000d835b17ec31' | fq -R 'from_hex | nano_block'
```

### Get the block hash and account address

```
$ fq -d nano_block '{hash, account: (.account | tosym)}' block.bin
```

### References
- https://docs.nano.org/integration-guides/the-basics/#blocks-specifications
- https://github.com/nanocurrency/nano-node/blob/develop/nano/lib/blocks.cpp
