#include <algorithm>
#include <cstdint>
#include <cstdio>
#include <cerrno>
#include <cstdlib>
#include <limits>
#include <iterator>
#include <cstring>
#include <vector>
#include <zlib.h>
#include "amx.h"
#include "vm_stock_dod.h"

uint32_t read32(const unsigned char *p) {
  return uint32_t(p[0]) | (uint32_t(p[1]) << 8) | (uint32_t(p[2]) << 16) | (uint32_t(p[3]) << 24);
}

struct NativeStep { cell bytes; cell code; cell before; };
static std::vector<NativeStep> native_trace;

static cell AMX_NATIVE_CALL trace_step(AMX *vm, cell *params) {
  cell *address = nullptr;
  if (params[0] != 2 * sizeof(cell) || amx_GetAddr(vm, params[2], &address) != AMX_ERR_NONE) {
    amx_RaiseError(vm, AMX_ERR_NATIVE);
    return 0;
  }
  native_trace.push_back({params[0], params[1], *address});
  *address += params[1];
  return 1;
}

// A fresh VM is initialized for this fixture. Calls within it deliberately
// reuse the VM to exercise global reference writes as well as local writes.
static int check_optimizer_effects(AMX *vm) {
  int index = 0;
  if (amx_FindPublic(vm, "optimizer_effects", &index) != AMX_ERR_NONE)
    return 8;
  const cell bytes = 2 * sizeof(cell);
  const std::vector<NativeStep> traces[] = {
    {{bytes, 3, 100}, {bytes, 2, 10}},
    {{bytes, 1, 10}, {bytes, 3, 100}, {bytes, 2, 12}, {bytes, 4, 103}},
  };
  const cell returns[] = {23103, 25107};
  for (cell mode : {0, 1}) {
    native_trace.clear();
    if (amx_Push(vm, mode) != AMX_ERR_NONE)
      return 9;
    cell result = 0;
    const int status = amx_Exec(vm, &result, index);
    if (status != AMX_ERR_NONE || result != returns[mode] ||
        native_trace.size() != traces[mode].size()) {
      fprintf(stderr, "effect probe %d: status %d, return %d, calls %zu\n",
              mode, status, result, native_trace.size());
      return 10;
    }
    printf("AMX VM optimizer_effects(%d) returned %d;", mode, result);
    for (size_t i = 0; i < native_trace.size(); ++i) {
      const auto &got = native_trace[i];
      const auto &want = traces[mode][i];
      if (got.bytes != want.bytes || got.code != want.code || got.before != want.before) {
        fprintf(stderr, "effect probe %d call %zu: bytes=%d code=%d before=%d\n",
                mode, i, got.bytes, got.code, got.before);
        return 10;
      }
      printf(" native(bytes=%d, code=%d, before=%d)", got.bytes, got.code, got.before);
    }
    putchar('\n');
  }
  return 0;
}

// Two exercised paths consume the emitted argument. The negative mode
// takes the other branch and records a different original native effect.
static int check_zero_push(AMX *vm) {
  int index = 0;
  if (amx_FindPublic(vm, "optimizer_zero_push", &index) != AMX_ERR_NONE)
    return 8;
  const cell bytes = 2 * sizeof(cell);
  const cell modes[] = {-3, 0, 7};
  const cell returns[] = {12, 10, 17};
  const std::vector<NativeStep> traces[] = {
    {{bytes, 5, 10}},
    {{bytes, 0, 10}, {bytes, 0, 10}},
    {{bytes, 0, 10}, {bytes, 7, 10}},
  };
  for (size_t i = 0; i < 3; ++i) {
    native_trace.clear();
    if (amx_Push(vm, modes[i]) != AMX_ERR_NONE)
      return 9;
    cell result = 0;
    const int status = amx_Exec(vm, &result, index);
    if (status != AMX_ERR_NONE || result != returns[i] || native_trace.size() != traces[i].size()) {
      fprintf(stderr, "zero-push probe %d: status %d, return %d, calls %zu\n",
              modes[i], status, result, native_trace.size());
      return 10;
    }
    printf("AMX VM optimizer_zero_push(%d) returned %d;", modes[i], result);
    for (size_t j = 0; j < native_trace.size(); ++j) {
      const auto &got = native_trace[j], &want = traces[i][j];
      if (got.bytes != want.bytes || got.code != want.code || got.before != want.before)
        return 10;
      printf(" native(bytes=%d, code=%d, before=%d)", got.bytes, got.code, got.before);
    }
    putchar('\n');
  }
  return 0;
}

