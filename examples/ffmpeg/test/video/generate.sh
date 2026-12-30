#!/usr/bin/env bash
# Generate the videos in this directory with the `ffmpeg` in $PATH.
#
#   ./generate.sh              generate all videos
#   ./generate.sh vp9.webm     generate only the given ones
#
# Every video is red for one second, green for one second and blue for one
# second, with a white box in the top left corner. It has a keyframe at the
# start of every second. src/check_videos.met relies on this.
#
# The videos that this ffmpeg cannot generate are in found/.
set -uo pipefail
cd "$(dirname "$0")"

only=("$@")
failed=()

# The AV1 encoder prints its settings otherwise.
export SVT_LOG=1

wanted() {
    [[ ${#only[@]} -eq 0 || " ${only[*]} " == *" $1 "* ]]
}

# Write one video. The options are those of `video`.
encode() {
    local file="$1" size="$2" rate="$3"
    shift 3
    local source="color=red:s=$size:r=$rate:d=1[r];color=0x00C000:s=$size:r=$rate:d=1[g];color=blue:s=$size:r=$rate:d=1[b]"
    source="$source;[r][g][b]concat=n=3,drawbox=w=iw/4:h=ih/4:color=white:t=fill"
    ffmpeg -hide_banner -loglevel error -nostdin -y \
        -f lavfi -i "$source" -f lavfi -i "sine=d=3" -map 0 \
        -g "$rate" -force_key_frames "expr:gte(t,n_forced)" \
        -fflags +bitexact -flags:v +bitexact "$@" "$file"
}

fail() {
    echo "FAILED: $1"
    rm -f "$1"
    failed+=("$1")
}

# Generate one video.
#
#   video <file> <size> <frames per second> <ffmpeg options>...
video() {
    if wanted "$1"; then
        encode "$@" || fail "$1"
    fi
}

x264=(-c:v libx264 -pix_fmt yuv420p -preset veryslow -crf 30)
x265=(-c:v libx265 -pix_fmt yuv420p -x265-params "log-level=none:keyint=10:min-keyint=10")
av1=(-c:v libsvtav1 -pix_fmt yuv420p -preset 8 -crf 45 -svtav1-params "keyint=10")
sine=(-map 1)

# The usual codecs in their usual formats.
video h264.mp4 128x96 10 "${sine[@]}" "${x264[@]}" -c:a aac -b:a 32k
video h264_fragmented.mp4 128x96 10 "${x264[@]}" -movflags +frag_keyframe+empty_moov
video h264.mov 128x96 10 "${x264[@]}"
video h264.mkv 128x96 10 "${x264[@]}"
video h264.avi 128x96 10 "${x264[@]}" -bf 0
video h264.flv 128x96 10 "${x264[@]}"
video h264.f4v 128x96 10 "${x264[@]}"
video h264.3gp 128x96 10 "${x264[@]}"
video h264.3g2 128x96 10 "${x264[@]}"
video h264.ts 128x96 25 "${sine[@]}" "${x264[@]}" -c:a mp2 -b:a 32k
video h264.m2ts 128x96 25 "${x264[@]}"
video h264.wtv 128x96 25 "${x264[@]}"
video h264.nut 128x96 10 "${x264[@]}"
video h264.h264 128x96 10 "${x264[@]}"
video h264.ismv 128x96 10 "${x264[@]}"
video h264.m3u8 128x96 25 "${x264[@]}" -hls_time 1 -hls_segment_filename h264_playlist.ts -hls_flags single_file -hls_playlist_type vod
video h264_10bit.mkv 128x96 10 "${x264[@]}" -pix_fmt yuv420p10le
video h264_444.mkv 128x96 10 "${x264[@]}" -pix_fmt yuv444p
video h264_rgb.mkv 128x96 10 -c:v libx264rgb -crf 30
video h264_interlaced.ts 128x96 25 "${x264[@]}" -flags:v +ildct+ilme+bitexact
video hevc.mp4 128x96 10 "${x265[@]}" -tag:v hvc1
video hevc.mov 128x96 10 "${x265[@]}" -tag:v hvc1
video hevc.mkv 128x96 10 "${x265[@]}"
video hevc.ts 128x96 25 "${x265[@]}" -x265-params "log-level=none:keyint=25:min-keyint=25"
video hevc.hevc 128x96 10 "${x265[@]}"
video hevc_10bit.mkv 128x96 10 "${x265[@]}" -pix_fmt yuv420p10le
video av1.mp4 128x96 10 "${av1[@]}"
video av1.webm 128x96 10 "${av1[@]}"
video av1.mkv 128x96 10 "${av1[@]}"
video av1.ivf 128x96 10 "${av1[@]}"
video av1.obu 128x96 25 "${av1[@]}" -svtav1-params "keyint=25"
video av1.avif 128x96 10 "${av1[@]}"
video vp8.webm 128x96 10 -c:v libvpx -b:v 50k
video vp8.ogv 128x96 10 -c:v libvpx -b:v 50k
video vp8.ivf 128x96 10 -c:v libvpx -b:v 50k
video vp9.webm 128x96 10 -c:v libvpx-vp9 -b:v 50k
video vp9.mp4 128x96 10 -c:v libvpx-vp9 -b:v 50k
video vp9_10bit.webm 128x96 10 -c:v libvpx-vp9 -b:v 50k -pix_fmt yuv420p10le
video vp9_alpha.webm 128x96 10 -c:v libvpx-vp9 -b:v 50k -pix_fmt yuva420p

# MPEG and the codecs of discs, television and phones.
video mpeg1.mpg 128x96 25 -c:v mpeg1video -q:v 5
video mpeg1.m1v 128x96 25 -c:v mpeg1video -q:v 5
video mpeg1.vcd.mpg 352x288 25 -c:v mpeg1video -q:v 10 -f vcd
video mpeg2.mpg 128x96 25 -c:v mpeg2video -q:v 5 -bf 2 -f svcd
video mpeg2.vob 128x96 25 -c:v mpeg2video -q:v 5 -bf 2
video mpeg2.ts 128x96 25 -c:v mpeg2video -q:v 5 -bf 2
video mpeg2.m2v 128x96 25 -c:v mpeg2video -q:v 5 -bf 2
video mpeg2.mxf 128x96 25 -c:v mpeg2video -q:v 5 -bf 2
video mpeg2.gxf 720x576 25 -c:v mpeg2video -q:v 31 -pix_fmt yuv420p
video mpeg4.mp4 128x96 10 -c:v mpeg4 -q:v 5 -bf 2
video mpeg4_xvid.avi 128x96 10 -c:v mpeg4 -q:v 5 -bf 2 -tag:v XVID
video mpeg4.m4v 128x96 10 -c:v mpeg4 -q:v 5 -f m4v
video mpeg4.3gp 128x96 10 -c:v mpeg4 -q:v 5
video h261.h261 176x144 25 -c:v h261 -q:v 5
video h261.mkv 176x144 25 -c:v h261 -q:v 5
video h263.3gp 176x144 10 -c:v h263 -q:v 5
video h263.h263 176x144 25 -c:v h263 -q:v 5
video h263p.mov 128x96 10 -c:v h263p -q:v 5

# Windows Media, RealVideo and Flash.
video msmpeg4v2.avi 128x96 10 -c:v msmpeg4v2 -q:v 5
video msmpeg4v3.avi 128x96 10 -c:v msmpeg4 -q:v 5
video wmv1.wmv 128x96 10 -c:v wmv1 -q:v 5
video wmv2.asf 128x96 10 -c:v wmv2 -q:v 5
video rv10.rm 176x144 10 -c:v rv10 -q:v 5
video rv20.rm 176x144 10 -c:v rv20 -q:v 5
video flv1.flv 128x96 10 -c:v flv -q:v 5
video flv1.swf 128x96 10 -c:v flv -q:v 5
video flashsv.flv 128x96 10 -c:v flashsv
video flashsv2.flv 128x96 10 -c:v flashsv2

# Codecs of cameras and editing programs. Every frame is a keyframe.
video mjpeg.avi 128x96 5 -c:v mjpeg -q:v 5 -pix_fmt yuvj420p
video mjpeg.mov 128x96 5 -c:v mjpeg -q:v 5 -pix_fmt yuvj422p
video mjpeg.mjpeg 128x96 25 -c:v mjpeg -q:v 5 -pix_fmt yuvj420p
video mjpeg.mj 128x96 5 -c:v mjpeg -q:v 5 -pix_fmt yuvj420p -f smjpeg
video ljpeg.avi 64x48 5 -c:v ljpeg -strict unofficial
video jpegls.avi 64x48 5 -c:v jpegls
video jpeg2000.mov 64x48 5 -c:v jpeg2000 -pix_fmt yuv420p
video jpeg2000.mxf 64x48 25 -c:v jpeg2000 -pix_fmt yuv422p
video prores.mov 128x96 5 -c:v prores_ks -profile:v 0 -pix_fmt yuv422p10le
video prores_4444.mov 128x96 5 -c:v prores_ks -profile:v 4444 -pix_fmt yuva444p10le
video dnxhr.mov 256x128 5 -c:v dnxhd -profile:v dnxhr_lb -pix_fmt yuv422p
video cfhd.mov 128x96 5 -c:v cfhd -quality low -pix_fmt yuv422p10le
video dv.dv 720x576 25 -c:v dvvideo -pix_fmt yuv420p -frames:v 2
video dxv.mov 128x96 5 -c:v dxv
video vc2.mkv 128x96 5 -c:v vc2 -pix_fmt yuv420p -b:v 200k -strict -1
video vc2.drc 128x96 5 -c:v vc2 -pix_fmt yuv420p -b:v 200k -strict -1
video speedhq.mov 128x96 5 -c:v speedhq -q:v 10 -pix_fmt yuv422p -tag:v SHQ2

# Lossless codecs and codecs for screen recordings.
video ffv1.mkv 64x48 5 -c:v ffv1 -level 3
video ffv1.avi 64x48 5 -c:v ffv1
video ffvhuff.avi 64x48 5 -c:v ffvhuff
video huffyuv.avi 64x48 5 -c:v huffyuv
video utvideo.avi 64x48 5 -c:v utvideo
video magicyuv.avi 64x48 5 -c:v magicyuv
video zlib.avi 64x48 5 -c:v zlib
video zmbv.avi 64x48 5 -c:v zmbv
video snow.avi 64x48 5 -c:v snow -strict -2 -q:v 5
video png.mov 64x48 5 -c:v png
video qtrle.mov 64x48 5 -c:v qtrle
video msrle.avi 64x48 5 -c:v msrle

# Codecs of the nineties.
video cinepak.avi 64x48 5 -c:v cinepak
video cinepak.mov 64x48 5 -c:v cinepak
video cinepak.cpk 64x48 5 -c:v cinepak -f film_cpk
video msvideo1.avi 64x48 5 -c:v msvideo1
video rpza.mov 64x48 5 -c:v rpza
video smc.mov 64x48 5 -c:v smc -pix_fmt pal8
video svq1.mov 64x48 5 -c:v svq1 -q:v 5
video asv1.avi 64x48 5 -c:v asv1 -q:v 10
video asv2.avi 64x48 5 -c:v asv2 -q:v 10
video cljr.avi 64x48 5 -c:v cljr -strict -1
video roq.roq 128x64 30 -c:v roqvideo
video amv.amv 128x96 14 "${sine[@]}" -c:v amv -strict -1 -ac 1 -ar 22050 -block_size 1575
video pdv.pdv 64x48 5 -c:v pdv -strict -2 -max_frames 15

# Pixels without compression.
video raw_rgb.avi 32x24 2 -c:v rawvideo -pix_fmt bgr24
video raw_yuv.avi 32x24 2 -c:v rawvideo -pix_fmt yuv420p
video raw.y4m 32x24 2 -pix_fmt yuv420p
video raw.flm 32x24 2 -pix_fmt rgba -f filmstrip
video raw_v210.mov 48x24 2 -c:v v210
video raw_r210.mov 64x24 2 -c:v r210
video raw_r10k.mov 64x24 2 -c:v r10k
video raw_y41p.avi 32x24 2 -c:v y41p
video raw_yuv4.mov 32x24 2 -c:v yuv4

# Animated images.
video gif.gif 64x48 5
video apng.apng 64x48 5 -f apng
if wanted webp.webp; then
    gif2webp -quiet -q 50 gif.gif -o webp.webp || fail webp.webp
fi

# What a player has to respect besides the codec.
video hdr10.mp4 128x96 10 -vf "scale=in_transfer=bt709:in_primaries=bt709:out_transfer=smpte2084:out_primaries=bt2020:out_color_matrix=bt2020nc:out_range=tv,format=yuv420p10le" \
    "${x265[@]}" -pix_fmt yuv420p10le -tag:v hvc1 -color_primaries bt2020 -color_trc smpte2084 -colorspace bt2020nc
video wide_pixels.mp4 96x96 10 "${x264[@]}" -vf "setsar=2/1"
# The numbers for the colors mean nothing.
video unknown_colors.mkv 128x96 10 "${av1[@]}" -bsf:v av1_metadata=color_primaries=0:transfer_characteristics=3:matrix_coefficients=200
video starts_late.ts 128x96 25 "${x264[@]}" -output_ts_offset 100
video no_keyframes.ts 128x96 25 "${x264[@]}" -x264-params "intra-refresh=1:keyint=250:scenecut=0" -force_key_frames expr:0
# These have to become smaller, or slower, when they are converted to 720p.
video full_hd.mp4 1920x1080 10 "${x264[@]}"
video portrait.mp4 1080x1920 10 "${x264[@]}"
video fps120.mp4 128x96 120 "${x264[@]}"

# Ten times as slow, with keyframes only at 0 and 10 seconds.
video few_keyframes.ts 128x96 25 "${x264[@]}" -vf "setpts=10*PTS" -r 2.5 -g 1000 -sc_threshold 0 -force_key_frames 0,10

# As slow, but with sound, or without timestamps. These are converted in several pieces.
video long.mkv 128x96 25 "${sine[@]}" "${x264[@]}" -vf "setpts=10*PTS" -r 5 -g 10 -c:a aac -b:a 16k -af "aloop=loop=9:size=132300"
video long.h264 128x96 25 "${x264[@]}" -vf "setpts=10*PTS" -r 5 -g 10

# Three times as slow with 120 frames per second, which are two pieces. The keyframes are at odd
# frames, and a piece starts with a keyframe.
video fps120_long.mp4 128x96 120 "${x264[@]}" -vf "setpts=3*PTS" -r 120 -g 61 -sc_threshold 0 -force_key_frames expr:0

# The sound takes exactly 8 seconds, which is one piece.
video sound_8s.mkv 128x96 10 "${sine[@]}" "${x264[@]}" -c:a flac -af "aresample=48000,apad=whole_dur=8"

# The sound changes from mono with 44100 Hz to stereo with 48000 Hz after 3 of 10 seconds. With
# the offset 3.013, the new sound starts 5 ms before a frame of the converted sound ends.
if wanted sound_changes.ts; then
    dir="$(mktemp -d)"
    ffmpeg -hide_banner -loglevel error -nostdin -y \
        -f lavfi -i "color=blue:s=128x96:r=25:d=7,drawbox=w=iw/4:h=ih/4:color=white:t=fill" \
        -f lavfi -i "sine=d=7:r=48000" -g 25 "${x264[@]}" -c:a mp2 -b:a 64k -ac 2 \
        -output_ts_offset 3.013 -fflags +bitexact -flags:v +bitexact "$dir/end.ts" \
        && cat h264.ts "$dir/end.ts" > sound_changes.ts || fail sound_changes.ts
    rm -r "$dir"
fi

# A hole of zeros in the middle. It is so long that FFmpeg stops reading in it, and has to be
# asked for the next packet again.
if wanted damaged.ts; then
    { head -c 20680 h264.ts && head -c 131600 /dev/zero && tail -c +20681 h264.ts; } > damaged.ts || fail damaged.ts
fi

# Four pictures that are shown for 20 seconds each, in a format whose timestamps can jump.
video slides.ts 128x96 2 "${x264[@]}" -vf "setpts=20*PTS" -r 1/20

# Two recordings in one file. The timestamps jump back in the middle.
if wanted joined.ts; then
    cat h264.ts h264.ts > joined.ts || fail joined.ts
fi

# Ten recordings in one file, whose frames claim to take 34 years each. A recording goes on where
# the frame before it ends, and ten times 34 years are more than a clock in nanoseconds can hold.
if wanted long_frames.ts; then
    dir="$(mktemp -d)"
    encode "$dir/part.ts" 128x96 1 "${x264[@]}" -bsf:v h264_metadata=tick_rate=1/2000000000 \
        && for _ in 1 2 3 4 5 6 7 8 9 10; do cat "$dir/part.ts"; done > long_frames.ts || fail long_frames.ts
    rm -r "$dir"
fi

# The second picture is damaged.
video damaged_picture.mov 64x48 5 -c:v png -bsf:v "noise=amount=eq(n\\,1)*20"

# Large pictures get fewer threads, and too large ones are refused.
video 8k.mp4 7680x4320 2 "${x264[@]}"
video too_big.mp4 8192x8208 2 "${x264[@]}"

# A small video that becomes large.
if wanted grows.ts; then
    dir="$(mktemp -d)"
    encode "$dir/small.ts" 128x96 2 "${x264[@]}" \
        && encode "$dir/large.ts" 3840x2160 2 "${x264[@]}" \
        && cat "$dir/small.ts" "$dir/large.ts" > grows.ts || fail grows.ts
    rm -r "$dir"
fi

# A playlist whose recording was interrupted.
if wanted no_end.m3u8; then
    grep -v "#EXT-X-ENDLIST" h264.m3u8 > no_end.m3u8 || fail no_end.m3u8
fi

# Players turn these videos. The box is at the top left only after that.
turned() {
    local file="$1" option="$2" filter="$3"
    if ! wanted "$file"; then
        return
    fi
    local dir
    dir="$(mktemp -d)"
    # shellcheck disable=SC2086
    encode "$dir/plain.mp4" 128x96 10 "${x264[@]}" -vf "$filter" \
        && ffmpeg -hide_banner -loglevel error -nostdin -y $option -i "$dir/plain.mp4" -c copy \
            -fflags +bitexact "$file" || fail "$file"
    rm -r "$dir"
}
turned turned_90.mp4 "-display_rotation 90" "transpose=clock"
turned turned_180.mp4 "-display_rotation 180" "hflip,vflip"
turned turned_270.mp4 "-display_rotation 270" "transpose=cclock"
turned mirrored.mp4 "-display_hflip" "hflip"
turned mirrored_turned_90.mp4 "-display_rotation 90 -display_hflip" "transpose=clock_flip"

# FFmpeg takes the name of the first picture for a pattern, and the name of the second one, which
# is smaller, fits it.
picture() {
    ffmpeg -hide_banner -loglevel error -nostdin -y \
        -f lavfi -i "color=red:s=$2,drawbox=w=iw/4:h=ih/4:color=white:t=fill" -frames:v 1 \
        -fflags +bitexact -f image2 -update 1 "$1"
}
if wanted "name_%d.png"; then
    picture name.png 128x96 && mv name.png "name_%d.png" || fail "name_%d.png"
fi
if wanted name_0.png; then
    picture name_0.png 64x48 || fail name_0.png
fi

# An audio file with a cover.
if wanted cover.mp3; then
    ffmpeg -hide_banner -loglevel error -nostdin -y -f lavfi -i "sine=d=1" \
        -f lavfi -i "color=red:s=128x96,drawbox=w=iw/4:h=ih/4:color=white:t=fill" -frames:v 1 \
        -map 0 -map 1 -c:a libmp3lame -b:a 32k -c:v mjpeg -disposition:v attached_pic \
        -fflags +bitexact cover.mp3 || fail cover.mp3
fi

if [[ ${#failed[@]} -gt 0 ]]; then
    echo "${#failed[@]} videos failed: ${failed[*]}"
    exit 1
fi
