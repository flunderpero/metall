"""Make the samples in this directory from a photo of this repository.

Needs Pillow, Netpbm, ImageMagick and FFmpeg.
"""

import os
import subprocess

from PIL import Image

here = os.path.dirname(os.path.abspath(__file__))
photo = Image.open(os.path.join(here, "../../../benchmarks/lang_comp/jpeg/photo.jpg")).convert("RGB")
os.chdir(here)

# The width is not a multiple of 8, so the rows of a bitmap end within a byte.
bird = photo.crop((60, 170, 60 + 75 * 4, 170 + 53 * 4)).resize((43, 30))


def ppm(img):
    kind = b"P6" if img.mode == "RGB" else b"P5"
    return b"%s\n%d %d\n255\n" % (kind, *img.size) + img.tobytes()


def run(name, *command, data=ppm(bird)):
    out = subprocess.run(command, input=data, stdout=subprocess.PIPE, check=True).stdout
    with open(name, "wb") as f:
        f.write(out)
    return out


gray = ppm(bird.convert("L"))
bitmap = run("netpbm.pbm", "pamditherbw", "-dither8", data=gray)
bitmap = run("netpbm.pbm", "pamtopnm", data=bitmap)
run("netpbm-text.pbm", "pnmtopnm", "-plain", data=bitmap)
run("netpbm-max-31.pgm", "pamdepth", "31", data=gray)
run("netpbm-max-1023.pgm", "pamdepth", "1023", data=gray)
colors = run("netpbm-max-1023.ppm", "pamdepth", "1023")
run("netpbm-text-max-1023.ppm", "pnmtopnm", "-plain", data=colors)
colors = run("netpbm-max-100.ppm", "pamdepth", "100")
run("netpbm-text-max-100.ppm", "pnmtopnm", "-plain", data=colors)

run("imagemagick.pbm", "magick", "-", "-monochrome", "pbm:-")
run("imagemagick-text.pbm", "magick", "-", "-monochrome", "-compress", "none", "pbm:-")
run("imagemagick-comment.ppm", "magick", "-", "-set", "comment", "255 0 0", "ppm:-")
run("imagemagick-text.pgm", "magick", "-", "-colorspace", "gray", "-depth", "8", "-compress", "none", "pgm:-")
run("imagemagick-text-16.ppm", "magick", "-", "-depth", "16", "-compress", "none", "ppm:-")

ffmpeg = ["ffmpeg", "-v", "error", "-f", "image2pipe", "-c:v", "ppm", "-i", "-", "-f", "image2pipe"]
run("ffmpeg.pbm", *ffmpeg, "-c:v", "pbm", "-pix_fmt", "monow", "-")
run("ffmpeg-16.pgm", *ffmpeg, "-c:v", "pgm", "-pix_fmt", "gray16be", "-")
run("ffmpeg-16.ppm", *ffmpeg, "-c:v", "ppm", "-pix_fmt", "rgb48be", "-")
