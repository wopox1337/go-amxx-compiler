#include <algorithm>
#include <cstdint>
#include <cstdio>
#include <cstring>
#include <vector>
#include <zlib.h>
#include "amx.h"

uint32_t read32(const unsigned char *p) {
  return uint32_t(p[0]) | (uint32_t(p[1]) << 8) | (uint32_t(p[2]) << 16) | (uint32_t(p[3]) << 24);
}

int main(int argc, char **argv) {
  if (argc != 2)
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
  int index = 0;
  if (int err = amx_FindPublic(&vm, "pawn_probe", &index)) {
    fprintf(stderr, "amx_FindPublic: %d\n", err);
    return 8;
  }
  cell result = 0;
  int err = amx_Exec(&vm, &result, index);
  if (err || result != 29) {
    fprintf(stderr, "amx_Exec: %d, result: %d\n", err, result);
    return 9;
  }
  amx_Cleanup(&vm);
  printf("AMX VM executed pawn_probe and returned %d\n", result);
}
