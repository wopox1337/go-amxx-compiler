#pragma semicolon 1
#include "active-config.inc"
#define MODE WANT_MODE
#define PATTERN(%1) (%1)

#if 0
    #include "must-not-load.inc"
    #define FEATURE 0
    public inactive_only() { return 0; }
#elseif (MODE == 0x2) && defined(FEATURE) && defined PATTERN
    #define SELECTED 1
    public compiler_selected() { return 1; }
#else
    #define SELECTED 0
    public fallback_only() { return 0; }
#endif

#if SELECTED && !0 && (0 < 2 >= 1) && ((6 & 2) == 2)
    public main() { return compiler_selected(); }
#else
    public main() { return 0; }
#endif
