#pragma semicolon 1
#pragma ctrlchar 0x5C
#include "dialect_values.inc"

#if defined TOOLCHAIN_DIALECT_ENABLED
public plugin_init() {
    new text[] = "quote: \"";
    new literal = '\n';
    return FROM_HEADER + literal + text[7];
}
#else
// The compiler ignores this branch, but editor tools must retain it.
public inactive() { return [ unfinished ]; }
#endif

#pragma ctrlchar
public after_reset() {
    new text[] = "quote: ^"";
    return text[7];
}
