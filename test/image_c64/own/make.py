"""Make the samples in this directory from a photo of this repository.

Needs Pillow.
"""

import collections
import os

from PIL import Image

here = os.path.dirname(os.path.abspath(__file__))
photo = Image.open(os.path.join(here, "../../../benchmarks/lang_comp/jpeg/photo.jpg")).convert("RGB")
os.chdir(here)

colors = [
    0x000000, 0xFFFFFF, 0x68372B, 0x70A4B2, 0x6F3D86, 0x588D43, 0x352879, 0xB8C76F,
    0x6F4F25, 0x433900, 0x9A6759, 0x444444, 0x6C6C6C, 0x9AD284, 0x6C5EB5, 0x959595,
]
palette = Image.new("P", (1, 1))
palette.putpalette([(c >> shift) & 255 for c in colors for shift in (16, 8, 0)])
rgb = [((c >> 16) & 255, (c >> 8) & 255, c & 255) for c in colors]

pixels = photo.resize((160, 200)).quantize(palette=palette, dither=Image.Dither.NONE).load()
background = collections.Counter(pixels[x, y] for y in range(200) for x in range(160)).most_common(1)[0][0]
bitmap, screen, color_ram = bytearray(), bytearray(), bytearray()
for cell in range(1000):
    left, top = cell % 40 * 4, cell // 40 * 8
    rows = [[pixels[left + x, top + y] for x in range(4)] for y in range(8)]
    counts = collections.Counter(c for row in rows for c in row if c != background)
    usable = [background] + [c for c, _ in counts.most_common(3)]
    usable += [0] * (4 - len(usable))
    # The upper bits of the color memory do not exist in the machine, so files have anything there.
    screen.append(usable[1] << 4 | usable[2])
    color_ram.append(0xF0 | usable[3])
    for row in rows:
        byte = 0
        for c in row:
            distances = [sum((a - b) ** 2 for a, b in zip(rgb[c], rgb[u])) for u in usable]
            byte = byte << 2 | distances.index(min(distances))
        bitmap.append(byte)
picture = bytes(bitmap + screen + color_ram) + bytes([0xF0 | background])


def pack(data, escape, longest, count_first):
    out = bytearray()
    at = 0
    while at < len(data):
        count = 1
        while count < longest and data[at + count:at + count + 1] == data[at:at + 1]:
            count += 1
        if count > 3 or data[at] == escape:
            n = count & 255
            out += bytes([escape, n, data[at]] if count_first else [escape, data[at], n])
            at += count
        else:
            out.append(data[at])
            at += 1
    return bytes(out)


def write(name, data):
    with open(name, "wb") as f:
        f.write(data)


write("koala.koa", b"\x00\x60" + picture)
write("koala-packed.gg", b"\x00\x60" + pack(picture, 0xFE, 256, False))
rotation = b"\xff" + bytes(255)
write("amica-paint.ami", b"\x00\x40" + pack(picture + rotation, 0xC2, 255, True) + b"\xc2\x00")
