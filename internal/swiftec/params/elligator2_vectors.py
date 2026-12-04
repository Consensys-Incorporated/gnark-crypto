"""Print the affine test vectors for msg=b"abc" and application DST=b"reference".

The reference evaluates both cubics directly. For the isogenous case it maps
each point to the target before adding and clearing. Only parameter selection
and modular square roots are shared with the suite generator.
"""

import itertools
import re
from hashlib import sha256

from edwards import ROOT, ell2_model, route, sqrt


def expand_xmd(msg, tag, length):
    dst_prime = tag + bytes([len(tag)])
    b0 = sha256(bytes(64) + msg + length.to_bytes(2, "big") + bytes(1) + dst_prime).digest()
    previous = bytes(32)
    output = bytearray()
    for i in range(1, (length + 31) // 32 + 1):
        block = bytes(x ^ y for x, y in zip(b0, previous))
        previous = sha256(block + bytes([i]) + dst_prime).digest()
        output.extend(previous)
    return output[:length]


def vector(path):
    curve, package = path.parents[1].name, path.parent.name
    field = (path.parents[1] / "fr/element.go").read_text()
    p = int(re.search(r"q\[base10\] = (\d+)", field)[1])
    params = path.read_text()
    a, d, h = (int(re.search(r'curveParams\.' + key + r'\.SetString\("(-?\d+)"', params)[1])
               for key in ("A", "D", "Cofactor"))

    def inv(x):
        return pow(x, -1, p)

    k = 4 * inv(a - d) % p
    target_a, target_b = (a + d) * inv(2) % p, inv(k * k)
    (source_a, source_b), duals = route(target_a, target_b, p, ell2_model, max_depth=3)
    z = next(i for i in itertools.count(2) if pow(i, (p - 1) // 2, p) == p - 1)

    def add(left, right):
        if left is None:
            return right
        if right is None:
            return left
        x, y = left
        u, v = right
        if x == u and (v + y) % p == 0:
            return None
        if left == right:
            slope = (3*x*x + 2*target_a*x + target_b) * inv(2*y)
        else:
            slope = (v-y) * inv(u-x)
        nx = (slope*slope - target_a - x - u) % p
        return nx, (slope*(x-nx) - y) % p

    def map_to_target(u):
        def cubic(x):
            return (x**3 + source_a*x*x + source_b*x) % p

        den = (1 + z*u*u) % p
        x = -source_a * inv(den or 1) % p
        y = sqrt(cubic(x), p)
        first = y is not None
        if not first:
            x = (-x - source_a) % p
            y = sqrt(cubic(x), p)
        assert y is not None
        if y % 2 != first:
            y = -y % p
        for aa, bb, shift in duals:
            if x == 0:
                return None
            x, y = ((x*x + aa*x + bb)*inv(4*x) + shift) % p, ((x*x-bb)*y*inv(8*x*x)) % p
        assert (y*y - x*(x*x + target_a*x + target_b)) % p == 0
        return x, y

    length = (p.bit_length() + 7) // 8 + 16
    tag = f"gnark-crypto/Elligator2-v1/{curve}/{package}/reference".encode()
    uniform = expand_xmd(b"abc", tag, 2*length)
    u, v = (int.from_bytes(uniform[i:i+length], "big") % p for i in (0, length))
    point = add(map_to_target(u), map_to_target(v))
    for _ in range(h.bit_length()-1):
        point = add(point, point)
    x, y = point
    x, y = x * inv(y) % p, (k*x-1) * inv(k*x+1) % p
    assert (a*x*x + y*y - 1 - d*x*x*y*y) % p == 0
    return f"{curve}/{package}", format(x, "x"), format(y, "x")


if __name__ == "__main__":
    for path in sorted((ROOT/"ecc").glob("*/*/curve.go")):
        if path.parent.name in ("bandersnatch", "twistededwards"):
            print(*vector(path))
