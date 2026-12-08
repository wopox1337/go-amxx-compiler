#!/usr/bin/env python3
"""Adapt ccgo output at the Go boundaries of the Pawn compiler."""

import re
import sys
from pathlib import Path


def replace_once(text, old, new):
    if text.count(old) != 1:
        raise ValueError(f"expected exactly one occurrence of {old!r}")
    return text.replace(old, new)


def route_output(text):
    """Route diagnostics and XML reports through invocation-owned Go writers."""
    stdout = r"(?:libc\.Xstdout|libc\.X__stdoutp|libc\.X__acrt_iob_func\(tls, uint32\(1\)\))"
    text, count = re.subn(
        rf"libc\.Xfprintf\(tls, {stdout}, ", "writeDiagnostic(tls, ", text
    )
    if count != 1:
        raise ValueError("could not redirect include trace")
    start = text.index("\t\tfrep = libc.")
    end = text.index("\n\t\tif sc_documentation !=", start)
    report = text[start:end]
    path = re.search(r"frep = libc\.Xfopen\(tls, (bp\+\d+),", report)[1]
    text = text[:start] + f"\t\twriteReport(tls, {path})" + text[end:]
    text = replace_once(text, "root uintptr, log uintptr, sourcefile uintptr",
                        "root uintptr, log reportWriter, sourcefile uintptr")
    text = text.replace("libc.Xfprintf(tls, log,", "writeFormatted(tls, log,")
    text = text.replace("libc.Xfputs(tls, sc_documentation, log)", "writeReportText(log, sc_documentation)")
    return text


def route_auxiliary_inputs(text, windows):
    # Old native stream helpers have already been removed. Only these three
    # translated functions may still own or read an auxiliary C FILE.
    find_calls = {
        "parserespf": (
            ("libc.Xfopen(tls, ", "openCompilerInput(tls, ", 1),
            ("libc.Xfseek(tls, ", "seekCompilerInput(tls, ", 2),
            ("libc.Xftell(tls, fp)", "int32(tellCompilerInput(tls, fp))" if windows else "tellCompilerInput(tls, fp)", 1),
            ("libc.Xfread(tls, string1, uint64(1), ", "readCompilerInput(tls, string1, ", 1),
            ("libc.Xfclose(tls, ", "closeCompilerInput(tls, ", 1),
        ),
        "cp_readline": (("libc.Xfgetc(tls, ", "getCompilerInputByte(tls, ", 1),),
        "cp_set": (
            ("libc.Xfopen(tls, ", "openCompilerInput(tls, ", 5),
            ("libc.Xfclose(tls, ", "closeCompilerInput(tls, ", 1),
        ),
    }
    for name, calls in find_calls.items():
        def replace_calls(match):
            body = match[0]
            for old, replacement, expected in calls:
                count = body.count(old)
                if count != expected:
                    raise ValueError(f"{name}: expected {expected} {old!r} calls, found {count}")
                body = body.replace(old, replacement)
            return body

        text, count = re.subn(rf"(?ms)^func {name}\(.*?^}}", replace_calls, text)
        if count != 1:
            raise ValueError(f"could not locate {name} for auxiliary input routing")
    residual = re.search(r"libc\.X(?:fopen|fclose|fseek|ftell|fread|fgetc)\(tls, ", text)
    if residual:
        raise ValueError(f"unclassified C FILE call after auxiliary input routing: {residual[0]}")
    return text


def route_codepage_scan(text):
    start = text.index("func cp_set(")
    end = text.index("func cp_translate(", start)
    codepage, count = re.subn(
        r"libc\.Xsscanf\(tls, ptr, __ccgo_ts\+\d+, libc\.VaList\(bp\+\d+, (bp\+\d+), (bp\+\d+)\)\)",
        r"scanCompilerCodepageEntry(ptr, \1, \2)", text[start:end])
    if count != 1:
        raise ValueError("could not redirect Darwin/Windows codepage integer scanning")
    return text[:start] + codepage + text[end:]


def route_raw_emission(text):
    """Observe the translated tpEMIT branch, not the assembly it writes."""
    start = text.index("func command(")
    end = text.index("\n}", start)
    body = text[start:end]
    matches = re.findall(r"(?m)^\tcase int32\(tpEMIT\):\n\t\tgoto (_[0-9]+)$", body)
    if len(matches) != 1:
        raise ValueError("could not identify the raw emission directive branch")
    label = "\n" + matches[0] + ":\n"
    body = replace_once(body, label, label + "\tnoteRawEmission(tls)\n")
    return text[:start] + body + text[end:]


