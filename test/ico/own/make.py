"""Write the ICO samples. Run it in this directory. It needs Pillow, ImageMagick, FFmpeg and macOS."""

import os
import subprocess

from PIL import Image

page = Image.open("../../png/own/chrome.png").convert("RGB").resize((48, 48))
# The alpha grows from left to right.
glass = page.copy()
glass.putalpha(Image.linear_gradient("L").rotate(90).resize(page.size))
glass.save("glass.png")
# The left half is transparent.
half = page.quantize(9).convert("RGBA")
half.paste((0, 0, 0, 0), (0, 0, 24, 48))
half.save("half.png")

glass.save("pillow-png.ico", sizes=[(16, 16), (32, 32), (48, 48)])
glass.save("pillow-bmp.ico", sizes=[(16, 16), (32, 32), (48, 48)], bitmap_format="bmp")
page.save("pillow-24-bits.ico", sizes=[(24, 24)], bitmap_format="bmp")


def run(*args):
    subprocess.run(args, check=True)


run("magick", "half.png", "-define", "icon:auto-resize=48,32,16", "imagemagick.ico")
run("magick", "half.png", "-resize", "20x20", "-colors", "9", "imagemagick-colors.ico")
run("ffmpeg", "-v", "error", "-y", "-i", "glass.png", "-c:v", "bmp", "ffmpeg-bmp.ico")
run("ffmpeg", "-v", "error", "-y", "-i", "glass.png", "-c:v", "png", "ffmpeg-png.ico")
run("sips", "-s", "format", "ico", "half.png", "--out", "macos.ico")

os.remove("glass.png")
os.remove("half.png")
