# Thumbnails and 720p previews with FFmpeg

This example links FFmpeg into a Metall program. It does two things with nearly every video format:

- It writes a keyframe as a JPEG image.
- It converts the video to an MP4 file with at most 720p that every browser can play.

It runs natively on macOS and Linux, and as wasm32 in Node and in the browser.

## Usage

```sh
just run in.mov out.jpg --at 12.5 --size 640   # The last keyframe up to 12.5 s
just run in.mov out.mp4                        # Convert the whole video
just run in.mov out.mp4 --for 10               # Convert for about 10 s, then stop
just serve                                     # A page that makes thumbnails in the browser
just test                                      # All tests, and `just test-wasm` for wasm
```

`just run-wasm` makes thumbnails and converts like `just run`, but it does not have `--for`.

The first build downloads the sources of FFmpeg and its libraries and compiles them. This takes a
few minutes and needs a C compiler, make, python3 and ninja. The wasm build and tests also need Node.

In Metall, these are the functions:

```metall
Thumbnail.extract(path, at, max_size, @a)    -- src/thumbnail.met
video.convert(from, to)                      -- src/video.met
video.convert_within(budget, from, to)       -- src/video.met
```

In JavaScript, `loadVideoTools` in `wasm/thumbnail.mts` returns the same three.

## Converting in steps

`convert_within` is made for phones, where the system can stop the program at any time. It converts 8
seconds of the video at a time and stores each piece as a file next to the new video. It returns
`None` if there is more to do. Call it again with the same paths, and it goes on from there. After a
kill, only the unfinished piece is lost.

- A started piece is always finished. So a call takes up to one piece longer than the budget.
- The original must not change in between. Only a different size is noticed.
- Only one call at a time can work on the same new file.
- On wasm, the pieces are only in memory. They are lost when the page is closed.

## What the new video looks like

| Property   | Value                                                               |
| ---------- | ------------------------------------------------------------------- |
| Size       | At most 1280x720, or 720x1280 for portrait. Nothing is enlarged.    |
| Pictures   | H.264, at most 60 per second, SDR, not interlaced                   |
| Sound      | AAC, stereo, 48 kHz, 160 kbit/s                                     |
| Bitrate    | At most about 5 Mbit/s for 720p at 30 fps, and 7.5 at 60 fps        |

The bitrate is set in `open_picture_encoder` in `src/video.met`. Increase `pieces_version` there
when you change how the new video looks. Otherwise an unfinished video gets pieces of both kinds.

## What does not work

- **SVG, JPEG XL and most camera raw files:** FFmpeg needs other libraries for them, or cannot read
  them at all.
- **HEIC photos:** They often consist of tiles, and the thumbnail shows only one of them.
- **Rotated photos:** The rotation in the EXIF data of an image is ignored. The rotation of a video
  works.
- **Transparency:** Transparent areas become black.
- **Color profiles:** Profiles that are embedded in an image are ignored.
- **Some TIFF files:** Files with tiles or with JPEG inside can become black, without an error.
- **Playlists:** `.m3u8` files work if their videos are on the disk. This FFmpeg has no network. A
  playlist can name any video on the disk, so do not run this on a server with files from strangers.

## Memory limits

A small file can claim a huge picture. These limits are at the top of `src/shim.c`:

| Constant            | Default     | What it limits                                        |
| ------------------- | ----------- | ----------------------------------------------------- |
| `max_video_pixels`  | 8192x8192   | The pictures of a video. 8K has half of that.         |
| `max_thread_pixels` | 2^27 pixels | The pictures of all threads together. 8K gets 4.      |
| `max_samples`       | 2^24        | The samples of all channels in one sound frame        |
| `max_alloc`         | 1 GB        | A single allocation of FFmpeg, not all of them        |

To change one, edit the number and build again. FFmpeg itself is not compiled again for this.

- For less memory on a phone, lower `max_thread_pixels` first. Large videos take longer then, but they
  still work. It must not be below `max_video_pixels`, or large videos fail.
