"""Write the BMP samples. Run it in this directory. It needs Pillow, ImageMagick, FFmpeg, Netpbm and macOS."""

import os
import subprocess

from PIL import Image

page = Image.open("../../png/own/chrome.png").convert("RGB").resize((61, 38))
page.save("page.png")
# The alpha grows from left to right.
alpha = Image.linear_gradient("L").rotate(90).resize(page.size)
glass = page.copy()
glass.putalpha(alpha)
glass.save("glass.png")

page.save("pillow.bmp")
page.convert("L").save("pillow-gray.bmp")
page.convert("1").save("pillow-mono.bmp")
page.quantize(100).save("pillow-palette.bmp")
glass.save("pillow-alpha.bmp")


def run(*args):
    subprocess.run(args, check=True)


run("magick", "page.png", "imagemagick.bmp")
run("magick", "page.png", "-type", "palette", "-colors", "9", "BMP2:imagemagick-os2.bmp")
run("magick", "page.png", "-colors", "9", "-type", "palette", "-compress", "RLE", "BMP3:imagemagick-rle.bmp")
run("magick", "glass.png", "imagemagick-alpha.bmp")
run("magick", "glass.png", "-define", "bmp:subtype=ARGB4444", "imagemagick-4444.bmp")
run("magick", "glass.png", "-define", "bmp:subtype=ARGB1555", "imagemagick-1555.bmp")
run("magick", "page.png", "-define", "bmp:subtype=RGB565", "imagemagick-565.bmp")

for name, pixels in [("555", "rgb555le"), ("444", "rgb444le"), ("alpha", "bgra")]:
    run("ffmpeg", "-v", "error", "-y", "-i", "glass.png", "-pix_fmt", pixels, "-update", "1", f"ffmpeg-{name}.bmp")

run("sips", "-s", "format", "bmp", "page.png", "--out", "macos.bmp")
run("sips", "-s", "format", "bmp", "glass.png", "--out", "macos-alpha.bmp")

page.quantize(12).convert("RGB").save("page.ppm")
for name in ["windows", "os2"]:
    with open(f"netpbm-{name}.bmp", "wb") as out:
        subprocess.run(["ppmtobmp", f"-{name}", "page.ppm"], check=True, stdout=out)

for name in ["page.png", "glass.png", "page.ppm"]:
    os.remove(name)
