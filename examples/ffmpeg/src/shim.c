// Read and write fields of FFmpeg's structs for libav.met.
//
// FFmpeg wants a program to access these fields directly, and their offsets
// change between versions. Only a C compiler with the headers knows them.
// Everything that FFmpeg offers as a function is called from Metall.
#include <libavcodec/avcodec.h>
#include <libavformat/avformat.h>
#include <libavutil/channel_layout.h>
#include <libavutil/cpu.h>
#include <libavutil/frame.h>
#include <libavutil/mem.h>
#include <libavutil/pixdesc.h>
#include <libavutil/samplefmt.h>
#include <string.h>
#ifndef __wasm__
#include <fcntl.h>
#include <stdio.h>
#include <unistd.h>
#endif

// The structs below are declared a second time in libav.met.

typedef struct {
    const AVCodecParameters *codec_params;
    // The 9 numbers of the matrix, or NULL.
    const int32_t *display_matrix;
    // Where the file starts, in microseconds.
    int64_t file_start;
    // The timestamps of the stream count in units of num / den seconds.
    int32_t time_base_num;
    int32_t time_base_den;
    int32_t has_palette;
    // Whether this is the cover of an audio file.
    int32_t is_cover;
    // Both are 0 if the frame rate is not known.
    int32_t frame_rate_num;
    int32_t frame_rate_den;
    // Whether the timestamps of the format can jump in the middle of a file.
    int32_t can_jump;
    // Whether the format has timestamps. FFmpeg makes some up if it has none.
    int32_t has_timestamps;
} StreamInfo;

typedef struct {
    int64_t pts;
    int64_t dts;
    int64_t duration;
    int32_t stream;
    int32_t is_key;
} PacketInfo;

typedef struct {
    int64_t pts;
    const uint8_t *data;
    int32_t stride;
    int32_t width;
    int32_t height;
    // The width of a pixel divided by its height.
    int32_t pixel_aspect_num;
    int32_t pixel_aspect_den;
    int32_t needs_other_frames;
    int32_t is_keyframe;
} FrameInfo;

typedef struct {
    int32_t width;
    int32_t height;
    int32_t pixel_format;
    int32_t pixel_aspect_num;
    int32_t pixel_aspect_den;
    int32_t matrix;
    int32_t range;
    int32_t primaries;
    int32_t transfer;
    int32_t chroma_position;
    int32_t is_interlaced;
} PictureFormat;

typedef struct {
    // One bit for each speaker, or 0 if we do not know where the channels belong.
    uint64_t channels;
    int32_t rate;
    int32_t sample_format;
    // The number of samples of each channel.
    int32_t len;
} SoundFormat;

void shim_stream_info(AVFormatContext *input, int32_t stream, StreamInfo *info) {
    AVStream *s = input->streams[stream];
    const AVPacketSideData *matrix = av_packet_side_data_get(
        s->codecpar->coded_side_data, s->codecpar->nb_coded_side_data, AV_PKT_DATA_DISPLAYMATRIX);
    info->codec_params = s->codecpar;
    info->display_matrix =
        matrix != NULL && matrix->size >= 9 * sizeof(int32_t) ? (const int32_t *)matrix->data : NULL;
    // A start that is centuries away comes from a damaged file.
    int64_t max_start = (int64_t)1 << 50;
    int has_start = input->start_time > -max_start && input->start_time < max_start;
    info->file_start = has_start ? input->start_time : 0;
    info->time_base_num = s->time_base.num;
    info->time_base_den = s->time_base.den;
    info->has_palette = s->codecpar->format == AV_PIX_FMT_PAL8;
    info->is_cover = (s->disposition & AV_DISPOSITION_ATTACHED_PIC) != 0;
    // The average is right for videos whose frames are not all equally long.
    AVRational rate = s->avg_frame_rate.num > 0 && s->avg_frame_rate.den > 0 ? s->avg_frame_rate : s->r_frame_rate;
    info->frame_rate_num = rate.den > 0 ? rate.num : 0;
    info->frame_rate_den = rate.den > 0 ? rate.den : 0;
    info->can_jump = (input->iformat->flags & AVFMT_TS_DISCONT) != 0;
    info->has_timestamps = (input->iformat->flags & AVFMT_NOTIMESTAMPS) == 0;
}

