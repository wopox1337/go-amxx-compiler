// Code generated with a portable 64-bit C ABI by 'ccgo --package-name=deflate -I. -o codec.go adler32.c compress.c crc32.c deflate.c trees.c zutil.c', DO NOT EDIT.

package deflate

import (
	"math"
	"reflect"
	"unsafe"

	libc "github.com/wopox1337/go-amxx-compiler/internal/ccruntime"
)

var _ = math.Pi
var _ reflect.Type
var _ unsafe.Pointer

const ARG_MAX = 131072
const BASE = 65521
const BC_BASE_MAX = 99
const BC_DIM_MAX = 2048
const BC_SCALE_MAX = 99
const BC_STRING_MAX = 1000
const BIG_ENDIAN = "__BIG_ENDIAN"
const BYTE_ORDER = "__BYTE_ORDER"
const CHARCLASS_NAME_MAX = 14
const CHAR_BIT = 8
const CHAR_MAX = 127
const COLL_WEIGHTS_MAX = 2
const DEF_MEM_LEVEL = 8
const DEF_WBITS = "MAX_WBITS"
const DELAYTIMER_MAX = 0x7fffffff
const DYN_TREES = 2
const EXIT_FAILURE = 1
const EXIT_SUCCESS = 0
const EXPR_NEST_MAX = 32
const FD_SETSIZE = 1024
const FILESIZEBITS = 64
const HOST_NAME_MAX = 255
const INT_MAX = 0x7fffffff
const IOV_MAX = 1024
const LINE_MAX = 4096
const LITTLE_ENDIAN = "__LITTLE_ENDIAN"
const LLONG_MAX = 0x7fffffffffffffff
const LOGIN_NAME_MAX = 256
const LONG_BIT = 64
const LONG_MAX = "__LONG_MAX"
const MAX_MATCH = 258
const MAX_MEM_LEVEL = 9
const MAX_WBITS = 15
const MB_LEN_MAX = 4
const MIN_MATCH = 3
const MQ_PRIO_MAX = 32768
const NAME_MAX = 255
const NGROUPS_MAX = 32
const NL_ARGMAX = 9
const NL_LANGMAX = 32
const NL_MSGMAX = 32767
const NL_NMAX = 16
const NL_SETMAX = 255
const NL_TEXTMAX = 2048
const NMAX = 5552
const NZERO = 20
const PAGESIZE = 4096
const PAGE_SIZE = "PAGESIZE"
const PATH_MAX = 4096
const PDP_ENDIAN = "__PDP_ENDIAN"
const PIPE_BUF = 4096
const PRESET_DICT = 0x20
const PTHREAD_DESTRUCTOR_ITERATIONS = 4
const PTHREAD_KEYS_MAX = 128
const PTHREAD_STACK_MIN = 2048
const RAND_MAX = 0x7fffffff
const RE_DUP_MAX = 255
const SCHAR_MAX = 127
const SEEK_CUR = 1
const SEEK_END = 2
const SEEK_SET = 0
const SEM_NSEMS_MAX = 256
const SEM_VALUE_MAX = 0x7fffffff
const SHRT_MAX = 0x7fff
const SSIZE_MAX = "LONG_MAX"
const STATIC_TREES = 1
const STORED_BLOCK = 0
const SYMLOOP_MAX = 40
const TARGET_IPHONE_SIMULATOR = 0
const TARGET_OS_ARROW = 1
const TARGET_OS_BRIDGE = 0
const TARGET_OS_DRIVERKIT = 0
const TARGET_OS_EMBEDDED = 0
const TARGET_OS_IOS = 0
const TARGET_OS_IOSMAC = 0
const TARGET_OS_IPHONE = 0
const TARGET_OS_LINUX = 0
const TARGET_OS_MAC = 1
const TARGET_OS_MACCATALYST = 0
const TARGET_OS_NANO = 0
const TARGET_OS_OSX = 1
const TARGET_OS_SIMULATOR = 0
const TARGET_OS_TV = 0
const TARGET_OS_UIKITFORMAC = 0
const TARGET_OS_UNIX = 0
const TARGET_OS_VISION = 0
const TARGET_OS_WATCH = 0
const TARGET_OS_WIN32 = 0
const TARGET_OS_WINDOWS = 0
const TARGET_OS_XR = 0
const TTY_NAME_MAX = 32
const TZNAME_MAX = 6
const UCHAR_MAX = 255
const UINT_MAX = 0xffffffff
const USHRT_MAX = 0xffff
const WNOHANG = 1
const WORD_BIT = 32
const WUNTRACED = 2
const ZEXTERN = "extern"
const ZLIB_VERNUM = 0x12b0
const ZLIB_VERSION = "1.2.11"
const ZLIB_VER_MAJOR = 1
const ZLIB_VER_MINOR = 2
const ZLIB_VER_REVISION = 11
const ZLIB_VER_SUBREVISION = 0
const Z_ASCII = "Z_TEXT"
const Z_BEST_COMPRESSION = 9
const Z_BEST_SPEED = 1
const Z_BINARY = 0
const Z_BLOCK = 5
const Z_DEFAULT_STRATEGY = 0
const Z_DEFLATED = 8
const Z_FILTERED = 1
const Z_FINISH = 4
const Z_FIXED = 4
const Z_FULL_FLUSH = 3
const Z_HUFFMAN_ONLY = 2
const Z_NEED_DICT = 2
const Z_NO_COMPRESSION = 0
const Z_NO_FLUSH = 0
const Z_NULL = 0
const Z_OK = 0
const Z_PARTIAL_FLUSH = 1
const Z_RLE = 3
const Z_STREAM_END = 1
const Z_SYNC_FLUSH = 2
const Z_TEXT = 1
const Z_TREES = 6
const Z_U4 = "unsigned"
const Z_UNKNOWN = 2
const _GNU_SOURCE = 1
const _LP64 = 1
const _POSIX2_BC_BASE_MAX = 99
const _POSIX2_BC_DIM_MAX = 2048
const _POSIX2_BC_SCALE_MAX = 99
const _POSIX2_BC_STRING_MAX = 1000
const _POSIX2_CHARCLASS_NAME_MAX = 14
const _POSIX2_COLL_WEIGHTS_MAX = 2
const _POSIX2_EXPR_NEST_MAX = 32
const _POSIX2_LINE_MAX = 2048
const _POSIX2_RE_DUP_MAX = 255
const _POSIX_AIO_LISTIO_MAX = 2
const _POSIX_AIO_MAX = 1
const _POSIX_ARG_MAX = 4096
const _POSIX_CHILD_MAX = 25
const _POSIX_CLOCKRES_MIN = 20000000
const _POSIX_DELAYTIMER_MAX = 32
const _POSIX_HOST_NAME_MAX = 255
const _POSIX_LINK_MAX = 8
const _POSIX_LOGIN_NAME_MAX = 9
const _POSIX_MAX_CANON = 255
const _POSIX_MAX_INPUT = 255
const _POSIX_MQ_OPEN_MAX = 8
const _POSIX_MQ_PRIO_MAX = 32
const _POSIX_NAME_MAX = 14
const _POSIX_NGROUPS_MAX = 8
const _POSIX_OPEN_MAX = 20
const _POSIX_PATH_MAX = 256
const _POSIX_PIPE_BUF = 512
const _POSIX_RE_DUP_MAX = 255
const _POSIX_RTSIG_MAX = 8
const _POSIX_SEM_NSEMS_MAX = 256
const _POSIX_SEM_VALUE_MAX = 32767
const _POSIX_SIGQUEUE_MAX = 32
const _POSIX_SSIZE_MAX = 32767
const _POSIX_SS_REPL_MAX = 4
const _POSIX_STREAM_MAX = 8
const _POSIX_SYMLINK_MAX = 255
const _POSIX_SYMLOOP_MAX = 8
const _POSIX_THREAD_DESTRUCTOR_ITERATIONS = 4
const _POSIX_THREAD_KEYS_MAX = 128
const _POSIX_THREAD_THREADS_MAX = 64
const _POSIX_TIMER_MAX = 32
const _POSIX_TRACE_EVENT_NAME_MAX = 30
const _POSIX_TRACE_NAME_MAX = 8
const _POSIX_TRACE_SYS_MAX = 8
const _POSIX_TRACE_USER_EVENT_MAX = 32
const _POSIX_TTY_NAME_MAX = 9
const _POSIX_TZNAME_MAX = 6
const _XOPEN_IOV_MAX = 16
const _XOPEN_NAME_MAX = 255
const _XOPEN_PATH_MAX = 1024
const __AARCH64EL__ = 1
const __AARCH64_CMODEL_SMALL__ = 1
const __AARCH64_SIMD__ = 1
const __APPLE_CC__ = 6000
const __APPLE__ = 1
const __ARM64_ARCH_8__ = 1
const __ARM_64BIT_STATE = 1
const __ARM_ACLE = 200
const __ARM_ALIGN_MAX_STACK_PWR = 4
const __ARM_ARCH = 8
const __ARM_ARCH_8_3__ = 1
const __ARM_ARCH_8_4__ = 1
const __ARM_ARCH_8_5__ = 1
const __ARM_ARCH_ISA_A64 = 1
const __ARM_ARCH_PROFILE = 'A'
const __ARM_FEATURE_AES = 1
const __ARM_FEATURE_ATOMICS = 1
const __ARM_FEATURE_BTI = 1
const __ARM_FEATURE_CLZ = 1
const __ARM_FEATURE_COMPLEX = 1
const __ARM_FEATURE_CRC32 = 1
const __ARM_FEATURE_CRYPTO = 1
const __ARM_FEATURE_DIRECTED_ROUNDING = 1
const __ARM_FEATURE_DIV = 1
const __ARM_FEATURE_DOTPROD = 1
const __ARM_FEATURE_FMA = 1
const __ARM_FEATURE_FP16_FML = 1
const __ARM_FEATURE_FP16_SCALAR_ARITHMETIC = 1
const __ARM_FEATURE_FP16_VECTOR_ARITHMETIC = 1
const __ARM_FEATURE_FRINT = 1
const __ARM_FEATURE_IDIV = 1
const __ARM_FEATURE_JCVT = 1
const __ARM_FEATURE_LDREX = 0xF
const __ARM_FEATURE_NUMERIC_MAXMIN = 1
const __ARM_FEATURE_PAUTH = 1
const __ARM_FEATURE_QRDMX = 1
const __ARM_FEATURE_RCPC = 1
const __ARM_FEATURE_SHA2 = 1
const __ARM_FEATURE_SHA3 = 1
const __ARM_FEATURE_SHA512 = 1
const __ARM_FEATURE_UNALIGNED = 1
const __ARM_FP = 0xE
const __ARM_FP16_ARGS = 1
const __ARM_FP16_FORMAT_IEEE = 1
const __ARM_NEON = 1
const __ARM_NEON_FP = 0xE
const __ARM_NEON__ = 1
const __ARM_PCS_AAPCS64 = 1
const __ARM_SIZEOF_MINIMAL_ENUM = 4
const __ARM_SIZEOF_WCHAR_T = 4
const __ARM_STATE_ZA = 1
const __ARM_STATE_ZT0 = 1
const __ATOMIC_ACQUIRE = 2
const __ATOMIC_ACQ_REL = 4
const __ATOMIC_CONSUME = 1
const __ATOMIC_RELAXED = 0
const __ATOMIC_RELEASE = 3
const __ATOMIC_SEQ_CST = 5
const __BIGGEST_ALIGNMENT__ = 8
const __BIG_ENDIAN = 4321
const __BITINT_MAXWIDTH__ = 128
const __BLOCKS__ = 1
const __BOOL_WIDTH__ = 8
const __BYTE_ORDER = 1234
const __BYTE_ORDER__ = "__ORDER_LITTLE_ENDIAN__"
const __CCGO__ = 1
const __CHAR_BIT__ = 8
const __CLANG_ATOMIC_BOOL_LOCK_FREE = 2
const __CLANG_ATOMIC_CHAR16_T_LOCK_FREE = 2
const __CLANG_ATOMIC_CHAR32_T_LOCK_FREE = 2
const __CLANG_ATOMIC_CHAR_LOCK_FREE = 2
const __CLANG_ATOMIC_INT_LOCK_FREE = 2
const __CLANG_ATOMIC_LLONG_LOCK_FREE = 2
const __CLANG_ATOMIC_LONG_LOCK_FREE = 2
const __CLANG_ATOMIC_POINTER_LOCK_FREE = 2
const __CLANG_ATOMIC_SHORT_LOCK_FREE = 2
const __CLANG_ATOMIC_WCHAR_T_LOCK_FREE = 2
const __CONSTANT_CFSTRINGS__ = 1
const __DBL_DECIMAL_DIG__ = 17
const __DBL_DENORM_MIN__ = 4.9406564584124654e-324
const __DBL_DIG__ = 15
const __DBL_EPSILON__ = 2.2204460492503131e-16
const __DBL_HAS_DENORM__ = 1
const __DBL_HAS_INFINITY__ = 1
const __DBL_HAS_QUIET_NAN__ = 1
const __DBL_MANT_DIG__ = 53
const __DBL_MAX_10_EXP__ = 308
const __DBL_MAX_EXP__ = 1024
const __DBL_MAX__ = 1.7976931348623157e+308
const __DBL_MIN__ = 2.2250738585072014e-308
const __DBL_NORM_MAX__ = 1.7976931348623157e+308
const __DECIMAL_DIG__ = "__LDBL_DECIMAL_DIG__"
const __DYNAMIC__ = 1
const __ENVIRONMENT_MAC_OS_X_VERSION_MIN_REQUIRED__ = 150000
const __ENVIRONMENT_OS_VERSION_MIN_REQUIRED__ = 150000
const __FINITE_MATH_ONLY__ = 0
const __FLT16_DECIMAL_DIG__ = 5
const __FLT16_DENORM_MIN__ = 5.9604644775390625e-8
const __FLT16_DIG__ = 3
const __FLT16_EPSILON__ = 9.765625e-4
const __FLT16_HAS_DENORM__ = 1
const __FLT16_HAS_INFINITY__ = 1
const __FLT16_HAS_QUIET_NAN__ = 1
const __FLT16_MANT_DIG__ = 11
const __FLT16_MAX_10_EXP__ = 4
const __FLT16_MAX_EXP__ = 16
const __FLT16_MAX__ = 6.5504e+4
const __FLT16_MIN__ = 6.103515625e-5
const __FLT16_NORM_MAX__ = 6.5504e+4
const __FLT_DECIMAL_DIG__ = 9
const __FLT_DENORM_MIN__ = 1.40129846e-45
const __FLT_DIG__ = 6
const __FLT_EPSILON__ = 1.19209290e-7
const __FLT_HAS_DENORM__ = 1
const __FLT_HAS_INFINITY__ = 1
const __FLT_HAS_QUIET_NAN__ = 1
const __FLT_MANT_DIG__ = 24
const __FLT_MAX_10_EXP__ = 38
const __FLT_MAX_EXP__ = 128
const __FLT_MAX__ = 3.40282347e+38
const __FLT_MIN__ = 1.17549435e-38
const __FLT_NORM_MAX__ = 3.40282347e+38
const __FLT_RADIX__ = 2
const __FPCLASS_NEGINF = 0x0004
const __FPCLASS_NEGNORMAL = 0x0008
const __FPCLASS_NEGSUBNORMAL = 0x0010
const __FPCLASS_NEGZERO = 0x0020
const __FPCLASS_POSINF = 0x0200
const __FPCLASS_POSNORMAL = 0x0100
const __FPCLASS_POSSUBNORMAL = 0x0080
const __FPCLASS_POSZERO = 0x0040
const __FPCLASS_QNAN = 0x0002
const __FPCLASS_SNAN = 0x0001
const __FP_FAST_FMA = 1
const __FP_FAST_FMAF = 1
const __FUNCTION__ = "__func__"
const __GCC_ASM_FLAG_OUTPUTS__ = 1
const __GCC_ATOMIC_BOOL_LOCK_FREE = 2
const __GCC_ATOMIC_CHAR16_T_LOCK_FREE = 2
const __GCC_ATOMIC_CHAR32_T_LOCK_FREE = 2
const __GCC_ATOMIC_CHAR_LOCK_FREE = 2
const __GCC_ATOMIC_INT_LOCK_FREE = 2
const __GCC_ATOMIC_LLONG_LOCK_FREE = 2
const __GCC_ATOMIC_LONG_LOCK_FREE = 2
const __GCC_ATOMIC_POINTER_LOCK_FREE = 2
const __GCC_ATOMIC_SHORT_LOCK_FREE = 2
const __GCC_ATOMIC_TEST_AND_SET_TRUEVAL = 1
const __GCC_ATOMIC_WCHAR_T_LOCK_FREE = 2
const __GCC_CONSTRUCTIVE_SIZE = 64
const __GCC_DESTRUCTIVE_SIZE = 64
const __GCC_HAVE_DWARF2_CFI_ASM = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_1 = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_16 = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_2 = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_4 = 1
const __GCC_HAVE_SYNC_COMPARE_AND_SWAP_8 = 1
const __GNUC_MINOR__ = 2
const __GNUC_PATCHLEVEL__ = 1
const __GNUC_STDC_INLINE__ = 1
const __GNUC__ = 4
const __GXX_ABI_VERSION = 1002
const __HAVE_FUNCTION_MULTI_VERSIONING = 1
const __INT16_FMTd__ = "hd"
const __INT16_FMTi__ = "hi"
const __INT16_MAX__ = 32767
const __INT16_TYPE__ = "short"
const __INT32_FMTd__ = "d"
const __INT32_FMTi__ = "i"
const __INT32_MAX__ = 2147483647
const __INT32_TYPE__ = "int"
const __INT64_C_SUFFIX__ = "LL"
const __INT64_FMTd__ = "lld"
const __INT64_FMTi__ = "lli"
const __INT64_MAX__ = 9223372036854775807
const __INT8_FMTd__ = "hhd"
const __INT8_FMTi__ = "hhi"
const __INT8_MAX__ = 127
const __INTMAX_C_SUFFIX__ = "L"
const __INTMAX_FMTd__ = "ld"
const __INTMAX_FMTi__ = "li"
const __INTMAX_MAX__ = 9223372036854775807
const __INTMAX_WIDTH__ = 64
const __INTPTR_FMTd__ = "ld"
const __INTPTR_FMTi__ = "li"
const __INTPTR_MAX__ = 9223372036854775807
const __INTPTR_WIDTH__ = 64
const __INT_FAST16_FMTd__ = "hd"
const __INT_FAST16_FMTi__ = "hi"
const __INT_FAST16_MAX__ = 32767
const __INT_FAST16_TYPE__ = "short"
const __INT_FAST16_WIDTH__ = 16
const __INT_FAST32_FMTd__ = "d"
const __INT_FAST32_FMTi__ = "i"
const __INT_FAST32_MAX__ = 2147483647
const __INT_FAST32_TYPE__ = "int"
const __INT_FAST32_WIDTH__ = 32
const __INT_FAST64_FMTd__ = "lld"
const __INT_FAST64_FMTi__ = "lli"
const __INT_FAST64_MAX__ = 9223372036854775807
const __INT_FAST64_WIDTH__ = 64
const __INT_FAST8_FMTd__ = "hhd"
const __INT_FAST8_FMTi__ = "hhi"
const __INT_FAST8_MAX__ = 127
const __INT_FAST8_WIDTH__ = 8
const __INT_LEAST16_FMTd__ = "hd"
const __INT_LEAST16_FMTi__ = "hi"
const __INT_LEAST16_MAX__ = 32767
const __INT_LEAST16_TYPE__ = "short"
const __INT_LEAST16_WIDTH__ = 16
const __INT_LEAST32_FMTd__ = "d"
const __INT_LEAST32_FMTi__ = "i"
const __INT_LEAST32_MAX__ = 2147483647
const __INT_LEAST32_TYPE__ = "int"
const __INT_LEAST32_WIDTH__ = 32
const __INT_LEAST64_FMTd__ = "lld"
const __INT_LEAST64_FMTi__ = "lli"
const __INT_LEAST64_MAX__ = 9223372036854775807
const __INT_LEAST64_WIDTH__ = 64
const __INT_LEAST8_FMTd__ = "hhd"
const __INT_LEAST8_FMTi__ = "hhi"
const __INT_LEAST8_MAX__ = 127
const __INT_LEAST8_WIDTH__ = 8
const __INT_MAX__ = 2147483647
const __INT_WIDTH__ = 32
const __LDBL_DECIMAL_DIG__ = 17
const __LDBL_DENORM_MIN__ = 4.9406564584124654e-324
const __LDBL_DIG__ = 15
const __LDBL_EPSILON__ = 2.2204460492503131e-16
const __LDBL_HAS_DENORM__ = 1
const __LDBL_HAS_INFINITY__ = 1
const __LDBL_HAS_QUIET_NAN__ = 1
const __LDBL_MANT_DIG__ = 53
const __LDBL_MAX_10_EXP__ = 308
const __LDBL_MAX_EXP__ = 1024
const __LDBL_MAX__ = 1.7976931348623157e+308
const __LDBL_MIN__ = 2.2250738585072014e-308
const __LDBL_NORM_MAX__ = 1.7976931348623157e+308
const __LITTLE_ENDIAN = 1234
const __LITTLE_ENDIAN__ = 1
const __LLONG_WIDTH__ = 64
const __LONG_LONG_MAX__ = 9223372036854775807
const __LONG_MAX = 0x7fffffffffffffff
const __LONG_MAX__ = 9223372036854775807
const __LONG_WIDTH__ = 64
const __LP64__ = 1
const __MACH__ = 1
const __MEMORY_SCOPE_DEVICE = 1
const __MEMORY_SCOPE_SINGLE = 4
const __MEMORY_SCOPE_SYSTEM = 0
const __MEMORY_SCOPE_WRKGRP = 2
const __MEMORY_SCOPE_WVFRNT = 3
const __NO_INLINE__ = 1
const __NO_MATH_ERRNO__ = 1
const __OBJC_BOOL_IS_BOOL = 1
const __OPENCL_MEMORY_SCOPE_ALL_SVM_DEVICES = 3
const __OPENCL_MEMORY_SCOPE_DEVICE = 2
const __OPENCL_MEMORY_SCOPE_SUB_GROUP = 4
const __OPENCL_MEMORY_SCOPE_WORK_GROUP = 1
const __OPENCL_MEMORY_SCOPE_WORK_ITEM = 0
const __ORDER_BIG_ENDIAN__ = 4321
const __ORDER_LITTLE_ENDIAN__ = 1234
const __ORDER_PDP_ENDIAN__ = 3412
const __PDP_ENDIAN = 3412
const __PIC__ = 2
const __POINTER_WIDTH__ = 64
const __PRAGMA_REDEFINE_EXTNAME = 1
const __PRETTY_FUNCTION__ = "__func__"
const __PTRDIFF_FMTd__ = "ld"
const __PTRDIFF_FMTi__ = "li"
const __PTRDIFF_MAX__ = 9223372036854775807
const __PTRDIFF_WIDTH__ = 64
const __SCHAR_MAX__ = 127
const __SHRT_MAX__ = 32767
const __SHRT_WIDTH__ = 16
const __SIG_ATOMIC_MAX__ = 2147483647
const __SIG_ATOMIC_WIDTH__ = 32
const __SIZEOF_DOUBLE__ = 8
const __SIZEOF_FLOAT__ = 4
const __SIZEOF_INT128__ = 16
const __SIZEOF_INT__ = 4
const __SIZEOF_LONG_DOUBLE__ = 8
const __SIZEOF_LONG_LONG__ = 8
const __SIZEOF_LONG__ = 8
const __SIZEOF_POINTER__ = 8
const __SIZEOF_PTRDIFF_T__ = 8
const __SIZEOF_SHORT__ = 2
const __SIZEOF_SIZE_T__ = 8
const __SIZEOF_WCHAR_T__ = 4
const __SIZEOF_WINT_T__ = 4
const __SIZE_FMTX__ = "lX"
const __SIZE_FMTo__ = "lo"
const __SIZE_FMTu__ = "lu"
const __SIZE_FMTx__ = "lx"
const __SIZE_MAX__ = 18446744073709551615
const __SIZE_WIDTH__ = 64
const __SSP__ = 1
const __STDC_EMBED_EMPTY__ = 2
const __STDC_EMBED_FOUND__ = 1
const __STDC_EMBED_NOT_FOUND__ = 0
const __STDC_HOSTED__ = 1
const __STDC_NO_THREADS__ = 1
const __STDC_UTF_16__ = 1
const __STDC_UTF_32__ = 1
const __STDC_VERSION__ = 201710
const __STDC__ = 1
const __UINT16_FMTX__ = "hX"
const __UINT16_FMTo__ = "ho"
const __UINT16_FMTu__ = "hu"
const __UINT16_FMTx__ = "hx"
const __UINT16_MAX__ = 65535
const __UINT32_C_SUFFIX__ = "U"
const __UINT32_FMTX__ = "X"
const __UINT32_FMTo__ = "o"
const __UINT32_FMTu__ = "u"
const __UINT32_FMTx__ = "x"
const __UINT32_MAX__ = 4294967295
const __UINT64_C_SUFFIX__ = "ULL"
const __UINT64_FMTX__ = "llX"
const __UINT64_FMTo__ = "llo"
const __UINT64_FMTu__ = "llu"
const __UINT64_FMTx__ = "llx"
const __UINT64_MAX__ = "18446744073709551615U"
const __UINT8_FMTX__ = "hhX"
const __UINT8_FMTo__ = "hho"
const __UINT8_FMTu__ = "hhu"
const __UINT8_FMTx__ = "hhx"
const __UINT8_MAX__ = 255
const __UINTMAX_C_SUFFIX__ = "UL"
const __UINTMAX_FMTX__ = "lX"
const __UINTMAX_FMTo__ = "lo"
const __UINTMAX_FMTu__ = "lu"
const __UINTMAX_FMTx__ = "lx"
const __UINTMAX_MAX__ = 18446744073709551615
const __UINTMAX_WIDTH__ = 64
const __UINTPTR_FMTX__ = "lX"
const __UINTPTR_FMTo__ = "lo"
const __UINTPTR_FMTu__ = "lu"
const __UINTPTR_FMTx__ = "lx"
const __UINTPTR_MAX__ = 18446744073709551615
const __UINTPTR_WIDTH__ = 64
const __UINT_FAST16_FMTX__ = "hX"
const __UINT_FAST16_FMTo__ = "ho"
const __UINT_FAST16_FMTu__ = "hu"
const __UINT_FAST16_FMTx__ = "hx"
const __UINT_FAST16_MAX__ = 65535
const __UINT_FAST32_FMTX__ = "X"
const __UINT_FAST32_FMTo__ = "o"
const __UINT_FAST32_FMTu__ = "u"
const __UINT_FAST32_FMTx__ = "x"
const __UINT_FAST32_MAX__ = 4294967295
const __UINT_FAST64_FMTX__ = "llX"
const __UINT_FAST64_FMTo__ = "llo"
const __UINT_FAST64_FMTu__ = "llu"
const __UINT_FAST64_FMTx__ = "llx"
const __UINT_FAST64_MAX__ = "18446744073709551615U"
const __UINT_FAST8_FMTX__ = "hhX"
const __UINT_FAST8_FMTo__ = "hho"
const __UINT_FAST8_FMTu__ = "hhu"
const __UINT_FAST8_FMTx__ = "hhx"
const __UINT_FAST8_MAX__ = 255
const __UINT_LEAST16_FMTX__ = "hX"
const __UINT_LEAST16_FMTo__ = "ho"
const __UINT_LEAST16_FMTu__ = "hu"
const __UINT_LEAST16_FMTx__ = "hx"
const __UINT_LEAST16_MAX__ = 65535
const __UINT_LEAST32_FMTX__ = "X"
const __UINT_LEAST32_FMTo__ = "o"
const __UINT_LEAST32_FMTu__ = "u"
const __UINT_LEAST32_FMTx__ = "x"
const __UINT_LEAST32_MAX__ = 4294967295
const __UINT_LEAST64_FMTX__ = "llX"
const __UINT_LEAST64_FMTo__ = "llo"
const __UINT_LEAST64_FMTu__ = "llu"
const __UINT_LEAST64_FMTx__ = "llx"
const __UINT_LEAST64_MAX__ = "18446744073709551615U"
const __UINT_LEAST8_FMTX__ = "hhX"
const __UINT_LEAST8_FMTo__ = "hho"
const __UINT_LEAST8_FMTu__ = "hhu"
const __UINT_LEAST8_FMTx__ = "hhx"
const __UINT_LEAST8_MAX__ = 255
const __USER_LABEL_PREFIX__ = "_"
const __USE_TIME_BITS64 = 1
const __VERSION__ = "Apple LLVM 17.0.0 (clang-1700.0.13.5)"
const __WCHAR_MAX__ = 2147483647
const __WCHAR_TYPE__ = "int"
const __WCHAR_WIDTH__ = 32
const __WINT_MAX__ = 2147483647
const __WINT_TYPE__ = "int"
const __WINT_WIDTH__ = 32
const __aarch64__ = 1
const __apple_build_version__ = 17000013
const __arm64 = 1
const __arm64__ = 1
const __clang__ = 1
const __clang_literal_encoding__ = "UTF-8"
const __clang_major__ = 17
const __clang_minor__ = 0
const __clang_patchlevel__ = 0
const __clang_version__ = "17.0.0 (clang-1700.0.13.5)"
const __clang_wide_literal_encoding__ = "UTF-32"
const __inline = "inline"
const __llvm__ = 1
const __nonnull = "_Nonnull"
const __null_unspecified = "_Null_unspecified"
const __nullable = "_Nullable"
const __pic__ = 2
const __restrict = "restrict"
const __restrict_arr = "restrict"
const alloca1 = "__builtin_alloca"
const local = "static"
const z_off64_t = "z_off_t"
const z_off_t = "long"
const zmemcmp = "memcmp"
const zmemcpy = "memcpy"

type __builtin_va_list = uintptr

type __predefined_size_t = uint64

type __predefined_wchar_t = int32

type __predefined_ptrdiff_t = int64

type wchar_t = int32

type max_align_t = struct {
	F__ll int64
	F__ld float64
}

type size_t = uint64

type ptrdiff_t = int64

type z_size_t = uint64

type Byte = uint8

type uInt = uint32

type uLong = uint64

type Bytef = uint8

type charf = int8

type intf = int32

type uIntf = uint32

type uLongf = uint64

type voidpc = uintptr

type voidpf = uintptr

type voidp = uintptr

type z_crc_t = uint32

type ssize_t = int64

type register_t = int64

type time_t = int64

type suseconds_t = int64

type int8_t = int8

type int16_t = int16

type int32_t = int32

type int64_t = int64

type u_int64_t = uint64

type mode_t = uint32

type nlink_t = uint64

type off_t = int64

type ino_t = uint64

type dev_t = uint64

type blksize_t = int64

type blkcnt_t = int64

type fsblkcnt_t = uint64

type fsfilcnt_t = uint64

type timer_t = uintptr

type clockid_t = int32

type clock_t = int64

type pid_t = int32

type id_t = uint32

type uid_t = uint32

type gid_t = uint32

type key_t = int32

type useconds_t = uint32

type pthread_t = uintptr

type pthread_once_t = int32

type pthread_key_t = uint32

type pthread_spinlock_t = int32

type pthread_mutexattr_t = struct {
	F__attr uint32
}

type pthread_condattr_t = struct {
	F__attr uint32
}

type pthread_barrierattr_t = struct {
	F__attr uint32
}

type pthread_rwlockattr_t = struct {
	F__attr [2]uint32
}

type pthread_attr_t = struct {
	F__u struct {
		F__vi [0][14]int32
		F__s  [0][7]uint64
		F__i  [14]int32
	}
}

type pthread_mutex_t = struct {
	F__u struct {
		F__vi [0][10]int32
		F__p  [0][5]uintptr
		F__i  [10]int32
	}
}

type pthread_cond_t = struct {
	F__u struct {
		F__vi [0][12]int32
		F__p  [0][6]uintptr
		F__i  [12]int32
	}
}

type pthread_rwlock_t = struct {
	F__u struct {
		F__vi [0][14]int32
		F__p  [0][7]uintptr
		F__i  [14]int32
	}
}

type pthread_barrier_t = struct {
	F__u struct {
		F__vi [0][8]int32
		F__p  [0][4]uintptr
		F__i  [8]int32
	}
}

type u_int8_t = uint8

type u_int16_t = uint16

type u_int32_t = uint32

type caddr_t = uintptr

type u_char = uint8

type u_short = uint16

type ushort = uint16

type u_int = uint32

type uint1 = uint32

type u_long = uint64

type ulong = uint64

type quad_t = int64

type u_quad_t = uint64

type uint16_t = uint16

type uint32_t = uint32

type uint64_t = uint64

type timeval = struct {
	Ftv_sec  time_t
	Ftv_usec suseconds_t
}

type timespec = struct {
	Ftv_sec  time_t
	Ftv_nsec int64
}

type sigset_t = struct {
	F__bits [16]uint64
}

type __sigset_t = sigset_t

type fd_mask = uint64

type fd_set = struct {
	Ffds_bits [16]uint64
}

type va_list = uintptr

type alloc_func = uintptr

type free_func = uintptr

type z_stream = struct {
	Fnext_in   uintptr
	Favail_in  uInt
	Ftotal_in  uLong
	Fnext_out  uintptr
	Favail_out uInt
	Ftotal_out uLong
	Fmsg       uintptr
	Fstate     uintptr
	Fzalloc    alloc_func
	Fzfree     free_func
	Fopaque    voidpf
	Fdata_type int32
	Fadler     uLong
	Freserved  uLong
}

type z_stream_s = z_stream

type z_streamp = uintptr

type gz_header = struct {
	Ftext      int32
	Ftime      uLong
	Fxflags    int32
	Fos        int32
	Fextra     uintptr
	Fextra_len uInt
	Fextra_max uInt
	Fname      uintptr
	Fname_max  uInt
	Fcomment   uintptr
	Fcomm_max  uInt
	Fhcrc      int32
	Fdone      int32
}

type gz_header_s = gz_header

type gz_headerp = uintptr

type in_func = uintptr

type out_func = uintptr

type gzFile = uintptr

type gzFile_s = struct {
	Fhave uint32
	Fnext uintptr
	Fpos  int64
}

type locale_t = uintptr

type div_t = struct {
	Fquot int32
	Frem  int32
}

type ldiv_t = struct {
	Fquot int64
	Frem  int64
}

type lldiv_t = struct {
	Fquot int64
	Frem  int64
}

type uch = uint8

type uchf = uint8

type ush = uint16

type ushf = uint16

type ulg = uint64

/* NMAX is the largest n such that 255n(n+1)/2 + (n+1)(BASE-1) <= 2^32-1 */

/* use NO_DIVIDE if your processor does not do division in hardware --
   try it both ways to see which is faster */

// C documentation
//
//	/* ========================================================================= */
func adler32_z(tls *libc.TLS, adler uLong, buf uintptr, len1 z_size_t) (r uLong) {
	var n, v3 uint32
	var sum2 uint64
	var v1 z_size_t
	var v2 uintptr
	_, _, _, _, _ = n, sum2, v1, v2, v3
	/* split Adler-32 into component sums */
	sum2 = adler >> libc.Int32FromInt32(16) & uint64(0xffff)
	adler = adler & uint64(0xffff)
	/* in case user likes doing a byte at a time, keep it fast */
	if len1 == uint64(1) {
		adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf)))
		if adler >= uint64(65521) {
			adler = adler - uint64(65521)
		}
		sum2 = sum2 + adler
		if sum2 >= uint64(65521) {
			sum2 = sum2 - uint64(65521)
		}
		return adler | sum2<<int32(16)
	}
	/* initial Adler-32 value (deferred check for len == 1 speed) */
	if buf == uintptr(Z_NULL) {
		return uint64(1)
	}
	/* in case short lengths are provided, keep it somewhat fast */
	if len1 < uint64(16) {
		for {
			v1 = len1
			len1 = len1 - 1
			if !(v1 != 0) {
				break
			}
			v2 = buf
			buf = buf + 1
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(v2)))
			sum2 = sum2 + adler
		}
		if adler >= uint64(65521) {
			adler = adler - uint64(65521)
		}
		sum2 = sum2 % uint64(65521) /* only added so many BASE's */
		return adler | sum2<<int32(16)
	}
	/* do length NMAX blocks -- requires just one modulo operation */
	for len1 >= uint64(NMAX) {
		len1 = len1 - uint64(NMAX)
		n = libc.Uint32FromInt32(libc.Int32FromInt32(NMAX) / libc.Int32FromInt32(16)) /* NMAX is divisible by 16 */
		for {
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf)))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(0)+libc.Int32FromInt32(1)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(0)+libc.Int32FromInt32(2)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(0)+libc.Int32FromInt32(2)+libc.Int32FromInt32(1)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(0)+libc.Int32FromInt32(4)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(0)+libc.Int32FromInt32(4)+libc.Int32FromInt32(1)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(0)+libc.Int32FromInt32(4)+libc.Int32FromInt32(2)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(0)+libc.Int32FromInt32(4)+libc.Int32FromInt32(2)+libc.Int32FromInt32(1)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + 8)))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(8)+libc.Int32FromInt32(1)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(8)+libc.Int32FromInt32(2)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(8)+libc.Int32FromInt32(2)+libc.Int32FromInt32(1)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(8)+libc.Int32FromInt32(4)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(8)+libc.Int32FromInt32(4)+libc.Int32FromInt32(1)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(8)+libc.Int32FromInt32(4)+libc.Int32FromInt32(2)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(8)+libc.Int32FromInt32(4)+libc.Int32FromInt32(2)+libc.Int32FromInt32(1)))))
			sum2 = sum2 + adler /* 16 sums unrolled */
			buf = buf + uintptr(16)
			goto _4
		_4:
			;
			n = n - 1
			v3 = n
			if !(v3 != 0) {
				break
			}
		}
		adler = adler % uint64(65521)
		sum2 = sum2 % uint64(65521)
	}
	/* do remaining bytes (less than NMAX, still just one modulo) */
	if len1 != 0 { /* avoid modulos if none remaining */
		for len1 >= uint64(16) {
			len1 = len1 - uint64(16)
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf)))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(0)+libc.Int32FromInt32(1)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(0)+libc.Int32FromInt32(2)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(0)+libc.Int32FromInt32(2)+libc.Int32FromInt32(1)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(0)+libc.Int32FromInt32(4)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(0)+libc.Int32FromInt32(4)+libc.Int32FromInt32(1)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(0)+libc.Int32FromInt32(4)+libc.Int32FromInt32(2)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(0)+libc.Int32FromInt32(4)+libc.Int32FromInt32(2)+libc.Int32FromInt32(1)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + 8)))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(8)+libc.Int32FromInt32(1)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(8)+libc.Int32FromInt32(2)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(8)+libc.Int32FromInt32(2)+libc.Int32FromInt32(1)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(8)+libc.Int32FromInt32(4)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(8)+libc.Int32FromInt32(4)+libc.Int32FromInt32(1)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(8)+libc.Int32FromInt32(4)+libc.Int32FromInt32(2)))))
			sum2 = sum2 + adler
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(buf + uintptr(libc.Int32FromInt32(8)+libc.Int32FromInt32(4)+libc.Int32FromInt32(2)+libc.Int32FromInt32(1)))))
			sum2 = sum2 + adler
			buf = buf + uintptr(16)
		}
		for {
			v1 = len1
			len1 = len1 - 1
			if !(v1 != 0) {
				break
			}
			v2 = buf
			buf = buf + 1
			adler = adler + uint64(*(*Bytef)(__ccgo_ptr(v2)))
			sum2 = sum2 + adler
		}
		adler = adler % uint64(65521)
		sum2 = sum2 % uint64(65521)
	}
	/* return recombined sums */
	return adler | sum2<<int32(16)
}

// C documentation
//
//	/* ========================================================================= */
func adler32(tls *libc.TLS, adler uLong, buf uintptr, len1 uInt) (r uLong) {
	return adler32_z(tls, adler, buf, uint64(len1))
}

// C documentation
//
//	/* ========================================================================= */
func adler32_combine_(tls *libc.TLS, adler1 uLong, adler2 uLong, len2 int64) (r uLong) {
	var rem uint32
	var sum1, sum2 uint64
	_, _, _ = rem, sum1, sum2
	/* for negative len, return invalid adler32 as a clue for debugging */
	if len2 < 0 {
		return uint64(0xffffffff)
	}
	/* the derivation of this formula is left as an exercise for the reader */
	len2 = len2 % libc.Int64FromUint32(65521) /* assumes len2 >= 0 */
	rem = libc.Uint32FromInt64(len2)
	sum1 = adler1 & uint64(0xffff)
	sum2 = uint64(rem) * sum1
	sum2 = sum2 % uint64(65521)
	sum1 = sum1 + (adler2&uint64(0xffff) + uint64(65521) - uint64(1))
	sum2 = sum2 + (adler1>>libc.Int32FromInt32(16)&uint64(0xffff) + adler2>>libc.Int32FromInt32(16)&uint64(0xffff) + uint64(65521) - uint64(rem))
	if sum1 >= uint64(65521) {
		sum1 = sum1 - uint64(65521)
	}
	if sum1 >= uint64(65521) {
		sum1 = sum1 - uint64(65521)
	}
	if sum2 >= libc.Uint64FromUint32(65521)<<libc.Int32FromInt32(1) {
		sum2 = sum2 - libc.Uint64FromUint32(65521)<<libc.Int32FromInt32(1)
	}
	if sum2 >= uint64(65521) {
		sum2 = sum2 - uint64(65521)
	}
	return sum1 | sum2<<int32(16)
}

// C documentation
//
//	/* ========================================================================= */
func adler32_combine(tls *libc.TLS, adler1 uLong, adler2 uLong, len2 int64) (r uLong) {
	return adler32_combine_(tls, adler1, adler2, len2)
}

func adler32_combine64(tls *libc.TLS, adler1 uLong, adler2 uLong, len2 int64) (r uLong) {
	return adler32_combine_(tls, adler1, adler2, len2)
}

// C documentation
//
//	/* ===========================================================================
//	     Compresses the source buffer into the destination buffer. The level
//	   parameter has the same meaning as in deflateInit.  sourceLen is the byte
//	   length of the source buffer. Upon entry, destLen is the total size of the
//	   destination buffer, which must be at least 0.1% larger than sourceLen plus
//	   12 bytes. Upon exit, destLen is the actual size of the compressed buffer.
//
//	     compress2 returns Z_OK if success, Z_MEM_ERROR if there was not enough
//	   memory, Z_BUF_ERROR if there was not enough room in the output buffer,
//	   Z_STREAM_ERROR if the level parameter is invalid.
//	*/
func compress2(tls *libc.TLS, dest uintptr, destLen uintptr, source uintptr, sourceLen uLong, level int32) (r int32) {
	bp := tls.Alloc(112)
	defer tls.Free(112)
	var err, v3 int32
	var left uLong
	var max uInt
	var v1 uint32
	var _ /* stream at bp+0 */ z_stream
	_, _, _, _, _ = err, left, max, v1, v3
	max = libc.Uint32FromInt32(-libc.Int32FromInt32(1))
	left = *(*uLongf)(__ccgo_ptr(destLen))
	*(*uLongf)(__ccgo_ptr(destLen)) = uint64(0)
	(*(*z_stream)(__ccgo_ptr(bp))).Fzalloc = libc.UintptrFromInt32(0)
	(*(*z_stream)(__ccgo_ptr(bp))).Fzfree = libc.UintptrFromInt32(0)
	(*(*z_stream)(__ccgo_ptr(bp))).Fopaque = libc.UintptrFromInt32(0)
	err = deflateInit_(tls, bp, level, __ccgo_ts, libc.Int32FromInt64(112))
	if err != Z_OK {
		return err
	}
	(*(*z_stream)(__ccgo_ptr(bp))).Fnext_out = dest
	(*(*z_stream)(__ccgo_ptr(bp))).Favail_out = uint32(0)
	(*(*z_stream)(__ccgo_ptr(bp))).Fnext_in = source
	(*(*z_stream)(__ccgo_ptr(bp))).Favail_in = uint32(0)
	for cond := true; cond; cond = err == Z_OK {
		if (*(*z_stream)(__ccgo_ptr(bp))).Favail_out == uint32(0) {
			if left > uint64(max) {
				v1 = max
			} else {
				v1 = uint32(left)
			}
			(*(*z_stream)(__ccgo_ptr(bp))).Favail_out = v1
			left = left - uint64((*(*z_stream)(__ccgo_ptr(bp))).Favail_out)
		}
		if (*(*z_stream)(__ccgo_ptr(bp))).Favail_in == uint32(0) {
			if sourceLen > uint64(max) {
				v1 = max
			} else {
				v1 = uint32(sourceLen)
			}
			(*(*z_stream)(__ccgo_ptr(bp))).Favail_in = v1
			sourceLen = sourceLen - uint64((*(*z_stream)(__ccgo_ptr(bp))).Favail_in)
		}
		if sourceLen != 0 {
			v3 = Z_NO_FLUSH
		} else {
			v3 = int32(Z_FINISH)
		}
		err = deflate(tls, bp, v3)
	}
	*(*uLongf)(__ccgo_ptr(destLen)) = (*(*z_stream)(__ccgo_ptr(bp))).Ftotal_out
	deflateEnd(tls, bp)
	if err == int32(Z_STREAM_END) {
		v3 = Z_OK
	} else {
		v3 = err
	}
	return v3
}

// C documentation
//
//	/* ===========================================================================
//	 */
func compress(tls *libc.TLS, dest uintptr, destLen uintptr, source uintptr, sourceLen uLong) (r int32) {
	return compress2(tls, dest, destLen, source, sourceLen, -int32(1))
}

// C documentation
//
//	/* ===========================================================================
//	     If the default memLevel or windowBits for deflateInit() is changed, then
//	   this function needs to be updated.
//	 */
func compressBound(tls *libc.TLS, sourceLen uLong) (r uLong) {
	return sourceLen + sourceLen>>libc.Int32FromInt32(12) + sourceLen>>libc.Int32FromInt32(14) + sourceLen>>libc.Int32FromInt32(25) + uint64(13)
}

const GF2_DIM = 32
const TBLS = 8

var crc_table = [8][256]z_crc_t{
	0: {
		1:   uint32(0x77073096),
		2:   uint32(0xee0e612c),
		3:   uint32(0x990951ba),
		4:   uint32(0x076dc419),
		5:   uint32(0x706af48f),
		6:   uint32(0xe963a535),
		7:   uint32(0x9e6495a3),
		8:   uint32(0x0edb8832),
		9:   uint32(0x79dcb8a4),
		10:  uint32(0xe0d5e91e),
		11:  uint32(0x97d2d988),
		12:  uint32(0x09b64c2b),
		13:  uint32(0x7eb17cbd),
		14:  uint32(0xe7b82d07),
		15:  uint32(0x90bf1d91),
		16:  uint32(0x1db71064),
		17:  uint32(0x6ab020f2),
		18:  uint32(0xf3b97148),
		19:  uint32(0x84be41de),
		20:  uint32(0x1adad47d),
		21:  uint32(0x6ddde4eb),
		22:  uint32(0xf4d4b551),
		23:  uint32(0x83d385c7),
		24:  uint32(0x136c9856),
		25:  uint32(0x646ba8c0),
		26:  uint32(0xfd62f97a),
		27:  uint32(0x8a65c9ec),
		28:  uint32(0x14015c4f),
		29:  uint32(0x63066cd9),
		30:  uint32(0xfa0f3d63),
		31:  uint32(0x8d080df5),
		32:  uint32(0x3b6e20c8),
		33:  uint32(0x4c69105e),
		34:  uint32(0xd56041e4),
		35:  uint32(0xa2677172),
		36:  uint32(0x3c03e4d1),
		37:  uint32(0x4b04d447),
		38:  uint32(0xd20d85fd),
		39:  uint32(0xa50ab56b),
		40:  uint32(0x35b5a8fa),
		41:  uint32(0x42b2986c),
		42:  uint32(0xdbbbc9d6),
		43:  uint32(0xacbcf940),
		44:  uint32(0x32d86ce3),
		45:  uint32(0x45df5c75),
		46:  uint32(0xdcd60dcf),
		47:  uint32(0xabd13d59),
		48:  uint32(0x26d930ac),
		49:  uint32(0x51de003a),
		50:  uint32(0xc8d75180),
		51:  uint32(0xbfd06116),
		52:  uint32(0x21b4f4b5),
		53:  uint32(0x56b3c423),
		54:  uint32(0xcfba9599),
		55:  uint32(0xb8bda50f),
		56:  uint32(0x2802b89e),
		57:  uint32(0x5f058808),
		58:  uint32(0xc60cd9b2),
		59:  uint32(0xb10be924),
		60:  uint32(0x2f6f7c87),
		61:  uint32(0x58684c11),
		62:  uint32(0xc1611dab),
		63:  uint32(0xb6662d3d),
		64:  uint32(0x76dc4190),
		65:  uint32(0x01db7106),
		66:  uint32(0x98d220bc),
		67:  uint32(0xefd5102a),
		68:  uint32(0x71b18589),
		69:  uint32(0x06b6b51f),
		70:  uint32(0x9fbfe4a5),
		71:  uint32(0xe8b8d433),
		72:  uint32(0x7807c9a2),
		73:  uint32(0x0f00f934),
		74:  uint32(0x9609a88e),
		75:  uint32(0xe10e9818),
		76:  uint32(0x7f6a0dbb),
		77:  uint32(0x086d3d2d),
		78:  uint32(0x91646c97),
		79:  uint32(0xe6635c01),
		80:  uint32(0x6b6b51f4),
		81:  uint32(0x1c6c6162),
		82:  uint32(0x856530d8),
		83:  uint32(0xf262004e),
		84:  uint32(0x6c0695ed),
		85:  uint32(0x1b01a57b),
		86:  uint32(0x8208f4c1),
		87:  uint32(0xf50fc457),
		88:  uint32(0x65b0d9c6),
		89:  uint32(0x12b7e950),
		90:  uint32(0x8bbeb8ea),
		91:  uint32(0xfcb9887c),
		92:  uint32(0x62dd1ddf),
		93:  uint32(0x15da2d49),
		94:  uint32(0x8cd37cf3),
		95:  uint32(0xfbd44c65),
		96:  uint32(0x4db26158),
		97:  uint32(0x3ab551ce),
		98:  uint32(0xa3bc0074),
		99:  uint32(0xd4bb30e2),
		100: uint32(0x4adfa541),
		101: uint32(0x3dd895d7),
		102: uint32(0xa4d1c46d),
		103: uint32(0xd3d6f4fb),
		104: uint32(0x4369e96a),
		105: uint32(0x346ed9fc),
		106: uint32(0xad678846),
		107: uint32(0xda60b8d0),
		108: uint32(0x44042d73),
		109: uint32(0x33031de5),
		110: uint32(0xaa0a4c5f),
		111: uint32(0xdd0d7cc9),
		112: uint32(0x5005713c),
		113: uint32(0x270241aa),
		114: uint32(0xbe0b1010),
		115: uint32(0xc90c2086),
		116: uint32(0x5768b525),
		117: uint32(0x206f85b3),
		118: uint32(0xb966d409),
		119: uint32(0xce61e49f),
		120: uint32(0x5edef90e),
		121: uint32(0x29d9c998),
		122: uint32(0xb0d09822),
		123: uint32(0xc7d7a8b4),
		124: uint32(0x59b33d17),
		125: uint32(0x2eb40d81),
		126: uint32(0xb7bd5c3b),
		127: uint32(0xc0ba6cad),
		128: uint32(0xedb88320),
		129: uint32(0x9abfb3b6),
		130: uint32(0x03b6e20c),
		131: uint32(0x74b1d29a),
		132: uint32(0xead54739),
		133: uint32(0x9dd277af),
		134: uint32(0x04db2615),
		135: uint32(0x73dc1683),
		136: uint32(0xe3630b12),
		137: uint32(0x94643b84),
		138: uint32(0x0d6d6a3e),
		139: uint32(0x7a6a5aa8),
		140: uint32(0xe40ecf0b),
		141: uint32(0x9309ff9d),
		142: uint32(0x0a00ae27),
		143: uint32(0x7d079eb1),
		144: uint32(0xf00f9344),
		145: uint32(0x8708a3d2),
		146: uint32(0x1e01f268),
		147: uint32(0x6906c2fe),
		148: uint32(0xf762575d),
		149: uint32(0x806567cb),
		150: uint32(0x196c3671),
		151: uint32(0x6e6b06e7),
		152: uint32(0xfed41b76),
		153: uint32(0x89d32be0),
		154: uint32(0x10da7a5a),
		155: uint32(0x67dd4acc),
		156: uint32(0xf9b9df6f),
		157: uint32(0x8ebeeff9),
		158: uint32(0x17b7be43),
		159: uint32(0x60b08ed5),
		160: uint32(0xd6d6a3e8),
		161: uint32(0xa1d1937e),
		162: uint32(0x38d8c2c4),
		163: uint32(0x4fdff252),
		164: uint32(0xd1bb67f1),
		165: uint32(0xa6bc5767),
		166: uint32(0x3fb506dd),
		167: uint32(0x48b2364b),
		168: uint32(0xd80d2bda),
		169: uint32(0xaf0a1b4c),
		170: uint32(0x36034af6),
		171: uint32(0x41047a60),
		172: uint32(0xdf60efc3),
		173: uint32(0xa867df55),
		174: uint32(0x316e8eef),
		175: uint32(0x4669be79),
		176: uint32(0xcb61b38c),
		177: uint32(0xbc66831a),
		178: uint32(0x256fd2a0),
		179: uint32(0x5268e236),
		180: uint32(0xcc0c7795),
		181: uint32(0xbb0b4703),
		182: uint32(0x220216b9),
		183: uint32(0x5505262f),
		184: uint32(0xc5ba3bbe),
		185: uint32(0xb2bd0b28),
		186: uint32(0x2bb45a92),
		187: uint32(0x5cb36a04),
		188: uint32(0xc2d7ffa7),
		189: uint32(0xb5d0cf31),
		190: uint32(0x2cd99e8b),
		191: uint32(0x5bdeae1d),
		192: uint32(0x9b64c2b0),
		193: uint32(0xec63f226),
		194: uint32(0x756aa39c),
		195: uint32(0x026d930a),
		196: uint32(0x9c0906a9),
		197: uint32(0xeb0e363f),
		198: uint32(0x72076785),
		199: uint32(0x05005713),
		200: uint32(0x95bf4a82),
		201: uint32(0xe2b87a14),
		202: uint32(0x7bb12bae),
		203: uint32(0x0cb61b38),
		204: uint32(0x92d28e9b),
		205: uint32(0xe5d5be0d),
		206: uint32(0x7cdcefb7),
		207: uint32(0x0bdbdf21),
		208: uint32(0x86d3d2d4),
		209: uint32(0xf1d4e242),
		210: uint32(0x68ddb3f8),
		211: uint32(0x1fda836e),
		212: uint32(0x81be16cd),
		213: uint32(0xf6b9265b),
		214: uint32(0x6fb077e1),
		215: uint32(0x18b74777),
		216: uint32(0x88085ae6),
		217: uint32(0xff0f6a70),
		218: uint32(0x66063bca),
		219: uint32(0x11010b5c),
		220: uint32(0x8f659eff),
		221: uint32(0xf862ae69),
		222: uint32(0x616bffd3),
		223: uint32(0x166ccf45),
		224: uint32(0xa00ae278),
		225: uint32(0xd70dd2ee),
		226: uint32(0x4e048354),
		227: uint32(0x3903b3c2),
		228: uint32(0xa7672661),
		229: uint32(0xd06016f7),
		230: uint32(0x4969474d),
		231: uint32(0x3e6e77db),
		232: uint32(0xaed16a4a),
		233: uint32(0xd9d65adc),
		234: uint32(0x40df0b66),
		235: uint32(0x37d83bf0),
		236: uint32(0xa9bcae53),
		237: uint32(0xdebb9ec5),
		238: uint32(0x47b2cf7f),
		239: uint32(0x30b5ffe9),
		240: uint32(0xbdbdf21c),
		241: uint32(0xcabac28a),
		242: uint32(0x53b39330),
		243: uint32(0x24b4a3a6),
		244: uint32(0xbad03605),
		245: uint32(0xcdd70693),
		246: uint32(0x54de5729),
		247: uint32(0x23d967bf),
		248: uint32(0xb3667a2e),
		249: uint32(0xc4614ab8),
		250: uint32(0x5d681b02),
		251: uint32(0x2a6f2b94),
		252: uint32(0xb40bbe37),
		253: uint32(0xc30c8ea1),
		254: uint32(0x5a05df1b),
		255: uint32(0x2d02ef8d),
	},
	1: {
		1:   uint32(0x191b3141),
		2:   uint32(0x32366282),
		3:   uint32(0x2b2d53c3),
		4:   uint32(0x646cc504),
		5:   uint32(0x7d77f445),
		6:   uint32(0x565aa786),
		7:   uint32(0x4f4196c7),
		8:   uint32(0xc8d98a08),
		9:   uint32(0xd1c2bb49),
		10:  uint32(0xfaefe88a),
		11:  uint32(0xe3f4d9cb),
		12:  uint32(0xacb54f0c),
		13:  uint32(0xb5ae7e4d),
		14:  uint32(0x9e832d8e),
		15:  uint32(0x87981ccf),
		16:  uint32(0x4ac21251),
		17:  uint32(0x53d92310),
		18:  uint32(0x78f470d3),
		19:  uint32(0x61ef4192),
		20:  uint32(0x2eaed755),
		21:  uint32(0x37b5e614),
		22:  uint32(0x1c98b5d7),
		23:  uint32(0x05838496),
		24:  uint32(0x821b9859),
		25:  uint32(0x9b00a918),
		26:  uint32(0xb02dfadb),
		27:  uint32(0xa936cb9a),
		28:  uint32(0xe6775d5d),
		29:  uint32(0xff6c6c1c),
		30:  uint32(0xd4413fdf),
		31:  uint32(0xcd5a0e9e),
		32:  uint32(0x958424a2),
		33:  uint32(0x8c9f15e3),
		34:  uint32(0xa7b24620),
		35:  uint32(0xbea97761),
		36:  uint32(0xf1e8e1a6),
		37:  uint32(0xe8f3d0e7),
		38:  uint32(0xc3de8324),
		39:  uint32(0xdac5b265),
		40:  uint32(0x5d5daeaa),
		41:  uint32(0x44469feb),
		42:  uint32(0x6f6bcc28),
		43:  uint32(0x7670fd69),
		44:  uint32(0x39316bae),
		45:  uint32(0x202a5aef),
		46:  uint32(0x0b07092c),
		47:  uint32(0x121c386d),
		48:  uint32(0xdf4636f3),
		49:  uint32(0xc65d07b2),
		50:  uint32(0xed705471),
		51:  uint32(0xf46b6530),
		52:  uint32(0xbb2af3f7),
		53:  uint32(0xa231c2b6),
		54:  uint32(0x891c9175),
		55:  uint32(0x9007a034),
		56:  uint32(0x179fbcfb),
		57:  uint32(0x0e848dba),
		58:  uint32(0x25a9de79),
		59:  uint32(0x3cb2ef38),
		60:  uint32(0x73f379ff),
		61:  uint32(0x6ae848be),
		62:  uint32(0x41c51b7d),
		63:  uint32(0x58de2a3c),
		64:  uint32(0xf0794f05),
		65:  uint32(0xe9627e44),
		66:  uint32(0xc24f2d87),
		67:  uint32(0xdb541cc6),
		68:  uint32(0x94158a01),
		69:  uint32(0x8d0ebb40),
		70:  uint32(0xa623e883),
		71:  uint32(0xbf38d9c2),
		72:  uint32(0x38a0c50d),
		73:  uint32(0x21bbf44c),
		74:  uint32(0x0a96a78f),
		75:  uint32(0x138d96ce),
		76:  uint32(0x5ccc0009),
		77:  uint32(0x45d73148),
		78:  uint32(0x6efa628b),
		79:  uint32(0x77e153ca),
		80:  uint32(0xbabb5d54),
		81:  uint32(0xa3a06c15),
		82:  uint32(0x888d3fd6),
		83:  uint32(0x91960e97),
		84:  uint32(0xded79850),
		85:  uint32(0xc7cca911),
		86:  uint32(0xece1fad2),
		87:  uint32(0xf5facb93),
		88:  uint32(0x7262d75c),
		89:  uint32(0x6b79e61d),
		90:  uint32(0x4054b5de),
		91:  uint32(0x594f849f),
		92:  uint32(0x160e1258),
		93:  uint32(0x0f152319),
		94:  uint32(0x243870da),
		95:  uint32(0x3d23419b),
		96:  uint32(0x65fd6ba7),
		97:  uint32(0x7ce65ae6),
		98:  uint32(0x57cb0925),
		99:  uint32(0x4ed03864),
		100: uint32(0x0191aea3),
		101: uint32(0x188a9fe2),
		102: uint32(0x33a7cc21),
		103: uint32(0x2abcfd60),
		104: uint32(0xad24e1af),
		105: uint32(0xb43fd0ee),
		106: uint32(0x9f12832d),
		107: uint32(0x8609b26c),
		108: uint32(0xc94824ab),
		109: uint32(0xd05315ea),
		110: uint32(0xfb7e4629),
		111: uint32(0xe2657768),
		112: uint32(0x2f3f79f6),
		113: uint32(0x362448b7),
		114: uint32(0x1d091b74),
		115: uint32(0x04122a35),
		116: uint32(0x4b53bcf2),
		117: uint32(0x52488db3),
		118: uint32(0x7965de70),
		119: uint32(0x607eef31),
		120: uint32(0xe7e6f3fe),
		121: uint32(0xfefdc2bf),
		122: uint32(0xd5d0917c),
		123: uint32(0xcccba03d),
		124: uint32(0x838a36fa),
		125: uint32(0x9a9107bb),
		126: uint32(0xb1bc5478),
		127: uint32(0xa8a76539),
		128: uint32(0x3b83984b),
		129: uint32(0x2298a90a),
		130: uint32(0x09b5fac9),
		131: uint32(0x10aecb88),
		132: uint32(0x5fef5d4f),
		133: uint32(0x46f46c0e),
		134: uint32(0x6dd93fcd),
		135: uint32(0x74c20e8c),
		136: uint32(0xf35a1243),
		137: uint32(0xea412302),
		138: uint32(0xc16c70c1),
		139: uint32(0xd8774180),
		140: uint32(0x9736d747),
		141: uint32(0x8e2de606),
		142: uint32(0xa500b5c5),
		143: uint32(0xbc1b8484),
		144: uint32(0x71418a1a),
		145: uint32(0x685abb5b),
		146: uint32(0x4377e898),
		147: uint32(0x5a6cd9d9),
		148: uint32(0x152d4f1e),
		149: uint32(0x0c367e5f),
		150: uint32(0x271b2d9c),
		151: uint32(0x3e001cdd),
		152: uint32(0xb9980012),
		153: uint32(0xa0833153),
		154: uint32(0x8bae6290),
		155: uint32(0x92b553d1),
		156: uint32(0xddf4c516),
		157: uint32(0xc4eff457),
		158: uint32(0xefc2a794),
		159: uint32(0xf6d996d5),
		160: uint32(0xae07bce9),
		161: uint32(0xb71c8da8),
		162: uint32(0x9c31de6b),
		163: uint32(0x852aef2a),
		164: uint32(0xca6b79ed),
		165: uint32(0xd37048ac),
		166: uint32(0xf85d1b6f),
		167: uint32(0xe1462a2e),
		168: uint32(0x66de36e1),
		169: uint32(0x7fc507a0),
		170: uint32(0x54e85463),
		171: uint32(0x4df36522),
		172: uint32(0x02b2f3e5),
		173: uint32(0x1ba9c2a4),
		174: uint32(0x30849167),
		175: uint32(0x299fa026),
		176: uint32(0xe4c5aeb8),
		177: uint32(0xfdde9ff9),
		178: uint32(0xd6f3cc3a),
		179: uint32(0xcfe8fd7b),
		180: uint32(0x80a96bbc),
		181: uint32(0x99b25afd),
		182: uint32(0xb29f093e),
		183: uint32(0xab84387f),
		184: uint32(0x2c1c24b0),
		185: uint32(0x350715f1),
		186: uint32(0x1e2a4632),
		187: uint32(0x07317773),
		188: uint32(0x4870e1b4),
		189: uint32(0x516bd0f5),
		190: uint32(0x7a468336),
		191: uint32(0x635db277),
		192: uint32(0xcbfad74e),
		193: uint32(0xd2e1e60f),
		194: uint32(0xf9ccb5cc),
		195: uint32(0xe0d7848d),
		196: uint32(0xaf96124a),
		197: uint32(0xb68d230b),
		198: uint32(0x9da070c8),
		199: uint32(0x84bb4189),
		200: uint32(0x03235d46),
		201: uint32(0x1a386c07),
		202: uint32(0x31153fc4),
		203: uint32(0x280e0e85),
		204: uint32(0x674f9842),
		205: uint32(0x7e54a903),
		206: uint32(0x5579fac0),
		207: uint32(0x4c62cb81),
		208: uint32(0x8138c51f),
		209: uint32(0x9823f45e),
		210: uint32(0xb30ea79d),
		211: uint32(0xaa1596dc),
		212: uint32(0xe554001b),
		213: uint32(0xfc4f315a),
		214: uint32(0xd7626299),
		215: uint32(0xce7953d8),
		216: uint32(0x49e14f17),
		217: uint32(0x50fa7e56),
		218: uint32(0x7bd72d95),
		219: uint32(0x62cc1cd4),
		220: uint32(0x2d8d8a13),
		221: uint32(0x3496bb52),
		222: uint32(0x1fbbe891),
		223: uint32(0x06a0d9d0),
		224: uint32(0x5e7ef3ec),
		225: uint32(0x4765c2ad),
		226: uint32(0x6c48916e),
		227: uint32(0x7553a02f),
		228: uint32(0x3a1236e8),
		229: uint32(0x230907a9),
		230: uint32(0x0824546a),
		231: uint32(0x113f652b),
		232: uint32(0x96a779e4),
		233: uint32(0x8fbc48a5),
		234: uint32(0xa4911b66),
		235: uint32(0xbd8a2a27),
		236: uint32(0xf2cbbce0),
		237: uint32(0xebd08da1),
		238: uint32(0xc0fdde62),
		239: uint32(0xd9e6ef23),
		240: uint32(0x14bce1bd),
		241: uint32(0x0da7d0fc),
		242: uint32(0x268a833f),
		243: uint32(0x3f91b27e),
		244: uint32(0x70d024b9),
		245: uint32(0x69cb15f8),
		246: uint32(0x42e6463b),
		247: uint32(0x5bfd777a),
		248: uint32(0xdc656bb5),
		249: uint32(0xc57e5af4),
		250: uint32(0xee530937),
		251: uint32(0xf7483876),
		252: uint32(0xb809aeb1),
		253: uint32(0xa1129ff0),
		254: uint32(0x8a3fcc33),
		255: uint32(0x9324fd72),
	},
	2: {
		1:   uint32(0x01c26a37),
		2:   uint32(0x0384d46e),
		3:   uint32(0x0246be59),
		4:   uint32(0x0709a8dc),
		5:   uint32(0x06cbc2eb),
		6:   uint32(0x048d7cb2),
		7:   uint32(0x054f1685),
		8:   uint32(0x0e1351b8),
		9:   uint32(0x0fd13b8f),
		10:  uint32(0x0d9785d6),
		11:  uint32(0x0c55efe1),
		12:  uint32(0x091af964),
		13:  uint32(0x08d89353),
		14:  uint32(0x0a9e2d0a),
		15:  uint32(0x0b5c473d),
		16:  uint32(0x1c26a370),
		17:  uint32(0x1de4c947),
		18:  uint32(0x1fa2771e),
		19:  uint32(0x1e601d29),
		20:  uint32(0x1b2f0bac),
		21:  uint32(0x1aed619b),
		22:  uint32(0x18abdfc2),
		23:  uint32(0x1969b5f5),
		24:  uint32(0x1235f2c8),
		25:  uint32(0x13f798ff),
		26:  uint32(0x11b126a6),
		27:  uint32(0x10734c91),
		28:  uint32(0x153c5a14),
		29:  uint32(0x14fe3023),
		30:  uint32(0x16b88e7a),
		31:  uint32(0x177ae44d),
		32:  uint32(0x384d46e0),
		33:  uint32(0x398f2cd7),
		34:  uint32(0x3bc9928e),
		35:  uint32(0x3a0bf8b9),
		36:  uint32(0x3f44ee3c),
		37:  uint32(0x3e86840b),
		38:  uint32(0x3cc03a52),
		39:  uint32(0x3d025065),
		40:  uint32(0x365e1758),
		41:  uint32(0x379c7d6f),
		42:  uint32(0x35dac336),
		43:  uint32(0x3418a901),
		44:  uint32(0x3157bf84),
		45:  uint32(0x3095d5b3),
		46:  uint32(0x32d36bea),
		47:  uint32(0x331101dd),
		48:  uint32(0x246be590),
		49:  uint32(0x25a98fa7),
		50:  uint32(0x27ef31fe),
		51:  uint32(0x262d5bc9),
		52:  uint32(0x23624d4c),
		53:  uint32(0x22a0277b),
		54:  uint32(0x20e69922),
		55:  uint32(0x2124f315),
		56:  uint32(0x2a78b428),
		57:  uint32(0x2bbade1f),
		58:  uint32(0x29fc6046),
		59:  uint32(0x283e0a71),
		60:  uint32(0x2d711cf4),
		61:  uint32(0x2cb376c3),
		62:  uint32(0x2ef5c89a),
		63:  uint32(0x2f37a2ad),
		64:  uint32(0x709a8dc0),
		65:  uint32(0x7158e7f7),
		66:  uint32(0x731e59ae),
		67:  uint32(0x72dc3399),
		68:  uint32(0x7793251c),
		69:  uint32(0x76514f2b),
		70:  uint32(0x7417f172),
		71:  uint32(0x75d59b45),
		72:  uint32(0x7e89dc78),
		73:  uint32(0x7f4bb64f),
		74:  uint32(0x7d0d0816),
		75:  uint32(0x7ccf6221),
		76:  uint32(0x798074a4),
		77:  uint32(0x78421e93),
		78:  uint32(0x7a04a0ca),
		79:  uint32(0x7bc6cafd),
		80:  uint32(0x6cbc2eb0),
		81:  uint32(0x6d7e4487),
		82:  uint32(0x6f38fade),
		83:  uint32(0x6efa90e9),
		84:  uint32(0x6bb5866c),
		85:  uint32(0x6a77ec5b),
		86:  uint32(0x68315202),
		87:  uint32(0x69f33835),
		88:  uint32(0x62af7f08),
		89:  uint32(0x636d153f),
		90:  uint32(0x612bab66),
		91:  uint32(0x60e9c151),
		92:  uint32(0x65a6d7d4),
		93:  uint32(0x6464bde3),
		94:  uint32(0x662203ba),
		95:  uint32(0x67e0698d),
		96:  uint32(0x48d7cb20),
		97:  uint32(0x4915a117),
		98:  uint32(0x4b531f4e),
		99:  uint32(0x4a917579),
		100: uint32(0x4fde63fc),
		101: uint32(0x4e1c09cb),
		102: uint32(0x4c5ab792),
		103: uint32(0x4d98dda5),
		104: uint32(0x46c49a98),
		105: uint32(0x4706f0af),
		106: uint32(0x45404ef6),
		107: uint32(0x448224c1),
		108: uint32(0x41cd3244),
		109: uint32(0x400f5873),
		110: uint32(0x4249e62a),
		111: uint32(0x438b8c1d),
		112: uint32(0x54f16850),
		113: uint32(0x55330267),
		114: uint32(0x5775bc3e),
		115: uint32(0x56b7d609),
		116: uint32(0x53f8c08c),
		117: uint32(0x523aaabb),
		118: uint32(0x507c14e2),
		119: uint32(0x51be7ed5),
		120: uint32(0x5ae239e8),
		121: uint32(0x5b2053df),
		122: uint32(0x5966ed86),
		123: uint32(0x58a487b1),
		124: uint32(0x5deb9134),
		125: uint32(0x5c29fb03),
		126: uint32(0x5e6f455a),
		127: uint32(0x5fad2f6d),
		128: uint32(0xe1351b80),
		129: uint32(0xe0f771b7),
		130: uint32(0xe2b1cfee),
		131: uint32(0xe373a5d9),
		132: uint32(0xe63cb35c),
		133: uint32(0xe7fed96b),
		134: uint32(0xe5b86732),
		135: uint32(0xe47a0d05),
		136: uint32(0xef264a38),
		137: uint32(0xeee4200f),
		138: uint32(0xeca29e56),
		139: uint32(0xed60f461),
		140: uint32(0xe82fe2e4),
		141: uint32(0xe9ed88d3),
		142: uint32(0xebab368a),
		143: uint32(0xea695cbd),
		144: uint32(0xfd13b8f0),
		145: uint32(0xfcd1d2c7),
		146: uint32(0xfe976c9e),
		147: uint32(0xff5506a9),
		148: uint32(0xfa1a102c),
		149: uint32(0xfbd87a1b),
		150: uint32(0xf99ec442),
		151: uint32(0xf85cae75),
		152: uint32(0xf300e948),
		153: uint32(0xf2c2837f),
		154: uint32(0xf0843d26),
		155: uint32(0xf1465711),
		156: uint32(0xf4094194),
		157: uint32(0xf5cb2ba3),
		158: uint32(0xf78d95fa),
		159: uint32(0xf64fffcd),
		160: uint32(0xd9785d60),
		161: uint32(0xd8ba3757),
		162: uint32(0xdafc890e),
		163: uint32(0xdb3ee339),
		164: uint32(0xde71f5bc),
		165: uint32(0xdfb39f8b),
		166: uint32(0xddf521d2),
		167: uint32(0xdc374be5),
		168: uint32(0xd76b0cd8),
		169: uint32(0xd6a966ef),
		170: uint32(0xd4efd8b6),
		171: uint32(0xd52db281),
		172: uint32(0xd062a404),
		173: uint32(0xd1a0ce33),
		174: uint32(0xd3e6706a),
		175: uint32(0xd2241a5d),
		176: uint32(0xc55efe10),
		177: uint32(0xc49c9427),
		178: uint32(0xc6da2a7e),
		179: uint32(0xc7184049),
		180: uint32(0xc25756cc),
		181: uint32(0xc3953cfb),
		182: uint32(0xc1d382a2),
		183: uint32(0xc011e895),
		184: uint32(0xcb4dafa8),
		185: uint32(0xca8fc59f),
		186: uint32(0xc8c97bc6),
		187: uint32(0xc90b11f1),
		188: uint32(0xcc440774),
		189: uint32(0xcd866d43),
		190: uint32(0xcfc0d31a),
		191: uint32(0xce02b92d),
		192: uint32(0x91af9640),
		193: uint32(0x906dfc77),
		194: uint32(0x922b422e),
		195: uint32(0x93e92819),
		196: uint32(0x96a63e9c),
		197: uint32(0x976454ab),
		198: uint32(0x9522eaf2),
		199: uint32(0x94e080c5),
		200: uint32(0x9fbcc7f8),
		201: uint32(0x9e7eadcf),
		202: uint32(0x9c381396),
		203: uint32(0x9dfa79a1),
		204: uint32(0x98b56f24),
		205: uint32(0x99770513),
		206: uint32(0x9b31bb4a),
		207: uint32(0x9af3d17d),
		208: uint32(0x8d893530),
		209: uint32(0x8c4b5f07),
		210: uint32(0x8e0de15e),
		211: uint32(0x8fcf8b69),
		212: uint32(0x8a809dec),
		213: uint32(0x8b42f7db),
		214: uint32(0x89044982),
		215: uint32(0x88c623b5),
		216: uint32(0x839a6488),
		217: uint32(0x82580ebf),
		218: uint32(0x801eb0e6),
		219: uint32(0x81dcdad1),
		220: uint32(0x8493cc54),
		221: uint32(0x8551a663),
		222: uint32(0x8717183a),
		223: uint32(0x86d5720d),
		224: uint32(0xa9e2d0a0),
		225: uint32(0xa820ba97),
		226: uint32(0xaa6604ce),
		227: uint32(0xaba46ef9),
		228: uint32(0xaeeb787c),
		229: uint32(0xaf29124b),
		230: uint32(0xad6fac12),
		231: uint32(0xacadc625),
		232: uint32(0xa7f18118),
		233: uint32(0xa633eb2f),
		234: uint32(0xa4755576),
		235: uint32(0xa5b73f41),
		236: uint32(0xa0f829c4),
		237: uint32(0xa13a43f3),
		238: uint32(0xa37cfdaa),
		239: uint32(0xa2be979d),
		240: uint32(0xb5c473d0),
		241: uint32(0xb40619e7),
		242: uint32(0xb640a7be),
		243: uint32(0xb782cd89),
		244: uint32(0xb2cddb0c),
		245: uint32(0xb30fb13b),
		246: uint32(0xb1490f62),
		247: uint32(0xb08b6555),
		248: uint32(0xbbd72268),
		249: uint32(0xba15485f),
		250: uint32(0xb853f606),
		251: uint32(0xb9919c31),
		252: uint32(0xbcde8ab4),
		253: uint32(0xbd1ce083),
		254: uint32(0xbf5a5eda),
		255: uint32(0xbe9834ed),
	},
	3: {
		1:   uint32(0xb8bc6765),
		2:   uint32(0xaa09c88b),
		3:   uint32(0x12b5afee),
		4:   uint32(0x8f629757),
		5:   uint32(0x37def032),
		6:   uint32(0x256b5fdc),
		7:   uint32(0x9dd738b9),
		8:   uint32(0xc5b428ef),
		9:   uint32(0x7d084f8a),
		10:  uint32(0x6fbde064),
		11:  uint32(0xd7018701),
		12:  uint32(0x4ad6bfb8),
		13:  uint32(0xf26ad8dd),
		14:  uint32(0xe0df7733),
		15:  uint32(0x58631056),
		16:  uint32(0x5019579f),
		17:  uint32(0xe8a530fa),
		18:  uint32(0xfa109f14),
		19:  uint32(0x42acf871),
		20:  uint32(0xdf7bc0c8),
		21:  uint32(0x67c7a7ad),
		22:  uint32(0x75720843),
		23:  uint32(0xcdce6f26),
		24:  uint32(0x95ad7f70),
		25:  uint32(0x2d111815),
		26:  uint32(0x3fa4b7fb),
		27:  uint32(0x8718d09e),
		28:  uint32(0x1acfe827),
		29:  uint32(0xa2738f42),
		30:  uint32(0xb0c620ac),
		31:  uint32(0x087a47c9),
		32:  uint32(0xa032af3e),
		33:  uint32(0x188ec85b),
		34:  uint32(0x0a3b67b5),
		35:  uint32(0xb28700d0),
		36:  uint32(0x2f503869),
		37:  uint32(0x97ec5f0c),
		38:  uint32(0x8559f0e2),
		39:  uint32(0x3de59787),
		40:  uint32(0x658687d1),
		41:  uint32(0xdd3ae0b4),
		42:  uint32(0xcf8f4f5a),
		43:  uint32(0x7733283f),
		44:  uint32(0xeae41086),
		45:  uint32(0x525877e3),
		46:  uint32(0x40edd80d),
		47:  uint32(0xf851bf68),
		48:  uint32(0xf02bf8a1),
		49:  uint32(0x48979fc4),
		50:  uint32(0x5a22302a),
		51:  uint32(0xe29e574f),
		52:  uint32(0x7f496ff6),
		53:  uint32(0xc7f50893),
		54:  uint32(0xd540a77d),
		55:  uint32(0x6dfcc018),
		56:  uint32(0x359fd04e),
		57:  uint32(0x8d23b72b),
		58:  uint32(0x9f9618c5),
		59:  uint32(0x272a7fa0),
		60:  uint32(0xbafd4719),
		61:  uint32(0x0241207c),
		62:  uint32(0x10f48f92),
		63:  uint32(0xa848e8f7),
		64:  uint32(0x9b14583d),
		65:  uint32(0x23a83f58),
		66:  uint32(0x311d90b6),
		67:  uint32(0x89a1f7d3),
		68:  uint32(0x1476cf6a),
		69:  uint32(0xaccaa80f),
		70:  uint32(0xbe7f07e1),
		71:  uint32(0x06c36084),
		72:  uint32(0x5ea070d2),
		73:  uint32(0xe61c17b7),
		74:  uint32(0xf4a9b859),
		75:  uint32(0x4c15df3c),
		76:  uint32(0xd1c2e785),
		77:  uint32(0x697e80e0),
		78:  uint32(0x7bcb2f0e),
		79:  uint32(0xc377486b),
		80:  uint32(0xcb0d0fa2),
		81:  uint32(0x73b168c7),
		82:  uint32(0x6104c729),
		83:  uint32(0xd9b8a04c),
		84:  uint32(0x446f98f5),
		85:  uint32(0xfcd3ff90),
		86:  uint32(0xee66507e),
		87:  uint32(0x56da371b),
		88:  uint32(0x0eb9274d),
		89:  uint32(0xb6054028),
		90:  uint32(0xa4b0efc6),
		91:  uint32(0x1c0c88a3),
		92:  uint32(0x81dbb01a),
		93:  uint32(0x3967d77f),
		94:  uint32(0x2bd27891),
		95:  uint32(0x936e1ff4),
		96:  uint32(0x3b26f703),
		97:  uint32(0x839a9066),
		98:  uint32(0x912f3f88),
		99:  uint32(0x299358ed),
		100: uint32(0xb4446054),
		101: uint32(0x0cf80731),
		102: uint32(0x1e4da8df),
		103: uint32(0xa6f1cfba),
		104: uint32(0xfe92dfec),
		105: uint32(0x462eb889),
		106: uint32(0x549b1767),
		107: uint32(0xec277002),
		108: uint32(0x71f048bb),
		109: uint32(0xc94c2fde),
		110: uint32(0xdbf98030),
		111: uint32(0x6345e755),
		112: uint32(0x6b3fa09c),
		113: uint32(0xd383c7f9),
		114: uint32(0xc1366817),
		115: uint32(0x798a0f72),
		116: uint32(0xe45d37cb),
		117: uint32(0x5ce150ae),
		118: uint32(0x4e54ff40),
		119: uint32(0xf6e89825),
		120: uint32(0xae8b8873),
		121: uint32(0x1637ef16),
		122: uint32(0x048240f8),
		123: uint32(0xbc3e279d),
		124: uint32(0x21e91f24),
		125: uint32(0x99557841),
		126: uint32(0x8be0d7af),
		127: uint32(0x335cb0ca),
		128: uint32(0xed59b63b),
		129: uint32(0x55e5d15e),
		130: uint32(0x47507eb0),
		131: uint32(0xffec19d5),
		132: uint32(0x623b216c),
		133: uint32(0xda874609),
		134: uint32(0xc832e9e7),
		135: uint32(0x708e8e82),
		136: uint32(0x28ed9ed4),
		137: uint32(0x9051f9b1),
		138: uint32(0x82e4565f),
		139: uint32(0x3a58313a),
		140: uint32(0xa78f0983),
		141: uint32(0x1f336ee6),
		142: uint32(0x0d86c108),
		143: uint32(0xb53aa66d),
		144: uint32(0xbd40e1a4),
		145: uint32(0x05fc86c1),
		146: uint32(0x1749292f),
		147: uint32(0xaff54e4a),
		148: uint32(0x322276f3),
		149: uint32(0x8a9e1196),
		150: uint32(0x982bbe78),
		151: uint32(0x2097d91d),
		152: uint32(0x78f4c94b),
		153: uint32(0xc048ae2e),
		154: uint32(0xd2fd01c0),
		155: uint32(0x6a4166a5),
		156: uint32(0xf7965e1c),
		157: uint32(0x4f2a3979),
		158: uint32(0x5d9f9697),
		159: uint32(0xe523f1f2),
		160: uint32(0x4d6b1905),
		161: uint32(0xf5d77e60),
		162: uint32(0xe762d18e),
		163: uint32(0x5fdeb6eb),
		164: uint32(0xc2098e52),
		165: uint32(0x7ab5e937),
		166: uint32(0x680046d9),
		167: uint32(0xd0bc21bc),
		168: uint32(0x88df31ea),
		169: uint32(0x3063568f),
		170: uint32(0x22d6f961),
		171: uint32(0x9a6a9e04),
		172: uint32(0x07bda6bd),
		173: uint32(0xbf01c1d8),
		174: uint32(0xadb46e36),
		175: uint32(0x15080953),
		176: uint32(0x1d724e9a),
		177: uint32(0xa5ce29ff),
		178: uint32(0xb77b8611),
		179: uint32(0x0fc7e174),
		180: uint32(0x9210d9cd),
		181: uint32(0x2aacbea8),
		182: uint32(0x38191146),
		183: uint32(0x80a57623),
		184: uint32(0xd8c66675),
		185: uint32(0x607a0110),
		186: uint32(0x72cfaefe),
		187: uint32(0xca73c99b),
		188: uint32(0x57a4f122),
		189: uint32(0xef189647),
		190: uint32(0xfdad39a9),
		191: uint32(0x45115ecc),
		192: uint32(0x764dee06),
		193: uint32(0xcef18963),
		194: uint32(0xdc44268d),
		195: uint32(0x64f841e8),
		196: uint32(0xf92f7951),
		197: uint32(0x41931e34),
		198: uint32(0x5326b1da),
		199: uint32(0xeb9ad6bf),
		200: uint32(0xb3f9c6e9),
		201: uint32(0x0b45a18c),
		202: uint32(0x19f00e62),
		203: uint32(0xa14c6907),
		204: uint32(0x3c9b51be),
		205: uint32(0x842736db),
		206: uint32(0x96929935),
		207: uint32(0x2e2efe50),
		208: uint32(0x2654b999),
		209: uint32(0x9ee8defc),
		210: uint32(0x8c5d7112),
		211: uint32(0x34e11677),
		212: uint32(0xa9362ece),
		213: uint32(0x118a49ab),
		214: uint32(0x033fe645),
		215: uint32(0xbb838120),
		216: uint32(0xe3e09176),
		217: uint32(0x5b5cf613),
		218: uint32(0x49e959fd),
		219: uint32(0xf1553e98),
		220: uint32(0x6c820621),
		221: uint32(0xd43e6144),
		222: uint32(0xc68bceaa),
		223: uint32(0x7e37a9cf),
		224: uint32(0xd67f4138),
		225: uint32(0x6ec3265d),
		226: uint32(0x7c7689b3),
		227: uint32(0xc4caeed6),
		228: uint32(0x591dd66f),
		229: uint32(0xe1a1b10a),
		230: uint32(0xf3141ee4),
		231: uint32(0x4ba87981),
		232: uint32(0x13cb69d7),
		233: uint32(0xab770eb2),
		234: uint32(0xb9c2a15c),
		235: uint32(0x017ec639),
		236: uint32(0x9ca9fe80),
		237: uint32(0x241599e5),
		238: uint32(0x36a0360b),
		239: uint32(0x8e1c516e),
		240: uint32(0x866616a7),
		241: uint32(0x3eda71c2),
		242: uint32(0x2c6fde2c),
		243: uint32(0x94d3b949),
		244: uint32(0x090481f0),
		245: uint32(0xb1b8e695),
		246: uint32(0xa30d497b),
		247: uint32(0x1bb12e1e),
		248: uint32(0x43d23e48),
		249: uint32(0xfb6e592d),
		250: uint32(0xe9dbf6c3),
		251: uint32(0x516791a6),
		252: uint32(0xccb0a91f),
		253: uint32(0x740cce7a),
		254: uint32(0x66b96194),
		255: uint32(0xde0506f1),
	},
	4: {
		1:   uint32(0x96300777),
		2:   uint32(0x2c610eee),
		3:   uint32(0xba510999),
		4:   uint32(0x19c46d07),
		5:   uint32(0x8ff46a70),
		6:   uint32(0x35a563e9),
		7:   uint32(0xa395649e),
		8:   uint32(0x3288db0e),
		9:   uint32(0xa4b8dc79),
		10:  uint32(0x1ee9d5e0),
		11:  uint32(0x88d9d297),
		12:  uint32(0x2b4cb609),
		13:  uint32(0xbd7cb17e),
		14:  uint32(0x072db8e7),
		15:  uint32(0x911dbf90),
		16:  uint32(0x6410b71d),
		17:  uint32(0xf220b06a),
		18:  uint32(0x4871b9f3),
		19:  uint32(0xde41be84),
		20:  uint32(0x7dd4da1a),
		21:  uint32(0xebe4dd6d),
		22:  uint32(0x51b5d4f4),
		23:  uint32(0xc785d383),
		24:  uint32(0x56986c13),
		25:  uint32(0xc0a86b64),
		26:  uint32(0x7af962fd),
		27:  uint32(0xecc9658a),
		28:  uint32(0x4f5c0114),
		29:  uint32(0xd96c0663),
		30:  uint32(0x633d0ffa),
		31:  uint32(0xf50d088d),
		32:  uint32(0xc8206e3b),
		33:  uint32(0x5e10694c),
		34:  uint32(0xe44160d5),
		35:  uint32(0x727167a2),
		36:  uint32(0xd1e4033c),
		37:  uint32(0x47d4044b),
		38:  uint32(0xfd850dd2),
		39:  uint32(0x6bb50aa5),
		40:  uint32(0xfaa8b535),
		41:  uint32(0x6c98b242),
		42:  uint32(0xd6c9bbdb),
		43:  uint32(0x40f9bcac),
		44:  uint32(0xe36cd832),
		45:  uint32(0x755cdf45),
		46:  uint32(0xcf0dd6dc),
		47:  uint32(0x593dd1ab),
		48:  uint32(0xac30d926),
		49:  uint32(0x3a00de51),
		50:  uint32(0x8051d7c8),
		51:  uint32(0x1661d0bf),
		52:  uint32(0xb5f4b421),
		53:  uint32(0x23c4b356),
		54:  uint32(0x9995bacf),
		55:  uint32(0x0fa5bdb8),
		56:  uint32(0x9eb80228),
		57:  uint32(0x0888055f),
		58:  uint32(0xb2d90cc6),
		59:  uint32(0x24e90bb1),
		60:  uint32(0x877c6f2f),
		61:  uint32(0x114c6858),
		62:  uint32(0xab1d61c1),
		63:  uint32(0x3d2d66b6),
		64:  uint32(0x9041dc76),
		65:  uint32(0x0671db01),
		66:  uint32(0xbc20d298),
		67:  uint32(0x2a10d5ef),
		68:  uint32(0x8985b171),
		69:  uint32(0x1fb5b606),
		70:  uint32(0xa5e4bf9f),
		71:  uint32(0x33d4b8e8),
		72:  uint32(0xa2c90778),
		73:  uint32(0x34f9000f),
		74:  uint32(0x8ea80996),
		75:  uint32(0x18980ee1),
		76:  uint32(0xbb0d6a7f),
		77:  uint32(0x2d3d6d08),
		78:  uint32(0x976c6491),
		79:  uint32(0x015c63e6),
		80:  uint32(0xf4516b6b),
		81:  uint32(0x62616c1c),
		82:  uint32(0xd8306585),
		83:  uint32(0x4e0062f2),
		84:  uint32(0xed95066c),
		85:  uint32(0x7ba5011b),
		86:  uint32(0xc1f40882),
		87:  uint32(0x57c40ff5),
		88:  uint32(0xc6d9b065),
		89:  uint32(0x50e9b712),
		90:  uint32(0xeab8be8b),
		91:  uint32(0x7c88b9fc),
		92:  uint32(0xdf1ddd62),
		93:  uint32(0x492dda15),
		94:  uint32(0xf37cd38c),
		95:  uint32(0x654cd4fb),
		96:  uint32(0x5861b24d),
		97:  uint32(0xce51b53a),
		98:  uint32(0x7400bca3),
		99:  uint32(0xe230bbd4),
		100: uint32(0x41a5df4a),
		101: uint32(0xd795d83d),
		102: uint32(0x6dc4d1a4),
		103: uint32(0xfbf4d6d3),
		104: uint32(0x6ae96943),
		105: uint32(0xfcd96e34),
		106: uint32(0x468867ad),
		107: uint32(0xd0b860da),
		108: uint32(0x732d0444),
		109: uint32(0xe51d0333),
		110: uint32(0x5f4c0aaa),
		111: uint32(0xc97c0ddd),
		112: uint32(0x3c710550),
		113: uint32(0xaa410227),
		114: uint32(0x10100bbe),
		115: uint32(0x86200cc9),
		116: uint32(0x25b56857),
		117: uint32(0xb3856f20),
		118: uint32(0x09d466b9),
		119: uint32(0x9fe461ce),
		120: uint32(0x0ef9de5e),
		121: uint32(0x98c9d929),
		122: uint32(0x2298d0b0),
		123: uint32(0xb4a8d7c7),
		124: uint32(0x173db359),
		125: uint32(0x810db42e),
		126: uint32(0x3b5cbdb7),
		127: uint32(0xad6cbac0),
		128: uint32(0x2083b8ed),
		129: uint32(0xb6b3bf9a),
		130: uint32(0x0ce2b603),
		131: uint32(0x9ad2b174),
		132: uint32(0x3947d5ea),
		133: uint32(0xaf77d29d),
		134: uint32(0x1526db04),
		135: uint32(0x8316dc73),
		136: uint32(0x120b63e3),
		137: uint32(0x843b6494),
		138: uint32(0x3e6a6d0d),
		139: uint32(0xa85a6a7a),
		140: uint32(0x0bcf0ee4),
		141: uint32(0x9dff0993),
		142: uint32(0x27ae000a),
		143: uint32(0xb19e077d),
		144: uint32(0x44930ff0),
		145: uint32(0xd2a30887),
		146: uint32(0x68f2011e),
		147: uint32(0xfec20669),
		148: uint32(0x5d5762f7),
		149: uint32(0xcb676580),
		150: uint32(0x71366c19),
		151: uint32(0xe7066b6e),
		152: uint32(0x761bd4fe),
		153: uint32(0xe02bd389),
		154: uint32(0x5a7ada10),
		155: uint32(0xcc4add67),
		156: uint32(0x6fdfb9f9),
		157: uint32(0xf9efbe8e),
		158: uint32(0x43beb717),
		159: uint32(0xd58eb060),
		160: uint32(0xe8a3d6d6),
		161: uint32(0x7e93d1a1),
		162: uint32(0xc4c2d838),
		163: uint32(0x52f2df4f),
		164: uint32(0xf167bbd1),
		165: uint32(0x6757bca6),
		166: uint32(0xdd06b53f),
		167: uint32(0x4b36b248),
		168: uint32(0xda2b0dd8),
		169: uint32(0x4c1b0aaf),
		170: uint32(0xf64a0336),
		171: uint32(0x607a0441),
		172: uint32(0xc3ef60df),
		173: uint32(0x55df67a8),
		174: uint32(0xef8e6e31),
		175: uint32(0x79be6946),
		176: uint32(0x8cb361cb),
		177: uint32(0x1a8366bc),
		178: uint32(0xa0d26f25),
		179: uint32(0x36e26852),
		180: uint32(0x95770ccc),
		181: uint32(0x03470bbb),
		182: uint32(0xb9160222),
		183: uint32(0x2f260555),
		184: uint32(0xbe3bbac5),
		185: uint32(0x280bbdb2),
		186: uint32(0x925ab42b),
		187: uint32(0x046ab35c),
		188: uint32(0xa7ffd7c2),
		189: uint32(0x31cfd0b5),
		190: uint32(0x8b9ed92c),
		191: uint32(0x1daede5b),
		192: uint32(0xb0c2649b),
		193: uint32(0x26f263ec),
		194: uint32(0x9ca36a75),
		195: uint32(0x0a936d02),
		196: uint32(0xa906099c),
		197: uint32(0x3f360eeb),
		198: uint32(0x85670772),
		199: uint32(0x13570005),
		200: uint32(0x824abf95),
		201: uint32(0x147ab8e2),
		202: uint32(0xae2bb17b),
		203: uint32(0x381bb60c),
		204: uint32(0x9b8ed292),
		205: uint32(0x0dbed5e5),
		206: uint32(0xb7efdc7c),
		207: uint32(0x21dfdb0b),
		208: uint32(0xd4d2d386),
		209: uint32(0x42e2d4f1),
		210: uint32(0xf8b3dd68),
		211: uint32(0x6e83da1f),
		212: uint32(0xcd16be81),
		213: uint32(0x5b26b9f6),
		214: uint32(0xe177b06f),
		215: uint32(0x7747b718),
		216: uint32(0xe65a0888),
		217: uint32(0x706a0fff),
		218: uint32(0xca3b0666),
		219: uint32(0x5c0b0111),
		220: uint32(0xff9e658f),
		221: uint32(0x69ae62f8),
		222: uint32(0xd3ff6b61),
		223: uint32(0x45cf6c16),
		224: uint32(0x78e20aa0),
		225: uint32(0xeed20dd7),
		226: uint32(0x5483044e),
		227: uint32(0xc2b30339),
		228: uint32(0x612667a7),
		229: uint32(0xf71660d0),
		230: uint32(0x4d476949),
		231: uint32(0xdb776e3e),
		232: uint32(0x4a6ad1ae),
		233: uint32(0xdc5ad6d9),
		234: uint32(0x660bdf40),
		235: uint32(0xf03bd837),
		236: uint32(0x53aebca9),
		237: uint32(0xc59ebbde),
		238: uint32(0x7fcfb247),
		239: uint32(0xe9ffb530),
		240: uint32(0x1cf2bdbd),
		241: uint32(0x8ac2baca),
		242: uint32(0x3093b353),
		243: uint32(0xa6a3b424),
		244: uint32(0x0536d0ba),
		245: uint32(0x9306d7cd),
		246: uint32(0x2957de54),
		247: uint32(0xbf67d923),
		248: uint32(0x2e7a66b3),
		249: uint32(0xb84a61c4),
		250: uint32(0x021b685d),
		251: uint32(0x942b6f2a),
		252: uint32(0x37be0bb4),
		253: uint32(0xa18e0cc3),
		254: uint32(0x1bdf055a),
		255: uint32(0x8def022d),
	},
	5: {
		1:   uint32(0x41311b19),
		2:   uint32(0x82623632),
		3:   uint32(0xc3532d2b),
		4:   uint32(0x04c56c64),
		5:   uint32(0x45f4777d),
		6:   uint32(0x86a75a56),
		7:   uint32(0xc796414f),
		8:   uint32(0x088ad9c8),
		9:   uint32(0x49bbc2d1),
		10:  uint32(0x8ae8effa),
		11:  uint32(0xcbd9f4e3),
		12:  uint32(0x0c4fb5ac),
		13:  uint32(0x4d7eaeb5),
		14:  uint32(0x8e2d839e),
		15:  uint32(0xcf1c9887),
		16:  uint32(0x5112c24a),
		17:  uint32(0x1023d953),
		18:  uint32(0xd370f478),
		19:  uint32(0x9241ef61),
		20:  uint32(0x55d7ae2e),
		21:  uint32(0x14e6b537),
		22:  uint32(0xd7b5981c),
		23:  uint32(0x96848305),
		24:  uint32(0x59981b82),
		25:  uint32(0x18a9009b),
		26:  uint32(0xdbfa2db0),
		27:  uint32(0x9acb36a9),
		28:  uint32(0x5d5d77e6),
		29:  uint32(0x1c6c6cff),
		30:  uint32(0xdf3f41d4),
		31:  uint32(0x9e0e5acd),
		32:  uint32(0xa2248495),
		33:  uint32(0xe3159f8c),
		34:  uint32(0x2046b2a7),
		35:  uint32(0x6177a9be),
		36:  uint32(0xa6e1e8f1),
		37:  uint32(0xe7d0f3e8),
		38:  uint32(0x2483dec3),
		39:  uint32(0x65b2c5da),
		40:  uint32(0xaaae5d5d),
		41:  uint32(0xeb9f4644),
		42:  uint32(0x28cc6b6f),
		43:  uint32(0x69fd7076),
		44:  uint32(0xae6b3139),
		45:  uint32(0xef5a2a20),
		46:  uint32(0x2c09070b),
		47:  uint32(0x6d381c12),
		48:  uint32(0xf33646df),
		49:  uint32(0xb2075dc6),
		50:  uint32(0x715470ed),
		51:  uint32(0x30656bf4),
		52:  uint32(0xf7f32abb),
		53:  uint32(0xb6c231a2),
		54:  uint32(0x75911c89),
		55:  uint32(0x34a00790),
		56:  uint32(0xfbbc9f17),
		57:  uint32(0xba8d840e),
		58:  uint32(0x79dea925),
		59:  uint32(0x38efb23c),
		60:  uint32(0xff79f373),
		61:  uint32(0xbe48e86a),
		62:  uint32(0x7d1bc541),
		63:  uint32(0x3c2ade58),
		64:  uint32(0x054f79f0),
		65:  uint32(0x447e62e9),
		66:  uint32(0x872d4fc2),
		67:  uint32(0xc61c54db),
		68:  uint32(0x018a1594),
		69:  uint32(0x40bb0e8d),
		70:  uint32(0x83e823a6),
		71:  uint32(0xc2d938bf),
		72:  uint32(0x0dc5a038),
		73:  uint32(0x4cf4bb21),
		74:  uint32(0x8fa7960a),
		75:  uint32(0xce968d13),
		76:  uint32(0x0900cc5c),
		77:  uint32(0x4831d745),
		78:  uint32(0x8b62fa6e),
		79:  uint32(0xca53e177),
		80:  uint32(0x545dbbba),
		81:  uint32(0x156ca0a3),
		82:  uint32(0xd63f8d88),
		83:  uint32(0x970e9691),
		84:  uint32(0x5098d7de),
		85:  uint32(0x11a9ccc7),
		86:  uint32(0xd2fae1ec),
		87:  uint32(0x93cbfaf5),
		88:  uint32(0x5cd76272),
		89:  uint32(0x1de6796b),
		90:  uint32(0xdeb55440),
		91:  uint32(0x9f844f59),
		92:  uint32(0x58120e16),
		93:  uint32(0x1923150f),
		94:  uint32(0xda703824),
		95:  uint32(0x9b41233d),
		96:  uint32(0xa76bfd65),
		97:  uint32(0xe65ae67c),
		98:  uint32(0x2509cb57),
		99:  uint32(0x6438d04e),
		100: uint32(0xa3ae9101),
		101: uint32(0xe29f8a18),
		102: uint32(0x21cca733),
		103: uint32(0x60fdbc2a),
		104: uint32(0xafe124ad),
		105: uint32(0xeed03fb4),
		106: uint32(0x2d83129f),
		107: uint32(0x6cb20986),
		108: uint32(0xab2448c9),
		109: uint32(0xea1553d0),
		110: uint32(0x29467efb),
		111: uint32(0x687765e2),
		112: uint32(0xf6793f2f),
		113: uint32(0xb7482436),
		114: uint32(0x741b091d),
		115: uint32(0x352a1204),
		116: uint32(0xf2bc534b),
		117: uint32(0xb38d4852),
		118: uint32(0x70de6579),
		119: uint32(0x31ef7e60),
		120: uint32(0xfef3e6e7),
		121: uint32(0xbfc2fdfe),
		122: uint32(0x7c91d0d5),
		123: uint32(0x3da0cbcc),
		124: uint32(0xfa368a83),
		125: uint32(0xbb07919a),
		126: uint32(0x7854bcb1),
		127: uint32(0x3965a7a8),
		128: uint32(0x4b98833b),
		129: uint32(0x0aa99822),
		130: uint32(0xc9fab509),
		131: uint32(0x88cbae10),
		132: uint32(0x4f5def5f),
		133: uint32(0x0e6cf446),
		134: uint32(0xcd3fd96d),
		135: uint32(0x8c0ec274),
		136: uint32(0x43125af3),
		137: uint32(0x022341ea),
		138: uint32(0xc1706cc1),
		139: uint32(0x804177d8),
		140: uint32(0x47d73697),
		141: uint32(0x06e62d8e),
		142: uint32(0xc5b500a5),
		143: uint32(0x84841bbc),
		144: uint32(0x1a8a4171),
		145: uint32(0x5bbb5a68),
		146: uint32(0x98e87743),
		147: uint32(0xd9d96c5a),
		148: uint32(0x1e4f2d15),
		149: uint32(0x5f7e360c),
		150: uint32(0x9c2d1b27),
		151: uint32(0xdd1c003e),
		152: uint32(0x120098b9),
		153: uint32(0x533183a0),
		154: uint32(0x9062ae8b),
		155: uint32(0xd153b592),
		156: uint32(0x16c5f4dd),
		157: uint32(0x57f4efc4),
		158: uint32(0x94a7c2ef),
		159: uint32(0xd596d9f6),
		160: uint32(0xe9bc07ae),
		161: uint32(0xa88d1cb7),
		162: uint32(0x6bde319c),
		163: uint32(0x2aef2a85),
		164: uint32(0xed796bca),
		165: uint32(0xac4870d3),
		166: uint32(0x6f1b5df8),
		167: uint32(0x2e2a46e1),
		168: uint32(0xe136de66),
		169: uint32(0xa007c57f),
		170: uint32(0x6354e854),
		171: uint32(0x2265f34d),
		172: uint32(0xe5f3b202),
		173: uint32(0xa4c2a91b),
		174: uint32(0x67918430),
		175: uint32(0x26a09f29),
		176: uint32(0xb8aec5e4),
		177: uint32(0xf99fdefd),
		178: uint32(0x3accf3d6),
		179: uint32(0x7bfde8cf),
		180: uint32(0xbc6ba980),
		181: uint32(0xfd5ab299),
		182: uint32(0x3e099fb2),
		183: uint32(0x7f3884ab),
		184: uint32(0xb0241c2c),
		185: uint32(0xf1150735),
		186: uint32(0x32462a1e),
		187: uint32(0x73773107),
		188: uint32(0xb4e17048),
		189: uint32(0xf5d06b51),
		190: uint32(0x3683467a),
		191: uint32(0x77b25d63),
		192: uint32(0x4ed7facb),
		193: uint32(0x0fe6e1d2),
		194: uint32(0xccb5ccf9),
		195: uint32(0x8d84d7e0),
		196: uint32(0x4a1296af),
		197: uint32(0x0b238db6),
		198: uint32(0xc870a09d),
		199: uint32(0x8941bb84),
		200: uint32(0x465d2303),
		201: uint32(0x076c381a),
		202: uint32(0xc43f1531),
		203: uint32(0x850e0e28),
		204: uint32(0x42984f67),
		205: uint32(0x03a9547e),
		206: uint32(0xc0fa7955),
		207: uint32(0x81cb624c),
		208: uint32(0x1fc53881),
		209: uint32(0x5ef42398),
		210: uint32(0x9da70eb3),
		211: uint32(0xdc9615aa),
		212: uint32(0x1b0054e5),
		213: uint32(0x5a314ffc),
		214: uint32(0x996262d7),
		215: uint32(0xd85379ce),
		216: uint32(0x174fe149),
		217: uint32(0x567efa50),
		218: uint32(0x952dd77b),
		219: uint32(0xd41ccc62),
		220: uint32(0x138a8d2d),
		221: uint32(0x52bb9634),
		222: uint32(0x91e8bb1f),
		223: uint32(0xd0d9a006),
		224: uint32(0xecf37e5e),
		225: uint32(0xadc26547),
		226: uint32(0x6e91486c),
		227: uint32(0x2fa05375),
		228: uint32(0xe836123a),
		229: uint32(0xa9070923),
		230: uint32(0x6a542408),
		231: uint32(0x2b653f11),
		232: uint32(0xe479a796),
		233: uint32(0xa548bc8f),
		234: uint32(0x661b91a4),
		235: uint32(0x272a8abd),
		236: uint32(0xe0bccbf2),
		237: uint32(0xa18dd0eb),
		238: uint32(0x62defdc0),
		239: uint32(0x23efe6d9),
		240: uint32(0xbde1bc14),
		241: uint32(0xfcd0a70d),
		242: uint32(0x3f838a26),
		243: uint32(0x7eb2913f),
		244: uint32(0xb924d070),
		245: uint32(0xf815cb69),
		246: uint32(0x3b46e642),
		247: uint32(0x7a77fd5b),
		248: uint32(0xb56b65dc),
		249: uint32(0xf45a7ec5),
		250: uint32(0x370953ee),
		251: uint32(0x763848f7),
		252: uint32(0xb1ae09b8),
		253: uint32(0xf09f12a1),
		254: uint32(0x33cc3f8a),
		255: uint32(0x72fd2493),
	},
	6: {
		1:   uint32(0x376ac201),
		2:   uint32(0x6ed48403),
		3:   uint32(0x59be4602),
		4:   uint32(0xdca80907),
		5:   uint32(0xebc2cb06),
		6:   uint32(0xb27c8d04),
		7:   uint32(0x85164f05),
		8:   uint32(0xb851130e),
		9:   uint32(0x8f3bd10f),
		10:  uint32(0xd685970d),
		11:  uint32(0xe1ef550c),
		12:  uint32(0x64f91a09),
		13:  uint32(0x5393d808),
		14:  uint32(0x0a2d9e0a),
		15:  uint32(0x3d475c0b),
		16:  uint32(0x70a3261c),
		17:  uint32(0x47c9e41d),
		18:  uint32(0x1e77a21f),
		19:  uint32(0x291d601e),
		20:  uint32(0xac0b2f1b),
		21:  uint32(0x9b61ed1a),
		22:  uint32(0xc2dfab18),
		23:  uint32(0xf5b56919),
		24:  uint32(0xc8f23512),
		25:  uint32(0xff98f713),
		26:  uint32(0xa626b111),
		27:  uint32(0x914c7310),
		28:  uint32(0x145a3c15),
		29:  uint32(0x2330fe14),
		30:  uint32(0x7a8eb816),
		31:  uint32(0x4de47a17),
		32:  uint32(0xe0464d38),
		33:  uint32(0xd72c8f39),
		34:  uint32(0x8e92c93b),
		35:  uint32(0xb9f80b3a),
		36:  uint32(0x3cee443f),
		37:  uint32(0x0b84863e),
		38:  uint32(0x523ac03c),
		39:  uint32(0x6550023d),
		40:  uint32(0x58175e36),
		41:  uint32(0x6f7d9c37),
		42:  uint32(0x36c3da35),
		43:  uint32(0x01a91834),
		44:  uint32(0x84bf5731),
		45:  uint32(0xb3d59530),
		46:  uint32(0xea6bd332),
		47:  uint32(0xdd011133),
		48:  uint32(0x90e56b24),
		49:  uint32(0xa78fa925),
		50:  uint32(0xfe31ef27),
		51:  uint32(0xc95b2d26),
		52:  uint32(0x4c4d6223),
		53:  uint32(0x7b27a022),
		54:  uint32(0x2299e620),
		55:  uint32(0x15f32421),
		56:  uint32(0x28b4782a),
		57:  uint32(0x1fdeba2b),
		58:  uint32(0x4660fc29),
		59:  uint32(0x710a3e28),
		60:  uint32(0xf41c712d),
		61:  uint32(0xc376b32c),
		62:  uint32(0x9ac8f52e),
		63:  uint32(0xada2372f),
		64:  uint32(0xc08d9a70),
		65:  uint32(0xf7e75871),
		66:  uint32(0xae591e73),
		67:  uint32(0x9933dc72),
		68:  uint32(0x1c259377),
		69:  uint32(0x2b4f5176),
		70:  uint32(0x72f11774),
		71:  uint32(0x459bd575),
		72:  uint32(0x78dc897e),
		73:  uint32(0x4fb64b7f),
		74:  uint32(0x16080d7d),
		75:  uint32(0x2162cf7c),
		76:  uint32(0xa4748079),
		77:  uint32(0x931e4278),
		78:  uint32(0xcaa0047a),
		79:  uint32(0xfdcac67b),
		80:  uint32(0xb02ebc6c),
		81:  uint32(0x87447e6d),
		82:  uint32(0xdefa386f),
		83:  uint32(0xe990fa6e),
		84:  uint32(0x6c86b56b),
		85:  uint32(0x5bec776a),
		86:  uint32(0x02523168),
		87:  uint32(0x3538f369),
		88:  uint32(0x087faf62),
		89:  uint32(0x3f156d63),
		90:  uint32(0x66ab2b61),
		91:  uint32(0x51c1e960),
		92:  uint32(0xd4d7a665),
		93:  uint32(0xe3bd6464),
		94:  uint32(0xba032266),
		95:  uint32(0x8d69e067),
		96:  uint32(0x20cbd748),
		97:  uint32(0x17a11549),
		98:  uint32(0x4e1f534b),
		99:  uint32(0x7975914a),
		100: uint32(0xfc63de4f),
		101: uint32(0xcb091c4e),
		102: uint32(0x92b75a4c),
		103: uint32(0xa5dd984d),
		104: uint32(0x989ac446),
		105: uint32(0xaff00647),
		106: uint32(0xf64e4045),
		107: uint32(0xc1248244),
		108: uint32(0x4432cd41),
		109: uint32(0x73580f40),
		110: uint32(0x2ae64942),
		111: uint32(0x1d8c8b43),
		112: uint32(0x5068f154),
		113: uint32(0x67023355),
		114: uint32(0x3ebc7557),
		115: uint32(0x09d6b756),
		116: uint32(0x8cc0f853),
		117: uint32(0xbbaa3a52),
		118: uint32(0xe2147c50),
		119: uint32(0xd57ebe51),
		120: uint32(0xe839e25a),
		121: uint32(0xdf53205b),
		122: uint32(0x86ed6659),
		123: uint32(0xb187a458),
		124: uint32(0x3491eb5d),
		125: uint32(0x03fb295c),
		126: uint32(0x5a456f5e),
		127: uint32(0x6d2fad5f),
		128: uint32(0x801b35e1),
		129: uint32(0xb771f7e0),
		130: uint32(0xeecfb1e2),
		131: uint32(0xd9a573e3),
		132: uint32(0x5cb33ce6),
		133: uint32(0x6bd9fee7),
		134: uint32(0x3267b8e5),
		135: uint32(0x050d7ae4),
		136: uint32(0x384a26ef),
		137: uint32(0x0f20e4ee),
		138: uint32(0x569ea2ec),
		139: uint32(0x61f460ed),
		140: uint32(0xe4e22fe8),
		141: uint32(0xd388ede9),
		142: uint32(0x8a36abeb),
		143: uint32(0xbd5c69ea),
		144: uint32(0xf0b813fd),
		145: uint32(0xc7d2d1fc),
		146: uint32(0x9e6c97fe),
		147: uint32(0xa90655ff),
		148: uint32(0x2c101afa),
		149: uint32(0x1b7ad8fb),
		150: uint32(0x42c49ef9),
		151: uint32(0x75ae5cf8),
		152: uint32(0x48e900f3),
		153: uint32(0x7f83c2f2),
		154: uint32(0x263d84f0),
		155: uint32(0x115746f1),
		156: uint32(0x944109f4),
		157: uint32(0xa32bcbf5),
		158: uint32(0xfa958df7),
		159: uint32(0xcdff4ff6),
		160: uint32(0x605d78d9),
		161: uint32(0x5737bad8),
		162: uint32(0x0e89fcda),
		163: uint32(0x39e33edb),
		164: uint32(0xbcf571de),
		165: uint32(0x8b9fb3df),
		166: uint32(0xd221f5dd),
		167: uint32(0xe54b37dc),
		168: uint32(0xd80c6bd7),
		169: uint32(0xef66a9d6),
		170: uint32(0xb6d8efd4),
		171: uint32(0x81b22dd5),
		172: uint32(0x04a462d0),
		173: uint32(0x33cea0d1),
		174: uint32(0x6a70e6d3),
		175: uint32(0x5d1a24d2),
		176: uint32(0x10fe5ec5),
		177: uint32(0x27949cc4),
		178: uint32(0x7e2adac6),
		179: uint32(0x494018c7),
		180: uint32(0xcc5657c2),
		181: uint32(0xfb3c95c3),
		182: uint32(0xa282d3c1),
		183: uint32(0x95e811c0),
		184: uint32(0xa8af4dcb),
		185: uint32(0x9fc58fca),
		186: uint32(0xc67bc9c8),
		187: uint32(0xf1110bc9),
		188: uint32(0x740744cc),
		189: uint32(0x436d86cd),
		190: uint32(0x1ad3c0cf),
		191: uint32(0x2db902ce),
		192: uint32(0x4096af91),
		193: uint32(0x77fc6d90),
		194: uint32(0x2e422b92),
		195: uint32(0x1928e993),
		196: uint32(0x9c3ea696),
		197: uint32(0xab546497),
		198: uint32(0xf2ea2295),
		199: uint32(0xc580e094),
		200: uint32(0xf8c7bc9f),
		201: uint32(0xcfad7e9e),
		202: uint32(0x9613389c),
		203: uint32(0xa179fa9d),
		204: uint32(0x246fb598),
		205: uint32(0x13057799),
		206: uint32(0x4abb319b),
		207: uint32(0x7dd1f39a),
		208: uint32(0x3035898d),
		209: uint32(0x075f4b8c),
		210: uint32(0x5ee10d8e),
		211: uint32(0x698bcf8f),
		212: uint32(0xec9d808a),
		213: uint32(0xdbf7428b),
		214: uint32(0x82490489),
		215: uint32(0xb523c688),
		216: uint32(0x88649a83),
		217: uint32(0xbf0e5882),
		218: uint32(0xe6b01e80),
		219: uint32(0xd1dadc81),
		220: uint32(0x54cc9384),
		221: uint32(0x63a65185),
		222: uint32(0x3a181787),
		223: uint32(0x0d72d586),
		224: uint32(0xa0d0e2a9),
		225: uint32(0x97ba20a8),
		226: uint32(0xce0466aa),
		227: uint32(0xf96ea4ab),
		228: uint32(0x7c78ebae),
		229: uint32(0x4b1229af),
		230: uint32(0x12ac6fad),
		231: uint32(0x25c6adac),
		232: uint32(0x1881f1a7),
		233: uint32(0x2feb33a6),
		234: uint32(0x765575a4),
		235: uint32(0x413fb7a5),
		236: uint32(0xc429f8a0),
		237: uint32(0xf3433aa1),
		238: uint32(0xaafd7ca3),
		239: uint32(0x9d97bea2),
		240: uint32(0xd073c4b5),
		241: uint32(0xe71906b4),
		242: uint32(0xbea740b6),
		243: uint32(0x89cd82b7),
		244: uint32(0x0cdbcdb2),
		245: uint32(0x3bb10fb3),
		246: uint32(0x620f49b1),
		247: uint32(0x55658bb0),
		248: uint32(0x6822d7bb),
		249: uint32(0x5f4815ba),
		250: uint32(0x06f653b8),
		251: uint32(0x319c91b9),
		252: uint32(0xb48adebc),
		253: uint32(0x83e01cbd),
		254: uint32(0xda5e5abf),
		255: uint32(0xed3498be),
	},
	7: {
		1:   uint32(0x6567bcb8),
		2:   uint32(0x8bc809aa),
		3:   uint32(0xeeafb512),
		4:   uint32(0x5797628f),
		5:   uint32(0x32f0de37),
		6:   uint32(0xdc5f6b25),
		7:   uint32(0xb938d79d),
		8:   uint32(0xef28b4c5),
		9:   uint32(0x8a4f087d),
		10:  uint32(0x64e0bd6f),
		11:  uint32(0x018701d7),
		12:  uint32(0xb8bfd64a),
		13:  uint32(0xddd86af2),
		14:  uint32(0x3377dfe0),
		15:  uint32(0x56106358),
		16:  uint32(0x9f571950),
		17:  uint32(0xfa30a5e8),
		18:  uint32(0x149f10fa),
		19:  uint32(0x71f8ac42),
		20:  uint32(0xc8c07bdf),
		21:  uint32(0xada7c767),
		22:  uint32(0x43087275),
		23:  uint32(0x266fcecd),
		24:  uint32(0x707fad95),
		25:  uint32(0x1518112d),
		26:  uint32(0xfbb7a43f),
		27:  uint32(0x9ed01887),
		28:  uint32(0x27e8cf1a),
		29:  uint32(0x428f73a2),
		30:  uint32(0xac20c6b0),
		31:  uint32(0xc9477a08),
		32:  uint32(0x3eaf32a0),
		33:  uint32(0x5bc88e18),
		34:  uint32(0xb5673b0a),
		35:  uint32(0xd00087b2),
		36:  uint32(0x6938502f),
		37:  uint32(0x0c5fec97),
		38:  uint32(0xe2f05985),
		39:  uint32(0x8797e53d),
		40:  uint32(0xd1878665),
		41:  uint32(0xb4e03add),
		42:  uint32(0x5a4f8fcf),
		43:  uint32(0x3f283377),
		44:  uint32(0x8610e4ea),
		45:  uint32(0xe3775852),
		46:  uint32(0x0dd8ed40),
		47:  uint32(0x68bf51f8),
		48:  uint32(0xa1f82bf0),
		49:  uint32(0xc49f9748),
		50:  uint32(0x2a30225a),
		51:  uint32(0x4f579ee2),
		52:  uint32(0xf66f497f),
		53:  uint32(0x9308f5c7),
		54:  uint32(0x7da740d5),
		55:  uint32(0x18c0fc6d),
		56:  uint32(0x4ed09f35),
		57:  uint32(0x2bb7238d),
		58:  uint32(0xc518969f),
		59:  uint32(0xa07f2a27),
		60:  uint32(0x1947fdba),
		61:  uint32(0x7c204102),
		62:  uint32(0x928ff410),
		63:  uint32(0xf7e848a8),
		64:  uint32(0x3d58149b),
		65:  uint32(0x583fa823),
		66:  uint32(0xb6901d31),
		67:  uint32(0xd3f7a189),
		68:  uint32(0x6acf7614),
		69:  uint32(0x0fa8caac),
		70:  uint32(0xe1077fbe),
		71:  uint32(0x8460c306),
		72:  uint32(0xd270a05e),
		73:  uint32(0xb7171ce6),
		74:  uint32(0x59b8a9f4),
		75:  uint32(0x3cdf154c),
		76:  uint32(0x85e7c2d1),
		77:  uint32(0xe0807e69),
		78:  uint32(0x0e2fcb7b),
		79:  uint32(0x6b4877c3),
		80:  uint32(0xa20f0dcb),
		81:  uint32(0xc768b173),
		82:  uint32(0x29c70461),
		83:  uint32(0x4ca0b8d9),
		84:  uint32(0xf5986f44),
		85:  uint32(0x90ffd3fc),
		86:  uint32(0x7e5066ee),
		87:  uint32(0x1b37da56),
		88:  uint32(0x4d27b90e),
		89:  uint32(0x284005b6),
		90:  uint32(0xc6efb0a4),
		91:  uint32(0xa3880c1c),
		92:  uint32(0x1ab0db81),
		93:  uint32(0x7fd76739),
		94:  uint32(0x9178d22b),
		95:  uint32(0xf41f6e93),
		96:  uint32(0x03f7263b),
		97:  uint32(0x66909a83),
		98:  uint32(0x883f2f91),
		99:  uint32(0xed589329),
		100: uint32(0x546044b4),
		101: uint32(0x3107f80c),
		102: uint32(0xdfa84d1e),
		103: uint32(0xbacff1a6),
		104: uint32(0xecdf92fe),
		105: uint32(0x89b82e46),
		106: uint32(0x67179b54),
		107: uint32(0x027027ec),
		108: uint32(0xbb48f071),
		109: uint32(0xde2f4cc9),
		110: uint32(0x3080f9db),
		111: uint32(0x55e74563),
		112: uint32(0x9ca03f6b),
		113: uint32(0xf9c783d3),
		114: uint32(0x176836c1),
		115: uint32(0x720f8a79),
		116: uint32(0xcb375de4),
		117: uint32(0xae50e15c),
		118: uint32(0x40ff544e),
		119: uint32(0x2598e8f6),
		120: uint32(0x73888bae),
		121: uint32(0x16ef3716),
		122: uint32(0xf8408204),
		123: uint32(0x9d273ebc),
		124: uint32(0x241fe921),
		125: uint32(0x41785599),
		126: uint32(0xafd7e08b),
		127: uint32(0xcab05c33),
		128: uint32(0x3bb659ed),
		129: uint32(0x5ed1e555),
		130: uint32(0xb07e5047),
		131: uint32(0xd519ecff),
		132: uint32(0x6c213b62),
		133: uint32(0x094687da),
		134: uint32(0xe7e932c8),
		135: uint32(0x828e8e70),
		136: uint32(0xd49eed28),
		137: uint32(0xb1f95190),
		138: uint32(0x5f56e482),
		139: uint32(0x3a31583a),
		140: uint32(0x83098fa7),
		141: uint32(0xe66e331f),
		142: uint32(0x08c1860d),
		143: uint32(0x6da63ab5),
		144: uint32(0xa4e140bd),
		145: uint32(0xc186fc05),
		146: uint32(0x2f294917),
		147: uint32(0x4a4ef5af),
		148: uint32(0xf3762232),
		149: uint32(0x96119e8a),
		150: uint32(0x78be2b98),
		151: uint32(0x1dd99720),
		152: uint32(0x4bc9f478),
		153: uint32(0x2eae48c0),
		154: uint32(0xc001fdd2),
		155: uint32(0xa566416a),
		156: uint32(0x1c5e96f7),
		157: uint32(0x79392a4f),
		158: uint32(0x97969f5d),
		159: uint32(0xf2f123e5),
		160: uint32(0x05196b4d),
		161: uint32(0x607ed7f5),
		162: uint32(0x8ed162e7),
		163: uint32(0xebb6de5f),
		164: uint32(0x528e09c2),
		165: uint32(0x37e9b57a),
		166: uint32(0xd9460068),
		167: uint32(0xbc21bcd0),
		168: uint32(0xea31df88),
		169: uint32(0x8f566330),
		170: uint32(0x61f9d622),
		171: uint32(0x049e6a9a),
		172: uint32(0xbda6bd07),
		173: uint32(0xd8c101bf),
		174: uint32(0x366eb4ad),
		175: uint32(0x53090815),
		176: uint32(0x9a4e721d),
		177: uint32(0xff29cea5),
		178: uint32(0x11867bb7),
		179: uint32(0x74e1c70f),
		180: uint32(0xcdd91092),
		181: uint32(0xa8beac2a),
		182: uint32(0x46111938),
		183: uint32(0x2376a580),
		184: uint32(0x7566c6d8),
		185: uint32(0x10017a60),
		186: uint32(0xfeaecf72),
		187: uint32(0x9bc973ca),
		188: uint32(0x22f1a457),
		189: uint32(0x479618ef),
		190: uint32(0xa939adfd),
		191: uint32(0xcc5e1145),
		192: uint32(0x06ee4d76),
		193: uint32(0x6389f1ce),
		194: uint32(0x8d2644dc),
		195: uint32(0xe841f864),
		196: uint32(0x51792ff9),
		197: uint32(0x341e9341),
		198: uint32(0xdab12653),
		199: uint32(0xbfd69aeb),
		200: uint32(0xe9c6f9b3),
		201: uint32(0x8ca1450b),
		202: uint32(0x620ef019),
		203: uint32(0x07694ca1),
		204: uint32(0xbe519b3c),
		205: uint32(0xdb362784),
		206: uint32(0x35999296),
		207: uint32(0x50fe2e2e),
		208: uint32(0x99b95426),
		209: uint32(0xfcdee89e),
		210: uint32(0x12715d8c),
		211: uint32(0x7716e134),
		212: uint32(0xce2e36a9),
		213: uint32(0xab498a11),
		214: uint32(0x45e63f03),
		215: uint32(0x208183bb),
		216: uint32(0x7691e0e3),
		217: uint32(0x13f65c5b),
		218: uint32(0xfd59e949),
		219: uint32(0x983e55f1),
		220: uint32(0x2106826c),
		221: uint32(0x44613ed4),
		222: uint32(0xaace8bc6),
		223: uint32(0xcfa9377e),
		224: uint32(0x38417fd6),
		225: uint32(0x5d26c36e),
		226: uint32(0xb389767c),
		227: uint32(0xd6eecac4),
		228: uint32(0x6fd61d59),
		229: uint32(0x0ab1a1e1),
		230: uint32(0xe41e14f3),
		231: uint32(0x8179a84b),
		232: uint32(0xd769cb13),
		233: uint32(0xb20e77ab),
		234: uint32(0x5ca1c2b9),
		235: uint32(0x39c67e01),
		236: uint32(0x80fea99c),
		237: uint32(0xe5991524),
		238: uint32(0x0b36a036),
		239: uint32(0x6e511c8e),
		240: uint32(0xa7166686),
		241: uint32(0xc271da3e),
		242: uint32(0x2cde6f2c),
		243: uint32(0x49b9d394),
		244: uint32(0xf0810409),
		245: uint32(0x95e6b8b1),
		246: uint32(0x7b490da3),
		247: uint32(0x1e2eb11b),
		248: uint32(0x483ed243),
		249: uint32(0x2d596efb),
		250: uint32(0xc3f6dbe9),
		251: uint32(0xa6916751),
		252: uint32(0x1fa9b0cc),
		253: uint32(0x7ace0c74),
		254: uint32(0x9461b966),
		255: uint32(0xf10605de),
	},
}

// C documentation
//
//	/* =========================================================================
//	 * This function can be used by asm versions of crc32()
//	 */
func get_crc_table(tls *libc.TLS) (r uintptr) {
	return uintptr(unsafe.Pointer(&crc_table))
}

/* ========================================================================= */

// C documentation
//
//	/* ========================================================================= */
func crc32_z(tls *libc.TLS, crc uint64, buf uintptr, len1 z_size_t) (r uint64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var v1 uintptr
	var v9 z_size_t
	var _ /* endian at bp+0 */ z_crc_t
	_, _ = v1, v9
	if buf == uintptr(Z_NULL) {
		return 0
	}
	if uint64(8) == uint64(8) {
		*(*z_crc_t)(__ccgo_ptr(bp)) = uint32(1)
		if *(*uint8)(__ccgo_ptr(bp)) != 0 {
			return crc32_little(tls, crc, buf, len1)
		} else {
			return crc32_big(tls, crc, buf, len1)
		}
	}
	crc = crc ^ uint64(0xffffffff)
	for len1 >= uint64(8) {
		v1 = buf
		buf = buf + 1
		crc = uint64(*(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + uintptr((libc.Int32FromUint64(crc)^libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(v1))))&int32(0xff))*4))) ^ crc>>int32(8)
		v1 = buf
		buf = buf + 1
		crc = uint64(*(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + uintptr((libc.Int32FromUint64(crc)^libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(v1))))&int32(0xff))*4))) ^ crc>>int32(8)
		v1 = buf
		buf = buf + 1
		crc = uint64(*(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + uintptr((libc.Int32FromUint64(crc)^libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(v1))))&int32(0xff))*4))) ^ crc>>int32(8)
		v1 = buf
		buf = buf + 1
		crc = uint64(*(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + uintptr((libc.Int32FromUint64(crc)^libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(v1))))&int32(0xff))*4))) ^ crc>>int32(8)
		v1 = buf
		buf = buf + 1
		crc = uint64(*(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + uintptr((libc.Int32FromUint64(crc)^libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(v1))))&int32(0xff))*4))) ^ crc>>int32(8)
		v1 = buf
		buf = buf + 1
		crc = uint64(*(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + uintptr((libc.Int32FromUint64(crc)^libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(v1))))&int32(0xff))*4))) ^ crc>>int32(8)
		v1 = buf
		buf = buf + 1
		crc = uint64(*(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + uintptr((libc.Int32FromUint64(crc)^libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(v1))))&int32(0xff))*4))) ^ crc>>int32(8)
		v1 = buf
		buf = buf + 1
		crc = uint64(*(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + uintptr((libc.Int32FromUint64(crc)^libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(v1))))&int32(0xff))*4))) ^ crc>>int32(8)
		len1 = len1 - uint64(8)
	}
	if len1 != 0 {
		for {
			v1 = buf
			buf = buf + 1
			crc = uint64(*(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + uintptr((libc.Int32FromUint64(crc)^libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(v1))))&int32(0xff))*4))) ^ crc>>int32(8)
			goto _10
		_10:
			;
			len1 = len1 - 1
			v9 = len1
			if !(v9 != 0) {
				break
			}
		}
	}
	return crc ^ uint64(0xffffffff)
}

// C documentation
//
//	/* ========================================================================= */
func crc32(tls *libc.TLS, crc uint64, buf uintptr, len1 uInt) (r uint64) {
	return crc32_z(tls, crc, buf, uint64(len1))
}

/*
   This BYFOUR code accesses the passed unsigned char * buffer with a 32-bit
   integer pointer type. This violates the strict aliasing rule, where a
   compiler can assume, for optimization purposes, that two pointers to
   fundamentally different types won't ever point to the same memory. This can
   manifest as a problem only if one of the pointers is written to. This code
   only reads from those pointers. So long as this code remains isolated in
   this compilation unit, there won't be a problem. For this reason, this code
   should not be copied and pasted into a compilation unit in which other code
   writes to the buffer that is passed to these routines.
*/

/* ========================================================================= */

// C documentation
//
//	/* ========================================================================= */
func crc32_little(tls *libc.TLS, crc uint64, buf uintptr, len1 z_size_t) (r uint64) {
	var buf4, v1 uintptr
	var c z_crc_t
	var v11 z_size_t
	_, _, _, _ = buf4, c, v1, v11
	c = uint32(crc)
	c = ^c
	for len1 != 0 && int64(buf)&int64(3) != 0 {
		v1 = buf
		buf = buf + 1
		c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + uintptr((c^uint32(*(*uint8)(__ccgo_ptr(v1))))&uint32(0xff))*4)) ^ c>>libc.Int32FromInt32(8)
		len1 = len1 - 1
	}
	buf4 = buf
	for len1 >= uint64(32) {
		v1 = buf4
		buf4 += 4
		c = c ^ *(*z_crc_t)(__ccgo_ptr(v1))
		c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 3*1024 + uintptr(c&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 2*1024 + uintptr(c>>libc.Int32FromInt32(8)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 1*1024 + uintptr(c>>libc.Int32FromInt32(16)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + uintptr(c>>int32(24))*4))
		v1 = buf4
		buf4 += 4
		c = c ^ *(*z_crc_t)(__ccgo_ptr(v1))
		c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 3*1024 + uintptr(c&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 2*1024 + uintptr(c>>libc.Int32FromInt32(8)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 1*1024 + uintptr(c>>libc.Int32FromInt32(16)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + uintptr(c>>int32(24))*4))
		v1 = buf4
		buf4 += 4
		c = c ^ *(*z_crc_t)(__ccgo_ptr(v1))
		c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 3*1024 + uintptr(c&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 2*1024 + uintptr(c>>libc.Int32FromInt32(8)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 1*1024 + uintptr(c>>libc.Int32FromInt32(16)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + uintptr(c>>int32(24))*4))
		v1 = buf4
		buf4 += 4
		c = c ^ *(*z_crc_t)(__ccgo_ptr(v1))
		c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 3*1024 + uintptr(c&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 2*1024 + uintptr(c>>libc.Int32FromInt32(8)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 1*1024 + uintptr(c>>libc.Int32FromInt32(16)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + uintptr(c>>int32(24))*4))
		v1 = buf4
		buf4 += 4
		c = c ^ *(*z_crc_t)(__ccgo_ptr(v1))
		c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 3*1024 + uintptr(c&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 2*1024 + uintptr(c>>libc.Int32FromInt32(8)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 1*1024 + uintptr(c>>libc.Int32FromInt32(16)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + uintptr(c>>int32(24))*4))
		v1 = buf4
		buf4 += 4
		c = c ^ *(*z_crc_t)(__ccgo_ptr(v1))
		c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 3*1024 + uintptr(c&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 2*1024 + uintptr(c>>libc.Int32FromInt32(8)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 1*1024 + uintptr(c>>libc.Int32FromInt32(16)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + uintptr(c>>int32(24))*4))
		v1 = buf4
		buf4 += 4
		c = c ^ *(*z_crc_t)(__ccgo_ptr(v1))
		c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 3*1024 + uintptr(c&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 2*1024 + uintptr(c>>libc.Int32FromInt32(8)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 1*1024 + uintptr(c>>libc.Int32FromInt32(16)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + uintptr(c>>int32(24))*4))
		v1 = buf4
		buf4 += 4
		c = c ^ *(*z_crc_t)(__ccgo_ptr(v1))
		c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 3*1024 + uintptr(c&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 2*1024 + uintptr(c>>libc.Int32FromInt32(8)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 1*1024 + uintptr(c>>libc.Int32FromInt32(16)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + uintptr(c>>int32(24))*4))
		len1 = len1 - uint64(32)
	}
	for len1 >= uint64(4) {
		v1 = buf4
		buf4 += 4
		c = c ^ *(*z_crc_t)(__ccgo_ptr(v1))
		c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 3*1024 + uintptr(c&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 2*1024 + uintptr(c>>libc.Int32FromInt32(8)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 1*1024 + uintptr(c>>libc.Int32FromInt32(16)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + uintptr(c>>int32(24))*4))
		len1 = len1 - uint64(4)
	}
	buf = buf4
	if len1 != 0 {
		for {
			v1 = buf
			buf = buf + 1
			c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + uintptr((c^uint32(*(*uint8)(__ccgo_ptr(v1))))&uint32(0xff))*4)) ^ c>>libc.Int32FromInt32(8)
			goto _12
		_12:
			;
			len1 = len1 - 1
			v11 = len1
			if !(v11 != 0) {
				break
			}
		}
	}
	c = ^c
	return uint64(c)
}

/* ========================================================================= */

// C documentation
//
//	/* ========================================================================= */
func crc32_big(tls *libc.TLS, crc uint64, buf uintptr, len1 z_size_t) (r uint64) {
	var buf4, v1 uintptr
	var c z_crc_t
	var v11 z_size_t
	_, _, _, _ = buf4, c, v1, v11
	c = uint32(crc)>>libc.Int32FromInt32(24)&libc.Uint32FromInt32(0xff) + uint32(crc)>>libc.Int32FromInt32(8)&libc.Uint32FromInt32(0xff00) + uint32(crc)&libc.Uint32FromInt32(0xff00)<<libc.Int32FromInt32(8) + uint32(crc)&libc.Uint32FromInt32(0xff)<<libc.Int32FromInt32(24)
	c = ^c
	for len1 != 0 && int64(buf)&int64(3) != 0 {
		v1 = buf
		buf = buf + 1
		c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 4*1024 + uintptr(c>>libc.Int32FromInt32(24)^uint32(*(*uint8)(__ccgo_ptr(v1))))*4)) ^ c<<libc.Int32FromInt32(8)
		len1 = len1 - 1
	}
	buf4 = buf
	for len1 >= uint64(32) {
		v1 = buf4
		buf4 += 4
		c = c ^ *(*z_crc_t)(__ccgo_ptr(v1))
		c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 4*1024 + uintptr(c&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 5*1024 + uintptr(c>>libc.Int32FromInt32(8)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 6*1024 + uintptr(c>>libc.Int32FromInt32(16)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 7*1024 + uintptr(c>>int32(24))*4))
		v1 = buf4
		buf4 += 4
		c = c ^ *(*z_crc_t)(__ccgo_ptr(v1))
		c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 4*1024 + uintptr(c&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 5*1024 + uintptr(c>>libc.Int32FromInt32(8)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 6*1024 + uintptr(c>>libc.Int32FromInt32(16)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 7*1024 + uintptr(c>>int32(24))*4))
		v1 = buf4
		buf4 += 4
		c = c ^ *(*z_crc_t)(__ccgo_ptr(v1))
		c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 4*1024 + uintptr(c&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 5*1024 + uintptr(c>>libc.Int32FromInt32(8)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 6*1024 + uintptr(c>>libc.Int32FromInt32(16)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 7*1024 + uintptr(c>>int32(24))*4))
		v1 = buf4
		buf4 += 4
		c = c ^ *(*z_crc_t)(__ccgo_ptr(v1))
		c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 4*1024 + uintptr(c&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 5*1024 + uintptr(c>>libc.Int32FromInt32(8)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 6*1024 + uintptr(c>>libc.Int32FromInt32(16)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 7*1024 + uintptr(c>>int32(24))*4))
		v1 = buf4
		buf4 += 4
		c = c ^ *(*z_crc_t)(__ccgo_ptr(v1))
		c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 4*1024 + uintptr(c&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 5*1024 + uintptr(c>>libc.Int32FromInt32(8)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 6*1024 + uintptr(c>>libc.Int32FromInt32(16)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 7*1024 + uintptr(c>>int32(24))*4))
		v1 = buf4
		buf4 += 4
		c = c ^ *(*z_crc_t)(__ccgo_ptr(v1))
		c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 4*1024 + uintptr(c&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 5*1024 + uintptr(c>>libc.Int32FromInt32(8)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 6*1024 + uintptr(c>>libc.Int32FromInt32(16)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 7*1024 + uintptr(c>>int32(24))*4))
		v1 = buf4
		buf4 += 4
		c = c ^ *(*z_crc_t)(__ccgo_ptr(v1))
		c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 4*1024 + uintptr(c&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 5*1024 + uintptr(c>>libc.Int32FromInt32(8)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 6*1024 + uintptr(c>>libc.Int32FromInt32(16)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 7*1024 + uintptr(c>>int32(24))*4))
		v1 = buf4
		buf4 += 4
		c = c ^ *(*z_crc_t)(__ccgo_ptr(v1))
		c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 4*1024 + uintptr(c&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 5*1024 + uintptr(c>>libc.Int32FromInt32(8)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 6*1024 + uintptr(c>>libc.Int32FromInt32(16)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 7*1024 + uintptr(c>>int32(24))*4))
		len1 = len1 - uint64(32)
	}
	for len1 >= uint64(4) {
		v1 = buf4
		buf4 += 4
		c = c ^ *(*z_crc_t)(__ccgo_ptr(v1))
		c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 4*1024 + uintptr(c&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 5*1024 + uintptr(c>>libc.Int32FromInt32(8)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 6*1024 + uintptr(c>>libc.Int32FromInt32(16)&uint32(0xff))*4)) ^ *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 7*1024 + uintptr(c>>int32(24))*4))
		len1 = len1 - uint64(4)
	}
	buf = buf4
	if len1 != 0 {
		for {
			v1 = buf
			buf = buf + 1
			c = *(*z_crc_t)(__ccgo_ptr(uintptr(unsafe.Pointer(&crc_table)) + 4*1024 + uintptr(c>>libc.Int32FromInt32(24)^uint32(*(*uint8)(__ccgo_ptr(v1))))*4)) ^ c<<libc.Int32FromInt32(8)
			goto _12
		_12:
			;
			len1 = len1 - 1
			v11 = len1
			if !(v11 != 0) {
				break
			}
		}
	}
	c = ^c
	return uint64(c>>libc.Int32FromInt32(24)&libc.Uint32FromInt32(0xff) + c>>libc.Int32FromInt32(8)&libc.Uint32FromInt32(0xff00) + c&libc.Uint32FromInt32(0xff00)<<libc.Int32FromInt32(8) + c&libc.Uint32FromInt32(0xff)<<libc.Int32FromInt32(24))
}

// C documentation
//
//	/* ========================================================================= */
func gf2_matrix_times(tls *libc.TLS, mat uintptr, vec uint64) (r uint64) {
	var sum uint64
	_ = sum
	sum = uint64(0)
	for vec != 0 {
		if vec&uint64(1) != 0 {
			sum = sum ^ *(*uint64)(__ccgo_ptr(mat))
		}
		vec = vec >> uint64(1)
		mat += 8
	}
	return sum
}

// C documentation
//
//	/* ========================================================================= */
func gf2_matrix_square(tls *libc.TLS, square uintptr, mat uintptr) {
	var n int32
	_ = n
	n = 0
	for {
		if !(n < int32(GF2_DIM)) {
			break
		}
		*(*uint64)(__ccgo_ptr(square + uintptr(n)*8)) = gf2_matrix_times(tls, mat, *(*uint64)(__ccgo_ptr(mat + uintptr(n)*8)))
		goto _1
	_1:
		;
		n = n + 1
	}
}

// C documentation
//
//	/* ========================================================================= */
func crc32_combine_(tls *libc.TLS, crc1 uLong, crc2 uLong, len2 int64) (r uLong) {
	bp := tls.Alloc(512)
	defer tls.Free(512)
	var n int32
	var row uint64
	var _ /* even at bp+0 */ [32]uint64
	var _ /* odd at bp+256 */ [32]uint64
	_, _ = n, row /* odd-power-of-two zeros operator */
	/* degenerate case (also disallow negative lengths) */
	if len2 <= 0 {
		return crc1
	}
	/* put operator for one zero bit in odd */
	(*(*[32]uint64)(__ccgo_ptr(bp + 256)))[0] = uint64(0xedb88320) /* CRC-32 polynomial */
	row = uint64(1)
	n = int32(1)
	for {
		if !(n < int32(GF2_DIM)) {
			break
		}
		(*(*[32]uint64)(__ccgo_ptr(bp + 256)))[n] = row
		row = row << uint64(1)
		goto _1
	_1:
		;
		n = n + 1
	}
	/* put operator for two zero bits in even */
	gf2_matrix_square(tls, bp, bp+256)
	/* put operator for four zero bits in odd */
	gf2_matrix_square(tls, bp+256, bp)
	/* apply len2 zeros to crc1 (first square will put the operator for one
	   zero byte, eight zero bits, in even) */
	for cond := true; cond; cond = len2 != 0 {
		/* apply zeros operator for this bit of len2 */
		gf2_matrix_square(tls, bp, bp+256)
		if len2&int64(1) != 0 {
			crc1 = gf2_matrix_times(tls, bp, crc1)
		}
		len2 = len2 >> int64(1)
		/* if no more bits set, then done */
		if len2 == 0 {
			break
		}
		/* another iteration of the loop with odd and even swapped */
		gf2_matrix_square(tls, bp+256, bp)
		if len2&int64(1) != 0 {
			crc1 = gf2_matrix_times(tls, bp+256, crc1)
		}
		len2 = len2 >> int64(1)
		/* if no more bits set, then done */
	}
	/* return combined crc */
	crc1 = crc1 ^ crc2
	return crc1
}

// C documentation
//
//	/* ========================================================================= */
func crc32_combine(tls *libc.TLS, crc1 uLong, crc2 uLong, len2 int64) (r uLong) {
	return crc32_combine_(tls, crc1, crc2, len2)
}

func crc32_combine64(tls *libc.TLS, crc1 uLong, crc2 uLong, len2 int64) (r uLong) {
	return crc32_combine_(tls, crc1, crc2, len2)
}

const BL_CODES = 19
const BUSY_STATE = 113
const Buf_size = 16
const COMMENT_STATE = 91
const D_CODES = 30
const EXTRA_STATE = 69
const FINISH_STATE = 666
const GZIP_STATE = 57
const HCRC_STATE = 103
const INIT_STATE = 42
const LENGTH_CODES = 29
const LITERALS = 256
const MAX_BITS = 15
const MAX_STORED = 65535
const NAME_STATE = 73
const NIL = 0
const PRESET_DICT1 = 32
const TOO_FAR = 4096
const WIN_INIT = "MAX_MATCH"
const max_insert_length = "max_lazy_match"

type internal_state = struct {
	Fstrm             z_streamp
	Fstatus           int32
	Fpending_buf      uintptr
	Fpending_buf_size ulg
	Fpending_out      uintptr
	Fpending          ulg
	Fwrap             int32
	Fgzhead           gz_headerp
	Fgzindex          ulg
	Fmethod           Byte
	Flast_flush       int32
	Fw_size           uInt
	Fw_bits           uInt
	Fw_mask           uInt
	Fwindow           uintptr
	Fwindow_size      ulg
	Fprev             uintptr
	Fhead             uintptr
	Fins_h            uInt
	Fhash_size        uInt
	Fhash_bits        uInt
	Fhash_mask        uInt
	Fhash_shift       uInt
	Fblock_start      int64
	Fmatch_length     uInt
	Fprev_match       IPos
	Fmatch_available  int32
	Fstrstart         uInt
	Fmatch_start      uInt
	Flookahead        uInt
	Fprev_length      uInt
	Fmax_chain_length uInt
	Fmax_lazy_match   uInt
	Flevel            int32
	Fstrategy         int32
	Fgood_match       uInt
	Fnice_match       int32
	Fdyn_ltree        [573]ct_data_s
	Fdyn_dtree        [61]ct_data_s
	Fbl_tree          [39]ct_data_s
	Fl_desc           tree_desc_s
	Fd_desc           tree_desc_s
	Fbl_desc          tree_desc_s
	Fbl_count         [16]ush
	Fheap             [573]int32
	Fheap_len         int32
	Fheap_max         int32
	Fdepth            [573]uch
	Fl_buf            uintptr
	Flit_bufsize      uInt
	Flast_lit         uInt
	Fd_buf            uintptr
	Fopt_len          ulg
	Fstatic_len       ulg
	Fmatches          uInt
	Finsert           uInt
	Fbi_buf           ush
	Fbi_valid         int32
	Fhigh_water       ulg
}

type ct_data = struct {
	Ffc struct {
		Fcode [0]ush
		Ffreq ush
	}
	Fdl struct {
		Flen1 [0]ush
		Fdad  ush
	}
}

type ct_data_s = ct_data

type tree_desc = struct {
	Fdyn_tree  uintptr
	Fmax_code  int32
	Fstat_desc uintptr
}

type tree_desc_s = tree_desc

type Pos = uint16

type Posf = uint16

type IPos = uint32

type deflate_state = struct {
	Fstrm             z_streamp
	Fstatus           int32
	Fpending_buf      uintptr
	Fpending_buf_size ulg
	Fpending_out      uintptr
	Fpending          ulg
	Fwrap             int32
	Fgzhead           gz_headerp
	Fgzindex          ulg
	Fmethod           Byte
	Flast_flush       int32
	Fw_size           uInt
	Fw_bits           uInt
	Fw_mask           uInt
	Fwindow           uintptr
	Fwindow_size      ulg
	Fprev             uintptr
	Fhead             uintptr
	Fins_h            uInt
	Fhash_size        uInt
	Fhash_bits        uInt
	Fhash_mask        uInt
	Fhash_shift       uInt
	Fblock_start      int64
	Fmatch_length     uInt
	Fprev_match       IPos
	Fmatch_available  int32
	Fstrstart         uInt
	Fmatch_start      uInt
	Flookahead        uInt
	Fprev_length      uInt
	Fmax_chain_length uInt
	Fmax_lazy_match   uInt
	Flevel            int32
	Fstrategy         int32
	Fgood_match       uInt
	Fnice_match       int32
	Fdyn_ltree        [573]ct_data_s
	Fdyn_dtree        [61]ct_data_s
	Fbl_tree          [39]ct_data_s
	Fl_desc           tree_desc_s
	Fd_desc           tree_desc_s
	Fbl_desc          tree_desc_s
	Fbl_count         [16]ush
	Fheap             [573]int32
	Fheap_len         int32
	Fheap_max         int32
	Fdepth            [573]uch
	Fl_buf            uintptr
	Flit_bufsize      uInt
	Flast_lit         uInt
	Fd_buf            uintptr
	Fopt_len          ulg
	Fstatic_len       ulg
	Fmatches          uInt
	Finsert           uInt
	Fbi_buf           ush
	Fbi_valid         int32
	Fhigh_water       ulg
}

/*
  If you use the zlib library in a product, an acknowledgment is welcome
  in the documentation of your product. If for some reason you cannot
  include such an acknowledgment, I would appreciate that you keep this
  copyright string in the executable of your product.
*/

// C documentation
//
//	/* ===========================================================================
//	 *  Function prototypes.
//	 */
type block_state = int32

const need_more = 0
const /* block not completed, need more input or more output */
block_done = 1
const /* block flush performed */
finish_started = 2
const /* finish started, need only more output at next deflate */
finish_done = 3

type compress_func = uintptr

/* ===========================================================================
 * Local data
 */

/* Tail of hash chains */

/* Matches of length 3 are discarded if their distance exceeds TOO_FAR */

// C documentation
//
//	/* Values for max_lazy_match, good_match and max_chain_length, depending on
//	 * the desired pack level (0..9). The values given below have been tuned to
//	 * exclude worst case performance for pathological files. Better values may be
//	 * found for specific files.
//	 */
type config = struct {
	Fgood_length ush
	Fmax_lazy    ush
	Fnice_length ush
	Fmax_chain   ush
	Ffunc1       compress_func
}

/* ===========================================================================
 * Local data
 */

/* Tail of hash chains */

/* Matches of length 3 are discarded if their distance exceeds TOO_FAR */

// C documentation
//
//	/* Values for max_lazy_match, good_match and max_chain_length, depending on
//	 * the desired pack level (0..9). The values given below have been tuned to
//	 * exclude worst case performance for pathological files. Better values may be
//	 * found for specific files.
//	 */
type config_s = config

var configuration_table = [10]config{
	0: {},
	1: {
		Fgood_length: uint16(4),
		Fmax_lazy:    uint16(4),
		Fnice_length: uint16(8),
		Fmax_chain:   uint16(4),
	},
	2: {
		Fgood_length: uint16(4),
		Fmax_lazy:    uint16(5),
		Fnice_length: uint16(16),
		Fmax_chain:   uint16(8),
	},
	3: {
		Fgood_length: uint16(4),
		Fmax_lazy:    uint16(6),
		Fnice_length: uint16(32),
		Fmax_chain:   uint16(32),
	},
	4: {
		Fgood_length: uint16(4),
		Fmax_lazy:    uint16(4),
		Fnice_length: uint16(16),
		Fmax_chain:   uint16(16),
	},
	5: {
		Fgood_length: uint16(8),
		Fmax_lazy:    uint16(16),
		Fnice_length: uint16(32),
		Fmax_chain:   uint16(32),
	},
	6: {
		Fgood_length: uint16(8),
		Fmax_lazy:    uint16(16),
		Fnice_length: uint16(128),
		Fmax_chain:   uint16(128),
	},
	7: {
		Fgood_length: uint16(8),
		Fmax_lazy:    uint16(32),
		Fnice_length: uint16(128),
		Fmax_chain:   uint16(256),
	},
	8: {
		Fgood_length: uint16(32),
		Fmax_lazy:    uint16(128),
		Fnice_length: uint16(258),
		Fmax_chain:   uint16(1024),
	},
	9: {
		Fgood_length: uint16(32),
		Fmax_lazy:    uint16(258),
		Fnice_length: uint16(258),
		Fmax_chain:   uint16(4096),
	},
}

func init() {
	p := unsafe.Pointer(&configuration_table)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(deflate_stored)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(deflate_fast)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(deflate_fast)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(deflate_fast)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(deflate_slow)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(deflate_slow)
	*(*uintptr)(unsafe.Add(p, 104)) = __ccgo_fp(deflate_slow)
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(deflate_slow)
	*(*uintptr)(unsafe.Add(p, 136)) = __ccgo_fp(deflate_slow)
	*(*uintptr)(unsafe.Add(p, 152)) = __ccgo_fp(deflate_slow)
}

/* max compression */

/* Note: the deflate() code requires max_lazy >= MIN_MATCH and max_chain >= 4
 * For deflate_fast() (levels <= 3) good is ignored and lazy has a different
 * meaning.
 */

/* rank Z_BLOCK between Z_NO_FLUSH and Z_PARTIAL_FLUSH */

/* ===========================================================================
 * Update a hash value with the given input byte
 * IN  assertion: all calls to UPDATE_HASH are made with consecutive input
 *    characters, so that a running hash key can be computed from the previous
 *    key instead of complete recalculation each time.
 */

/* ===========================================================================
 * Insert string str in the dictionary and set match_head to the previous head
 * of the hash chain (the most recent string with same hash key). Return
 * the previous length of the hash chain.
 * If this file is compiled with -DFASTEST, the compression level is forced
 * to 1, and no hash chains are maintained.
 * IN  assertion: all calls to INSERT_STRING are made with consecutive input
 *    characters and the first MIN_MATCH bytes of str are valid (except for
 *    the last MIN_MATCH-1 bytes of the input file).
 */

/* ===========================================================================
 * Initialize the hash table (avoiding 64K overflow for 16 bit systems).
 * prev[] will be initialized on the fly.
 */

// C documentation
//
//	/* ===========================================================================
//	 * Slide the hash table when sliding the window down (could be avoided with 32
//	 * bit values at the expense of memory usage). We slide even when level == 0 to
//	 * keep the hash table consistent if we switch back to level > 0 later.
//	 */
func slide_hash(tls *libc.TLS, s uintptr) {
	var m, n, v1 uint32
	var p, v3 uintptr
	var wsize uInt
	_, _, _, _, _, _ = m, n, p, wsize, v1, v3
	wsize = (*deflate_state)(unsafe.Pointer(s)).Fw_size
	n = (*deflate_state)(unsafe.Pointer(s)).Fhash_size
	p = (*deflate_state)(unsafe.Pointer(s)).Fhead + uintptr(n)*2
	for {
		p -= 2
		v3 = p
		m = uint32(*(*Posf)(__ccgo_ptr(v3)))
		if m >= wsize {
			v1 = m - wsize
		} else {
			v1 = uint32(NIL)
		}
		*(*Posf)(__ccgo_ptr(p)) = uint16(v1)
		goto _2
	_2:
		;
		n = n - 1
		v1 = n
		if !(v1 != 0) {
			break
		}
	}
	n = wsize
	p = (*deflate_state)(unsafe.Pointer(s)).Fprev + uintptr(n)*2
	for {
		p -= 2
		v3 = p
		m = uint32(*(*Posf)(__ccgo_ptr(v3)))
		if m >= wsize {
			v1 = m - wsize
		} else {
			v1 = uint32(NIL)
		}
		*(*Posf)(__ccgo_ptr(p)) = uint16(v1)
		/* If n is not on any hash chain, prev[n] is garbage but
		 * its value will never be used.
		 */
		goto _6
	_6:
		;
		n = n - 1
		v1 = n
		if !(v1 != 0) {
			break
		}
	}
}

// C documentation
//
//	/* ========================================================================= */
func deflateInit_(tls *libc.TLS, strm z_streamp, level int32, version uintptr, stream_size int32) (r int32) {
	return deflateInit2_(tls, strm, level, int32(Z_DEFLATED), int32(MAX_WBITS), int32(DEF_MEM_LEVEL), Z_DEFAULT_STRATEGY, version, stream_size)
	/* To do: ignore strm->next_in if we use it as window */
}

// C documentation
//
//	/* ========================================================================= */
func deflateInit2_(tls *libc.TLS, strm z_streamp, level int32, method int32, windowBits int32, memLevel int32, strategy int32, version uintptr, stream_size int32) (r int32) {
	var overlay, s uintptr
	var wrap int32
	_, _, _ = overlay, s, wrap
	wrap = int32(1)
	/* We overlay pending_buf and d_buf+l_buf. This works since the average
	 * output size for (length,distance) codes is <= 24 bits.
	 */
	if version == uintptr(Z_NULL) || int32(*(*int8)(__ccgo_ptr(version))) != int32(my_version[0]) || libc.Uint64FromInt32(stream_size) != uint64(112) {
		return -int32(6)
	}
	if strm == uintptr(Z_NULL) {
		return -int32(2)
	}
	(*z_stream)(unsafe.Pointer(strm)).Fmsg = uintptr(Z_NULL)
	if (*z_stream)(unsafe.Pointer(strm)).Fzalloc == libc.UintptrFromInt32(0) {
		(*z_stream)(unsafe.Pointer(strm)).Fzalloc = __ccgo_fp(zcalloc)
		(*z_stream)(unsafe.Pointer(strm)).Fopaque = libc.UintptrFromInt32(0)
	}
	if (*z_stream)(unsafe.Pointer(strm)).Fzfree == libc.UintptrFromInt32(0) {
		(*z_stream)(unsafe.Pointer(strm)).Fzfree = __ccgo_fp(zcfree)
	}
	if level == -int32(1) {
		level = int32(6)
	}
	if windowBits < 0 { /* suppress zlib wrapper */
		wrap = 0
		windowBits = -windowBits
	} else {
		if windowBits > int32(15) {
			wrap = int32(2) /* write gzip wrapper instead */
			windowBits = windowBits - int32(16)
		}
	}
	if memLevel < int32(1) || memLevel > int32(MAX_MEM_LEVEL) || method != int32(Z_DEFLATED) || windowBits < int32(8) || windowBits > int32(15) || level < 0 || level > int32(9) || strategy < 0 || strategy > int32(Z_FIXED) || windowBits == int32(8) && wrap != int32(1) {
		return -int32(2)
	}
	if windowBits == int32(8) {
		windowBits = int32(9)
	} /* until 256-byte window bug fixed */
	s = (*(*func(*libc.TLS, voidpf, uInt, uInt) voidpf)(unsafe.Pointer(&struct{ uintptr }{(*z_stream)(unsafe.Pointer(strm)).Fzalloc})))(tls, (*z_stream)(unsafe.Pointer(strm)).Fopaque, libc.Uint32FromInt32(libc.Int32FromInt32(1)), uint32(libc.Uint64FromInt64(5952)))
	if s == uintptr(Z_NULL) {
		return -int32(4)
	}
	(*z_stream)(unsafe.Pointer(strm)).Fstate = s
	(*deflate_state)(unsafe.Pointer(s)).Fstrm = strm
	(*deflate_state)(unsafe.Pointer(s)).Fstatus = int32(INIT_STATE) /* to pass state test in deflateReset() */
	(*deflate_state)(unsafe.Pointer(s)).Fwrap = wrap
	(*deflate_state)(unsafe.Pointer(s)).Fgzhead = uintptr(Z_NULL)
	(*deflate_state)(unsafe.Pointer(s)).Fw_bits = libc.Uint32FromInt32(windowBits)
	(*deflate_state)(unsafe.Pointer(s)).Fw_size = libc.Uint32FromInt32(int32(1) << (*deflate_state)(unsafe.Pointer(s)).Fw_bits)
	(*deflate_state)(unsafe.Pointer(s)).Fw_mask = (*deflate_state)(unsafe.Pointer(s)).Fw_size - uint32(1)
	(*deflate_state)(unsafe.Pointer(s)).Fhash_bits = libc.Uint32FromInt32(memLevel) + uint32(7)
	(*deflate_state)(unsafe.Pointer(s)).Fhash_size = libc.Uint32FromInt32(int32(1) << (*deflate_state)(unsafe.Pointer(s)).Fhash_bits)
	(*deflate_state)(unsafe.Pointer(s)).Fhash_mask = (*deflate_state)(unsafe.Pointer(s)).Fhash_size - uint32(1)
	(*deflate_state)(unsafe.Pointer(s)).Fhash_shift = ((*deflate_state)(unsafe.Pointer(s)).Fhash_bits + libc.Uint32FromInt32(MIN_MATCH) - libc.Uint32FromInt32(1)) / libc.Uint32FromInt32(MIN_MATCH)
	(*deflate_state)(unsafe.Pointer(s)).Fwindow = (*(*func(*libc.TLS, voidpf, uInt, uInt) voidpf)(unsafe.Pointer(&struct{ uintptr }{(*z_stream)(unsafe.Pointer(strm)).Fzalloc})))(tls, (*z_stream)(unsafe.Pointer(strm)).Fopaque, (*deflate_state)(unsafe.Pointer(s)).Fw_size, uint32(libc.Uint64FromInt32(2)*libc.Uint64FromInt64(1)))
	(*deflate_state)(unsafe.Pointer(s)).Fprev = (*(*func(*libc.TLS, voidpf, uInt, uInt) voidpf)(unsafe.Pointer(&struct{ uintptr }{(*z_stream)(unsafe.Pointer(strm)).Fzalloc})))(tls, (*z_stream)(unsafe.Pointer(strm)).Fopaque, (*deflate_state)(unsafe.Pointer(s)).Fw_size, uint32(libc.Uint64FromInt64(2)))
	(*deflate_state)(unsafe.Pointer(s)).Fhead = (*(*func(*libc.TLS, voidpf, uInt, uInt) voidpf)(unsafe.Pointer(&struct{ uintptr }{(*z_stream)(unsafe.Pointer(strm)).Fzalloc})))(tls, (*z_stream)(unsafe.Pointer(strm)).Fopaque, (*deflate_state)(unsafe.Pointer(s)).Fhash_size, uint32(libc.Uint64FromInt64(2)))
	(*deflate_state)(unsafe.Pointer(s)).Fhigh_water = uint64(0)                                                /* nothing written to s->window yet */
	(*deflate_state)(unsafe.Pointer(s)).Flit_bufsize = libc.Uint32FromInt32(int32(1) << (memLevel + int32(6))) /* 16K elements by default */
	overlay = (*(*func(*libc.TLS, voidpf, uInt, uInt) voidpf)(unsafe.Pointer(&struct{ uintptr }{(*z_stream)(unsafe.Pointer(strm)).Fzalloc})))(tls, (*z_stream)(unsafe.Pointer(strm)).Fopaque, (*deflate_state)(unsafe.Pointer(s)).Flit_bufsize, uint32(libc.Uint64FromInt64(2)+libc.Uint64FromInt32(2)))
	(*deflate_state)(unsafe.Pointer(s)).Fpending_buf = overlay
	(*deflate_state)(unsafe.Pointer(s)).Fpending_buf_size = uint64((*deflate_state)(unsafe.Pointer(s)).Flit_bufsize) * (libc.Uint64FromInt64(2) + libc.Uint64FromInt64(2))
	if (*deflate_state)(unsafe.Pointer(s)).Fwindow == uintptr(Z_NULL) || (*deflate_state)(unsafe.Pointer(s)).Fprev == uintptr(Z_NULL) || (*deflate_state)(unsafe.Pointer(s)).Fhead == uintptr(Z_NULL) || (*deflate_state)(unsafe.Pointer(s)).Fpending_buf == uintptr(Z_NULL) {
		(*deflate_state)(unsafe.Pointer(s)).Fstatus = int32(FINISH_STATE)
		(*z_stream)(unsafe.Pointer(strm)).Fmsg = z_errmsg[libc.Int32FromInt32(Z_NEED_DICT) - -libc.Int32FromInt32(4)]
		deflateEnd(tls, strm)
		return -int32(4)
	}
	(*deflate_state)(unsafe.Pointer(s)).Fd_buf = overlay + uintptr(uint64((*deflate_state)(unsafe.Pointer(s)).Flit_bufsize)/uint64(2))*2
	(*deflate_state)(unsafe.Pointer(s)).Fl_buf = (*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr((libc.Uint64FromInt32(1)+libc.Uint64FromInt64(2))*uint64((*deflate_state)(unsafe.Pointer(s)).Flit_bufsize))
	(*deflate_state)(unsafe.Pointer(s)).Flevel = level
	(*deflate_state)(unsafe.Pointer(s)).Fstrategy = strategy
	(*deflate_state)(unsafe.Pointer(s)).Fmethod = libc.Uint8FromInt32(method)
	return deflateReset(tls, strm)
}

var my_version = [7]int8{'1', '.', '2', '.', '1', '1'}

// C documentation
//
//	/* =========================================================================
//	 * Check for a valid deflate stream state. Return 0 if ok, 1 if not.
//	 */
func deflateStateCheck(tls *libc.TLS, strm z_streamp) (r int32) {
	var s uintptr
	_ = s
	if strm == uintptr(Z_NULL) || (*z_stream)(unsafe.Pointer(strm)).Fzalloc == libc.UintptrFromInt32(0) || (*z_stream)(unsafe.Pointer(strm)).Fzfree == libc.UintptrFromInt32(0) {
		return int32(1)
	}
	s = (*z_stream)(unsafe.Pointer(strm)).Fstate
	if s == uintptr(Z_NULL) || (*deflate_state)(unsafe.Pointer(s)).Fstrm != strm || (*deflate_state)(unsafe.Pointer(s)).Fstatus != int32(INIT_STATE) && (*deflate_state)(unsafe.Pointer(s)).Fstatus != int32(GZIP_STATE) && (*deflate_state)(unsafe.Pointer(s)).Fstatus != int32(EXTRA_STATE) && (*deflate_state)(unsafe.Pointer(s)).Fstatus != int32(NAME_STATE) && (*deflate_state)(unsafe.Pointer(s)).Fstatus != int32(COMMENT_STATE) && (*deflate_state)(unsafe.Pointer(s)).Fstatus != int32(HCRC_STATE) && (*deflate_state)(unsafe.Pointer(s)).Fstatus != int32(BUSY_STATE) && (*deflate_state)(unsafe.Pointer(s)).Fstatus != int32(FINISH_STATE) {
		return int32(1)
	}
	return 0
}

// C documentation
//
//	/* ========================================================================= */
func deflateSetDictionary(tls *libc.TLS, strm z_streamp, dictionary uintptr, dictLength uInt) (r int32) {
	var avail uint32
	var n, str, v1 uInt
	var next, s uintptr
	var wrap int32
	_, _, _, _, _, _, _ = avail, n, next, s, str, wrap, v1
	if deflateStateCheck(tls, strm) != 0 || dictionary == uintptr(Z_NULL) {
		return -int32(2)
	}
	s = (*z_stream)(unsafe.Pointer(strm)).Fstate
	wrap = (*deflate_state)(unsafe.Pointer(s)).Fwrap
	if wrap == int32(2) || wrap == int32(1) && (*deflate_state)(unsafe.Pointer(s)).Fstatus != int32(INIT_STATE) || (*deflate_state)(unsafe.Pointer(s)).Flookahead != 0 {
		return -int32(2)
	}
	/* when using zlib wrappers, compute Adler-32 for provided dictionary */
	if wrap == int32(1) {
		(*z_stream)(unsafe.Pointer(strm)).Fadler = adler32(tls, (*z_stream)(unsafe.Pointer(strm)).Fadler, dictionary, dictLength)
	}
	(*deflate_state)(unsafe.Pointer(s)).Fwrap = 0 /* avoid computing Adler-32 in read_buf */
	/* if dictionary would fill window, just replace the history */
	if dictLength >= (*deflate_state)(unsafe.Pointer(s)).Fw_size {
		if wrap == 0 { /* already empty otherwise */
			*(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fhead + uintptr((*deflate_state)(unsafe.Pointer(s)).Fhash_size-uint32(1))*2)) = uint16(NIL)
			libc.Xmemset(tls, (*deflate_state)(unsafe.Pointer(s)).Fhead, 0, uint64((*deflate_state)(unsafe.Pointer(s)).Fhash_size-libc.Uint32FromInt32(1))*uint64(2))
			(*deflate_state)(unsafe.Pointer(s)).Fstrstart = uint32(0)
			(*deflate_state)(unsafe.Pointer(s)).Fblock_start = 0
			(*deflate_state)(unsafe.Pointer(s)).Finsert = uint32(0)
		}
		dictionary = dictionary + uintptr(dictLength-(*deflate_state)(unsafe.Pointer(s)).Fw_size) /* use the tail */
		dictLength = (*deflate_state)(unsafe.Pointer(s)).Fw_size
	}
	/* insert dictionary into window and hash */
	avail = (*z_stream)(unsafe.Pointer(strm)).Favail_in
	next = (*z_stream)(unsafe.Pointer(strm)).Fnext_in
	(*z_stream)(unsafe.Pointer(strm)).Favail_in = dictLength
	(*z_stream)(unsafe.Pointer(strm)).Fnext_in = dictionary
	fill_window(tls, s)
	for (*deflate_state)(unsafe.Pointer(s)).Flookahead >= uint32(MIN_MATCH) {
		str = (*deflate_state)(unsafe.Pointer(s)).Fstrstart
		n = (*deflate_state)(unsafe.Pointer(s)).Flookahead - libc.Uint32FromInt32(libc.Int32FromInt32(MIN_MATCH)-libc.Int32FromInt32(1))
		for {
			(*deflate_state)(unsafe.Pointer(s)).Fins_h = ((*deflate_state)(unsafe.Pointer(s)).Fins_h<<(*deflate_state)(unsafe.Pointer(s)).Fhash_shift ^ uint32(*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr(str+uint32(MIN_MATCH)-uint32(1)))))) & (*deflate_state)(unsafe.Pointer(s)).Fhash_mask
			*(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fprev + uintptr(str&(*deflate_state)(unsafe.Pointer(s)).Fw_mask)*2)) = *(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fhead + uintptr((*deflate_state)(unsafe.Pointer(s)).Fins_h)*2))
			*(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fhead + uintptr((*deflate_state)(unsafe.Pointer(s)).Fins_h)*2)) = uint16(str)
			str = str + 1
			goto _2
		_2:
			;
			n = n - 1
			v1 = n
			if !(v1 != 0) {
				break
			}
		}
		(*deflate_state)(unsafe.Pointer(s)).Fstrstart = str
		(*deflate_state)(unsafe.Pointer(s)).Flookahead = libc.Uint32FromInt32(libc.Int32FromInt32(MIN_MATCH) - libc.Int32FromInt32(1))
		fill_window(tls, s)
	}
	*(*uInt)(__ccgo_ptr(s + 172)) += (*deflate_state)(unsafe.Pointer(s)).Flookahead
	(*deflate_state)(unsafe.Pointer(s)).Fblock_start = libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
	(*deflate_state)(unsafe.Pointer(s)).Finsert = (*deflate_state)(unsafe.Pointer(s)).Flookahead
	(*deflate_state)(unsafe.Pointer(s)).Flookahead = uint32(0)
	v1 = libc.Uint32FromInt32(libc.Int32FromInt32(MIN_MATCH) - libc.Int32FromInt32(1))
	(*deflate_state)(unsafe.Pointer(s)).Fprev_length = v1
	(*deflate_state)(unsafe.Pointer(s)).Fmatch_length = v1
	(*deflate_state)(unsafe.Pointer(s)).Fmatch_available = 0
	(*z_stream)(unsafe.Pointer(strm)).Fnext_in = next
	(*z_stream)(unsafe.Pointer(strm)).Favail_in = avail
	(*deflate_state)(unsafe.Pointer(s)).Fwrap = wrap
	return Z_OK
}

// C documentation
//
//	/* ========================================================================= */
func deflateGetDictionary(tls *libc.TLS, strm z_streamp, dictionary uintptr, dictLength uintptr) (r int32) {
	var len1 uInt
	var s uintptr
	_, _ = len1, s
	if deflateStateCheck(tls, strm) != 0 {
		return -int32(2)
	}
	s = (*z_stream)(unsafe.Pointer(strm)).Fstate
	len1 = (*deflate_state)(unsafe.Pointer(s)).Fstrstart + (*deflate_state)(unsafe.Pointer(s)).Flookahead
	if len1 > (*deflate_state)(unsafe.Pointer(s)).Fw_size {
		len1 = (*deflate_state)(unsafe.Pointer(s)).Fw_size
	}
	if dictionary != uintptr(Z_NULL) && len1 != 0 {
		libc.Xmemcpy(tls, dictionary, (*deflate_state)(unsafe.Pointer(s)).Fwindow+uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart)+uintptr((*deflate_state)(unsafe.Pointer(s)).Flookahead)-uintptr(len1), uint64(len1))
	}
	if dictLength != uintptr(Z_NULL) {
		*(*uInt)(__ccgo_ptr(dictLength)) = len1
	}
	return Z_OK
}

// C documentation
//
//	/* ========================================================================= */
func deflateResetKeep(tls *libc.TLS, strm z_streamp) (r int32) {
	var s uintptr
	var v1 uLong
	var v2, v3 int32
	var v4 uint64
	_, _, _, _, _ = s, v1, v2, v3, v4
	if deflateStateCheck(tls, strm) != 0 {
		return -int32(2)
	}
	v1 = libc.Uint64FromInt32(0)
	(*z_stream)(unsafe.Pointer(strm)).Ftotal_out = v1
	(*z_stream)(unsafe.Pointer(strm)).Ftotal_in = v1
	(*z_stream)(unsafe.Pointer(strm)).Fmsg = uintptr(Z_NULL) /* use zfree if we ever allocate msg dynamically */
	(*z_stream)(unsafe.Pointer(strm)).Fdata_type = int32(Z_UNKNOWN)
	s = (*z_stream)(unsafe.Pointer(strm)).Fstate
	(*deflate_state)(unsafe.Pointer(s)).Fpending = uint64(0)
	(*deflate_state)(unsafe.Pointer(s)).Fpending_out = (*deflate_state)(unsafe.Pointer(s)).Fpending_buf
	if (*deflate_state)(unsafe.Pointer(s)).Fwrap < 0 {
		(*deflate_state)(unsafe.Pointer(s)).Fwrap = -(*deflate_state)(unsafe.Pointer(s)).Fwrap /* was made negative by deflate(..., Z_FINISH); */
	}
	if (*deflate_state)(unsafe.Pointer(s)).Fwrap == int32(2) {
		v2 = int32(GZIP_STATE)
	} else {
		if (*deflate_state)(unsafe.Pointer(s)).Fwrap != 0 {
			v3 = int32(INIT_STATE)
		} else {
			v3 = int32(BUSY_STATE)
		}
		v2 = v3
	}
	(*deflate_state)(unsafe.Pointer(s)).Fstatus = v2
	if (*deflate_state)(unsafe.Pointer(s)).Fwrap == int32(2) {
		v4 = crc32(tls, uint64(0), uintptr(Z_NULL), uint32(0))
	} else {
		v4 = adler32(tls, uint64(0), uintptr(Z_NULL), uint32(0))
	}
	(*z_stream)(unsafe.Pointer(strm)).Fadler = v4
	(*deflate_state)(unsafe.Pointer(s)).Flast_flush = Z_NO_FLUSH
	_tr_init(tls, s)
	return Z_OK
}

// C documentation
//
//	/* ========================================================================= */
func deflateReset(tls *libc.TLS, strm z_streamp) (r int32) {
	var ret int32
	_ = ret
	ret = deflateResetKeep(tls, strm)
	if ret == Z_OK {
		lm_init(tls, (*z_stream)(unsafe.Pointer(strm)).Fstate)
	}
	return ret
}

// C documentation
//
//	/* ========================================================================= */
func deflateSetHeader(tls *libc.TLS, strm z_streamp, head gz_headerp) (r int32) {
	if deflateStateCheck(tls, strm) != 0 || (*internal_state)(unsafe.Pointer((*z_stream)(unsafe.Pointer(strm)).Fstate)).Fwrap != int32(2) {
		return -int32(2)
	}
	(*internal_state)(unsafe.Pointer((*z_stream)(unsafe.Pointer(strm)).Fstate)).Fgzhead = head
	return Z_OK
}

// C documentation
//
//	/* ========================================================================= */
func deflatePending(tls *libc.TLS, strm z_streamp, pending uintptr, bits uintptr) (r int32) {
	if deflateStateCheck(tls, strm) != 0 {
		return -int32(2)
	}
	if pending != uintptr(Z_NULL) {
		*(*uint32)(__ccgo_ptr(pending)) = uint32((*internal_state)(unsafe.Pointer((*z_stream)(unsafe.Pointer(strm)).Fstate)).Fpending)
	}
	if bits != uintptr(Z_NULL) {
		*(*int32)(__ccgo_ptr(bits)) = (*internal_state)(unsafe.Pointer((*z_stream)(unsafe.Pointer(strm)).Fstate)).Fbi_valid
	}
	return Z_OK
}

// C documentation
//
//	/* ========================================================================= */
func deflatePrime(tls *libc.TLS, strm z_streamp, bits int32, value int32) (r int32) {
	var put int32
	var s, v1 uintptr
	_, _, _ = put, s, v1
	if deflateStateCheck(tls, strm) != 0 {
		return -int32(2)
	}
	s = (*z_stream)(unsafe.Pointer(strm)).Fstate
	if (*deflate_state)(unsafe.Pointer(s)).Fd_buf < (*deflate_state)(unsafe.Pointer(s)).Fpending_out+uintptr((libc.Int32FromInt32(Buf_size)+libc.Int32FromInt32(7))>>libc.Int32FromInt32(3)) {
		return -int32(5)
	}
	for cond := true; cond; cond = bits != 0 {
		put = int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid
		if put > bits {
			put = bits
		}
		v1 = s + 5936
		*(*ush)(unsafe.Pointer(v1)) = ush(int32(*(*ush)(unsafe.Pointer(v1))) | libc.Int32FromUint16(libc.Uint16FromInt32(value&(libc.Int32FromInt32(1)<<put-libc.Int32FromInt32(1))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)))
		*(*int32)(__ccgo_ptr(s + 5940)) += put
		_tr_flush_bits(tls, s)
		value = value >> put
		bits = bits - put
	}
	return Z_OK
}

// C documentation
//
//	/* ========================================================================= */
func deflateParams(tls *libc.TLS, strm z_streamp, level int32, strategy int32) (r int32) {
	var err int32
	var func1 compress_func
	var s uintptr
	_, _, _ = err, func1, s
	if deflateStateCheck(tls, strm) != 0 {
		return -int32(2)
	}
	s = (*z_stream)(unsafe.Pointer(strm)).Fstate
	if level == -int32(1) {
		level = int32(6)
	}
	if level < 0 || level > int32(9) || strategy < 0 || strategy > int32(Z_FIXED) {
		return -int32(2)
	}
	func1 = configuration_table[(*deflate_state)(unsafe.Pointer(s)).Flevel].Ffunc1
	if (strategy != (*deflate_state)(unsafe.Pointer(s)).Fstrategy || func1 != configuration_table[level].Ffunc1) && (*deflate_state)(unsafe.Pointer(s)).Fhigh_water != 0 {
		/* Flush the last buffer: */
		err = deflate(tls, strm, int32(Z_BLOCK))
		if err == -int32(2) {
			return err
		}
		if (*z_stream)(unsafe.Pointer(strm)).Favail_out == uint32(0) {
			return -int32(5)
		}
	}
	if (*deflate_state)(unsafe.Pointer(s)).Flevel != level {
		if (*deflate_state)(unsafe.Pointer(s)).Flevel == 0 && (*deflate_state)(unsafe.Pointer(s)).Fmatches != uint32(0) {
			if (*deflate_state)(unsafe.Pointer(s)).Fmatches == uint32(1) {
				slide_hash(tls, s)
			} else {
				*(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fhead + uintptr((*deflate_state)(unsafe.Pointer(s)).Fhash_size-uint32(1))*2)) = uint16(NIL)
			}
			libc.Xmemset(tls, (*deflate_state)(unsafe.Pointer(s)).Fhead, 0, uint64((*deflate_state)(unsafe.Pointer(s)).Fhash_size-libc.Uint32FromInt32(1))*uint64(2))
			(*deflate_state)(unsafe.Pointer(s)).Fmatches = uint32(0)
		}
		(*deflate_state)(unsafe.Pointer(s)).Flevel = level
		(*deflate_state)(unsafe.Pointer(s)).Fmax_lazy_match = uint32(configuration_table[level].Fmax_lazy)
		(*deflate_state)(unsafe.Pointer(s)).Fgood_match = uint32(configuration_table[level].Fgood_length)
		(*deflate_state)(unsafe.Pointer(s)).Fnice_match = libc.Int32FromUint16(configuration_table[level].Fnice_length)
		(*deflate_state)(unsafe.Pointer(s)).Fmax_chain_length = uint32(configuration_table[level].Fmax_chain)
	}
	(*deflate_state)(unsafe.Pointer(s)).Fstrategy = strategy
	return Z_OK
}

// C documentation
//
//	/* ========================================================================= */
func deflateTune(tls *libc.TLS, strm z_streamp, good_length int32, max_lazy int32, nice_length int32, max_chain int32) (r int32) {
	var s uintptr
	_ = s
	if deflateStateCheck(tls, strm) != 0 {
		return -int32(2)
	}
	s = (*z_stream)(unsafe.Pointer(strm)).Fstate
	(*deflate_state)(unsafe.Pointer(s)).Fgood_match = libc.Uint32FromInt32(good_length)
	(*deflate_state)(unsafe.Pointer(s)).Fmax_lazy_match = libc.Uint32FromInt32(max_lazy)
	(*deflate_state)(unsafe.Pointer(s)).Fnice_match = nice_length
	(*deflate_state)(unsafe.Pointer(s)).Fmax_chain_length = libc.Uint32FromInt32(max_chain)
	return Z_OK
}

// C documentation
//
//	/* =========================================================================
//	 * For the default windowBits of 15 and memLevel of 8, this function returns
//	 * a close to exact, as well as small, upper bound on the compressed size.
//	 * They are coded as constants here for a reason--if the #define's are
//	 * changed, then this function needs to be changed as well.  The return
//	 * value for 15 and 8 only works for those exact settings.
//	 *
//	 * For any setting other than those defaults for windowBits and memLevel,
//	 * the value returned is a conservative worst case for the maximum expansion
//	 * resulting from using fixed blocks instead of stored blocks, which deflate
//	 * can emit on compressed data for some combinations of the parameters.
//	 *
//	 * This function could be more sophisticated to provide closer upper bounds for
//	 * every combination of windowBits and memLevel.  But even the conservative
//	 * upper bound of about 14% expansion does not seem onerous for output buffer
//	 * allocation.
//	 */
func deflateBound(tls *libc.TLS, strm z_streamp, sourceLen uLong) (r uLong) {
	var complen, wraplen uLong
	var s, str, v2 uintptr
	var v1 int32
	_, _, _, _, _, _ = complen, s, str, wraplen, v1, v2
	/* conservative upper bound for compressed data */
	complen = sourceLen + (sourceLen+uint64(7))>>int32(3) + (sourceLen+uint64(63))>>int32(6) + uint64(5)
	/* if can't get parameters, return conservative bound plus zlib wrapper */
	if deflateStateCheck(tls, strm) != 0 {
		return complen + uint64(6)
	}
	/* compute wrapper length */
	s = (*z_stream)(unsafe.Pointer(strm)).Fstate
	switch (*deflate_state)(unsafe.Pointer(s)).Fwrap {
	case 0: /* raw deflate */
		wraplen = uint64(0)
	case int32(1): /* zlib wrapper */
		if (*deflate_state)(unsafe.Pointer(s)).Fstrstart != 0 {
			v1 = int32(4)
		} else {
			v1 = 0
		}
		wraplen = libc.Uint64FromInt32(int32(6) + v1)
	case int32(2): /* gzip wrapper */
		wraplen = uint64(18)
		if (*deflate_state)(unsafe.Pointer(s)).Fgzhead != uintptr(Z_NULL) {
			if (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fextra != uintptr(Z_NULL) {
				wraplen = wraplen + uint64(uint32(2)+(*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fextra_len)
			}
			str = (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fname
			if str != uintptr(Z_NULL) {
				for {
					wraplen = wraplen + 1
					goto _3
				_3:
					;
					v2 = str
					str = str + 1
					if !(*(*Bytef)(__ccgo_ptr(v2)) != 0) {
						break
					}
				}
			}
			str = (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fcomment
			if str != uintptr(Z_NULL) {
				for {
					wraplen = wraplen + 1
					goto _5
				_5:
					;
					v2 = str
					str = str + 1
					if !(*(*Bytef)(__ccgo_ptr(v2)) != 0) {
						break
					}
				}
			}
			if (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fhcrc != 0 {
				wraplen = wraplen + uint64(2)
			}
		}
	default: /* for compiler happiness */
		wraplen = uint64(6)
	}
	/* if not default parameters, return conservative bound */
	if (*deflate_state)(unsafe.Pointer(s)).Fw_bits != uint32(15) || (*deflate_state)(unsafe.Pointer(s)).Fhash_bits != libc.Uint32FromInt32(libc.Int32FromInt32(8)+libc.Int32FromInt32(7)) {
		return complen + wraplen
	}
	/* default settings: return tight bound for that case */
	return sourceLen + sourceLen>>libc.Int32FromInt32(12) + sourceLen>>libc.Int32FromInt32(14) + sourceLen>>libc.Int32FromInt32(25) + uint64(13) - uint64(6) + wraplen
}

// C documentation
//
//	/* =========================================================================
//	 * Put a short in the pending buffer. The 16-bit value is put in MSB order.
//	 * IN assertion: the stream state is correct and there is enough room in
//	 * pending_buf.
//	 */
func putShortMSB(tls *libc.TLS, s uintptr, b uInt) {
	var v1 ulg
	var v2 uintptr
	_, _ = v1, v2
	v2 = s + 40
	v1 = *(*ulg)(unsafe.Pointer(v2))
	*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
	*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v1))) = uint8(b >> libc.Int32FromInt32(8))
	v2 = s + 40
	v1 = *(*ulg)(unsafe.Pointer(v2))
	*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
	*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v1))) = uint8(b & libc.Uint32FromInt32(0xff))
}

// C documentation
//
//	/* =========================================================================
//	 * Flush as much pending output as possible. All deflate() output, except for
//	 * some deflate_stored() output, goes through this function so some
//	 * applications may wish to modify it to avoid allocating a large
//	 * strm->next_out buffer and copying into it. (See also read_buf()).
//	 */
func flush_pending(tls *libc.TLS, strm z_streamp) {
	var len1 uint32
	var s uintptr
	_, _ = len1, s
	s = (*z_stream)(unsafe.Pointer(strm)).Fstate
	_tr_flush_bits(tls, s)
	len1 = uint32((*deflate_state)(unsafe.Pointer(s)).Fpending)
	if len1 > (*z_stream)(unsafe.Pointer(strm)).Favail_out {
		len1 = (*z_stream)(unsafe.Pointer(strm)).Favail_out
	}
	if len1 == uint32(0) {
		return
	}
	libc.Xmemcpy(tls, (*z_stream)(unsafe.Pointer(strm)).Fnext_out, (*deflate_state)(unsafe.Pointer(s)).Fpending_out, uint64(len1))
	*(*uintptr)(__ccgo_ptr(strm + 24)) += uintptr(len1)
	*(*uintptr)(__ccgo_ptr(s + 32)) += uintptr(len1)
	*(*uLong)(__ccgo_ptr(strm + 40)) += uint64(len1)
	*(*uInt)(__ccgo_ptr(strm + 32)) -= len1
	*(*ulg)(__ccgo_ptr(s + 40)) -= uint64(len1)
	if (*deflate_state)(unsafe.Pointer(s)).Fpending == uint64(0) {
		(*deflate_state)(unsafe.Pointer(s)).Fpending_out = (*deflate_state)(unsafe.Pointer(s)).Fpending_buf
	}
}

/* ===========================================================================
 * Update the header CRC with the bytes s->pending_buf[beg..s->pending - 1].
 */

// C documentation
//
//	/* ========================================================================= */
func deflate(tls *libc.TLS, strm z_streamp, flush int32) (r int32) {
	var beg, beg1, beg2, v4 ulg
	var bstate block_state
	var copy1, header, left, level_flags uInt
	var old_flush, val, val1, v1, v2, v22, v23, v28 int32
	var s, v5 uintptr
	var v3 bool
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = beg, beg1, beg2, bstate, copy1, header, left, level_flags, old_flush, s, val, val1, v1, v2, v22, v23, v28, v3, v4, v5
	if deflateStateCheck(tls, strm) != 0 || flush > int32(Z_BLOCK) || flush < 0 {
		return -int32(2)
	}
	s = (*z_stream)(unsafe.Pointer(strm)).Fstate
	if (*z_stream)(unsafe.Pointer(strm)).Fnext_out == uintptr(Z_NULL) || (*z_stream)(unsafe.Pointer(strm)).Favail_in != uint32(0) && (*z_stream)(unsafe.Pointer(strm)).Fnext_in == uintptr(Z_NULL) || (*deflate_state)(unsafe.Pointer(s)).Fstatus == int32(FINISH_STATE) && flush != int32(Z_FINISH) {
		(*z_stream)(unsafe.Pointer(strm)).Fmsg = z_errmsg[libc.Int32FromInt32(Z_NEED_DICT) - -libc.Int32FromInt32(2)]
		return -libc.Int32FromInt32(2)
	}
	if (*z_stream)(unsafe.Pointer(strm)).Favail_out == uint32(0) {
		(*z_stream)(unsafe.Pointer(strm)).Fmsg = z_errmsg[libc.Int32FromInt32(Z_NEED_DICT) - -libc.Int32FromInt32(5)]
		return -libc.Int32FromInt32(5)
	}
	old_flush = (*deflate_state)(unsafe.Pointer(s)).Flast_flush
	(*deflate_state)(unsafe.Pointer(s)).Flast_flush = flush
	/* Flush as much pending output as possible */
	if (*deflate_state)(unsafe.Pointer(s)).Fpending != uint64(0) {
		flush_pending(tls, strm)
		if (*z_stream)(unsafe.Pointer(strm)).Favail_out == uint32(0) {
			/* Since avail_out is 0, deflate will be called again with
			 * more output space, but possibly with both pending and
			 * avail_in equal to zero. There won't be anything to do,
			 * but this is not an error situation so make sure we
			 * return OK instead of BUF_ERROR at next call of deflate:
			 */
			(*deflate_state)(unsafe.Pointer(s)).Flast_flush = -int32(1)
			return Z_OK
		}
		/* Make sure there is something to do and avoid duplicate consecutive
		 * flushes. For repeated and useless calls with Z_FINISH, we keep
		 * returning Z_STREAM_END instead of Z_BUF_ERROR.
		 */
	} else {
		if v3 = (*z_stream)(unsafe.Pointer(strm)).Favail_in == uint32(0); v3 {
			if flush > int32(4) {
				v1 = int32(9)
			} else {
				v1 = 0
			}
			if old_flush > int32(4) {
				v2 = int32(9)
			} else {
				v2 = 0
			}
		}
		if v3 && flush*int32(2)-v1 <= old_flush*int32(2)-v2 && flush != int32(Z_FINISH) {
			(*z_stream)(unsafe.Pointer(strm)).Fmsg = z_errmsg[libc.Int32FromInt32(Z_NEED_DICT) - -libc.Int32FromInt32(5)]
			return -libc.Int32FromInt32(5)
		}
	}
	/* User must not provide more input after the first FINISH: */
	if (*deflate_state)(unsafe.Pointer(s)).Fstatus == int32(FINISH_STATE) && (*z_stream)(unsafe.Pointer(strm)).Favail_in != uint32(0) {
		(*z_stream)(unsafe.Pointer(strm)).Fmsg = z_errmsg[libc.Int32FromInt32(Z_NEED_DICT) - -libc.Int32FromInt32(5)]
		return -libc.Int32FromInt32(5)
	}
	/* Write the header */
	if (*deflate_state)(unsafe.Pointer(s)).Fstatus == int32(INIT_STATE) {
		/* zlib header */
		header = (uint32(Z_DEFLATED) + ((*deflate_state)(unsafe.Pointer(s)).Fw_bits-uint32(8))<<int32(4)) << int32(8)
		if (*deflate_state)(unsafe.Pointer(s)).Fstrategy >= int32(Z_HUFFMAN_ONLY) || (*deflate_state)(unsafe.Pointer(s)).Flevel < int32(2) {
			level_flags = uint32(0)
		} else {
			if (*deflate_state)(unsafe.Pointer(s)).Flevel < int32(6) {
				level_flags = uint32(1)
			} else {
				if (*deflate_state)(unsafe.Pointer(s)).Flevel == int32(6) {
					level_flags = uint32(2)
				} else {
					level_flags = uint32(3)
				}
			}
		}
		header = header | level_flags<<libc.Int32FromInt32(6)
		if (*deflate_state)(unsafe.Pointer(s)).Fstrstart != uint32(0) {
			header = header | uint32(PRESET_DICT1)
		}
		header = header + (uint32(31) - header%uint32(31))
		putShortMSB(tls, s, header)
		/* Save the adler32 of the preset dictionary: */
		if (*deflate_state)(unsafe.Pointer(s)).Fstrstart != uint32(0) {
			putShortMSB(tls, s, uint32((*z_stream)(unsafe.Pointer(strm)).Fadler>>libc.Int32FromInt32(16)))
			putShortMSB(tls, s, uint32((*z_stream)(unsafe.Pointer(strm)).Fadler&libc.Uint64FromInt32(0xffff)))
		}
		(*z_stream)(unsafe.Pointer(strm)).Fadler = adler32(tls, uint64(0), uintptr(Z_NULL), uint32(0))
		(*deflate_state)(unsafe.Pointer(s)).Fstatus = int32(BUSY_STATE)
		/* Compression must start with an empty pending buffer */
		flush_pending(tls, strm)
		if (*deflate_state)(unsafe.Pointer(s)).Fpending != uint64(0) {
			(*deflate_state)(unsafe.Pointer(s)).Flast_flush = -int32(1)
			return Z_OK
		}
	}
	if (*deflate_state)(unsafe.Pointer(s)).Fstatus == int32(GZIP_STATE) {
		/* gzip header */
		(*z_stream)(unsafe.Pointer(strm)).Fadler = crc32(tls, uint64(0), uintptr(Z_NULL), uint32(0))
		v5 = s + 40
		v4 = *(*ulg)(unsafe.Pointer(v5))
		*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = libc.Uint8FromInt32(libc.Int32FromInt32(31))
		v5 = s + 40
		v4 = *(*ulg)(unsafe.Pointer(v5))
		*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = libc.Uint8FromInt32(libc.Int32FromInt32(139))
		v5 = s + 40
		v4 = *(*ulg)(unsafe.Pointer(v5))
		*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = libc.Uint8FromInt32(libc.Int32FromInt32(8))
		if (*deflate_state)(unsafe.Pointer(s)).Fgzhead == uintptr(Z_NULL) {
			v5 = s + 40
			v4 = *(*ulg)(unsafe.Pointer(v5))
			*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
			*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = libc.Uint8FromInt32(libc.Int32FromInt32(0))
			v5 = s + 40
			v4 = *(*ulg)(unsafe.Pointer(v5))
			*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
			*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = libc.Uint8FromInt32(libc.Int32FromInt32(0))
			v5 = s + 40
			v4 = *(*ulg)(unsafe.Pointer(v5))
			*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
			*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = libc.Uint8FromInt32(libc.Int32FromInt32(0))
			v5 = s + 40
			v4 = *(*ulg)(unsafe.Pointer(v5))
			*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
			*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = libc.Uint8FromInt32(libc.Int32FromInt32(0))
			v5 = s + 40
			v4 = *(*ulg)(unsafe.Pointer(v5))
			*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
			*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = libc.Uint8FromInt32(libc.Int32FromInt32(0))
			v5 = s + 40
			v4 = *(*ulg)(unsafe.Pointer(v5))
			*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
			if (*deflate_state)(unsafe.Pointer(s)).Flevel == int32(9) {
				v1 = int32(2)
			} else {
				if (*deflate_state)(unsafe.Pointer(s)).Fstrategy >= int32(Z_HUFFMAN_ONLY) || (*deflate_state)(unsafe.Pointer(s)).Flevel < int32(2) {
					v2 = int32(4)
				} else {
					v2 = 0
				}
				v1 = v2
			}
			*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = libc.Uint8FromInt32(v1)
			v5 = s + 40
			v4 = *(*ulg)(unsafe.Pointer(v5))
			*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
			*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = libc.Uint8FromInt32(libc.Int32FromInt32(19))
			(*deflate_state)(unsafe.Pointer(s)).Fstatus = int32(BUSY_STATE)
			/* Compression must start with an empty pending buffer */
			flush_pending(tls, strm)
			if (*deflate_state)(unsafe.Pointer(s)).Fpending != uint64(0) {
				(*deflate_state)(unsafe.Pointer(s)).Flast_flush = -int32(1)
				return Z_OK
			}
		} else {
			v5 = s + 40
			v4 = *(*ulg)(unsafe.Pointer(v5))
			*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
			if (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Ftext != 0 {
				v1 = int32(1)
			} else {
				v1 = 0
			}
			if (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fhcrc != 0 {
				v2 = int32(2)
			} else {
				v2 = 0
			}
			if (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fextra == uintptr(Z_NULL) {
				v22 = 0
			} else {
				v22 = int32(4)
			}
			if (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fname == uintptr(Z_NULL) {
				v23 = 0
			} else {
				v23 = int32(8)
			}
			if (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fcomment == uintptr(Z_NULL) {
				v28 = 0
			} else {
				v28 = int32(16)
			}
			*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = libc.Uint8FromInt32(v1 + v2 + v22 + v23 + v28)
			v5 = s + 40
			v4 = *(*ulg)(unsafe.Pointer(v5))
			*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
			*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = uint8((*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Ftime & libc.Uint64FromInt32(0xff))
			v5 = s + 40
			v4 = *(*ulg)(unsafe.Pointer(v5))
			*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
			*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = uint8((*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Ftime >> libc.Int32FromInt32(8) & libc.Uint64FromInt32(0xff))
			v5 = s + 40
			v4 = *(*ulg)(unsafe.Pointer(v5))
			*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
			*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = uint8((*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Ftime >> libc.Int32FromInt32(16) & libc.Uint64FromInt32(0xff))
			v5 = s + 40
			v4 = *(*ulg)(unsafe.Pointer(v5))
			*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
			*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = uint8((*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Ftime >> libc.Int32FromInt32(24) & libc.Uint64FromInt32(0xff))
			v5 = s + 40
			v4 = *(*ulg)(unsafe.Pointer(v5))
			*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
			if (*deflate_state)(unsafe.Pointer(s)).Flevel == int32(9) {
				v1 = int32(2)
			} else {
				if (*deflate_state)(unsafe.Pointer(s)).Fstrategy >= int32(Z_HUFFMAN_ONLY) || (*deflate_state)(unsafe.Pointer(s)).Flevel < int32(2) {
					v2 = int32(4)
				} else {
					v2 = 0
				}
				v1 = v2
			}
			*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = libc.Uint8FromInt32(v1)
			v5 = s + 40
			v4 = *(*ulg)(unsafe.Pointer(v5))
			*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
			*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = libc.Uint8FromInt32((*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fos & libc.Int32FromInt32(0xff))
			if (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fextra != uintptr(Z_NULL) {
				v5 = s + 40
				v4 = *(*ulg)(unsafe.Pointer(v5))
				*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
				*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = uint8((*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fextra_len & libc.Uint32FromInt32(0xff))
				v5 = s + 40
				v4 = *(*ulg)(unsafe.Pointer(v5))
				*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
				*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = uint8((*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fextra_len >> libc.Int32FromInt32(8) & libc.Uint32FromInt32(0xff))
			}
			if (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fhcrc != 0 {
				(*z_stream)(unsafe.Pointer(strm)).Fadler = crc32(tls, (*z_stream)(unsafe.Pointer(strm)).Fadler, (*deflate_state)(unsafe.Pointer(s)).Fpending_buf, uint32((*deflate_state)(unsafe.Pointer(s)).Fpending))
			}
			(*deflate_state)(unsafe.Pointer(s)).Fgzindex = uint64(0)
			(*deflate_state)(unsafe.Pointer(s)).Fstatus = int32(EXTRA_STATE)
		}
	}
	if (*deflate_state)(unsafe.Pointer(s)).Fstatus == int32(EXTRA_STATE) {
		if (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fextra != uintptr(Z_NULL) {
			beg = (*deflate_state)(unsafe.Pointer(s)).Fpending /* start of bytes to update crc */
			left = uint32(uint64((*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fextra_len&libc.Uint32FromInt32(0xffff)) - (*deflate_state)(unsafe.Pointer(s)).Fgzindex)
			for (*deflate_state)(unsafe.Pointer(s)).Fpending+uint64(left) > (*deflate_state)(unsafe.Pointer(s)).Fpending_buf_size {
				copy1 = uint32((*deflate_state)(unsafe.Pointer(s)).Fpending_buf_size - (*deflate_state)(unsafe.Pointer(s)).Fpending)
				libc.Xmemcpy(tls, (*deflate_state)(unsafe.Pointer(s)).Fpending_buf+uintptr((*deflate_state)(unsafe.Pointer(s)).Fpending), (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fextra+uintptr((*deflate_state)(unsafe.Pointer(s)).Fgzindex), uint64(copy1))
				(*deflate_state)(unsafe.Pointer(s)).Fpending = (*deflate_state)(unsafe.Pointer(s)).Fpending_buf_size
				if (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fhcrc != 0 && (*deflate_state)(unsafe.Pointer(s)).Fpending > beg {
					(*z_stream)(unsafe.Pointer(strm)).Fadler = crc32(tls, (*z_stream)(unsafe.Pointer(strm)).Fadler, (*deflate_state)(unsafe.Pointer(s)).Fpending_buf+uintptr(beg), uint32((*deflate_state)(unsafe.Pointer(s)).Fpending-beg))
				}
				*(*ulg)(__ccgo_ptr(s + 64)) += uint64(copy1)
				flush_pending(tls, strm)
				if (*deflate_state)(unsafe.Pointer(s)).Fpending != uint64(0) {
					(*deflate_state)(unsafe.Pointer(s)).Flast_flush = -int32(1)
					return Z_OK
				}
				beg = uint64(0)
				left = left - copy1
			}
			libc.Xmemcpy(tls, (*deflate_state)(unsafe.Pointer(s)).Fpending_buf+uintptr((*deflate_state)(unsafe.Pointer(s)).Fpending), (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fextra+uintptr((*deflate_state)(unsafe.Pointer(s)).Fgzindex), uint64(left))
			*(*ulg)(__ccgo_ptr(s + 40)) += uint64(left)
			if (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fhcrc != 0 && (*deflate_state)(unsafe.Pointer(s)).Fpending > beg {
				(*z_stream)(unsafe.Pointer(strm)).Fadler = crc32(tls, (*z_stream)(unsafe.Pointer(strm)).Fadler, (*deflate_state)(unsafe.Pointer(s)).Fpending_buf+uintptr(beg), uint32((*deflate_state)(unsafe.Pointer(s)).Fpending-beg))
			}
			(*deflate_state)(unsafe.Pointer(s)).Fgzindex = uint64(0)
		}
		(*deflate_state)(unsafe.Pointer(s)).Fstatus = int32(NAME_STATE)
	}
	if (*deflate_state)(unsafe.Pointer(s)).Fstatus == int32(NAME_STATE) {
		if (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fname != uintptr(Z_NULL) {
			beg1 = (*deflate_state)(unsafe.Pointer(s)).Fpending
			for cond := true; cond; cond = val != 0 {
				if (*deflate_state)(unsafe.Pointer(s)).Fpending == (*deflate_state)(unsafe.Pointer(s)).Fpending_buf_size {
					if (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fhcrc != 0 && (*deflate_state)(unsafe.Pointer(s)).Fpending > beg1 {
						(*z_stream)(unsafe.Pointer(strm)).Fadler = crc32(tls, (*z_stream)(unsafe.Pointer(strm)).Fadler, (*deflate_state)(unsafe.Pointer(s)).Fpending_buf+uintptr(beg1), uint32((*deflate_state)(unsafe.Pointer(s)).Fpending-beg1))
					}
					flush_pending(tls, strm)
					if (*deflate_state)(unsafe.Pointer(s)).Fpending != uint64(0) {
						(*deflate_state)(unsafe.Pointer(s)).Flast_flush = -int32(1)
						return Z_OK
					}
					beg1 = uint64(0)
				}
				v5 = s + 64
				v4 = *(*ulg)(unsafe.Pointer(v5))
				*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
				val = libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr((*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fname + uintptr(v4))))
				v5 = s + 40
				v4 = *(*ulg)(unsafe.Pointer(v5))
				*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
				*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = libc.Uint8FromInt32(val)
			}
			if (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fhcrc != 0 && (*deflate_state)(unsafe.Pointer(s)).Fpending > beg1 {
				(*z_stream)(unsafe.Pointer(strm)).Fadler = crc32(tls, (*z_stream)(unsafe.Pointer(strm)).Fadler, (*deflate_state)(unsafe.Pointer(s)).Fpending_buf+uintptr(beg1), uint32((*deflate_state)(unsafe.Pointer(s)).Fpending-beg1))
			}
			(*deflate_state)(unsafe.Pointer(s)).Fgzindex = uint64(0)
		}
		(*deflate_state)(unsafe.Pointer(s)).Fstatus = int32(COMMENT_STATE)
	}
	if (*deflate_state)(unsafe.Pointer(s)).Fstatus == int32(COMMENT_STATE) {
		if (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fcomment != uintptr(Z_NULL) {
			beg2 = (*deflate_state)(unsafe.Pointer(s)).Fpending
			for cond := true; cond; cond = val1 != 0 {
				if (*deflate_state)(unsafe.Pointer(s)).Fpending == (*deflate_state)(unsafe.Pointer(s)).Fpending_buf_size {
					if (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fhcrc != 0 && (*deflate_state)(unsafe.Pointer(s)).Fpending > beg2 {
						(*z_stream)(unsafe.Pointer(strm)).Fadler = crc32(tls, (*z_stream)(unsafe.Pointer(strm)).Fadler, (*deflate_state)(unsafe.Pointer(s)).Fpending_buf+uintptr(beg2), uint32((*deflate_state)(unsafe.Pointer(s)).Fpending-beg2))
					}
					flush_pending(tls, strm)
					if (*deflate_state)(unsafe.Pointer(s)).Fpending != uint64(0) {
						(*deflate_state)(unsafe.Pointer(s)).Flast_flush = -int32(1)
						return Z_OK
					}
					beg2 = uint64(0)
				}
				v5 = s + 64
				v4 = *(*ulg)(unsafe.Pointer(v5))
				*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
				val1 = libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr((*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fcomment + uintptr(v4))))
				v5 = s + 40
				v4 = *(*ulg)(unsafe.Pointer(v5))
				*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
				*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = libc.Uint8FromInt32(val1)
			}
			if (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fhcrc != 0 && (*deflate_state)(unsafe.Pointer(s)).Fpending > beg2 {
				(*z_stream)(unsafe.Pointer(strm)).Fadler = crc32(tls, (*z_stream)(unsafe.Pointer(strm)).Fadler, (*deflate_state)(unsafe.Pointer(s)).Fpending_buf+uintptr(beg2), uint32((*deflate_state)(unsafe.Pointer(s)).Fpending-beg2))
			}
		}
		(*deflate_state)(unsafe.Pointer(s)).Fstatus = int32(HCRC_STATE)
	}
	if (*deflate_state)(unsafe.Pointer(s)).Fstatus == int32(HCRC_STATE) {
		if (*gz_header)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fgzhead)).Fhcrc != 0 {
			if (*deflate_state)(unsafe.Pointer(s)).Fpending+uint64(2) > (*deflate_state)(unsafe.Pointer(s)).Fpending_buf_size {
				flush_pending(tls, strm)
				if (*deflate_state)(unsafe.Pointer(s)).Fpending != uint64(0) {
					(*deflate_state)(unsafe.Pointer(s)).Flast_flush = -int32(1)
					return Z_OK
				}
			}
			v5 = s + 40
			v4 = *(*ulg)(unsafe.Pointer(v5))
			*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
			*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = uint8((*z_stream)(unsafe.Pointer(strm)).Fadler & libc.Uint64FromInt32(0xff))
			v5 = s + 40
			v4 = *(*ulg)(unsafe.Pointer(v5))
			*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
			*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = uint8((*z_stream)(unsafe.Pointer(strm)).Fadler >> libc.Int32FromInt32(8) & libc.Uint64FromInt32(0xff))
			(*z_stream)(unsafe.Pointer(strm)).Fadler = crc32(tls, uint64(0), uintptr(Z_NULL), uint32(0))
		}
		(*deflate_state)(unsafe.Pointer(s)).Fstatus = int32(BUSY_STATE)
		/* Compression must start with an empty pending buffer */
		flush_pending(tls, strm)
		if (*deflate_state)(unsafe.Pointer(s)).Fpending != uint64(0) {
			(*deflate_state)(unsafe.Pointer(s)).Flast_flush = -int32(1)
			return Z_OK
		}
	}
	/* Start a new block or continue the current one.
	 */
	if (*z_stream)(unsafe.Pointer(strm)).Favail_in != uint32(0) || (*deflate_state)(unsafe.Pointer(s)).Flookahead != uint32(0) || flush != Z_NO_FLUSH && (*deflate_state)(unsafe.Pointer(s)).Fstatus != int32(FINISH_STATE) {
		if (*deflate_state)(unsafe.Pointer(s)).Flevel == 0 {
			v1 = deflate_stored(tls, s, flush)
		} else {
			if (*deflate_state)(unsafe.Pointer(s)).Fstrategy == int32(Z_HUFFMAN_ONLY) {
				v2 = deflate_huff(tls, s, flush)
			} else {
				if (*deflate_state)(unsafe.Pointer(s)).Fstrategy == int32(Z_RLE) {
					v22 = deflate_rle(tls, s, flush)
				} else {
					v22 = (*(*func(*libc.TLS, uintptr, int32) block_state)(unsafe.Pointer(&struct{ uintptr }{configuration_table[(*deflate_state)(unsafe.Pointer(s)).Flevel].Ffunc1})))(tls, s, flush)
				}
				v2 = v22
			}
			v1 = v2
		}
		bstate = v1
		if bstate == int32(finish_started) || bstate == int32(finish_done) {
			(*deflate_state)(unsafe.Pointer(s)).Fstatus = int32(FINISH_STATE)
		}
		if bstate == int32(need_more) || bstate == int32(finish_started) {
			if (*z_stream)(unsafe.Pointer(strm)).Favail_out == uint32(0) {
				(*deflate_state)(unsafe.Pointer(s)).Flast_flush = -int32(1) /* avoid BUF_ERROR next call, see above */
			}
			return Z_OK
			/* If flush != Z_NO_FLUSH && avail_out == 0, the next call
			 * of deflate should use the same flush parameter to make sure
			 * that the flush is complete. So we don't have to output an
			 * empty block here, this will be done at next call. This also
			 * ensures that for a very small output buffer, we emit at most
			 * one empty block.
			 */
		}
		if bstate == int32(block_done) {
			if flush == int32(Z_PARTIAL_FLUSH) {
				_tr_align(tls, s)
			} else {
				if flush != int32(Z_BLOCK) { /* FULL_FLUSH or SYNC_FLUSH */
					_tr_stored_block(tls, s, libc.UintptrFromInt32(0), uint64(0), 0)
					/* For a full flush, this empty block will be recognized
					 * as a special marker by inflate_sync().
					 */
					if flush == int32(Z_FULL_FLUSH) {
						*(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fhead + uintptr((*deflate_state)(unsafe.Pointer(s)).Fhash_size-uint32(1))*2)) = uint16(NIL)
						libc.Xmemset(tls, (*deflate_state)(unsafe.Pointer(s)).Fhead, 0, uint64((*deflate_state)(unsafe.Pointer(s)).Fhash_size-libc.Uint32FromInt32(1))*uint64(2)) /* forget history */
						if (*deflate_state)(unsafe.Pointer(s)).Flookahead == uint32(0) {
							(*deflate_state)(unsafe.Pointer(s)).Fstrstart = uint32(0)
							(*deflate_state)(unsafe.Pointer(s)).Fblock_start = 0
							(*deflate_state)(unsafe.Pointer(s)).Finsert = uint32(0)
						}
					}
				}
			}
			flush_pending(tls, strm)
			if (*z_stream)(unsafe.Pointer(strm)).Favail_out == uint32(0) {
				(*deflate_state)(unsafe.Pointer(s)).Flast_flush = -int32(1) /* avoid BUF_ERROR at next call, see above */
				return Z_OK
			}
		}
	}
	if flush != int32(Z_FINISH) {
		return Z_OK
	}
	if (*deflate_state)(unsafe.Pointer(s)).Fwrap <= 0 {
		return int32(Z_STREAM_END)
	}
	/* Write the trailer */
	if (*deflate_state)(unsafe.Pointer(s)).Fwrap == int32(2) {
		v5 = s + 40
		v4 = *(*ulg)(unsafe.Pointer(v5))
		*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = uint8((*z_stream)(unsafe.Pointer(strm)).Fadler & libc.Uint64FromInt32(0xff))
		v5 = s + 40
		v4 = *(*ulg)(unsafe.Pointer(v5))
		*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = uint8((*z_stream)(unsafe.Pointer(strm)).Fadler >> libc.Int32FromInt32(8) & libc.Uint64FromInt32(0xff))
		v5 = s + 40
		v4 = *(*ulg)(unsafe.Pointer(v5))
		*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = uint8((*z_stream)(unsafe.Pointer(strm)).Fadler >> libc.Int32FromInt32(16) & libc.Uint64FromInt32(0xff))
		v5 = s + 40
		v4 = *(*ulg)(unsafe.Pointer(v5))
		*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = uint8((*z_stream)(unsafe.Pointer(strm)).Fadler >> libc.Int32FromInt32(24) & libc.Uint64FromInt32(0xff))
		v5 = s + 40
		v4 = *(*ulg)(unsafe.Pointer(v5))
		*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = uint8((*z_stream)(unsafe.Pointer(strm)).Ftotal_in & libc.Uint64FromInt32(0xff))
		v5 = s + 40
		v4 = *(*ulg)(unsafe.Pointer(v5))
		*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = uint8((*z_stream)(unsafe.Pointer(strm)).Ftotal_in >> libc.Int32FromInt32(8) & libc.Uint64FromInt32(0xff))
		v5 = s + 40
		v4 = *(*ulg)(unsafe.Pointer(v5))
		*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = uint8((*z_stream)(unsafe.Pointer(strm)).Ftotal_in >> libc.Int32FromInt32(16) & libc.Uint64FromInt32(0xff))
		v5 = s + 40
		v4 = *(*ulg)(unsafe.Pointer(v5))
		*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v4))) = uint8((*z_stream)(unsafe.Pointer(strm)).Ftotal_in >> libc.Int32FromInt32(24) & libc.Uint64FromInt32(0xff))
	} else {
		putShortMSB(tls, s, uint32((*z_stream)(unsafe.Pointer(strm)).Fadler>>libc.Int32FromInt32(16)))
		putShortMSB(tls, s, uint32((*z_stream)(unsafe.Pointer(strm)).Fadler&libc.Uint64FromInt32(0xffff)))
	}
	flush_pending(tls, strm)
	/* If avail_out is zero, the application will call deflate again
	 * to flush the rest.
	 */
	if (*deflate_state)(unsafe.Pointer(s)).Fwrap > 0 {
		(*deflate_state)(unsafe.Pointer(s)).Fwrap = -(*deflate_state)(unsafe.Pointer(s)).Fwrap
	} /* write the trailer only once! */
	if (*deflate_state)(unsafe.Pointer(s)).Fpending != uint64(0) {
		v1 = Z_OK
	} else {
		v1 = int32(Z_STREAM_END)
	}
	return v1
}

// C documentation
//
//	/* ========================================================================= */
func deflateEnd(tls *libc.TLS, strm z_streamp) (r int32) {
	var status, v1 int32
	_, _ = status, v1
	if deflateStateCheck(tls, strm) != 0 {
		return -int32(2)
	}
	status = (*internal_state)(unsafe.Pointer((*z_stream)(unsafe.Pointer(strm)).Fstate)).Fstatus
	/* Deallocate in reverse order of allocations: */
	if (*internal_state)(unsafe.Pointer((*z_stream)(unsafe.Pointer(strm)).Fstate)).Fpending_buf != 0 {
		(*(*func(*libc.TLS, voidpf, voidpf))(unsafe.Pointer(&struct{ uintptr }{(*z_stream)(unsafe.Pointer(strm)).Fzfree})))(tls, (*z_stream)(unsafe.Pointer(strm)).Fopaque, (*internal_state)(unsafe.Pointer((*z_stream)(unsafe.Pointer(strm)).Fstate)).Fpending_buf)
	}
	if (*internal_state)(unsafe.Pointer((*z_stream)(unsafe.Pointer(strm)).Fstate)).Fhead != 0 {
		(*(*func(*libc.TLS, voidpf, voidpf))(unsafe.Pointer(&struct{ uintptr }{(*z_stream)(unsafe.Pointer(strm)).Fzfree})))(tls, (*z_stream)(unsafe.Pointer(strm)).Fopaque, (*internal_state)(unsafe.Pointer((*z_stream)(unsafe.Pointer(strm)).Fstate)).Fhead)
	}
	if (*internal_state)(unsafe.Pointer((*z_stream)(unsafe.Pointer(strm)).Fstate)).Fprev != 0 {
		(*(*func(*libc.TLS, voidpf, voidpf))(unsafe.Pointer(&struct{ uintptr }{(*z_stream)(unsafe.Pointer(strm)).Fzfree})))(tls, (*z_stream)(unsafe.Pointer(strm)).Fopaque, (*internal_state)(unsafe.Pointer((*z_stream)(unsafe.Pointer(strm)).Fstate)).Fprev)
	}
	if (*internal_state)(unsafe.Pointer((*z_stream)(unsafe.Pointer(strm)).Fstate)).Fwindow != 0 {
		(*(*func(*libc.TLS, voidpf, voidpf))(unsafe.Pointer(&struct{ uintptr }{(*z_stream)(unsafe.Pointer(strm)).Fzfree})))(tls, (*z_stream)(unsafe.Pointer(strm)).Fopaque, (*internal_state)(unsafe.Pointer((*z_stream)(unsafe.Pointer(strm)).Fstate)).Fwindow)
	}
	(*(*func(*libc.TLS, voidpf, voidpf))(unsafe.Pointer(&struct{ uintptr }{(*z_stream)(unsafe.Pointer(strm)).Fzfree})))(tls, (*z_stream)(unsafe.Pointer(strm)).Fopaque, (*z_stream)(unsafe.Pointer(strm)).Fstate)
	(*z_stream)(unsafe.Pointer(strm)).Fstate = uintptr(Z_NULL)
	if status == int32(BUSY_STATE) {
		v1 = -int32(3)
	} else {
		v1 = Z_OK
	}
	return v1
}

// C documentation
//
//	/* =========================================================================
//	 * Copy the source state to the destination state.
//	 * To simplify the source, this is not supported for 16-bit MSDOS (which
//	 * doesn't have enough memory anyway to duplicate compression states).
//	 */
func deflateCopy(tls *libc.TLS, dest z_streamp, source z_streamp) (r int32) {
	var ds, overlay, ss uintptr
	_, _, _ = ds, overlay, ss
	if deflateStateCheck(tls, source) != 0 || dest == uintptr(Z_NULL) {
		return -int32(2)
	}
	ss = (*z_stream)(unsafe.Pointer(source)).Fstate
	libc.Xmemcpy(tls, dest, source, uint64(112))
	ds = (*(*func(*libc.TLS, voidpf, uInt, uInt) voidpf)(unsafe.Pointer(&struct{ uintptr }{(*z_stream)(unsafe.Pointer(dest)).Fzalloc})))(tls, (*z_stream)(unsafe.Pointer(dest)).Fopaque, libc.Uint32FromInt32(libc.Int32FromInt32(1)), uint32(libc.Uint64FromInt64(5952)))
	if ds == uintptr(Z_NULL) {
		return -int32(4)
	}
	(*z_stream)(unsafe.Pointer(dest)).Fstate = ds
	libc.Xmemcpy(tls, ds, ss, uint64(5952))
	(*deflate_state)(unsafe.Pointer(ds)).Fstrm = dest
	(*deflate_state)(unsafe.Pointer(ds)).Fwindow = (*(*func(*libc.TLS, voidpf, uInt, uInt) voidpf)(unsafe.Pointer(&struct{ uintptr }{(*z_stream)(unsafe.Pointer(dest)).Fzalloc})))(tls, (*z_stream)(unsafe.Pointer(dest)).Fopaque, (*deflate_state)(unsafe.Pointer(ds)).Fw_size, uint32(libc.Uint64FromInt32(2)*libc.Uint64FromInt64(1)))
	(*deflate_state)(unsafe.Pointer(ds)).Fprev = (*(*func(*libc.TLS, voidpf, uInt, uInt) voidpf)(unsafe.Pointer(&struct{ uintptr }{(*z_stream)(unsafe.Pointer(dest)).Fzalloc})))(tls, (*z_stream)(unsafe.Pointer(dest)).Fopaque, (*deflate_state)(unsafe.Pointer(ds)).Fw_size, uint32(libc.Uint64FromInt64(2)))
	(*deflate_state)(unsafe.Pointer(ds)).Fhead = (*(*func(*libc.TLS, voidpf, uInt, uInt) voidpf)(unsafe.Pointer(&struct{ uintptr }{(*z_stream)(unsafe.Pointer(dest)).Fzalloc})))(tls, (*z_stream)(unsafe.Pointer(dest)).Fopaque, (*deflate_state)(unsafe.Pointer(ds)).Fhash_size, uint32(libc.Uint64FromInt64(2)))
	overlay = (*(*func(*libc.TLS, voidpf, uInt, uInt) voidpf)(unsafe.Pointer(&struct{ uintptr }{(*z_stream)(unsafe.Pointer(dest)).Fzalloc})))(tls, (*z_stream)(unsafe.Pointer(dest)).Fopaque, (*deflate_state)(unsafe.Pointer(ds)).Flit_bufsize, uint32(libc.Uint64FromInt64(2)+libc.Uint64FromInt32(2)))
	(*deflate_state)(unsafe.Pointer(ds)).Fpending_buf = overlay
	if (*deflate_state)(unsafe.Pointer(ds)).Fwindow == uintptr(Z_NULL) || (*deflate_state)(unsafe.Pointer(ds)).Fprev == uintptr(Z_NULL) || (*deflate_state)(unsafe.Pointer(ds)).Fhead == uintptr(Z_NULL) || (*deflate_state)(unsafe.Pointer(ds)).Fpending_buf == uintptr(Z_NULL) {
		deflateEnd(tls, dest)
		return -int32(4)
	}
	/* following zmemcpy do not work for 16-bit MSDOS */
	libc.Xmemcpy(tls, (*deflate_state)(unsafe.Pointer(ds)).Fwindow, (*deflate_state)(unsafe.Pointer(ss)).Fwindow, uint64((*deflate_state)(unsafe.Pointer(ds)).Fw_size*uint32(2))*uint64(1))
	libc.Xmemcpy(tls, (*deflate_state)(unsafe.Pointer(ds)).Fprev, (*deflate_state)(unsafe.Pointer(ss)).Fprev, uint64((*deflate_state)(unsafe.Pointer(ds)).Fw_size)*uint64(2))
	libc.Xmemcpy(tls, (*deflate_state)(unsafe.Pointer(ds)).Fhead, (*deflate_state)(unsafe.Pointer(ss)).Fhead, uint64((*deflate_state)(unsafe.Pointer(ds)).Fhash_size)*uint64(2))
	libc.Xmemcpy(tls, (*deflate_state)(unsafe.Pointer(ds)).Fpending_buf, (*deflate_state)(unsafe.Pointer(ss)).Fpending_buf, uint64(uint32((*deflate_state)(unsafe.Pointer(ds)).Fpending_buf_size)))
	(*deflate_state)(unsafe.Pointer(ds)).Fpending_out = (*deflate_state)(unsafe.Pointer(ds)).Fpending_buf + uintptr(int64((*deflate_state)(unsafe.Pointer(ss)).Fpending_out)-int64((*deflate_state)(unsafe.Pointer(ss)).Fpending_buf))
	(*deflate_state)(unsafe.Pointer(ds)).Fd_buf = overlay + uintptr(uint64((*deflate_state)(unsafe.Pointer(ds)).Flit_bufsize)/uint64(2))*2
	(*deflate_state)(unsafe.Pointer(ds)).Fl_buf = (*deflate_state)(unsafe.Pointer(ds)).Fpending_buf + uintptr((libc.Uint64FromInt32(1)+libc.Uint64FromInt64(2))*uint64((*deflate_state)(unsafe.Pointer(ds)).Flit_bufsize))
	(*deflate_state)(unsafe.Pointer(ds)).Fl_desc.Fdyn_tree = ds + 212
	(*deflate_state)(unsafe.Pointer(ds)).Fd_desc.Fdyn_tree = ds + 2504
	(*deflate_state)(unsafe.Pointer(ds)).Fbl_desc.Fdyn_tree = ds + 2748
	return Z_OK
}

// C documentation
//
//	/* ===========================================================================
//	 * Read a new buffer from the current input stream, update the adler32
//	 * and total number of bytes read.  All deflate() input goes through
//	 * this function so some applications may wish to modify it to avoid
//	 * allocating a large strm->next_in buffer and copying from it.
//	 * (See also flush_pending()).
//	 */
func read_buf(tls *libc.TLS, strm z_streamp, buf uintptr, size uint32) (r uint32) {
	var len1 uint32
	_ = len1
	len1 = (*z_stream)(unsafe.Pointer(strm)).Favail_in
	if len1 > size {
		len1 = size
	}
	if len1 == uint32(0) {
		return uint32(0)
	}
	*(*uInt)(__ccgo_ptr(strm + 8)) -= len1
	libc.Xmemcpy(tls, buf, (*z_stream)(unsafe.Pointer(strm)).Fnext_in, uint64(len1))
	if (*internal_state)(unsafe.Pointer((*z_stream)(unsafe.Pointer(strm)).Fstate)).Fwrap == int32(1) {
		(*z_stream)(unsafe.Pointer(strm)).Fadler = adler32(tls, (*z_stream)(unsafe.Pointer(strm)).Fadler, buf, len1)
	} else {
		if (*internal_state)(unsafe.Pointer((*z_stream)(unsafe.Pointer(strm)).Fstate)).Fwrap == int32(2) {
			(*z_stream)(unsafe.Pointer(strm)).Fadler = crc32(tls, (*z_stream)(unsafe.Pointer(strm)).Fadler, buf, len1)
		}
	}
	*(*uintptr)(__ccgo_ptr(strm)) += uintptr(len1)
	*(*uLong)(__ccgo_ptr(strm + 16)) += uint64(len1)
	return len1
}

// C documentation
//
//	/* ===========================================================================
//	 * Initialize the "longest match" routines for a new zlib stream
//	 */
func lm_init(tls *libc.TLS, s uintptr) {
	var v1 uInt
	_ = v1
	(*deflate_state)(unsafe.Pointer(s)).Fwindow_size = libc.Uint64FromInt64(2) * uint64((*deflate_state)(unsafe.Pointer(s)).Fw_size)
	*(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fhead + uintptr((*deflate_state)(unsafe.Pointer(s)).Fhash_size-uint32(1))*2)) = uint16(NIL)
	libc.Xmemset(tls, (*deflate_state)(unsafe.Pointer(s)).Fhead, 0, uint64((*deflate_state)(unsafe.Pointer(s)).Fhash_size-libc.Uint32FromInt32(1))*uint64(2))
	/* Set the default configuration parameters:
	 */
	(*deflate_state)(unsafe.Pointer(s)).Fmax_lazy_match = uint32(configuration_table[(*deflate_state)(unsafe.Pointer(s)).Flevel].Fmax_lazy)
	(*deflate_state)(unsafe.Pointer(s)).Fgood_match = uint32(configuration_table[(*deflate_state)(unsafe.Pointer(s)).Flevel].Fgood_length)
	(*deflate_state)(unsafe.Pointer(s)).Fnice_match = libc.Int32FromUint16(configuration_table[(*deflate_state)(unsafe.Pointer(s)).Flevel].Fnice_length)
	(*deflate_state)(unsafe.Pointer(s)).Fmax_chain_length = uint32(configuration_table[(*deflate_state)(unsafe.Pointer(s)).Flevel].Fmax_chain)
	(*deflate_state)(unsafe.Pointer(s)).Fstrstart = uint32(0)
	(*deflate_state)(unsafe.Pointer(s)).Fblock_start = 0
	(*deflate_state)(unsafe.Pointer(s)).Flookahead = uint32(0)
	(*deflate_state)(unsafe.Pointer(s)).Finsert = uint32(0)
	v1 = libc.Uint32FromInt32(libc.Int32FromInt32(MIN_MATCH) - libc.Int32FromInt32(1))
	(*deflate_state)(unsafe.Pointer(s)).Fprev_length = v1
	(*deflate_state)(unsafe.Pointer(s)).Fmatch_length = v1
	(*deflate_state)(unsafe.Pointer(s)).Fmatch_available = 0
	(*deflate_state)(unsafe.Pointer(s)).Fins_h = uint32(0)
}

// C documentation
//
//	/* ===========================================================================
//	 * Set match_start to the longest match starting at the given string and
//	 * return its length. Matches shorter or equal to prev_length are discarded,
//	 * in which case the result is equal to prev_length and match_start is
//	 * garbage.
//	 * IN assertions: cur_match is the head of the hash chain for the current
//	 *   string (strstart) and its distance is <= MAX_DIST, and prev_length >= 1
//	 * OUT assertion: the match length is not greater than s->lookahead.
//	 */
//	/* For 80x86 and 680x0, an optimized version will be provided in match.asm or
//	 * match.S. The code will be functionally equivalent.
//	 */
func longest_match(tls *libc.TLS, s uintptr, cur_match IPos) (r uInt) {
	/* current match */
	var best_len, len1, nice_match int32
	var chain_length, v1 uint32
	var limit, v2 IPos
	var match, prev, scan, strend, v10, v11, v13, v14, v16, v17, v19, v20, v22, v23, v25, v26, v28, v6, v8, v9 uintptr
	var scan_end, scan_end1 Byte
	var wmask uInt
	var v12, v15, v18, v21, v24, v4, v7 bool
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = best_len, chain_length, len1, limit, match, nice_match, prev, scan, scan_end, scan_end1, strend, wmask, v1, v10, v11, v12, v13, v14, v15, v16, v17, v18, v19, v2, v20, v21, v22, v23, v24, v25, v26, v28, v4, v6, v7, v8, v9
	chain_length = (*deflate_state)(unsafe.Pointer(s)).Fmax_chain_length                                        /* max hash chain length */
	scan = (*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart) /* length of current match */
	best_len = libc.Int32FromUint32((*deflate_state)(unsafe.Pointer(s)).Fprev_length)                           /* best match length so far */
	nice_match = (*deflate_state)(unsafe.Pointer(s)).Fnice_match
	if (*deflate_state)(unsafe.Pointer(s)).Fstrstart > (*deflate_state)(unsafe.Pointer(s)).Fw_size-libc.Uint32FromInt32(libc.Int32FromInt32(MAX_MATCH)+libc.Int32FromInt32(MIN_MATCH)+libc.Int32FromInt32(1)) {
		v1 = (*deflate_state)(unsafe.Pointer(s)).Fstrstart - ((*deflate_state)(unsafe.Pointer(s)).Fw_size - libc.Uint32FromInt32(libc.Int32FromInt32(MAX_MATCH)+libc.Int32FromInt32(MIN_MATCH)+libc.Int32FromInt32(1)))
	} else {
		v1 = uint32(NIL)
	} /* stop if match long enough */
	limit = v1
	/* Stop when cur_match becomes <= limit. To simplify the code,
	 * we prevent matches with the string of window index 0.
	 */
	prev = (*deflate_state)(unsafe.Pointer(s)).Fprev
	wmask = (*deflate_state)(unsafe.Pointer(s)).Fw_mask
	strend = (*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart) + uintptr(MAX_MATCH)
	scan_end1 = *(*Bytef)(__ccgo_ptr(scan + uintptr(best_len-int32(1))))
	scan_end = *(*Bytef)(__ccgo_ptr(scan + uintptr(best_len)))
	/* The code is optimized for HASH_BITS >= 8 and MAX_MATCH-2 multiple of 16.
	 * It is easy to get rid of this optimization if necessary.
	 */
	/* Do not waste too much time if we already have a good match: */
	if (*deflate_state)(unsafe.Pointer(s)).Fprev_length >= (*deflate_state)(unsafe.Pointer(s)).Fgood_match {
		chain_length = chain_length >> uint32(2)
	}
	/* Do not look for matches beyond the end of the input. This is necessary
	 * to make deflate deterministic.
	 */
	if libc.Uint32FromInt32(nice_match) > (*deflate_state)(unsafe.Pointer(s)).Flookahead {
		nice_match = libc.Int32FromUint32((*deflate_state)(unsafe.Pointer(s)).Flookahead)
	}
	for {
		match = (*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr(cur_match)
		/* Skip to next match if the match length cannot increase
		 * or if the match length is less than 2.  Note that the checks below
		 * for insufficient lookahead only occur occasionally for performance
		 * reasons.  Therefore uninitialized memory will be accessed, and
		 * conditional jumps will be made that depend on those values.
		 * However the length of the match is limited to the lookahead, so
		 * the output of deflate is not affected by the uninitialized values.
		 */
		if v4 = libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(match + uintptr(best_len)))) != libc.Int32FromUint8(scan_end) || libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(match + uintptr(best_len-int32(1))))) != libc.Int32FromUint8(scan_end1) || libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(match))) != libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(scan))); !v4 {
			match = match + 1
			v6 = match
		}
		if v4 || libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(v6))) != libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(scan + 1))) {
			goto _5
		}
		/* The check at best_len-1 can be removed because it will be made
		 * again later. (This heuristic is not always a win.)
		 * It is not necessary to compare scan[2] and match[2] since they
		 * are always equal when the other bytes match, given that
		 * the hash keys are equal and that HASH_BITS >= 8.
		 */
		scan = scan + uintptr(2)
		/* The check at best_len-1 can be removed because it will be made
		 * again later. (This heuristic is not always a win.)
		 * It is not necessary to compare scan[2] and match[2] since they
		 * are always equal when the other bytes match, given that
		 * the hash keys are equal and that HASH_BITS >= 8.
		 */
		match = match + 1
		/* We check for insufficient lookahead only every 8th comparison;
		 * the 256th check will be made at strstart+258.
		 */
		for {
			goto _31
		_31:
			;
			scan = scan + 1
			v6 = scan
			match = match + 1
			v8 = match
			if v4 = libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(v6))) == libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(v8))); v4 {
				scan = scan + 1
				v9 = scan
				match = match + 1
				v10 = match
			}
			if v7 = v4 && libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(v9))) == libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(v10))); v7 {
				scan = scan + 1
				v11 = scan
				match = match + 1
				v13 = match
			}
			if v12 = v7 && libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(v11))) == libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(v13))); v12 {
				scan = scan + 1
				v14 = scan
				match = match + 1
				v16 = match
			}
			if v15 = v12 && libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(v14))) == libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(v16))); v15 {
				scan = scan + 1
				v17 = scan
				match = match + 1
				v19 = match
			}
			if v18 = v15 && libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(v17))) == libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(v19))); v18 {
				scan = scan + 1
				v20 = scan
				match = match + 1
				v22 = match
			}
			if v21 = v18 && libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(v20))) == libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(v22))); v21 {
				scan = scan + 1
				v23 = scan
				match = match + 1
				v25 = match
			}
			if v24 = v21 && libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(v23))) == libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(v25))); v24 {
				scan = scan + 1
				v26 = scan
				match = match + 1
				v28 = match
			}
			if !(v24 && libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(v26))) == libc.Int32FromUint8(*(*Bytef)(__ccgo_ptr(v28))) && scan < strend) {
				break
			}
		}
		len1 = int32(MAX_MATCH) - int32(int64(strend)-int64(scan))
		scan = strend - uintptr(MAX_MATCH)
		if len1 > best_len {
			(*deflate_state)(unsafe.Pointer(s)).Fmatch_start = cur_match
			best_len = len1
			if len1 >= nice_match {
				break
			}
			scan_end1 = *(*Bytef)(__ccgo_ptr(scan + uintptr(best_len-int32(1))))
			scan_end = *(*Bytef)(__ccgo_ptr(scan + uintptr(best_len)))
		}
		goto _5
	_5:
		;
		v2 = uint32(*(*Posf)(__ccgo_ptr(prev + uintptr(cur_match&wmask)*2)))
		cur_match = v2
		if v4 = v2 > limit; v4 {
			chain_length = chain_length - 1
			v1 = chain_length
		}
		if !(v4 && v1 != uint32(0)) {
			break
		}
	}
	if libc.Uint32FromInt32(best_len) <= (*deflate_state)(unsafe.Pointer(s)).Flookahead {
		return libc.Uint32FromInt32(best_len)
	}
	return (*deflate_state)(unsafe.Pointer(s)).Flookahead
}

// C documentation
//
//	/* ===========================================================================
//	 * Fill the window when the lookahead becomes insufficient.
//	 * Updates strstart and lookahead.
//	 *
//	 * IN assertion: lookahead < MIN_LOOKAHEAD
//	 * OUT assertions: strstart <= window_size-MIN_LOOKAHEAD
//	 *    At least one byte has been read, or avail_in == 0; reads are
//	 *    performed for at least two bytes (required for the zip translate_eol
//	 *    option -- not supported here).
//	 */
func fill_window(tls *libc.TLS, s uintptr) {
	var curr, init1 ulg
	var more, n uint32
	var str, wsize uInt
	_, _, _, _, _, _ = curr, init1, more, n, str, wsize /* Amount of free space at the end of the window. */
	wsize = (*deflate_state)(unsafe.Pointer(s)).Fw_size
	for cond := true; cond; cond = (*deflate_state)(unsafe.Pointer(s)).Flookahead < libc.Uint32FromInt32(libc.Int32FromInt32(MAX_MATCH)+libc.Int32FromInt32(MIN_MATCH)+libc.Int32FromInt32(1)) && (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_in != uint32(0) {
		more = uint32((*deflate_state)(unsafe.Pointer(s)).Fwindow_size - uint64((*deflate_state)(unsafe.Pointer(s)).Flookahead) - uint64((*deflate_state)(unsafe.Pointer(s)).Fstrstart))
		/* Deal with !@#$% 64K limit: */
		if uint64(4) <= uint64(2) {
			if more == uint32(0) && (*deflate_state)(unsafe.Pointer(s)).Fstrstart == uint32(0) && (*deflate_state)(unsafe.Pointer(s)).Flookahead == uint32(0) {
				more = wsize
			} else {
				if more == libc.Uint32FromInt32(-libc.Int32FromInt32(1)) {
					/* Very unlikely, but possible on 16 bit machine if
					 * strstart == 0 && lookahead == 1 (input done a byte at time)
					 */
					more = more - 1
				}
			}
		}
		/* If the window is almost full and there is insufficient lookahead,
		 * move the upper half to the lower one to make room in the upper half.
		 */
		if (*deflate_state)(unsafe.Pointer(s)).Fstrstart >= wsize+((*deflate_state)(unsafe.Pointer(s)).Fw_size-libc.Uint32FromInt32(libc.Int32FromInt32(MAX_MATCH)+libc.Int32FromInt32(MIN_MATCH)+libc.Int32FromInt32(1))) {
			libc.Xmemcpy(tls, (*deflate_state)(unsafe.Pointer(s)).Fwindow, (*deflate_state)(unsafe.Pointer(s)).Fwindow+uintptr(wsize), uint64(wsize-more))
			*(*uInt)(__ccgo_ptr(s + 176)) -= wsize
			*(*uInt)(__ccgo_ptr(s + 172)) -= wsize /* we now have strstart >= MAX_DIST */
			*(*int64)(__ccgo_ptr(s + 152)) -= libc.Int64FromUint32(wsize)
			slide_hash(tls, s)
			more = more + wsize
		}
		if (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_in == uint32(0) {
			break
		}
		/* If there was no sliding:
		 *    strstart <= WSIZE+MAX_DIST-1 && lookahead <= MIN_LOOKAHEAD - 1 &&
		 *    more == window_size - lookahead - strstart
		 * => more >= window_size - (MIN_LOOKAHEAD-1 + WSIZE + MAX_DIST-1)
		 * => more >= window_size - 2*WSIZE + 2
		 * In the BIG_MEM or MMAP case (not yet supported),
		 *   window_size == input_size + MIN_LOOKAHEAD  &&
		 *   strstart + s->lookahead <= input_size => more >= MIN_LOOKAHEAD.
		 * Otherwise, window_size == 2*WSIZE so more >= 2.
		 * If there was sliding, more >= WSIZE. So in all cases, more >= 2.
		 */
		n = read_buf(tls, (*deflate_state)(unsafe.Pointer(s)).Fstrm, (*deflate_state)(unsafe.Pointer(s)).Fwindow+uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart)+uintptr((*deflate_state)(unsafe.Pointer(s)).Flookahead), more)
		*(*uInt)(__ccgo_ptr(s + 180)) += n
		/* Initialize the hash value now that we have some input: */
		if (*deflate_state)(unsafe.Pointer(s)).Flookahead+(*deflate_state)(unsafe.Pointer(s)).Finsert >= uint32(MIN_MATCH) {
			str = (*deflate_state)(unsafe.Pointer(s)).Fstrstart - (*deflate_state)(unsafe.Pointer(s)).Finsert
			(*deflate_state)(unsafe.Pointer(s)).Fins_h = uint32(*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr(str))))
			(*deflate_state)(unsafe.Pointer(s)).Fins_h = ((*deflate_state)(unsafe.Pointer(s)).Fins_h<<(*deflate_state)(unsafe.Pointer(s)).Fhash_shift ^ uint32(*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr(str+uint32(1)))))) & (*deflate_state)(unsafe.Pointer(s)).Fhash_mask
			for (*deflate_state)(unsafe.Pointer(s)).Finsert != 0 {
				(*deflate_state)(unsafe.Pointer(s)).Fins_h = ((*deflate_state)(unsafe.Pointer(s)).Fins_h<<(*deflate_state)(unsafe.Pointer(s)).Fhash_shift ^ uint32(*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr(str+uint32(MIN_MATCH)-uint32(1)))))) & (*deflate_state)(unsafe.Pointer(s)).Fhash_mask
				*(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fprev + uintptr(str&(*deflate_state)(unsafe.Pointer(s)).Fw_mask)*2)) = *(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fhead + uintptr((*deflate_state)(unsafe.Pointer(s)).Fins_h)*2))
				*(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fhead + uintptr((*deflate_state)(unsafe.Pointer(s)).Fins_h)*2)) = uint16(str)
				str = str + 1
				(*deflate_state)(unsafe.Pointer(s)).Finsert = (*deflate_state)(unsafe.Pointer(s)).Finsert - 1
				if (*deflate_state)(unsafe.Pointer(s)).Flookahead+(*deflate_state)(unsafe.Pointer(s)).Finsert < uint32(MIN_MATCH) {
					break
				}
			}
		}
		/* If the whole input has less than MIN_MATCH bytes, ins_h is garbage,
		 * but this is not important since only literal bytes will be emitted.
		 */
	}
	/* If the WIN_INIT bytes after the end of the current data have never been
	 * written, then zero those bytes in order to avoid memory check reports of
	 * the use of uninitialized (or uninitialised as Julian writes) bytes by
	 * the longest match routines.  Update the high water mark for the next
	 * time through here.  WIN_INIT is set to MAX_MATCH since the longest match
	 * routines allow scanning to strstart + MAX_MATCH, ignoring lookahead.
	 */
	if (*deflate_state)(unsafe.Pointer(s)).Fhigh_water < (*deflate_state)(unsafe.Pointer(s)).Fwindow_size {
		curr = uint64((*deflate_state)(unsafe.Pointer(s)).Fstrstart) + uint64((*deflate_state)(unsafe.Pointer(s)).Flookahead)
		if (*deflate_state)(unsafe.Pointer(s)).Fhigh_water < curr {
			/* Previous high water mark below current data -- zero WIN_INIT
			 * bytes or up to end of window, whichever is less.
			 */
			init1 = (*deflate_state)(unsafe.Pointer(s)).Fwindow_size - curr
			if init1 > uint64(MAX_MATCH) {
				init1 = uint64(MAX_MATCH)
			}
			libc.Xmemset(tls, (*deflate_state)(unsafe.Pointer(s)).Fwindow+uintptr(curr), 0, uint64(uint32(init1)))
			(*deflate_state)(unsafe.Pointer(s)).Fhigh_water = curr + init1
		} else {
			if (*deflate_state)(unsafe.Pointer(s)).Fhigh_water < curr+uint64(MAX_MATCH) {
				/* High water mark at or above current data, but below current data
				 * plus WIN_INIT -- zero out to current data plus WIN_INIT, or up
				 * to end of window, whichever is less.
				 */
				init1 = curr + uint64(MAX_MATCH) - (*deflate_state)(unsafe.Pointer(s)).Fhigh_water
				if init1 > (*deflate_state)(unsafe.Pointer(s)).Fwindow_size-(*deflate_state)(unsafe.Pointer(s)).Fhigh_water {
					init1 = (*deflate_state)(unsafe.Pointer(s)).Fwindow_size - (*deflate_state)(unsafe.Pointer(s)).Fhigh_water
				}
				libc.Xmemset(tls, (*deflate_state)(unsafe.Pointer(s)).Fwindow+uintptr((*deflate_state)(unsafe.Pointer(s)).Fhigh_water), 0, uint64(uint32(init1)))
				*(*ulg)(__ccgo_ptr(s + 5944)) += init1
			}
		}
	}
}

/* ===========================================================================
 * Flush the current block, with given end-of-file flag.
 * IN assertion: strstart is set to the end of the current match.
 */

/* Same but force premature exit if necessary. */

/* Maximum stored block length in deflate format (not including header). */

/* Minimum of a and b. */

// C documentation
//
//	/* ===========================================================================
//	 * Copy without compression as much as possible from the input stream, return
//	 * the current block state.
//	 *
//	 * In case deflateParams() is used to later switch to a non-zero compression
//	 * level, s->matches (otherwise unused when storing) keeps track of the number
//	 * of hash table slides to perform. If s->matches is 1, then one hash table
//	 * slide will be done when switching. If s->matches is 2, the maximum value
//	 * allowed here, then the hash table will be cleared, since two or more slides
//	 * is the same as a clear.
//	 *
//	 * deflate_stored() is written to minimize the number of times an input byte is
//	 * copied. It is most efficient with large input and output buffers, which
//	 * maximizes the opportunites to have a single copy from next_in to next_out.
//	 */
func deflate_stored(tls *libc.TLS, s uintptr, flush int32) (r block_state) {
	var have, last, left, len1, min_block, used, v3 uint32
	var v1 uint64
	var v2 int32
	_, _, _, _, _, _, _, _, _ = have, last, left, len1, min_block, used, v1, v2, v3
	if (*deflate_state)(unsafe.Pointer(s)).Fpending_buf_size-uint64(5) > uint64((*deflate_state)(unsafe.Pointer(s)).Fw_size) {
		v1 = uint64((*deflate_state)(unsafe.Pointer(s)).Fw_size)
	} else {
		v1 = (*deflate_state)(unsafe.Pointer(s)).Fpending_buf_size - uint64(5)
	}
	/* Smallest worthy block size when not flushing or finishing. By default
	 * this is 32K. This can be as small as 507 bytes for memLevel == 1. For
	 * large input and output buffers, the stored block size will be larger.
	 */
	min_block = uint32(v1)
	last = uint32(0)
	used = (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_in
	for cond := true; cond; cond = last == uint32(0) {
		/* Set len to the maximum size block that we can copy directly with the
		 * available input data and output space. Set left to how much of that
		 * would be copied from what's left in the window.
		 */
		len1 = uint32(MAX_STORED)                                                                            /* maximum deflate stored block length */
		have = libc.Uint32FromInt32(((*deflate_state)(unsafe.Pointer(s)).Fbi_valid + int32(42)) >> int32(3)) /* number of header bytes */
		if (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_out < have {        /* need room for header */
			break
		}
		/* maximum stored block length that will fit in avail_out: */
		have = (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_out - have
		left = libc.Uint32FromInt64(libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart) - (*deflate_state)(unsafe.Pointer(s)).Fblock_start) /* bytes left in window */
		if uint64(len1) > uint64(left)+uint64((*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_in) {
			len1 = left + (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_in
		} /* limit len to the input */
		if len1 > have {
			len1 = have
		} /* limit len to the output */
		/* If the stored block would be less than min_block in length, or if
		 * unable to copy all of the available input when flushing, then try
		 * copying to the window and the pending buffer instead. Also don't
		 * write an empty block when flushing -- deflate() does that.
		 */
		if len1 < min_block && (len1 == uint32(0) && flush != int32(Z_FINISH) || flush == Z_NO_FLUSH || len1 != left+(*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_in) {
			break
		}
		/* Make a dummy stored block in pending to get the header bytes,
		 * including any pending bits. This also updates the debugging counts.
		 */
		if flush == int32(Z_FINISH) && len1 == left+(*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_in {
			v2 = int32(1)
		} else {
			v2 = 0
		}
		last = libc.Uint32FromInt32(v2)
		_tr_stored_block(tls, s, libc.UintptrFromInt32(0), uint64(0), libc.Int32FromUint32(last))
		/* Replace the lengths in the dummy stored block with len. */
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr((*deflate_state)(unsafe.Pointer(s)).Fpending-uint64(4)))) = uint8(len1)
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr((*deflate_state)(unsafe.Pointer(s)).Fpending-uint64(3)))) = uint8(len1 >> int32(8))
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr((*deflate_state)(unsafe.Pointer(s)).Fpending-uint64(2)))) = uint8(^len1)
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr((*deflate_state)(unsafe.Pointer(s)).Fpending-uint64(1)))) = uint8(^len1 >> int32(8))
		/* Write the stored block header bytes. */
		flush_pending(tls, (*deflate_state)(unsafe.Pointer(s)).Fstrm)
		/* Copy uncompressed bytes from the window to next_out. */
		if left != 0 {
			if left > len1 {
				left = len1
			}
			libc.Xmemcpy(tls, (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Fnext_out, (*deflate_state)(unsafe.Pointer(s)).Fwindow+uintptr((*deflate_state)(unsafe.Pointer(s)).Fblock_start), uint64(left))
			*(*uintptr)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fstrm + 24)) += uintptr(left)
			*(*uInt)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fstrm + 32)) -= left
			*(*uLong)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fstrm + 40)) += uint64(left)
			*(*int64)(__ccgo_ptr(s + 152)) += libc.Int64FromUint32(left)
			len1 = len1 - left
		}
		/* Copy uncompressed bytes directly from next_in to next_out, updating
		 * the check value.
		 */
		if len1 != 0 {
			read_buf(tls, (*deflate_state)(unsafe.Pointer(s)).Fstrm, (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Fnext_out, len1)
			*(*uintptr)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fstrm + 24)) += uintptr(len1)
			*(*uInt)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fstrm + 32)) -= len1
			*(*uLong)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fstrm + 40)) += uint64(len1)
		}
	}
	/* Update the sliding window with the last s->w_size bytes of the copied
	 * data, or append all of the copied data to the existing window if less
	 * than s->w_size bytes were copied. Also update the number of bytes to
	 * insert in the hash tables, in the event that deflateParams() switches to
	 * a non-zero compression level.
	 */
	used = used - (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_in /* number of input bytes directly copied */
	if used != 0 {
		/* If any input was used, then no unused input remains in the window,
		 * therefore s->block_start == s->strstart.
		 */
		if used >= (*deflate_state)(unsafe.Pointer(s)).Fw_size { /* supplant the previous history */
			(*deflate_state)(unsafe.Pointer(s)).Fmatches = uint32(2) /* clear hash */
			libc.Xmemcpy(tls, (*deflate_state)(unsafe.Pointer(s)).Fwindow, (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Fnext_in-uintptr((*deflate_state)(unsafe.Pointer(s)).Fw_size), uint64((*deflate_state)(unsafe.Pointer(s)).Fw_size))
			(*deflate_state)(unsafe.Pointer(s)).Fstrstart = (*deflate_state)(unsafe.Pointer(s)).Fw_size
		} else {
			if (*deflate_state)(unsafe.Pointer(s)).Fwindow_size-uint64((*deflate_state)(unsafe.Pointer(s)).Fstrstart) <= uint64(used) {
				/* Slide the window down. */
				*(*uInt)(__ccgo_ptr(s + 172)) -= (*deflate_state)(unsafe.Pointer(s)).Fw_size
				libc.Xmemcpy(tls, (*deflate_state)(unsafe.Pointer(s)).Fwindow, (*deflate_state)(unsafe.Pointer(s)).Fwindow+uintptr((*deflate_state)(unsafe.Pointer(s)).Fw_size), uint64((*deflate_state)(unsafe.Pointer(s)).Fstrstart))
				if (*deflate_state)(unsafe.Pointer(s)).Fmatches < uint32(2) {
					(*deflate_state)(unsafe.Pointer(s)).Fmatches = (*deflate_state)(unsafe.Pointer(s)).Fmatches + 1
				} /* add a pending slide_hash() */
			}
			libc.Xmemcpy(tls, (*deflate_state)(unsafe.Pointer(s)).Fwindow+uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart), (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Fnext_in-uintptr(used), uint64(used))
			*(*uInt)(__ccgo_ptr(s + 172)) += used
		}
		(*deflate_state)(unsafe.Pointer(s)).Fblock_start = libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
		if used > (*deflate_state)(unsafe.Pointer(s)).Fw_size-(*deflate_state)(unsafe.Pointer(s)).Finsert {
			v3 = (*deflate_state)(unsafe.Pointer(s)).Fw_size - (*deflate_state)(unsafe.Pointer(s)).Finsert
		} else {
			v3 = used
		}
		*(*uInt)(__ccgo_ptr(s + 5932)) += v3
	}
	if (*deflate_state)(unsafe.Pointer(s)).Fhigh_water < uint64((*deflate_state)(unsafe.Pointer(s)).Fstrstart) {
		(*deflate_state)(unsafe.Pointer(s)).Fhigh_water = uint64((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
	}
	/* If the last block was written to next_out, then done. */
	if last != 0 {
		return int32(finish_done)
	}
	/* If flushing and all input has been consumed, then done. */
	if flush != Z_NO_FLUSH && flush != int32(Z_FINISH) && (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_in == uint32(0) && libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart) == (*deflate_state)(unsafe.Pointer(s)).Fblock_start {
		return int32(block_done)
	}
	/* Fill the window with any remaining input. */
	have = uint32((*deflate_state)(unsafe.Pointer(s)).Fwindow_size - uint64((*deflate_state)(unsafe.Pointer(s)).Fstrstart) - uint64(1))
	if (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_in > have && (*deflate_state)(unsafe.Pointer(s)).Fblock_start >= libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fw_size) {
		/* Slide the window down. */
		*(*int64)(__ccgo_ptr(s + 152)) -= libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fw_size)
		*(*uInt)(__ccgo_ptr(s + 172)) -= (*deflate_state)(unsafe.Pointer(s)).Fw_size
		libc.Xmemcpy(tls, (*deflate_state)(unsafe.Pointer(s)).Fwindow, (*deflate_state)(unsafe.Pointer(s)).Fwindow+uintptr((*deflate_state)(unsafe.Pointer(s)).Fw_size), uint64((*deflate_state)(unsafe.Pointer(s)).Fstrstart))
		if (*deflate_state)(unsafe.Pointer(s)).Fmatches < uint32(2) {
			(*deflate_state)(unsafe.Pointer(s)).Fmatches = (*deflate_state)(unsafe.Pointer(s)).Fmatches + 1
		} /* add a pending slide_hash() */
		have = have + (*deflate_state)(unsafe.Pointer(s)).Fw_size /* more space now */
	}
	if have > (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_in {
		have = (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_in
	}
	if have != 0 {
		read_buf(tls, (*deflate_state)(unsafe.Pointer(s)).Fstrm, (*deflate_state)(unsafe.Pointer(s)).Fwindow+uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart), have)
		*(*uInt)(__ccgo_ptr(s + 172)) += have
	}
	if (*deflate_state)(unsafe.Pointer(s)).Fhigh_water < uint64((*deflate_state)(unsafe.Pointer(s)).Fstrstart) {
		(*deflate_state)(unsafe.Pointer(s)).Fhigh_water = uint64((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
	}
	/* There was not enough avail_out to write a complete worthy or flushed
	 * stored block to next_out. Write a stored block to pending instead, if we
	 * have enough input for a worthy block, or if flushing and there is enough
	 * room for the remaining input as a stored block in the pending buffer.
	 */
	have = libc.Uint32FromInt32(((*deflate_state)(unsafe.Pointer(s)).Fbi_valid + int32(42)) >> int32(3)) /* number of header bytes */
	/* maximum stored block length that will fit in pending: */
	if (*deflate_state)(unsafe.Pointer(s)).Fpending_buf_size-uint64(have) > libc.Uint64FromInt32(libc.Int32FromInt32(MAX_STORED)) {
		v1 = libc.Uint64FromInt32(libc.Int32FromInt32(MAX_STORED))
	} else {
		v1 = (*deflate_state)(unsafe.Pointer(s)).Fpending_buf_size - uint64(have)
	}
	have = uint32(v1)
	if have > (*deflate_state)(unsafe.Pointer(s)).Fw_size {
		v3 = (*deflate_state)(unsafe.Pointer(s)).Fw_size
	} else {
		v3 = have
	}
	min_block = v3
	left = libc.Uint32FromInt64(libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart) - (*deflate_state)(unsafe.Pointer(s)).Fblock_start)
	if left >= min_block || (left != 0 || flush == int32(Z_FINISH)) && flush != Z_NO_FLUSH && (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_in == uint32(0) && left <= have {
		if left > have {
			v3 = have
		} else {
			v3 = left
		}
		len1 = v3
		if flush == int32(Z_FINISH) && (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_in == uint32(0) && len1 == left {
			v2 = int32(1)
		} else {
			v2 = 0
		}
		last = libc.Uint32FromInt32(v2)
		_tr_stored_block(tls, s, (*deflate_state)(unsafe.Pointer(s)).Fwindow+uintptr((*deflate_state)(unsafe.Pointer(s)).Fblock_start), uint64(len1), libc.Int32FromUint32(last))
		*(*int64)(__ccgo_ptr(s + 152)) += libc.Int64FromUint32(len1)
		flush_pending(tls, (*deflate_state)(unsafe.Pointer(s)).Fstrm)
	}
	/* We've done all we can with the available input and output. */
	if last != 0 {
		v2 = int32(finish_started)
	} else {
		v2 = int32(need_more)
	}
	return v2
}

// C documentation
//
//	/* ===========================================================================
//	 * Compress as much as possible from the input stream, return the current
//	 * block state.
//	 * This function does not perform lazy evaluation of matches and inserts
//	 * new strings in the dictionary only for unmatched strings or for short
//	 * matches. It is used only for the fast compression options.
//	 */
func deflate_fast(tls *libc.TLS, s uintptr, flush int32) (r block_state) {
	var bflush, v5 int32
	var cc, len1 uch
	var dist ush
	var hash_head IPos
	var v3 uInt
	var v4 uintptr
	var v13 uint32
	var v2 Posf
	_, _, _, _, _, _, _, _, _, _ = bflush, cc, dist, hash_head, len1, v13, v2, v3, v4, v5 /* set if current block must be flushed */
	for {
		/* Make sure that we always have enough lookahead, except
		 * at the end of the input file. We need MAX_MATCH bytes
		 * for the next match, plus MIN_MATCH bytes to insert the
		 * string following the next match.
		 */
		if (*deflate_state)(unsafe.Pointer(s)).Flookahead < libc.Uint32FromInt32(libc.Int32FromInt32(MAX_MATCH)+libc.Int32FromInt32(MIN_MATCH)+libc.Int32FromInt32(1)) {
			fill_window(tls, s)
			if (*deflate_state)(unsafe.Pointer(s)).Flookahead < libc.Uint32FromInt32(libc.Int32FromInt32(MAX_MATCH)+libc.Int32FromInt32(MIN_MATCH)+libc.Int32FromInt32(1)) && flush == Z_NO_FLUSH {
				return int32(need_more)
			}
			if (*deflate_state)(unsafe.Pointer(s)).Flookahead == uint32(0) {
				break
			} /* flush the current block */
		}
		/* Insert the string window[strstart .. strstart+2] in the
		 * dictionary, and set hash_head to the head of the hash chain:
		 */
		hash_head = uint32(NIL)
		if (*deflate_state)(unsafe.Pointer(s)).Flookahead >= uint32(MIN_MATCH) {
			(*deflate_state)(unsafe.Pointer(s)).Fins_h = ((*deflate_state)(unsafe.Pointer(s)).Fins_h<<(*deflate_state)(unsafe.Pointer(s)).Fhash_shift ^ uint32(*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart+libc.Uint32FromInt32(libc.Int32FromInt32(MIN_MATCH)-libc.Int32FromInt32(1))))))) & (*deflate_state)(unsafe.Pointer(s)).Fhash_mask
			v2 = *(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fhead + uintptr((*deflate_state)(unsafe.Pointer(s)).Fins_h)*2))
			*(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fprev + uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart&(*deflate_state)(unsafe.Pointer(s)).Fw_mask)*2)) = v2
			hash_head = uint32(v2)
			*(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fhead + uintptr((*deflate_state)(unsafe.Pointer(s)).Fins_h)*2)) = uint16((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
		}
		/* Find the longest match, discarding those <= prev_length.
		 * At this point we have always match_length < MIN_MATCH
		 */
		if hash_head != uint32(NIL) && (*deflate_state)(unsafe.Pointer(s)).Fstrstart-hash_head <= (*deflate_state)(unsafe.Pointer(s)).Fw_size-libc.Uint32FromInt32(libc.Int32FromInt32(MAX_MATCH)+libc.Int32FromInt32(MIN_MATCH)+libc.Int32FromInt32(1)) {
			/* To simplify the code, we prevent matches with the string
			 * of window index 0 (in particular we have to avoid a match
			 * of the string with itself at the start of the input file).
			 */
			(*deflate_state)(unsafe.Pointer(s)).Fmatch_length = longest_match(tls, s, hash_head)
			/* longest_match() sets match_start */
		}
		if (*deflate_state)(unsafe.Pointer(s)).Fmatch_length >= uint32(MIN_MATCH) {
			len1 = uint8((*deflate_state)(unsafe.Pointer(s)).Fmatch_length - libc.Uint32FromInt32(MIN_MATCH))
			dist = uint16((*deflate_state)(unsafe.Pointer(s)).Fstrstart - (*deflate_state)(unsafe.Pointer(s)).Fmatch_start)
			*(*ushf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fd_buf + uintptr((*deflate_state)(unsafe.Pointer(s)).Flast_lit)*2)) = dist
			v4 = s + 5900
			v3 = *(*uInt)(unsafe.Pointer(v4))
			*(*uInt)(unsafe.Pointer(v4)) = *(*uInt)(unsafe.Pointer(v4)) + 1
			*(*uchf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fl_buf + uintptr(v3))) = len1
			dist = dist - 1
			*(*ush)(unsafe.Pointer(s + 212 + uintptr(libc.Int32FromUint8(_length_code[len1])+int32(LITERALS)+int32(1))*4)) = *(*ush)(unsafe.Pointer(s + 212 + uintptr(libc.Int32FromUint8(_length_code[len1])+int32(LITERALS)+int32(1))*4)) + 1
			if libc.Int32FromUint16(dist) < int32(256) {
				v5 = libc.Int32FromUint8(_dist_code[dist])
			} else {
				v5 = libc.Int32FromUint8(_dist_code[int32(256)+libc.Int32FromUint16(dist)>>int32(7)])
			}
			*(*ush)(unsafe.Pointer(s + 2504 + uintptr(v5)*4)) = *(*ush)(unsafe.Pointer(s + 2504 + uintptr(v5)*4)) + 1
			bflush = libc.BoolInt32((*deflate_state)(unsafe.Pointer(s)).Flast_lit == (*deflate_state)(unsafe.Pointer(s)).Flit_bufsize-uint32(1))
			*(*uInt)(__ccgo_ptr(s + 180)) -= (*deflate_state)(unsafe.Pointer(s)).Fmatch_length
			/* Insert new strings in the hash table only if the match length
			 * is not too large. This saves time but degrades compression.
			 */
			if (*deflate_state)(unsafe.Pointer(s)).Fmatch_length <= (*deflate_state)(unsafe.Pointer(s)).Fmax_lazy_match && (*deflate_state)(unsafe.Pointer(s)).Flookahead >= uint32(MIN_MATCH) {
				(*deflate_state)(unsafe.Pointer(s)).Fmatch_length = (*deflate_state)(unsafe.Pointer(s)).Fmatch_length - 1 /* string at strstart already in table */
				for {
					(*deflate_state)(unsafe.Pointer(s)).Fstrstart = (*deflate_state)(unsafe.Pointer(s)).Fstrstart + 1
					(*deflate_state)(unsafe.Pointer(s)).Fins_h = ((*deflate_state)(unsafe.Pointer(s)).Fins_h<<(*deflate_state)(unsafe.Pointer(s)).Fhash_shift ^ uint32(*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart+libc.Uint32FromInt32(libc.Int32FromInt32(MIN_MATCH)-libc.Int32FromInt32(1))))))) & (*deflate_state)(unsafe.Pointer(s)).Fhash_mask
					v2 = *(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fhead + uintptr((*deflate_state)(unsafe.Pointer(s)).Fins_h)*2))
					*(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fprev + uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart&(*deflate_state)(unsafe.Pointer(s)).Fw_mask)*2)) = v2
					hash_head = uint32(v2)
					*(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fhead + uintptr((*deflate_state)(unsafe.Pointer(s)).Fins_h)*2)) = uint16((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
					/* strstart never exceeds WSIZE-MAX_MATCH, so there are
					 * always MIN_MATCH bytes ahead.
					 */
					goto _8
				_8:
					;
					v4 = s + 160
					*(*uInt)(unsafe.Pointer(v4)) = *(*uInt)(unsafe.Pointer(v4)) - 1
					v3 = *(*uInt)(unsafe.Pointer(v4))
					if !(v3 != uint32(0)) {
						break
					}
				}
				(*deflate_state)(unsafe.Pointer(s)).Fstrstart = (*deflate_state)(unsafe.Pointer(s)).Fstrstart + 1
			} else {
				*(*uInt)(__ccgo_ptr(s + 172)) += (*deflate_state)(unsafe.Pointer(s)).Fmatch_length
				(*deflate_state)(unsafe.Pointer(s)).Fmatch_length = uint32(0)
				(*deflate_state)(unsafe.Pointer(s)).Fins_h = uint32(*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart))))
				(*deflate_state)(unsafe.Pointer(s)).Fins_h = ((*deflate_state)(unsafe.Pointer(s)).Fins_h<<(*deflate_state)(unsafe.Pointer(s)).Fhash_shift ^ uint32(*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart+uint32(1)))))) & (*deflate_state)(unsafe.Pointer(s)).Fhash_mask
				/* If lookahead < MIN_MATCH, ins_h is garbage, but it does not
				 * matter since it will be recomputed at next deflate call.
				 */
			}
		} else {
			/* No match, output a literal byte */
			cc = *(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart)))
			*(*ushf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fd_buf + uintptr((*deflate_state)(unsafe.Pointer(s)).Flast_lit)*2)) = uint16(0)
			v4 = s + 5900
			v3 = *(*uInt)(unsafe.Pointer(v4))
			*(*uInt)(unsafe.Pointer(v4)) = *(*uInt)(unsafe.Pointer(v4)) + 1
			*(*uchf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fl_buf + uintptr(v3))) = cc
			*(*ush)(unsafe.Pointer(s + 212 + uintptr(cc)*4)) = *(*ush)(unsafe.Pointer(s + 212 + uintptr(cc)*4)) + 1
			bflush = libc.BoolInt32((*deflate_state)(unsafe.Pointer(s)).Flast_lit == (*deflate_state)(unsafe.Pointer(s)).Flit_bufsize-uint32(1))
			(*deflate_state)(unsafe.Pointer(s)).Flookahead = (*deflate_state)(unsafe.Pointer(s)).Flookahead - 1
			(*deflate_state)(unsafe.Pointer(s)).Fstrstart = (*deflate_state)(unsafe.Pointer(s)).Fstrstart + 1
		}
		if bflush != 0 {
			if (*deflate_state)(unsafe.Pointer(s)).Fblock_start >= 0 {
				v4 = (*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr(libc.Uint32FromInt64((*deflate_state)(unsafe.Pointer(s)).Fblock_start))
			} else {
				v4 = libc.UintptrFromInt32(Z_NULL)
			}
			_tr_flush_block(tls, s, v4, libc.Uint64FromInt64(libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)-(*deflate_state)(unsafe.Pointer(s)).Fblock_start), 0)
			(*deflate_state)(unsafe.Pointer(s)).Fblock_start = libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
			flush_pending(tls, (*deflate_state)(unsafe.Pointer(s)).Fstrm)
			if (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_out == uint32(0) {
				return int32(need_more)
			}
		}
		goto _1
	_1:
	}
	if (*deflate_state)(unsafe.Pointer(s)).Fstrstart < libc.Uint32FromInt32(libc.Int32FromInt32(MIN_MATCH)-libc.Int32FromInt32(1)) {
		v13 = (*deflate_state)(unsafe.Pointer(s)).Fstrstart
	} else {
		v13 = libc.Uint32FromInt32(libc.Int32FromInt32(MIN_MATCH) - libc.Int32FromInt32(1))
	}
	(*deflate_state)(unsafe.Pointer(s)).Finsert = v13
	if flush == int32(Z_FINISH) {
		if (*deflate_state)(unsafe.Pointer(s)).Fblock_start >= 0 {
			v4 = (*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr(libc.Uint32FromInt64((*deflate_state)(unsafe.Pointer(s)).Fblock_start))
		} else {
			v4 = libc.UintptrFromInt32(Z_NULL)
		}
		_tr_flush_block(tls, s, v4, libc.Uint64FromInt64(libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)-(*deflate_state)(unsafe.Pointer(s)).Fblock_start), int32(1))
		(*deflate_state)(unsafe.Pointer(s)).Fblock_start = libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
		flush_pending(tls, (*deflate_state)(unsafe.Pointer(s)).Fstrm)
		if (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_out == uint32(0) {
			return int32(finish_started)
		}
		return int32(finish_done)
	}
	if (*deflate_state)(unsafe.Pointer(s)).Flast_lit != 0 {
		if (*deflate_state)(unsafe.Pointer(s)).Fblock_start >= 0 {
			v4 = (*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr(libc.Uint32FromInt64((*deflate_state)(unsafe.Pointer(s)).Fblock_start))
		} else {
			v4 = libc.UintptrFromInt32(Z_NULL)
		}
		_tr_flush_block(tls, s, v4, libc.Uint64FromInt64(libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)-(*deflate_state)(unsafe.Pointer(s)).Fblock_start), 0)
		(*deflate_state)(unsafe.Pointer(s)).Fblock_start = libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
		flush_pending(tls, (*deflate_state)(unsafe.Pointer(s)).Fstrm)
		if (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_out == uint32(0) {
			return int32(need_more)
		}
	}
	return int32(block_done)
}

// C documentation
//
//	/* ===========================================================================
//	 * Same as above, but achieves better compression. We use a lazy
//	 * evaluation for matches: a match is finally adopted only if there is
//	 * no better match at the next window position.
//	 */
func deflate_slow(tls *libc.TLS, s uintptr, flush int32) (r block_state) {
	var bflush, v5 int32
	var cc, cc1, len1 uch
	var dist ush
	var hash_head IPos
	var max_insert, v3, v6 uInt
	var v4, v7 uintptr
	var v2 Posf
	var v18 uint32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = bflush, cc, cc1, dist, hash_head, len1, max_insert, v18, v2, v3, v4, v5, v6, v7 /* set if current block must be flushed */
	/* Process the input block. */
	for {
		/* Make sure that we always have enough lookahead, except
		 * at the end of the input file. We need MAX_MATCH bytes
		 * for the next match, plus MIN_MATCH bytes to insert the
		 * string following the next match.
		 */
		if (*deflate_state)(unsafe.Pointer(s)).Flookahead < libc.Uint32FromInt32(libc.Int32FromInt32(MAX_MATCH)+libc.Int32FromInt32(MIN_MATCH)+libc.Int32FromInt32(1)) {
			fill_window(tls, s)
			if (*deflate_state)(unsafe.Pointer(s)).Flookahead < libc.Uint32FromInt32(libc.Int32FromInt32(MAX_MATCH)+libc.Int32FromInt32(MIN_MATCH)+libc.Int32FromInt32(1)) && flush == Z_NO_FLUSH {
				return int32(need_more)
			}
			if (*deflate_state)(unsafe.Pointer(s)).Flookahead == uint32(0) {
				break
			} /* flush the current block */
		}
		/* Insert the string window[strstart .. strstart+2] in the
		 * dictionary, and set hash_head to the head of the hash chain:
		 */
		hash_head = uint32(NIL)
		if (*deflate_state)(unsafe.Pointer(s)).Flookahead >= uint32(MIN_MATCH) {
			(*deflate_state)(unsafe.Pointer(s)).Fins_h = ((*deflate_state)(unsafe.Pointer(s)).Fins_h<<(*deflate_state)(unsafe.Pointer(s)).Fhash_shift ^ uint32(*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart+libc.Uint32FromInt32(libc.Int32FromInt32(MIN_MATCH)-libc.Int32FromInt32(1))))))) & (*deflate_state)(unsafe.Pointer(s)).Fhash_mask
			v2 = *(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fhead + uintptr((*deflate_state)(unsafe.Pointer(s)).Fins_h)*2))
			*(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fprev + uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart&(*deflate_state)(unsafe.Pointer(s)).Fw_mask)*2)) = v2
			hash_head = uint32(v2)
			*(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fhead + uintptr((*deflate_state)(unsafe.Pointer(s)).Fins_h)*2)) = uint16((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
		}
		/* Find the longest match, discarding those <= prev_length.
		 */
		(*deflate_state)(unsafe.Pointer(s)).Fprev_length = (*deflate_state)(unsafe.Pointer(s)).Fmatch_length
		/* Find the longest match, discarding those <= prev_length.
		 */
		(*deflate_state)(unsafe.Pointer(s)).Fprev_match = (*deflate_state)(unsafe.Pointer(s)).Fmatch_start
		(*deflate_state)(unsafe.Pointer(s)).Fmatch_length = libc.Uint32FromInt32(libc.Int32FromInt32(MIN_MATCH) - libc.Int32FromInt32(1))
		if hash_head != uint32(NIL) && (*deflate_state)(unsafe.Pointer(s)).Fprev_length < (*deflate_state)(unsafe.Pointer(s)).Fmax_lazy_match && (*deflate_state)(unsafe.Pointer(s)).Fstrstart-hash_head <= (*deflate_state)(unsafe.Pointer(s)).Fw_size-libc.Uint32FromInt32(libc.Int32FromInt32(MAX_MATCH)+libc.Int32FromInt32(MIN_MATCH)+libc.Int32FromInt32(1)) {
			/* To simplify the code, we prevent matches with the string
			 * of window index 0 (in particular we have to avoid a match
			 * of the string with itself at the start of the input file).
			 */
			(*deflate_state)(unsafe.Pointer(s)).Fmatch_length = longest_match(tls, s, hash_head)
			/* longest_match() sets match_start */
			if (*deflate_state)(unsafe.Pointer(s)).Fmatch_length <= uint32(5) && ((*deflate_state)(unsafe.Pointer(s)).Fstrategy == int32(Z_FILTERED) || (*deflate_state)(unsafe.Pointer(s)).Fmatch_length == uint32(MIN_MATCH) && (*deflate_state)(unsafe.Pointer(s)).Fstrstart-(*deflate_state)(unsafe.Pointer(s)).Fmatch_start > uint32(TOO_FAR)) {
				/* If prev_match is also MIN_MATCH, match_start is garbage
				 * but we will ignore the current match anyway.
				 */
				(*deflate_state)(unsafe.Pointer(s)).Fmatch_length = libc.Uint32FromInt32(libc.Int32FromInt32(MIN_MATCH) - libc.Int32FromInt32(1))
			}
		}
		/* If there was a match at the previous step and the current
		 * match is not better, output the previous match:
		 */
		if (*deflate_state)(unsafe.Pointer(s)).Fprev_length >= uint32(MIN_MATCH) && (*deflate_state)(unsafe.Pointer(s)).Fmatch_length <= (*deflate_state)(unsafe.Pointer(s)).Fprev_length {
			max_insert = (*deflate_state)(unsafe.Pointer(s)).Fstrstart + (*deflate_state)(unsafe.Pointer(s)).Flookahead - uint32(MIN_MATCH)
			/* Do not insert strings in hash table beyond this. */
			len1 = uint8((*deflate_state)(unsafe.Pointer(s)).Fprev_length - libc.Uint32FromInt32(MIN_MATCH))
			dist = uint16((*deflate_state)(unsafe.Pointer(s)).Fstrstart - libc.Uint32FromInt32(1) - (*deflate_state)(unsafe.Pointer(s)).Fprev_match)
			*(*ushf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fd_buf + uintptr((*deflate_state)(unsafe.Pointer(s)).Flast_lit)*2)) = dist
			v4 = s + 5900
			v3 = *(*uInt)(unsafe.Pointer(v4))
			*(*uInt)(unsafe.Pointer(v4)) = *(*uInt)(unsafe.Pointer(v4)) + 1
			*(*uchf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fl_buf + uintptr(v3))) = len1
			dist = dist - 1
			*(*ush)(unsafe.Pointer(s + 212 + uintptr(libc.Int32FromUint8(_length_code[len1])+int32(LITERALS)+int32(1))*4)) = *(*ush)(unsafe.Pointer(s + 212 + uintptr(libc.Int32FromUint8(_length_code[len1])+int32(LITERALS)+int32(1))*4)) + 1
			if libc.Int32FromUint16(dist) < int32(256) {
				v5 = libc.Int32FromUint8(_dist_code[dist])
			} else {
				v5 = libc.Int32FromUint8(_dist_code[int32(256)+libc.Int32FromUint16(dist)>>int32(7)])
			}
			*(*ush)(unsafe.Pointer(s + 2504 + uintptr(v5)*4)) = *(*ush)(unsafe.Pointer(s + 2504 + uintptr(v5)*4)) + 1
			bflush = libc.BoolInt32((*deflate_state)(unsafe.Pointer(s)).Flast_lit == (*deflate_state)(unsafe.Pointer(s)).Flit_bufsize-uint32(1))
			/* Insert in hash table all strings up to the end of the match.
			 * strstart-1 and strstart are already inserted. If there is not
			 * enough lookahead, the last two strings are not inserted in
			 * the hash table.
			 */
			*(*uInt)(__ccgo_ptr(s + 180)) -= (*deflate_state)(unsafe.Pointer(s)).Fprev_length - uint32(1)
			*(*uInt)(__ccgo_ptr(s + 184)) -= uint32(2)
			for {
				v7 = s + 172
				*(*uInt)(unsafe.Pointer(v7)) = *(*uInt)(unsafe.Pointer(v7)) + 1
				v6 = *(*uInt)(unsafe.Pointer(v7))
				if v6 <= max_insert {
					(*deflate_state)(unsafe.Pointer(s)).Fins_h = ((*deflate_state)(unsafe.Pointer(s)).Fins_h<<(*deflate_state)(unsafe.Pointer(s)).Fhash_shift ^ uint32(*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart+libc.Uint32FromInt32(libc.Int32FromInt32(MIN_MATCH)-libc.Int32FromInt32(1))))))) & (*deflate_state)(unsafe.Pointer(s)).Fhash_mask
					v2 = *(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fhead + uintptr((*deflate_state)(unsafe.Pointer(s)).Fins_h)*2))
					*(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fprev + uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart&(*deflate_state)(unsafe.Pointer(s)).Fw_mask)*2)) = v2
					hash_head = uint32(v2)
					*(*Posf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fhead + uintptr((*deflate_state)(unsafe.Pointer(s)).Fins_h)*2)) = uint16((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
				}
				goto _8
			_8:
				;
				v4 = s + 184
				*(*uInt)(unsafe.Pointer(v4)) = *(*uInt)(unsafe.Pointer(v4)) - 1
				v3 = *(*uInt)(unsafe.Pointer(v4))
				if !(v3 != uint32(0)) {
					break
				}
			}
			(*deflate_state)(unsafe.Pointer(s)).Fmatch_available = 0
			(*deflate_state)(unsafe.Pointer(s)).Fmatch_length = libc.Uint32FromInt32(libc.Int32FromInt32(MIN_MATCH) - libc.Int32FromInt32(1))
			(*deflate_state)(unsafe.Pointer(s)).Fstrstart = (*deflate_state)(unsafe.Pointer(s)).Fstrstart + 1
			if bflush != 0 {
				if (*deflate_state)(unsafe.Pointer(s)).Fblock_start >= 0 {
					v4 = (*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr(libc.Uint32FromInt64((*deflate_state)(unsafe.Pointer(s)).Fblock_start))
				} else {
					v4 = libc.UintptrFromInt32(Z_NULL)
				}
				_tr_flush_block(tls, s, v4, libc.Uint64FromInt64(libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)-(*deflate_state)(unsafe.Pointer(s)).Fblock_start), 0)
				(*deflate_state)(unsafe.Pointer(s)).Fblock_start = libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
				flush_pending(tls, (*deflate_state)(unsafe.Pointer(s)).Fstrm)
				if (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_out == uint32(0) {
					return int32(need_more)
				}
			}
		} else {
			if (*deflate_state)(unsafe.Pointer(s)).Fmatch_available != 0 {
				/* If there was no match at the previous position, output a
				 * single literal. If there was a match but the current match
				 * is longer, truncate the previous match to a single literal.
				 */
				cc = *(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart-uint32(1))))
				*(*ushf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fd_buf + uintptr((*deflate_state)(unsafe.Pointer(s)).Flast_lit)*2)) = uint16(0)
				v4 = s + 5900
				v3 = *(*uInt)(unsafe.Pointer(v4))
				*(*uInt)(unsafe.Pointer(v4)) = *(*uInt)(unsafe.Pointer(v4)) + 1
				*(*uchf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fl_buf + uintptr(v3))) = cc
				*(*ush)(unsafe.Pointer(s + 212 + uintptr(cc)*4)) = *(*ush)(unsafe.Pointer(s + 212 + uintptr(cc)*4)) + 1
				bflush = libc.BoolInt32((*deflate_state)(unsafe.Pointer(s)).Flast_lit == (*deflate_state)(unsafe.Pointer(s)).Flit_bufsize-uint32(1))
				if bflush != 0 {
					if (*deflate_state)(unsafe.Pointer(s)).Fblock_start >= 0 {
						v4 = (*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr(libc.Uint32FromInt64((*deflate_state)(unsafe.Pointer(s)).Fblock_start))
					} else {
						v4 = libc.UintptrFromInt32(Z_NULL)
					}
					_tr_flush_block(tls, s, v4, libc.Uint64FromInt64(libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)-(*deflate_state)(unsafe.Pointer(s)).Fblock_start), 0)
					(*deflate_state)(unsafe.Pointer(s)).Fblock_start = libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
					flush_pending(tls, (*deflate_state)(unsafe.Pointer(s)).Fstrm)
				}
				(*deflate_state)(unsafe.Pointer(s)).Fstrstart = (*deflate_state)(unsafe.Pointer(s)).Fstrstart + 1
				(*deflate_state)(unsafe.Pointer(s)).Flookahead = (*deflate_state)(unsafe.Pointer(s)).Flookahead - 1
				if (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_out == uint32(0) {
					return int32(need_more)
				}
			} else {
				/* There is no previous match to compare with, wait for
				 * the next step to decide.
				 */
				(*deflate_state)(unsafe.Pointer(s)).Fmatch_available = int32(1)
				(*deflate_state)(unsafe.Pointer(s)).Fstrstart = (*deflate_state)(unsafe.Pointer(s)).Fstrstart + 1
				(*deflate_state)(unsafe.Pointer(s)).Flookahead = (*deflate_state)(unsafe.Pointer(s)).Flookahead - 1
			}
		}
		goto _1
	_1:
	}
	if (*deflate_state)(unsafe.Pointer(s)).Fmatch_available != 0 {
		cc1 = *(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart-uint32(1))))
		*(*ushf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fd_buf + uintptr((*deflate_state)(unsafe.Pointer(s)).Flast_lit)*2)) = uint16(0)
		v4 = s + 5900
		v3 = *(*uInt)(unsafe.Pointer(v4))
		*(*uInt)(unsafe.Pointer(v4)) = *(*uInt)(unsafe.Pointer(v4)) + 1
		*(*uchf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fl_buf + uintptr(v3))) = cc1
		*(*ush)(unsafe.Pointer(s + 212 + uintptr(cc1)*4)) = *(*ush)(unsafe.Pointer(s + 212 + uintptr(cc1)*4)) + 1
		bflush = libc.BoolInt32((*deflate_state)(unsafe.Pointer(s)).Flast_lit == (*deflate_state)(unsafe.Pointer(s)).Flit_bufsize-uint32(1))
		(*deflate_state)(unsafe.Pointer(s)).Fmatch_available = 0
	}
	if (*deflate_state)(unsafe.Pointer(s)).Fstrstart < libc.Uint32FromInt32(libc.Int32FromInt32(MIN_MATCH)-libc.Int32FromInt32(1)) {
		v18 = (*deflate_state)(unsafe.Pointer(s)).Fstrstart
	} else {
		v18 = libc.Uint32FromInt32(libc.Int32FromInt32(MIN_MATCH) - libc.Int32FromInt32(1))
	}
	(*deflate_state)(unsafe.Pointer(s)).Finsert = v18
	if flush == int32(Z_FINISH) {
		if (*deflate_state)(unsafe.Pointer(s)).Fblock_start >= 0 {
			v4 = (*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr(libc.Uint32FromInt64((*deflate_state)(unsafe.Pointer(s)).Fblock_start))
		} else {
			v4 = libc.UintptrFromInt32(Z_NULL)
		}
		_tr_flush_block(tls, s, v4, libc.Uint64FromInt64(libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)-(*deflate_state)(unsafe.Pointer(s)).Fblock_start), int32(1))
		(*deflate_state)(unsafe.Pointer(s)).Fblock_start = libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
		flush_pending(tls, (*deflate_state)(unsafe.Pointer(s)).Fstrm)
		if (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_out == uint32(0) {
			return int32(finish_started)
		}
		return int32(finish_done)
	}
	if (*deflate_state)(unsafe.Pointer(s)).Flast_lit != 0 {
		if (*deflate_state)(unsafe.Pointer(s)).Fblock_start >= 0 {
			v4 = (*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr(libc.Uint32FromInt64((*deflate_state)(unsafe.Pointer(s)).Fblock_start))
		} else {
			v4 = libc.UintptrFromInt32(Z_NULL)
		}
		_tr_flush_block(tls, s, v4, libc.Uint64FromInt64(libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)-(*deflate_state)(unsafe.Pointer(s)).Fblock_start), 0)
		(*deflate_state)(unsafe.Pointer(s)).Fblock_start = libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
		flush_pending(tls, (*deflate_state)(unsafe.Pointer(s)).Fstrm)
		if (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_out == uint32(0) {
			return int32(need_more)
		}
	}
	return int32(block_done)
}

// C documentation
//
//	/* ===========================================================================
//	 * For Z_RLE, simply look for runs of bytes, generate matches only of distance
//	 * one.  Do not maintain a hash table.  (It will be regenerated if this run of
//	 * deflate switches away from Z_RLE.)
//	 */
func deflate_rle(tls *libc.TLS, s uintptr, flush int32) (r block_state) {
	var bflush, v25 int32
	var cc, len1 uch
	var dist ush
	var prev, v23 uInt
	var scan, strend, v10, v12, v14, v2, v3, v5, v7, v8 uintptr
	var v11, v13, v15, v17, v4, v6, v9 bool
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bflush, cc, dist, len1, prev, scan, strend, v10, v11, v12, v13, v14, v15, v17, v2, v23, v25, v3, v4, v5, v6, v7, v8, v9 /* scan goes up to strend for length of run */
	for {
		/* Make sure that we always have enough lookahead, except
		 * at the end of the input file. We need MAX_MATCH bytes
		 * for the longest run, plus one for the unrolled loop.
		 */
		if (*deflate_state)(unsafe.Pointer(s)).Flookahead <= uint32(MAX_MATCH) {
			fill_window(tls, s)
			if (*deflate_state)(unsafe.Pointer(s)).Flookahead <= uint32(MAX_MATCH) && flush == Z_NO_FLUSH {
				return int32(need_more)
			}
			if (*deflate_state)(unsafe.Pointer(s)).Flookahead == uint32(0) {
				break
			} /* flush the current block */
		}
		/* See how many times the previous byte repeats */
		(*deflate_state)(unsafe.Pointer(s)).Fmatch_length = uint32(0)
		if (*deflate_state)(unsafe.Pointer(s)).Flookahead >= uint32(MIN_MATCH) && (*deflate_state)(unsafe.Pointer(s)).Fstrstart > uint32(0) {
			scan = (*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart) - uintptr(1)
			prev = uint32(*(*Bytef)(__ccgo_ptr(scan)))
			scan = scan + 1
			v2 = scan
			if v4 = prev == uint32(*(*Bytef)(__ccgo_ptr(v2))); v4 {
				scan = scan + 1
				v3 = scan
			}
			if v6 = v4 && prev == uint32(*(*Bytef)(__ccgo_ptr(v3))); v6 {
				scan = scan + 1
				v5 = scan
			}
			if v6 && prev == uint32(*(*Bytef)(__ccgo_ptr(v5))) {
				strend = (*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart) + uintptr(MAX_MATCH)
				for {
					goto _22
				_22:
					;
					scan = scan + 1
					v2 = scan
					if v4 = prev == uint32(*(*Bytef)(__ccgo_ptr(v2))); v4 {
						scan = scan + 1
						v3 = scan
					}
					if v6 = v4 && prev == uint32(*(*Bytef)(__ccgo_ptr(v3))); v6 {
						scan = scan + 1
						v5 = scan
					}
					if v9 = v6 && prev == uint32(*(*Bytef)(__ccgo_ptr(v5))); v9 {
						scan = scan + 1
						v7 = scan
					}
					if v11 = v9 && prev == uint32(*(*Bytef)(__ccgo_ptr(v7))); v11 {
						scan = scan + 1
						v8 = scan
					}
					if v13 = v11 && prev == uint32(*(*Bytef)(__ccgo_ptr(v8))); v13 {
						scan = scan + 1
						v10 = scan
					}
					if v15 = v13 && prev == uint32(*(*Bytef)(__ccgo_ptr(v10))); v15 {
						scan = scan + 1
						v12 = scan
					}
					if v17 = v15 && prev == uint32(*(*Bytef)(__ccgo_ptr(v12))); v17 {
						scan = scan + 1
						v14 = scan
					}
					if !(v17 && prev == uint32(*(*Bytef)(__ccgo_ptr(v14))) && scan < strend) {
						break
					}
				}
				(*deflate_state)(unsafe.Pointer(s)).Fmatch_length = uint32(MAX_MATCH) - libc.Uint32FromInt64(int64(strend)-int64(scan))
				if (*deflate_state)(unsafe.Pointer(s)).Fmatch_length > (*deflate_state)(unsafe.Pointer(s)).Flookahead {
					(*deflate_state)(unsafe.Pointer(s)).Fmatch_length = (*deflate_state)(unsafe.Pointer(s)).Flookahead
				}
			}
		}
		/* Emit match if have run of MIN_MATCH or longer, else emit literal */
		if (*deflate_state)(unsafe.Pointer(s)).Fmatch_length >= uint32(MIN_MATCH) {
			len1 = uint8((*deflate_state)(unsafe.Pointer(s)).Fmatch_length - libc.Uint32FromInt32(MIN_MATCH))
			dist = libc.Uint16FromInt32(libc.Int32FromInt32(1))
			*(*ushf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fd_buf + uintptr((*deflate_state)(unsafe.Pointer(s)).Flast_lit)*2)) = dist
			v2 = s + 5900
			v23 = *(*uInt)(unsafe.Pointer(v2))
			*(*uInt)(unsafe.Pointer(v2)) = *(*uInt)(unsafe.Pointer(v2)) + 1
			*(*uchf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fl_buf + uintptr(v23))) = len1
			dist = dist - 1
			*(*ush)(unsafe.Pointer(s + 212 + uintptr(libc.Int32FromUint8(_length_code[len1])+int32(LITERALS)+int32(1))*4)) = *(*ush)(unsafe.Pointer(s + 212 + uintptr(libc.Int32FromUint8(_length_code[len1])+int32(LITERALS)+int32(1))*4)) + 1
			if libc.Int32FromUint16(dist) < int32(256) {
				v25 = libc.Int32FromUint8(_dist_code[dist])
			} else {
				v25 = libc.Int32FromUint8(_dist_code[int32(256)+libc.Int32FromUint16(dist)>>int32(7)])
			}
			*(*ush)(unsafe.Pointer(s + 2504 + uintptr(v25)*4)) = *(*ush)(unsafe.Pointer(s + 2504 + uintptr(v25)*4)) + 1
			bflush = libc.BoolInt32((*deflate_state)(unsafe.Pointer(s)).Flast_lit == (*deflate_state)(unsafe.Pointer(s)).Flit_bufsize-uint32(1))
			*(*uInt)(__ccgo_ptr(s + 180)) -= (*deflate_state)(unsafe.Pointer(s)).Fmatch_length
			*(*uInt)(__ccgo_ptr(s + 172)) += (*deflate_state)(unsafe.Pointer(s)).Fmatch_length
			(*deflate_state)(unsafe.Pointer(s)).Fmatch_length = uint32(0)
		} else {
			/* No match, output a literal byte */
			cc = *(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart)))
			*(*ushf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fd_buf + uintptr((*deflate_state)(unsafe.Pointer(s)).Flast_lit)*2)) = uint16(0)
			v2 = s + 5900
			v23 = *(*uInt)(unsafe.Pointer(v2))
			*(*uInt)(unsafe.Pointer(v2)) = *(*uInt)(unsafe.Pointer(v2)) + 1
			*(*uchf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fl_buf + uintptr(v23))) = cc
			*(*ush)(unsafe.Pointer(s + 212 + uintptr(cc)*4)) = *(*ush)(unsafe.Pointer(s + 212 + uintptr(cc)*4)) + 1
			bflush = libc.BoolInt32((*deflate_state)(unsafe.Pointer(s)).Flast_lit == (*deflate_state)(unsafe.Pointer(s)).Flit_bufsize-uint32(1))
			(*deflate_state)(unsafe.Pointer(s)).Flookahead = (*deflate_state)(unsafe.Pointer(s)).Flookahead - 1
			(*deflate_state)(unsafe.Pointer(s)).Fstrstart = (*deflate_state)(unsafe.Pointer(s)).Fstrstart + 1
		}
		if bflush != 0 {
			if (*deflate_state)(unsafe.Pointer(s)).Fblock_start >= 0 {
				v2 = (*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr(libc.Uint32FromInt64((*deflate_state)(unsafe.Pointer(s)).Fblock_start))
			} else {
				v2 = libc.UintptrFromInt32(Z_NULL)
			}
			_tr_flush_block(tls, s, v2, libc.Uint64FromInt64(libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)-(*deflate_state)(unsafe.Pointer(s)).Fblock_start), 0)
			(*deflate_state)(unsafe.Pointer(s)).Fblock_start = libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
			flush_pending(tls, (*deflate_state)(unsafe.Pointer(s)).Fstrm)
			if (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_out == uint32(0) {
				return int32(need_more)
			}
		}
		goto _1
	_1:
	}
	(*deflate_state)(unsafe.Pointer(s)).Finsert = uint32(0)
	if flush == int32(Z_FINISH) {
		if (*deflate_state)(unsafe.Pointer(s)).Fblock_start >= 0 {
			v2 = (*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr(libc.Uint32FromInt64((*deflate_state)(unsafe.Pointer(s)).Fblock_start))
		} else {
			v2 = libc.UintptrFromInt32(Z_NULL)
		}
		_tr_flush_block(tls, s, v2, libc.Uint64FromInt64(libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)-(*deflate_state)(unsafe.Pointer(s)).Fblock_start), int32(1))
		(*deflate_state)(unsafe.Pointer(s)).Fblock_start = libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
		flush_pending(tls, (*deflate_state)(unsafe.Pointer(s)).Fstrm)
		if (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_out == uint32(0) {
			return int32(finish_started)
		}
		return int32(finish_done)
	}
	if (*deflate_state)(unsafe.Pointer(s)).Flast_lit != 0 {
		if (*deflate_state)(unsafe.Pointer(s)).Fblock_start >= 0 {
			v2 = (*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr(libc.Uint32FromInt64((*deflate_state)(unsafe.Pointer(s)).Fblock_start))
		} else {
			v2 = libc.UintptrFromInt32(Z_NULL)
		}
		_tr_flush_block(tls, s, v2, libc.Uint64FromInt64(libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)-(*deflate_state)(unsafe.Pointer(s)).Fblock_start), 0)
		(*deflate_state)(unsafe.Pointer(s)).Fblock_start = libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
		flush_pending(tls, (*deflate_state)(unsafe.Pointer(s)).Fstrm)
		if (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_out == uint32(0) {
			return int32(need_more)
		}
	}
	return int32(block_done)
}

// C documentation
//
//	/* ===========================================================================
//	 * For Z_HUFFMAN_ONLY, do not look for matches.  Do not maintain a hash table.
//	 * (It will be regenerated if this run of deflate switches away from Huffman.)
//	 */
func deflate_huff(tls *libc.TLS, s uintptr, flush int32) (r block_state) {
	var bflush int32
	var cc uch
	var v2 uInt
	var v3 uintptr
	_, _, _, _ = bflush, cc, v2, v3 /* set if current block must be flushed */
	for {
		/* Make sure that we have a literal to write. */
		if (*deflate_state)(unsafe.Pointer(s)).Flookahead == uint32(0) {
			fill_window(tls, s)
			if (*deflate_state)(unsafe.Pointer(s)).Flookahead == uint32(0) {
				if flush == Z_NO_FLUSH {
					return int32(need_more)
				}
				break /* flush the current block */
			}
		}
		/* Output a literal byte */
		(*deflate_state)(unsafe.Pointer(s)).Fmatch_length = uint32(0)
		cc = *(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr((*deflate_state)(unsafe.Pointer(s)).Fstrstart)))
		*(*ushf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fd_buf + uintptr((*deflate_state)(unsafe.Pointer(s)).Flast_lit)*2)) = uint16(0)
		v3 = s + 5900
		v2 = *(*uInt)(unsafe.Pointer(v3))
		*(*uInt)(unsafe.Pointer(v3)) = *(*uInt)(unsafe.Pointer(v3)) + 1
		*(*uchf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fl_buf + uintptr(v2))) = cc
		*(*ush)(unsafe.Pointer(s + 212 + uintptr(cc)*4)) = *(*ush)(unsafe.Pointer(s + 212 + uintptr(cc)*4)) + 1
		bflush = libc.BoolInt32((*deflate_state)(unsafe.Pointer(s)).Flast_lit == (*deflate_state)(unsafe.Pointer(s)).Flit_bufsize-uint32(1))
		(*deflate_state)(unsafe.Pointer(s)).Flookahead = (*deflate_state)(unsafe.Pointer(s)).Flookahead - 1
		(*deflate_state)(unsafe.Pointer(s)).Fstrstart = (*deflate_state)(unsafe.Pointer(s)).Fstrstart + 1
		if bflush != 0 {
			if (*deflate_state)(unsafe.Pointer(s)).Fblock_start >= 0 {
				v3 = (*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr(libc.Uint32FromInt64((*deflate_state)(unsafe.Pointer(s)).Fblock_start))
			} else {
				v3 = libc.UintptrFromInt32(Z_NULL)
			}
			_tr_flush_block(tls, s, v3, libc.Uint64FromInt64(libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)-(*deflate_state)(unsafe.Pointer(s)).Fblock_start), 0)
			(*deflate_state)(unsafe.Pointer(s)).Fblock_start = libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
			flush_pending(tls, (*deflate_state)(unsafe.Pointer(s)).Fstrm)
			if (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_out == uint32(0) {
				return int32(need_more)
			}
		}
		goto _1
	_1:
	}
	(*deflate_state)(unsafe.Pointer(s)).Finsert = uint32(0)
	if flush == int32(Z_FINISH) {
		if (*deflate_state)(unsafe.Pointer(s)).Fblock_start >= 0 {
			v3 = (*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr(libc.Uint32FromInt64((*deflate_state)(unsafe.Pointer(s)).Fblock_start))
		} else {
			v3 = libc.UintptrFromInt32(Z_NULL)
		}
		_tr_flush_block(tls, s, v3, libc.Uint64FromInt64(libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)-(*deflate_state)(unsafe.Pointer(s)).Fblock_start), int32(1))
		(*deflate_state)(unsafe.Pointer(s)).Fblock_start = libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
		flush_pending(tls, (*deflate_state)(unsafe.Pointer(s)).Fstrm)
		if (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_out == uint32(0) {
			return int32(finish_started)
		}
		return int32(finish_done)
	}
	if (*deflate_state)(unsafe.Pointer(s)).Flast_lit != 0 {
		if (*deflate_state)(unsafe.Pointer(s)).Fblock_start >= 0 {
			v3 = (*deflate_state)(unsafe.Pointer(s)).Fwindow + uintptr(libc.Uint32FromInt64((*deflate_state)(unsafe.Pointer(s)).Fblock_start))
		} else {
			v3 = libc.UintptrFromInt32(Z_NULL)
		}
		_tr_flush_block(tls, s, v3, libc.Uint64FromInt64(libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)-(*deflate_state)(unsafe.Pointer(s)).Fblock_start), 0)
		(*deflate_state)(unsafe.Pointer(s)).Fblock_start = libc.Int64FromUint32((*deflate_state)(unsafe.Pointer(s)).Fstrstart)
		flush_pending(tls, (*deflate_state)(unsafe.Pointer(s)).Fstrm)
		if (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Favail_out == uint32(0) {
			return int32(need_more)
		}
	}
	return int32(block_done)
}

const DIST_CODE_LEN = 512
const END_BLOCK = 256
const MAX_BL_BITS = 7
const PRESET_DICT2 = 0x20
const REPZ_11_138 = 18
const REPZ_3_10 = 17
const REP_3_6 = 16
const SMALLEST = 1

type static_tree_desc = struct {
	Fstatic_tree uintptr
	Fextra_bits  uintptr
	Fextra_base  int32
	Felems       int32
	Fmax_length  int32
}

type static_tree_desc_s = static_tree_desc

/* ===========================================================================
 * Constants
 */

/* Bit length codes must not exceed MAX_BL_BITS bits */

/* end of block literal code */

/* repeat previous bit length 3-6 times (2 bits of repeat count) */

/* repeat a zero length 3-10 times  (3 bits of repeat count) */

/* repeat a zero length 11-138 times  (7 bits of repeat count) */
var extra_lbits = [29]int32{
	8:  int32(1),
	9:  int32(1),
	10: int32(1),
	11: int32(1),
	12: int32(2),
	13: int32(2),
	14: int32(2),
	15: int32(2),
	16: int32(3),
	17: int32(3),
	18: int32(3),
	19: int32(3),
	20: int32(4),
	21: int32(4),
	22: int32(4),
	23: int32(4),
	24: int32(5),
	25: int32(5),
	26: int32(5),
	27: int32(5),
}

var extra_dbits = [30]int32{
	4:  int32(1),
	5:  int32(1),
	6:  int32(2),
	7:  int32(2),
	8:  int32(3),
	9:  int32(3),
	10: int32(4),
	11: int32(4),
	12: int32(5),
	13: int32(5),
	14: int32(6),
	15: int32(6),
	16: int32(7),
	17: int32(7),
	18: int32(8),
	19: int32(8),
	20: int32(9),
	21: int32(9),
	22: int32(10),
	23: int32(10),
	24: int32(11),
	25: int32(11),
	26: int32(12),
	27: int32(12),
	28: int32(13),
	29: int32(13),
}

var extra_blbits = [19]int32{
	16: int32(2),
	17: int32(3),
	18: int32(7),
}

var bl_order = [19]uch{
	0:  uint8(16),
	1:  uint8(17),
	2:  uint8(18),
	4:  uint8(8),
	5:  uint8(7),
	6:  uint8(9),
	7:  uint8(6),
	8:  uint8(10),
	9:  uint8(5),
	10: uint8(11),
	11: uint8(4),
	12: uint8(12),
	13: uint8(3),
	14: uint8(13),
	15: uint8(2),
	16: uint8(14),
	17: uint8(1),
	18: uint8(15),
}
var static_ltree = [288]ct_data{
	0: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xc})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	1: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x8c})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	2: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x4c})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	3: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xcc})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	4: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x2c})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	5: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xac})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	6: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x6c})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	7: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xec})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	8: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1c})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	9: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x9c})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	10: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x5c})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	11: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xdc})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	12: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x3c})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	13: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xbc})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	14: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x7c})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	15: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xfc})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	16: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x2})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	17: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x82})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	18: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x42})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	19: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xc2})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	20: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x22})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	21: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xa2})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	22: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x62})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	23: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xe2})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	24: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x12})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	25: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x92})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	26: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x52})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	27: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xd2})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	28: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x32})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	29: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xb2})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	30: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x72})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	31: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xf2})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	32: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xa})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	33: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x8a})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	34: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x4a})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	35: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xca})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	36: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x2a})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	37: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xaa})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	38: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x6a})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	39: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xea})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	40: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1a})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	41: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x9a})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	42: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x5a})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	43: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xda})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	44: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x3a})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	45: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xba})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	46: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x7a})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	47: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xfa})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	48: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x6})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	49: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x86})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	50: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x46})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	51: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xc6})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	52: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x26})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	53: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xa6})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	54: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x66})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	55: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xe6})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	56: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x16})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	57: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x96})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	58: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x56})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	59: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xd6})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	60: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x36})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	61: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xb6})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	62: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x76})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	63: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xf6})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	64: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xe})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	65: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x8e})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	66: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x4e})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	67: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xce})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	68: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x2e})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	69: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xae})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	70: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x6e})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	71: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xee})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	72: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1e})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	73: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x9e})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	74: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x5e})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	75: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xde})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	76: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x3e})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	77: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xbe})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	78: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x7e})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	79: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xfe})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	80: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	81: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x81})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	82: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x41})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	83: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xc1})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	84: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x21})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	85: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xa1})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	86: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x61})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	87: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xe1})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	88: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x11})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	89: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x91})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	90: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x51})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	91: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xd1})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	92: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x31})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	93: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xb1})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	94: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x71})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	95: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xf1})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	96: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	97: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x89})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	98: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x49})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	99: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xc9})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	100: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x29})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	101: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xa9})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	102: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x69})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	103: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xe9})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	104: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x19})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	105: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x99})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	106: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x59})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	107: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xd9})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	108: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x39})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	109: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xb9})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	110: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x79})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	111: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xf9})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	112: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	113: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x85})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	114: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x45})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	115: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xc5})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	116: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x25})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	117: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xa5})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	118: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x65})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	119: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xe5})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	120: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x15})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	121: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x95})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	122: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x55})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	123: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xd5})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	124: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x35})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	125: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xb5})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	126: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x75})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	127: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xf5})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	128: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xd})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	129: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x8d})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	130: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x4d})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	131: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xcd})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	132: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x2d})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	133: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xad})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	134: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x6d})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	135: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xed})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	136: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1d})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	137: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x9d})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	138: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x5d})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	139: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xdd})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	140: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x3d})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	141: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xbd})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	142: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x7d})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	143: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xfd})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	144: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x13})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	145: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x113})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	146: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x93})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	147: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x193})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	148: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x53})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	149: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x153})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	150: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xd3})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	151: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1d3})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	152: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x33})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	153: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x133})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	154: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xb3})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	155: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1b3})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	156: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x73})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	157: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x173})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	158: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xf3})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	159: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1f3})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	160: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xb})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	161: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x10b})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	162: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x8b})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	163: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x18b})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	164: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x4b})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	165: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x14b})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	166: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xcb})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	167: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1cb})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	168: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x2b})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	169: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x12b})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	170: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xab})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	171: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1ab})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	172: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x6b})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	173: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x16b})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	174: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xeb})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	175: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1eb})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	176: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1b})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	177: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x11b})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	178: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x9b})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	179: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x19b})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	180: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x5b})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	181: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x15b})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	182: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xdb})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	183: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1db})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	184: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x3b})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	185: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x13b})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	186: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xbb})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	187: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1bb})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	188: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x7b})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	189: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x17b})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	190: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xfb})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	191: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1fb})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	192: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	193: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x107})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	194: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x87})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	195: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x187})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	196: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x47})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	197: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x147})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	198: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xc7})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	199: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1c7})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	200: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x27})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	201: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x127})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	202: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xa7})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	203: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1a7})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	204: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x67})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	205: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x167})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	206: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xe7})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	207: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1e7})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	208: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x17})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	209: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x117})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	210: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x97})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	211: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x197})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	212: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x57})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	213: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x157})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	214: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xd7})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	215: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1d7})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	216: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x37})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	217: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x137})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	218: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xb7})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	219: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1b7})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	220: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x77})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	221: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x177})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	222: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xf7})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	223: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1f7})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	224: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xf})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	225: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x10f})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	226: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x8f})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	227: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x18f})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	228: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x4f})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	229: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x14f})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	230: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xcf})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	231: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1cf})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	232: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x2f})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	233: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x12f})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	234: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xaf})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	235: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1af})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	236: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x6f})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	237: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x16f})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	238: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xef})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	239: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1ef})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	240: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1f})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	241: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x11f})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	242: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x9f})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	243: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x19f})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	244: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x5f})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	245: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x15f})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	246: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xdf})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	247: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1df})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	248: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x3f})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	249: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x13f})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	250: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xbf})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	251: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1bf})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	252: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x7f})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	253: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x17f})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	254: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xff})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	255: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1ff})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
	},
	256: {
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	257: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x40})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	258: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x20})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	259: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x60})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	260: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x10})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	261: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x50})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	262: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x30})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	263: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x70})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	264: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	265: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x48})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	266: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x28})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	267: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x68})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	268: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x18})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	269: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x58})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	270: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x38})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	271: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x78})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	272: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x4})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	273: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x44})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	274: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x24})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	275: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x64})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	276: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x14})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	277: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x54})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	278: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x34})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	279: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x74})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
	},
	280: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x3})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	281: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x83})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	282: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x43})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	283: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xc3})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	284: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x23})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	285: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xa3})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	286: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x63})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
	287: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xe3})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
	},
}
var static_dtree = [30]ct_data{
	0: {
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	1: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x10})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	2: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x8})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	3: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x18})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	4: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x4})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	5: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x14})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	6: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xc})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	7: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1c})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	8: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x2})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	9: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x12})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	10: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xa})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	11: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1a})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	12: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x6})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	13: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x16})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	14: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xe})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	15: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1e})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	16: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	17: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x11})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	18: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x9})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	19: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x19})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	20: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	21: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x15})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	22: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xd})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	23: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1d})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	24: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x3})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	25: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x13})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	26: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0xb})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	27: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x1b})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	28: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x7})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
	29: {
		Ffc: *(*struct {
			Fcode [0]ush
			Ffreq ush
		})(unsafe.Pointer(&[1]uint16{0x17})),
		Fdl: *(*struct {
			Flen1 [0]ush
			Fdad  ush
		})(unsafe.Pointer(&[1]uint16{0x5})),
	},
}
var base_length = [29]int32{
	1:  int32(1),
	2:  int32(2),
	3:  int32(3),
	4:  int32(4),
	5:  int32(5),
	6:  int32(6),
	7:  int32(7),
	8:  int32(8),
	9:  int32(10),
	10: int32(12),
	11: int32(14),
	12: int32(16),
	13: int32(20),
	14: int32(24),
	15: int32(28),
	16: int32(32),
	17: int32(40),
	18: int32(48),
	19: int32(56),
	20: int32(64),
	21: int32(80),
	22: int32(96),
	23: int32(112),
	24: int32(128),
	25: int32(160),
	26: int32(192),
	27: int32(224),
}
var base_dist = [30]int32{
	1:  int32(1),
	2:  int32(2),
	3:  int32(3),
	4:  int32(4),
	5:  int32(6),
	6:  int32(8),
	7:  int32(12),
	8:  int32(16),
	9:  int32(24),
	10: int32(32),
	11: int32(48),
	12: int32(64),
	13: int32(96),
	14: int32(128),
	15: int32(192),
	16: int32(256),
	17: int32(384),
	18: int32(512),
	19: int32(768),
	20: int32(1024),
	21: int32(1536),
	22: int32(2048),
	23: int32(3072),
	24: int32(4096),
	25: int32(6144),
	26: int32(8192),
	27: int32(12288),
	28: int32(16384),
	29: int32(24576),
}

var static_l_desc = static_tree_desc{
	Fstatic_tree: uintptr(unsafe.Pointer(&static_ltree)),
	Fextra_bits:  uintptr(unsafe.Pointer(&extra_lbits)),
	Fextra_base:  libc.Int32FromInt32(LITERALS) + libc.Int32FromInt32(1),
	Felems:       libc.Int32FromInt32(LITERALS) + libc.Int32FromInt32(1) + libc.Int32FromInt32(LENGTH_CODES),
	Fmax_length:  int32(MAX_BITS),
}

var static_d_desc = static_tree_desc{
	Fstatic_tree: uintptr(unsafe.Pointer(&static_dtree)),
	Fextra_bits:  uintptr(unsafe.Pointer(&extra_dbits)),
	Felems:       int32(D_CODES),
	Fmax_length:  int32(MAX_BITS),
}

var static_bl_desc = static_tree_desc{
	Fextra_bits: uintptr(unsafe.Pointer(&extra_blbits)),
	Felems:      int32(BL_CODES),
	Fmax_length: int32(MAX_BL_BITS),
}

/* Send a code of the given tree. c and tree must not have side effects */

/* ===========================================================================
 * Output a short LSB first on the stream.
 * IN assertion: there is enough room in pendingBuf.
 */

/* ===========================================================================
 * Send a value on a given number of bits.
 * IN assertion: length <= 16 and value fits in length bits.
 */

/* the arguments must not have side effects */

// C documentation
//
//	/* ===========================================================================
//	 * Initialize the various 'constant' tables.
//	 */
func tr_static_init(tls *libc.TLS) {
}

/* ===========================================================================
 * Genererate the file trees.h describing the static trees.
 */

// C documentation
//
//	/* ===========================================================================
//	 * Initialize the tree data structures for a new zlib stream.
//	 */
func _tr_init(tls *libc.TLS, s uintptr) {
	tr_static_init(tls)
	(*deflate_state)(unsafe.Pointer(s)).Fl_desc.Fdyn_tree = s + 212
	(*deflate_state)(unsafe.Pointer(s)).Fl_desc.Fstat_desc = uintptr(unsafe.Pointer(&static_l_desc))
	(*deflate_state)(unsafe.Pointer(s)).Fd_desc.Fdyn_tree = s + 2504
	(*deflate_state)(unsafe.Pointer(s)).Fd_desc.Fstat_desc = uintptr(unsafe.Pointer(&static_d_desc))
	(*deflate_state)(unsafe.Pointer(s)).Fbl_desc.Fdyn_tree = s + 2748
	(*deflate_state)(unsafe.Pointer(s)).Fbl_desc.Fstat_desc = uintptr(unsafe.Pointer(&static_bl_desc))
	(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = uint16(0)
	(*deflate_state)(unsafe.Pointer(s)).Fbi_valid = 0
	/* Initialize the first block of the first file: */
	init_block(tls, s)
}

// C documentation
//
//	/* ===========================================================================
//	 * Initialize a new block.
//	 */
func init_block(tls *libc.TLS, s uintptr) {
	var n int32
	var v4 ulg
	var v5 uInt
	_, _, _ = n, v4, v5 /* iterates over tree elements */
	/* Initialize the trees. */
	n = 0
	for {
		if !(n < libc.Int32FromInt32(LITERALS)+libc.Int32FromInt32(1)+libc.Int32FromInt32(LENGTH_CODES)) {
			break
		}
		*(*ush)(unsafe.Pointer(s + 212 + uintptr(n)*4)) = uint16(0)
		goto _1
	_1:
		;
		n = n + 1
	}
	n = 0
	for {
		if !(n < int32(D_CODES)) {
			break
		}
		*(*ush)(unsafe.Pointer(s + 2504 + uintptr(n)*4)) = uint16(0)
		goto _2
	_2:
		;
		n = n + 1
	}
	n = 0
	for {
		if !(n < int32(BL_CODES)) {
			break
		}
		*(*ush)(unsafe.Pointer(s + 2748 + uintptr(n)*4)) = uint16(0)
		goto _3
	_3:
		;
		n = n + 1
	}
	*(*ush)(unsafe.Pointer(s + 212 + 256*4)) = uint16(1)
	v4 = libc.Uint64FromInt64(0)
	(*deflate_state)(unsafe.Pointer(s)).Fstatic_len = v4
	(*deflate_state)(unsafe.Pointer(s)).Fopt_len = v4
	v5 = libc.Uint32FromInt32(0)
	(*deflate_state)(unsafe.Pointer(s)).Fmatches = v5
	(*deflate_state)(unsafe.Pointer(s)).Flast_lit = v5
}

/* Index within the heap array of least frequent node in the Huffman tree */

/* ===========================================================================
 * Remove the smallest element from the heap and recreate the heap with
 * one less element. Updates heap and heap_len.
 */

/* ===========================================================================
 * Compares to subtrees, using the tree depth as tie breaker when
 * the subtrees have equal frequency. This minimizes the worst case length.
 */

// C documentation
//
//	/* ===========================================================================
//	 * Restore the heap property by moving down the tree starting at node k,
//	 * exchanging a node with the smallest of its two sons if necessary, stopping
//	 * when the heap property is re-established (each father smaller than its
//	 * two sons).
//	 */
func pqdownheap(tls *libc.TLS, s uintptr, tree uintptr, k int32) {
	/* node to move down */
	var j, v int32
	_, _ = j, v
	v = *(*int32)(__ccgo_ptr(s + 3008 + uintptr(k)*4))
	j = k << int32(1) /* left son of k */
	for j <= (*deflate_state)(unsafe.Pointer(s)).Fheap_len {
		/* Set j to the smallest of the two sons: */
		if j < (*deflate_state)(unsafe.Pointer(s)).Fheap_len && (libc.Int32FromUint16(*(*ush)(unsafe.Pointer(tree + uintptr(*(*int32)(__ccgo_ptr(s + 3008 + uintptr(j+int32(1))*4)))*4))) < libc.Int32FromUint16(*(*ush)(unsafe.Pointer(tree + uintptr(*(*int32)(__ccgo_ptr(s + 3008 + uintptr(j)*4)))*4))) || libc.Int32FromUint16(*(*ush)(unsafe.Pointer(tree + uintptr(*(*int32)(__ccgo_ptr(s + 3008 + uintptr(j+int32(1))*4)))*4))) == libc.Int32FromUint16(*(*ush)(unsafe.Pointer(tree + uintptr(*(*int32)(__ccgo_ptr(s + 3008 + uintptr(j)*4)))*4))) && libc.Int32FromUint8(*(*uch)(__ccgo_ptr(s + 5308 + uintptr(*(*int32)(__ccgo_ptr(s + 3008 + uintptr(j+int32(1))*4)))))) <= libc.Int32FromUint8(*(*uch)(__ccgo_ptr(s + 5308 + uintptr(*(*int32)(__ccgo_ptr(s + 3008 + uintptr(j)*4))))))) {
			j = j + 1
		}
		/* Exit if v is smaller than both sons */
		if libc.Int32FromUint16(*(*ush)(unsafe.Pointer(tree + uintptr(v)*4))) < libc.Int32FromUint16(*(*ush)(unsafe.Pointer(tree + uintptr(*(*int32)(__ccgo_ptr(s + 3008 + uintptr(j)*4)))*4))) || libc.Int32FromUint16(*(*ush)(unsafe.Pointer(tree + uintptr(v)*4))) == libc.Int32FromUint16(*(*ush)(unsafe.Pointer(tree + uintptr(*(*int32)(__ccgo_ptr(s + 3008 + uintptr(j)*4)))*4))) && libc.Int32FromUint8(*(*uch)(__ccgo_ptr(s + 5308 + uintptr(v)))) <= libc.Int32FromUint8(*(*uch)(__ccgo_ptr(s + 5308 + uintptr(*(*int32)(__ccgo_ptr(s + 3008 + uintptr(j)*4)))))) {
			break
		}
		/* Exchange v with the smallest son */
		*(*int32)(__ccgo_ptr(s + 3008 + uintptr(k)*4)) = *(*int32)(__ccgo_ptr(s + 3008 + uintptr(j)*4))
		k = j
		/* And continue down the tree, setting j to the left son of k */
		j = j << int32(1)
	}
	*(*int32)(__ccgo_ptr(s + 3008 + uintptr(k)*4)) = v
}

// C documentation
//
//	/* ===========================================================================
//	 * Compute the optimal bit lengths for a tree and update the total bit length
//	 * for the current block.
//	 * IN assertion: the fields freq and dad are set, heap[heap_max] and
//	 *    above are the tree nodes sorted by increasing frequency.
//	 * OUT assertions: the field len is set to the optimal bit length, the
//	 *     array bl_count contains the frequencies for each bit length.
//	 *     The length opt_len is updated; static_len is also updated if stree is
//	 *     not null.
//	 */
func gen_bitlen(tls *libc.TLS, s uintptr, desc uintptr) {
	/* the tree descriptor */
	var base, bits, h, m, max_code, max_length, n, overflow, xbits, v5 int32
	var extra, stree, tree, v3 uintptr
	var f ush
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = base, bits, extra, f, h, m, max_code, max_length, n, overflow, stree, tree, xbits, v3, v5
	tree = (*tree_desc)(unsafe.Pointer(desc)).Fdyn_tree
	max_code = (*tree_desc)(unsafe.Pointer(desc)).Fmax_code
	stree = (*static_tree_desc)(unsafe.Pointer((*tree_desc)(unsafe.Pointer(desc)).Fstat_desc)).Fstatic_tree
	extra = (*static_tree_desc)(unsafe.Pointer((*tree_desc)(unsafe.Pointer(desc)).Fstat_desc)).Fextra_bits
	base = (*static_tree_desc)(unsafe.Pointer((*tree_desc)(unsafe.Pointer(desc)).Fstat_desc)).Fextra_base
	max_length = (*static_tree_desc)(unsafe.Pointer((*tree_desc)(unsafe.Pointer(desc)).Fstat_desc)).Fmax_length /* frequency */
	overflow = 0                                                                                                /* number of elements with bit length too large */
	bits = 0
	for {
		if !(bits <= int32(MAX_BITS)) {
			break
		}
		*(*ush)(__ccgo_ptr(s + 2976 + uintptr(bits)*2)) = uint16(0)
		goto _1
	_1:
		;
		bits = bits + 1
	}
	/* In a first pass, compute the optimal bit lengths (which may
	 * overflow in the case of the bit length tree).
	 */
	*(*ush)(unsafe.Pointer(tree + uintptr(*(*int32)(__ccgo_ptr(s + 3008 + uintptr((*deflate_state)(unsafe.Pointer(s)).Fheap_max)*4)))*4 + 2)) = uint16(0) /* root of the heap */
	h = (*deflate_state)(unsafe.Pointer(s)).Fheap_max + int32(1)
	for {
		if !(h < libc.Int32FromInt32(2)*(libc.Int32FromInt32(LITERALS)+libc.Int32FromInt32(1)+libc.Int32FromInt32(LENGTH_CODES))+libc.Int32FromInt32(1)) {
			break
		}
		n = *(*int32)(__ccgo_ptr(s + 3008 + uintptr(h)*4))
		bits = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(tree + uintptr(*(*ush)(unsafe.Pointer(tree + uintptr(n)*4 + 2)))*4 + 2))) + int32(1)
		if bits > max_length {
			bits = max_length
			overflow = overflow + 1
		}
		*(*ush)(unsafe.Pointer(tree + uintptr(n)*4 + 2)) = libc.Uint16FromInt32(bits)
		/* We overwrite tree[n].Dad which is no longer needed */
		if n > max_code {
			goto _2
		} /* not a leaf node */
		*(*ush)(__ccgo_ptr(s + 2976 + uintptr(bits)*2)) = *(*ush)(__ccgo_ptr(s + 2976 + uintptr(bits)*2)) + 1
		xbits = 0
		if n >= base {
			xbits = *(*intf)(__ccgo_ptr(extra + uintptr(n-base)*4))
		}
		f = *(*ush)(unsafe.Pointer(tree + uintptr(n)*4))
		*(*ulg)(__ccgo_ptr(s + 5912)) += uint64(f) * uint64(libc.Uint32FromInt32(bits+xbits))
		if stree != 0 {
			*(*ulg)(__ccgo_ptr(s + 5920)) += uint64(f) * uint64(libc.Uint32FromInt32(libc.Int32FromUint16(*(*ush)(unsafe.Pointer(stree + uintptr(n)*4 + 2)))+xbits))
		}
		goto _2
	_2:
		;
		h = h + 1
	}
	if overflow == 0 {
		return
	}
	/* This happens for example on obj2 and pic of the Calgary corpus */
	/* Find the first bit length which could increase: */
	for cond := true; cond; cond = overflow > 0 {
		bits = max_length - int32(1)
		for libc.Int32FromUint16(*(*ush)(__ccgo_ptr(s + 2976 + uintptr(bits)*2))) == 0 {
			bits = bits - 1
		}
		*(*ush)(__ccgo_ptr(s + 2976 + uintptr(bits)*2)) = *(*ush)(__ccgo_ptr(s + 2976 + uintptr(bits)*2)) - 1 /* move one leaf down the tree */
		v3 = s + 2976 + uintptr(bits+int32(1))*2
		*(*ush)(unsafe.Pointer(v3)) = ush(int32(*(*ush)(unsafe.Pointer(v3))) + libc.Int32FromInt32(2)) /* move one overflow item as its brother */
		*(*ush)(__ccgo_ptr(s + 2976 + uintptr(max_length)*2)) = *(*ush)(__ccgo_ptr(s + 2976 + uintptr(max_length)*2)) - 1
		/* The brother of the overflow item also moves one step up,
		 * but this does not affect bl_count[max_length]
		 */
		overflow = overflow - int32(2)
	}
	/* Now recompute all bit lengths, scanning in increasing frequency.
	 * h is still equal to HEAP_SIZE. (It is simpler to reconstruct all
	 * lengths instead of fixing only the wrong ones. This idea is taken
	 * from 'ar' written by Haruhiko Okumura.)
	 */
	bits = max_length
	for {
		if !(bits != 0) {
			break
		}
		n = libc.Int32FromUint16(*(*ush)(__ccgo_ptr(s + 2976 + uintptr(bits)*2)))
		for n != 0 {
			h = h - 1
			v5 = h
			m = *(*int32)(__ccgo_ptr(s + 3008 + uintptr(v5)*4))
			if m > max_code {
				continue
			}
			if uint32(*(*ush)(unsafe.Pointer(tree + uintptr(m)*4 + 2))) != libc.Uint32FromInt32(bits) {
				*(*ulg)(__ccgo_ptr(s + 5912)) += (libc.Uint64FromInt32(bits) - uint64(*(*ush)(unsafe.Pointer(tree + uintptr(m)*4 + 2)))) * uint64(*(*ush)(unsafe.Pointer(tree + uintptr(m)*4)))
				*(*ush)(unsafe.Pointer(tree + uintptr(m)*4 + 2)) = libc.Uint16FromInt32(bits)
			}
			n = n - 1
		}
		goto _4
	_4:
		;
		bits = bits - 1
	}
}

// C documentation
//
//	/* ===========================================================================
//	 * Generate the codes for a given tree and bit counts (which need not be
//	 * optimal).
//	 * IN assertion: the array bl_count contains the bit length statistics for
//	 * the given tree and the field len is set for all tree elements.
//	 * OUT assertion: the field code is set for all tree elements of non
//	 *     zero code length.
//	 */
func gen_codes(tls *libc.TLS, tree uintptr, max_code int32, bl_count uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32) /* number of codes at each bit length */
	var bits, len1, n int32
	var code uint32
	var v3 ush
	var v4 uintptr
	var _ /* next_code at bp+0 */ [16]ush
	_, _, _, _, _, _ = bits, code, len1, n, v3, v4 /* next code value for each bit length */
	code = uint32(0)                               /* code index */
	/* The distribution counts are first used to generate the code values
	 * without bit reversal.
	 */
	bits = int32(1)
	for {
		if !(bits <= int32(MAX_BITS)) {
			break
		}
		code = (code + uint32(*(*ushf)(__ccgo_ptr(bl_count + uintptr(bits-int32(1))*2)))) << int32(1)
		(*(*[16]ush)(__ccgo_ptr(bp)))[bits] = uint16(code)
		goto _1
	_1:
		;
		bits = bits + 1
	}
	/* Check that the bit counts in bl_count are consistent. The last code
	 * must be all ones.
	 */
	n = 0
	for {
		if !(n <= max_code) {
			break
		}
		len1 = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(tree + uintptr(n)*4 + 2)))
		if len1 == 0 {
			goto _2
		}
		/* Now reverse the bits */
		v4 = bp + uintptr(len1)*2
		v3 = *(*ush)(unsafe.Pointer(v4))
		*(*ush)(unsafe.Pointer(v4)) = *(*ush)(unsafe.Pointer(v4)) + 1
		*(*ush)(unsafe.Pointer(tree + uintptr(n)*4)) = uint16(bi_reverse(tls, uint32(v3), len1))
		goto _2
	_2:
		;
		n = n + 1
	}
}

// C documentation
//
//	/* ===========================================================================
//	 * Construct one Huffman tree and assigns the code bit strings and lengths.
//	 * Update the total bit length for the current block.
//	 * IN assertion: the field freq is set for all tree elements.
//	 * OUT assertions: the fields len and code are set to the optimal bit length
//	 *     and corresponding code. The length opt_len is updated; static_len is
//	 *     also updated if stree is not null. The field max_code is set.
//	 */
func build_tree(tls *libc.TLS, s uintptr, desc uintptr) {
	/* the tree descriptor */
	var elems, m, max_code, n, node, v2, v4, v5, v6 int32
	var stree, tree, v3 uintptr
	var v18 ush
	_, _, _, _, _, _, _, _, _, _, _, _, _ = elems, m, max_code, n, node, stree, tree, v18, v2, v3, v4, v5, v6
	tree = (*tree_desc)(unsafe.Pointer(desc)).Fdyn_tree
	stree = (*static_tree_desc)(unsafe.Pointer((*tree_desc)(unsafe.Pointer(desc)).Fstat_desc)).Fstatic_tree
	elems = (*static_tree_desc)(unsafe.Pointer((*tree_desc)(unsafe.Pointer(desc)).Fstat_desc)).Felems /* iterate over heap elements */
	max_code = -int32(1)                                                                              /* new node being created */
	/* Construct the initial heap, with least frequent element in
	 * heap[SMALLEST]. The sons of heap[n] are heap[2*n] and heap[2*n+1].
	 * heap[0] is not used.
	 */
	(*deflate_state)(unsafe.Pointer(s)).Fheap_len = 0 /* new node being created */
	/* Construct the initial heap, with least frequent element in
	 * heap[SMALLEST]. The sons of heap[n] are heap[2*n] and heap[2*n+1].
	 * heap[0] is not used.
	 */
	(*deflate_state)(unsafe.Pointer(s)).Fheap_max = libc.Int32FromInt32(2)*(libc.Int32FromInt32(LITERALS)+libc.Int32FromInt32(1)+libc.Int32FromInt32(LENGTH_CODES)) + libc.Int32FromInt32(1)
	n = 0
	for {
		if !(n < elems) {
			break
		}
		if libc.Int32FromUint16(*(*ush)(unsafe.Pointer(tree + uintptr(n)*4))) != 0 {
			v3 = s + 5300
			*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
			v2 = *(*int32)(unsafe.Pointer(v3))
			v4 = n
			max_code = v4
			*(*int32)(__ccgo_ptr(s + 3008 + uintptr(v2)*4)) = v4
			*(*uch)(__ccgo_ptr(s + 5308 + uintptr(n))) = uint8(0)
		} else {
			*(*ush)(unsafe.Pointer(tree + uintptr(n)*4 + 2)) = uint16(0)
		}
		goto _1
	_1:
		;
		n = n + 1
	}
	/* The pkzip format requires that at least one distance code exists,
	 * and that at least one bit should be sent even if there is only one
	 * possible code. So to avoid special checks later on we force at least
	 * two codes of non zero frequency.
	 */
	for (*deflate_state)(unsafe.Pointer(s)).Fheap_len < int32(2) {
		if max_code < int32(2) {
			max_code = max_code + 1
			v5 = max_code
			v4 = v5
		} else {
			v4 = 0
		}
		v2 = v4
		v3 = s + 5300
		*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) + 1
		v6 = *(*int32)(unsafe.Pointer(v3))
		*(*int32)(__ccgo_ptr(s + 3008 + uintptr(v6)*4)) = v2
		node = v2
		*(*ush)(unsafe.Pointer(tree + uintptr(node)*4)) = uint16(1)
		*(*uch)(__ccgo_ptr(s + 5308 + uintptr(node))) = uint8(0)
		(*deflate_state)(unsafe.Pointer(s)).Fopt_len = (*deflate_state)(unsafe.Pointer(s)).Fopt_len - 1
		if stree != 0 {
			*(*ulg)(__ccgo_ptr(s + 5920)) -= uint64(*(*ush)(unsafe.Pointer(stree + uintptr(node)*4 + 2)))
		}
		/* node is 0 or 1 so it does not have extra bits */
	}
	(*tree_desc)(unsafe.Pointer(desc)).Fmax_code = max_code
	/* The elements heap[heap_len/2+1 .. heap_len] are leaves of the tree,
	 * establish sub-heaps of increasing lengths:
	 */
	n = (*deflate_state)(unsafe.Pointer(s)).Fheap_len / int32(2)
	for {
		if !(n >= int32(1)) {
			break
		}
		pqdownheap(tls, s, tree, n)
		goto _10
	_10:
		;
		n = n - 1
	}
	/* Construct the Huffman tree by repeatedly combining the least two
	 * frequent nodes.
	 */
	node = elems /* next internal node of the tree */
	for cond := true; cond; cond = (*deflate_state)(unsafe.Pointer(s)).Fheap_len >= int32(2) {
		n = *(*int32)(__ccgo_ptr(s + 3008 + 1*4))
		v3 = s + 5300
		v2 = *(*int32)(unsafe.Pointer(v3))
		*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) - 1
		*(*int32)(__ccgo_ptr(s + 3008 + 1*4)) = *(*int32)(__ccgo_ptr(s + 3008 + uintptr(v2)*4))
		pqdownheap(tls, s, tree, int32(SMALLEST)) /* n = node of least frequency */
		m = *(*int32)(__ccgo_ptr(s + 3008 + 1*4)) /* m = node of next least frequency */
		v3 = s + 5304
		*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) - 1
		v2 = *(*int32)(unsafe.Pointer(v3))
		*(*int32)(__ccgo_ptr(s + 3008 + uintptr(v2)*4)) = n /* keep the nodes sorted by frequency */
		v3 = s + 5304
		*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) - 1
		v2 = *(*int32)(unsafe.Pointer(v3))
		*(*int32)(__ccgo_ptr(s + 3008 + uintptr(v2)*4)) = m
		/* Create a new node father of n and m */
		*(*ush)(unsafe.Pointer(tree + uintptr(node)*4)) = libc.Uint16FromInt32(libc.Int32FromUint16(*(*ush)(unsafe.Pointer(tree + uintptr(n)*4))) + libc.Int32FromUint16(*(*ush)(unsafe.Pointer(tree + uintptr(m)*4))))
		if libc.Int32FromUint8(*(*uch)(__ccgo_ptr(s + 5308 + uintptr(n)))) >= libc.Int32FromUint8(*(*uch)(__ccgo_ptr(s + 5308 + uintptr(m)))) {
			v2 = libc.Int32FromUint8(*(*uch)(__ccgo_ptr(s + 5308 + uintptr(n))))
		} else {
			v2 = libc.Int32FromUint8(*(*uch)(__ccgo_ptr(s + 5308 + uintptr(m))))
		}
		*(*uch)(__ccgo_ptr(s + 5308 + uintptr(node))) = libc.Uint8FromInt32(v2 + libc.Int32FromInt32(1))
		v18 = libc.Uint16FromInt32(node)
		*(*ush)(unsafe.Pointer(tree + uintptr(m)*4 + 2)) = v18
		*(*ush)(unsafe.Pointer(tree + uintptr(n)*4 + 2)) = v18
		/* and insert the new node in the heap */
		v2 = node
		node = node + 1
		*(*int32)(__ccgo_ptr(s + 3008 + 1*4)) = v2
		pqdownheap(tls, s, tree, int32(SMALLEST))
	}
	v3 = s + 5304
	*(*int32)(unsafe.Pointer(v3)) = *(*int32)(unsafe.Pointer(v3)) - 1
	v2 = *(*int32)(unsafe.Pointer(v3))
	*(*int32)(__ccgo_ptr(s + 3008 + uintptr(v2)*4)) = *(*int32)(__ccgo_ptr(s + 3008 + 1*4))
	/* At this point, the fields freq and dad are set. We can now
	 * generate the bit lengths.
	 */
	gen_bitlen(tls, s, desc)
	/* The field len is now set, we can generate the bit codes */
	gen_codes(tls, tree, max_code, s+2976)
}

// C documentation
//
//	/* ===========================================================================
//	 * Scan a literal or distance tree to determine the frequencies of the codes
//	 * in the bit length tree.
//	 */
func scan_tree(tls *libc.TLS, s uintptr, tree uintptr, max_code int32) {
	/* and its largest code of non zero frequency */
	var count, curlen, max_count, min_count, n, nextlen, prevlen, v2 int32
	var v3 uintptr
	_, _, _, _, _, _, _, _, _ = count, curlen, max_count, min_count, n, nextlen, prevlen, v2, v3 /* iterates over all tree elements */
	prevlen = -int32(1)                                                                          /* length of current code */
	nextlen = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(tree + 2)))                            /* length of next code */
	count = 0                                                                                    /* repeat count of the current code */
	max_count = int32(7)                                                                         /* max repeat count */
	min_count = int32(4)                                                                         /* min repeat count */
	if nextlen == 0 {
		max_count = int32(138)
		min_count = libc.Int32FromInt32(3)
	}
	*(*ush)(unsafe.Pointer(tree + uintptr(max_code+int32(1))*4 + 2)) = libc.Uint16FromInt32(0xffff) /* guard */
	n = 0
	for {
		if !(n <= max_code) {
			break
		}
		curlen = nextlen
		nextlen = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(tree + uintptr(n+int32(1))*4 + 2)))
		count = count + 1
		v2 = count
		if v2 < max_count && curlen == nextlen {
			goto _1
		} else {
			if count < min_count {
				v3 = s + 2748 + uintptr(curlen)*4
				*(*ush)(unsafe.Pointer(v3)) = ush(int32(*(*ush)(unsafe.Pointer(v3))) + count)
			} else {
				if curlen != 0 {
					if curlen != prevlen {
						*(*ush)(unsafe.Pointer(s + 2748 + uintptr(curlen)*4)) = *(*ush)(unsafe.Pointer(s + 2748 + uintptr(curlen)*4)) + 1
					}
					*(*ush)(unsafe.Pointer(s + 2748 + 16*4)) = *(*ush)(unsafe.Pointer(s + 2748 + 16*4)) + 1
				} else {
					if count <= int32(10) {
						*(*ush)(unsafe.Pointer(s + 2748 + 17*4)) = *(*ush)(unsafe.Pointer(s + 2748 + 17*4)) + 1
					} else {
						*(*ush)(unsafe.Pointer(s + 2748 + 18*4)) = *(*ush)(unsafe.Pointer(s + 2748 + 18*4)) + 1
					}
				}
			}
		}
		count = 0
		prevlen = curlen
		if nextlen == 0 {
			max_count = int32(138)
			min_count = libc.Int32FromInt32(3)
		} else {
			if curlen == nextlen {
				max_count = int32(6)
				min_count = libc.Int32FromInt32(3)
			} else {
				max_count = int32(7)
				min_count = libc.Int32FromInt32(4)
			}
		}
		goto _1
	_1:
		;
		n = n + 1
	}
}

// C documentation
//
//	/* ===========================================================================
//	 * Send a literal or distance tree in compressed form, using the codes in
//	 * bl_tree.
//	 */
func send_tree(tls *libc.TLS, s uintptr, tree uintptr, max_code int32) {
	/* and its largest code of non zero frequency */
	var count, curlen, len1, len11, len2, len3, len4, len5, len6, len7, max_count, min_count, n, nextlen, prevlen, val, val1, val2, val3, val4, val5, val6, val7, v2 int32
	var v5 uintptr
	var v6 ulg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = count, curlen, len1, len11, len2, len3, len4, len5, len6, len7, max_count, min_count, n, nextlen, prevlen, val, val1, val2, val3, val4, val5, val6, val7, v2, v5, v6 /* iterates over all tree elements */
	prevlen = -int32(1)                                                                                                                                                                                                                                 /* length of current code */
	nextlen = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(tree + 2)))                                                                                                                                                                                   /* length of next code */
	count = 0                                                                                                                                                                                                                                           /* repeat count of the current code */
	max_count = int32(7)                                                                                                                                                                                                                                /* max repeat count */
	min_count = int32(4)                                                                                                                                                                                                                                /* min repeat count */
	/* tree[max_code+1].Len = -1; */ /* guard already set */
	if nextlen == 0 {
		max_count = int32(138)
		min_count = libc.Int32FromInt32(3)
	}
	n = 0
	for {
		if !(n <= max_code) {
			break
		}
		curlen = nextlen
		nextlen = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(tree + uintptr(n+int32(1))*4 + 2)))
		count = count + 1
		v2 = count
		if v2 < max_count && curlen == nextlen {
			goto _1
		} else {
			if count < min_count {
				for {
					len1 = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 2748 + uintptr(curlen)*4 + 2)))
					if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len1 {
						val = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 2748 + uintptr(curlen)*4)))
						v5 = s + 5936
						*(*ush)(unsafe.Pointer(v5)) = ush(int32(*(*ush)(unsafe.Pointer(v5))) | libc.Int32FromUint16(libc.Uint16FromInt32(val))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
						v5 = s + 40
						v6 = *(*ulg)(unsafe.Pointer(v5))
						*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
						*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v6))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
						v5 = s + 40
						v6 = *(*ulg)(unsafe.Pointer(v5))
						*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
						*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v6))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
						(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
						*(*int32)(__ccgo_ptr(s + 5940)) += len1 - int32(Buf_size)
					} else {
						v5 = s + 5936
						*(*ush)(unsafe.Pointer(v5)) = ush(int32(*(*ush)(unsafe.Pointer(v5))) | libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 2748 + uintptr(curlen)*4)))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
						*(*int32)(__ccgo_ptr(s + 5940)) += len1
					}
					goto _4
				_4:
					;
					count = count - 1
					v2 = count
					if !(v2 != 0) {
						break
					}
				}
			} else {
				if curlen != 0 {
					if curlen != prevlen {
						len11 = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 2748 + uintptr(curlen)*4 + 2)))
						if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len11 {
							val1 = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 2748 + uintptr(curlen)*4)))
							v5 = s + 5936
							*(*ush)(unsafe.Pointer(v5)) = ush(int32(*(*ush)(unsafe.Pointer(v5))) | libc.Int32FromUint16(libc.Uint16FromInt32(val1))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
							v5 = s + 40
							v6 = *(*ulg)(unsafe.Pointer(v5))
							*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
							*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v6))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
							v5 = s + 40
							v6 = *(*ulg)(unsafe.Pointer(v5))
							*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
							*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v6))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
							(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val1)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
							*(*int32)(__ccgo_ptr(s + 5940)) += len11 - int32(Buf_size)
						} else {
							v5 = s + 5936
							*(*ush)(unsafe.Pointer(v5)) = ush(int32(*(*ush)(unsafe.Pointer(v5))) | libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 2748 + uintptr(curlen)*4)))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
							*(*int32)(__ccgo_ptr(s + 5940)) += len11
						}
						count = count - 1
					}
					len2 = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 2748 + 16*4 + 2)))
					if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len2 {
						val2 = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 2748 + 16*4)))
						v5 = s + 5936
						*(*ush)(unsafe.Pointer(v5)) = ush(int32(*(*ush)(unsafe.Pointer(v5))) | libc.Int32FromUint16(libc.Uint16FromInt32(val2))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
						v5 = s + 40
						v6 = *(*ulg)(unsafe.Pointer(v5))
						*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
						*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v6))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
						v5 = s + 40
						v6 = *(*ulg)(unsafe.Pointer(v5))
						*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
						*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v6))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
						(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val2)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
						*(*int32)(__ccgo_ptr(s + 5940)) += len2 - int32(Buf_size)
					} else {
						v5 = s + 5936
						*(*ush)(unsafe.Pointer(v5)) = ush(int32(*(*ush)(unsafe.Pointer(v5))) | libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 2748 + 16*4)))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
						*(*int32)(__ccgo_ptr(s + 5940)) += len2
					}
					len3 = int32(2)
					if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len3 {
						val3 = count - int32(3)
						v5 = s + 5936
						*(*ush)(unsafe.Pointer(v5)) = ush(int32(*(*ush)(unsafe.Pointer(v5))) | libc.Int32FromUint16(libc.Uint16FromInt32(val3))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
						v5 = s + 40
						v6 = *(*ulg)(unsafe.Pointer(v5))
						*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
						*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v6))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
						v5 = s + 40
						v6 = *(*ulg)(unsafe.Pointer(v5))
						*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
						*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v6))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
						(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val3)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
						*(*int32)(__ccgo_ptr(s + 5940)) += len3 - int32(Buf_size)
					} else {
						v5 = s + 5936
						*(*ush)(unsafe.Pointer(v5)) = ush(int32(*(*ush)(unsafe.Pointer(v5))) | libc.Int32FromUint16(libc.Uint16FromInt32(count-libc.Int32FromInt32(3)))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
						*(*int32)(__ccgo_ptr(s + 5940)) += len3
					}
				} else {
					if count <= int32(10) {
						len4 = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 2748 + 17*4 + 2)))
						if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len4 {
							val4 = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 2748 + 17*4)))
							v5 = s + 5936
							*(*ush)(unsafe.Pointer(v5)) = ush(int32(*(*ush)(unsafe.Pointer(v5))) | libc.Int32FromUint16(libc.Uint16FromInt32(val4))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
							v5 = s + 40
							v6 = *(*ulg)(unsafe.Pointer(v5))
							*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
							*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v6))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
							v5 = s + 40
							v6 = *(*ulg)(unsafe.Pointer(v5))
							*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
							*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v6))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
							(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val4)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
							*(*int32)(__ccgo_ptr(s + 5940)) += len4 - int32(Buf_size)
						} else {
							v5 = s + 5936
							*(*ush)(unsafe.Pointer(v5)) = ush(int32(*(*ush)(unsafe.Pointer(v5))) | libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 2748 + 17*4)))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
							*(*int32)(__ccgo_ptr(s + 5940)) += len4
						}
						len5 = int32(3)
						if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len5 {
							val5 = count - int32(3)
							v5 = s + 5936
							*(*ush)(unsafe.Pointer(v5)) = ush(int32(*(*ush)(unsafe.Pointer(v5))) | libc.Int32FromUint16(libc.Uint16FromInt32(val5))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
							v5 = s + 40
							v6 = *(*ulg)(unsafe.Pointer(v5))
							*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
							*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v6))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
							v5 = s + 40
							v6 = *(*ulg)(unsafe.Pointer(v5))
							*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
							*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v6))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
							(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val5)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
							*(*int32)(__ccgo_ptr(s + 5940)) += len5 - int32(Buf_size)
						} else {
							v5 = s + 5936
							*(*ush)(unsafe.Pointer(v5)) = ush(int32(*(*ush)(unsafe.Pointer(v5))) | libc.Int32FromUint16(libc.Uint16FromInt32(count-libc.Int32FromInt32(3)))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
							*(*int32)(__ccgo_ptr(s + 5940)) += len5
						}
					} else {
						len6 = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 2748 + 18*4 + 2)))
						if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len6 {
							val6 = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 2748 + 18*4)))
							v5 = s + 5936
							*(*ush)(unsafe.Pointer(v5)) = ush(int32(*(*ush)(unsafe.Pointer(v5))) | libc.Int32FromUint16(libc.Uint16FromInt32(val6))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
							v5 = s + 40
							v6 = *(*ulg)(unsafe.Pointer(v5))
							*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
							*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v6))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
							v5 = s + 40
							v6 = *(*ulg)(unsafe.Pointer(v5))
							*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
							*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v6))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
							(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val6)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
							*(*int32)(__ccgo_ptr(s + 5940)) += len6 - int32(Buf_size)
						} else {
							v5 = s + 5936
							*(*ush)(unsafe.Pointer(v5)) = ush(int32(*(*ush)(unsafe.Pointer(v5))) | libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 2748 + 18*4)))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
							*(*int32)(__ccgo_ptr(s + 5940)) += len6
						}
						len7 = int32(7)
						if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len7 {
							val7 = count - int32(11)
							v5 = s + 5936
							*(*ush)(unsafe.Pointer(v5)) = ush(int32(*(*ush)(unsafe.Pointer(v5))) | libc.Int32FromUint16(libc.Uint16FromInt32(val7))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
							v5 = s + 40
							v6 = *(*ulg)(unsafe.Pointer(v5))
							*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
							*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v6))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
							v5 = s + 40
							v6 = *(*ulg)(unsafe.Pointer(v5))
							*(*ulg)(unsafe.Pointer(v5)) = *(*ulg)(unsafe.Pointer(v5)) + 1
							*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v6))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
							(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val7)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
							*(*int32)(__ccgo_ptr(s + 5940)) += len7 - int32(Buf_size)
						} else {
							v5 = s + 5936
							*(*ush)(unsafe.Pointer(v5)) = ush(int32(*(*ush)(unsafe.Pointer(v5))) | libc.Int32FromUint16(libc.Uint16FromInt32(count-libc.Int32FromInt32(11)))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
							*(*int32)(__ccgo_ptr(s + 5940)) += len7
						}
					}
				}
			}
		}
		count = 0
		prevlen = curlen
		if nextlen == 0 {
			max_count = int32(138)
			min_count = libc.Int32FromInt32(3)
		} else {
			if curlen == nextlen {
				max_count = int32(6)
				min_count = libc.Int32FromInt32(3)
			} else {
				max_count = int32(7)
				min_count = libc.Int32FromInt32(4)
			}
		}
		goto _1
	_1:
		;
		n = n + 1
	}
}

// C documentation
//
//	/* ===========================================================================
//	 * Construct the Huffman tree for the bit lengths and return the index in
//	 * bl_order of the last bit length code to send.
//	 */
func build_bl_tree(tls *libc.TLS, s uintptr) (r int32) {
	var max_blindex int32
	_ = max_blindex /* index of last bit length code of non zero freq */
	/* Determine the bit length frequencies for literal and distance trees */
	scan_tree(tls, s, s+212, (*deflate_state)(unsafe.Pointer(s)).Fl_desc.Fmax_code)
	scan_tree(tls, s, s+2504, (*deflate_state)(unsafe.Pointer(s)).Fd_desc.Fmax_code)
	/* Build the bit length tree: */
	build_tree(tls, s, s+2952)
	/* opt_len now includes the length of the tree representations, except
	 * the lengths of the bit lengths codes and the 5+5+4 bits for the counts.
	 */
	/* Determine the number of bit length codes to send. The pkzip format
	 * requires that at least 4 bit length codes be sent. (appnote.txt says
	 * 3 but the actual value used is 4.)
	 */
	max_blindex = libc.Int32FromInt32(BL_CODES) - libc.Int32FromInt32(1)
	for {
		if !(max_blindex >= int32(3)) {
			break
		}
		if libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 2748 + uintptr(bl_order[max_blindex])*4 + 2))) != 0 {
			break
		}
		goto _1
	_1:
		;
		max_blindex = max_blindex - 1
	}
	/* Update opt_len to include the bit length tree and counts */
	*(*ulg)(__ccgo_ptr(s + 5912)) += uint64(3)*(libc.Uint64FromInt32(max_blindex)+uint64(1)) + uint64(5) + uint64(5) + uint64(4)
	return max_blindex
}

// C documentation
//
//	/* ===========================================================================
//	 * Send the header for a block using dynamic Huffman trees: the counts, the
//	 * lengths of the bit length codes, the literal tree and the distance tree.
//	 * IN assertion: lcodes >= 257, dcodes >= 1, blcodes >= 4.
//	 */
func send_all_trees(tls *libc.TLS, s uintptr, lcodes int32, dcodes int32, blcodes int32) {
	/* number of codes for each tree */
	var len1, len11, len2, len3, rank, val, val1, val2, val3 int32
	var v1 uintptr
	var v2 ulg
	_, _, _, _, _, _, _, _, _, _, _ = len1, len11, len2, len3, rank, val, val1, val2, val3, v1, v2 /* index in bl_order */
	len1 = int32(5)
	if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len1 {
		val = lcodes - int32(257)
		v1 = s + 5936
		*(*ush)(unsafe.Pointer(v1)) = ush(int32(*(*ush)(unsafe.Pointer(v1))) | libc.Int32FromUint16(libc.Uint16FromInt32(val))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
		v1 = s + 40
		v2 = *(*ulg)(unsafe.Pointer(v1))
		*(*ulg)(unsafe.Pointer(v1)) = *(*ulg)(unsafe.Pointer(v1)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v2))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
		v1 = s + 40
		v2 = *(*ulg)(unsafe.Pointer(v1))
		*(*ulg)(unsafe.Pointer(v1)) = *(*ulg)(unsafe.Pointer(v1)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v2))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
		(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
		*(*int32)(__ccgo_ptr(s + 5940)) += len1 - int32(Buf_size)
	} else {
		v1 = s + 5936
		*(*ush)(unsafe.Pointer(v1)) = ush(int32(*(*ush)(unsafe.Pointer(v1))) | libc.Int32FromUint16(libc.Uint16FromInt32(lcodes-libc.Int32FromInt32(257)))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
		*(*int32)(__ccgo_ptr(s + 5940)) += len1
	} /* not +255 as stated in appnote.txt */
	len11 = int32(5)
	if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len11 {
		val1 = dcodes - int32(1)
		v1 = s + 5936
		*(*ush)(unsafe.Pointer(v1)) = ush(int32(*(*ush)(unsafe.Pointer(v1))) | libc.Int32FromUint16(libc.Uint16FromInt32(val1))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
		v1 = s + 40
		v2 = *(*ulg)(unsafe.Pointer(v1))
		*(*ulg)(unsafe.Pointer(v1)) = *(*ulg)(unsafe.Pointer(v1)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v2))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
		v1 = s + 40
		v2 = *(*ulg)(unsafe.Pointer(v1))
		*(*ulg)(unsafe.Pointer(v1)) = *(*ulg)(unsafe.Pointer(v1)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v2))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
		(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val1)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
		*(*int32)(__ccgo_ptr(s + 5940)) += len11 - int32(Buf_size)
	} else {
		v1 = s + 5936
		*(*ush)(unsafe.Pointer(v1)) = ush(int32(*(*ush)(unsafe.Pointer(v1))) | libc.Int32FromUint16(libc.Uint16FromInt32(dcodes-libc.Int32FromInt32(1)))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
		*(*int32)(__ccgo_ptr(s + 5940)) += len11
	}
	len2 = int32(4)
	if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len2 {
		val2 = blcodes - int32(4)
		v1 = s + 5936
		*(*ush)(unsafe.Pointer(v1)) = ush(int32(*(*ush)(unsafe.Pointer(v1))) | libc.Int32FromUint16(libc.Uint16FromInt32(val2))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
		v1 = s + 40
		v2 = *(*ulg)(unsafe.Pointer(v1))
		*(*ulg)(unsafe.Pointer(v1)) = *(*ulg)(unsafe.Pointer(v1)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v2))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
		v1 = s + 40
		v2 = *(*ulg)(unsafe.Pointer(v1))
		*(*ulg)(unsafe.Pointer(v1)) = *(*ulg)(unsafe.Pointer(v1)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v2))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
		(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val2)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
		*(*int32)(__ccgo_ptr(s + 5940)) += len2 - int32(Buf_size)
	} else {
		v1 = s + 5936
		*(*ush)(unsafe.Pointer(v1)) = ush(int32(*(*ush)(unsafe.Pointer(v1))) | libc.Int32FromUint16(libc.Uint16FromInt32(blcodes-libc.Int32FromInt32(4)))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
		*(*int32)(__ccgo_ptr(s + 5940)) += len2
	} /* not -3 as stated in appnote.txt */
	rank = 0
	for {
		if !(rank < blcodes) {
			break
		}
		len3 = int32(3)
		if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len3 {
			val3 = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 2748 + uintptr(bl_order[rank])*4 + 2)))
			v1 = s + 5936
			*(*ush)(unsafe.Pointer(v1)) = ush(int32(*(*ush)(unsafe.Pointer(v1))) | libc.Int32FromUint16(libc.Uint16FromInt32(val3))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
			v1 = s + 40
			v2 = *(*ulg)(unsafe.Pointer(v1))
			*(*ulg)(unsafe.Pointer(v1)) = *(*ulg)(unsafe.Pointer(v1)) + 1
			*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v2))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
			v1 = s + 40
			v2 = *(*ulg)(unsafe.Pointer(v1))
			*(*ulg)(unsafe.Pointer(v1)) = *(*ulg)(unsafe.Pointer(v1)) + 1
			*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v2))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
			(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val3)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
			*(*int32)(__ccgo_ptr(s + 5940)) += len3 - int32(Buf_size)
		} else {
			v1 = s + 5936
			*(*ush)(unsafe.Pointer(v1)) = ush(int32(*(*ush)(unsafe.Pointer(v1))) | libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 2748 + uintptr(bl_order[rank])*4 + 2)))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
			*(*int32)(__ccgo_ptr(s + 5940)) += len3
		}
		goto _19
	_19:
		;
		rank = rank + 1
	}
	send_tree(tls, s, s+212, lcodes-int32(1))  /* literal tree */
	send_tree(tls, s, s+2504, dcodes-int32(1)) /* distance tree */
}

// C documentation
//
//	/* ===========================================================================
//	 * Send a stored block
//	 */
func _tr_stored_block(tls *libc.TLS, s uintptr, buf uintptr, stored_len ulg, last int32) {
	/* one if this is the last block for a file */
	var len1, val int32
	var v1 uintptr
	var v2 ulg
	_, _, _, _ = len1, val, v1, v2
	len1 = int32(3)
	if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len1 {
		val = libc.Int32FromInt32(STORED_BLOCK)<<libc.Int32FromInt32(1) + last
		v1 = s + 5936
		*(*ush)(unsafe.Pointer(v1)) = ush(int32(*(*ush)(unsafe.Pointer(v1))) | libc.Int32FromUint16(libc.Uint16FromInt32(val))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
		v1 = s + 40
		v2 = *(*ulg)(unsafe.Pointer(v1))
		*(*ulg)(unsafe.Pointer(v1)) = *(*ulg)(unsafe.Pointer(v1)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v2))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
		v1 = s + 40
		v2 = *(*ulg)(unsafe.Pointer(v1))
		*(*ulg)(unsafe.Pointer(v1)) = *(*ulg)(unsafe.Pointer(v1)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v2))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
		(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
		*(*int32)(__ccgo_ptr(s + 5940)) += len1 - int32(Buf_size)
	} else {
		v1 = s + 5936
		*(*ush)(unsafe.Pointer(v1)) = ush(int32(*(*ush)(unsafe.Pointer(v1))) | libc.Int32FromUint16(libc.Uint16FromInt32(libc.Int32FromInt32(STORED_BLOCK)<<libc.Int32FromInt32(1)+last))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
		*(*int32)(__ccgo_ptr(s + 5940)) += len1
	} /* send block type */
	bi_windup(tls, s) /* align on byte boundary */
	v1 = s + 40
	v2 = *(*ulg)(unsafe.Pointer(v1))
	*(*ulg)(unsafe.Pointer(v1)) = *(*ulg)(unsafe.Pointer(v1)) + 1
	*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v2))) = libc.Uint8FromInt32(libc.Int32FromUint16(uint16(stored_len)) & libc.Int32FromInt32(0xff))
	v1 = s + 40
	v2 = *(*ulg)(unsafe.Pointer(v1))
	*(*ulg)(unsafe.Pointer(v1)) = *(*ulg)(unsafe.Pointer(v1)) + 1
	*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v2))) = libc.Uint8FromInt32(libc.Int32FromUint16(uint16(stored_len)) >> libc.Int32FromInt32(8))
	v1 = s + 40
	v2 = *(*ulg)(unsafe.Pointer(v1))
	*(*ulg)(unsafe.Pointer(v1)) = *(*ulg)(unsafe.Pointer(v1)) + 1
	*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v2))) = libc.Uint8FromInt32(libc.Int32FromUint16(uint16(^stored_len)) & libc.Int32FromInt32(0xff))
	v1 = s + 40
	v2 = *(*ulg)(unsafe.Pointer(v1))
	*(*ulg)(unsafe.Pointer(v1)) = *(*ulg)(unsafe.Pointer(v1)) + 1
	*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v2))) = libc.Uint8FromInt32(libc.Int32FromUint16(uint16(^stored_len)) >> libc.Int32FromInt32(8))
	libc.Xmemcpy(tls, (*deflate_state)(unsafe.Pointer(s)).Fpending_buf+uintptr((*deflate_state)(unsafe.Pointer(s)).Fpending), buf, stored_len)
	*(*ulg)(__ccgo_ptr(s + 40)) += stored_len
}

// C documentation
//
//	/* ===========================================================================
//	 * Flush the bits in the bit buffer to pending output (leaves at most 7 bits)
//	 */
func _tr_flush_bits(tls *libc.TLS, s uintptr) {
	bi_flush(tls, s)
}

// C documentation
//
//	/* ===========================================================================
//	 * Send one empty static block to give enough lookahead for inflate.
//	 * This takes 10 bits, of which 7 may remain in the bit buffer.
//	 */
func _tr_align(tls *libc.TLS, s uintptr) {
	var len1, len11, val, val1 int32
	var v1 uintptr
	var v2 ulg
	_, _, _, _, _, _ = len1, len11, val, val1, v1, v2
	len1 = int32(3)
	if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len1 {
		val = libc.Int32FromInt32(STATIC_TREES) << libc.Int32FromInt32(1)
		v1 = s + 5936
		*(*ush)(unsafe.Pointer(v1)) = ush(int32(*(*ush)(unsafe.Pointer(v1))) | libc.Int32FromUint16(libc.Uint16FromInt32(val))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
		v1 = s + 40
		v2 = *(*ulg)(unsafe.Pointer(v1))
		*(*ulg)(unsafe.Pointer(v1)) = *(*ulg)(unsafe.Pointer(v1)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v2))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
		v1 = s + 40
		v2 = *(*ulg)(unsafe.Pointer(v1))
		*(*ulg)(unsafe.Pointer(v1)) = *(*ulg)(unsafe.Pointer(v1)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v2))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
		(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
		*(*int32)(__ccgo_ptr(s + 5940)) += len1 - int32(Buf_size)
	} else {
		v1 = s + 5936
		*(*ush)(unsafe.Pointer(v1)) = ush(int32(*(*ush)(unsafe.Pointer(v1))) | libc.Int32FromUint16(libc.Uint16FromInt32(libc.Int32FromInt32(STATIC_TREES)<<libc.Int32FromInt32(1)))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
		*(*int32)(__ccgo_ptr(s + 5940)) += len1
	}
	len11 = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(uintptr(unsafe.Pointer(&static_ltree)) + 256*4 + 2)))
	if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len11 {
		val1 = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(uintptr(unsafe.Pointer(&static_ltree)) + 256*4)))
		v1 = s + 5936
		*(*ush)(unsafe.Pointer(v1)) = ush(int32(*(*ush)(unsafe.Pointer(v1))) | libc.Int32FromUint16(libc.Uint16FromInt32(val1))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
		v1 = s + 40
		v2 = *(*ulg)(unsafe.Pointer(v1))
		*(*ulg)(unsafe.Pointer(v1)) = *(*ulg)(unsafe.Pointer(v1)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v2))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
		v1 = s + 40
		v2 = *(*ulg)(unsafe.Pointer(v1))
		*(*ulg)(unsafe.Pointer(v1)) = *(*ulg)(unsafe.Pointer(v1)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v2))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
		(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val1)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
		*(*int32)(__ccgo_ptr(s + 5940)) += len11 - int32(Buf_size)
	} else {
		v1 = s + 5936
		*(*ush)(unsafe.Pointer(v1)) = ush(int32(*(*ush)(unsafe.Pointer(v1))) | libc.Int32FromUint16(*(*ush)(unsafe.Pointer(uintptr(unsafe.Pointer(&static_ltree)) + 256*4)))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
		*(*int32)(__ccgo_ptr(s + 5940)) += len11
	}
	bi_flush(tls, s)
}

// C documentation
//
//	/* ===========================================================================
//	 * Determine the best encoding for the current block: dynamic trees, static
//	 * trees or store, and write out the encoded block.
//	 */
func _tr_flush_block(tls *libc.TLS, s uintptr, buf uintptr, stored_len ulg, last int32) {
	/* one if this is the last block for a file */
	var len1, len11, max_blindex, val, val1 int32
	var opt_lenb, static_lenb, v1 ulg
	var v2 uintptr
	_, _, _, _, _, _, _, _, _ = len1, len11, max_blindex, opt_lenb, static_lenb, val, val1, v1, v2 /* opt_len and static_len in bytes */
	max_blindex = 0                                                                                /* index of last bit length code of non zero freq */
	/* Build the Huffman trees unless a stored block is forced */
	if (*deflate_state)(unsafe.Pointer(s)).Flevel > 0 {
		/* Check if the file is binary or text */
		if (*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Fdata_type == int32(Z_UNKNOWN) {
			(*z_stream)(unsafe.Pointer((*deflate_state)(unsafe.Pointer(s)).Fstrm)).Fdata_type = detect_data_type(tls, s)
		}
		/* Construct the literal and distance trees */
		build_tree(tls, s, s+2904)
		build_tree(tls, s, s+2928)
		/* At this point, opt_len and static_len are the total bit lengths of
		 * the compressed block data, excluding the tree representations.
		 */
		/* Build the bit length tree for the above two trees, and get the index
		 * in bl_order of the last bit length code to send.
		 */
		max_blindex = build_bl_tree(tls, s)
		/* Determine the best encoding. Compute the block lengths in bytes. */
		opt_lenb = ((*deflate_state)(unsafe.Pointer(s)).Fopt_len + uint64(3) + uint64(7)) >> int32(3)
		static_lenb = ((*deflate_state)(unsafe.Pointer(s)).Fstatic_len + uint64(3) + uint64(7)) >> int32(3)
		if static_lenb <= opt_lenb {
			opt_lenb = static_lenb
		}
	} else {
		v1 = stored_len + libc.Uint64FromInt32(5)
		static_lenb = v1
		opt_lenb = v1 /* force a stored block */
	}
	if stored_len+uint64(4) <= opt_lenb && buf != libc.UintptrFromInt32(0) {
		/* 4: two words for the lengths */
		/* The test buf != NULL is only necessary if LIT_BUFSIZE > WSIZE.
		 * Otherwise we can't have processed more than WSIZE input bytes since
		 * the last block flush, because compression would have been
		 * successful. If LIT_BUFSIZE <= WSIZE, it is never too late to
		 * transform a block into a stored block.
		 */
		_tr_stored_block(tls, s, buf, stored_len, last)
	} else {
		if (*deflate_state)(unsafe.Pointer(s)).Fstrategy == int32(Z_FIXED) || static_lenb == opt_lenb {
			len1 = int32(3)
			if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len1 {
				val = libc.Int32FromInt32(STATIC_TREES)<<libc.Int32FromInt32(1) + last
				v2 = s + 5936
				*(*ush)(unsafe.Pointer(v2)) = ush(int32(*(*ush)(unsafe.Pointer(v2))) | libc.Int32FromUint16(libc.Uint16FromInt32(val))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
				v2 = s + 40
				v1 = *(*ulg)(unsafe.Pointer(v2))
				*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
				*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v1))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
				v2 = s + 40
				v1 = *(*ulg)(unsafe.Pointer(v2))
				*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
				*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v1))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
				(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
				*(*int32)(__ccgo_ptr(s + 5940)) += len1 - int32(Buf_size)
			} else {
				v2 = s + 5936
				*(*ush)(unsafe.Pointer(v2)) = ush(int32(*(*ush)(unsafe.Pointer(v2))) | libc.Int32FromUint16(libc.Uint16FromInt32(libc.Int32FromInt32(STATIC_TREES)<<libc.Int32FromInt32(1)+last))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
				*(*int32)(__ccgo_ptr(s + 5940)) += len1
			}
			compress_block(tls, s, uintptr(unsafe.Pointer(&static_ltree)), uintptr(unsafe.Pointer(&static_dtree)))
		} else {
			len11 = int32(3)
			if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len11 {
				val1 = libc.Int32FromInt32(DYN_TREES)<<libc.Int32FromInt32(1) + last
				v2 = s + 5936
				*(*ush)(unsafe.Pointer(v2)) = ush(int32(*(*ush)(unsafe.Pointer(v2))) | libc.Int32FromUint16(libc.Uint16FromInt32(val1))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
				v2 = s + 40
				v1 = *(*ulg)(unsafe.Pointer(v2))
				*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
				*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v1))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
				v2 = s + 40
				v1 = *(*ulg)(unsafe.Pointer(v2))
				*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
				*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v1))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
				(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val1)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
				*(*int32)(__ccgo_ptr(s + 5940)) += len11 - int32(Buf_size)
			} else {
				v2 = s + 5936
				*(*ush)(unsafe.Pointer(v2)) = ush(int32(*(*ush)(unsafe.Pointer(v2))) | libc.Int32FromUint16(libc.Uint16FromInt32(libc.Int32FromInt32(DYN_TREES)<<libc.Int32FromInt32(1)+last))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
				*(*int32)(__ccgo_ptr(s + 5940)) += len11
			}
			send_all_trees(tls, s, (*deflate_state)(unsafe.Pointer(s)).Fl_desc.Fmax_code+int32(1), (*deflate_state)(unsafe.Pointer(s)).Fd_desc.Fmax_code+int32(1), max_blindex+int32(1))
			compress_block(tls, s, s+212, s+2504)
		}
	}
	/* The above check is made mod 2^32, for files larger than 512 MB
	 * and uLong implemented on 32 bits.
	 */
	init_block(tls, s)
	if last != 0 {
		bi_windup(tls, s)
	}
}

// C documentation
//
//	/* ===========================================================================
//	 * Save the match info and tally the frequency counts. Return true if
//	 * the current block must be flushed.
//	 */
func _tr_tally(tls *libc.TLS, s uintptr, dist uint32, lc uint32) (r int32) {
	/* match length-MIN_MATCH or unmatched char (if dist==0) */
	var v1 uInt
	var v2 uintptr
	var v3 int32
	_, _, _ = v1, v2, v3
	*(*ushf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fd_buf + uintptr((*deflate_state)(unsafe.Pointer(s)).Flast_lit)*2)) = uint16(dist)
	v2 = s + 5900
	v1 = *(*uInt)(unsafe.Pointer(v2))
	*(*uInt)(unsafe.Pointer(v2)) = *(*uInt)(unsafe.Pointer(v2)) + 1
	*(*uchf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fl_buf + uintptr(v1))) = uint8(lc)
	if dist == uint32(0) {
		/* lc is the unmatched char */
		*(*ush)(unsafe.Pointer(s + 212 + uintptr(lc)*4)) = *(*ush)(unsafe.Pointer(s + 212 + uintptr(lc)*4)) + 1
	} else {
		(*deflate_state)(unsafe.Pointer(s)).Fmatches = (*deflate_state)(unsafe.Pointer(s)).Fmatches + 1
		/* Here, lc is the match length - MIN_MATCH */
		dist = dist - 1 /* dist = match distance - 1 */
		*(*ush)(unsafe.Pointer(s + 212 + uintptr(libc.Int32FromUint8(_length_code[lc])+int32(LITERALS)+int32(1))*4)) = *(*ush)(unsafe.Pointer(s + 212 + uintptr(libc.Int32FromUint8(_length_code[lc])+int32(LITERALS)+int32(1))*4)) + 1
		if dist < uint32(256) {
			v3 = libc.Int32FromUint8(_dist_code[dist])
		} else {
			v3 = libc.Int32FromUint8(_dist_code[uint32(256)+dist>>int32(7)])
		}
		*(*ush)(unsafe.Pointer(s + 2504 + uintptr(v3)*4)) = *(*ush)(unsafe.Pointer(s + 2504 + uintptr(v3)*4)) + 1
	}
	return libc.BoolInt32((*deflate_state)(unsafe.Pointer(s)).Flast_lit == (*deflate_state)(unsafe.Pointer(s)).Flit_bufsize-uint32(1))
	/* We avoid equality with lit_bufsize because of wraparound at 64K
	 * on 16 bit machines and because stored blocks are restricted to
	 * 64K-1 bytes.
	 */
}

// C documentation
//
//	/* ===========================================================================
//	 * Send the block data compressed using the given Huffman trees
//	 */
func compress_block(tls *libc.TLS, s uintptr, ltree uintptr, dtree uintptr) {
	/* distance tree */
	var code, dist, lx, v1 uint32
	var extra, lc, len1, len11, len2, len3, len4, len5, val, val1, val2, val3, val4, val5, v20 int32
	var v2 uintptr
	var v3 ulg
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = code, dist, extra, lc, len1, len11, len2, len3, len4, len5, lx, val, val1, val2, val3, val4, val5, v1, v2, v20, v3 /* match length or unmatched char (if dist == 0) */
	lx = uint32(0)                                                                                                                                                                     /* number of extra bits to send */
	if (*deflate_state)(unsafe.Pointer(s)).Flast_lit != uint32(0) {
		for cond := true; cond; cond = lx < (*deflate_state)(unsafe.Pointer(s)).Flast_lit {
			dist = uint32(*(*ushf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fd_buf + uintptr(lx)*2)))
			v1 = lx
			lx = lx + 1
			lc = libc.Int32FromUint8(*(*uchf)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fl_buf + uintptr(v1))))
			if dist == uint32(0) {
				len1 = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(ltree + uintptr(lc)*4 + 2)))
				if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len1 {
					val = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(ltree + uintptr(lc)*4)))
					v2 = s + 5936
					*(*ush)(unsafe.Pointer(v2)) = ush(int32(*(*ush)(unsafe.Pointer(v2))) | libc.Int32FromUint16(libc.Uint16FromInt32(val))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
					v2 = s + 40
					v3 = *(*ulg)(unsafe.Pointer(v2))
					*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
					*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v3))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
					v2 = s + 40
					v3 = *(*ulg)(unsafe.Pointer(v2))
					*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
					*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v3))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
					(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
					*(*int32)(__ccgo_ptr(s + 5940)) += len1 - int32(Buf_size)
				} else {
					v2 = s + 5936
					*(*ush)(unsafe.Pointer(v2)) = ush(int32(*(*ush)(unsafe.Pointer(v2))) | libc.Int32FromUint16(*(*ush)(unsafe.Pointer(ltree + uintptr(lc)*4)))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
					*(*int32)(__ccgo_ptr(s + 5940)) += len1
				} /* send a literal byte */
			} else {
				/* Here, lc is the match length - MIN_MATCH */
				code = uint32(_length_code[lc])
				len11 = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(ltree + uintptr(code+uint32(LITERALS)+uint32(1))*4 + 2)))
				if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len11 {
					val1 = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(ltree + uintptr(code+uint32(LITERALS)+uint32(1))*4)))
					v2 = s + 5936
					*(*ush)(unsafe.Pointer(v2)) = ush(int32(*(*ush)(unsafe.Pointer(v2))) | libc.Int32FromUint16(libc.Uint16FromInt32(val1))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
					v2 = s + 40
					v3 = *(*ulg)(unsafe.Pointer(v2))
					*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
					*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v3))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
					v2 = s + 40
					v3 = *(*ulg)(unsafe.Pointer(v2))
					*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
					*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v3))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
					(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val1)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
					*(*int32)(__ccgo_ptr(s + 5940)) += len11 - int32(Buf_size)
				} else {
					v2 = s + 5936
					*(*ush)(unsafe.Pointer(v2)) = ush(int32(*(*ush)(unsafe.Pointer(v2))) | libc.Int32FromUint16(*(*ush)(unsafe.Pointer(ltree + uintptr(code+uint32(LITERALS)+uint32(1))*4)))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
					*(*int32)(__ccgo_ptr(s + 5940)) += len11
				} /* send the length code */
				extra = extra_lbits[code]
				if extra != 0 {
					lc = lc - base_length[code]
					len2 = extra
					if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len2 {
						val2 = lc
						v2 = s + 5936
						*(*ush)(unsafe.Pointer(v2)) = ush(int32(*(*ush)(unsafe.Pointer(v2))) | libc.Int32FromUint16(libc.Uint16FromInt32(val2))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
						v2 = s + 40
						v3 = *(*ulg)(unsafe.Pointer(v2))
						*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
						*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v3))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
						v2 = s + 40
						v3 = *(*ulg)(unsafe.Pointer(v2))
						*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
						*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v3))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
						(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val2)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
						*(*int32)(__ccgo_ptr(s + 5940)) += len2 - int32(Buf_size)
					} else {
						v2 = s + 5936
						*(*ush)(unsafe.Pointer(v2)) = ush(int32(*(*ush)(unsafe.Pointer(v2))) | libc.Int32FromUint16(libc.Uint16FromInt32(lc))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
						*(*int32)(__ccgo_ptr(s + 5940)) += len2
					} /* send the extra length bits */
				}
				dist = dist - 1 /* dist is now the match distance - 1 */
				if dist < uint32(256) {
					v20 = libc.Int32FromUint8(_dist_code[dist])
				} else {
					v20 = libc.Int32FromUint8(_dist_code[uint32(256)+dist>>int32(7)])
				}
				code = libc.Uint32FromInt32(v20)
				len3 = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(dtree + uintptr(code)*4 + 2)))
				if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len3 {
					val3 = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(dtree + uintptr(code)*4)))
					v2 = s + 5936
					*(*ush)(unsafe.Pointer(v2)) = ush(int32(*(*ush)(unsafe.Pointer(v2))) | libc.Int32FromUint16(libc.Uint16FromInt32(val3))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
					v2 = s + 40
					v3 = *(*ulg)(unsafe.Pointer(v2))
					*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
					*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v3))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
					v2 = s + 40
					v3 = *(*ulg)(unsafe.Pointer(v2))
					*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
					*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v3))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
					(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val3)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
					*(*int32)(__ccgo_ptr(s + 5940)) += len3 - int32(Buf_size)
				} else {
					v2 = s + 5936
					*(*ush)(unsafe.Pointer(v2)) = ush(int32(*(*ush)(unsafe.Pointer(v2))) | libc.Int32FromUint16(*(*ush)(unsafe.Pointer(dtree + uintptr(code)*4)))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
					*(*int32)(__ccgo_ptr(s + 5940)) += len3
				} /* send the distance code */
				extra = extra_dbits[code]
				if extra != 0 {
					dist = dist - libc.Uint32FromInt32(base_dist[code])
					len4 = extra
					if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len4 {
						val4 = libc.Int32FromUint32(dist)
						v2 = s + 5936
						*(*ush)(unsafe.Pointer(v2)) = ush(int32(*(*ush)(unsafe.Pointer(v2))) | libc.Int32FromUint16(libc.Uint16FromInt32(val4))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
						v2 = s + 40
						v3 = *(*ulg)(unsafe.Pointer(v2))
						*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
						*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v3))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
						v2 = s + 40
						v3 = *(*ulg)(unsafe.Pointer(v2))
						*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
						*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v3))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
						(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val4)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
						*(*int32)(__ccgo_ptr(s + 5940)) += len4 - int32(Buf_size)
					} else {
						v2 = s + 5936
						*(*ush)(unsafe.Pointer(v2)) = ush(int32(*(*ush)(unsafe.Pointer(v2))) | libc.Int32FromUint16(uint16(dist))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
						*(*int32)(__ccgo_ptr(s + 5940)) += len4
					} /* send the extra distance bits */
				}
			} /* literal or match pair ? */
			/* Check that the overlay between pending_buf and d_buf+l_buf is ok: */
		}
	}
	len5 = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(ltree + 256*4 + 2)))
	if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > libc.Int32FromInt32(Buf_size)-len5 {
		val5 = libc.Int32FromUint16(*(*ush)(unsafe.Pointer(ltree + 256*4)))
		v2 = s + 5936
		*(*ush)(unsafe.Pointer(v2)) = ush(int32(*(*ush)(unsafe.Pointer(v2))) | libc.Int32FromUint16(libc.Uint16FromInt32(val5))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
		v2 = s + 40
		v3 = *(*ulg)(unsafe.Pointer(v2))
		*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v3))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
		v2 = s + 40
		v3 = *(*ulg)(unsafe.Pointer(v2))
		*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v3))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
		(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = libc.Uint16FromInt32(libc.Int32FromUint16(libc.Uint16FromInt32(val5)) >> (int32(Buf_size) - (*deflate_state)(unsafe.Pointer(s)).Fbi_valid))
		*(*int32)(__ccgo_ptr(s + 5940)) += len5 - int32(Buf_size)
	} else {
		v2 = s + 5936
		*(*ush)(unsafe.Pointer(v2)) = ush(int32(*(*ush)(unsafe.Pointer(v2))) | libc.Int32FromUint16(*(*ush)(unsafe.Pointer(ltree + 256*4)))<<(*deflate_state)(unsafe.Pointer(s)).Fbi_valid)
		*(*int32)(__ccgo_ptr(s + 5940)) += len5
	}
}

// C documentation
//
//	/* ===========================================================================
//	 * Check if the data type is TEXT or BINARY, using the following algorithm:
//	 * - TEXT if the two conditions below are satisfied:
//	 *    a) There are no non-portable control characters belonging to the
//	 *       "black list" (0..6, 14..25, 28..31).
//	 *    b) There is at least one printable character belonging to the
//	 *       "white list" (9 {TAB}, 10 {LF}, 13 {CR}, 32..255).
//	 * - BINARY otherwise.
//	 * - The following partially-portable control characters form a
//	 *   "gray list" that is ignored in this detection algorithm:
//	 *   (7 {BEL}, 8 {BS}, 11 {VT}, 12 {FF}, 26 {SUB}, 27 {ESC}).
//	 * IN assertion: the fields Freq of dyn_ltree are set.
//	 */
func detect_data_type(tls *libc.TLS, s uintptr) (r int32) {
	var black_mask uint64
	var n int32
	_, _ = black_mask, n
	/* black_mask is the bit mask of black-listed bytes
	 * set bits 0..6, 14..25, and 28..31
	 * 0xf3ffc07f = binary 11110011111111111100000001111111
	 */
	black_mask = uint64(0xf3ffc07f)
	/* Check for non-textual ("black-listed") bytes. */
	n = 0
	for {
		if !(n <= int32(31)) {
			break
		}
		if black_mask&uint64(1) != 0 && libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 212 + uintptr(n)*4))) != 0 {
			return Z_BINARY
		}
		goto _1
	_1:
		;
		n = n + 1
		black_mask = black_mask >> uint64(1)
	}
	/* Check for textual ("white-listed") bytes. */
	if libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 212 + 9*4))) != 0 || libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 212 + 10*4))) != 0 || libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 212 + 13*4))) != 0 {
		return int32(Z_TEXT)
	}
	n = int32(32)
	for {
		if !(n < int32(LITERALS)) {
			break
		}
		if libc.Int32FromUint16(*(*ush)(unsafe.Pointer(s + 212 + uintptr(n)*4))) != 0 {
			return int32(Z_TEXT)
		}
		goto _2
	_2:
		;
		n = n + 1
	}
	/* There are no "black-listed" or "white-listed" bytes:
	 * this stream either is empty or has tolerated ("gray-listed") bytes only.
	 */
	return Z_BINARY
}

// C documentation
//
//	/* ===========================================================================
//	 * Reverse the first len bits of a code, using straightforward code (a faster
//	 * method would use a table)
//	 * IN assertion: 1 <= len <= 15
//	 */
func bi_reverse(tls *libc.TLS, code uint32, len1 int32) (r uint32) {
	/* its bit length */
	var res uint32
	var v1 int32
	_, _ = res, v1
	res = uint32(0)
	for {
		res = res | code&uint32(1)
		code = code >> uint32(1)
		res = res << uint32(1)
		goto _2
	_2:
		;
		len1 = len1 - 1
		v1 = len1
		if !(v1 > 0) {
			break
		}
	}
	return res >> int32(1)
}

// C documentation
//
//	/* ===========================================================================
//	 * Flush the bit buffer, keeping at most 7 bits in it.
//	 */
func bi_flush(tls *libc.TLS, s uintptr) {
	var v1 ulg
	var v2 uintptr
	_, _ = v1, v2
	if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid == int32(16) {
		v2 = s + 40
		v1 = *(*ulg)(unsafe.Pointer(v2))
		*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v1))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
		v2 = s + 40
		v1 = *(*ulg)(unsafe.Pointer(v2))
		*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v1))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
		(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = uint16(0)
		(*deflate_state)(unsafe.Pointer(s)).Fbi_valid = 0
	} else {
		if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid >= int32(8) {
			v2 = s + 40
			v1 = *(*ulg)(unsafe.Pointer(v2))
			*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
			*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v1))) = uint8((*deflate_state)(unsafe.Pointer(s)).Fbi_buf)
			v2 = s + 5936
			*(*ush)(unsafe.Pointer(v2)) = ush(int32(*(*ush)(unsafe.Pointer(v2))) >> libc.Int32FromInt32(8))
			*(*int32)(__ccgo_ptr(s + 5940)) -= int32(8)
		}
	}
}

// C documentation
//
//	/* ===========================================================================
//	 * Flush the bit buffer and align the output on a byte boundary
//	 */
func bi_windup(tls *libc.TLS, s uintptr) {
	var v1 ulg
	var v2 uintptr
	_, _ = v1, v2
	if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > int32(8) {
		v2 = s + 40
		v1 = *(*ulg)(unsafe.Pointer(v2))
		*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v1))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) & libc.Int32FromInt32(0xff))
		v2 = s + 40
		v1 = *(*ulg)(unsafe.Pointer(v2))
		*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
		*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v1))) = libc.Uint8FromInt32(libc.Int32FromUint16((*deflate_state)(unsafe.Pointer(s)).Fbi_buf) >> libc.Int32FromInt32(8))
	} else {
		if (*deflate_state)(unsafe.Pointer(s)).Fbi_valid > 0 {
			v2 = s + 40
			v1 = *(*ulg)(unsafe.Pointer(v2))
			*(*ulg)(unsafe.Pointer(v2)) = *(*ulg)(unsafe.Pointer(v2)) + 1
			*(*Bytef)(__ccgo_ptr((*deflate_state)(unsafe.Pointer(s)).Fpending_buf + uintptr(v1))) = uint8((*deflate_state)(unsafe.Pointer(s)).Fbi_buf)
		}
	}
	(*deflate_state)(unsafe.Pointer(s)).Fbi_buf = uint16(0)
	(*deflate_state)(unsafe.Pointer(s)).Fbi_valid = 0
}

const AT_EACCESS = 0x200
const AT_EMPTY_PATH = 0x1000
const AT_NO_AUTOMOUNT = 0x800
const AT_RECURSIVE = 0x8000
const AT_REMOVEDIR = 0x200
const AT_STATX_DONT_SYNC = 0x4000
const AT_STATX_FORCE_SYNC = 0x2000
const AT_STATX_SYNC_AS_STAT = 0x0000
const AT_STATX_SYNC_TYPE = 0x6000
const AT_SYMLINK_FOLLOW = 0x400
const AT_SYMLINK_NOFOLLOW = 0x100
const BUFSIZ = 1024
const COPY = 1
const DN_ACCESS = 0x00000001
const DN_ATTRIB = 0x00000020
const DN_CREATE = 0x00000004
const DN_DELETE = 0x00000008
const DN_MODIFY = 0x00000002
const DN_MULTISHOT = 0x80000000
const DN_RENAME = 0x00000010
const E2BIG = 7
const EACCES = 13
const EADDRINUSE = 98
const EADDRNOTAVAIL = 99
const EADV = 68
const EAFNOSUPPORT = 97
const EAGAIN = 11
const EALREADY = 114
const EBADE = 52
const EBADF = 9
const EBADFD = 77
const EBADMSG = 74
const EBADR = 53
const EBADRQC = 56
const EBADSLT = 57
const EBFONT = 59
const EBUSY = 16
const ECANCELED = 125
const ECHILD = 10
const ECHRNG = 44
const ECOMM = 70
const ECONNABORTED = 103
const ECONNREFUSED = 111
const ECONNRESET = 104
const EDEADLK = 35
const EDEADLOCK = "EDEADLK"
const EDESTADDRREQ = 89
const EDOM = 33
const EDOTDOT = 73
const EDQUOT = 122
const EEXIST = 17
const EFAULT = 14
const EFBIG = 27
const EHOSTDOWN = 112
const EHOSTUNREACH = 113
const EHWPOISON = 133
const EIDRM = 43
const EILSEQ = 84
const EINPROGRESS = 115
const EINTR = 4
const EINVAL = 22
const EIO = 5
const EISCONN = 106
const EISDIR = 21
const EISNAM = 120
const EKEYEXPIRED = 127
const EKEYREJECTED = 129
const EKEYREVOKED = 128
const EL2HLT = 51
const EL2NSYNC = 45
const EL3HLT = 46
const EL3RST = 47
const ELIBACC = 79
const ELIBBAD = 80
const ELIBEXEC = 83
const ELIBMAX = 82
const ELIBSCN = 81
const ELNRNG = 48
const ELOOP = 40
const EMEDIUMTYPE = 124
const EMFILE = 24
const EMLINK = 31
const EMSGSIZE = 90
const EMULTIHOP = 72
const ENAMETOOLONG = 36
const ENAVAIL = 119
const ENETDOWN = 100
const ENETRESET = 102
const ENETUNREACH = 101
const ENFILE = 23
const ENOANO = 55
const ENOBUFS = 105
const ENOCSI = 50
const ENODATA = 61
const ENODEV = 19
const ENOENT = 2
const ENOEXEC = 8
const ENOKEY = 126
const ENOLCK = 37
const ENOLINK = 67
const ENOMEDIUM = 123
const ENOMEM = 12
const ENOMSG = 42
const ENONET = 64
const ENOPKG = 65
const ENOPROTOOPT = 92
const ENOSPC = 28
const ENOSR = 63
const ENOSTR = 60
const ENOSYS = 38
const ENOTBLK = 15
const ENOTCONN = 107
const ENOTDIR = 20
const ENOTEMPTY = 39
const ENOTNAM = 118
const ENOTRECOVERABLE = 131
const ENOTSOCK = 88
const ENOTSUP = "EOPNOTSUPP"
const ENOTTY = 25
const ENOTUNIQ = 76
const ENXIO = 6
const EOPNOTSUPP = 95
const EOVERFLOW = 75
const EOWNERDEAD = 130
const EPERM = 1
const EPFNOSUPPORT = 96
const EPIPE = 32
const EPROTO = 71
const EPROTONOSUPPORT = 93
const EPROTOTYPE = 91
const ERANGE = 34
const EREMCHG = 78
const EREMOTE = 66
const EREMOTEIO = 121
const ERESTART = 85
const ERFKILL = 132
const EROFS = 30
const ESHUTDOWN = 108
const ESOCKTNOSUPPORT = 94
const ESPIPE = 29
const ESRCH = 3
const ESRMNT = 69
const ESTALE = 116
const ESTRPIPE = 86
const ETIME = 62
const ETIMEDOUT = 110
const ETOOMANYREFS = 109
const ETXTBSY = 26
const EUCLEAN = 117
const EUNATCH = 49
const EUSERS = 87
const EWOULDBLOCK = "EAGAIN"
const EXDEV = 18
const EXFULL = 54
const FALLOC_FL_KEEP_SIZE = 1
const FALLOC_FL_PUNCH_HOLE = 2
const FAPPEND = "O_APPEND"
const FASYNC = "O_ASYNC"
const FD_CLOEXEC = 1
const FFSYNC = "O_SYNC"
const FILENAME_MAX = 4096
const FNDELAY = "O_NDELAY"
const FNONBLOCK = "O_NONBLOCK"
const FOPEN_MAX = 1000
const F_ADD_SEALS = 1033
const F_CANCELLK = 1029
const F_DUPFD = 0
const F_DUPFD_CLOEXEC = 1030
const F_GETFD = 1
const F_GETFL = 3
const F_GETLEASE = 1025
const F_GETLK = 5
const F_GETOWN = 9
const F_GETOWNER_UIDS = 17
const F_GETOWN_EX = 16
const F_GETPIPE_SZ = 1032
const F_GETSIG = 11
const F_GET_FILE_RW_HINT = 1037
const F_GET_RW_HINT = 1035
const F_GET_SEALS = 1034
const F_LOCK = 1
const F_NOTIFY = 1026
const F_OFD_GETLK = 36
const F_OFD_SETLK = 37
const F_OFD_SETLKW = 38
const F_OK = 0
const F_OWNER_GID = 2
const F_OWNER_PGRP = 2
const F_OWNER_PID = 1
const F_OWNER_TID = 0
const F_RDLCK = 0
const F_SEAL_FUTURE_WRITE = 0x0010
const F_SEAL_GROW = 0x0004
const F_SEAL_SEAL = 0x0001
const F_SEAL_SHRINK = 0x0002
const F_SEAL_WRITE = 0x0008
const F_SETFD = 2
const F_SETFL = 4
const F_SETLEASE = 1024
const F_SETLK = 6
const F_SETLKW = 7
const F_SETOWN = 8
const F_SETOWN_EX = 15
const F_SETPIPE_SZ = 1031
const F_SETSIG = 10
const F_SET_FILE_RW_HINT = 1038
const F_SET_RW_HINT = 1036
const F_TEST = 3
const F_TLOCK = 2
const F_ULOCK = 0
const F_UNLCK = 2
const F_WRLCK = 1
const GZBUFSIZE = 8192
const GZIP = 2
const GZ_APPEND = 1
const GZ_NONE = 0
const GZ_READ = 7247
const GZ_WRITE = 31153
const LOOK = 0
const L_ctermid = 20
const L_cuserid = 20
const L_tmpnam = 20
const MAX_HANDLE_SZ = 128
const O_APPEND = 02000
const O_ASYNC = 020000
const O_CLOEXEC = 02000000
const O_CREAT = 0100
const O_DIRECT = 040000
const O_DIRECTORY = 0200000
const O_DSYNC = 010000
const O_EXCL = 0200
const O_EXEC = "O_PATH"
const O_LARGEFILE = 0100000
const O_NDELAY = "O_NONBLOCK"
const O_NOATIME = 01000000
const O_NOCTTY = 0400
const O_NOFOLLOW = 0400000
const O_NONBLOCK = 04000
const O_PATH = 010000000
const O_RDONLY = 00
const O_RDWR = 02
const O_RSYNC = 04010000
const O_SEARCH = "O_PATH"
const O_SYNC = 04010000
const O_TMPFILE = 020200000
const O_TRUNC = 01000
const O_TTY_INIT = 0
const O_WRONLY = 01
const POSIX_FADV_DONTNEED = 4
const POSIX_FADV_NOREUSE = 5
const POSIX_FADV_NORMAL = 0
const POSIX_FADV_RANDOM = 1
const POSIX_FADV_SEQUENTIAL = 2
const POSIX_FADV_WILLNEED = 3
const P_tmpdir = "/tmp"
const RWF_WRITE_LIFE_NOT_SET = 0
const RWH_WRITE_LIFE_EXTREME = 5
const RWH_WRITE_LIFE_LONG = 4
const RWH_WRITE_LIFE_MEDIUM = 3
const RWH_WRITE_LIFE_NONE = 1
const RWH_WRITE_LIFE_SHORT = 2
const R_OK = 4
const SPLICE_F_GIFT = 8
const SPLICE_F_MORE = 4
const SPLICE_F_MOVE = 1
const SPLICE_F_NONBLOCK = 2
const SYNC_FILE_RANGE_WAIT_AFTER = 4
const SYNC_FILE_RANGE_WAIT_BEFORE = 1
const SYNC_FILE_RANGE_WRITE = 2
const S_IRGRP = 0040
const S_IROTH = 0004
const S_IRUSR = 0400
const S_IRWXG = 0070
const S_IRWXO = 0007
const S_IRWXU = 0700
const S_ISGID = 02000
const S_ISUID = 04000
const S_ISVTX = 01000
const S_IWGRP = 0020
const S_IWOTH = 0002
const S_IWUSR = 0200
const S_IXGRP = 0010
const S_IXOTH = 0001
const S_IXUSR = 0100
const TMP_MAX = 10000
const W_OK = 2
const X_OK = 1
const _IOFBF = 0
const _IOLBF = 1
const _IONBF = 2
const loff_t = "off_t"

type __isoc_va_list = uintptr

type fpos_t = struct {
	F__lldata [0]int64
	F__align  [0]float64
	F__opaque [16]int8
}

type _G_fpos64_t = fpos_t

type cookie_io_functions_t = struct {
	Fread   uintptr
	Fwrite  uintptr
	Fseek   uintptr
	Fclose1 uintptr
}

type _IO_cookie_io_functions_t = cookie_io_functions_t

type iovec = struct {
	Fiov_base uintptr
	Fiov_len  size_t
}

type flock1 = struct {
	Fl_type   int16
	Fl_whence int16
	Fl_start  off_t
	Fl_len    off_t
	Fl_pid    pid_t
}

type file_handle = struct {
	Fhandle_bytes uint32
	Fhandle_type  int32
}

type f_owner_ex = struct {
	Ftype1 int32
	Fpid   pid_t
}

type gz_state = struct {
	Fx        gzFile_s
	Fmode     int32
	Ffd       int32
	Fpath     uintptr
	Fsize     uint32
	Fwant     uint32
	Fin       uintptr
	Fout      uintptr
	Fdirect   int32
	Fhow      int32
	Fstart    int64
	Feof      int32
	Fpast     int32
	Flevel    int32
	Fstrategy int32
	Fskip     int64
	Fseek     int32
	Ferr      int32
	Fmsg      uintptr
	Fstrm     z_stream
}

type gz_statep = uintptr

func zlibVersion(tls *libc.TLS) (r uintptr) {
	return __ccgo_ts
}

func zlibCompileFlags(tls *libc.TLS) (r uLong) {
	var flags uLong
	_ = flags
	flags = uint64(0)
	switch libc.Int32FromUint64(libc.Uint64FromInt64(4)) {
	case int32(2):
	case int32(4):
		flags = flags + uint64(1)
	case int32(8):
		flags = flags + uint64(2)
	default:
		flags = flags + uint64(3)
	}
	switch libc.Int32FromUint64(libc.Uint64FromInt64(8)) {
	case int32(2):
	case int32(4):
		flags = flags + libc.Uint64FromInt32(libc.Int32FromInt32(1)<<libc.Int32FromInt32(2))
	case int32(8):
		flags = flags + libc.Uint64FromInt32(libc.Int32FromInt32(2)<<libc.Int32FromInt32(2))
	default:
		flags = flags + libc.Uint64FromInt32(libc.Int32FromInt32(3)<<libc.Int32FromInt32(2))
	}
	switch libc.Int32FromUint64(libc.Uint64FromInt64(8)) {
	case int32(2):
	case int32(4):
		flags = flags + libc.Uint64FromInt32(libc.Int32FromInt32(1)<<libc.Int32FromInt32(4))
	case int32(8):
		flags = flags + libc.Uint64FromInt32(libc.Int32FromInt32(2)<<libc.Int32FromInt32(4))
	default:
		flags = flags + libc.Uint64FromInt32(libc.Int32FromInt32(3)<<libc.Int32FromInt32(4))
	}
	switch libc.Int32FromUint64(libc.Uint64FromInt64(8)) {
	case int32(2):
	case int32(4):
		flags = flags + libc.Uint64FromInt32(libc.Int32FromInt32(1)<<libc.Int32FromInt32(6))
	case int32(8):
		flags = flags + libc.Uint64FromInt32(libc.Int32FromInt32(2)<<libc.Int32FromInt32(6))
	default:
		flags = flags + libc.Uint64FromInt32(libc.Int32FromInt32(3)<<libc.Int32FromInt32(6))
	}
	return flags
}

// C documentation
//
//	/* exported to allow conversion of error code to string for compress() and
//	 * uncompress()
//	 */
func zError(tls *libc.TLS, err int32) (r uintptr) {
	return z_errmsg[int32(Z_NEED_DICT)-err]
}

func zcalloc(tls *libc.TLS, opaque voidpf, items uint32, size uint32) (r voidpf) {
	_ = opaque
	return libc.Xmalloc(tls, uint64(items*size))
}

func zcfree(tls *libc.TLS, opaque voidpf, ptr voidpf) {
	_ = opaque
	libc.Xfree(tls, ptr)
}

func __ccgo_fp(f interface{}) uintptr {
	type iface [2]uintptr
	return (*iface)(unsafe.Pointer(&f))[1]
}

func __ccgo_ptr(p uintptr) unsafe.Pointer {
	return unsafe.Pointer(p)
}

var _dist_code = [512]uch{
	1:   uint8(1),
	2:   uint8(2),
	3:   uint8(3),
	4:   uint8(4),
	5:   uint8(4),
	6:   uint8(5),
	7:   uint8(5),
	8:   uint8(6),
	9:   uint8(6),
	10:  uint8(6),
	11:  uint8(6),
	12:  uint8(7),
	13:  uint8(7),
	14:  uint8(7),
	15:  uint8(7),
	16:  uint8(8),
	17:  uint8(8),
	18:  uint8(8),
	19:  uint8(8),
	20:  uint8(8),
	21:  uint8(8),
	22:  uint8(8),
	23:  uint8(8),
	24:  uint8(9),
	25:  uint8(9),
	26:  uint8(9),
	27:  uint8(9),
	28:  uint8(9),
	29:  uint8(9),
	30:  uint8(9),
	31:  uint8(9),
	32:  uint8(10),
	33:  uint8(10),
	34:  uint8(10),
	35:  uint8(10),
	36:  uint8(10),
	37:  uint8(10),
	38:  uint8(10),
	39:  uint8(10),
	40:  uint8(10),
	41:  uint8(10),
	42:  uint8(10),
	43:  uint8(10),
	44:  uint8(10),
	45:  uint8(10),
	46:  uint8(10),
	47:  uint8(10),
	48:  uint8(11),
	49:  uint8(11),
	50:  uint8(11),
	51:  uint8(11),
	52:  uint8(11),
	53:  uint8(11),
	54:  uint8(11),
	55:  uint8(11),
	56:  uint8(11),
	57:  uint8(11),
	58:  uint8(11),
	59:  uint8(11),
	60:  uint8(11),
	61:  uint8(11),
	62:  uint8(11),
	63:  uint8(11),
	64:  uint8(12),
	65:  uint8(12),
	66:  uint8(12),
	67:  uint8(12),
	68:  uint8(12),
	69:  uint8(12),
	70:  uint8(12),
	71:  uint8(12),
	72:  uint8(12),
	73:  uint8(12),
	74:  uint8(12),
	75:  uint8(12),
	76:  uint8(12),
	77:  uint8(12),
	78:  uint8(12),
	79:  uint8(12),
	80:  uint8(12),
	81:  uint8(12),
	82:  uint8(12),
	83:  uint8(12),
	84:  uint8(12),
	85:  uint8(12),
	86:  uint8(12),
	87:  uint8(12),
	88:  uint8(12),
	89:  uint8(12),
	90:  uint8(12),
	91:  uint8(12),
	92:  uint8(12),
	93:  uint8(12),
	94:  uint8(12),
	95:  uint8(12),
	96:  uint8(13),
	97:  uint8(13),
	98:  uint8(13),
	99:  uint8(13),
	100: uint8(13),
	101: uint8(13),
	102: uint8(13),
	103: uint8(13),
	104: uint8(13),
	105: uint8(13),
	106: uint8(13),
	107: uint8(13),
	108: uint8(13),
	109: uint8(13),
	110: uint8(13),
	111: uint8(13),
	112: uint8(13),
	113: uint8(13),
	114: uint8(13),
	115: uint8(13),
	116: uint8(13),
	117: uint8(13),
	118: uint8(13),
	119: uint8(13),
	120: uint8(13),
	121: uint8(13),
	122: uint8(13),
	123: uint8(13),
	124: uint8(13),
	125: uint8(13),
	126: uint8(13),
	127: uint8(13),
	128: uint8(14),
	129: uint8(14),
	130: uint8(14),
	131: uint8(14),
	132: uint8(14),
	133: uint8(14),
	134: uint8(14),
	135: uint8(14),
	136: uint8(14),
	137: uint8(14),
	138: uint8(14),
	139: uint8(14),
	140: uint8(14),
	141: uint8(14),
	142: uint8(14),
	143: uint8(14),
	144: uint8(14),
	145: uint8(14),
	146: uint8(14),
	147: uint8(14),
	148: uint8(14),
	149: uint8(14),
	150: uint8(14),
	151: uint8(14),
	152: uint8(14),
	153: uint8(14),
	154: uint8(14),
	155: uint8(14),
	156: uint8(14),
	157: uint8(14),
	158: uint8(14),
	159: uint8(14),
	160: uint8(14),
	161: uint8(14),
	162: uint8(14),
	163: uint8(14),
	164: uint8(14),
	165: uint8(14),
	166: uint8(14),
	167: uint8(14),
	168: uint8(14),
	169: uint8(14),
	170: uint8(14),
	171: uint8(14),
	172: uint8(14),
	173: uint8(14),
	174: uint8(14),
	175: uint8(14),
	176: uint8(14),
	177: uint8(14),
	178: uint8(14),
	179: uint8(14),
	180: uint8(14),
	181: uint8(14),
	182: uint8(14),
	183: uint8(14),
	184: uint8(14),
	185: uint8(14),
	186: uint8(14),
	187: uint8(14),
	188: uint8(14),
	189: uint8(14),
	190: uint8(14),
	191: uint8(14),
	192: uint8(15),
	193: uint8(15),
	194: uint8(15),
	195: uint8(15),
	196: uint8(15),
	197: uint8(15),
	198: uint8(15),
	199: uint8(15),
	200: uint8(15),
	201: uint8(15),
	202: uint8(15),
	203: uint8(15),
	204: uint8(15),
	205: uint8(15),
	206: uint8(15),
	207: uint8(15),
	208: uint8(15),
	209: uint8(15),
	210: uint8(15),
	211: uint8(15),
	212: uint8(15),
	213: uint8(15),
	214: uint8(15),
	215: uint8(15),
	216: uint8(15),
	217: uint8(15),
	218: uint8(15),
	219: uint8(15),
	220: uint8(15),
	221: uint8(15),
	222: uint8(15),
	223: uint8(15),
	224: uint8(15),
	225: uint8(15),
	226: uint8(15),
	227: uint8(15),
	228: uint8(15),
	229: uint8(15),
	230: uint8(15),
	231: uint8(15),
	232: uint8(15),
	233: uint8(15),
	234: uint8(15),
	235: uint8(15),
	236: uint8(15),
	237: uint8(15),
	238: uint8(15),
	239: uint8(15),
	240: uint8(15),
	241: uint8(15),
	242: uint8(15),
	243: uint8(15),
	244: uint8(15),
	245: uint8(15),
	246: uint8(15),
	247: uint8(15),
	248: uint8(15),
	249: uint8(15),
	250: uint8(15),
	251: uint8(15),
	252: uint8(15),
	253: uint8(15),
	254: uint8(15),
	255: uint8(15),
	258: uint8(16),
	259: uint8(17),
	260: uint8(18),
	261: uint8(18),
	262: uint8(19),
	263: uint8(19),
	264: uint8(20),
	265: uint8(20),
	266: uint8(20),
	267: uint8(20),
	268: uint8(21),
	269: uint8(21),
	270: uint8(21),
	271: uint8(21),
	272: uint8(22),
	273: uint8(22),
	274: uint8(22),
	275: uint8(22),
	276: uint8(22),
	277: uint8(22),
	278: uint8(22),
	279: uint8(22),
	280: uint8(23),
	281: uint8(23),
	282: uint8(23),
	283: uint8(23),
	284: uint8(23),
	285: uint8(23),
	286: uint8(23),
	287: uint8(23),
	288: uint8(24),
	289: uint8(24),
	290: uint8(24),
	291: uint8(24),
	292: uint8(24),
	293: uint8(24),
	294: uint8(24),
	295: uint8(24),
	296: uint8(24),
	297: uint8(24),
	298: uint8(24),
	299: uint8(24),
	300: uint8(24),
	301: uint8(24),
	302: uint8(24),
	303: uint8(24),
	304: uint8(25),
	305: uint8(25),
	306: uint8(25),
	307: uint8(25),
	308: uint8(25),
	309: uint8(25),
	310: uint8(25),
	311: uint8(25),
	312: uint8(25),
	313: uint8(25),
	314: uint8(25),
	315: uint8(25),
	316: uint8(25),
	317: uint8(25),
	318: uint8(25),
	319: uint8(25),
	320: uint8(26),
	321: uint8(26),
	322: uint8(26),
	323: uint8(26),
	324: uint8(26),
	325: uint8(26),
	326: uint8(26),
	327: uint8(26),
	328: uint8(26),
	329: uint8(26),
	330: uint8(26),
	331: uint8(26),
	332: uint8(26),
	333: uint8(26),
	334: uint8(26),
	335: uint8(26),
	336: uint8(26),
	337: uint8(26),
	338: uint8(26),
	339: uint8(26),
	340: uint8(26),
	341: uint8(26),
	342: uint8(26),
	343: uint8(26),
	344: uint8(26),
	345: uint8(26),
	346: uint8(26),
	347: uint8(26),
	348: uint8(26),
	349: uint8(26),
	350: uint8(26),
	351: uint8(26),
	352: uint8(27),
	353: uint8(27),
	354: uint8(27),
	355: uint8(27),
	356: uint8(27),
	357: uint8(27),
	358: uint8(27),
	359: uint8(27),
	360: uint8(27),
	361: uint8(27),
	362: uint8(27),
	363: uint8(27),
	364: uint8(27),
	365: uint8(27),
	366: uint8(27),
	367: uint8(27),
	368: uint8(27),
	369: uint8(27),
	370: uint8(27),
	371: uint8(27),
	372: uint8(27),
	373: uint8(27),
	374: uint8(27),
	375: uint8(27),
	376: uint8(27),
	377: uint8(27),
	378: uint8(27),
	379: uint8(27),
	380: uint8(27),
	381: uint8(27),
	382: uint8(27),
	383: uint8(27),
	384: uint8(28),
	385: uint8(28),
	386: uint8(28),
	387: uint8(28),
	388: uint8(28),
	389: uint8(28),
	390: uint8(28),
	391: uint8(28),
	392: uint8(28),
	393: uint8(28),
	394: uint8(28),
	395: uint8(28),
	396: uint8(28),
	397: uint8(28),
	398: uint8(28),
	399: uint8(28),
	400: uint8(28),
	401: uint8(28),
	402: uint8(28),
	403: uint8(28),
	404: uint8(28),
	405: uint8(28),
	406: uint8(28),
	407: uint8(28),
	408: uint8(28),
	409: uint8(28),
	410: uint8(28),
	411: uint8(28),
	412: uint8(28),
	413: uint8(28),
	414: uint8(28),
	415: uint8(28),
	416: uint8(28),
	417: uint8(28),
	418: uint8(28),
	419: uint8(28),
	420: uint8(28),
	421: uint8(28),
	422: uint8(28),
	423: uint8(28),
	424: uint8(28),
	425: uint8(28),
	426: uint8(28),
	427: uint8(28),
	428: uint8(28),
	429: uint8(28),
	430: uint8(28),
	431: uint8(28),
	432: uint8(28),
	433: uint8(28),
	434: uint8(28),
	435: uint8(28),
	436: uint8(28),
	437: uint8(28),
	438: uint8(28),
	439: uint8(28),
	440: uint8(28),
	441: uint8(28),
	442: uint8(28),
	443: uint8(28),
	444: uint8(28),
	445: uint8(28),
	446: uint8(28),
	447: uint8(28),
	448: uint8(29),
	449: uint8(29),
	450: uint8(29),
	451: uint8(29),
	452: uint8(29),
	453: uint8(29),
	454: uint8(29),
	455: uint8(29),
	456: uint8(29),
	457: uint8(29),
	458: uint8(29),
	459: uint8(29),
	460: uint8(29),
	461: uint8(29),
	462: uint8(29),
	463: uint8(29),
	464: uint8(29),
	465: uint8(29),
	466: uint8(29),
	467: uint8(29),
	468: uint8(29),
	469: uint8(29),
	470: uint8(29),
	471: uint8(29),
	472: uint8(29),
	473: uint8(29),
	474: uint8(29),
	475: uint8(29),
	476: uint8(29),
	477: uint8(29),
	478: uint8(29),
	479: uint8(29),
	480: uint8(29),
	481: uint8(29),
	482: uint8(29),
	483: uint8(29),
	484: uint8(29),
	485: uint8(29),
	486: uint8(29),
	487: uint8(29),
	488: uint8(29),
	489: uint8(29),
	490: uint8(29),
	491: uint8(29),
	492: uint8(29),
	493: uint8(29),
	494: uint8(29),
	495: uint8(29),
	496: uint8(29),
	497: uint8(29),
	498: uint8(29),
	499: uint8(29),
	500: uint8(29),
	501: uint8(29),
	502: uint8(29),
	503: uint8(29),
	504: uint8(29),
	505: uint8(29),
	506: uint8(29),
	507: uint8(29),
	508: uint8(29),
	509: uint8(29),
	510: uint8(29),
	511: uint8(29),
}

var _length_code = [256]uch{
	1:   uint8(1),
	2:   uint8(2),
	3:   uint8(3),
	4:   uint8(4),
	5:   uint8(5),
	6:   uint8(6),
	7:   uint8(7),
	8:   uint8(8),
	9:   uint8(8),
	10:  uint8(9),
	11:  uint8(9),
	12:  uint8(10),
	13:  uint8(10),
	14:  uint8(11),
	15:  uint8(11),
	16:  uint8(12),
	17:  uint8(12),
	18:  uint8(12),
	19:  uint8(12),
	20:  uint8(13),
	21:  uint8(13),
	22:  uint8(13),
	23:  uint8(13),
	24:  uint8(14),
	25:  uint8(14),
	26:  uint8(14),
	27:  uint8(14),
	28:  uint8(15),
	29:  uint8(15),
	30:  uint8(15),
	31:  uint8(15),
	32:  uint8(16),
	33:  uint8(16),
	34:  uint8(16),
	35:  uint8(16),
	36:  uint8(16),
	37:  uint8(16),
	38:  uint8(16),
	39:  uint8(16),
	40:  uint8(17),
	41:  uint8(17),
	42:  uint8(17),
	43:  uint8(17),
	44:  uint8(17),
	45:  uint8(17),
	46:  uint8(17),
	47:  uint8(17),
	48:  uint8(18),
	49:  uint8(18),
	50:  uint8(18),
	51:  uint8(18),
	52:  uint8(18),
	53:  uint8(18),
	54:  uint8(18),
	55:  uint8(18),
	56:  uint8(19),
	57:  uint8(19),
	58:  uint8(19),
	59:  uint8(19),
	60:  uint8(19),
	61:  uint8(19),
	62:  uint8(19),
	63:  uint8(19),
	64:  uint8(20),
	65:  uint8(20),
	66:  uint8(20),
	67:  uint8(20),
	68:  uint8(20),
	69:  uint8(20),
	70:  uint8(20),
	71:  uint8(20),
	72:  uint8(20),
	73:  uint8(20),
	74:  uint8(20),
	75:  uint8(20),
	76:  uint8(20),
	77:  uint8(20),
	78:  uint8(20),
	79:  uint8(20),
	80:  uint8(21),
	81:  uint8(21),
	82:  uint8(21),
	83:  uint8(21),
	84:  uint8(21),
	85:  uint8(21),
	86:  uint8(21),
	87:  uint8(21),
	88:  uint8(21),
	89:  uint8(21),
	90:  uint8(21),
	91:  uint8(21),
	92:  uint8(21),
	93:  uint8(21),
	94:  uint8(21),
	95:  uint8(21),
	96:  uint8(22),
	97:  uint8(22),
	98:  uint8(22),
	99:  uint8(22),
	100: uint8(22),
	101: uint8(22),
	102: uint8(22),
	103: uint8(22),
	104: uint8(22),
	105: uint8(22),
	106: uint8(22),
	107: uint8(22),
	108: uint8(22),
	109: uint8(22),
	110: uint8(22),
	111: uint8(22),
	112: uint8(23),
	113: uint8(23),
	114: uint8(23),
	115: uint8(23),
	116: uint8(23),
	117: uint8(23),
	118: uint8(23),
	119: uint8(23),
	120: uint8(23),
	121: uint8(23),
	122: uint8(23),
	123: uint8(23),
	124: uint8(23),
	125: uint8(23),
	126: uint8(23),
	127: uint8(23),
	128: uint8(24),
	129: uint8(24),
	130: uint8(24),
	131: uint8(24),
	132: uint8(24),
	133: uint8(24),
	134: uint8(24),
	135: uint8(24),
	136: uint8(24),
	137: uint8(24),
	138: uint8(24),
	139: uint8(24),
	140: uint8(24),
	141: uint8(24),
	142: uint8(24),
	143: uint8(24),
	144: uint8(24),
	145: uint8(24),
	146: uint8(24),
	147: uint8(24),
	148: uint8(24),
	149: uint8(24),
	150: uint8(24),
	151: uint8(24),
	152: uint8(24),
	153: uint8(24),
	154: uint8(24),
	155: uint8(24),
	156: uint8(24),
	157: uint8(24),
	158: uint8(24),
	159: uint8(24),
	160: uint8(25),
	161: uint8(25),
	162: uint8(25),
	163: uint8(25),
	164: uint8(25),
	165: uint8(25),
	166: uint8(25),
	167: uint8(25),
	168: uint8(25),
	169: uint8(25),
	170: uint8(25),
	171: uint8(25),
	172: uint8(25),
	173: uint8(25),
	174: uint8(25),
	175: uint8(25),
	176: uint8(25),
	177: uint8(25),
	178: uint8(25),
	179: uint8(25),
	180: uint8(25),
	181: uint8(25),
	182: uint8(25),
	183: uint8(25),
	184: uint8(25),
	185: uint8(25),
	186: uint8(25),
	187: uint8(25),
	188: uint8(25),
	189: uint8(25),
	190: uint8(25),
	191: uint8(25),
	192: uint8(26),
	193: uint8(26),
	194: uint8(26),
	195: uint8(26),
	196: uint8(26),
	197: uint8(26),
	198: uint8(26),
	199: uint8(26),
	200: uint8(26),
	201: uint8(26),
	202: uint8(26),
	203: uint8(26),
	204: uint8(26),
	205: uint8(26),
	206: uint8(26),
	207: uint8(26),
	208: uint8(26),
	209: uint8(26),
	210: uint8(26),
	211: uint8(26),
	212: uint8(26),
	213: uint8(26),
	214: uint8(26),
	215: uint8(26),
	216: uint8(26),
	217: uint8(26),
	218: uint8(26),
	219: uint8(26),
	220: uint8(26),
	221: uint8(26),
	222: uint8(26),
	223: uint8(26),
	224: uint8(27),
	225: uint8(27),
	226: uint8(27),
	227: uint8(27),
	228: uint8(27),
	229: uint8(27),
	230: uint8(27),
	231: uint8(27),
	232: uint8(27),
	233: uint8(27),
	234: uint8(27),
	235: uint8(27),
	236: uint8(27),
	237: uint8(27),
	238: uint8(27),
	239: uint8(27),
	240: uint8(27),
	241: uint8(27),
	242: uint8(27),
	243: uint8(27),
	244: uint8(27),
	245: uint8(27),
	246: uint8(27),
	247: uint8(27),
	248: uint8(27),
	249: uint8(27),
	250: uint8(27),
	251: uint8(27),
	252: uint8(27),
	253: uint8(27),
	254: uint8(27),
	255: uint8(28),
}

var deflate_copyright = [69]int8{' ', 'd', 'e', 'f', 'l', 'a', 't', 'e', ' ', '1', '.', '2', '.', '1', '1', ' ', 'C', 'o', 'p', 'y', 'r', 'i', 'g', 'h', 't', ' ', '1', '9', '9', '5', '-', '2', '0', '1', '7', ' ', 'J', 'e', 'a', 'n', '-', 'l', 'o', 'u', 'p', ' ', 'G', 'a', 'i', 'l', 'l', 'y', ' ', 'a', 'n', 'd', ' ', 'M', 'a', 'r', 'k', ' ', 'A', 'd', 'l', 'e', 'r', ' '}

/*
GT_OFF(x), where x is an unsigned value, is true if x > maximum z_off64_t

	value -- needed when comparing unsigned to z_off64_t, which is signed
	(possible z_off64_t types off_t, off64_t, and long are all signed)
*/
var z_errmsg = [10]uintptr{
	0: __ccgo_ts + 7,
	1: __ccgo_ts + 23,
	2: __ccgo_ts + 34,
	3: __ccgo_ts + 35,
	4: __ccgo_ts + 46,
	5: __ccgo_ts + 59,
	6: __ccgo_ts + 70,
	7: __ccgo_ts + 90,
	8: __ccgo_ts + 103,
	9: __ccgo_ts + 34,
}

var __ccgo_ts = (*reflect.StringHeader)(unsafe.Pointer(&__ccgo_ts1)).Data

var __ccgo_ts1 = "1.2.11\x00need dictionary\x00stream end\x00\x00file error\x00stream error\x00data error\x00insufficient memory\x00buffer error\x00incompatible version\x00"
