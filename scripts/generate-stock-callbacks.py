#!/usr/bin/env python3
"""Regenerate the conservative lint arities from the pinned AMX Mod X source."""
import argparse
import hashlib
from pathlib import Path
import re
import subprocess

REVISION = "edfa842d75d261bce362d40642a8c9731f75529e"
FM_PINS = {
    "plugins/include/fakemeta_const.inc": "00196dbf08e736cbd2a54660f7f809256476c10dee165ff4d9b378b0dca7cd57",
    "modules/fakemeta/forward.h": "3cb62799c8ab1be093f4a0b31e5054b0bad3812efc8fb291d1a7e66c627d39ef",
    "modules/fakemeta/forward.cpp": "5f31db548c60d9c4b638fb66dfd3e7caf25abb0b9a9233d8eac0b28cbd03dd73",
}
HAM_PINS = {
    "plugins/include/ham_const.inc": "1155117ebcb48522614879407ae11dea6b66f5973dfc379127bcb052e2092971",
    "modules/hamsandwich/ham_const.h": "87bcc3a25e69796d6e3bad0cd0e147e226b714e42070f5defac70f67c2dc18d5",
    "modules/hamsandwich/hook_native.cpp": "523c9a4069b5354bc3f2c8cf6febc994d22617c93137adefe697832ffdbe9232",
    "modules/hamsandwich/hook_create.cpp": "3dccfcac484935c435ecfb29e55156e2bc8dd684d73c12c065a7e6df668767ee",
}
OUTPUT_DIR = Path(__file__).resolve().parents[1] / "internal/pawnlint"


def pinned_text(root, relative, expected):
    data = (root / relative).read_bytes()
    if hashlib.sha256(data).hexdigest() != expected:
        raise ValueError(f"{relative} does not match pinned revision {REVISION}")
    return data.decode("utf-8").replace("\r\n", "\n")


def without_comments(text):
    return re.sub(r"/\*.*?\*/|//[^\n]*", "", text, flags=re.S)


def selectors(text, first, prefix):
    matches = [
        body for body in re.findall(r"(?ms)^enum(?:[ \t]+Ham)?\s*\{(.*?)^\}", without_comments(text))
        if re.search(rf"(?m)^[ \t]*{first}\b", body)
    ]
    if len(matches) != 1:
        raise ValueError(f"could not identify exactly one {prefix} selector enum")
    index = -1
    members = {}
    for item in matches[0].split(","):
        item = item.strip()
        if not item or (prefix == "Ham_" and item == "HAM_LAST_ENTRY_DONT_USE_ME_LOL"):
            continue
        member = re.fullmatch(rf"({prefix}\w+)(?:\s*=\s*(\d+))?", item)
        if member is None or member[1] in members:
            raise ValueError(f"unrecognized selector enum member {item!r}")
        index = int(member[2]) if member[2] is not None else index + 1
        members[member[1]] = index
    return members


def fakemeta_registrations(text, pawn, native):
    # Limit the proof to the switch in register_forward and stop at a
    # preprocessor directive rather than trying to evaluate that branch.
    body = text.split("static cell AMX_NATIVE_CALL register_forward(", 1)[1]
    body = body.split("static cell AMX_NATIVE_CALL unregister_forward(", 1)[0]
    body = body.split("switch (func)", 1)[1]
    body = re.split(r"(?m)^[ \t]*#|^[ \t]*default:", body, maxsplit=1)[0]
    straight_case = re.compile(
        r"(?m)^[ \t]*case[ \t]+(FM_\w+):[ \t]*\n"
        r"[ \t]*fId = MF_RegisterSPForwardByName\(amx, funcname,"
        r"((?:[ \t]*FP_(?:CELL|STRING|ARRAY|FLOAT),)*)[ \t]*FP_DONE\);[ \t]*\n"
        r"[ \t]*(?:ENGHOOK|DLLHOOK|NEWDLLHOOK)\(\w+\);[ \t]*\n"
        r"[ \t]*break;"
    )
    arities = {}
    for name, signature in straight_case.findall(body):
        if name not in pawn or native.get(name) != pawn[name]:
            continue  # Do not infer aliases from a similar name or an ordinal.
        if name in arities:
            raise ValueError(f"multiple registrations for {name}")
        arities[name] = signature.count("FP_")
    if len(arities) != 124:
        raise ValueError(f"expected 124 directly proved registrations, got {len(arities)}")
    return arities