// Make the input skip the packets of all other streams. `audio` can be -1.
// A small file can claim a huge picture. FFmpeg refuses pictures from
// 16256x16256 on, which is enough for an image. The largest photos of phones have
// 200 million pixels. Decoders of videos need more memory for the same size.

// Most decoders of videos keep up to 16 pictures, because later ones build on
// them. This is 8192x8192, and 8K has half of it.
static const int64_t max_video_pixels = 1 << 26;
// Each thread of a decoder has pictures of its own. This is the limit for all
// threads together, and gives 4 threads for 8K.
static const int64_t max_thread_pixels = 1 << 27;
// The samples of all channels in one frame. A second with 64 channels at
// 192 kHz has 12 million.
static const int64_t max_samples = 1 << 24;
// The most that FFmpeg can allocate at once, in bytes.
static const size_t max_alloc = 1 << 30;

void shim_limit_allocations(void) {
    av_max_alloc(max_alloc);
}

static int is_image(enum AVCodecID codec) {
    const AVCodecDescriptor *descriptor = avcodec_descriptor_get(codec);
    // FFmpeg does not mark PNG, only its animated version builds on older pictures.
    return codec == AV_CODEC_ID_PNG
        || (descriptor != NULL && (descriptor->props & AV_CODEC_PROP_INTRA_ONLY));
}

int32_t shim_is_too_big(const AVCodecParameters *params) {
    return !is_image(params->codec_id) && (int64_t)params->width * params->height > max_video_pixels;
}

static int64_t max_pixels(enum AVCodecID codec) {
    if (is_image(codec)) {
        return INT_MAX;
    }
    // The decoder of Dirac compares the limit with five times the pixels.
    return codec == AV_CODEC_ID_DIRAC ? 5 * max_video_pixels : max_video_pixels;
}

// Set the limits of a decoder that is not open yet. With 0 `threads`, it uses
// all processors, but fewer for large pictures if each thread needs its own.
void shim_limit_decoder(AVCodecContext *decoder, int32_t threads) {
    decoder->max_samples = max_samples;
    decoder->max_pixels = max_pixels(decoder->codec_id);
    int has_own_pictures = decoder->codec->capabilities & (AV_CODEC_CAP_FRAME_THREADS | AV_CODEC_CAP_OTHER_THREADS);
    if (threads == 0 && has_own_pictures) {
        // Decoders round the size up. The product is 0 if the size is not known.
        int64_t pixels = FFALIGN((int64_t)decoder->width, 128) * FFALIGN((int64_t)decoder->height, 128);
        // FFmpeg has one thread more than there are processors, and at most 16.
        int cpus = av_cpu_count();
        int most = cpus == 1 ? 1 : FFMIN(cpus + 1, 16);
        threads = av_clip64(max_thread_pixels / FFMAX(pixels, 1), 1, most);
        // The pictures can become larger in the middle of a video, but the number of
        // threads stays. Some decoders of images compare this limit with a number of
        // bytes, so they need more.
        int64_t slack = is_image(decoder->codec_id) ? 4 : 1;
        decoder->max_pixels = FFMIN(decoder->max_pixels, slack * max_thread_pixels / threads);
    }
    decoder->thread_count = threads;
}

// Find out what the file does not say at its start. FFmpeg decodes some frames
// for this.
int32_t shim_find_stream_info(AVFormatContext *input) {
    unsigned count = input->nb_streams;
    AVDictionary **options = av_calloc(count + 1, sizeof(*options));
    if (options == NULL) {
        return AVERROR(ENOMEM);
    }
    for (unsigned i = 0; i < count; i++) {
        av_dict_set_int(&options[i], "max_pixels", max_pixels(input->streams[i]->codecpar->codec_id), 0);
        av_dict_set_int(&options[i], "max_samples", max_samples, 0);
    }
    int res = avformat_find_stream_info(input, options);
    for (unsigned i = 0; i < count; i++) {
        av_dict_free(&options[i]);
    }
    av_free(options);
    return res;
}

