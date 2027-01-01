"""Make the samples with a palette for each line from a photo of this repository.

No program of today writes these files, so this script builds them on its own.
Needs Pillow.
"""

import heapq
import os
import struct
from collections import Counter

from PIL import Image

here = os.path.dirname(os.path.abspath(__file__))
photo = Image.open(os.path.join(here, "../../../benchmarks/lang_comp/jpeg/photo.jpg")).convert("RGB")
os.chdir(here)
bird = photo.crop((60, 170, 60 + 75 * 4, 170 + 53 * 4)).resize((75, 53))

HAM = 0x800
HALF_BRITE = 0x80
LACE = 4


def chunk(name, data):
    return name + struct.pack(">I", len(data)) + data + b"\0" * (len(data) % 2)


def rows(img):
    """Return the colors of an RGB image row by row."""
    data = img.tobytes()
    colors = [tuple(data[i:i + 3]) for i in range(0, len(data), 3)]
    return [colors[i:i + img.width] for i in range(0, len(colors), img.width)]


def distance(a, b):
    return sum((x - y) ** 2 for x, y in zip(a, b))


def nearest(colors, color):
    return min(range(len(colors)), key=lambda i: distance(colors[i], color))


def palette_of(pixels, count, bits):
    """Return the colors for some pixels. Each channel has `bits` bits, repeated to fill 8 bits."""
    strip = Image.frombytes("RGB", (len(pixels), 1), b"".join(bytes(p) for p in pixels))
    found = rows(strip.quantize(count).convert("RGB"))[0]
    colors = sorted({tuple(v >> 4 << 4 | v >> 4 if bits == 4 else v for v in c) for c in found})
    return colors + [(0, 0, 0)] * (count - len(colors))


def rgb4(color):
    return struct.pack(">H", color[0] >> 4 << 8 | color[1] >> 4 << 4 | color[2] >> 4)


def pack(line):
    """Compress one row of one plane with ByteRun1."""
    out = b""
    at = 0
    while at < len(line):
        end = at + 1
        while end < len(line) and end - at < 128 and line[end] == line[at]:
            end += 1
        if end - at > 1:
            out += bytes([257 - (end - at), line[at]])
        else:
            while end < len(line) and end - at < 128 and line[end] != line[end - 1]:
                end += 1
            out += bytes([end - at - 1]) + line[at:end]
        at = end
    return out


def write(name, numbers, planes, modes, chunks, palette=None, body_first=False):
    """Write the numbers of the pixels as planes. `chunks` are the palettes."""
    width, height = len(numbers[0]), len(numbers)
    stride = (width + 15) // 16 * 2
    body = b""
    for line in numbers:
        for plane in range(planes):
            bits = "".join(str(n >> plane & 1) for n in line).ljust(stride * 8, "0")
            body += pack(int(bits, 2).to_bytes(stride, "big"))
    header = struct.pack(">HHhhBBBBHBBhh", width, height, 0, 0, planes, 0, 1, 0, 0, 1, 1, width, height)
    front = chunk(b"BMHD", header) + chunk(b"CAMG", struct.pack(">I", modes))
    if palette:
        front += chunk(b"CMAP", b"".join(bytes(c) for c in palette))
    pixels = chunk(b"BODY", body)
    data = b"ILBM" + front + (pixels + chunks if body_first else chunks + pixels)
    with open(name, "wb") as f:
        f.write(chunk(b"FORM", data))


