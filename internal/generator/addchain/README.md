# Addition chain cache

Each file in this directory is a gob-encoded `addchain.Program` for one fixed
exponent, named by the exponent in hexadecimal. `GetAddChain` (`addchain.go`)
loads the cache and only runs the [addchain](https://github.com/mmcloughlin/addchain)
search for exponents that are not cached. The generated `element_exp.go` files
are derived from these programs, so replacing a file and re-running the
generator (`cd internal/generator && go run main.go`) changes the emitted code.

Chains not listed below were produced by the addchain ensemble search.

## Imported chains

The chains below were imported from [additionchains.com](https://additionchains.com/LargeChains.html)
(Neill Clift's collection of short chains for cryptographic exponents; each
entry there ships the integer list and a verifier) using
`go run ./internal/generator/addchain/importchain`. Lengths are total
operations (squarings + multiplications). `sha256` is the prefix of the hash of
the downloaded integer list.

| exponent | used by | imported | previous | source | author | sha256 |
|---|---|---|---|---|---|---|
| `2fcd9602a41e…` | `ecc/bls12-377/fp.ExpByCbrtHelperQMinus7Div9` | 407 (369S+38M) | 443 | [BLS12-377 Fp cube-root helper](https://www.additionchains.com/LargeChains/Sequences/bls12-377-fp-cbrt2-407.txt) | Neill Clift with OpenAI Codex | `bc6735a79565a334` |
| `2fcd9602a41e…` | `ecc/bls12-377/fp.ExpByCbrtQPlus2Div9`, `ecc/bw6-761/fr.ExpByCbrtQPlus2Div9` | 407 (369S+38M) | 443 | [BLS12-377 Fp cube-root exponent](https://www.additionchains.com/LargeChains/Butterfly/bls12-377-fp-cbrt1-407-369S.txt) | Neill Clift with OpenAI Codex | `7c2a21c737b3ce48` |
| `35c748c2f8a2…` | `ecc/bls12-377/fp.ExpBySqrtExp`, `ecc/bw6-761/fr.ExpBySqrtExp` | 358 (328S+30M) | 386 | [BLS12-377 Fp Tonelli-Shanks helper](https://www.additionchains.com/LargeChains/Sequences/bls12-377-fp-sqrt-358.txt) | Neill Clift with OpenAI Codex | `1825578912335ec5` |
| `2130b436676b…` | `ecc/bls12-377/fr.ExpByCbrtQPlus2Div9` | 273 (245S+28M) | 291 | [BLS12-377 Fr cube-root exponent](https://www.additionchains.com/LargeChains/Butterfly/bls12-377-fr-cbrt-273-245S.txt) | Neill Clift with OpenAI Codex | `b8d8c9c9c27f3f12` |
| `12ab655e9a2c…` | `ecc/bls12-377/fr.ExpBySqrtExp` | 223 (203S+20M) | 242 | [BLS12-377 Fr Tonelli-Shanks helper](https://www.additionchains.com/LargeChains/Sequences/bls12-377-fr-sqrt-223.txt) | Neill Clift with OpenAI Codex | `0e31cc2f3d24bbfb` |
| `680447a8e5ff…` | `ecc/bls12-381/fp.ExpBySqrtPm3o4` | 413 (371S+42M) | 449 | [BLS12-381 Fp inverse-square-root helper](https://www.additionchains.com/LargeChains/Butterfly/bls12-381-fp-invsqrt-413.txt) | Neill Clift with OpenAI Codex | `6437bea89e460aff` |
| `680447a8e5ff…` | `ecc/bls12-381/fp.ExpBySqrtPp1o4` | 413 (369S+44M) | 449 | [BLS12-381 Fp square-root exponent](https://www.additionchains.com/LargeChains/Butterfly/bls12-381-fp-sqrt-413.txt) | Neill Clift with OpenAI Codex | `ec77560c6624d4c9` |
| `39f6d3a994ce…` | `ecc/bls12-381/fr.ExpBySqrtExp` | 243 (219S+24M) | 264 | [BLS12-381 Fr Tonelli-Shanks helper](https://www.additionchains.com/LargeChains/Sequences/bls12-381-fr-helper-243.txt) | Neill Clift with OpenAI Codex | `ad6b0d92a6a60e91` |
| `c19139cb84c6…` | `ecc/bn254/fp.ExpBySqrtPm3o4`, `ecc/grumpkin/fr.ExpBySqrtPm3o4` | 289 (248S+41M) | 301 | [BN254 Fp / Grumpkin Fr inverse-square-root helper](https://www.additionchains.com/LargeChains/Butterfly/bn254-fp-invsqrt-289.txt) | Neill Clift with OpenAI Codex | `6ad93d61e907eeaa` |
| `c19139cb84c6…` | `ecc/bn254/fp.ExpBySqrtPp1o4`, `ecc/grumpkin/fr.ExpBySqrtPp1o4` | 289 (249S+40M) | 300 | [BN254 Fp / Grumpkin Fr square-root exponent](https://www.additionchains.com/LargeChains/Butterfly/bn254-fp-sqrt-289-249S.txt) | Neill Clift with OpenAI Codex | `054f320da3291c98` |
| `183227397098…` | `ecc/bn254/fr.ExpBySqrtExp`, `ecc/grumpkin/fp.ExpBySqrtExp` | 257 (219S+38M) | 270 | [BN254 Fr / Grumpkin Fp Tonelli-Shanks helper](https://www.additionchains.com/LargeChains/Butterfly/bn254-fr-sqrt-257.txt) | Neill Clift with OpenAI Codex | `94ec4e4f282fd901` |
| `40a55d8d39bc…` | `ecc/bw6-761/fp.ExpByCbrt2QPlus1Div9` | 825 (742S+83M) | 885 | [BW6-761 Fp cube-root exponent](https://www.additionchains.com/LargeChains/Butterfly/bw6-761-fp-cbrt1-825-742S.txt) | Neill Clift with OpenAI Codex | `a9d1127ff4f3768b` |
| `2052aec69cde…` | `ecc/bw6-761/fp.ExpByCbrtHelperQMinus4Div9` | 824 (743S+81M) | 884 | [BW6-761 Fp cube-root helper](https://www.additionchains.com/LargeChains/Sequences/bw6-761-fp-cbrt2-824.txt) | Neill Clift with OpenAI Codex | `7024783ffab789e1` |
| `48ba093ee0f3…` | `ecc/bw6-761/fp.ExpBySqrtPm3o4` | 825 (745S+80M) | 883 | [BW6-761 Fp inverse-square-root helper](https://www.additionchains.com/LargeChains/Butterfly/bw6-761-fp-invsqrt-825-745S.txt) | Neill Clift with OpenAI Codex | `36ae756ea81b9103` |
| `48ba093ee0f3…` | `ecc/bw6-761/fp.ExpBySqrtPp1o4` | 825 (745S+80M) | 883 | [BW6-761 Fp square-root exponent](https://www.additionchains.com/LargeChains/Butterfly/bw6-761-fp-sqrt-825-745S.txt) | Neill Clift with OpenAI Codex | `0b4d17b87fae059d` |
| `1fffffffffff…` | `ecc/secp256k1/fr.ExpBySqrtExp` | 275 (246S+29M) | 285 | [secq256k1 Fp Tonelli-Shanks helper](https://www.additionchains.com/LargeChains/Butterfly/secq256k1-fp-sqrt-275-246S.txt) | Neill Clift with OpenAI Codex | `d844cfdba23f2fc1` |
| `555555555555…` | `ecc/stark-curve/fp.ExpByCbrt2q1o3` | 261 (250S+11M) | 266 | [Stark252 Fp inverse cube-power map](https://www.additionchains.com/LargeChains/ParameterChains/stark252-fp-inv3-261.txt) | Neill Clift’s Crouton and Codex | `3474dfeba7e6024d` |
| `54aaaaab…` | `field/koalabear.ExpByCbrt2q1o3` | 36 (30S+6M) | 37 | [KoalaBear cube root](https://www.additionchains.com/LargeChains/Sequences/koalabear-root3-36.txt) | Neill Clift (Crouton) | `bcdd075d5b1c2824` |

## Derived chains

The twisted Edwards subgroup checks raise to `(r-1)/4` or `(r-1)/8` where `r`
is the scalar field modulus of the host pairing curve. With `r-1 = 2^s·t` and
`h = (t-1)/2` (the Tonelli–Shanks helper exponent above), `(r-1)/2^k = (2h+1)·2^(s-k)`,
so the chain is the imported helper chain followed by `2h`, `2h+1` and `s-k`
doublings. Built from the entries above; no separate download.

| exponent | used by | derived | previous | from |
|---|---|---|---|---|
| `4aad957a68b2…` | `ecc/bls12-377/twistededwards.expByQuarticExp` | 270 (249S+21M) | 288 | BLS12-377 Fr helper (223) + 2 + 45 |
| `e7db4ea6533a…` | `ecc/bls12-381/twistededwards.expByOcticExp` | 274 (249S+25M) | 295 | BLS12-381 Fr helper (243) + 2 + 29 |
| `60c89ce5c263…` | `ecc/bn254/twistededwards.expByOcticExp` | 284 (245S+39M) | 297 | BN254 Fr helper (257) + 2 + 25 |
| `35c748c2f8a2…1180000000000` | `ecc/bw6-761/twistededwards.expByOcticExp` | 403 (372S+31M) | 431 | BLS12-377 Fp helper (358) + 2 + 43 |