def adapt(text, windows, darwin=False):
    text = text.replace("tls.Longjmp(", "jump(")
    text = text.replace("libc.Xvprintf(tls,", "writeDiagnostic(tls,")
    text = text.replace("libc.Xstrtok(tls,", "pawn_strtok(tls,")
    text = route_output(text)
    text = route_raw_emission(text)
    text = replace_once(text, "libc.Xputc(tls, 0, fout)", "writeBinaryPadding(tls, fout)")
    for remove in ("libc.Xremove", "libc.X_unlink"):
        text = text.replace(remove + "(tls,", "removeCompilerFile(tls,")
    text = replace_once(
        text,
        "\tv1 = libc.Xsetjmp(tls, uintptr(unsafe.Pointer(&errbuf)))\n"
        "\tjmpcode = v1\n\tif v1 != 0 {\n\t\tgoto cleanup\n\t}",
        "\tjmpcode = catch(uintptr(unsafe.Pointer(&errbuf)), func() {",
    )
    start = text.index("\tjmpcode = catch(")
    end = text.index("\ncleanup:\n\t;", start)
    text = (
        text[:start]
        + text[start:end].replace("goto cleanup", "return")
        + "\n\t})"
        + text[end + len("\ncleanup:\n\t;") :]
    )

    # Assembly can raise a fatal diagnostic. Close open outputs before
    # entering the separate stack reporting phase regardless of its status.
    open_catch = "\tjmpcode = max(jmpcode, catch(uintptr(unsafe.Pointer(&errbuf)), func() {\n"
    close_catch = "\n\t}))\n"
    assembly = text.index("\t/* write the binary file (the file is already open) */", start)
    close_outputs = text.index("\n\tif outf !=", assembly)
    report = text.index("\n\tif errnum == 0 && libc.Xstrlen", close_outputs)
    finish = text.index("\n\tif inpfname !=", report)
    text = (
        text[:assembly]
        + open_catch + text[assembly:close_outputs] + close_catch
        + text[close_outputs:report] + "\n"
        + open_catch + text[report:finish] + close_catch
        + text[finish:]
    )

    if not windows:
        text, count = re.subn(
            r"buffer = libc\.Xstrdup\(tls, __ccgo_ts\+\d+\)\n"
            r"\s*libc\.Xclose\(tls, libc\.Xmkstemp\(tls, buffer\)\)\n"
            r"\s*tname = buffer\n\s*ftmp = pc_createsrc\(tls, tname\)",
            "tname, ftmp = newCombinedSource(tls)", text)
        if count != 1:
            raise ValueError("could not redirect the multi-source temporary file")

    text, count = re.subn(
        r"pc_writesrc\(tls, ftmp, __ccgo_ts\+\d+\)\n"
        r"\s*pc_writesrc\(tls, ftmp, sname\)\n"
        r"\s*pc_writesrc\(tls, ftmp, __ccgo_ts\+\d+\)",
        "writeCombinedSourceHeader(tls, ftmp, sname)", text)
    if count != 1:
        raise ValueError("could not redirect the multi-source file directive")

    # #file can change inpfname to a real source path. The Go invocation
    # already owns cleanup of the reserved temporary path.
    text, count = re.subn(
        r"\t\tif get_sourcefile\(tls, int32\(1\)\) != libc.UintptrFromInt32\(0\) \{\n"
        r"\t\t\tremoveCompilerFile\(tls, inpfname\)\n"
        r'\t\t\} /\* the "input file" was in fact a temporary file \*/\n', "", text)
    if count != 1:
        raise ValueError("could not remove unsafe cleanup of the mutable input name")

    # The error file is a legacy text stream, including CRLF on Windows.
    start = text.index("\t\tfp = libc.Xfopen(tls, uintptr(unsafe.Pointer(&errfname)),")
    end = text.index("\n\t} /* if */", start)
    text = (
        text[:start]
        + "\t\tappendDiagnosticFile(tls, uintptr(unsafe.Pointer(&errfname)), filename, errstart, errline, number, pre, msg, argptr)"
        + text[end:]
    )

    # Virtual builds must not read the ambient config or codepage files.
    text = replace_once(text, "if libc.Xaccess(tls, bp, int32(4)) == 0 {",
                        "if !tls.ignoreConfig && canReadCompilerConfig(tls, bp) {")
    text = replace_once(text, "/* try to open the file as-is */",
                        "if tls.input != nil {\n\t\treturn 0\n\t}\n\t/* try to open the file as-is */")

    text = replace_once(text, "inpfname = duplicatestring(tls, name) /* set name of include file */",
                        "canonicalVirtualSource(tls, name)\n\tinpfname = duplicatestring(tls, name) /* set name of include file */")
    start = text.index("inpf_org = pc_opensrc(")
    next_line = text.index("freading =", start)
    text = text[:next_line] + "canonicalVirtualSource(tls, inpfname)\n\tfreading =" + text[next_line + len("freading ="):]
    start = text.index("func plungefile(")
    end = text.index("func check_empty(", start)
    text = text[:start] + replace_once(text[start:end], "libc.Xstrrchr(tls, inpfname, ",
                                       "lookupSourceSeparator(tls, inpfname, ") + text[end:]

    # Consumers can receive numbered diagnostics before the legacy formatter.
    diagnostic = text.index("\n", text.index("func pc_error("))
    text = text[:diagnostic] + (
        "\n\tif reportDiagnostic(tls, number, message, filename, firstline, lastline, argptr) {"
        "\n\t\treturn 0"
        "\n\t}"
    ) + text[diagnostic:]

    text = replace_once(
        text,
        "func error1(tls *libc.TLS, number int32, va uintptr) (r int32) {\n"
        "\tbp := tls.Alloc(48)\n\tdefer tls.Free(48)",
        "func error1(tls *libc.TLS, number int32, va uintptr) (r int32) {",
    )

    # Go restarts the assembler at its entry point after a compaction failure.
    text = replace_once(text, "func assemble(", "func assembleImage(")
    start = text.index("\t/* if compression failed, restart the assembly")
    end = text.index("\t/* verify that the opcode", start)
    text = text[:start] + text[end:]

    # Most peephole patterns start with a literal opcode. Reject a mismatch
    # before matchsequence allocates scratch buffers and initializes captures.
    start = text.index("\n", text.index("func matchsequence("))
    text = text[:start] + (
        "\n\tif !matchesOpcodePrefix(start, end, _pattern) {"
        "\n\t\t*(*int32)(match_length) = 0"
        "\n\t\treturn FALSE"
        "\n\t}"
    ) + text[start:]

    # Apply artifact-only path mappings before falling back to Pawn's original
    # basename behavior. File lookup and diagnostics still use physical paths.
    for name, hook in (
        ("inst_file_name", "mappedSourceMacro(tls, file, strip_path)"),
        ("inst_binary_name", 'mappedFileMacro(tls, "__BINARY__", binfname)'),
    ):
        start = text.index("\n", text.index(f"func {name}("))
        text = text[:start] + (
            f"\n\tif {hook} {{"
            "\n\t\treturn\n\t}"
        ) + text[start:]
    text = replace_once(text, "pc_writeasm(tls, outf, name)", "writeListingPath(tls, name)")

    # Debug structures must use their packed wire layout on every platform.
    text = replace_once(text, "append_dbginfo(tls, fout)", "appendDebugInfo(tls, fout)")
    # Keep the symbol formatter and store its result directly in the Go table.
    start = text.index("func insert_dbgsymbol(")
    end = text.index("\n}\n", start)
    producer = replace_once(text[start:end], " (r uintptr) {", " {")
    producer = replace_once(
        producer,
        "return insert_string(tls, uintptr(unsafe.Pointer(&dbgstrings)), bp)",
        "appendDebugSymbol(tls, bp)",
    )
    producer = replace_once(producer, "\n\treturn libc.UintptrFromInt32(0)", "")
    text = text[:start] + producer + text[end:]
    replaced = (
        "append_dbginfo", "insert_dbgfile", "insert_dbgline", "get_dbgstring", "delete_dbgstringtable",
        "warning_options", "warning_pragma",
        "setconfig", "inst_datetime_defines",
        "pc_opensrc", "pc_createsrc", "pc_closesrc", "pc_resetsrc",
        "pc_readsrc", "pc_writesrc", "pc_getpossrc", "pc_eofsrc",
        "pc_openasm", "pc_closeasm", "pc_resetasm", "pc_writeasm", "pc_readasm",
        "pc_openbin", "pc_closebin", "pc_resetbin", "pc_writebin", "pc_lengthbin",
        "mfcreate", "mfclose", "mfdump", "mflength", "mfseek", "mfgets", "mfputs", "mfread", "mfwrite",
        "memfile_creat", "memfile_destroy", "memfile_seek", "memfile_tell", "memfile_read", "memfile_write",
    )
    if windows:
        # modernc's Windows _assert does not print the predicate or location.
        # Keep the fatal failure, but include that context in the Go panic.
        text = text.replace("libc.X_assert(tls, ", "failWindowsCompilerAssertion(")
        replaced += ("pawn_temp_source", "pawn_strtok", "pawn_notify", "pawn_changedir", "pawn_iswindow")
    if windows or darwin:
        # These modernc targets do not support scanf %i for codepage rows.
        text = route_codepage_scan(text)
    for name in replaced:
        text, count = re.subn(rf"(?ms)^func {name}\(.*?^}}\n\n", "", text)
        if count != 1:
            raise ValueError(f"could not replace {name}")

    # Old native stream helpers still contain FILE calls until their bodies
    # are removed above. Redirect only the remaining auxiliary reads.
    text = route_auxiliary_inputs(text, windows)
    return replace_once(text, "delete_dbgstringtable(tls)", "resetDebugInfo(tls)")


if __name__ == "__main__":
    path = Path(sys.argv[1])
    path.write_text(adapt(path.read_text(), path.name.startswith("core_windows_"),
                          path.name.startswith("core_darwin_")))