def ham_registrations(table, factories, pawn, native):
    table = without_comments(table).split("hook_t hooklist[]", 1)[1]
    table = table.split("};", 1)[0].split("{", 1)[1]
    rows = []
    for line in table.splitlines():
        if not line.strip():
            continue
        row = re.fullmatch(r'\s*\{\s*V\("(\w+)",\s*(\w+)\)\s*\},\s*', line)
        if row:
            rows.append(row.groups())
        elif re.fullmatch(r'\s*\{\s*V_REMOVED\("\w+"\)\s*\},\s*', line):
            rows.append((None, None))  # Keep the ordinal; never diagnose this hook.
        else:
            raise ValueError(f"unknown Ham dispatch table row {line!r}")
    if len(rows) != len(pawn) or len(rows) != len(native):
        raise ValueError("Ham dispatch table length does not match the selector enums")
    fixed_factories = {}
    for factory, signature in re.findall(
        r"(?m)^int Create_(\w+)\(AMX \*amx, const char \*func\)\s*\{\s*"
        r"return MF_RegisterSPForwardByName\(amx, func,"
        r"((?:[ \t]*FP_(?:CELL|STRING|ARRAY|FLOAT),)*)[ \t]*FP_DONE\);\s*\}",
        without_comments(factories),
    ):
        if factory in fixed_factories:
            raise ValueError(f"multiple fixed factories for {factory}")
        fixed_factories[factory] = signature.count("FP_")
    arities = {}
    for name, ordinal in pawn.items():
        if native.get(name) != ordinal or not 0 <= ordinal < len(rows):
            continue
        key, factory = rows[ordinal]
        if name[4:].lower() != key or factory not in fixed_factories:
            continue  # Do not infer aliases, removed hooks or complex factories.
        arities[name] = fixed_factories[factory]
    if len(arities) != 428:
        raise ValueError(f"expected 428 directly proved Ham registrations, got {len(arities)}")
    return arities


def render(name, arities):
    entries = "".join(f'\t"{selector}": {arity},\n' for selector, arity in sorted(arities.items()))
    return subprocess.run(
        ["gofmt"], check=True, capture_output=True,
        input=(f"// Code generated by scripts/generate-stock-callbacks.py; DO NOT EDIT.\n"
               f"// AMX Mod X {REVISION}: matching Pawn/C++ selectors with fixed registration.\n"
               f"\npackage pawnlint\n\nvar {name} = map[string]int{{\n{entries}}}\n").encode(),
    ).stdout


def generate(root):
    inc, header, cpp = (pinned_text(root, path, digest) for path, digest in FM_PINS.items())
    fakemeta = fakemeta_registrations(cpp, selectors(inc, "FM_PrecacheModel", "FM_"),
                                     selectors(header, "FM_PrecacheModel", "FM_"))
    inc, header, table, factories = (pinned_text(root, path, digest) for path, digest in HAM_PINS.items())
    ham = ham_registrations(table, factories, selectors(inc, "Ham_Spawn", "Ham_"),
                            selectors(header, "Ham_Spawn", "Ham_"))
    return {
        "stock_fakemeta_arities.go": render("stockFakemetaArities", fakemeta),
        "stock_ham_arities.go": render("stockHamArities", ham),
    }


if __name__ == "__main__":
    cli = argparse.ArgumentParser(description=__doc__)
    cli.add_argument("sdk_root", type=Path, help="checkout of the pinned AMX Mod X source")
    cli.add_argument("--check", action="store_true", help="compare against the committed Go file")
    args = cli.parse_args()
    try:
        for name, data in generate(args.sdk_root).items():
            output = OUTPUT_DIR / name
            if args.check:
                if output.read_bytes() != data:
                    raise ValueError(f"{output.name} is out of sync")
            else:
                output.write_bytes(data)
    except (ValueError, IndexError, OSError, subprocess.SubprocessError) as error:
        cli.exit(1, f"generation failed: {error}\n")
