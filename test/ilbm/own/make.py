"""Make the samples in this directory from a photo of this repository.

Needs Pillow and the programs of Netpbm.
"""

import os
import subprocess
import tempfile

from PIL import Image, ImageDraw

here = os.path.dirname(os.path.abspath(__file__))
photo = Image.open(os.path.join(here, "../../../benchmarks/lang_comp/jpeg/photo.jpg")).convert("RGB")
os.chdir(here)
temp = tempfile.TemporaryDirectory()
source = os.path.join(temp.name, "source.ppm")
mask = os.path.join(temp.name, "mask.pbm")

bird = photo.crop((60, 170, 60 + 75 * 4, 170 + 53 * 4)).resize((75, 53))
circle = Image.new("1", bird.size, 1)
ImageDraw.Draw(circle).ellipse((5, 3, 70, 50), fill=0)
circle.save(mask)


def ppmtoilbm(name, colors, *options):
    img = bird.quantize(colors).convert("RGB") if colors else bird
    img.save(source)
    with open(name, "wb") as f:
        subprocess.run(["ppmtoilbm", *options, source], check=True, stdout=f, stderr=subprocess.DEVNULL)


ppmtoilbm("1-plane.iff", 2)
ppmtoilbm("4-planes.iff", 16, "-nocompress")
ppmtoilbm("5-planes.iff", 32, "-lace")
ppmtoilbm("8-planes.iff", 200, "-maxplanes", "8")
ppmtoilbm("24-planes.iff", 0, "-24force")
ppmtoilbm("ham6.iff", 0, "-ham6", "-floyd")
ppmtoilbm("ham8.iff", 0, "-ham8")
ppmtoilbm("mask.iff", 16, "-mmethod", "maskplane", "-maskfile", mask)
ppmtoilbm("mask-uncompressed.iff", 16, "-nocompress", "-mmethod", "maskplane", "-maskfile", mask)
ppmtoilbm("mask-24-planes.iff", 0, "-24force", "-mmethod", "maskplane", "-maskfile", mask)