int main(int argc, char **argv) {
  const bool effects = argc == 3 && strcmp(argv[2], "--effects") == 0;
  const bool zero_push = argc == 3 && strcmp(argv[2], "--zero-push") == 0;
  const bool stock_dod_probe = argc == 3 && strcmp(argv[2], "--stock-dod") == 0;
  if (argc < 2 || (!effects && !zero_push && !stock_dod_probe && (argc - 2) % 3 != 0))
    return 2;
  FILE *fp = fopen(argv[1], "rb");
  unsigned char header[24];
  if (!fp || fread(header, 1, sizeof(header), fp) != sizeof(header))
    return 3;
  if (memcmp(header, "XXMA\0\3\1\4", 8) != 0 || read32(header + 20) != 24)
    return 4;
  std::vector<unsigned char> packed(read32(header + 8));
  if (fread(packed.data(), 1, packed.size(), fp) != packed.size())
    return 5;
  fclose(fp);
  unsigned long image_size = read32(header + 12);
  std::vector<unsigned char> image(std::max<uint32_t>(uint32_t(image_size), read32(header + 16)));
  if (uncompress(image.data(), &image_size, packed.data(), packed.size()) != Z_OK)
    return 6;
  if (stock_dod_probe)
    return stock_dod::check(image);
  AMX vm{};
  if (int err = amx_Init(&vm, image.data())) {
    fprintf(stderr, "amx_Init: %d\n", err);
    return 7;
  }
  const AMX_NATIVE_INFO effect_natives[] = {{"trace_step", trace_step}};
  const bool uses_natives = effects || zero_push;
  if (int err = amx_Register(&vm, uses_natives ? effect_natives : nullptr, uses_natives ? 1 : 0)) {
    fprintf(stderr, "amx_Register: %d\n", err);
    return 8;
  }
  if (uses_natives) {
    const int result = effects ? check_optimizer_effects(&vm) : check_zero_push(&vm);
    amx_Cleanup(&vm);
    return result;
  }
  struct Probe { const char *name; cell input; cell expected; };
  const Probe defaults[] = {
    {"pawn_probe", 8, 29},
    {"pawn_arrays", 5, 32},
    {"pawn_switch", 6, 106},
    {"pawn_switch", 9, 209},
    {"pawn_switch", 7, -7},
    {"pawn_logic", 0, 0},
    {"pawn_logic", 1, 11},
    {"pawn_shadow", 0, 29},
    {"pawn_global", 0, 11},
    {"pawn_state", 5, 8},
    {"pawn_float", 0, 0x40480000},
    {"pawn_float", 1, 0x3f800000},
    {"pawn_operator", 3, 5},
  };
  std::vector<Probe> cases;
  if (argc == 2) {
    cases.assign(std::begin(defaults), std::end(defaults));
  } else {
    auto number = [](const char *text, cell &value) {
      char *end = nullptr;
      errno = 0;
      const auto parsed = std::strtol(text, &end, 10);
      if (errno || end == text || *end != '\0' ||
          parsed < std::numeric_limits<cell>::min() || parsed > std::numeric_limits<cell>::max())
        return false;
      value = cell(parsed);
      return true;
    };
    for (int i = 2; i < argc; i += 3) {
      Probe probe{argv[i], 0, 0};
      if (!number(argv[i + 1], probe.input) || !number(argv[i + 2], probe.expected)) {
        fprintf(stderr, "Invalid probe for %s\n", probe.name);
        return 2;
      }
      cases.push_back(probe);
    }
  }
  for (const auto &probe : cases) {
    int index = 0;
    if (strcmp(probe.name, "@main") == 0) {
      index = AMX_EXEC_MAIN;
    } else {
      if (int err = amx_FindPublic(&vm, probe.name, &index)) {
        fprintf(stderr, "amx_FindPublic(%s): %d\n", probe.name, err);
        return 8;
      }
      if (int err = amx_Push(&vm, probe.input)) {
        fprintf(stderr, "amx_Push(%s): %d\n", probe.name, err);
        return 9;
      }
    }
    cell result = 0;
    int err = amx_Exec(&vm, &result, index);
    if (err || result != probe.expected) {
      fprintf(stderr, "%s(%d): status %d, result %d, expected %d\n",
              probe.name, probe.input, err, result, probe.expected);
      return 10;
    }
    printf("AMX VM executed %s(%d) and returned %d\n", probe.name, probe.input, result);
  }
  amx_Cleanup(&vm);
}
