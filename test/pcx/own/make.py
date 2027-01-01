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
    for count in (2, 4, 8, 16, 256):
        few = photo.quantize(count)
        few.save(tmp / f"{count}.png")
        few.convert("RGB").save(tmp / f"{count}.ppm")

    run("magick", tmp / "photo.png", HERE / "imagemagick-rgb.pcx")
    run("magick", tmp / "photo.png", "-compress", "none", HERE / "imagemagick-rgb-raw.pcx")
    run("magick", tmp / "photo.png", "-alpha", "set", "-channel", "A", "-fx", "i/w", HERE / "imagemagick-rgba.pcx")
    run("magick", tmp / "256.png", HERE / "imagemagick-256.pcx")
    run("magick", tmp / "photo.png", "-monochrome", HERE / "imagemagick-mono.pcx")

    for name, pixels in {"rgb": "rgb24", "256": "pal8", "gray": "gray", "mono": "monob"}.items():
        source = tmp / ("256.png" if name == "256" else "photo.png")
        run("ffmpeg", "-v", "error", "-y", "-i", source, "-pix_fmt", pixels, HERE / f"ffmpeg-{name}.pcx")

    run("ppmtopcx", tmp / "2.ppm", out=HERE / "netpbm-2.pcx")
    for count in (4, 8, 16):
        run("ppmtopcx", tmp / f"{count}.ppm", out=HERE / f"netpbm-{count}-planes.pcx")
        run("ppmtopcx", "-packed", tmp / f"{count}.ppm", out=HERE / f"netpbm-{count}-packed.pcx")
    run("ppmtopcx", tmp / "256.ppm", out=HERE / "netpbm-256.pcx")
    run("ppmtopcx", "-24bit", tmp / "256.ppm", out=HERE / "netpbm-rgb.pcx")

    photo.quantize(256).save(HERE / "pillow-256.pcx")
    photo.convert("L").save(HERE / "pillow-gray.pcx")
    photo.convert("1").save(HERE / "pillow-mono.pcx")
    photo.save(HERE / "pillow-rgb.pcx")