void shim_select_streams(AVFormatContext *input, int32_t video, int32_t audio) {
    for (int32_t i = 0; i < (int32_t)input->nb_streams; i++) {
        input->streams[i]->discard = i == video || i == audio ? AVDISCARD_DEFAULT : AVDISCARD_ALL;
    }
}

void shim_packet_info(const AVPacket *packet, PacketInfo *info) {
    info->pts = packet->pts;
    info->dts = packet->dts;
    info->duration = packet->duration;
    info->stream = packet->stream_index;
    info->is_key = (packet->flags & AV_PKT_FLAG_KEY) != 0;
}

// Move the timestamps of a packet.
void shim_shift_packet(AVPacket *packet, int64_t offset) {
    if (packet->pts != AV_NOPTS_VALUE) {
        packet->pts = av_sat_add64(packet->pts, offset);
    }
    if (packet->dts != AV_NOPTS_VALUE) {
        packet->dts = av_sat_add64(packet->dts, offset);
    }
}

void shim_frame_info(AVFormatContext *input, int32_t stream, AVFrame *frame, FrameInfo *info) {
    AVRational aspect = av_guess_sample_aspect_ratio(input, input->streams[stream], frame);
    info->pts = frame->best_effort_timestamp;
    info->data = frame->data[0];
    info->stride = frame->linesize[0];
    info->width = frame->width;
    info->height = frame->height;
    info->pixel_aspect_num = aspect.num;
    info->pixel_aspect_den = aspect.den;
    // Some decoders set neither the flag nor the type, so an unknown type says nothing.
    info->is_keyframe = (frame->flags & AV_FRAME_FLAG_KEY) != 0 || frame->pict_type == AV_PICTURE_TYPE_I;
    info->needs_other_frames =
        (frame->flags & AV_FRAME_FLAG_KEY) == 0
        && (frame->pict_type == AV_PICTURE_TYPE_P || frame->pict_type == AV_PICTURE_TYPE_B
            || frame->pict_type == AV_PICTURE_TYPE_S || frame->pict_type == AV_PICTURE_TYPE_SP);
}

// Make the frame say nothing about its colors where it gives a number without a
// meaning.
//
// The scaler and the encoder refuse such numbers.
static void drop_unknown_colors(AVFrame *frame) {
    if (frame->color_primaries == AVCOL_PRI_RESERVED0 || frame->color_primaries == AVCOL_PRI_RESERVED
            || !av_color_primaries_name(frame->color_primaries)) {
        frame->color_primaries = AVCOL_PRI_UNSPECIFIED;
    }
    if (frame->color_trc == AVCOL_TRC_RESERVED0 || frame->color_trc == AVCOL_TRC_RESERVED
            || !av_color_transfer_name(frame->color_trc)) {
        frame->color_trc = AVCOL_TRC_UNSPECIFIED;
    }
    if (frame->colorspace == AVCOL_SPC_RESERVED || !av_color_space_name(frame->colorspace)) {
        frame->colorspace = AVCOL_SPC_UNSPECIFIED;
    }
}

// Describe the picture that sws_scale_frame has to write into `dst`.
void shim_describe_rgb(AVFrame *dst, AVFrame *src, int32_t width, int32_t height) {
    drop_unknown_colors(src);
    int is_hdr = src->color_trc == AVCOL_TRC_SMPTE2084 || src->color_trc == AVCOL_TRC_ARIB_STD_B67;
    // The scaler refuses to turn an interlaced frame into one that is not.
    src->flags &= ~AV_FRAME_FLAG_INTERLACED;
    dst->width = width;
    dst->height = height;
    dst->format = AV_PIX_FMT_RGB24;
    dst->colorspace = AVCOL_SPC_RGB;
    dst->color_range = AVCOL_RANGE_JPEG;
    dst->color_primaries = is_hdr ? AVCOL_PRI_BT709 : src->color_primaries;
    dst->color_trc = is_hdr ? AVCOL_TRC_BT709 : src->color_trc;
}

