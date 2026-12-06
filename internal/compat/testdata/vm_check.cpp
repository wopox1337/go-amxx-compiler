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

uint32_t read32(const unsigned char *p) {
  return uint32_t(p[0]) | (uint32_t(p[1]) << 8) | (uint32_t(p[2]) << 16) | (uint32_t(p[3]) << 24);
}

int main(int argc, char **argv) {
  if (argc < 2 || (argc - 2) % 3 != 0)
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
  AMX vm{};
  if (int err = amx_Init(&vm, image.data())) {
    fprintf(stderr, "amx_Init: %d\n", err);
    return 7;
  }
  if (int err = amx_Register(&vm, nullptr, 0)) {
    fprintf(stderr, "amx_Register: %d\n", err);
    return 8;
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
    if (int err = amx_FindPublic(&vm, probe.name, &index)) {
      fprintf(stderr, "amx_FindPublic(%s): %d\n", probe.name, err);
      return 8;
    }
    if (int err = amx_Push(&vm, probe.input)) {
      fprintf(stderr, "amx_Push(%s): %d\n", probe.name, err);
      return 9;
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
