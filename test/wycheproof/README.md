# Wycheproof Test Vectors

`testvectors_v1/` holds test vectors of Project Wycheproof
(https://github.com/C2SP/wycheproof). They are made to break
implementations of cryptography: edge cases of the arithmetic, malformed
encodings, and inputs that only a careless check takes.

## Where They Are Used

`wycheproof_test.met` runs them against the crypto modules of `lib/std`:
`aesgcm`, `chacha20poly1305`, `hmac`, `hkdf`, `x25519`, `ed25519`, `p256`,
`p384`, `rsa` and `mlkem`.

`just test-lib` runs that test. It is skipped on wasm, which cannot read
the files.

## Revision

The files are from commit `c0cfeee0654850a5f407628a00381e6e685227cd` of
2026-11-29, unchanged. Only the files of algorithms that `lib/std` has are
here.

`LICENSE` is the license of Wycheproof from the same commit, the Apache
License 2.0.
