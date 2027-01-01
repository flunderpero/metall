import os
import struct
import subprocess
from pathlib import Path

from PIL import Image, ImageDraw

here = Path(__file__).resolve().parent
root = here.parents[2]
os.chdir(here)


def tiffcp(*args):
    subprocess.run(["tiffcp", *args], check=True)


def magick(*args):
    subprocess.run(["magick", *args], check=True)


def entry(tag, kind, values):
    formats = {3: "H", 4: "I", 5: "II"}
    data = b"".join(struct.pack("<" + formats[kind], *(v if kind == 5 else (v,))) for v in values)
    return tag, kind, len(values), data


def write_tiff(path, pixels, entries):
    """Write a little-endian file with one strip."""
    entries = sorted([*entries, entry(273, 4, [8]), entry(279, 4, [len(pixels)])])
    at = 8 + len(pixels) + len(pixels) % 2
    after = at + 2 + 12 * len(entries) + 4
    directory = struct.pack("<H", len(entries))
    rest = b""
    for tag, kind, count, data in entries:
        if len(data) > 4:
            directory += struct.pack("<HHII", tag, kind, count, after + len(rest))
            rest += data
        else:
            directory += struct.pack("<HHI", tag, kind, count) + data.ljust(4, b"\0")
    header = b"II*\0" + struct.pack("<I", at)
    Path(path).write_bytes(header + pixels + b"\0" * (len(pixels) % 2) + directory + b"\0\0\0\0" + rest)


def write_ycbcr(path, img, share_x, share_y, more=()):
    """Write YCbCr without compression, where a group of pixels shares its colors."""
    planes = [plane.load() for plane in img.convert("YCbCr").split()]
    width, height = img.size
    data = bytearray()
    for top in range(0, height, share_y):
        for left in range(0, width, share_x):
            for y in range(top, top + share_y):
                for x in range(left, left + share_x):
                    data.append(planes[0][min(x, width - 1), min(y, height - 1)])
            data.append(planes[1][left, top])
            data.append(planes[2][left, top])
    write_tiff(path, bytes(data), [
        entry(256, 3, [width]), entry(257, 3, [height]), entry(258, 3, [8, 8, 8]), entry(259, 3, [1]),
        entry(262, 3, [6]), entry(277, 3, [3]), entry(530, 3, [share_x, share_y]), *more])


photo = Image.open(root / "benchmarks/lang_comp/jpeg/photo.jpg").convert("RGB")
rgb = photo.resize((61, 43), Image.Resampling.LANCZOS)
rgb.save("rgb.tif", dpi=(100, 50))
tiffcp("-B", "-t", "-w", "32", "-l", "16", "-c", "lzw:2", "rgb.tif", "tiles-lzw.tif")
tiffcp("-p", "separate", "-r", "8", "-c", "zip:2", "rgb.tif", "planes-deflate.tif")
tiffcp("-f", "lsb2msb", "-r", "10", "-c", "packbits", "rgb.tif", "low-first-packbits.tif")
tiffcp("-f", "lsb2msb", "-r", "10", "-c", "lzw", "rgb.tif", "low-first-lzw.tif")
tiffcp("-r", "16", "-c", "jpeg:85", "rgb.tif", "jpeg-ycbcr.tif")
tiffcp("-r", "16", "-c", "jpeg:r:85", "rgb.tif", "jpeg-rgb.tif")
tiffcp("-t", "-w", "32", "-l", "32", "-c", "jpeg:85", "rgb.tif", "jpeg-tiles.tif")
tiffcp("-p", "separate", "-c", "jpeg:r:85", "rgb.tif", "jpeg-planes.tif")
write_ycbcr("ycbcr-1x1.tif", rgb, 1, 1)
write_ycbcr("ycbcr-2x1.tif", rgb, 2, 1)
write_ycbcr("ycbcr-2x2.tif", rgb, 2, 2)
write_ycbcr("ycbcr-4x4.tif", rgb, 4, 4)
write_ycbcr("ycbcr-range.tif", rgb, 2, 2, [
    entry(529, 5, [(2126, 10000), (7152, 10000), (722, 10000)]),
    entry(532, 5, [(16, 1), (235, 1), (128, 1), (240, 1), (128, 1), (240, 1)])])

magick("rgb.tif", "-set", "colorspace", "sRGB", "-depth", "16", "-blur", "0x0.7", "-compress", "none", "rgb-16.tif")
tiffcp("-L", "-c", "lzw:2", "rgb-16.tif", "rgb-16-lzw.tif")
magick("rgb-16.tif", "-endian", "MSB", "-interlace", "plane", "-define", "tiff:predictor=2",
       "-define", "tiff:rows-per-strip=8", "-compress", "zip", "rgb-16-planes.tif")
os.remove("rgb-16.tif")

cmyk = rgb.convert("CMYK")
black = rgb.convert("L").point(lambda v: 90 - v // 3)
cmyk = Image.merge("CMYK", [*cmyk.split()[:3], black])
cmyk.save("cmyk.tif", compression="tiff_lzw")
tiffcp("-p", "separate", "-c", "jpeg:85", "cmyk.tif", "cmyk-jpeg-planes.tif")
tiffcp("-r", "16", "-c", "jpeg:85", "cmyk.tif", "cmyk-jpeg.tif")

gradient = Image.linear_gradient("L").resize(rgb.size)
rgba = rgb.copy()
rgba.putalpha(gradient)
rgba.save("rgba.tif", compression="tiff_adobe_deflate")
tiffcp("-t", "-w", "32", "-l", "32", "-c", "jpeg:r:85", "rgba.tif", "rgba-jpeg-tiles.tif")
magick("rgba.tif", "-define", "tiff:alpha=associated", "-compress", "LZW", "rgba-associated.tif")
rgba.convert("LA").save("gray-alpha.tif", compression="packbits")

gray = rgb.convert("L")
gray.save("gray.tif", compression="tiff_lzw")
for bits in 2, 4:
    magick("gray.tif", "-depth", str(bits), "-compress", "LZW", f"gray-{bits}-bits.tif")
magick("gray.tif", "-define", "quantum:polarity=min-is-white", "-depth", "4", "-compress", "none",
       "gray-4-bits-inverted.tif")
rgb.quantize(200).save("palette.tif", compression="tiff_lzw")
for bits in 1, 4:
    magick("rgb.tif", "-colors", str(1 << bits), "-type", "Palette", "-depth", str(bits), "-compress", "LZW",
           f"palette-{bits}-bits.tif")

text = Image.new("1", (201, 57), 1)
draw = ImageDraw.Draw(text)
draw.text((6, 4), "Group 3 and Group 4\nare for black and white", fill=0)
draw.ellipse((120, 20, 190, 50), outline=0, width=3)
text.save("fax-runs.tif", compression="tiff_ccitt", dpi=(204, 98))
tiffcp("-c", "g3", "-r", "20", "fax-runs.tif", "fax-group-3.tif")
tiffcp("-c", "g3:2d", "-r", "20", "fax-runs.tif", "fax-group-3-2d.tif")
tiffcp("-c", "g3:2d:fill", "-f", "lsb2msb", "fax-runs.tif", "fax-group-3-fill.tif")
tiffcp("-c", "g4", "-r", "20", "fax-runs.tif", "fax-group-4.tif")
tiffcp("-c", "g4", "-t", "-w", "64", "-l", "32", "fax-runs.tif", "fax-group-4-tiles.tif")
text.save("bits.tif")

tiffcp("fax-group-4.tif", "gray-4-bits.tif", "jpeg-ycbcr.tif", "pages.tif")
