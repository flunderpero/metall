"""Make the samples with ImageMagick, FFmpeg, Netpbm and Pillow."""

import subprocess
import tempfile
from pathlib import Path

from PIL import Image

HERE = Path(__file__).parent
PHOTO = HERE / "../../../benchmarks/lang_comp/jpeg/photo.jpg"


def run(*args, out=None):
    data = subprocess.run([str(a) for a in args], check=True, capture_output=True).stdout
    if out:
        out.write_bytes(data)


with tempfile.TemporaryDirectory() as folder:
    tmp = Path(folder)
    photo = Image.open(PHOTO).convert("RGB").resize((61, 40))
    photo.save(tmp / "photo.png")
    photo.save(tmp / "photo.ppm")
    few = photo.quantize(100)
    few.save(tmp / "few.png")
    few.convert("RGB").save(tmp / "few.ppm")
    alpha = photo.convert("RGBA")
    alpha.putalpha(photo.convert("L"))
    alpha.save(tmp / "alpha.png")
    two = photo.convert("LA")
    two.putalpha(photo.getchannel("R"))

    run("magick", tmp / "photo.png", HERE / "imagemagick-rgb.tga")
    run("magick", tmp / "photo.png", "-compress", "rle", HERE / "imagemagick-rgb-rle.tga")
    run("magick", tmp / "alpha.png", HERE / "imagemagick-rgba.tga")
    run("magick", tmp / "few.png", HERE / "imagemagick-palette.tga")
    for name in ("bottom-left", "bottom-right", "top-right"):
        run("magick", tmp / "photo.png", "-orient", name, HERE / f"imagemagick-{name}.tga")

    for name, pixels in {"rgb15": "rgb555le", "rgb": "bgr24", "rgba": "bgra", "gray": "gray", "palette": "pal8"}.items():
        source = tmp / {"rgba": "alpha.png", "palette": "few.png"}.get(name, "photo.png")
        run("ffmpeg", "-v", "error", "-y", "-i", source, "-pix_fmt", pixels, HERE / f"ffmpeg-{name}.tga")

    run("pamtotga", "-rgb", tmp / "photo.ppm", out=HERE / "netpbm-rgb.tga")
    run("pamtotga", "-cmap", "-norle", tmp / "few.ppm", out=HERE / "netpbm-palette.tga")
    run("pamtotga", "-mono", tmp / "few.ppm", out=HERE / "netpbm-gray.tga")

    two.save(HERE / "pillow-gray-alpha.tga")
    two.save(HERE / "pillow-gray-alpha-rle.tga", rle=True)
    few.save(HERE / "pillow-palette.tga", rle=True)