- Single images have no constant. FFmpeg refuses them from 16256x16256 on. For a lower limit, return
  it instead of `INT_MAX` in `max_pixels`.
- A video above the limit usually fails with `picture_too_big`. Images, GIFs and some AVI files fail
  with `no_frame` or `no_video`, because FFmpeg does not say why it refused them.
- If a video starts small and grows beyond about 4K later, the large pictures are missing in the new
  video.

This is the most memory that some files needed on a Mac with 16 processors:

| File                   | Thumbnail | Conversion |
| ---------------------- | --------- | ---------- |
| Full HD, H.264         | 10 MB     | 130 MB     |
| 4K, H.264              | 26 MB     | 424 MB     |
| 8K, H.264              | 84 MB     | 467 MB     |
| 8K, HEVC with 10 bit   | 370 MB    | 1148 MB    |
| PNG with 16000x16000   | 758 MB    | 1160 MB    |

On wasm, Metall does not free its own memory yet. Load the module again after some thousand calls.

## License

This example has the license of Metall, see `LICENSE` in the root. The program that it builds also
contains the code of these projects. None of it is under the GPL.

| Project   | License                | What it does                                    |
| --------- | ---------------------- | ----------------------------------------------- |
| FFmpeg    | LGPL 2.1 or later      | Reads, decodes, scales and writes videos        |
| dav1d     | BSD, 2 clauses         | Decodes AV1                                     |
| OpenH264  | BSD, 2 clauses         | Encodes H.264                                   |
| zlib      | zlib                   | Unpacks data in many old formats                |
| bzip2     | bzip2, similar to BSD  | Unpacks data in Matroska files                  |
| wasi-libc | MIT, Apache 2.0, BSD   | The C library, only in the wasm module          |

The LGPL asks that everybody can use the program with their own version of FFmpeg. Here, you can
build it yourself: put your version and its checksum into `ffmpeg.justfile`, or change
`ffmpeg.patch`, and run `just build`. This works for every program whose source is open. A program
with closed source must offer another way, for example its object files.

Whoever ships the program must also ship the notices below and the text of the LGPL. It is the file
`COPYING.LGPLv2.1` in the source of FFmpeg.

H.264 and other formats can need a patent license. The licenses here do not include one.

### FFmpeg

```
Copyright (c) 2000-2026 the FFmpeg developers
```

