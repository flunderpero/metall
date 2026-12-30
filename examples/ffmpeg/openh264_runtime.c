// The parts of the C++ runtime that OpenH264 needs.
//
// It uses no other part of the C++ library, so with this file a program that
// links it does not depend on one. The names are the mangled ones of C++.
#include <stdlib.h>

// operator new(unsigned long)
void *_Znwm(size_t size) {
    void *p = malloc(size);
    if (p == NULL) {
        abort();
    }
    return p;
}

// operator delete(void *)
void _ZdlPv(void *p) {
    free(p);
}

void __cxa_pure_virtual(void) {
    abort();
}
