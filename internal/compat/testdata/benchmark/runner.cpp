#include <algorithm>
#include <chrono>
#include <cstdint>
#include <cstdio>
#include <cstdlib>
#include <cstring>
#include <fstream>
#include <stdexcept>
#include <vector>
#include <zlib.h>
#include "amx.h"

#ifdef AMXX_BENCH_COUNT
static uint64_t dispatches;
static unsigned peak;
extern "C" void amxx_bench_step(int stack_base, int stk) {
    ++dispatches;
    if (stack_base >= stk)
        peak = std::max(peak, unsigned(stack_base - stk));
}
#endif

static uint32_t u32(const unsigned char *p) {
    return uint32_t(p[0]) | uint32_t(p[1]) << 8 | uint32_t(p[2]) << 16 | uint32_t(p[3]) << 24;
}

static int64_t number(const char *arg) {
    char *end = nullptr;
    long long value = std::strtoll(arg, &end, 10);
    if (end == arg || *end != '\0' || value < INT32_MIN || value > INT32_MAX)
        throw std::runtime_error("invalid numeric argument");
    return value;
}

int main(int argc, char **argv) {
    try {
        if (argc != 6)
            throw std::runtime_error("usage: runner FILE PUBLIC INPUT EXPECTED CALLS");
        const auto input = cell(number(argv[3])), expected = cell(number(argv[4]));
        const auto calls = number(argv[5]);
        if (calls < 1 || calls > 1000000)
            throw std::runtime_error("calls must be from 1 to 1000000");
        std::ifstream stream(argv[1], std::ios::binary | std::ios::ate);
        const auto length = stream.tellg();
        constexpr uint32_t limit = 16 * 1024 * 1024;
        if (length < 24 || length > limit)
            throw std::runtime_error("unexpected AMXX file size");
        std::vector<unsigned char> packed(static_cast<size_t>(length));
        stream.seekg(0);
        if (!stream.read(reinterpret_cast<char *>(packed.data()), length) ||
            std::memcmp(packed.data(), "XXMA\0\3\1\4", 8) != 0 ||
            u32(packed.data() + 20) != 24 || u32(packed.data() + 8) != packed.size() - 24)
            throw std::runtime_error("expected a single 32-bit AMXX image");
        unsigned long image_size = u32(packed.data() + 12);
        uint32_t memory_size = u32(packed.data() + 16);
        if (image_size < sizeof(AMX_HEADER) || image_size > limit || memory_size > limit)
            throw std::runtime_error("unexpected unpacked image size");
        std::vector<unsigned char> image(std::max<uint32_t>(uint32_t(image_size), memory_size));
        if (uncompress(image.data(), &image_size, packed.data() + 24, packed.size() - 24) != Z_OK)
            throw std::runtime_error("AMXX decompression failed");
        const auto code = u32(image.data() + 12);
        const auto data = u32(image.data() + 16);
        if (data < code || data > image.size())
            throw std::runtime_error("invalid code/data boundaries");
        AMX vm{};
        int index = 0;
        if (amx_Init(&vm, image.data()) || amx_Register(&vm, nullptr, 0) || amx_FindPublic(&vm, argv[2], &index))
            throw std::runtime_error("cannot initialize the original VM or find workload");
        const auto run = [&] {
            cell result = 0;
            if (amx_Push(&vm, input) || amx_Exec(&vm, &result, index) || result != expected)
                throw std::runtime_error("workload returned an unexpected value");
        };
        run(); // Warm the same interpreter and verify the workload before sampling.
#ifdef AMXX_BENCH_COUNT
        dispatches = peak = 0;
        run();
        std::printf("{\"instructions\":%llu,\"peak_stack_bytes\":%u,\"amxx_bytes\":%zu,\"image_bytes\":%lu,\"code_bytes\":%u}\n",
                    static_cast<unsigned long long>(dispatches), peak, packed.size(), image_size, data - code);
#else
        auto start = std::chrono::steady_clock::now();
        for (int64_t i = 0; i < calls; ++i)
            run();
        auto elapsed = std::chrono::duration_cast<std::chrono::nanoseconds>(
            std::chrono::steady_clock::now() - start).count();
        std::printf("%lld\n", static_cast<long long>(elapsed));
#endif
        amx_Cleanup(&vm);
    } catch (const std::exception &error) {
        std::fprintf(stderr, "%s\n", error.what());
        return 1;
    }
}