This software uses code of FFmpeg (https://ffmpeg.org), licensed under the LGPL 2.1
(https://www.gnu.org/licenses/old-licenses/lgpl-2.1.html). `ffmpeg.justfile` names the source and
the settings, and `ffmpeg.patch` has our changes. Some files of FFmpeg have notices of their own.
They are in its source.

This software is based in part on the work of the Independent JPEG Group.

### dav1d

https://code.videolan.org/videolan/dav1d

```
Copyright © 2018-2025, VideoLAN and dav1d authors
All rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions are met:

1. Redistributions of source code must retain the above copyright notice, this
   list of conditions and the following disclaimer.

2. Redistributions in binary form must reproduce the above copyright notice,
   this list of conditions and the following disclaimer in the documentation
   and/or other materials provided with the distribution.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS" AND
ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT OWNER OR CONTRIBUTORS BE LIABLE FOR
ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES
(INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND
ON ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS
SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

### OpenH264

https://github.com/cisco/openh264

```
Copyright (c) 2013, Cisco Systems
All rights reserved.

Redistribution and use in source and binary forms, with or without modification,
are permitted provided that the following conditions are met:

* Redistributions of source code must retain the above copyright notice, this
  list of conditions and the following disclaimer.

* Redistributions in binary form must reproduce the above copyright notice, this
  list of conditions and the following disclaimer in the documentation and/or
  other materials provided with the distribution.

THIS SOFTWARE IS PROVIDED BY THE COPYRIGHT HOLDERS AND CONTRIBUTORS "AS IS" AND
ANY EXPRESS OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE ARE
DISCLAIMED. IN NO EVENT SHALL THE COPYRIGHT HOLDER OR CONTRIBUTORS BE LIABLE FOR
ANY DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL DAMAGES
(INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE GOODS OR SERVICES;
LOSS OF USE, DATA, OR PROFITS; OR BUSINESS INTERRUPTION) HOWEVER CAUSED AND ON
ANY THEORY OF LIABILITY, WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT
(INCLUDING NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS
SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.
```

### zlib

https://zlib.net

```
Copyright notice:

 (C) 1995-2026 Jean-loup Gailly and Mark Adler

  This software is provided 'as-is', without any express or implied
  warranty.  In no event will the authors be held liable for any damages
  arising from the use of this software.

  Permission is granted to anyone to use this software for any purpose,
  including commercial applications, and to alter it and redistribute it
  freely, subject to the following restrictions:

  1. The origin of this software must not be misrepresented; you must not
     claim that you wrote the original software. If you use this software
     in a product, an acknowledgment in the product documentation would be
     appreciated but is not required.
  2. Altered source versions must be plainly marked as such, and must not be
     misrepresented as being the original software.
  3. This notice may not be removed or altered from any source distribution.

  Jean-loup Gailly        Mark Adler
  jloup@gzip.org          madler@alumni.caltech.edu
```

### bzip2

https://sourceware.org/bzip2

```
This program, "bzip2", the associated library "libbzip2", and all
documentation, are copyright (C) 1996-2019 Julian R Seward.  All
rights reserved.

Redistribution and use in source and binary forms, with or without
modification, are permitted provided that the following conditions
are met:

1. Redistributions of source code must retain the above copyright
   notice, this list of conditions and the following disclaimer.

2. The origin of this software must not be misrepresented; you must
   not claim that you wrote the original software.  If you use this
   software in a product, an acknowledgment in the product
   documentation would be appreciated but is not required.

3. Altered source versions must be plainly marked as such, and must
   not be misrepresented as being the original software.

4. The name of the author may not be used to endorse or promote
   products derived from this software without specific prior written
   permission.

THIS SOFTWARE IS PROVIDED BY THE AUTHOR ``AS IS'' AND ANY EXPRESS
OR IMPLIED WARRANTIES, INCLUDING, BUT NOT LIMITED TO, THE IMPLIED
WARRANTIES OF MERCHANTABILITY AND FITNESS FOR A PARTICULAR PURPOSE
ARE DISCLAIMED.  IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR ANY
DIRECT, INDIRECT, INCIDENTAL, SPECIAL, EXEMPLARY, OR CONSEQUENTIAL
DAMAGES (INCLUDING, BUT NOT LIMITED TO, PROCUREMENT OF SUBSTITUTE
GOODS OR SERVICES; LOSS OF USE, DATA, OR PROFITS; OR BUSINESS
INTERRUPTION) HOWEVER CAUSED AND ON ANY THEORY OF LIABILITY,
WHETHER IN CONTRACT, STRICT LIABILITY, OR TORT (INCLUDING
NEGLIGENCE OR OTHERWISE) ARISING IN ANY WAY OUT OF THE USE OF THIS
SOFTWARE, EVEN IF ADVISED OF THE POSSIBILITY OF SUCH DAMAGE.

Julian Seward, jseward@acm.org
bzip2/libbzip2 version 1.0.8 of 13 July 2019
```

### wasi-libc

https://github.com/WebAssembly/wasi-libc

Most of it is musl. The licenses of the other parts are in its source.

```
Copyright © 2005-2020 Rich Felker, et al.

Permission is hereby granted, free of charge, to any person obtaining
a copy of this software and associated documentation files (the
"Software"), to deal in the Software without restriction, including
without limitation the rights to use, copy, modify, merge, publish,
distribute, sublicense, and/or sell copies of the Software, and to
permit persons to whom the Software is furnished to do so, subject to
the following conditions:

The above copyright notice and this permission notice shall be
included in all copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF
MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT.
IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY
CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT,
TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE
SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.
```
