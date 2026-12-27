#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <stdint.h>

static inline uint64_t hash(uint64_t x) {
    x ^= x >> 30;
    x *= 0xbf58476d1ce4e5b9ULL;
    x ^= x >> 27;
    x *= 0x94d049bb133111ebULL;
    x ^= x >> 31;
    return x;
}

// The key with the number `i`. It is never 0, and no two keys are the same.
static inline uint64_t key(uint64_t i) { return hash(i + 1); }

// A hash map for integer keys, built like a Swiss table: every slot has a tag
// with 7 bits of the hash. The tags of 8 slots are a group. They are read as one
// integer and compared at once, so almost only the right entry is looked at. At
// most 7/8 of the slots are in use.
typedef struct { uint64_t key, value; } Entry;
typedef struct { uint64_t *groups; Entry *entries; uint64_t mask, len, left; } Map;

#define LOW 0x0101010101010101ULL
#define HIGH 0x8080808080808080ULL
enum { EMPTY = 0x80, DELETED = 0xFE };

static inline uint64_t spread(uint64_t k) { k *= 0x9E3779B97F4A7C15ULL; return k ^ (k >> 32); }
static inline uint64_t tag_of(uint64_t h) { return h >> 57; }
static inline uint64_t empties(uint64_t group) { return group & ~(group << 6) & HIGH; }
static inline uint64_t first(uint64_t g, uint64_t slots) { return g * 8 + (uint64_t)__builtin_ctzll(slots) / 8; }
static inline void set_tag(Map *m, uint64_t slot, uint8_t tag) { ((uint8_t *)m->groups)[slot] = tag; }

static void map_init(Map *m, uint64_t groups) {
    m->groups = (uint64_t *)malloc(groups * 8);
    memset(m->groups, EMPTY, groups * 8);
    m->entries = (Entry *)malloc(groups * 8 * sizeof(Entry));
    m->mask = groups - 1;
    m->len = 0;
    m->left = groups * 7;
}

static void map_free(Map *m) { free(m->groups); free(m->entries); }

static inline Entry *map_find(const Map *m, uint64_t k) {
    uint64_t h = spread(k), g = h & m->mask;
    for (uint64_t step = 1;; g = (g + step++) & m->mask) {
        uint64_t group = m->groups[g], diff = group ^ (tag_of(h) * LOW);
        for (uint64_t found = (diff - LOW) & ~diff & HIGH; found; found &= found - 1) {
            Entry *e = &m->entries[first(g, found)];
            if (e->key == k) return e;
        }
        if (empties(group)) return NULL;
    }
}

// Insert a key that is not in the map. There must be a slot left.
static inline void map_insert(Map *m, uint64_t k, uint64_t value) {
    uint64_t h = spread(k), g = h & m->mask;
    for (uint64_t step = 1; !(m->groups[g] & HIGH); g = (g + step++) & m->mask) {}
    uint64_t slot = first(g, m->groups[g] & HIGH);
    m->left -= ((uint8_t *)m->groups)[slot] == EMPTY;
    set_tag(m, slot, (uint8_t)tag_of(h));
    m->entries[slot] = (Entry){k, value};
    m->len++;
}

// Make the map larger, or only drop the deleted slots if there are many.
static void map_grow(Map *m) {
    Map next;
    uint64_t groups = m->mask + 1;
    map_init(&next, m->len > groups * 4 ? groups * 2 : groups);
    for (uint64_t g = 0; g < groups; g++)
        for (uint64_t used = ~m->groups[g] & HIGH; used; used &= used - 1) {
            Entry *e = &m->entries[first(g, used)];
            map_insert(&next, e->key, e->value);
        }
    map_free(m);
    *m = next;
}

static inline void map_set(Map *m, uint64_t k, uint64_t value) {
    Entry *e = map_find(m, k);
    if (e) { e->value = value; return; }
    if (!m->left) map_grow(m);
    map_insert(m, k, value);
}

static inline int map_del(Map *m, uint64_t k) {
    Entry *e = map_find(m, k);
    if (!e) return 0;
    uint64_t slot = (uint64_t)(e - m->entries);
    // Every search ends at a group with an empty slot, so the slot can be empty again.
    int is_empty = empties(m->groups[slot / 8]) != 0;
    set_tag(m, slot, is_empty ? EMPTY : DELETED);
    m->left += (uint64_t)is_empty;
    m->len--;
    return 1;
}

static Map build(uint64_t n) {
    Map m;
    map_init(&m, 2);
    for (uint64_t i = 0; i < n; i++) map_set(&m, key(i), i);
    return m;
}

static uint64_t hits(uint64_t n, uint64_t ops) {
    Map m = build(n);
    uint64_t acc = 0;
    for (uint64_t i = 0; i < ops; i++) {
        Entry *e = map_find(&m, key(hash(i) % n));
        if (!e) abort();
        acc += e->value;
    }
    map_free(&m);
    return acc;
}

int main(int argc, char **argv) {
    const char *mode = argc > 1 ? argv[1] : "grow";
    // Read N opaquely so the optimizer cannot precompute the whole run.
    const char *env_n = getenv("MAP_N");
    const uint64_t N = env_n ? strtoull(env_n, NULL, 10) : 1000000ULL;
    uint64_t acc = 0;

    if (!strcmp(mode, "grow")) {
        const uint64_t rounds = 20;
        for (uint64_t r = 0; r < rounds; r++) {
            Map m = build(N);
            acc += map_find(&m, key(r))->value;
            map_free(&m);
        }
    } else if (!strcmp(mode, "hit")) {
        acc = hits(N, N * 50);
    } else if (!strcmp(mode, "small")) {
        acc = hits(N / 1000, N * 200);
    } else if (!strcmp(mode, "miss")) {
        const uint64_t ops = N * 50;
        Map m = build(N);
        for (uint64_t i = 0; i < ops; i++) acc += map_find(&m, key(N + hash(i) % N)) != NULL;
        map_free(&m);
    } else if (!strcmp(mode, "churn")) {
        const uint64_t ops = N * 10;
        Map m = build(N);
        for (uint64_t i = 0; i < ops; i++) {
            acc += map_del(&m, key(i));
            map_set(&m, key(i + N), i);
        }
        acc += m.len;
        map_free(&m);
    } else if (!strcmp(mode, "iter")) {
        const int passes = 500;
        Map m = build(N);
        for (int p = 0; p < passes; p++)
            for (uint64_t g = 0; g <= m.mask; g++)
                for (uint64_t used = ~m.groups[g] & HIGH; used; used &= used - 1) acc += m.entries[first(g, used)].value;
        map_free(&m);
    } else {
        fprintf(stderr, "Unknown mode: %s\n", mode);
        return 1;
    }
    printf("%s: %llu\n", mode, (unsigned long long)acc);
    return 0;
}