void shim_picture_format(AVFormatContext *input, int32_t stream, AVFrame *frame, PictureFormat *format) {
    drop_unknown_colors(frame);
    AVRational aspect = av_guess_sample_aspect_ratio(input, input->streams[stream], frame);
    format->width = frame->width;
    format->height = frame->height;
    format->pixel_format = frame->format;
    format->pixel_aspect_num = aspect.num;
    format->pixel_aspect_den = aspect.den;
    const AVPixFmtDescriptor *pixels = av_pix_fmt_desc_get(frame->format);
    format->matrix = pixels->flags & AV_PIX_FMT_FLAG_RGB ? AVCOL_SPC_RGB : frame->colorspace;
    format->range = frame->color_range;
    format->primaries = frame->color_primaries;
    format->transfer = frame->color_trc;
    format->chroma_position = frame->chroma_location;
    format->is_interlaced = (frame->flags & AV_FRAME_FLAG_INTERLACED) != 0;
}

void shim_sound_format(AVFrame *frame, SoundFormat *format) {
    if (frame->ch_layout.order != AV_CHANNEL_ORDER_NATIVE) {
        // The file only says how many channels there are, so take the usual ones.
        int count = frame->ch_layout.nb_channels;
        av_channel_layout_uninit(&frame->ch_layout);
        av_channel_layout_default(&frame->ch_layout, count);
    }
    format->channels = frame->ch_layout.order == AV_CHANNEL_ORDER_NATIVE ? frame->ch_layout.u.mask : 0;
    format->rate = frame->sample_rate;
    format->sample_format = frame->format;
    format->len = frame->nb_samples;
}

// Make a frame with one second of silence in the format of the frame `like`.
int32_t shim_make_silence(AVFrame *silence, const AVFrame *like) {
    av_frame_unref(silence);
    silence->format = like->format;
    silence->sample_rate = like->sample_rate;
    silence->nb_samples = like->sample_rate;
    int res = av_channel_layout_copy(&silence->ch_layout, &like->ch_layout);
    if (res >= 0) {
        res = av_frame_get_buffer(silence, 0);
    }
    if (res >= 0) {
        res = av_samples_set_silence(silence->extended_data, 0, silence->nb_samples,
            silence->ch_layout.nb_channels, silence->format);
    }
    return res;
}

// Set the time and the duration of a frame, in the units of what it is given to.
void shim_set_frame_time(AVFrame *frame, int64_t pts, int64_t duration) {
    frame->pts = pts;
    frame->duration = duration;
    // The encoder makes a keyframe of every frame that was one in the source.
    frame->pict_type = AV_PICTURE_TYPE_NONE;
}

int64_t shim_packet_duration(const AVPacket *packet) {
    return packet->duration;
}

int64_t shim_frame_pts(const AVFrame *frame) {
    return frame->pts;
}

int64_t shim_frame_duration(const AVFrame *frame) {
    return frame->duration;
}

void shim_set_frame_rate(AVCodecContext *encoder, int32_t num, int32_t den) {
    encoder->framerate = (AVRational){num, den};
}

// Expect samples as floats, with every channel on its own.
void shim_use_float_samples(AVCodecContext *encoder) {
    encoder->sample_fmt = AV_SAMPLE_FMT_FLTP;
}

int32_t shim_open_file(AVFormatContext *format, const char *url, int32_t is_new) {
    // FFmpeg reads this field when it opens the file.
    if (format->url == NULL) {
        format->url = av_strdup(url);
    }
    return format->io_open(format, &format->pb, url, is_new ? AVIO_FLAG_WRITE : AVIO_FLAG_READ, NULL);
}

int32_t shim_close_file(AVFormatContext *format) {
    if (format->pb == NULL) {
        return 0;
    }
    AVIOContext *io = format->pb;
    format->pb = NULL;
    return format->io_close2(format, io);
}

// Return the size of the file, or a negative number if it is not known.
int64_t shim_file_size(AVFormatContext *format) {
    return format->pb == NULL ? -1 : avio_size(format->pb);
}