def to_ham(pixels, colors):
    """Return the numbers of one row of a HAM picture with 6 planes."""
    color = colors[0]
    out = []
    for pixel in pixels:
        options = [(distance(c, pixel), i, c) for i, c in enumerate(colors)]
        for mode, channel in (1, 2), (2, 0), (3, 1):
            value = min(15, (pixel[channel] + 8) // 17)
            changed = tuple(value * 17 if i == channel else v for i, v in enumerate(color))
            options.append((distance(changed, pixel), mode << 4 | value, changed))
        _, number, color = min(options)
        out.append(number)
    return out


def huffman(data):
    """Compress the changes of a PCHG chunk. Return the tree and the bits."""
    heap = [(n, i, byte) for i, (byte, n) in enumerate(sorted(Counter(data).items()))]
    heapq.heapify(heap)
    number = 1000
    while len(heap) > 1:
        a, b = heapq.heappop(heap), heapq.heappop(heap)
        heapq.heappush(heap, (a[0] + b[0], number, (a[2], b[2])))
        number += 1
    codes = {}

    def words(node, code):
        # The root is the last word. The bit 0 goes to the word in front of it. The bit 1 goes back
        # by the offset in the word, or the word is already the byte.
        if not isinstance(node, tuple):
            codes[node] = code
            return [node | 0x100]
        zero, one = words(node[0], code + "0"), words(node[1], code + "1")
        if not isinstance(node[1], tuple):
            return zero + [node[1]]
        return one + zero + [-2 * (len(zero) + 1) & 0xFFFF]

    tree = b"".join(struct.pack(">H", w) for w in words(heap[0][2], ""))
    bits = "".join(codes[byte] for byte in data)
    bits += "0" * (-len(bits) % 32)
    return tree, int(bits, 2).to_bytes(len(bits) // 8, "big")


def pchg(palettes, is_short, is_packed=False):
    """Describe how the palette changes from line to line, starting with the second palette."""
    lines = list(zip(palettes, palettes[1:]))
    mask = ""
    body = b""
    total = 0
    for old, new in lines:
        changes = [(i, c) for i, c in enumerate(new) if c != old[i]]
        mask += "1" if changes else "0"
        total += len(changes)
        if changes and is_short:
            low = [(i, c) for i, c in changes if i < 16]
            body += bytes([len(low), len(changes) - len(low)])
            body += b"".join(struct.pack(">H", i % 16 << 12 | int.from_bytes(rgb4(c), "big")) for i, c in changes)
        elif changes:
            body += struct.pack(">H", len(changes))
            body += b"".join(struct.pack(">H", i) + bytes([0, c[0], c[2], c[1]]) for i, c in changes)
    mask += "0" * (-len(mask) % 32)
    data = int(mask, 2).to_bytes(len(mask) // 8, "big") + body
    out = struct.pack(">HHhHHHHHI", int(is_packed), 1 if is_short else 2, 1, len(lines), mask.count("1"), 0,
                      len(palettes[0]) - 1, 0, total)
    if is_packed:
        tree, bits = huffman(data)
        data = struct.pack(">II", len(tree), len(data)) + tree + bits
    return chunk(b"PCHG", out + data)


lines = rows(bird)
palettes = [palette_of(line, 16, 4) for line in lines]
numbers = [[nearest(colors, p) for p in line] for line, colors in zip(lines, palettes)]
all_colors = b"".join(rgb4(c) for colors in palettes for c in colors)
write("ctbl.iff", numbers, 4, 0, chunk(b"CTBL", all_colors), palettes[0])
write("beam.iff", numbers, 4, 0, chunk(b"BEAM", all_colors), palettes[0])
write("pchg-short.iff", numbers, 4, 0, pchg(palettes, True), palettes[0])
write("sham.iff", [to_ham(line, colors) for line, colors in zip(lines, palettes)], 6, HAM,
      chunk(b"SHAM", b"\0\0" + all_colors), palettes[0])

lines = rows(bird.crop((0, 0, 75, 52)))
palettes = [palette_of(a + b, 16, 4) for a, b in zip(lines[::2], lines[1::2])]
write("sham-laced.iff", [to_ham(line, palettes[y // 2]) for y, line in enumerate(lines)], 6, HAM | LACE,
      chunk(b"SHAM", b"\0\0" + b"".join(rgb4(c) for colors in palettes for c in colors)), palettes[0])

lines = rows(bird)
palettes = [palette_of(line, 32, 8) for line in lines]
numbers = [[nearest(colors, p) for p in line] for line, colors in zip(lines, palettes)]
write("pchg-long.iff", numbers, 5, 0, pchg(palettes, False), palettes[0])
write("pchg-packed.iff", numbers, 5, 0, pchg(palettes, False, is_packed=True), palettes[0])

palettes = [palette_of(line, 32, 4) for line in lines]
numbers = []
for line, colors in zip(lines, palettes):
    dark = [tuple((v >> 4 >> 1) * 17 for v in c) for c in colors]
    numbers.append([nearest(colors + dark, p) for p in line])
write("pchg-half-brite.iff", numbers, 6, HALF_BRITE, pchg(palettes, True), palettes[0])

# These are the lines of an Atari ST, and some programs only know this size. Few pixels have
# a color of their own, so that the file stays small.
small = bird.resize((40, 25)).resize((320, 200), Image.Resampling.NEAREST)
lines = rows(small)
palettes = [palette_of(line, 16, 4) for line in lines]
rast = b""
for y in reversed(range(0, 200, 8)):
    # The lowest bit of each channel is in front of the other three.
    values = [[v >> 4 >> 1 | (v >> 4 & 1) << 3 for v in c] for c in palettes[y]]
    rast += struct.pack(">H", y) + b"".join(struct.pack(">H", r << 8 | g << 4 | b) for r, g, b in values)
numbers = [[nearest(palettes[y // 8 * 8], p) for p in line] for y, line in enumerate(lines)]
write("rast.iff", numbers, 4, 0, chunk(b"RAST", rast), palettes[0], body_first=True)
