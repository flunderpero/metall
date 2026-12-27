// This uses upb, the C implementation from Google, with its fast decoder. Without
// NDEBUG, upb checks a lot of assertions.
#define NDEBUG
#define UPB_ENABLE_FASTTABLE
#include "vendor-c/upb.c"

#include "protobuf/c/bench.upb.h"
#include "protobuf/c/bench.upb_minitable.c"

#include <inttypes.h>

enum {
    ORDER_COUNT = 64,
    ENCODE_PASSES = 40000,
    DECODE_PASSES = 20000,
    PACKED_LEN = 1000,
    PACKED_PASSES = 20000,
};

static const char *const names[8] = {
    "Ada", "Main Street 12", "Copenhagen", "Garden chair, oak, foldable",
    "SKU-20394-B", "Grace Hopper", "Zürich", "Warranty extension for two years",
};

static uint32_t state = 1;

// Return pseudo-random numbers from 0 to 32767, the same in every language.
static int64_t next_random(void) {
    state = state * 1103515245u + 12345u;
    return (state >> 16) & 0x7fff;
}

static upb_StringView next_name(void) {
    return upb_StringView_FromString(names[next_random() & 7]);
}

static Order *make_order(upb_Arena *a) {
    Order *o = Order_new(a);
    int64_t id = next_random();
    Order_set_id(o, id * next_random());
    Order_set_customer(o, next_name());
    Order_set_status(o, (int32_t)(next_random() % 3));
    Address *address = Order_mutable_address(o, a);
    Address_set_street(address, next_name());
    Address_set_city(address, next_name());
    Address_set_zip(address, (int32_t)next_random());
    int64_t item_count = 1 + next_random() % 10;
    for (int64_t i = 0; i < item_count; i++) {
        Item *item = Order_add_items(o, a);
        Item_set_sku(item, next_name());
        Item_set_quantity(item, (int32_t)(next_random() % 100));
        int64_t price = next_random();
        Item_set_price_cents(item, price * next_random());
        Item_set_weight(item, (double)next_random() / 8.0);
        Item_set_gift(item, next_random() % 2 == 1);
    }
    int64_t created_at = next_random();
    created_at *= next_random();
    Order_set_created_at(o, (uint64_t)(created_at * next_random()));
    Order_set_time_zone(o, (int32_t)(next_random() % 1440 - 720));
    char *signature = upb_Arena_Malloc(a, 32);
    for (int i = 0; i < 32; i++) signature[i] = (char)next_random();
    Order_set_signature(o, upb_StringView_FromDataAndSize(signature, 32));
    return o;
}

static Series *make_series(upb_Arena *a) {
    Series *s = Series_new(a);
    int32_t *deltas = Series_resize_deltas(s, PACKED_LEN, a);
    uint64_t *ids = Series_resize_ids(s, PACKED_LEN, a);
    double *values = Series_resize_values(s, PACKED_LEN, a);
    uint32_t *flags = Series_resize_flags(s, PACKED_LEN, a);
    for (int i = 0; i < PACKED_LEN; i++) {
        deltas[i] = (int32_t)next_random();
        int64_t id = next_random();
        ids[i] = (uint64_t)(id * next_random());
        values[i] = (double)next_random() / 8.0;
        int64_t flag = next_random();
        flags[i] = (uint32_t)(flag * next_random());
    }
    return s;
}

static uint64_t checksum(uint64_t sum, const char *data, size_t len, size_t offset) {
    for (size_t i = 0; i < len; i++) {
        sum += (uint64_t)(uint8_t)data[i] * ((offset + i) % 251 + 1);
    }
    return sum;
}

int main(int argc, char **argv) {
    const char *mode = argc > 1 ? argv[1] : "encode";
    // Every message gets an arena that starts with this block, so a message
    // that fits does not allocate.
    static _Alignas(16) char block[256 * 1024];
    upb_Arena *a = upb_Arena_New();
    int64_t sum = 0;
    size_t len = 0;

    if (!strcmp(mode, "encode")) {
        Order *orders[ORDER_COUNT];
        for (int i = 0; i < ORDER_COUNT; i++) orders[i] = make_order(a);
        for (int p = 0; p < ENCODE_PASSES; p++) {
            for (int i = 0; i < ORDER_COUNT; i++) {
                upb_Arena *local = upb_Arena_Init(block, sizeof(block), &upb_alloc_global);
                const char *data = Order_serialize(orders[i], local, &len);
                sum += (int64_t)len + (uint8_t)data[len - 1];
                upb_Arena_Free(local);
            }
        }
        uint64_t check = 0;
        size_t offset = 0;
        for (int i = 0; i < ORDER_COUNT; i++) {
            const char *data = Order_serialize(orders[i], a, &len);
            check = checksum(check, data, len, offset);
            offset += len;
        }
        printf("%" PRId64 " %" PRIu64 "\n", sum, check);
    } else if (!strcmp(mode, "decode")) {
        const char *messages[ORDER_COUNT];
        size_t lens[ORDER_COUNT];
        for (int i = 0; i < ORDER_COUNT; i++) {
            messages[i] = Order_serialize(make_order(a), a, &lens[i]);
        }
        for (int p = 0; p < DECODE_PASSES; p++) {
            for (int i = 0; i < ORDER_COUNT; i++) {
                upb_Arena *local = upb_Arena_Init(block, sizeof(block), &upb_alloc_global);
                Order *o = Order_parse_ex(messages[i], lens[i], NULL,
                                          kUpb_DecodeOption_AliasString, local);
                if (!o) return 1;
                size_t item_count;
                const Item *const *items = Order_items(o, &item_count);
                sum += Order_id(o) + (int64_t)Order_customer(o).size + Address_zip(Order_address(o));
                sum += (int64_t)item_count + Item_price_cents(items[item_count - 1]);
                sum += (uint8_t)Order_signature(o).data[31];
                upb_Arena_Free(local);
            }
        }
        printf("%" PRId64 "\n", sum);
    } else if (!strcmp(mode, "packed")) {
        Series *s = make_series(a);
        uint64_t check = 0;
        for (int p = 0; p < PACKED_PASSES; p++) {
            upb_Arena *local = upb_Arena_Init(block, sizeof(block), &upb_alloc_global);
            const char *data = Series_serialize(s, local, &len);
            Series *d = Series_parse(data, len, local);
            if (!d) return 1;
            size_t n;
            const int32_t *deltas = Series_deltas(d, &n);
            sum += (int64_t)len + deltas[n - 1];
            sum += (int64_t)Series_ids(d, &n)[n - 1];
            sum += (int64_t)Series_values(d, &n)[n - 1];
            sum += Series_flags(d, &n)[n - 1];
            if (p == PACKED_PASSES - 1) check = checksum(0, data, len, 0);
            upb_Arena_Free(local);
        }
        printf("%" PRId64 " %" PRIu64 "\n", sum, check);
    } else {
        fprintf(stderr, "unknown mode: %s\n", mode);
        return 1;
    }
    upb_Arena_Free(a);
    return 0;
}