typedef struct {
    int64_t source_at;
    int64_t at;
} Anchor;

int32_t shim_write_file_start(AVFormatContext *file, const char *id, const Anchor *anchor) {
    avio_put_str(file->pb, id);
    avio_wl64(file->pb, anchor->source_at);
    avio_wl64(file->pb, anchor->at);
    return file->pb->error;
}

// Read what shim_write_file_start has written, and return whether the id is the same.
int32_t shim_read_file_start(AVFormatContext *file, const char *id, Anchor *anchor) {
    char found[256];
    avio_get_str(file->pb, sizeof(found), found, sizeof(found));
    anchor->source_at = avio_rl64(file->pb);
    anchor->at = avio_rl64(file->pb);
    return !avio_feof(file->pb) && strcmp(found, id) == 0;
}

int32_t shim_save_packet(AVFormatContext *file, const AVPacket *packet) {
    avio_wl64(file->pb, packet->pts);
    avio_wl64(file->pb, packet->duration);
    avio_wl32(file->pb, packet->flags);
    avio_wl32(file->pb, packet->size);
    avio_write(file->pb, packet->data, packet->size);
    return file->pb->error;
}

// Mark the end of the file. No packet has this timestamp.
int32_t shim_save_end(AVFormatContext *file) {
    avio_wl64(file->pb, AV_NOPTS_VALUE);
    return file->pb->error;
}

// Return 1 if there was a packet, 0 at the end mark, or an error.
int32_t shim_load_packet(AVFormatContext *file, AVPacket *packet) {
    int64_t pts = avio_rl64(file->pb);
    if (avio_feof(file->pb)) {
        return AVERROR_INVALIDDATA;
    }
    if (pts == AV_NOPTS_VALUE) {
        return 0;
    }
    int64_t duration = avio_rl64(file->pb);
    int32_t flags = avio_rl32(file->pb);
    int32_t size = avio_rl32(file->pb);
    if (size <= 0) {
        return AVERROR_INVALIDDATA;
    }
    int res = av_get_packet(file->pb, packet, size);
    if (res != size) {
        return AVERROR_INVALIDDATA;
    }
    packet->pts = pts;
    // The encoders never change the order of the frames.
    packet->dts = pts;
    packet->duration = duration;
    packet->flags = flags;
    return 1;
}

#ifndef __wasm__
// wasm/host.c has these for wasm.

// Rename a file that was just written. The new name must not appear before the
// data is on the disk, or a power failure can leave an empty file with it.
int32_t shim_move_file(const char *from, const char *to) {
    int file = open(from, O_RDONLY);
    if (file < 0) {
        return -1;
    }
#ifdef __APPLE__
    // Here, fsync does not wait until the disk has written the data. Not every
    // file system knows F_FULLFSYNC.
    int synced = fcntl(file, F_FULLFSYNC);
    if (synced < 0) {
        synced = fsync(file);
    }
#else
    int synced = fsync(file);
#endif
    close(file);
    return synced < 0 ? -1 : rename(from, to);
}

void shim_delete_file(const char *path) {
    unlink(path);
}
#endif

// Copy what the file says about itself, for example its title and when it was
// recorded.
void shim_copy_metadata(AVFormatContext *output, const AVFormatContext *input) {
    av_dict_copy(&output->metadata, input->metadata, 0);
}

// Return the index of the new stream or an error.
int32_t shim_add_stream(AVFormatContext *output, const AVCodecContext *encoder) {
    AVStream *stream = avformat_new_stream(output, NULL);
    if (stream == NULL) {
        return AVERROR(ENOMEM);
    }
    stream->time_base = encoder->time_base;
    int res = avcodec_parameters_from_context(stream->codecpar, encoder);
    return res < 0 ? res : stream->index;
}

int32_t shim_write_packet(AVFormatContext *output, int32_t stream, const AVCodecContext *encoder, AVPacket *packet) {
    av_packet_rescale_ts(packet, encoder->time_base, output->streams[stream]->time_base);
    packet->stream_index = stream;
    return av_interleaved_write_frame(output, packet);
}
