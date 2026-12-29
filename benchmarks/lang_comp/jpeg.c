#include <stdio.h>
#include <stdlib.h>
#include <string.h>

// stb_image does not use NEON on its own.
#if defined(__ARM_NEON)
#define STBI_NEON
#endif
#define STBI_ONLY_JPEG
#define STBI_NO_LINEAR
#define STB_IMAGE_IMPLEMENTATION
#include "stb/stb_image.h"
#define STB_IMAGE_WRITE_IMPLEMENTATION
#include "stb/stb_image_write.h"

#define DECODE_PASSES 400
#define ENCODE_PASSES 150
#define SMALL_PASSES 5000
#define SMALL_SIZE 64

typedef struct {
    unsigned char *data;
    size_t len;
    size_t capacity;
} Buffer;

static void fail(const char *message) {
    fprintf(stderr, "%s\n", message);
    exit(1);
}

static void append(void *context, void *data, int len) {
    Buffer *buffer = context;
    if (buffer->len + len > buffer->capacity) {
        buffer->capacity = (buffer->len + len) * 2;
        buffer->data = realloc(buffer->data, buffer->capacity);
    }
    memcpy(buffer->data + buffer->len, data, len);
    buffer->len += len;
}

// Up to a quality of 90, stb_image_write uses 4:2:0.
static void encode(Buffer *out, const unsigned char *pixels, int width, int height) {
    out->len = 0;
    if (!stbi_write_jpg_to_func(append, out, width, height, 3, pixels, 85)) {
        fail("encode failed");
    }
}

static unsigned char *decode(const unsigned char *data, size_t len, int *width, int *height) {
    int channels;
    unsigned char *pixels = stbi_load_from_memory(data, (int)len, width, height, &channels, 3);
    if (!pixels) {
        fail("decode failed");
    }
    return pixels;
}

// Exit if the pixels are not close to the original ones.
static void check(const unsigned char *original, const unsigned char *pixels, size_t len, size_t max_mean_error) {
    size_t sum = 0;
    for (size_t i = 0; i < len; i++) {
        sum += abs(pixels[i] - original[i]);
    }
    if (sum > max_mean_error * len) {
        fail("the pixels differ too much");
    }
}

int main(int argc, char **argv) {
    const char *mode = argc > 1 ? argv[1] : "decode";
    static unsigned char data[1 << 20];
    int progressive = strcmp(mode, "progressive") == 0;
    // Both files have the same pixels.
    FILE *file = fopen(progressive ? "lang_comp/jpeg/progressive.jpg" : "lang_comp/jpeg/photo.jpg", "rb");
    if (!file) {
        fail("the photo is missing");
    }
    size_t data_len = fread(data, 1, sizeof(data), file);
    fclose(file);
    int width, height;
    unsigned char *photo = decode(data, data_len, &width, &height);
    size_t photo_len = (size_t)width * height * 3;
    Buffer packed = {0};
    int w, h;

    if (progressive || strcmp(mode, "decode") == 0) {
        size_t total = 0;
        for (int i = 0; i < DECODE_PASSES; i++) {
            unsigned char *pixels = decode(data, data_len, &w, &h);
            total += (size_t)w * h * 3;
            free(pixels);
        }
        // The decoders do not round alike, so their pixels differ a little.
        // The means are the same.
        size_t sums[3] = {0};
        for (size_t i = 0; i < photo_len; i++) {
            sums[i % 3] += photo[i];
        }
        size_t n = photo_len / 3;
        printf("%d %d %zu %zu %zu %zu\n", width, height, total, sums[0] / n, sums[1] / n, sums[2] / n);
    } else if (strcmp(mode, "encode") == 0) {
        for (int i = 0; i < ENCODE_PASSES; i++) {
            encode(&packed, photo, width, height);
        }
        unsigned char *back = decode(packed.data, packed.len, &w, &h);
        if (w != width || h != height) {
            fail("wrong size");
        }
        check(photo, back, photo_len, 4);
        free(back);
        printf("%d\n", ENCODE_PASSES);
    } else if (strcmp(mode, "small") == 0) {
        size_t total = 0;
        static unsigned char tile[SMALL_SIZE * SMALL_SIZE * 3];
        for (int i = 0; i < SMALL_PASSES; i++) {
            int left = i * 37 % (width - SMALL_SIZE);
            int top = i * 23 % (height - SMALL_SIZE);
            for (int y = 0; y < SMALL_SIZE; y++) {
                memcpy(tile + y * SMALL_SIZE * 3, photo + ((top + y) * width + left) * 3, SMALL_SIZE * 3);
            }
            encode(&packed, tile, SMALL_SIZE, SMALL_SIZE);
            unsigned char *back = decode(packed.data, packed.len, &w, &h);
            if (w != SMALL_SIZE || h != SMALL_SIZE) {
                fail("wrong size");
            }
            check(tile, back, sizeof(tile), 12);
            total += (size_t)w * h * 3;
            free(back);
        }
        printf("%d %zu\n", SMALL_PASSES, total);
    } else {
        fail("unknown mode");
    }
    free(packed.data);
    free(photo);
    return 0;
}
