"""Compute the Edwards vectors using the affine composition phi(psi(u,v)).
See ePrint 2024/085 section 2. Cofactor clearing here uses Edwards doubling.
"""
import re
from edwards import ROOT, sqrt
from elligator2_vectors import expand_xmd


def vector(path):
    group = f"{path.parents[1].name}/{path.parent.name}"
    params = path.read_text()
    a, d, h = (int(re.search(r'curveParams\.' + key + r'\.SetString\("(-?\d+)"', params)[1])
               for key in ("A", "D", "Cofactor"))
    p = int(re.search(r"q\[base10\] = (\d+)", (path.parents[1]/"fr/element.go").read_text())[1])
    def inv(x):
        return pow(x, -1, p)
    width = (p.bit_length()+7)//8+16
    tag = f"gnark-crypto/SwiftEC-v1/Koshelev-v1/{group}/reference".encode()
    data = expand_xmd(b"abc", tag, 2*width+1)
    u, v = (int.from_bytes(data[i:i+width], "big") % p for i in (0,width))
    k = 4*inv(a-d) % p
    shift = (a+d)*inv(6) % p
    wa, wb = (inv(k*k)-3*shift**2)%p, (2*shift**3-shift*inv(k*k))%p
    def f(x):
        return (x**3+wa*x+wb)%p
    t = (u*u+4*wa)*inv(-2*sqrt(-3,p)*u)%p
    fy = (u*u-4*wa)*inv(2*u)%p
    gx = (v*v+f(t))*inv(-2*fy*v)%p
    gy = (v*v-f(t))*inv(2*v)%p
    assert (gy*gy+(3*t*t+4*wa)*gx*gx+f(t))%p==0
    s = (gy-t*gx)*inv(2*gx)%p
    for x in [(t+4*gx*gx)%p,(-t-s)%p,s]:
        y = sqrt(f(x),p)
        if y is not None:
            break
    if (y>p//2) != bool(data[-1]&1):
        y=-y%p
    x=(x-shift)%p
    x,y=x*inv(y)%p,(k*x-1)*inv(k*x+1)%p
    for _ in range(h.bit_length()-1):
        w=d*x*x*y*y%p
        x,y=2*x*y*inv(1+w)%p,(y*y-a*x*x)*inv(1-w)%p
    assert (a*x*x+y*y-1-d*x*x*y*y)%p==0
    return group, format(x,'x'), format(y,'x')


if __name__ == "__main__":
    for path in sorted((ROOT/"ecc").glob("*/*/curve.go")):
        if path.parent.name in ("bandersnatch","twistededwards"):
            print(*vector(path))
