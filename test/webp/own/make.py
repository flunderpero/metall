"""Make the samples in this directory from a photo of this repository.

Needs Pillow, cwebp, webpmux and an FFmpeg with libvpx.
"""

import os
import struct
import subprocess
import tempfile

from PIL import Image, ImageCms, ImageDraw

here = os.path.dirname(os.path.abspath(__file__))
photo = Image.open(os.path.join(here, "../../../benchmarks/lang_comp/jpeg/photo.jpg")).convert("RGB")
os.chdir(here)
temp = tempfile.TemporaryDirectory()
source = os.path.join(temp.name, "source.png")

bird = photo.crop((60, 170, 60 + 75 * 4, 170 + 53 * 4)).resize((75, 53))
circle = Image.new("L", bird.size, 0)
ImageDraw.Draw(circle).ellipse((5, 3, 70, 50), fill=255)
soft = Image.radial_gradient("L").resize(bird.size)


def cwebp(name, img, *options):
    img.save(source)
    subprocess.run(["cwebp", "-quiet", *options, source, "-o", name], check=True)


def libvpx(name, img, *options):
    """Put the first frame of a video into a WebP file."""
    img.save(source)
    video = os.path.join(temp.name, "video.ivf")
    subprocess.run(["ffmpeg", "-v", "error", "-y", "-i", source, "-frames:v", "1", "-pix_fmt", "yuv420p",
                    "-c:v", "libvpx", *options, video], check=True)
    with open(video, "rb") as f:
        data = f.read()
    size = struct.unpack("<I", data[32:36])[0]
    frame = data[44:44 + size] + b"\0" * (size % 2)
    chunk = b"VP8 " + struct.pack("<I", size) + frame
    with open(name, "wb") as f:
        f.write(b"RIFF" + struct.pack("<I", len(chunk) + 4) + b"WEBP" + chunk)


# Lossy.
cwebp("quality-0.webp", bird, "-q", "0")
cwebp("quality-60.webp", bird, "-q", "60")
cwebp("quality-100.webp", bird, "-q", "100")
cwebp("strong-filter.webp", bird, "-q", "20", "-f", "100", "-sharpness", "0")
for sharpness in (1, 4, 7):
    cwebp(f"filter-sharpness-{sharpness}.webp", bird, "-q", "20", "-f", "80", "-sharpness", str(sharpness))
cwebp("simple-filter.webp", bird, "-q", "20", "-f", "80", "-nostrong")
cwebp("no-filter.webp", bird, "-q", "20", "-f", "0")
cwebp("one-segment.webp", bird, "-q", "40", "-segments", "1", "-m", "0")
libvpx("libvpx.webp", bird, "-crf", "30", "-qmin", "30", "-qmax", "30")
libvpx("libvpx-8-parts.webp", photo.resize((150, 200)), "-crf", "50", "-qmin", "50", "-qmax", "50", "-slices", "8")
libvpx("libvpx-segments.webp", bird, "-error-resilient", "3", "-deadline", "realtime", "-cpu-used", "-6",
       "-b:v", "20k", "-minrate", "20k", "-maxrate", "20k", "-qmin", "20", "-qmax", "60", "-lag-in-frames", "0")
for profile in (1, 2, 3):
    libvpx(f"libvpx-profile-{profile}.webp", bird, "-crf", "50", "-qmin", "50", "-qmax", "50", "-profile:v", str(profile))
for width, height in ((1, 1), (1, 16), (16, 1), (2, 2), (15, 17), (16, 16), (17, 15), (33, 3)):
    cwebp(f"size-{width}x{height}.webp", bird.crop((30, 10, 30 + width, 10 + height)), "-q", "70")

# Lossy with alpha.
with_circle = bird.copy()
with_circle.putalpha(circle)
with_gradient = bird.copy()
with_gradient.putalpha(soft)
cwebp("alpha.webp", with_circle, "-q", "50")
cwebp("alpha-raw.webp", with_circle, "-q", "50", "-alpha_method", "0", "-alpha_filter", "none")
cwebp("alpha-gradient.webp", with_gradient, "-q", "50", "-alpha_filter", "best")
cwebp("alpha-fewer-levels.webp", with_gradient, "-q", "50", "-alpha_q", "20")

# Lossless.
cwebp("lossless-fast.webp", bird, "-lossless", "-z", "0")
cwebp("lossless.webp", bird, "-lossless", "-z", "6")
cwebp("lossless-slow.webp", bird, "-lossless", "-z", "9")
cwebp("lossless-near.webp", bird, "-near_lossless", "40")
cwebp("lossless-alpha.webp", with_gradient, "-lossless", "-z", "6", "-exact")
for colors in (1, 2, 4, 16, 17, 256):
    img = bird.quantize(colors, dither=Image.Dither.NONE).convert("RGB")
    cwebp(f"lossless-{colors}-colors.webp", img, "-lossless", "-z", "6")

# Metadata.
exif = Image.Exif()
exif[0x0112] = 6
exif[0x010E] = "a bird"
profile = ImageCms.ImageCmsProfile(ImageCms.createProfile("sRGB")).tobytes()
# The profile has the time of its creation. Without it the file is always the same.
profile = profile[:24] + bytes(12) + profile[36:]
bird.save("metadata.webp", quality=30, exif=exif, icc_profile=profile, xmp=b"<x:xmpmeta xmlns:x='adobe:ns:meta/'/>")

# Animations. All pixels are opaque or transparent, so every program gets the same result.
parts = []
frames = (
    # Width, height, left, top, dispose, blend, options
    (75, 53, 0, 0, 0, "-b", ("-q", "30")),
    (40, 30, 20, 10, 1, "+b", ("-lossless",)),
    (30, 20, 2, 30, 0, "-b", ("-lossless",)),
    (24, 24, 50, 28, 0, "+b", ("-q", "40", "-alpha_q", "100")),
)
for i, (width, height, left, top, dispose, blend, options) in enumerate(frames):
    img = with_circle.transpose(Image.Transpose(i % 2)).resize((width, height), Image.Resampling.NEAREST)
    name = os.path.join(temp.name, f"frame{i}.webp")
    cwebp(name, img, *options)
    parts += ["-frame", name, f"+100+{left}+{top}+{dispose}{blend}"]
subprocess.run(["webpmux", *parts, "-loop", "0", "-o", "animation.webp"], check=True, capture_output=True)
