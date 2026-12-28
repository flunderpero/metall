#include <stdio.h>
#include <string.h>

/* 128-bit integer throughput. Each loop feeds the accumulator back into the
   next operand so the chain cannot be closed-formed or hoisted away. */
typedef unsigned __int128 u128;

int main(int argc, char **argv) {
    const char *mode = argc > 1 ? argv[1] : "add";
    const long ADD_N = 500000000L, MUL_N = 300000000L, DIV_N = 5000000L;
    u128 acc;
    if (!strcmp(mode, "add")) {
        acc = 0;
        for (long i = 0; i < ADD_N; i++) {
            u128 v = (unsigned long)acc ^ (unsigned long)i;
            acc += (v << 64) | v;
        }
    } else if (!strcmp(mode, "mul")) {
        acc = 1;
        for (long i = 0; i < MUL_N; i++) {
            u128 v = (unsigned long)acc ^ (unsigned long)i;
            acc *= (v | 1);
        }
    } else if (!strcmp(mode, "div")) {
        u128 big = ~(u128)0;
        acc = 0;
        for (long i = 0; i < DIV_N; i++) {
            u128 v = (unsigned long)acc ^ (unsigned long)i;
            acc += big / (v | 1);
        }
    } else {
        fprintf(stderr, "unknown mode: %s\n", mode);
        return 1;
    }
    printf("%llu:%llu\n", (unsigned long long)(acc >> 64), (unsigned long long)acc);
    return 0;
}
