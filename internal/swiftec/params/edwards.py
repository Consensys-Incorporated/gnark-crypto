"""Derive SwiftEC–Koshelev coefficients and Elligator2 isogenies from gnark's Edwards parameters."""
import itertools
import re
import subprocess
from collections import deque
from pathlib import Path
from string import Template

ROOT = Path(__file__).resolve().parents[3]


def sqrt(n, p):
    """Canonical Tonelli-Shanks square root, or None for a nonsquare."""
    n %= p
    if n == 0:
        return 0
    if pow(n, (p - 1) // 2, p) != 1:
        return None
    odd = p - 1
    while odd % 2 == 0:
        odd //= 2
    k = ((p - 1) // odd).bit_length() - 1
    z = 2
    while pow(z, (p - 1) // 2, p) == 1:
        z += 1
    c, t, x = pow(z, odd, p), pow(n, odd, p), pow(n, (odd + 1) // 2, p)
    while t != 1:
        v, i = t, 0
        while v != 1:
            v = v * v % p
            i += 1
        b = pow(c, 1 << (k - i - 1), p)
        x, c, k = x * b % p, b * b % p, i
        t = t * c % p
    return min(x, p - x)


def route(A, B, p, compatible, max_depth):
    queue = deque([(A, B, [])])
    seen = set()
    while queue:
        A, B, path = queue.popleft()
        if (A, B) in seen:
            continue
        seen.add((A, B))
        params = compatible(A, B, p)
        if params:
            return params, list(reversed(path))
        if len(path) == max_depth:
            continue
        roots = [0]
        rt = sqrt(A*A - 4*B, p)
        if rt is not None:
            roots += [(-A + s*rt)*pow(2, -1, p) % p for s in (-1, 1)]
        for r in roots:
            u, v = A+3*r, 3*r*r+2*A*r+B
            child = (-2*u % p, (u*u-4*v) % p)
            queue.append((*child, path+[(*child, r)]))
    raise ValueError("no compatible source within the search depth")


def ell2_model(A, B, p):
    # F.3 requires a Montgomery model and exactly one rational point of
    # order two. A=J/K and B=1/K² in the normalized long model.
    if A and sqrt(B, p) and sqrt(A*A - 4*B, p) is None:
        return A, B


def generate(path):
    curve, package = path.parent.parent.name, path.parent.name
    params = path.read_text()
    p = int(re.search(r'q\[base10\] = (\d+)', (path.parents[1]/'fr/element.go').read_text())[1])
    a, d, h = (int(re.search(r'curveParams\.' + key + r'\.SetString\("(-?\d+)"', params)[1])
               for key in ('A', 'D', 'Cofactor'))
    assert p % 3 == 1 and h > 0 and h & (h-1) == 0
    A, B = (a+d)*pow(2, -1, p) % p, ((a-d)*pow(4, -1, p))**2 % p
    shift = A * pow(3, -1, p) % p
    wa, wb = (B - 3*shift**2) % p, (2*shift**3 - B*shift) % p
    limbs = (p.bit_length()+63)//64

    def fr(n):
        mont = n * pow(2, 64*limbs, p) % p
        return "fr.Element{" + ", ".join(str((mont >> (64*i)) % 2**64) for i in range(limbs)) + "}"

    template = Path(__file__).with_suffix(".tmpl").read_text()
    args = dict(curve=curve, package=package, a=fr(wa), b=fr(wb), shift=fr(shift),
                mont=fr(4*pow(a-d, -1, p)), doubles=h.bit_length()-1,
                fourA=fr(4*wa), tScale=fr(pow(-2*sqrt(-3, p), -1, p)))
    out = path.with_name("swiftec.go")
    out.write_text(Template(template).substitute(args))
    subprocess.run(["gofmt", "-s", "-w", str(out)], check=True)

    (source_a, source_b), duals = route(A, B, p, ell2_model, max_depth=3)
    z = next(z for z in itertools.count(2) if pow(z, (p-1)//2, p) == p-1)
    target_k = fr(4*pow(a-d, -1, p))
    args.update(A=fr(source_a), B=fr(source_b), Z=fr(z), extraImport="", direct="")
    templates = Path(__file__).parent
    if not duals:
        assert sqrt(a, p) is not None and sqrt(d, p) is None
        args["constants"] = "var ell2K = " + target_k
        args["direct"] = Template((templates/"elligator2_direct.tmpl").read_text()).substitute(args)
    else:
        # The Bandersnatch-specific finish uses these duals in evaluation order.
        assert package == "bandersnatch"
        shift = source_a * pow(3, -1, p) % p
        args["extraImport"] = '"github.com/consensys/gnark-crypto/internal/swiftec"'
        args["constants"] = ("const ell2Doublings = " + str(h.bit_length()-1) +
                             "\nvar ell2Shift = " + fr(shift) +
                             "\nvar ell2ShortA = " + fr(source_b - 3*shift**2) +
                             "\nvar ell2TargetK = " + target_k +
                             "\nvar ell2Duals = []swiftec.Dual[fr.Element]{\n" +
                             "".join("{A:"+fr(aa)+", B:"+fr(bb)+", Shift:"+fr(r)+"},\n"
                                     for aa, bb, r in duals) + "}")
    out = path.with_name("elligator2.go")
    out.write_text(Template((templates/"elligator2.tmpl").read_text()).substitute(args))
    subprocess.run(["gofmt", "-s", "-w", str(out)], check=True)


if __name__ == "__main__":
    for family in ("twistededwards", "bandersnatch"):
        for path in sorted((ROOT/"ecc").glob("*/"+family+"/curve.go")):
            generate(path)
