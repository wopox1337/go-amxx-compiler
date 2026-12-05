#!/usr/bin/env python3
"""Declare callbacks whose Windows implementations live in Go."""

from pathlib import Path

header = Path("sc.h")
text = header.read_text()
text = text.replace(
    "#include <setjmp.h>",
    """typedef void *jmp_buf[1];
  int setjmp(jmp_buf env);
  void longjmp(jmp_buf env, int code);""",
)
header.write_text(text)

main = Path("sc1.c")
text = main.read_text()
text = text.replace(
    "#define VERSION_STR",
    """char *pawn_temp_source(void) { return NULL; }
char *pawn_strtok(char *input, const char *delimiters) { return NULL; }
void pawn_notify(void *window, int result) { }
void pawn_changedir(const char *path) { }
int pawn_iswindow(void *window) { return 0; }

#define VERSION_STR""",
)
text = text.replace('_tempnam(NULL,"pawn")', "pawn_temp_source()")
text = text.replace(
    'PostMessage(hwndFinish,RegisterWindowMessage("PawnNotify"),retcode,0L)',
    "pawn_notify(hwndFinish,retcode)",
)
text = text.replace("=strtok(", "=pawn_strtok(")
text = text.replace("IsWindow(", "pawn_iswindow(")
start = text.index("#if defined dos_setdrive\n      case 'D':")
end = text.index("#endif", start) + len("#endif")
text = text[:start] + """      case 'D':
        pawn_changedir(option_value(ptr));
        break;""" + text[end:]
main.write_text(text)
