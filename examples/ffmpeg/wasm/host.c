// The parts of an operating system that FFmpeg needs on wasm.
#include <errno.h>
#include <libavformat/avformat.h>
#include <libavutil/avstring.h>
#include <libavutil/mem.h>
#include <string.h>

// The host of the wasm module defines these, see thumbnail.mts.
int32_t host_open(const char *path, int32_t len);
void host_close(int32_t file);
int64_t host_size(int32_t file);
int32_t host_read(int32_t file, uint8_t *buf, int32_t len, int64_t offset);
int32_t host_create(const char *path, int32_t len);
int32_t host_move(const char *from, int32_t from_len, const char *to, int32_t to_len);
void host_delete(const char *path, int32_t len);
void host_write_at(int32_t file, const uint8_t *data, int32_t len, int64_t offset);

// src/libav.met
int64_t metall_alloc(int64_t size);

// Metall and the C library both expect that all memory behind the program is
// theirs. So the C library gets no memory at the start, and takes what it needs
// from Metall.
_Alignas(16) char __heap_base[16];
char __heap_end[1];

void *sbrk(intptr_t size) {
    return (void *)(intptr_t)metall_alloc(size);
}

typedef struct {
    int32_t handle;
    int64_t offset;
} HostFile;

static int read_file(void *opaque, uint8_t *buf, int len) {
    HostFile *f = opaque;
    int32_t n = host_read(f->handle, buf, len, f->offset);
    if (n < 0) {
        return AVERROR(EIO);
    }
    f->offset += n;
    return n == 0 ? AVERROR_EOF : n;
}

static int write_file(void *opaque, const uint8_t *data, int len) {
    HostFile *f = opaque;
    host_write_at(f->handle, data, len, f->offset);
    f->offset += len;
    return len;
}

static int64_t seek_file(void *opaque, int64_t offset, int whence) {
    HostFile *f = opaque;
    switch (whence & ~AVSEEK_FORCE) {
    case AVSEEK_SIZE:
        return host_size(f->handle);
    case SEEK_SET:
        break;
    case SEEK_CUR:
        offset += f->offset;
        break;
    case SEEK_END:
        offset += host_size(f->handle);
        break;
    default:
        return AVERROR(EINVAL);
    }
    if (offset < 0) {
        return AVERROR(EINVAL);
    }
    f->offset = offset;
    return offset;
}

static int open_file(AVFormatContext *format, AVIOContext **io, const char *url, int flags, AVDictionary **options) {
    (void)format;
    (void)options;
    int is_output = (flags & AVIO_FLAG_WRITE) != 0;
    av_strstart(url, "file:", &url);
    int32_t handle = is_output ? host_create(url, strlen(url)) : host_open(url, strlen(url));
    if (handle < 0) {
        // libav.met uses the error numbers of Linux on wasm, and WASI has others.
        int linux_enoent = 2;
        return AVERROR(linux_enoent);
    }
    HostFile *f = av_mallocz(sizeof(HostFile));
    f->handle = handle;
    int buf_len = 64 * 1024;
    *io = avio_alloc_context(av_malloc(buf_len), buf_len, is_output, f, read_file, write_file, seek_file);
    return 0;
}

static int close_file(AVFormatContext *format, AVIOContext *io) {
    (void)format;
    avio_flush(io);
    int res = io->error;
    HostFile *f = io->opaque;
    host_close(f->handle);
    av_free(f);
    av_free(io->buffer);
    avio_context_free(&io);
    return res;
}

// Make FFmpeg read and write the files of the host.
void shim_use_host_files(AVFormatContext *format) {
    format->io_open = open_file;
    format->io_close2 = close_file;
}

int32_t shim_move_file(const char *from, const char *to) {
    return host_move(from, strlen(from), to, strlen(to));
}

void shim_delete_file(const char *path) {
    host_delete(path, strlen(path));
}

// The C library asks the operating system with the functions below. Metall
// programs run without WASI, so there is nobody else to answer. There are no
// files and no environment, and the clock stands still.

#define WASI(name) __imported_wasi_snapshot_preview1_##name

static const int32_t bad_file = 8;

// This is the function that Metall itself prints with.
__attribute__((import_module("env"), import_name("write"))) int64_t
metall_write(int32_t file, const void *data, int64_t len);

typedef struct {
    const void *data;
    uint32_t len;
} Piece;

int32_t WASI(fd_write)(int32_t file, int32_t pieces, int32_t count, int32_t written) {
    const Piece *p = (const Piece *)pieces;
    uint32_t len = 0;
    for (int32_t i = 0; i < count; i++) {
        metall_write(file, p[i].data, p[i].len);
        len += p[i].len;
    }
    *(uint32_t *)written = len;
    return 0;
}

_Noreturn void WASI(proc_exit)(int32_t code) {
    (void)code;
    __builtin_trap();
}

int32_t WASI(environ_sizes_get)(int32_t count, int32_t size) {
    *(uint32_t *)count = 0;
    *(uint32_t *)size = 0;
    return 0;
}

int32_t WASI(clock_time_get)(int32_t clock, int64_t precision, int32_t time) {
    (void)clock;
    (void)precision;
    *(uint64_t *)time = 0;
    return 0;
}

#pragma clang diagnostic ignored "-Wunused-parameter"

int32_t WASI(environ_get)(int32_t a, int32_t b) { return 0; }
int32_t WASI(poll_oneoff)(int32_t a, int32_t b, int32_t c, int32_t d) { return bad_file; }
int32_t WASI(fd_close)(int32_t a) { return bad_file; }
int32_t WASI(fd_fdstat_get)(int32_t a, int32_t b) { return bad_file; }
int32_t WASI(fd_fdstat_set_flags)(int32_t a, int32_t b) { return bad_file; }
int32_t WASI(fd_filestat_get)(int32_t a, int32_t b) { return bad_file; }
int32_t WASI(fd_prestat_get)(int32_t a, int32_t b) { return bad_file; }
int32_t WASI(fd_prestat_dir_name)(int32_t a, int32_t b, int32_t c) { return bad_file; }
int32_t WASI(fd_read)(int32_t a, int32_t b, int32_t c, int32_t d) { return bad_file; }
int32_t WASI(fd_readdir)(int32_t a, int32_t b, int32_t c, int64_t d, int32_t e) { return bad_file; }
int32_t WASI(fd_seek)(int32_t a, int64_t b, int32_t c, int32_t d) { return bad_file; }
int32_t WASI(path_filestat_get)(int32_t a, int32_t b, int32_t c, int32_t d, int32_t e) { return bad_file; }
int32_t WASI(path_remove_directory)(int32_t a, int32_t b, int32_t c) { return bad_file; }
int32_t WASI(path_rename)(int32_t a, int32_t b, int32_t c, int32_t d, int32_t e, int32_t f) { return bad_file; }
int32_t WASI(path_unlink_file)(int32_t a, int32_t b, int32_t c) { return bad_file; }
int32_t WASI(path_open)(int32_t a, int32_t b, int32_t c, int32_t d, int32_t e, int64_t f, int64_t g, int32_t h, int32_t i) { return bad_file; }
