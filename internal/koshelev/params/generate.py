"""Generate the square-b, high-2-adicity G1 suites from their field moduli."""
from itertools import count
from pathlib import Path
import re
import subprocess
from string import Template

ROOT = Path(__file__).resolve().parents[3]
TEMPLATE = Template(Path(__file__).with_name("g1.tmpl").read_text())
for curve, exponent in [("bls12-377", "ExpByCbrtQPlus2Div9"),
                        ("bls24-315", "ExpByCbrt2QPlus7Div27")]:
    dest = ROOT/"ecc"/curve
    p = int(re.search(r"q\[base10\] = (\d+)", (dest/"fp/element.go").read_text())[1])
    limbs = (p.bit_length()+63)//64
    order = 3 if p % 9 == 7 else 9
    assert p % 9 == 7 or p % 27 == 10
    # c is the first full-order element obtained from successive bases.
    for base in count(2):
        c = pow(base, (p-1)//order, p)
        if pow(c, order//3, p) != 1:
            break

    def element(x):
        x = (x << (64*limbs)) % p
        words = [str((x >> (64*i)) % 2**64) for i in range(limbs)]
        return "fp.Element{" + ", ".join(words) + "}"

    settings = dict(package=curve.replace("-", ""), curve=curve, c=element(c),
                    omega=element(pow(c, order//3, p)), exp=exponent, order=order,
                    adjustConst="", initAdjust="", nextAdjust="", correct="p.X=theta")
    if order == 9:
        settings.update(adjustConst="var koshelevCInverse = "+element(pow(c,-1,p)),
                        initAdjust="adjust:=fp.One()", correct="p.X.Mul(&theta,&adjust)",
                        nextAdjust="if i%3==2 {adjust.Mul(&adjust,&koshelevCInverse)}")
    out = dest/"koshelev_g1.go"
    out.write_text(TEMPLATE.substitute(settings))
    subprocess.run(["gofmt","-w",str(out)], check=True)
