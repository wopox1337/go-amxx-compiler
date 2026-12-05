// Code generated for linux/amd64 by 'ccgo --package-name=engine --no-packed-warning -DHAVE_STDINT_H -D_GNU_SOURCE -DNO_MAIN -DLINUX -I. -o core_linux_amd64.go sc1.c sc2.c sc3.c sc4.c sc5.c sc6.c sc7.c scvars.c scmemfil.c scstate.c sclist.c sci18n.c libpawnc.c memfile.c sp_symhash.c', DO NOT EDIT.

//go:build linux && amd64

package engine

import (
	"math"
	"reflect"
	"unsafe"

	"modernc.org/libc"
)

var _ = math.Pi
var _ reflect.Type
var _ unsafe.Pointer

const AMX_COMPACTMARGIN = 64
const AMX_FLAG_BROWSE = 0x4000
const AMX_FLAG_BYTEOPC = 0x08
const AMX_FLAG_COMPACT = 0x04
const AMX_FLAG_DEBUG = 0x02
const AMX_FLAG_JITC = 0x2000
const AMX_FLAG_NOCHECKS = 0x10
const AMX_FLAG_NTVREG = 0x1000
const AMX_FLAG_RELOC = 0x8000
const AMX_MAGIC = 0xf1e0
const AMX_USERNUM = 4
const ARG_MAX = 131072
const BC_BASE_MAX = 99
const BC_DIM_MAX = 2048
const BC_SCALE_MAX = 99
const BC_STRING_MAX = 1000
const BIG_ENDIAN = "__BIG_ENDIAN"
const BUFSIZ = 1024
const BYTE_ORDER = "__BYTE_ORDER"
const CHARCLASS_NAME_MAX = 14
const CHAR_BIT = 8
const CHAR_MAX = 127
const CLOCKS_PER_SEC = 1000000
const CLOCK_BOOTTIME = 7
const CLOCK_BOOTTIME_ALARM = 9
const CLOCK_MONOTONIC = 1
const CLOCK_MONOTONIC_COARSE = 6
const CLOCK_MONOTONIC_RAW = 4
const CLOCK_PROCESS_CPUTIME_ID = 2
const CLOCK_REALTIME = 0
const CLOCK_REALTIME_ALARM = 8
const CLOCK_REALTIME_COARSE = 5
const CLOCK_SGI_CYCLE = 10
const CLOCK_TAI = 11
const CLOCK_THREAD_CPUTIME_ID = 3
const COLL_WEIGHTS_MAX = 2
const CTRL_CHAR = 94
const CUR_FILE_VERSION = 8
const DELAYTIMER_MAX = 0x7fffffff
const DIRECTORY_SEP_CHAR = '/'
const DIRECTORY_SEP_STR = "/"
const DIRSEP_CHAR = 47
const EXIT_FAILURE = 1
const EXIT_SUCCESS = 0
const EXPR_NEST_MAX = 32
const FALSE = 0
const FD_SETSIZE = 1024
const FILENAME_MAX = 4096
const FILESIZEBITS = 64
const FIXEDTAG = 1073741824
const FOPEN_MAX = 1000
const F_LOCK = 1
const F_OK = 0
const F_TEST = 3
const F_TLOCK = 2
const F_ULOCK = 0
const HAVE_STDINT_H = 1
const HOST_NAME_MAX = 255
const INT16_MAX = 0x7fff
const INT32_MAX = 2147483647
const INT64_MAX = 0x7fffffffffffffff
const INT8_MAX = 0x7f
const INTMAX_MAX = "INT64_MAX"
const INTMAX_MIN = "INT64_MIN"
const INTPTR_MAX = "INT64_MAX"
const INTPTR_MIN = "INT64_MIN"
const INT_FAST16_MAX = "INT32_MAX"
const INT_FAST16_MIN = "INT32_MIN"
const INT_FAST32_MAX = "INT32_MAX"
const INT_FAST32_MIN = "INT32_MIN"
const INT_FAST64_MAX = "INT64_MAX"
const INT_FAST64_MIN = "INT64_MIN"
const INT_FAST8_MAX = "INT8_MAX"
const INT_FAST8_MIN = "INT8_MIN"
const INT_LEAST16_MAX = "INT16_MAX"
const INT_LEAST16_MIN = "INT16_MIN"
const INT_LEAST32_MAX = "INT32_MAX"
const INT_LEAST32_MIN = "INT32_MIN"
const INT_LEAST64_MAX = "INT64_MAX"
const INT_LEAST64_MIN = "INT64_MIN"
const INT_LEAST8_MAX = "INT8_MAX"
const INT_LEAST8_MIN = "INT8_MIN"
const INT_MAX = 2147483647
const IOV_MAX = 1024
const LINE_MAX = 4096
const LINUX = 1
const LITTLE_ENDIAN = "__LITTLE_ENDIAN"
const LLONG_MAX = 0x7fffffffffffffff
const LOGIN_NAME_MAX = 256
const LONG_BIT = 64
const LONG_MAX = "__LONG_MAX"
const L_INCR = 1
const L_SET = 0
const L_XTND = 2
const L_ctermid = 20
const L_cuserid = 20
const L_tmpnam = 20
const MAXCODEPAGE = 12
const MAXTAGS = 16
const MAX_OPTIONS = 100
const MB_LEN_MAX = 4
const MIN_AMX_VERSION = 8
const MIN_FILE_VERSION = 6
const MQ_PRIO_MAX = 32768
const NAME_MAX = 255
const NGROUPS_MAX = 32
const NL_ARGMAX = 9
const NL_LANGMAX = 32
const NL_MSGMAX = 32767
const NL_NMAX = 16
const NL_SETMAX = 255
const NL_TEXTMAX = 2048
const NO_MAIN = 1
const NZERO = 20
const PAGESIZE = 4096
const PAGE_SIZE = "PAGESIZE"
const PATH_MAX = 4096
const PAWN_CELL_SIZE = 32
const PDP_ENDIAN = "__PDP_ENDIAN"
const PIPE_BUF = 4096
const POSIX_CLOSE_RESTART = 0
const PREPROC_TERM = '\x7f'
const PTHREAD_DESTRUCTOR_ITERATIONS = 4
const PTHREAD_KEYS_MAX = 128
const PTHREAD_STACK_MIN = 2048
const PTRDIFF_MAX = "INT64_MAX"
const PTRDIFF_MIN = "INT64_MIN"
const PUBLICTAG = 2147483648
const PUBLIC_CHAR = 64
const P_tmpdir = "/tmp/pawn.XXXXXX"
const RAND_MAX = 0x7fffffff
const RE_DUP_MAX = 255
const R_OK = 4
const SCHAR_MAX = 127
const SC_VDECL = "extern"
const SEEK_DATA = 3
const SEEK_HOLE = 4
const SEM_NSEMS_MAX = 256
const SEM_VALUE_MAX = 0x7fffffff
const SHRT_MAX = 32767
const SIG_ATOMIC_MAX = "INT32_MAX"
const SIG_ATOMIC_MIN = "INT32_MIN"
const SIZE_MAX = "UINT64_MAX"
const SSIZE_MAX = "LONG_MAX"
const STDERR_FILENO = 2
const STDIN_FILENO = 0
const STDOUT_FILENO = 1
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
const TIMER_ABSTIME = 1
const TIME_UTC = 1
const TMP_MAX = 10000
const TRUE = 1
const TTY_NAME_MAX = 32
const TZNAME_MAX = 6
const UCHAR_MAX = 255
const UINT16_MAX = 0xffff
const UINT32_MAX = "0xffffffffu"
const UINT64_MAX = "0xffffffffffffffffu"
const UINT8_MAX = 0xff
const UINTMAX_MAX = "UINT64_MAX"
const UINTPTR_MAX = "UINT64_MAX"
const UINT_FAST16_MAX = "UINT32_MAX"
const UINT_FAST32_MAX = "UINT32_MAX"
const UINT_FAST64_MAX = "UINT64_MAX"
const UINT_FAST8_MAX = "UINT8_MAX"
const UINT_LEAST16_MAX = "UINT16_MAX"
const UINT_LEAST32_MAX = "UINT32_MAX"
const UINT_LEAST64_MAX = "UINT64_MAX"
const UINT_LEAST8_MAX = "UINT8_MAX"
const UINT_MAX = 0xffffffff
const USHRT_MAX = 0xffff
const VERSION_INT = 778
const VERSION_STR = "3.0.3367-amxx"
const WINT_MAX = "UINT32_MAX"
const WINT_MIN = 0
const WNOHANG = 1
const WORD_BIT = 32
const WUNTRACED = 2
const W_OK = 2
const X_OK = 1
const _CS_GNU_LIBC_VERSION = 2
const _CS_GNU_LIBPTHREAD_VERSION = 3
const _CS_PATH = 0
const _CS_POSIX_V5_WIDTH_RESTRICTED_ENVS = 4
const _CS_POSIX_V6_ILP32_OFF32_CFLAGS = 1116
const _CS_POSIX_V6_ILP32_OFF32_LDFLAGS = 1117
const _CS_POSIX_V6_ILP32_OFF32_LIBS = 1118
const _CS_POSIX_V6_ILP32_OFF32_LINTFLAGS = 1119
const _CS_POSIX_V6_ILP32_OFFBIG_CFLAGS = 1120
const _CS_POSIX_V6_ILP32_OFFBIG_LDFLAGS = 1121
const _CS_POSIX_V6_ILP32_OFFBIG_LIBS = 1122
const _CS_POSIX_V6_ILP32_OFFBIG_LINTFLAGS = 1123
const _CS_POSIX_V6_LP64_OFF64_CFLAGS = 1124
const _CS_POSIX_V6_LP64_OFF64_LDFLAGS = 1125
const _CS_POSIX_V6_LP64_OFF64_LIBS = 1126
const _CS_POSIX_V6_LP64_OFF64_LINTFLAGS = 1127
const _CS_POSIX_V6_LPBIG_OFFBIG_CFLAGS = 1128
const _CS_POSIX_V6_LPBIG_OFFBIG_LDFLAGS = 1129
const _CS_POSIX_V6_LPBIG_OFFBIG_LIBS = 1130
const _CS_POSIX_V6_LPBIG_OFFBIG_LINTFLAGS = 1131
const _CS_POSIX_V6_WIDTH_RESTRICTED_ENVS = 1
const _CS_POSIX_V7_ILP32_OFF32_CFLAGS = 1132
const _CS_POSIX_V7_ILP32_OFF32_LDFLAGS = 1133
const _CS_POSIX_V7_ILP32_OFF32_LIBS = 1134
const _CS_POSIX_V7_ILP32_OFF32_LINTFLAGS = 1135
const _CS_POSIX_V7_ILP32_OFFBIG_CFLAGS = 1136
const _CS_POSIX_V7_ILP32_OFFBIG_LDFLAGS = 1137
const _CS_POSIX_V7_ILP32_OFFBIG_LIBS = 1138
const _CS_POSIX_V7_ILP32_OFFBIG_LINTFLAGS = 1139
const _CS_POSIX_V7_LP64_OFF64_CFLAGS = 1140
const _CS_POSIX_V7_LP64_OFF64_LDFLAGS = 1141
const _CS_POSIX_V7_LP64_OFF64_LIBS = 1142
const _CS_POSIX_V7_LP64_OFF64_LINTFLAGS = 1143
const _CS_POSIX_V7_LPBIG_OFFBIG_CFLAGS = 1144
const _CS_POSIX_V7_LPBIG_OFFBIG_LDFLAGS = 1145
const _CS_POSIX_V7_LPBIG_OFFBIG_LIBS = 1146
const _CS_POSIX_V7_LPBIG_OFFBIG_LINTFLAGS = 1147
const _CS_POSIX_V7_THREADS_CFLAGS = 1150
const _CS_POSIX_V7_THREADS_LDFLAGS = 1151
const _CS_POSIX_V7_WIDTH_RESTRICTED_ENVS = 5
const _CS_V6_ENV = 1148
const _CS_V7_ENV = 1149
const _GNU_SOURCE = 1
const _IOFBF = 0
const _IOLBF = 1
const _IONBF = 2
const _LP64 = 1
const _MAX_PATH = "PATH_MAX"
const _PC_2_SYMLINKS = 20
const _PC_ALLOC_SIZE_MIN = 18
const _PC_ASYNC_IO = 10
const _PC_CHOWN_RESTRICTED = 6
const _PC_FILESIZEBITS = 13
const _PC_LINK_MAX = 0
const _PC_MAX_CANON = 1
const _PC_MAX_INPUT = 2
const _PC_NAME_MAX = 3
const _PC_NO_TRUNC = 7
const _PC_PATH_MAX = 4
const _PC_PIPE_BUF = 5
const _PC_PRIO_IO = 11
const _PC_REC_INCR_XFER_SIZE = 14
const _PC_REC_MAX_XFER_SIZE = 15
const _PC_REC_MIN_XFER_SIZE = 16
const _PC_REC_XFER_ALIGN = 17
const _PC_SOCK_MAXBUF = 12
const _PC_SYMLINK_MAX = 19
const _PC_SYNC_IO = 9
const _PC_VDISABLE = 8
const _POSIX2_BC_BASE_MAX = 99
const _POSIX2_BC_DIM_MAX = 2048
const _POSIX2_BC_SCALE_MAX = 99
const _POSIX2_BC_STRING_MAX = 1000
const _POSIX2_CHARCLASS_NAME_MAX = 14
const _POSIX2_COLL_WEIGHTS_MAX = 2
const _POSIX2_C_BIND = "_POSIX_VERSION"
const _POSIX2_EXPR_NEST_MAX = 32
const _POSIX2_LINE_MAX = 2048
const _POSIX2_RE_DUP_MAX = 255
const _POSIX2_VERSION = "_POSIX_VERSION"
const _POSIX_ADVISORY_INFO = "_POSIX_VERSION"
const _POSIX_AIO_LISTIO_MAX = 2
const _POSIX_AIO_MAX = 1
const _POSIX_ARG_MAX = 4096
const _POSIX_ASYNCHRONOUS_IO = "_POSIX_VERSION"
const _POSIX_BARRIERS = "_POSIX_VERSION"
const _POSIX_CHILD_MAX = 25
const _POSIX_CHOWN_RESTRICTED = 1
const _POSIX_CLOCKRES_MIN = 20000000
const _POSIX_CLOCK_SELECTION = "_POSIX_VERSION"
const _POSIX_CPUTIME = "_POSIX_VERSION"
const _POSIX_DELAYTIMER_MAX = 32
const _POSIX_FSYNC = "_POSIX_VERSION"
const _POSIX_HOST_NAME_MAX = 255
const _POSIX_IPV6 = "_POSIX_VERSION"
const _POSIX_JOB_CONTROL = 1
const _POSIX_LINK_MAX = 8
const _POSIX_LOGIN_NAME_MAX = 9
const _POSIX_MAPPED_FILES = "_POSIX_VERSION"
const _POSIX_MAX_CANON = 255
const _POSIX_MAX_INPUT = 255
const _POSIX_MEMLOCK = "_POSIX_VERSION"
const _POSIX_MEMLOCK_RANGE = "_POSIX_VERSION"
const _POSIX_MEMORY_PROTECTION = "_POSIX_VERSION"
const _POSIX_MESSAGE_PASSING = "_POSIX_VERSION"
const _POSIX_MONOTONIC_CLOCK = "_POSIX_VERSION"
const _POSIX_MQ_OPEN_MAX = 8
const _POSIX_MQ_PRIO_MAX = 32
const _POSIX_NAME_MAX = 14
const _POSIX_NGROUPS_MAX = 8
const _POSIX_NO_TRUNC = 1
const _POSIX_OPEN_MAX = 20
const _POSIX_PATH_MAX = 256
const _POSIX_PIPE_BUF = 512
const _POSIX_RAW_SOCKETS = "_POSIX_VERSION"
const _POSIX_READER_WRITER_LOCKS = "_POSIX_VERSION"
const _POSIX_REALTIME_SIGNALS = "_POSIX_VERSION"
const _POSIX_REGEXP = 1
const _POSIX_RE_DUP_MAX = 255
const _POSIX_RTSIG_MAX = 8
const _POSIX_SAVED_IDS = 1
const _POSIX_SEMAPHORES = "_POSIX_VERSION"
const _POSIX_SEM_NSEMS_MAX = 256
const _POSIX_SEM_VALUE_MAX = 32767
const _POSIX_SHARED_MEMORY_OBJECTS = "_POSIX_VERSION"
const _POSIX_SHELL = 1
const _POSIX_SIGQUEUE_MAX = 32
const _POSIX_SPAWN = "_POSIX_VERSION"
const _POSIX_SPIN_LOCKS = "_POSIX_VERSION"
const _POSIX_SSIZE_MAX = 32767
const _POSIX_SS_REPL_MAX = 4
const _POSIX_STREAM_MAX = 8
const _POSIX_SYMLINK_MAX = 255
const _POSIX_SYMLOOP_MAX = 8
const _POSIX_THREADS = "_POSIX_VERSION"
const _POSIX_THREAD_ATTR_STACKADDR = "_POSIX_VERSION"
const _POSIX_THREAD_ATTR_STACKSIZE = "_POSIX_VERSION"
const _POSIX_THREAD_CPUTIME = "_POSIX_VERSION"
const _POSIX_THREAD_DESTRUCTOR_ITERATIONS = 4
const _POSIX_THREAD_KEYS_MAX = 128
const _POSIX_THREAD_PRIORITY_SCHEDULING = "_POSIX_VERSION"
const _POSIX_THREAD_PROCESS_SHARED = "_POSIX_VERSION"
const _POSIX_THREAD_SAFE_FUNCTIONS = "_POSIX_VERSION"
const _POSIX_THREAD_THREADS_MAX = 64
const _POSIX_TIMEOUTS = "_POSIX_VERSION"
const _POSIX_TIMERS = "_POSIX_VERSION"
const _POSIX_TIMER_MAX = 32
const _POSIX_TRACE_EVENT_NAME_MAX = 30
const _POSIX_TRACE_NAME_MAX = 8
const _POSIX_TRACE_SYS_MAX = 8
const _POSIX_TRACE_USER_EVENT_MAX = 32
const _POSIX_TTY_NAME_MAX = 9
const _POSIX_TZNAME_MAX = 6
const _POSIX_V6_LP64_OFF64 = 1
const _POSIX_V7_LP64_OFF64 = 1
const _POSIX_VDISABLE = 0
const _POSIX_VERSION = 200809
const _SC_2_CHAR_TERM = 95
const _SC_2_C_BIND = 47
const _SC_2_C_DEV = 48
const _SC_2_FORT_DEV = 49
const _SC_2_FORT_RUN = 50
const _SC_2_LOCALEDEF = 52
const _SC_2_PBS = 168
const _SC_2_PBS_ACCOUNTING = 169
const _SC_2_PBS_CHECKPOINT = 175
const _SC_2_PBS_LOCATE = 170
const _SC_2_PBS_MESSAGE = 171
const _SC_2_PBS_TRACK = 172
const _SC_2_SW_DEV = 51
const _SC_2_UPE = 97
const _SC_2_VERSION = 46
const _SC_ADVISORY_INFO = 132
const _SC_AIO_LISTIO_MAX = 23
const _SC_AIO_MAX = 24
const _SC_AIO_PRIO_DELTA_MAX = 25
const _SC_ARG_MAX = 0
const _SC_ASYNCHRONOUS_IO = 12
const _SC_ATEXIT_MAX = 87
const _SC_AVPHYS_PAGES = 86
const _SC_BARRIERS = 133
const _SC_BC_BASE_MAX = 36
const _SC_BC_DIM_MAX = 37
const _SC_BC_SCALE_MAX = 38
const _SC_BC_STRING_MAX = 39
const _SC_CHILD_MAX = 1
const _SC_CLK_TCK = 2
const _SC_CLOCK_SELECTION = 137
const _SC_COLL_WEIGHTS_MAX = 40
const _SC_CPUTIME = 138
const _SC_DELAYTIMER_MAX = 26
const _SC_EXPR_NEST_MAX = 42
const _SC_FSYNC = 15
const _SC_GETGR_R_SIZE_MAX = 69
const _SC_GETPW_R_SIZE_MAX = 70
const _SC_HOST_NAME_MAX = 180
const _SC_IOV_MAX = 60
const _SC_IPV6 = 235
const _SC_JOB_CONTROL = 7
const _SC_LINE_MAX = 43
const _SC_LOGIN_NAME_MAX = 71
const _SC_MAPPED_FILES = 16
const _SC_MEMLOCK = 17
const _SC_MEMLOCK_RANGE = 18
const _SC_MEMORY_PROTECTION = 19
const _SC_MESSAGE_PASSING = 20
const _SC_MINSIGSTKSZ = 249
const _SC_MONOTONIC_CLOCK = 149
const _SC_MQ_OPEN_MAX = 27
const _SC_MQ_PRIO_MAX = 28
const _SC_NGROUPS_MAX = 3
const _SC_NPROCESSORS_CONF = 83
const _SC_NPROCESSORS_ONLN = 84
const _SC_NZERO = 109
const _SC_OPEN_MAX = 4
const _SC_PAGESIZE = 30
const _SC_PAGE_SIZE = 30
const _SC_PASS_MAX = 88
const _SC_PHYS_PAGES = 85
const _SC_PRIORITIZED_IO = 13
const _SC_PRIORITY_SCHEDULING = 10
const _SC_RAW_SOCKETS = 236
const _SC_READER_WRITER_LOCKS = 153
const _SC_REALTIME_SIGNALS = 9
const _SC_REGEXP = 155
const _SC_RE_DUP_MAX = 44
const _SC_RTSIG_MAX = 31
const _SC_SAVED_IDS = 8
const _SC_SEMAPHORES = 21
const _SC_SEM_NSEMS_MAX = 32
const _SC_SEM_VALUE_MAX = 33
const _SC_SHARED_MEMORY_OBJECTS = 22
const _SC_SHELL = 157
const _SC_SIGQUEUE_MAX = 34
const _SC_SIGSTKSZ = 250
const _SC_SPAWN = 159
const _SC_SPIN_LOCKS = 154
const _SC_SPORADIC_SERVER = 160
const _SC_SS_REPL_MAX = 241
const _SC_STREAMS = 174
const _SC_STREAM_MAX = 5
const _SC_SYMLOOP_MAX = 173
const _SC_SYNCHRONIZED_IO = 14
const _SC_THREADS = 67
const _SC_THREAD_ATTR_STACKADDR = 77
const _SC_THREAD_ATTR_STACKSIZE = 78
const _SC_THREAD_CPUTIME = 139
const _SC_THREAD_DESTRUCTOR_ITERATIONS = 73
const _SC_THREAD_KEYS_MAX = 74
const _SC_THREAD_PRIORITY_SCHEDULING = 79
const _SC_THREAD_PRIO_INHERIT = 80
const _SC_THREAD_PRIO_PROTECT = 81
const _SC_THREAD_PROCESS_SHARED = 82
const _SC_THREAD_ROBUST_PRIO_INHERIT = 247
const _SC_THREAD_ROBUST_PRIO_PROTECT = 248
const _SC_THREAD_SAFE_FUNCTIONS = 68
const _SC_THREAD_SPORADIC_SERVER = 161
const _SC_THREAD_STACK_MIN = 75
const _SC_THREAD_THREADS_MAX = 76
const _SC_TIMEOUTS = 164
const _SC_TIMERS = 11
const _SC_TIMER_MAX = 35
const _SC_TRACE = 181
const _SC_TRACE_EVENT_FILTER = 182
const _SC_TRACE_EVENT_NAME_MAX = 242
const _SC_TRACE_INHERIT = 183
const _SC_TRACE_LOG = 184
const _SC_TRACE_NAME_MAX = 243
const _SC_TRACE_SYS_MAX = 244
const _SC_TRACE_USER_EVENT_MAX = 245
const _SC_TTY_NAME_MAX = 72
const _SC_TYPED_MEMORY_OBJECTS = 165
const _SC_TZNAME_MAX = 6
const _SC_UIO_MAXIOV = 60
const _SC_V6_ILP32_OFF32 = 176
const _SC_V6_ILP32_OFFBIG = 177
const _SC_V6_LP64_OFF64 = 178
const _SC_V6_LPBIG_OFFBIG = 179
const _SC_V7_ILP32_OFF32 = 237
const _SC_V7_ILP32_OFFBIG = 238
const _SC_V7_LP64_OFF64 = 239
const _SC_V7_LPBIG_OFFBIG = 240
const _SC_VERSION = 29
const _SC_XBS5_ILP32_OFF32 = 125
const _SC_XBS5_ILP32_OFFBIG = 126
const _SC_XBS5_LP64_OFF64 = 127
const _SC_XBS5_LPBIG_OFFBIG = 128
const _SC_XOPEN_CRYPT = 92
const _SC_XOPEN_ENH_I18N = 93
const _SC_XOPEN_LEGACY = 129
const _SC_XOPEN_REALTIME = 130
const _SC_XOPEN_REALTIME_THREADS = 131
const _SC_XOPEN_SHM = 94
const _SC_XOPEN_STREAMS = 246
const _SC_XOPEN_UNIX = 91
const _SC_XOPEN_VERSION = 89
const _SC_XOPEN_XCU_VERSION = 90
const _SC_XOPEN_XPG2 = 98
const _SC_XOPEN_XPG3 = 99
const _SC_XOPEN_XPG4 = 100
const _XOPEN_ENH_I18N = 1
const _XOPEN_IOV_MAX = 16
const _XOPEN_NAME_MAX = 255
const _XOPEN_PATH_MAX = 1024
const _XOPEN_UNIX = 1
const _XOPEN_VERSION = 700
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
const __tm_gmtoff = "tm_gmtoff"
const __tm_zone = "tm_zone"
const alloca1 = "__builtin_alloca"
const flgDEPRECATED = 1
const iARRAY = 3
const iARRAYCELL = 5
const iARRAYCHAR = 6
const iCONSTEXPR = 8
const iEXPRESSION = 7
const iFUNCTN = 9
const iLABEL = 0
const iREFARRAY = 4
const iREFERENCE = 2
const iREFFUNC = 10
const iVARARGS = 11
const iVARIABLE = 1
const sCHARBITS = 8
const sCHKBOUNDS = 1
const sCOMP_STACK = 32
const sDEF_AMXSTACK = 4096
const sDEF_LITMAX = 500
const sDEF_PREFIX = "default.inc"
const sDIMEN_MAX = 4
const sDOCSEP = 1
const sENDREORDER = 2
const sEXPMAX = 19
const sEXPRMARK = 2
const sEXPRRELEASE = 3
const sEXPRSTART = 128
const sFORCESET = 1
const sGLOBAL = 0
const sIN_CSEG = 1
const sIN_DSEG = 2
const sLINEMAX = 4095
const sLOCAL = 1
const sMAXARGS = 127
const sNAMEMAX = 63
const sNOOPTIMIZE = 4
const sRESET = 0
const sSETFILE = 5
const sSETLINE = 4
const sSTARTREORDER = 1
const sSTATIC = 2
const sSYMBOLIC = 2
const static_assert = "_Static_assert"
const tASSERT = 281
const tBREAK = 282
const tCASE = 283
const tCHAR = 284
const tCONST = 285
const tCONTINUE = 286
const tDBLCOLON = 280
const tDBLDOT = 279
const tDEC = 277
const tDEFAULT = 287
const tDEFINED = 288
const tDO = 289
const tELLIPS = 278
const tELSE = 290
const tEMPTYBLOCK = 335
const tENDEXPR = 327
const tENUM = 291
const tEXIT = 292
const tEXPR = 334
const tFIRST = 256
const tFOR = 293
const tFORWARD = 294
const tGOTO = 295
const tIF = 296
const tINC = 276
const tINCLUDE = 321
const tLABEL = 331
const tLAST = 325
const tMEMFILE = 1
const tMIDDLE = 280
const tNATIVE = 297
const tNEW = 298
const tNUMBER = 328
const tOPERATOR = 299
const tPENDING_STRING = 333
const tPUBLIC = 300
const tRATIONAL = 329
const tRETURN = 301
const tSHL = 273
const tSHR = 275
const tSHRU = 274
const tSIZEOF = 302
const tSLEEP = 303
const tSTATE = 304
const tSTATIC = 305
const tSTOCK = 306
const tSTRING = 332
const tSWITCH = 307
const tSYMBOL = 330
const tTAGOF = 308
const tTERM = 326
const tWHILE = 309
const taADD = 259
const taAND = 264
const taDIV = 257
const taMOD = 258
const taMULT = 256
const taOR = 266
const taSHL = 261
const taSHR = 263
const taSHRU = 262
const taSUB = 260
const taXOR = 265
const tlAND = 268
const tlEQ = 269
const tlGE = 272
const tlLE = 271
const tlNE = 270
const tlOR = 267
const tpASSERT = 310
const tpDEFINE = 311
const tpELSE = 312
const tpELSEIF = 313
const tpEMIT = 314
const tpENDIF = 315
const tpENDINPUT = 316
const tpENDSCRPT = 317
const tpERROR = 318
const tpFILE = 319
const tpIF = 320
const tpLINE = 322
const tpPRAGMA = 323
const tpTRYINCLUDE = 324
const tpUNDEF = 325
const uCONST = 8
const uDEFINE = 1
const uENTRYFUNC = "entry"
const uENUMFIELD = 64
const uENUMROOT = 32
const uMAINFUNC = "main"
const uMISSING = 0x80
const uNATIVE = 32
const uPREDEF = 8
const uPROTOTYPED = 8
const uPUBLIC = 16
const uREAD = 2
const uRETNONE = 16
const uRETVALUE = 4
const uSIZEOF = 128
const uSTOCK = 64
const uTAGOF = 64
const uVISITED = 0x100
const uWRITTEN = 4
const xASSERTION = 2
const xBOUNDSERROR = 4
const xCALLBACKERR = 9
const xEXIT = 1
const xHEAPUNDERFLOW = 8
const xINVINSTR = 6
const xMEMACCESS = 5
const xSLEEP = 12
const xSTACKERROR = 3
const xSTACKUNDERFLOW = 7

type __builtin_va_list = uintptr

type __predefined_size_t = uint64

type __predefined_wchar_t = int32

type __predefined_ptrdiff_t = int64

type locale_t = uintptr

type va_list = uintptr

type size_t = uint64

type ssize_t = int64

type off_t = int64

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

type wchar_t = int32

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

type br_locate_fallback_func = uintptr

type intptr_t = int64

type pid_t = int32

type uid_t = uint32

type gid_t = uint32

type useconds_t = uint32

type time_t = int64

type timer_t = uintptr

type clockid_t = int32

type clock_t = int64

type timespec = struct {
	Ftv_sec  time_t
	Ftv_nsec int64
}

type tm = struct {
	Ftm_sec    int32
	Ftm_min    int32
	Ftm_hour   int32
	Ftm_mday   int32
	Ftm_mon    int32
	Ftm_year   int32
	Ftm_wday   int32
	Ftm_yday   int32
	Ftm_isdst  int32
	Ftm_gmtoff int64
	Ftm_zone   uintptr
}

type itimerspec = struct {
	Fit_interval timespec
	Fit_value    timespec
}

type __jmp_buf = [8]uint64

type jmp_buf = [1]__jmp_buf_tag

type __jmp_buf_tag = struct {
	F__jb __jmp_buf
	F__fl uint64
	F__ss [16]uint64
}

type sigjmp_buf = [1]__jmp_buf_tag

type uint16_t = uint16

type uint32_t = uint32

type uint64_t = uint64

type register_t = int64

type suseconds_t = int64

type int8_t = int8

type int16_t = int16

type int32_t = int32

type int64_t = int64

type u_int64_t = uint64

type mode_t = uint32

type nlink_t = uint64

type ino_t = uint64

type dev_t = uint64

type blksize_t = int64

type blkcnt_t = int64

type fsblkcnt_t = uint64

type fsfilcnt_t = uint64

type id_t = uint32

type key_t = int32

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

type timeval = struct {
	Ftv_sec  time_t
	Ftv_usec suseconds_t
}

type sigset_t = struct {
	F__bits [16]uint64
}

type __sigset_t = sigset_t

type fd_mask = uint64

type fd_set = struct {
	Ffds_bits [16]uint64
}

type uintptr_t = uint64

type intmax_t = int64

type uint8_t = uint8

type uintmax_t = uint64

type int_fast8_t = int8

type int_fast64_t = int64

type int_least8_t = int8

type int_least16_t = int16

type int_least32_t = int32

type int_least64_t = int64

type uint_fast8_t = uint8

type uint_fast64_t = uint64

type uint_least8_t = uint8

type uint_least16_t = uint16

type uint_least32_t = uint32

type uint_least64_t = uint64

type int_fast16_t = int32

type int_fast32_t = int32

type uint_fast16_t = uint32

type uint_fast32_t = uint32

type ucell = uint32

type cell = int32

type tagAMX = struct {
	Fbase       uintptr
	Fdata       uintptr
	Fcallback   AMX_CALLBACK
	Fdebug      AMX_DEBUG
	Fcip        cell
	Ffrm        cell
	Fhea        cell
	Fhlw        cell
	Fstk        cell
	Fstp        cell
	Fflags      int32
	Fusertags   [4]int64
	Fuserdata   [4]uintptr
	Ferror1     int32
	Fparamcount int32
	Fpri        cell
	Falt        cell
	Freset_stk  cell
	Freset_hea  cell
	Fsysreq_d   cell
	Freloc_size int32
	Fcode_size  int64
}

type AMX_NATIVE = uintptr

type AMX_CALLBACK = uintptr

type AMX_DEBUG = uintptr

type AMX_NATIVE_INFO = struct {
	Fname  uintptr
	Ffunc1 AMX_NATIVE
}

type tagAMX_NATIVE_INFO = AMX_NATIVE_INFO

type AMX_FUNCSTUB = struct {
	Faddress ucell
	Fname    [20]int8
}

type tagAMX_FUNCSTUB = AMX_FUNCSTUB

type AMX_FUNCSTUBNT = struct {
	Faddress ucell
	Fnameofs ucell
}

type tagFUNCSTUBNT = AMX_FUNCSTUBNT

type AMX = struct {
	Fbase       uintptr
	Fdata       uintptr
	Fcallback   AMX_CALLBACK
	Fdebug      AMX_DEBUG
	Fcip        cell
	Ffrm        cell
	Fhea        cell
	Fhlw        cell
	Fstk        cell
	Fstp        cell
	Fflags      int32
	Fusertags   [4]int64
	Fuserdata   [4]uintptr
	Ferror1     int32
	Fparamcount int32
	Fpri        cell
	Falt        cell
	Freset_stk  cell
	Freset_hea  cell
	Fsysreq_d   cell
	Freloc_size int32
	Fcode_size  int64
}

type AMX_HEADER = struct {
	Fsize         int32_t
	Fmagic        uint16_t
	Ffile_version int8
	Famx_version  int8
	Fflags        int16_t
	Fdefsize      int16_t
	Fcod          int32_t
	Fdat          int32_t
	Fhea          int32_t
	Fstp          int32_t
	Fcip          int32_t
	Fpublics      int32_t
	Fnatives      int32_t
	Flibraries    int32_t
	Fpubvars      int32_t
	Ftags         int32_t
	Fnametable    int32_t
}

type tagAMX_HEADER = AMX_HEADER

const AMX_ERR_NONE = 0
const AMX_ERR_EXIT = 1
const AMX_ERR_ASSERT = 2
const AMX_ERR_STACKERR = 3
const AMX_ERR_BOUNDS = 4
const AMX_ERR_MEMACCESS = 5
const AMX_ERR_INVINSTR = 6
const AMX_ERR_STACKLOW = 7
const AMX_ERR_HEAPLOW = 8
const AMX_ERR_CALLBACK = 9
const AMX_ERR_NATIVE = 10
const AMX_ERR_DIVIDE = 11
const AMX_ERR_SLEEP = 12
const AMX_ERR_INVSTATE = 13
const AMX_ERR_MEMORY = 16
const AMX_ERR_FORMAT = 17
const AMX_ERR_VERSION = 18
const AMX_ERR_NOTFOUND = 19
const AMX_ERR_INDEX = 20
const AMX_ERR_DEBUG = 21
const AMX_ERR_INIT = 22
const AMX_ERR_USERDATA = 23
const AMX_ERR_INIT_JIT = 24
const AMX_ERR_PARAMS = 25
const AMX_ERR_DOMAIN = 26
const AMX_ERR_GENERAL = 27

type stkitem = struct {
	Fi  [0]int32
	Fpv uintptr
}

type arginfo = struct {
	Fname       [64]int8
	Fident      int8
	Fusage      int8
	Ftags       uintptr
	Fnumtags    int32
	Fdim        [4]int32
	Fidxtag     [4]int32
	Fnumdim     int32
	Fhasdefault uint8
	Fdefvalue   struct {
		Fsize [0]struct {
			Fsymname uintptr
			Flevel   int16
		}
		Farray [0]struct {
			Fdata      uintptr
			Fsize      int32
			Farraysize int32
			Faddr      cell
		}
		Fval         cell
		F__ccgo_pad3 [20]byte
	}
	Fdefvalue_tag int32
}

type s_arginfo = arginfo

type constvalue = struct {
	Fnext  uintptr
	Fname  [64]int8
	Fvalue cell
	Findex int16
}

type s_constvalue = constvalue

type symbol = struct {
	Fnext     uintptr
	Fparent   uintptr
	Fname     [64]int8
	Fhash     uint32_t
	Faddr     cell
	Fcodeaddr cell
	Fvclass   int8
	Fident    int8
	Fusage    int16
	Fflags    int8
	Fcompound int32
	Ftag      int32
	Ffieldtag int32
	Fx        struct {
		Fidxtag      [0]int32
		Flib         [0]uintptr
		Fstacksize   [0]int64
		Fdeclared    int32
		F__ccgo_pad4 [4]byte
	}
	Fdim struct {
		Fenumlist [0]uintptr
		Farray    [0]struct {
			Flength cell
			Flevel  int16
		}
		Farglist uintptr
	}
	Fstates        uintptr
	Ffnumber       int32
	Flnumber       int32
	Frefer         uintptr
	Fnumrefers     int32
	Fdocumentation uintptr
}

type s_symbol = symbol

type value = struct {
	Fsym        uintptr
	Fconstval   cell
	Ftag        int32
	Fforceuntag int8
	Fident      int8
	Fboolresult int8
	Farrayidx   uintptr
}

type s_value = value

const wqBRK = 0
const wqCONT = 1
const wqLOOP = 2
const wqEXIT = 3
const wqSIZE = 4
const statIDLE = 0
const statFIRST = 1
const statWRITE = 2
const statSKIP = 3

type stringlist = struct {
	Fnext uintptr
	Fline uintptr
}

type s_stringlist = stringlist

type stringpair = struct {
	Fnext          uintptr
	Ffirst         uintptr
	Fsecond        uintptr
	Fmatchlength   int32
	Fflags         int8
	Fdocumentation uintptr
}

type s_stringpair = stringpair

type valuepair = struct {
	Fnext   uintptr
	Ffirst  int64
	Fsecond int64
}

type s_valuepair = valuepair

type regid = int32

type s_regid = int32

const sPRI = 0
const sALT = 1

type optmark = int32

type s_optmark = int32

const sEXPR = 0
const sPARM = 1
const sLDECL = 2

type MEMFILE = uint8

type HashTable = struct {
	Fnbuckets   uint32_t
	Fnused      uint32_t
	Fbucketmask uint32_t
	Fbuckets    uintptr
}

type HashEntry = struct {
	Fsym  uintptr
	Fnext uintptr
}

var lastst = int32(0)         /* last executed statement type */
var nestlevel = int32(0)      /* number of active (open) compound statements */
var rettype = int32(0)        /* the type that a "return" expression should have */
var skipinput = int32(0)      /* number of lines to skip from the first input file */
var optproccall = int32(TRUE) /* support "procedure call" */
var verbosity = int32(1)      /* verbosity level, 0=quiet, 1=normal, 2=verbose */
var sc_reparse = int32(0)     /* needs 3th parse because of changed prototypes? */
var sc_parsenum = int32(0)    /* number of the extra parses */
var wq [96]int32              /* "while queue", internal stack for nested loops */
var wqptr uintptr             /* pointer to next entry */

var sc_documentation = libc.UintptrFromInt32(0) /* main documentation */

func inst_datetime_defines(tls *libc.TLS) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var curtime uintptr
	var _ /* date at bp+0 */ [64]int8
	var _ /* ltime at bp+64 */ [64]int8
	var _ /* td at bp+128 */ time_t
	_ = curtime
	libc.Xtime(tls, bp+128)
	curtime = libc.Xlocaltime(tls, bp+128)
	libc.Xstrftime(tls, bp, uint64(31), __ccgo_ts, curtime)
	libc.Xstrftime(tls, bp+64, uint64(31), __ccgo_ts+11, curtime)
	insert_subst(tls, __ccgo_ts+22, bp, int32(8))
	insert_subst(tls, __ccgo_ts+31, bp+64, int32(8))
}

func inst_file_name(tls *libc.TLS, file uintptr, strip_path int32) {
	bp := tls.Alloc(4112)
	defer tls.Free(4112)
	var fileptr uintptr
	var i, len1 size_t
	var slashchar int32
	var _ /* newname at bp+0 */ [4096]int8
	_, _, _, _ = fileptr, i, len1, slashchar
	fileptr = libc.UintptrFromInt32(0)
	if strip_path != 0 {
		len1 = libc.Xstrlen(tls, file)
		i = len1 - uint64(1)
		for {
			if !(i < len1) {
				break
			}
			slashchar = libc.BoolInt32(int32(*(*int8)(__ccgo_ptr(file + uintptr(i)))) == int32('/'))
			if slashchar != 0 {
				fileptr = file + uintptr(i+uint64(1))
				break
			}
			goto _1
		_1:
			;
			i = i - 1
		}
	}
	if fileptr == libc.UintptrFromInt32(0) {
		fileptr = file
	}
	libc.X__builtin_snprintf(tls, bp, uint64(4096), __ccgo_ts+40, libc.VaList(bp+4104, fileptr))
	insert_subst(tls, __ccgo_ts+45, bp, int32(8))
}

func inst_binary_name(tls *libc.TLS, binfname uintptr) {
	bp := tls.Alloc(4112)
	defer tls.Free(4112)
	var binptr uintptr
	var i, len1 size_t
	var slashchar int32
	var _ /* newname at bp+0 */ [4096]int8
	_, _, _, _ = binptr, i, len1, slashchar
	binptr = libc.UintptrFromInt32(0)
	len1 = libc.Xstrlen(tls, binfname)
	i = len1 - uint64(1)
	for {
		if !(i < len1) {
			break
		}
		slashchar = libc.BoolInt32(int32(*(*int8)(__ccgo_ptr(binfname + uintptr(i)))) == int32('/'))
		if slashchar != 0 {
			binptr = binfname + uintptr(i+uint64(1))
			break
		}
		goto _1
	_1:
		;
		i = i - 1
	}
	if binptr == libc.UintptrFromInt32(0) {
		binptr = binfname
	}
	libc.X__builtin_snprintf(tls, bp, uint64(4096), __ccgo_ts+40, libc.VaList(bp+4104, binptr))
	insert_subst(tls, __ccgo_ts+54, bp, int32(10))
}

// C documentation
//
//	/*  "main" of the compiler
//	 */
func pc_compile(tls *libc.TLS, argc int32, argv uintptr) (r int32) {
	bp := tls.Alloc(8528)
	defer tls.Free(8528)
	var binf, buffer, frep, fsrc, ftmp, inpfmark, sname, tname, v4, v6 uintptr
	var dynamicStackSizeLimit, maxStackUsage uint64
	var entry, fidx, flag_exceed, hdrsize, i, jmpcode, lcl_needsemicolon, lcl_packstr, lcl_tabsize, recursion, retcode, v1 int32
	var stacksize, totalsize int64
	var v2 bool
	var _ /* codepage at bp+8192 */ [13]int8
	var _ /* incfname at bp+0 */ [4096]int8
	var _ /* reportname at bp+4096 */ [4096]int8
	var _ /* string at bp+8334 */ [150]int8
	var _ /* tstring at bp+8205 */ [129]uint8
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = binf, buffer, dynamicStackSizeLimit, entry, fidx, flag_exceed, frep, fsrc, ftmp, hdrsize, i, inpfmark, jmpcode, lcl_needsemicolon, lcl_packstr, lcl_tabsize, maxStackUsage, recursion, retcode, sname, stacksize, tname, totalsize, v1, v2, v4, v6
	hdrsize = 0
	/* set global variables to their initial value */
	binf = libc.UintptrFromInt32(0)
	initglobals(tls)
	errorset(tls, sRESET, 0)
	errorset(tls, int32(sEXPRRELEASE), 0)
	lexinit(tls)
	/* make sure that we clean up on a fatal error; do this before the first
	 * call to error(). */
	jmpcode = catch(uintptr(unsafe.Pointer(&errbuf)), func() {
		sp_Globals = NewHashTable(tls)
		if !(sp_Globals != 0) {
			error1(tls, int32(123), 0)
		}
		/* allocate memory for fixed tables */
		inpfname = libc.Xmalloc(tls, uint64(PATH_MAX))
		if inpfname == libc.UintptrFromInt32(0) {
			error1(tls, int32(103), 0)
		} /* insufficient memory */
		litq = libc.Xmalloc(tls, libc.Uint64FromInt32(litmax)*uint64(4))
		if litq == libc.UintptrFromInt32(0) {
			error1(tls, int32(103), 0)
		} /* insufficient memory */
		if !(phopt_init(tls) != 0) {
			error1(tls, int32(103), 0)
		} /* insufficient memory */
		setopt(tls, argc, argv, uintptr(unsafe.Pointer(&outfname)), uintptr(unsafe.Pointer(&errfname)), bp, bp+4096, bp+8192)
		/* set output names that depend on the input name */
		if sc_listing != 0 {
			set_extension(tls, uintptr(unsafe.Pointer(&outfname)), __ccgo_ts+65, int32(TRUE))
		} else {
			set_extension(tls, uintptr(unsafe.Pointer(&outfname)), __ccgo_ts+70, int32(TRUE))
		}
		libc.Xstrcpy(tls, uintptr(unsafe.Pointer(&binfname)), uintptr(unsafe.Pointer(&outfname)))
		set_extension(tls, uintptr(unsafe.Pointer(&binfname)), __ccgo_ts+75, int32(TRUE))
		if libc.Xstrlen(tls, uintptr(unsafe.Pointer(&errfname))) != uint64(0) {
			libc.Xremove(tls, uintptr(unsafe.Pointer(&errfname)))
		} else {
			if verbosity > 0 {
				setcaption(tls)
			}
		}
		setconfig(tls, *(*uintptr)(__ccgo_ptr(argv))) /* the path to the include and codepage files */
		sc_ctrlchar_org = sc_ctrlchar
		lcl_packstr = sc_packstr
		lcl_needsemicolon = sc_needsemicolon
		lcl_tabsize = sc_tabsize
		if !(cp_set(tls, bp+8192) != 0) { /* set codepage */
			error1(tls, int32(108), 0)
		} /* codepage mapping file not found */
		/* optionally create a temporary input file that is a collection of all
		 * input files
		 */
		if v2 = get_sourcefile(tls, 0) != libc.UintptrFromInt32(0); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+80, __ccgo_ts+104, int32(548), uintptr(unsafe.Pointer(&__func__)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0) /* there must be at least one source file */
		if get_sourcefile(tls, int32(1)) != libc.UintptrFromInt32(0) {
			buffer = libc.Xstrdup(tls, __ccgo_ts+110)
			libc.Xclose(tls, libc.Xmkstemp(tls, buffer))
			tname = buffer
			ftmp = pc_createsrc(tls, tname)
			fidx = 0
			for {
				v4 = get_sourcefile(tls, fidx)
				sname = v4
				if !(v4 != libc.UintptrFromInt32(0)) {
					break
				}
				fsrc = pc_opensrc(tls, sname)
				if fsrc == libc.UintptrFromInt32(0) {
					error1(tls, int32(100), libc.VaList(bp+8496, sname))
				}
				pc_writesrc(tls, ftmp, __ccgo_ts+127)
				pc_writesrc(tls, ftmp, sname)
				pc_writesrc(tls, ftmp, __ccgo_ts+134)
				for !(pc_eofsrc(tls, fsrc) != 0) {
					pc_readsrc(tls, fsrc, bp+8205, libc.Int32FromUint64(libc.Uint64FromInt64(129)-libc.Uint64FromInt32(1)))
					pc_writesrc(tls, ftmp, bp+8205)
				} /* while */
				pc_closesrc(tls, fsrc)
				goto _3
			_3:
				;
				fidx = fidx + 1
			} /* for */
			pc_closesrc(tls, ftmp)
			libc.Xstrcpy(tls, inpfname, tname)
			libc.Xfree(tls, tname)
		} else {
			libc.Xstrcpy(tls, inpfname, get_sourcefile(tls, 0))
		} /* if */
		inpf_org = pc_opensrc(tls, inpfname)
		if inpf_org == libc.UintptrFromInt32(0) {
			error1(tls, int32(100), libc.VaList(bp+8496, inpfname))
		}
		freading = int32(TRUE)
		outf = pc_openasm(tls, uintptr(unsafe.Pointer(&outfname))) /* first write to assembler file (may be temporary) */
		if outf == libc.UintptrFromInt32(0) {
			error1(tls, int32(101), libc.VaList(bp+8496, uintptr(unsafe.Pointer(&outfname))))
		}
		/* immediately open the binary file, for other programs to check */
		if sc_asmfile != 0 || sc_listing != 0 {
			binf = libc.UintptrFromInt32(0)
		} else {
			binf = pc_openbin(tls, uintptr(unsafe.Pointer(&binfname)))
			if binf == libc.UintptrFromInt32(0) {
				error1(tls, int32(101), libc.VaList(bp+8496, uintptr(unsafe.Pointer(&binfname))))
			}
		} /* if */
		setconstants(tls) /* set predefined constants and tagnames */
		i = 0
		for {
			if !(i < skipinput) {
				break
			} /* skip lines in the input file */
			if pc_readsrc(tls, inpf_org, uintptr(unsafe.Pointer(&pline)), int32(sLINEMAX)) != libc.UintptrFromInt32(0) {
				fline = fline + 1
			}
			goto _5
		_5:
			;
			i = i + 1
		} /* keep line number up to date */
		skipinput = fline
		sc_status = int32(statFIRST)
		/* write starting options (from the command line or the configuration file) */
		if sc_listing != 0 {
			if sc_packstr != 0 {
				v4 = __ccgo_ts + 136
			} else {
				v4 = __ccgo_ts + 141
			}
			if sc_needsemicolon != 0 {
				v6 = __ccgo_ts + 136
			} else {
				v6 = __ccgo_ts + 141
			}
			libc.Xsprintf(tls, bp+8334, __ccgo_ts+147, libc.VaList(bp+8496, int32(sc_ctrlchar), v4, v6, sc_tabsize))
			pc_writeasm(tls, outf, bp+8334)
			setfiledirect(tls, inpfname)
		} /* if */
		/* do the first pass through the file (or possibly two or more "first passes") */
		sc_parsenum = 0
		inpfmark = pc_getpossrc(tls, inpf_org)
		for cond := true; cond; cond = sc_reparse != 0 {
			/* reset "defined" flag of all functions and global variables */
			reduce_referrers(tls, uintptr(unsafe.Pointer(&glbtab)))
			delete_symbols(tls, uintptr(unsafe.Pointer(&glbtab)), 0, int32(TRUE), FALSE)
			delete_heaplisttable(tls)
			delete_substtable(tls)
			inst_datetime_defines(tls)
			inst_binary_name(tls, uintptr(unsafe.Pointer(&binfname)))
			inst_file_name(tls, inpfname, int32(TRUE))
			resetglobals(tls)
			sc_ctrlchar = sc_ctrlchar_org
			sc_packstr = lcl_packstr
			sc_needsemicolon = lcl_needsemicolon
			sc_tabsize = lcl_tabsize
			errorset(tls, sRESET, 0)
			/* reset the source file */
			inpf = inpf_org
			freading = int32(TRUE)
			pc_resetsrc(tls, inpf, inpfmark) /* reset file position */
			fline = skipinput                /* reset line number */
			sc_reparse = FALSE               /* assume no extra passes */
			sc_status = int32(statFIRST)     /* resetglobals() resets it to IDLE */
			if libc.Xstrlen(tls, bp) > uint64(0) {
				if libc.Xstrcmp(tls, bp, __ccgo_ts+228) == 0 {
					plungefile(tls, bp, FALSE, int32(TRUE)) /* parse "default.inc" */
				} else {
					if !(plungequalifiedfile(tls, bp) != 0) { /* parse "prefix" include file */
						error1(tls, int32(100), libc.VaList(bp+8496, bp))
					} /* cannot read from ... (fatal error) */
				} /* if */
			} /* if */
			preprocess(tls) /* fetch first line */
			parse(tls)      /* process all input */
			sc_parsenum = sc_parsenum + 1
		}
		/* second (or third) pass */
		sc_status = int32(statWRITE) /* set, to enable warnings */
		state_conflict(tls, uintptr(unsafe.Pointer(&glbtab)))
		/* write a report, if requested */
		if sc_makereport != 0 {
			frep = libc.Xstdout
			if libc.Xstrlen(tls, bp+4096) > uint64(0) {
				frep = libc.Xfopen(tls, bp+4096, __ccgo_ts+240)
			} /* avoid translation of \n to \r\n in DOS/Windows */
			if frep != libc.UintptrFromInt32(0) {
				make_report(tls, uintptr(unsafe.Pointer(&glbtab)), frep, get_sourcefile(tls, 0))
				if libc.Xstrlen(tls, bp+4096) > uint64(0) {
					libc.Xfclose(tls, frep)
				}
			} /* if */
			if sc_documentation != libc.UintptrFromInt32(0) {
				libc.Xfree(tls, sc_documentation)
				sc_documentation = libc.UintptrFromInt32(0)
			} /* if */
		} /* if */
		if sc_listing != 0 {
			return
		}
		/* ??? for re-parsing the listing file instead of the original source
		 * file (and doing preprocessing twice):
		 * - close input file, close listing file
		 * - re-open listing file for reading (inpf)
		 * - open assembler file (outf)
		 */
		/* reset "defined" flag of all functions and global variables */
		reduce_referrers(tls, uintptr(unsafe.Pointer(&glbtab)))
		delete_symbols(tls, uintptr(unsafe.Pointer(&glbtab)), 0, int32(TRUE), FALSE)
		delete_substtable(tls)
		inst_datetime_defines(tls)
		inst_binary_name(tls, uintptr(unsafe.Pointer(&binfname)))
		inst_file_name(tls, inpfname, int32(TRUE))
		resetglobals(tls)
		sc_ctrlchar = sc_ctrlchar_org
		sc_packstr = lcl_packstr
		sc_needsemicolon = lcl_needsemicolon
		sc_tabsize = lcl_tabsize
		errorset(tls, sRESET, 0)
		/* reset the source file */
		inpf = inpf_org
		freading = int32(TRUE)
		pc_resetsrc(tls, inpf, inpfmark) /* reset file position */
		fline = skipinput                /* reset line number */
		lexinit(tls)                     /* clear internal flags of lex() */
		sc_status = int32(statWRITE)     /* allow to write --this variable was reset by resetglobals() */
		writeleader(tls, uintptr(unsafe.Pointer(&glbtab)))
		insert_dbgfile(tls, inpfname)   /* attach to debug information */
		insert_inputfile(tls, inpfname) /* save for the error system */
		if libc.Xstrlen(tls, bp) > uint64(0) {
			if libc.Xstrcmp(tls, bp, __ccgo_ts+228) == 0 {
				plungefile(tls, bp, FALSE, int32(TRUE))
			} else {
				plungequalifiedfile(tls, bp)
			} /* parse implicit include file (again) */
		} /* if */
		preprocess(tls) /* fetch first line */
		parse(tls)      /* process all input */
		/* inpf is already closed when readline() attempts to pop of a file */
		writetrailer(tls)                                                                 /* write remaining stuff */
		entry = testsymbols(tls, uintptr(unsafe.Pointer(&glbtab)), 0, int32(TRUE), FALSE) /* test for unused or undefined
		 * functions and variables */
		if !(entry != 0) {
			error1(tls, int32(13), 0)
		} /* no entry point (no public functions) */
		return
	})
	if inpf != libc.UintptrFromInt32(0) { /* main source file is not closed, do it now */
		pc_closesrc(tls, inpf)
	}
	jmpcode = max(jmpcode, catch(uintptr(unsafe.Pointer(&errbuf)), func() {
		/* write the binary file (the file is already open) */
		if !(sc_asmfile != 0 || sc_listing != 0) && errnum == 0 && jmpcode == 0 {
			if v2 = binf != libc.UintptrFromInt32(0); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+243, __ccgo_ts+104, int32(741), uintptr(unsafe.Pointer(&__func__)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			pc_resetasm(tls, outf)              /* flush and loop back, for reading */
			hdrsize = assemble(tls, binf, outf) /* assembler file is now input */
		} /* if */
	}))

	if outf != libc.UintptrFromInt32(0) {
		pc_closeasm(tls, outf, libc.BoolInt32(!(sc_asmfile != 0 || sc_listing != 0)))
		outf = libc.UintptrFromInt32(0)
	} /* if */
	if binf != libc.UintptrFromInt32(0) {
		pc_closebin(tls, binf, libc.BoolInt32(errnum != 0))
		binf = libc.UintptrFromInt32(0)
	} /* if */
	jmpcode = max(jmpcode, catch(uintptr(unsafe.Pointer(&errbuf)), func() {

		if errnum == 0 && libc.Xstrlen(tls, uintptr(unsafe.Pointer(&errfname))) == uint64(0) {
			recursion = 0
			flag_exceed = 0
			stacksize = 0
			maxStackUsage = uint64(0)
			dynamicStackSizeLimit = libc.Uint64FromInt64(int64(sc_stksize)) * uint64(4)
			if sc_amxlimit > 0 {
				totalsize = libc.Int64FromUint64(libc.Uint64FromInt32(hdrsize+code_idx) + libc.Uint64FromInt32(glb_declared)*uint64(4) + dynamicStackSizeLimit)
				if totalsize >= int64(sc_amxlimit) {
					flag_exceed = int32(1)
				}
			} /* if */
			/* if */
			if sc_stkusageinfo != 0 {
				stacksize = max_stacksize(tls, uintptr(unsafe.Pointer(&glbtab)), unsafe.Pointer(&recursion))
				maxStackUsage = libc.Uint64FromInt64(stacksize) * uint64(4)
				if recursion != 0 {
					pc_printf(tls, __ccgo_ts+254, 0)
				} else {
					if maxStackUsage >= dynamicStackSizeLimit {
						pc_printf(tls, __ccgo_ts+309, libc.VaList(bp+8496, stacksize, maxStackUsage, dynamicStackSizeLimit))
					}
				}
			} /* if */
			/* if */
			/* Note: Seems like `stacksize + 32 >= (long)sc_stksize` condition in original compiler invented to show stack usage warning if it's exceeded, that's why it's defined */
			if sc_debug&int32(sSYMBOLIC) != 0 || verbosity >= int32(2) || flag_exceed != 0 {
				pc_printf(tls, __ccgo_ts+383, libc.VaList(bp+8496, int64(hdrsize)))
				pc_printf(tls, __ccgo_ts+414, libc.VaList(bp+8496, int64(code_idx)))
				pc_printf(tls, __ccgo_ts+445, libc.VaList(bp+8496, libc.Uint64FromInt64(int64(glb_declared))*uint64(4)))
				pc_printf(tls, __ccgo_ts+476, libc.VaList(bp+8496, dynamicStackSizeLimit))
				if sc_stkusageinfo != 0 {
					pc_printf(tls, __ccgo_ts+506, 0)
					/* if */
					if recursion != 0 {
						pc_printf(tls, __ccgo_ts+530, 0)
					} else {
						pc_printf(tls, __ccgo_ts+559, libc.VaList(bp+8496, stacksize, maxStackUsage))
					} /* if */
				} else {
					pc_printf(tls, __ccgo_ts+134, 0)
				} /* if */
				pc_printf(tls, __ccgo_ts+583, libc.VaList(bp+8496, libc.Uint64FromInt64(int64(hdrsize)+int64(code_idx))+libc.Uint64FromInt64(int64(glb_declared))*uint64(4)+libc.Uint64FromInt64(int64(sc_stksize))*uint64(4)))
			} /* if */
			if flag_exceed != 0 {
				error1(tls, int32(106), libc.VaList(bp+8496, sc_amxlimit))
			} /* this causes a jump back to label "cleanup" */
		} /* if */
	}))

	if inpfname != libc.UintptrFromInt32(0) {
		if get_sourcefile(tls, int32(1)) != libc.UintptrFromInt32(0) {
			libc.Xremove(tls, inpfname)
		} /* the "input file" was in fact a temporary file */
		libc.Xfree(tls, inpfname)
	} /* if */
	if litq != libc.UintptrFromInt32(0) {
		libc.Xfree(tls, litq)
	}
	phopt_cleanup(tls)
	stgbuffer_cleanup(tls)
	clearstk(tls)
	if v2 = jmpcode != 0 || loctab.Fnext == libc.UintptrFromInt32(0); !v2 {
		libc.X__assert_fail(tls, __ccgo_ts+614, __ccgo_ts+104, int32(825), uintptr(unsafe.Pointer(&__func__)))
	}
	_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0) /* on normal flow, local symbols
	 * should already have been deleted */
	delete_symbols(tls, uintptr(unsafe.Pointer(&loctab)), 0, int32(TRUE), int32(TRUE)) /* delete local variables if not yet
	 * done (i.e. on a fatal error) */
	delete_symbols(tls, uintptr(unsafe.Pointer(&glbtab)), 0, int32(TRUE), int32(TRUE))
	DestroyHashTable(tls, sp_Globals)
	delete_consttable(tls, uintptr(unsafe.Pointer(&tagname_tab)))
	delete_consttable(tls, uintptr(unsafe.Pointer(&libname_tab)))
	delete_consttable(tls, uintptr(unsafe.Pointer(&sc_automaton_tab)))
	delete_consttable(tls, uintptr(unsafe.Pointer(&sc_state_tab)))
	state_deletetable(tls)
	delete_aliastable(tls)
	delete_pathtable(tls)
	delete_sourcefiletable(tls)
	delete_inputfiletable(tls)
	delete_dbgstringtable(tls)
	delete_substtable(tls)
	delete_docstringtable(tls)
	if sc_documentation != libc.UintptrFromInt32(0) {
		libc.Xfree(tls, sc_documentation)
	}
	delete_autolisttable(tls)
	delete_heaplisttable(tls)
	if errnum != 0 {
		if libc.Xstrlen(tls, uintptr(unsafe.Pointer(&errfname))) == uint64(0) {
			if errnum > int32(1) {
				v4 = __ccgo_ts + 646
			} else {
				v4 = __ccgo_ts + 648
			}
			pc_printf(tls, __ccgo_ts+649, libc.VaList(bp+8496, errnum, v4))
		}
		retcode = int32(2)
	} else {
		if warnnum != 0 {
			if libc.Xstrlen(tls, uintptr(unsafe.Pointer(&errfname))) == uint64(0) {
				if warnnum > int32(1) {
					v4 = __ccgo_ts + 646
				} else {
					v4 = __ccgo_ts + 648
				}
				pc_printf(tls, __ccgo_ts+663, libc.VaList(bp+8496, warnnum, v4))
			}
			retcode = int32(1)
		} else {
			retcode = jmpcode
			if retcode == 0 && verbosity >= int32(2) {
				pc_printf(tls, __ccgo_ts+679, 0)
			}
		}
	} /* if */
	return retcode
}

var __func__ = [11]int8{'p', 'c', '_', 'c', 'o', 'm', 'p', 'i', 'l', 'e'}

func pc_addconstant(tls *libc.TLS, name uintptr, value cell, tag int32) (r int32) {
	errorset(tls, int32(sFORCESET), 0) /* make sure error engine is silenced */
	sc_status = int32(statIDLE)
	add_constant(tls, name, value, sGLOBAL, tag)
	return int32(1)
}

func pc_addtag(tls *libc.TLS, _name uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*uintptr)(unsafe.Pointer(bp)) = _name
	var last, tag int32
	var ptr uintptr
	var v1 bool
	var _ /* val at bp+8 */ cell
	_, _, _, _ = last, ptr, tag, v1
	if *(*uintptr)(__ccgo_ptr(bp)) == libc.UintptrFromInt32(0) {
		/* no tagname was given, check for one */
		if lex(tls, bp+8, bp) != int32(tLABEL) {
			lexpush(tls)
			return 0 /* untagged */
		} /* if */
	} /* if */
	if v1 = libc.Xstrchr(tls, *(*uintptr)(__ccgo_ptr(bp)), int32(':')) == libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+687, __ccgo_ts+104, int32(902), uintptr(unsafe.Pointer(&__func__1)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* colon should already have been stripped */
	last = 0
	ptr = tagname_tab.Fnext
	for ptr != libc.UintptrFromInt32(0) {
		tag = libc.Int32FromUint64(libc.Uint64FromInt32((*constvalue)(unsafe.Pointer(ptr)).Fvalue) & ^libc.Uint64FromUint64(0x80000000))
		if libc.Xstrcmp(tls, *(*uintptr)(__ccgo_ptr(bp)), ptr+8) == 0 {
			return tag
		} /* tagname is known, return its sequence number */
		tag = tag & libc.Int32FromUint64(^libc.Uint64FromUint64(0x40000000))
		if tag > last {
			last = tag
		}
		ptr = (*constvalue)(unsafe.Pointer(ptr)).Fnext
	} /* while */
	/* tagname currently unknown, add it */
	tag = last + int32(1) /* guaranteed not to exist already */
	if libc.BoolInt32(libc.Uint32FromInt8(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp)))))-uint32('A') < uint32(26)) != 0 {
		tag = tag | libc.Int32FromUint64(0x40000000)
	}
	append_constval__ccgo_gp(tls, unsafe.Pointer(&tagname_tab), *(*uintptr)(__ccgo_ptr(bp)), tag, 0)
	return tag
}

var __func__1 = [10]int8{'p', 'c', '_', 'a', 'd', 'd', 't', 'a', 'g'}

func resetglobals(tls *libc.TLS) {
	/* reset the subset of global variables that is modified by the first pass */
	curfunc = libc.UintptrFromInt32(0) /* pointer to current function */
	lastst = 0                         /* last executed statement type */
	nestlevel = 0                      /* number of active (open) compound statements */
	rettype = 0                        /* the type that a "return" expression should have */
	litidx = 0                         /* index to literal table */
	stgidx = 0                         /* index to the staging buffer */
	sc_labnum = 0                      /* top value of (internal) labels */
	staging = 0                        /* true if staging output */
	declared = 0                       /* number of local cells declared */
	glb_declared = 0                   /* number of global cells declared */
	code_idx = 0                       /* number of bytes with generated code */
	ntv_funcid = 0                     /* incremental number of native function */
	curseg = 0                         /* 1 if currently parsing CODE, 2 if parsing DATA */
	freading = FALSE                   /* no input file ready yet */
	fline = 0                          /* the line number in the current file */
	fnumber = 0                        /* the file number in the file table (debugging) */
	fcurrent = 0                       /* current file being processed (debugging) */
	sc_intest = FALSE                  /* true if inside a test */
	sideeffect = 0                     /* true if an expression causes a side-effect */
	stmtindent = 0                     /* current indent of the statement */
	indent_nowarn = FALSE              /* do not skip warning "217 loose indentation" */
	sc_allowtags = int16(TRUE)         /* allow/detect tagnames */
	sc_status = int32(statIDLE)
	sc_allowproccall = FALSE
	pc_addlibtable = int32(TRUE) /* by default, add a "library table" to the output file */
	sc_alignnext = FALSE
	pc_docexpr = FALSE
	pc_deprecate = uintptr(FALSE)
}

func initglobals(tls *libc.TLS) {
	resetglobals(tls)
	sc_asmfile = FALSE                                                          /* do not create .ASM file */
	sc_listing = FALSE                                                          /* do not create .LST file */
	skipinput = 0                                                               /* number of lines to skip from the first input file */
	sc_ctrlchar = int8('^')                                                     /* the escape character */
	litmax = int32(sDEF_LITMAX)                                                 /* current size of the literal table */
	errnum = 0                                                                  /* number of errors */
	warnnum = 0                                                                 /* number of warnings */
	optproccall = int32(TRUE)                                                   /* support "procedure call" */
	verbosity = int32(1)                                                        /* verbosity level, no copyright banner */
	sc_debug = libc.Int32FromInt32(sCHKBOUNDS) | libc.Int32FromInt32(sSYMBOLIC) /* by default: bounds checking+assertions */
	sc_packstr = FALSE                                                          /* strings are unpacked by default */
	sc_compress = FALSE
	sc_needsemicolon = FALSE /* semicolon required to terminate expressions? */
	sc_dataalign = int32(4)
	sc_stksize = int32(sDEF_AMXSTACK)            /* default stack size */
	sc_amxlimit = 0                              /* no limit on size of the abstract machine */
	sc_tabsize = int32(8)                        /* assume a TAB is 8 spaces */
	sc_rationaltag = 0                           /* assume no support for rational numbers */
	rational_digits = 0                          /* number of fractional digits */
	outfname[0] = int8('\000')                   /* output file name */
	errfname[0] = int8('\000')                   /* error file name */
	inpf = libc.UintptrFromInt32(0)              /* file read from */
	inpfname = libc.UintptrFromInt32(0)          /* pointer to name of the file currently read from */
	outf = libc.UintptrFromInt32(0)              /* file written to */
	litq = libc.UintptrFromInt32(0)              /* the literal queue */
	glbtab.Fnext = libc.UintptrFromInt32(0)      /* clear global variables/constants table */
	loctab.Fnext = libc.UintptrFromInt32(0)      /*   "   local      "    /    "       "   */
	tagname_tab.Fnext = libc.UintptrFromInt32(0) /* tagname table */
	libname_tab.Fnext = libc.UintptrFromInt32(0) /* library table (#pragma library "..." syntax) */
	pline[0] = uint8('\000')                     /* the line read from the input file */
	lptr = libc.UintptrFromInt32(0)              /* points to the current position in "pline" */
	curlibrary = libc.UintptrFromInt32(0)        /* current library */
	inpf_org = libc.UintptrFromInt32(0)          /* main source file */
	wqptr = uintptr(unsafe.Pointer(&wq))         /* initialize while queue pointer */
	sc_documentation = libc.UintptrFromInt32(0)
	sc_makereport = FALSE   /* do not generate a cross-reference report */
	sc_stkusageinfo = FALSE /* stack usage info disabled by default */
}

// C documentation
//
//	/* set_extension
//	 * Set the default extension, or force an extension. To erase the
//	 * extension of a filename, set "extension" to an empty string.
//	 */
func set_extension(tls *libc.TLS, filename uintptr, extension uintptr, force int32) {
	var ptr uintptr
	var v1 bool
	_, _ = ptr, v1
	if v1 = extension != libc.UintptrFromInt32(0) && (int32(*(*int8)(__ccgo_ptr(extension))) == int32('\000') || int32(*(*int8)(__ccgo_ptr(extension))) == int32('.')); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+710, __ccgo_ts+104, int32(1018), uintptr(unsafe.Pointer(&__func__2)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = filename != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+767, __ccgo_ts+104, int32(1019), uintptr(unsafe.Pointer(&__func__2)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	ptr = libc.Xstrrchr(tls, filename, int32('.'))
	if ptr != libc.UintptrFromInt32(0) {
		/* ignore extension on a directory or at the start of the filename */
		if libc.Xstrchr(tls, ptr, int32('/')) != libc.UintptrFromInt32(0) || ptr == filename || int32(*(*int8)(__ccgo_ptr(ptr - libc.UintptrFromInt32(1)))) == int32('/') {
			ptr = libc.UintptrFromInt32(0)
		}
	} /* if */
	if force != 0 && ptr != libc.UintptrFromInt32(0) {
		*(*int8)(__ccgo_ptr(ptr)) = int8('\000')
	} /* set zero terminator at the position of the period */
	if force != 0 || ptr == libc.UintptrFromInt32(0) {
		libc.Xstrcat(tls, filename, extension)
	}
}

var __func__2 = [14]int8{'s', 'e', 't', '_', 'e', 'x', 't', 'e', 'n', 's', 'i', 'o', 'n'}

func option_value(tls *libc.TLS, optptr uintptr) (r uintptr) {
	var v1 uintptr
	_ = v1
	if int32(*(*int8)(__ccgo_ptr(optptr + libc.UintptrFromInt32(1)))) == int32('=') || int32(*(*int8)(__ccgo_ptr(optptr + libc.UintptrFromInt32(1)))) == int32(':') {
		v1 = optptr + uintptr(2)
	} else {
		v1 = optptr + uintptr(1)
	}
	return v1
}

func toggle_option(tls *libc.TLS, optptr uintptr, option int32) (r int32) {
	switch int32(*(*int8)(__ccgo_ptr(option_value(tls, optptr)))) {
	case int32('\000'):
		option = libc.BoolInt32(!(option != 0))
	case int32('-'):
		option = FALSE
	case int32('+'):
		option = int32(TRUE)
	default:
		about(tls)
	} /* switch */
	return option
}

func parseoptions(tls *libc.TLS, argc int32, argv uintptr, oname uintptr, ename uintptr, pname uintptr, rname uintptr, codepage uintptr) {
	bp := tls.Alloc(4128)
	defer tls.Free(4128)
	var arg, i, isoption, v7 int32
	var name, v2 uintptr
	var v3 bool
	var _ /* ptr at bp+4096 */ uintptr
	var _ /* str at bp+0 */ [4096]int8
	_, _, _, _, _, _, _ = arg, i, isoption, name, v2, v3, v7
	arg = int32(1)
	for {
		if !(arg < argc) {
			break
		}
		isoption = libc.BoolInt32(int32(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(argv + uintptr(arg)*8))))) == int32('-'))
		if isoption != 0 {
			*(*uintptr)(__ccgo_ptr(bp + 4096)) = *(*uintptr)(__ccgo_ptr(argv + uintptr(arg)*8)) + 1
			switch int32(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp + 4096))))) {
			case int32('A'):
				i = libc.Xatoi(tls, option_value(tls, *(*uintptr)(__ccgo_ptr(bp + 4096))))
				if libc.Uint64FromInt32(i)%uint64(4) == uint64(0) {
					sc_dataalign = i
				} else {
					about(tls)
				}
			case int32('a'):
				if int32(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp + 4096)) + libc.UintptrFromInt32(1)))) != int32('\000') {
					about(tls)
				}
				sc_asmfile = int32(TRUE) /* skip last pass of making binary file */
			case int32('C'):
				sc_compress = toggle_option(tls, *(*uintptr)(__ccgo_ptr(bp + 4096)), sc_compress)
			case int32('c'):
				libc.Xstrncpy(tls, codepage, option_value(tls, *(*uintptr)(__ccgo_ptr(bp + 4096))), uint64(MAXCODEPAGE)) /* set name of codepage */
				*(*int8)(__ccgo_ptr(codepage + 12)) = int8('\000')
			case int32('d'):
				switch int32(*(*int8)(__ccgo_ptr(option_value(tls, *(*uintptr)(__ccgo_ptr(bp + 4096)))))) {
				case int32('0'):
					sc_debug = 0
				case int32('1'):
					sc_debug = int32(sCHKBOUNDS) /* assertions and bounds checking */
				case int32('2'):
					sc_debug = libc.Int32FromInt32(sCHKBOUNDS) | libc.Int32FromInt32(sSYMBOLIC) /* also symbolic info */
				case int32('3'):
					sc_debug = libc.Int32FromInt32(sCHKBOUNDS) | libc.Int32FromInt32(sSYMBOLIC) | libc.Int32FromInt32(sNOOPTIMIZE)
					/* also avoid peephole optimization */
				default:
					about(tls)
				} /* switch */
			case int32('e'):
				libc.Xstrncpy(tls, ename, option_value(tls, *(*uintptr)(__ccgo_ptr(bp + 4096))), uint64(PATH_MAX)) /* set name of error file */
				*(*int8)(__ccgo_ptr(ename + uintptr(libc.Int32FromInt32(PATH_MAX)-libc.Int32FromInt32(1)))) = int8('\000')
			case int32('E'):
				sc_warnings_are_errors = int32(1)
			case int32('h'):
				sc_showincludes = int32(1)
			case int32('i'):
				libc.Xstrncpy(tls, bp, option_value(tls, *(*uintptr)(__ccgo_ptr(bp + 4096))), uint64(4096)) /* set name of include directory */
				(*(*[4096]int8)(__ccgo_ptr(bp)))[libc.Uint64FromInt64(4096)-libc.Uint64FromInt32(1)] = int8('\000')
				i = libc.Int32FromUint64(libc.Xstrlen(tls, bp))
				if i > 0 {
					if int32((*(*[4096]int8)(__ccgo_ptr(bp)))[i-int32(1)]) != int32('/') {
						(*(*[4096]int8)(__ccgo_ptr(bp)))[i] = int8('/')
						(*(*[4096]int8)(__ccgo_ptr(bp)))[i+int32(1)] = int8('\000')
					} /* if */
					insert_path(tls, bp)
				} /* if */
			case int32('l'):
				if int32(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp + 4096)) + libc.UintptrFromInt32(1)))) != int32('\000') {
					about(tls)
				}
				sc_listing = int32(TRUE) /* skip second pass & code generation */
			case int32('o'):
				libc.Xstrncpy(tls, oname, option_value(tls, *(*uintptr)(__ccgo_ptr(bp + 4096))), uint64(PATH_MAX)) /* set name of (binary) output file */
				*(*int8)(__ccgo_ptr(oname + uintptr(libc.Int32FromInt32(PATH_MAX)-libc.Int32FromInt32(1)))) = int8('\000')
			case int32('p'):
				libc.Xstrncpy(tls, pname, option_value(tls, *(*uintptr)(__ccgo_ptr(bp + 4096))), uint64(PATH_MAX)) /* set name of implicit include file */
				*(*int8)(__ccgo_ptr(pname + uintptr(libc.Int32FromInt32(PATH_MAX)-libc.Int32FromInt32(1)))) = int8('\000')
			case int32('r'):
				libc.Xstrncpy(tls, rname, option_value(tls, *(*uintptr)(__ccgo_ptr(bp + 4096))), uint64(PATH_MAX)) /* set name of report file */
				*(*int8)(__ccgo_ptr(rname + uintptr(libc.Int32FromInt32(PATH_MAX)-libc.Int32FromInt32(1)))) = int8('\000')
				sc_makereport = int32(TRUE)
				if libc.Xstrlen(tls, rname) > uint64(0) {
					set_extension(tls, rname, __ccgo_ts+782, FALSE)
				} else {
					v2 = get_sourcefile(tls, 0)
					name = v2
					if v2 != libc.UintptrFromInt32(0) {
						if v3 = libc.Xstrlen(tls, rname) == uint64(0); !v3 {
							libc.X__assert_fail(tls, __ccgo_ts+787, __ccgo_ts+104, int32(1181), uintptr(unsafe.Pointer(&__func__3)))
						}
						_ = v3 || libc.Bool(libc.Int32FromInt32(0) != 0)
						if v3 = libc.Xstrlen(tls, name) < uint64(PATH_MAX); !v3 {
							libc.X__assert_fail(tls, __ccgo_ts+804, __ccgo_ts+104, int32(1182), uintptr(unsafe.Pointer(&__func__3)))
						}
						_ = v3 || libc.Bool(libc.Int32FromInt32(0) != 0)
						v2 = libc.Xstrrchr(tls, name, int32('/'))
						*(*uintptr)(__ccgo_ptr(bp + 4096)) = v2
						if v2 != libc.UintptrFromInt32(0) {
							*(*uintptr)(__ccgo_ptr(bp + 4096)) = *(*uintptr)(__ccgo_ptr(bp + 4096)) + 1
						} else {
							*(*uintptr)(__ccgo_ptr(bp + 4096)) = name
						}
						if v3 = libc.Xstrlen(tls, *(*uintptr)(__ccgo_ptr(bp + 4096))) < uint64(PATH_MAX); !v3 {
							libc.X__assert_fail(tls, __ccgo_ts+827, __ccgo_ts+104, int32(1187), uintptr(unsafe.Pointer(&__func__3)))
						}
						_ = v3 || libc.Bool(libc.Int32FromInt32(0) != 0)
						libc.Xstrcpy(tls, rname, *(*uintptr)(__ccgo_ptr(bp + 4096)))
						set_extension(tls, rname, __ccgo_ts+782, int32(TRUE))
					}
				} /* if */
			case int32('S'):
				i = libc.Xatoi(tls, option_value(tls, *(*uintptr)(__ccgo_ptr(bp + 4096))))
				if i > int32(64) {
					sc_stksize = i
				} else {
					about(tls)
				}
			case int32('s'):
				if libc.Xstrlen(tls, *(*uintptr)(__ccgo_ptr(bp + 4096))) >= libc.Uint64FromInt64(4)-libc.Uint64FromInt32(1) {
					if int32(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp + 4096)) + libc.UintptrFromInt32(1)))) == int32(stackusageinfo[int32(1)]) && int32(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp + 4096)) + libc.UintptrFromInt32(2)))) == int32(stackusageinfo[int32(2)]) {
						*(*uintptr)(__ccgo_ptr(bp + 4096)) = *(*uintptr)(__ccgo_ptr(bp + 4096)) + uintptr(2)
						sc_stkusageinfo = toggle_option(tls, *(*uintptr)(__ccgo_ptr(bp + 4096)), sc_stkusageinfo)
						break
					}
				}
				skipinput = libc.Xatoi(tls, option_value(tls, *(*uintptr)(__ccgo_ptr(bp + 4096))))
			case int32('t'):
				i = libc.Xatoi(tls, option_value(tls, *(*uintptr)(__ccgo_ptr(bp + 4096))))
				if i > 0 {
					sc_tabsize = i
				} else {
					about(tls)
				}
			case int32('v'):
				if libc.BoolInt32(libc.Uint32FromInt8(*(*int8)(__ccgo_ptr(option_value(tls, *(*uintptr)(__ccgo_ptr(bp + 4096))))))-uint32('0') < uint32(10)) != 0 {
					v7 = libc.Xatoi(tls, option_value(tls, *(*uintptr)(__ccgo_ptr(bp + 4096))))
				} else {
					v7 = int32(2)
				}
				verbosity = v7
			case int32('w'):
				i = int32(libc.Xstrtol(tls, option_value(tls, *(*uintptr)(__ccgo_ptr(bp + 4096))), bp+4096, int32(10)))
				if int32(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp + 4096))))) == int32('-') {
					pc_enablewarning(tls, i, 0)
				} else {
					if int32(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp + 4096))))) == int32('+') {
						pc_enablewarning(tls, i, int32(1))
					} else {
						if int32(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp + 4096))))) == int32('\000') {
							pc_enablewarning(tls, i, int32(2))
						}
					}
				}
			case int32('X'):
				i = libc.Xatoi(tls, option_value(tls, *(*uintptr)(__ccgo_ptr(bp + 4096))))
				if i > int32(64) {
					sc_amxlimit = i
				} else {
					about(tls)
				}
			case int32('\\'): /* use \ instead for escape characters */
				sc_ctrlchar = int8('\\')
			case int32('^'): /* use ^ instead for escape characters */
				sc_ctrlchar = int8('^')
			case int32(';'):
				sc_needsemicolon = toggle_option(tls, *(*uintptr)(__ccgo_ptr(bp + 4096)), sc_needsemicolon)
			case int32('('):
				optproccall = libc.BoolInt32(!(toggle_option(tls, *(*uintptr)(__ccgo_ptr(bp + 4096)), libc.BoolInt32(!(optproccall != 0))) != 0))
			default: /* wrong option */
				about(tls)
			} /* switch */
		} else {
			if int32(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(argv + uintptr(arg)*8))))) == int32('@') {
				parserespf(tls, *(*uintptr)(__ccgo_ptr(argv + uintptr(arg)*8))+1, oname, ename, pname, rname, codepage)
			} else {
				v2 = libc.Xstrchr(tls, *(*uintptr)(__ccgo_ptr(argv + uintptr(arg)*8)), int32('='))
				*(*uintptr)(__ccgo_ptr(bp + 4096)) = v2
				if v2 != libc.UintptrFromInt32(0) {
					i = int32(int64(*(*uintptr)(__ccgo_ptr(bp + 4096))) - int64(*(*uintptr)(__ccgo_ptr(argv + uintptr(arg)*8))))
					if i > int32(sNAMEMAX) {
						i = int32(sNAMEMAX)
						error1(tls, int32(200), libc.VaList(bp+4112, *(*uintptr)(__ccgo_ptr(argv + uintptr(arg)*8)), int32(sNAMEMAX))) /* symbol too long, truncated to sNAMEMAX chars */
					} /* if */
					libc.Xstrncpy(tls, bp, *(*uintptr)(__ccgo_ptr(argv + uintptr(arg)*8)), libc.Uint64FromInt32(i))
					(*(*[4096]int8)(__ccgo_ptr(bp)))[i] = int8('\000') /* str holds symbol name */
					i = libc.Xatoi(tls, *(*uintptr)(__ccgo_ptr(bp + 4096))+uintptr(1))
					add_constant(tls, bp, i, sGLOBAL, 0)
				} else {
					libc.Xstrncpy(tls, bp, *(*uintptr)(__ccgo_ptr(argv + uintptr(arg)*8)), libc.Uint64FromInt64(4096)-libc.Uint64FromInt32(5)) /* -5 because default extension is 4 characters */
					(*(*[4096]int8)(__ccgo_ptr(bp)))[libc.Uint64FromInt64(4096)-libc.Uint64FromInt32(5)] = int8('\000')
					set_extension(tls, bp, __ccgo_ts+849, FALSE)
					insert_sourcefile(tls, bp)
					/* The output name is the first input name with a different extension,
					 * but it is stored in a different directory
					 */
					if libc.Xstrlen(tls, oname) == uint64(0) {
						v2 = libc.Xstrrchr(tls, bp, int32('/'))
						*(*uintptr)(__ccgo_ptr(bp + 4096)) = v2
						if v2 != libc.UintptrFromInt32(0) {
							*(*uintptr)(__ccgo_ptr(bp + 4096)) = *(*uintptr)(__ccgo_ptr(bp + 4096)) + 1
						} else {
							*(*uintptr)(__ccgo_ptr(bp + 4096)) = bp
						}
						if v3 = libc.Xstrlen(tls, *(*uintptr)(__ccgo_ptr(bp + 4096))) < uint64(PATH_MAX); !v3 {
							libc.X__assert_fail(tls, __ccgo_ts+827, __ccgo_ts+104, int32(1280), uintptr(unsafe.Pointer(&__func__3)))
						}
						_ = v3 || libc.Bool(libc.Int32FromInt32(0) != 0)
						libc.Xstrcpy(tls, oname, *(*uintptr)(__ccgo_ptr(bp + 4096)))
					} /* if */
					set_extension(tls, oname, __ccgo_ts+70, int32(TRUE))
					if sc_makereport != 0 && libc.Xstrlen(tls, rname) == uint64(0) {
						v2 = libc.Xstrrchr(tls, bp, int32('/'))
						*(*uintptr)(__ccgo_ptr(bp + 4096)) = v2
						if v2 != libc.UintptrFromInt32(0) {
							*(*uintptr)(__ccgo_ptr(bp + 4096)) = *(*uintptr)(__ccgo_ptr(bp + 4096)) + 1
						} else {
							*(*uintptr)(__ccgo_ptr(bp + 4096)) = bp
						}
						if v3 = libc.Xstrlen(tls, *(*uintptr)(__ccgo_ptr(bp + 4096))) < uint64(PATH_MAX); !v3 {
							libc.X__assert_fail(tls, __ccgo_ts+827, __ccgo_ts+104, int32(1290), uintptr(unsafe.Pointer(&__func__3)))
						}
						_ = v3 || libc.Bool(libc.Int32FromInt32(0) != 0)
						libc.Xstrcpy(tls, rname, *(*uintptr)(__ccgo_ptr(bp + 4096)))
						set_extension(tls, rname, __ccgo_ts+782, int32(TRUE))
					} /* if */
				}
			}
		} /* if */
		goto _1
	_1:
		;
		arg = arg + 1
	} /* for */
}

var __func__3 = [13]int8{'p', 'a', 'r', 's', 'e', 'o', 'p', 't', 'i', 'o', 'n', 's'}

var stackusageinfo = [4]int8{
	0: int8('s'),
	1: int8('u'),
	2: int8('i'),
}

func parserespf(tls *libc.TLS, filename uintptr, oname uintptr, ename uintptr, pname uintptr, rname uintptr, codepage uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var argc int32
	var argv, fp, ptr, string1, v1 uintptr
	var size int64
	var v2 bool
	_, _, _, _, _, _, _, _ = argc, argv, fp, ptr, size, string1, v1, v2
	v1 = libc.Xfopen(tls, filename, __ccgo_ts+852)
	fp = v1
	if v1 == libc.UintptrFromInt32(0) {
		error1(tls, int32(100), libc.VaList(bp+8, filename))
	} /* error reading input file */
	/* load the complete file into memory */
	libc.Xfseek(tls, fp, 0, int32(2))
	size = libc.Xftell(tls, fp)
	libc.Xfseek(tls, fp, 0, 0)
	if v2 = size < int64(INT_MAX); !v2 {
		libc.X__assert_fail(tls, __ccgo_ts+854, __ccgo_ts+104, int32(1315), uintptr(unsafe.Pointer(&__func__4)))
	}
	_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
	v1 = libc.Xmalloc(tls, libc.Uint64FromInt32(int32(size)+int32(1)))
	string1 = v1
	if v1 == libc.UintptrFromInt32(0) {
		error1(tls, int32(103), 0)
	} /* insufficient memory */
	/* fill with zeros; in MS-DOS, fread() may collapse CR/LF pairs to
	 * a single '\n', so the string size may be smaller than the file
	 * size. */
	libc.Xmemset(tls, string1, 0, libc.Uint64FromInt32(int32(size)+int32(1)))
	libc.Xfread(tls, string1, uint64(1), libc.Uint64FromInt32(int32(size)), fp)
	libc.Xfclose(tls, fp)
	/* allocate table for option pointers */
	v1 = libc.Xmalloc(tls, libc.Uint64FromInt32(MAX_OPTIONS)*libc.Uint64FromInt64(8))
	argv = v1
	if v1 == libc.UintptrFromInt32(0) {
		error1(tls, int32(103), 0)
	} /* insufficient memory */
	/* fill the options table */
	ptr = libc.Xstrtok(tls, string1, __ccgo_ts+867)
	argc = int32(1)
	for {
		if !(argc < int32(MAX_OPTIONS) && ptr != libc.UintptrFromInt32(0)) {
			break
		}
		/* note: the routine skips argv[0], for compatibility with main() */
		*(*uintptr)(__ccgo_ptr(argv + uintptr(argc)*8)) = ptr
		ptr = libc.Xstrtok(tls, libc.UintptrFromInt32(0), __ccgo_ts+867)
		goto _5
	_5:
		;
		argc = argc + 1
	} /* for */
	if ptr != libc.UintptrFromInt32(0) {
		error1(tls, int32(102), libc.VaList(bp+8, __ccgo_ts+872))
	} /* table overflow */
	/* parse the option table */
	parseoptions(tls, argc, argv, oname, ename, pname, rname, codepage)
	/* free allocated memory */
	libc.Xfree(tls, argv)
	libc.Xfree(tls, string1)
}

var __func__4 = [11]int8{'p', 'a', 'r', 's', 'e', 'r', 'e', 's', 'p', 'f'}

func setopt(tls *libc.TLS, argc int32, argv uintptr, oname uintptr, ename uintptr, pname uintptr, rname uintptr, codepage uintptr) {
	bp := tls.Alloc(4096)
	defer tls.Free(4096)
	var ext, v1 uintptr
	var _ /* cfgfile at bp+0 */ [4096]int8
	_, _ = ext, v1
	delete_sourcefiletable(tls) /* make sure it is empty */
	*(*int8)(__ccgo_ptr(oname)) = int8('\000')
	*(*int8)(__ccgo_ptr(ename)) = int8('\000')
	*(*int8)(__ccgo_ptr(pname)) = int8('\000')
	*(*int8)(__ccgo_ptr(rname)) = int8('\000')
	*(*int8)(__ccgo_ptr(codepage)) = int8('\000')
	libc.Xstrcpy(tls, pname, __ccgo_ts+228)
	/* first parse a "config" file with default options */
	if *(*uintptr)(__ccgo_ptr(argv)) != libc.UintptrFromInt32(0) {
		libc.Xstrcpy(tls, bp, *(*uintptr)(__ccgo_ptr(argv)))
		v1 = libc.Xstrrchr(tls, bp, int32('/'))
		ext = v1
		if v1 != libc.UintptrFromInt32(0) {
			*(*int8)(__ccgo_ptr(ext + libc.UintptrFromInt32(1))) = int8('\000') /* strip the program filename */
			libc.Xstrcat(tls, bp, __ccgo_ts+885)
		} else {
			libc.Xstrcpy(tls, bp, __ccgo_ts+885)
		} /* if */
		if libc.Xaccess(tls, bp, int32(4)) == 0 {
			parserespf(tls, bp, oname, ename, pname, rname, codepage)
		}
	} /* if */
	parseoptions(tls, argc, argv, oname, ename, pname, rname, codepage)
	if get_sourcefile(tls, 0) == libc.UintptrFromInt32(0) {
		about(tls)
	}
}

func setconfig(tls *libc.TLS, root uintptr) {
	bp := tls.Alloc(4112)
	defer tls.Free(4112)
	var base, ptr, v1, v2 uintptr
	var len1 int32
	var v3 bool
	var _ /* path at bp+0 */ [4096]int8
	_, _, _, _, _, _ = base, len1, ptr, v1, v2, v3
	/* add the default "include" directory */
	if root != libc.UintptrFromInt32(0) {
		libc.Xstrncpy(tls, bp, root, uint64(4096))
	} /* path + filename (hopefully) */
	/* terminate just behind last \ or : */
	v1 = libc.Xstrrchr(tls, bp, int32('/'))
	ptr = v1
	if v3 = v1 != libc.UintptrFromInt32(0); !v3 {
		v2 = libc.Xstrchr(tls, bp, int32(':'))
		ptr = v2
	}
	if v3 || v2 != libc.UintptrFromInt32(0) {
		/* If there is no "\" or ":", the string probably does not contain the
		 * path; so we just don't add it to the list in that case
		 */
		*(*int8)(__ccgo_ptr(ptr + libc.UintptrFromInt32(1))) = int8('\000')
		base = ptr
		libc.Xstrcat(tls, bp, __ccgo_ts+894)
		len1 = libc.Int32FromUint64(libc.Xstrlen(tls, bp))
		(*(*[4096]int8)(__ccgo_ptr(bp)))[len1] = int8('/')
		(*(*[4096]int8)(__ccgo_ptr(bp)))[len1+int32(1)] = int8('\000')
		/* see if it exists */
		if libc.Xaccess(tls, bp, 0) != 0 && int32(*(*int8)(__ccgo_ptr(base))) == int32('/') {
			/* There is no "include" directory below the directory where the compiler
			 * is found. This typically means that the compiler is in a "bin" sub-directory
			 * and the "include" is below the *parent*. So find the parent...
			 */
			*(*int8)(__ccgo_ptr(base)) = int8('\000')
			v1 = libc.Xstrrchr(tls, bp, int32('/'))
			ptr = v1
			if v1 != libc.UintptrFromInt32(0) {
				*(*int8)(__ccgo_ptr(ptr + libc.UintptrFromInt32(1))) = int8('\000')
				libc.Xstrcat(tls, bp, __ccgo_ts+894)
				len1 = libc.Int32FromUint64(libc.Xstrlen(tls, bp))
				(*(*[4096]int8)(__ccgo_ptr(bp)))[len1] = int8('/')
				(*(*[4096]int8)(__ccgo_ptr(bp)))[len1+int32(1)] = int8('\000')
			} else {
				*(*int8)(__ccgo_ptr(base)) = int8('/')
			} /* if */
		} /* if */
		insert_path(tls, bp)
		/* same for the codepage root */
		if ptr != 0 {
			*(*int8)(__ccgo_ptr(ptr)) = int8('\000')
		}
		if !(cp_path(tls, bp, __ccgo_ts+902) != 0) {
			error1(tls, int32(109), libc.VaList(bp+4104, bp))
		} /* codepage path */
	} /* if */
}

func setcaption(tls *libc.TLS) {
}

func about(tls *libc.TLS) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var v1 int32
	_ = v1
	if libc.Xstrlen(tls, uintptr(unsafe.Pointer(&errfname))) == uint64(0) {
		setcaption(tls)
		pc_printf(tls, __ccgo_ts+911, 0)
		pc_printf(tls, __ccgo_ts+964, 0)
		pc_printf(tls, __ccgo_ts+974, 0)
		pc_printf(tls, __ccgo_ts+1047, 0)
		if sc_compress != 0 {
			v1 = int32('+')
		} else {
			v1 = int32('-')
		}
		pc_printf(tls, __ccgo_ts+1089, libc.VaList(bp+8, v1))
		pc_printf(tls, __ccgo_ts+1155, 0)
		pc_printf(tls, __ccgo_ts+1230, 0)
		pc_printf(tls, __ccgo_ts+1294, 0)
		pc_printf(tls, __ccgo_ts+1365, 0)
		pc_printf(tls, __ccgo_ts+1429, 0)
		pc_printf(tls, __ccgo_ts+1507, 0)
		pc_printf(tls, __ccgo_ts+1566, 0)
		pc_printf(tls, __ccgo_ts+1609, 0)
		pc_printf(tls, __ccgo_ts+1664, 0)
		pc_printf(tls, __ccgo_ts+1722, 0)
		pc_printf(tls, __ccgo_ts+1768, 0)
		pc_printf(tls, __ccgo_ts+1849, libc.VaList(bp+8, sc_stksize))
		pc_printf(tls, __ccgo_ts+1907, 0)
		pc_printf(tls, __ccgo_ts+1958, 0)
		pc_printf(tls, __ccgo_ts+2000, libc.VaList(bp+8, sc_tabsize))
		pc_printf(tls, __ccgo_ts+2073, libc.VaList(bp+8, verbosity))
		pc_printf(tls, __ccgo_ts+2152, 0)
		pc_printf(tls, __ccgo_ts+2213, 0)
		pc_printf(tls, __ccgo_ts+2258, 0)
		pc_printf(tls, __ccgo_ts+2315, 0)
		pc_printf(tls, __ccgo_ts+2365, 0)
		if sc_needsemicolon != 0 {
			v1 = int32('+')
		} else {
			v1 = int32('-')
		}
		pc_printf(tls, __ccgo_ts+2415, libc.VaList(bp+8, v1))
		if optproccall != 0 {
			v1 = int32('-')
		} else {
			v1 = int32('+')
		}
		pc_printf(tls, __ccgo_ts+2490, libc.VaList(bp+8, v1))
		pc_printf(tls, __ccgo_ts+2567, 0)
		pc_printf(tls, __ccgo_ts+2626, 0)
		pc_printf(tls, __ccgo_ts+2681, 0)
		pc_printf(tls, __ccgo_ts+2761, 0)
		pc_printf(tls, __ccgo_ts+2840, 0)
	} /* if */
	jump(uintptr(unsafe.Pointer(&errbuf)), libc.Int32FromInt32(3)) /* user abort */
}

func setconstants(tls *libc.TLS) {
	var debug int32
	var v1 bool
	_, _ = debug, v1
	if v1 = sc_status == int32(statIDLE); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+2872, __ccgo_ts+104, int32(1518), uintptr(unsafe.Pointer(&__func__5)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	append_constval__ccgo_gp(tls, unsafe.Pointer(&tagname_tab), __ccgo_ts+2892, 0, 0) /* "untagged" */
	append_constval__ccgo_gp(tls, unsafe.Pointer(&tagname_tab), __ccgo_ts+2894, int32(1), 0)
	add_constant(tls, __ccgo_ts+136, int32(1), sGLOBAL, int32(1)) /* boolean flags */
	add_constant(tls, __ccgo_ts+141, 0, sGLOBAL, int32(1))
	add_constant(tls, __ccgo_ts+2899, 0, sGLOBAL, 0) /* End Of String, or '\0' */
	add_constant(tls, __ccgo_ts+2903, int32(32), sGLOBAL, 0)
	add_constant(tls, __ccgo_ts+2912, libc.Int32FromInt32(INT32_MAX), sGLOBAL, 0)
	add_constant(tls, __ccgo_ts+2920, -libc.Int32FromInt32(1)-libc.Int32FromInt32(0x7fffffff), sGLOBAL, 0)
	add_constant(tls, __ccgo_ts+2928, int32(sCHARBITS), sGLOBAL, 0)
	add_constant(tls, __ccgo_ts+2937, 0, sGLOBAL, 0)
	add_constant(tls, __ccgo_ts+2945, libc.Int32FromUint64(^(-libc.Uint64FromUint64(1)<<libc.Int32FromInt32(sCHARBITS))-libc.Uint64FromInt32(1)), sGLOBAL, 0)
	add_constant(tls, __ccgo_ts+2953, libc.Int32FromInt32(1)<<((libc.Uint64FromInt64(4)-libc.Uint64FromInt32(1))*libc.Uint64FromInt32(8))-libc.Int32FromInt32(1), sGLOBAL, 0)
	add_constant(tls, __ccgo_ts+2962, int32(VERSION_INT), sGLOBAL, 0)
	add_constant(tls, __ccgo_ts+2969, 0, sGLOBAL, 0)
	pc_anytag = pc_addtag(tls, __ccgo_ts+2978)
	debug = 0
	if sc_debug&(libc.Int32FromInt32(sCHKBOUNDS)|libc.Int32FromInt32(sSYMBOLIC)) == libc.Int32FromInt32(sCHKBOUNDS)|libc.Int32FromInt32(sSYMBOLIC) {
		debug = int32(2)
	} else {
		if sc_debug&int32(sCHKBOUNDS) == int32(sCHKBOUNDS) {
			debug = int32(1)
		}
	}
	add_constant(tls, __ccgo_ts+2982, debug, sGLOBAL, 0)
	append_constval__ccgo_gp(tls, unsafe.Pointer(&sc_automaton_tab), __ccgo_ts+648, 0, 0) /* anonymous automaton */
}

var __func__5 = [13]int8{'s', 'e', 't', 'c', 'o', 'n', 's', 't', 'a', 'n', 't', 's'}

func getclassspec(tls *libc.TLS, initialtok int32, fpublic unsafe.Pointer, fstatic unsafe.Pointer, fstock unsafe.Pointer, fconst unsafe.Pointer) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var err, tok, v5 int32
	var v1 bool
	var _ /* str at bp+8 */ uintptr
	var _ /* val at bp+0 */ cell
	_, _, _, _ = err, tok, v1, v5
	if v1 = fconst != nil; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+2988, __ccgo_ts+104, int32(1576), uintptr(unsafe.Pointer(&__func__6)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = fstock != nil; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3001, __ccgo_ts+104, int32(1577), uintptr(unsafe.Pointer(&__func__6)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = fstatic != nil; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3014, __ccgo_ts+104, int32(1578), uintptr(unsafe.Pointer(&__func__6)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = fpublic != nil; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3028, __ccgo_ts+104, int32(1579), uintptr(unsafe.Pointer(&__func__6)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	*(*int32)(fconst) = FALSE
	*(*int32)(fstock) = FALSE
	*(*int32)(fstatic) = FALSE
	*(*int32)(fpublic) = FALSE
	switch initialtok {
	case int32(tCONST):
		*(*int32)(fconst) = int32(TRUE)
	case int32(tSTOCK):
		*(*int32)(fstock) = int32(TRUE)
	case int32(tSTATIC):
		*(*int32)(fstatic) = int32(TRUE)
	case int32(tPUBLIC):
		*(*int32)(fpublic) = int32(TRUE)
		break
	} /* switch */
	err = 0
	for cond := true; cond; cond = tok != 0 && err == 0 {
		tok = lex(tls, bp, bp+8) /* read in (new) token */
		switch tok {
		case int32(tCONST):
			if *(*int32)(fconst) != 0 {
				err = int32(42)
			} /* invalid combination of class specifiers */
			*(*int32)(fconst) = int32(TRUE)
		case int32(tSTOCK):
			if *(*int32)(fstock) != 0 {
				err = int32(42)
			} /* invalid combination of class specifiers */
			*(*int32)(fstock) = int32(TRUE)
		case int32(tSTATIC):
			if *(*int32)(fstatic) != 0 {
				err = int32(42)
			} /* invalid combination of class specifiers */
			*(*int32)(fstatic) = int32(TRUE)
		case int32(tPUBLIC):
			if *(*int32)(fpublic) != 0 {
				err = int32(42)
			} /* invalid combination of class specifiers */
			*(*int32)(fpublic) = int32(TRUE)
		default:
			lexpush(tls)
			tok = 0 /* force break out of loop */
		} /* switch */
	}
	/* extra checks */
	if *(*int32)(fstatic) != 0 && *(*int32)(fpublic) != 0 {
		err = int32(42) /* invalid combination of class specifiers */
		v5 = libc.Int32FromInt32(FALSE)
		*(*int32)(fpublic) = v5
		*(*int32)(fstatic) = v5
	} /* if */
	if err != 0 {
		error1(tls, err, 0)
	}
	return libc.BoolInt32(err == 0)
}

var __func__6 = [13]int8{'g', 'e', 't', 'c', 'l', 'a', 's', 's', 's', 'p', 'e', 'c'}

// C documentation
//
//	/*  parse       - process all input text
//	 *
//	 *  At this level, only static declarations and function definitions are legal.
//	 */
func parse(tls *libc.TLS) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var fconst, fpublic, fstatic, fstock, tok int32
	var v1 bool
	var _ /* str at bp+8 */ uintptr
	var _ /* val at bp+0 */ cell
	_, _, _, _, _, _ = fconst, fpublic, fstatic, fstock, tok, v1
	for freading != 0 {
		/* first try whether a declaration possibly is native or public */
		tok = lex(tls, bp, bp+8) /* read in (new) token */
		switch tok {
		case 0:
			/* ignore zero's */
		case int32(tNEW):
			if getclassspec(tls, tok, unsafe.Pointer(&fpublic), unsafe.Pointer(&fstatic), unsafe.Pointer(&fstock), unsafe.Pointer(&fconst)) != 0 {
				declglb(tls, libc.UintptrFromInt32(0), 0, fpublic, fstatic, fstock, fconst)
			}
		case int32(tSTATIC):
			/* This can be a static function or a static global variable; we know
			 * which of the two as soon as we have parsed up to the point where an
			 * opening paranthesis of a function would be expected. To back out after
			 * deciding it was a declaration of a static variable after all, we have
			 * to store the symbol name and tag.
			 */
			if getclassspec(tls, tok, unsafe.Pointer(&fpublic), unsafe.Pointer(&fstatic), unsafe.Pointer(&fstock), unsafe.Pointer(&fconst)) != 0 {
				if v1 = !(fpublic != 0); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3042, __ccgo_ts+104, int32(1669), uintptr(unsafe.Pointer(&__func__7)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				declfuncvar(tls, fpublic, fstatic, fstock, fconst)
			} /* if */
		case int32(tCONST):
			decl_const(tls, sGLOBAL)
		case int32(tENUM):
			decl_enum(tls, sGLOBAL)
		case int32(tPUBLIC):
			/* This can be a public function or a public variable; see the comment
			 * above (for static functions/variables) for details.
			 */
			if getclassspec(tls, tok, unsafe.Pointer(&fpublic), unsafe.Pointer(&fstatic), unsafe.Pointer(&fstock), unsafe.Pointer(&fconst)) != 0 {
				if v1 = !(fstatic != 0); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3051, __ccgo_ts+104, int32(1684), uintptr(unsafe.Pointer(&__func__7)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				declfuncvar(tls, fpublic, fstatic, fstock, fconst)
			} /* if */
		case int32(tSTOCK):
			/* This can be a stock function or a stock *global*) variable; see the
			 * comment above (for static functions/variables) for details.
			 */
			if getclassspec(tls, tok, unsafe.Pointer(&fpublic), unsafe.Pointer(&fstatic), unsafe.Pointer(&fstock), unsafe.Pointer(&fconst)) != 0 {
				if v1 = fstock != 0; !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3060, __ccgo_ts+104, int32(1693), uintptr(unsafe.Pointer(&__func__7)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				declfuncvar(tls, fpublic, fstatic, fstock, fconst)
			} /* if */
		case int32(tLABEL):
			fallthrough
		case int32(tSYMBOL):
			fallthrough
		case int32(tOPERATOR):
			lexpush(tls)
			if !(newfunc(tls, libc.UintptrFromInt32(0), -int32(1), FALSE, FALSE, FALSE) != 0) {
				error1(tls, int32(10), 0) /* illegal function or declaration */
				lexclr(tls, int32(TRUE))  /* drop the rest of the line */
				litidx = 0                /* drop the literal queue too */
			} /* if */
		case int32(tNATIVE):
			funcstub(tls, int32(TRUE)) /* create a dummy function */
		case int32(tFORWARD):
			funcstub(tls, FALSE)
		case int32('}'):
			error1(tls, int32(54), 0) /* unmatched closing brace */
		case int32('{'):
			error1(tls, int32(55), 0) /* start of function body without function header */
		default:
			if freading != 0 {
				error1(tls, int32(10), 0) /* illegal function or declaration */
				lexclr(tls, int32(TRUE))  /* drop the rest of the line */
				litidx = 0                /* drop any literal arrays (strings) */
			} /* if */
		} /* switch */
	} /* while */
}

var __func__7 = [6]int8{'p', 'a', 'r', 's', 'e'}

// C documentation
//
//	/*  dumplits
//	 *
//	 *  Dump the literal pool (strings etc.)
//	 *
//	 *  Global references: litidx (referred to only)
//	 */
func dumplits(tls *libc.TLS) {
	var j, k int32
	var v1 bool
	_, _, _ = j, k, v1
	k = 0
	for k < litidx {
		/* should be in the data segment */
		if v1 = curseg == int32(2); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+3067, __ccgo_ts+104, int32(1742), uintptr(unsafe.Pointer(&__func__8)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		defstorage(tls)
		j = int32(16) /* 16 values per line */
		for j != 0 && k < litidx {
			outval(tls, *(*cell)(__ccgo_ptr(litq + uintptr(k)*4)), FALSE)
			stgwrite(tls, __ccgo_ts+3077)
			k = k + 1
			j = j - 1
			if j == 0 || k >= litidx {
				stgwrite(tls, __ccgo_ts+134)
			} /* force a newline after 10 dumps */
			/* Note: stgwrite() buffers a line until it is complete. It recognizes
			 * the end of line as a sequence of "\n\0", so something like "\n\t"
			 * so should not be passed to stgwrite().
			 */
		} /* while */
	} /* while */
}

var __func__8 = [9]int8{'d', 'u', 'm', 'p', 'l', 'i', 't', 's'}

// C documentation
//
//	/*  dumpzero
//	 *
//	 *  Dump zero's for default initial values
//	 */
func dumpzero(tls *libc.TLS, count int32) {
	var i, v2 int32
	var v1 bool
	var v3 uintptr
	_, _, _, _ = i, v1, v2, v3
	if count <= 0 {
		return
	}
	if v1 = curseg == int32(2); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3067, __ccgo_ts+104, int32(1770), uintptr(unsafe.Pointer(&__func__9)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	defstorage(tls)
	i = 0
	for {
		v2 = count
		count = count - 1
		if !(v2 > 0) {
			break
		}
		outval(tls, 0, FALSE)
		i = (i + int32(1)) % int32(16)
		if i == 0 || count == 0 {
			v3 = __ccgo_ts + 134
		} else {
			v3 = __ccgo_ts + 3077
		}
		stgwrite(tls, v3)
		if i == 0 && count > 0 {
			defstorage(tls)
		}
	} /* while */
}

var __func__9 = [9]int8{'d', 'u', 'm', 'p', 'z', 'e', 'r', 'o'}

func aligndata(tls *libc.TLS, numbytes int32) {
	var v1 bool
	_ = v1
	if v1 = libc.Uint64FromInt32(numbytes)%uint64(4) == uint64(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3079, __ccgo_ts+104, int32(1784), uintptr(unsafe.Pointer(&__func__10)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* alignment must be a multiple of
	 * the cell size */
	if v1 = numbytes != 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3108, __ccgo_ts+104, int32(1786), uintptr(unsafe.Pointer(&__func__10)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if libc.Uint64FromInt32(glb_declared+litidx)*uint64(4)%libc.Uint64FromInt32(numbytes) != uint64(0) {
		for libc.Uint64FromInt32(glb_declared+litidx)*uint64(4)%libc.Uint64FromInt32(numbytes) != uint64(0) {
			litadd(tls, 0)
		}
	} /* if */
}

var __func__10 = [10]int8{'a', 'l', 'i', 'g', 'n', 'd', 'a', 't', 'a'}

// C documentation
//
//	/* sc_attachdocumentation()
//	 * appends documentation comments to the passed-in symbol, or to a global
//	 * string if "sym" is NULL.
//	 */
func sc_attachdocumentation(tls *libc.TLS, sym uintptr) {
	var doc, str, v3 uintptr
	var length size_t
	var line int32
	var v1 bool
	_, _, _, _, _, _ = doc, length, line, str, v1, v3
	if !(sc_makereport != 0) || sc_status != int32(statFIRST) || sc_parsenum > 0 {
		/* just clear the entire table */
		delete_docstringtable(tls)
		return
	} /* if */
	/* in the case of state functions, multiple documentation sections may
	 * appear; we should concatenate these
	 */
	if v1 = sym == libc.UintptrFromInt32(0) || (*symbol)(unsafe.Pointer(sym)).Fdocumentation == libc.UintptrFromInt32(0) || (*symbol)(unsafe.Pointer(sym)).Fstates != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3120, __ccgo_ts+104, int32(1814), uintptr(unsafe.Pointer(&__func__11)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	/* first check the size */
	length = uint64(0)
	line = 0
	for {
		v3 = get_docstring(tls, line)
		str = v3
		if !(v3 != libc.UintptrFromInt32(0) && int32(*(*int8)(__ccgo_ptr(str))) != int32(sDOCSEP)) {
			break
		}
		if length > uint64(0) {
			length = length + 1
		} /* count 1 extra for a separating space */
		length = length + libc.Xstrlen(tls, str)
		goto _2
	_2:
		;
		line = line + 1
	} /* for */
	if sym == libc.UintptrFromInt32(0) && sc_documentation != libc.UintptrFromInt32(0) {
		length = length + (libc.Xstrlen(tls, sc_documentation) + uint64(1) + uint64(4)) /* plus 4 for "<p/>" */
		if v1 = length > libc.Xstrlen(tls, sc_documentation); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+3179, __ccgo_ts+104, int32(1825), uintptr(unsafe.Pointer(&__func__11)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	} /* if */
	if length > uint64(0) {
		/* allocate memory for the documentation */
		if sym != libc.UintptrFromInt32(0) && (*symbol)(unsafe.Pointer(sym)).Fdocumentation != libc.UintptrFromInt32(0) {
			length = length + (libc.Xstrlen(tls, (*symbol)(unsafe.Pointer(sym)).Fdocumentation) + uint64(1) + uint64(4))
		} /* plus 4 for "<p/>" */
		doc = libc.Xmalloc(tls, (length+uint64(1))*uint64(1))
		if doc != libc.UintptrFromInt32(0) {
			/* initialize string or concatenate */
			if sym == libc.UintptrFromInt32(0) && sc_documentation != libc.UintptrFromInt32(0) {
				libc.Xstrcpy(tls, doc, sc_documentation)
				libc.Xstrcat(tls, doc, __ccgo_ts+3211)
			} else {
				if sym != libc.UintptrFromInt32(0) && (*symbol)(unsafe.Pointer(sym)).Fdocumentation != libc.UintptrFromInt32(0) {
					libc.Xstrcpy(tls, doc, (*symbol)(unsafe.Pointer(sym)).Fdocumentation)
					libc.Xstrcat(tls, doc, __ccgo_ts+3211)
					libc.Xfree(tls, (*symbol)(unsafe.Pointer(sym)).Fdocumentation)
					(*symbol)(unsafe.Pointer(sym)).Fdocumentation = libc.UintptrFromInt32(0)
				} else {
					*(*int8)(__ccgo_ptr(doc)) = int8('\000')
				}
			} /* if */
			/* collect all documentation */
			for {
				v3 = get_docstring(tls, 0)
				str = v3
				if !(v3 != libc.UintptrFromInt32(0) && int32(*(*int8)(__ccgo_ptr(str))) != int32(sDOCSEP)) {
					break
				}
				if int32(*(*int8)(__ccgo_ptr(doc))) != int32('\000') {
					libc.Xstrcat(tls, doc, __ccgo_ts+3077)
				}
				libc.Xstrcat(tls, doc, str)
				delete_docstring(tls, 0)
			} /* while */
			if str != libc.UintptrFromInt32(0) {
				/* also delete the separator */
				if v1 = int32(*(*int8)(__ccgo_ptr(str))) == int32(sDOCSEP); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3216, __ccgo_ts+104, int32(1855), uintptr(unsafe.Pointer(&__func__11)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				delete_docstring(tls, 0)
			} /* if */
			if sym != libc.UintptrFromInt32(0) {
				if v1 = (*symbol)(unsafe.Pointer(sym)).Fdocumentation == libc.UintptrFromInt32(0); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3230, __ccgo_ts+104, int32(1859), uintptr(unsafe.Pointer(&__func__11)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				(*symbol)(unsafe.Pointer(sym)).Fdocumentation = doc
			} else {
				if sc_documentation != libc.UintptrFromInt32(0) {
					libc.Xfree(tls, sc_documentation)
				}
				sc_documentation = doc
			} /* if */
		} /* if */
	} else {
		/* delete an empty separator, if present */
		v3 = get_docstring(tls, 0)
		str = v3
		if v3 != libc.UintptrFromInt32(0) && int32(*(*int8)(__ccgo_ptr(str))) == int32(sDOCSEP) {
			delete_docstring(tls, 0)
		}
	} /* if */
}

var __func__11 = [23]int8{'s', 'c', '_', 'a', 't', 't', 'a', 'c', 'h', 'd', 'o', 'c', 'u', 'm', 'e', 'n', 't', 'a', 't', 'i', 'o', 'n'}

func insert_docstring_separator(tls *libc.TLS) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* sep at bp+0 */ [2]int8
	*(*[2]int8)(__ccgo_ptr(bp)) = [2]int8{
		0: int8(sDOCSEP),
	}
	insert_docstring(tls, bp)
}

func declfuncvar(tls *libc.TLS, fpublic int32, fstatic int32, fstock int32, fconst int32) {
	bp := tls.Alloc(96)
	defer tls.Free(96)
	var invalidfunc, tag, tok int32
	var v1 bool
	var _ /* name at bp+0 */ [74]int8
	var _ /* str at bp+80 */ uintptr
	var _ /* val at bp+88 */ cell
	_, _, _, _ = invalidfunc, tag, tok, v1
	tag = pc_addtag(tls, libc.UintptrFromInt32(0))
	tok = lex(tls, bp+88, bp+80)
	/* if we arrived here, this may not be a declaration of a native function
	 * or variable
	 */
	if tok == int32(tNATIVE) {
		error1(tls, int32(42), 0) /* invalid combination of class specifiers */
		return
	} /* if */
	if tok != int32(tSYMBOL) && tok != int32(tOPERATOR) {
		lexpush(tls)
		needtoken(tls, int32(tSYMBOL))
		lexclr(tls, int32(TRUE)) /* drop the rest of the line */
		litidx = 0               /* drop the literal queue too */
		return
	} /* if */
	if tok == int32(tOPERATOR) {
		lexpush(tls) /* push "operator" keyword back (for later analysis) */
		if !(newfunc(tls, libc.UintptrFromInt32(0), tag, fpublic, fstatic, fstock) != 0) {
			error1(tls, int32(10), 0) /* illegal function or declaration */
			lexclr(tls, int32(TRUE))  /* drop the rest of the line */
			litidx = 0                /* drop the literal queue too */
		} /* if */
	} else {
		/* so tok is tSYMBOL */
		if v1 = libc.Xstrlen(tls, *(*uintptr)(__ccgo_ptr(bp + 80))) <= uint64(sNAMEMAX); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+3255, __ccgo_ts+104, int32(1918), uintptr(unsafe.Pointer(&__func__12)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		libc.Xstrcpy(tls, bp, *(*uintptr)(__ccgo_ptr(bp + 80)))
		/* only variables can be "const" or both "public" and "stock" */
		invalidfunc = libc.BoolInt32(fconst != 0 || fpublic != 0 && fstock != 0)
		if invalidfunc != 0 || !(newfunc(tls, bp, tag, fpublic, fstatic, fstock) != 0) {
			/* if not a function, try a global variable */
			declglb(tls, bp, tag, fpublic, fstatic, fstock, fconst)
		} /* if */
	} /* if */
}

var __func__12 = [12]int8{'d', 'e', 'c', 'l', 'f', 'u', 'n', 'c', 'v', 'a', 'r'}

// C documentation
//
//	/*  declglb     - declare global symbols
//	 *
//	 *  Declare a static (global) variable. Global variables are stored in
//	 *  the DATA segment.
//	 *
//	 *  global references: glb_declared     (altered)
//	 */
func declglb(tls *libc.TLS, firstname uintptr, firsttag int32, fpublic int32, fstatic int32, fstock int32, fconst int32) {
	bp := tls.Alloc(128)
	defer tls.Free(128)
	var cidx, glbdecl, size cell
	var enumroot, sym, v9 uintptr
	var filenum int16
	var ident, ispublic, numdim, tag, v5 int32
	var v1 bool
	var _ /* dim at bp+96 */ [4]int32
	var _ /* idxtag at bp+0 */ [4]int32
	var _ /* name at bp+16 */ [64]int8
	var _ /* str at bp+88 */ uintptr
	var _ /* val at bp+80 */ cell
	_, _, _, _, _, _, _, _, _, _, _, _, _ = cidx, enumroot, filenum, glbdecl, ident, ispublic, numdim, size, sym, tag, v1, v5, v9
	glbdecl = 0
	if v1 = !(fpublic != 0) || !(fstatic != 0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3277, __ccgo_ts+104, int32(1952), uintptr(unsafe.Pointer(&__func__13)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* may not both be set */
	insert_docstring_separator(tls)                  /* see comment in newfunc() */
	filenum = fcurrent                               /* save file number at the start of the declaration */
	for cond := true; cond; cond = matchtoken(tls, int32(',')) != 0 {
		size = int32(1) /* single size (no array) */
		numdim = 0      /* no dimensions */
		ident = int32(iVARIABLE)
		if firstname != libc.UintptrFromInt32(0) {
			if v1 = libc.Xstrlen(tls, firstname) <= uint64(sNAMEMAX); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+3298, __ccgo_ts+104, int32(1960), uintptr(unsafe.Pointer(&__func__13)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			libc.Xstrcpy(tls, bp+16, firstname) /* save symbol name */
			tag = firsttag
			firstname = libc.UintptrFromInt32(0)
		} else {
			tag = pc_addtag(tls, libc.UintptrFromInt32(0))
			if lex(tls, bp+80, bp+88) != int32(tSYMBOL) { /* read in (new) token */
				error1(tls, int32(20), libc.VaList(bp+120, *(*uintptr)(__ccgo_ptr(bp + 88))))
			} /* invalid symbol name */
			if v1 = libc.Xstrlen(tls, *(*uintptr)(__ccgo_ptr(bp + 88))) <= uint64(sNAMEMAX); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+3255, __ccgo_ts+104, int32(1968), uintptr(unsafe.Pointer(&__func__13)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			libc.Xstrcpy(tls, bp+16, *(*uintptr)(__ccgo_ptr(bp + 88))) /* save symbol name */
		} /* if */
		sym = findglb(tls, bp+16)
		if sym == libc.UintptrFromInt32(0) {
			sym = findconst(tls, bp+16)
		}
		if sym != libc.UintptrFromInt32(0) && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uDEFINE) != 0 {
			error1(tls, int32(21), libc.VaList(bp+120, bp+16))
		} /* symbol already defined */
		ispublic = fpublic
		if int32((*(*[64]int8)(__ccgo_ptr(bp + 16)))[0]) == int32('@') {
			ispublic = int32(TRUE) /* implicitly public variable */
			if v1 = !(fstatic != 0); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+3051, __ccgo_ts+104, int32(1979), uintptr(unsafe.Pointer(&__func__13)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		} /* if */
		for matchtoken(tls, int32('[')) != 0 {
			ident = int32(iARRAY)
			if numdim == int32(sDIMEN_MAX) {
				error1(tls, int32(53), 0) /* exceeding maximum number of dimensions */
				return
			} /* if */
			size = needsub(tls, bp+uintptr(numdim)*4, unsafe.Pointer(&enumroot)) /* get size; size==0 for "var[]" */
			if size > int32(INT_MAX) {
				error1(tls, int32(105), 0)
			} /* overflow, exceeding capacity */
			v5 = numdim
			numdim = numdim + 1
			(*(*[4]int32)(__ccgo_ptr(bp + 96)))[v5] = size
		} /* while */
		/* if this variable is never used (which can be detected only in the
		 * second stage), shut off code generation
		 */
		cidx = 0 /* only to avoid a compiler warning */
		if sc_status == int32(statWRITE) && sym != libc.UintptrFromInt32(0) && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&(libc.Int32FromInt32(uREAD)|libc.Int32FromInt32(uWRITTEN)) == 0 {
			sc_status = int32(statSKIP)
			cidx = code_idx
			glbdecl = glb_declared
		} /* if */
		begdseg(tls) /* real (initialized) data in data segment */
		if v1 = litidx == 0; !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+3326, __ccgo_ts+104, int32(2010), uintptr(unsafe.Pointer(&__func__13)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* literal queue should be empty */
		if sc_alignnext != 0 {
			litidx = 0
			aligndata(tls, sc_dataalign)
			dumplits(tls) /* dump the literal queue */
			sc_alignnext = FALSE
			litidx = 0 /* global initial data is dumped, so restart at zero */
		} /* if */
		if v1 = litidx == 0; !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+3326, __ccgo_ts+104, int32(2018), uintptr(unsafe.Pointer(&__func__13)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)                                      /* literal queue should be empty (again) */
		initials(tls, ident, tag, unsafe.Pointer(&size), __ccgo_ptr(bp+96), numdim, enumroot) /* stores values in the literal queue */
		if v1 = size >= litidx; !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+3336, __ccgo_ts+104, int32(2020), uintptr(unsafe.Pointer(&__func__13)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if numdim == int32(1) {
			(*(*[4]int32)(__ccgo_ptr(bp + 96)))[0] = size
		}
		dumplits(tls) /* dump the literal queue */
		dumpzero(tls, size-litidx)
		litidx = 0
		if sym == libc.UintptrFromInt32(0) { /* define only if not yet defined */
			sym = addvariable(tls, bp+16, libc.Int32FromUint64(uint64(4)*libc.Uint64FromInt32(glb_declared)), ident, sGLOBAL, tag, bp+96, numdim, bp)
		} else { /* if declared but not yet defined, adjust the variable's address */
			(*symbol)(unsafe.Pointer(sym)).Faddr = libc.Int32FromUint64(uint64(4) * libc.Uint64FromInt32(glb_declared))
			(*symbol)(unsafe.Pointer(sym)).Fcodeaddr = code_idx
			v9 = sym + 94
			*(*int16)(unsafe.Pointer(v9)) = int16(int32(*(*int16)(unsafe.Pointer(v9))) | libc.Int32FromInt32(uDEFINE))
		} /* if */
		if ispublic != 0 {
			v9 = sym + 94
			*(*int16)(unsafe.Pointer(v9)) = int16(int32(*(*int16)(unsafe.Pointer(v9))) | (libc.Int32FromInt32(uPUBLIC) | libc.Int32FromInt32(uREAD)))
		}
		if fconst != 0 {
			v9 = sym + 94
			*(*int16)(unsafe.Pointer(v9)) = int16(int32(*(*int16)(unsafe.Pointer(v9))) | libc.Int32FromInt32(uCONST))
		}
		if fstock != 0 {
			v9 = sym + 94
			*(*int16)(unsafe.Pointer(v9)) = int16(int32(*(*int16)(unsafe.Pointer(v9))) | libc.Int32FromInt32(uSTOCK))
		}
		if fstatic != 0 {
			(*symbol)(unsafe.Pointer(sym)).Ffnumber = int32(filenum)
		}
		sc_attachdocumentation(tls, sym) /* attach any documenation to the variable */
		if sc_status == int32(statSKIP) {
			sc_status = int32(statWRITE)
			code_idx = cidx
			if v1 = glb_declared == glbdecl; !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+3349, __ccgo_ts+104, int32(2046), uintptr(unsafe.Pointer(&__func__13)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		} else {
			glb_declared = glb_declared + size /* add total number of cells */
		} /* if */
	} /* enddo */ /* more? */
	needtoken(tls, int32(tTERM)) /* if not comma, must be semicolumn */
}

var __func__13 = [8]int8{'d', 'e', 'c', 'l', 'g', 'l', 'b'}

// C documentation
//
//	/*  declloc     - declare local symbols
//	 *
//	 *  Declare local (automatic) variables. Since these variables are relative
//	 *  to the STACK, there is no switch to the DATA segment. These variables
//	 *  cannot be initialized either.
//	 *
//	 *  global references: declared   (altered)
//	 *                     funcstatus (referred to only)
//	 */
func declloc(tls *libc.TLS, fstatic int32) (r int32) {
	bp := tls.Alloc(176)
	defer tls.Free(176)
	var cur_lit, explicit_init, fconst, i, ident, numdim, staging_start, tag, v4 int32
	var enumroot, sym, v2 uintptr
	var first, size cell
	var v1 bool
	var _ /* ctag at bp+144 */ int32
	var _ /* dim at bp+128 */ [4]int32
	var _ /* idxtag at bp+0 */ [4]int32
	var _ /* lval at bp+96 */ value
	var _ /* name at bp+16 */ [64]int8
	var _ /* str at bp+88 */ uintptr
	var _ /* val at bp+80 */ cell
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cur_lit, enumroot, explicit_init, fconst, first, i, ident, numdim, size, staging_start, sym, tag, v1, v2, v4
	*(*value)(__ccgo_ptr(bp + 96)) = value{}
	cur_lit = 0
	staging_start = 0
	fconst = matchtoken(tls, int32(tCONST))
	for cond := true; cond; cond = matchtoken(tls, int32(',')) != 0 {
		ident = int32(iVARIABLE)
		size = int32(1)
		numdim = 0 /* no dimensions */
		tag = pc_addtag(tls, libc.UintptrFromInt32(0))
		if lex(tls, bp+80, bp+88) != int32(tSYMBOL) { /* read in (new) token */
			error1(tls, int32(20), libc.VaList(bp+160, *(*uintptr)(__ccgo_ptr(bp + 88))))
		} /* invalid symbol name */
		if v1 = libc.Xstrlen(tls, *(*uintptr)(__ccgo_ptr(bp + 88))) <= uint64(sNAMEMAX); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+3255, __ccgo_ts+104, int32(2087), uintptr(unsafe.Pointer(&__func__14)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		libc.Xstrcpy(tls, bp+16, *(*uintptr)(__ccgo_ptr(bp + 88))) /* save symbol name */
		if int32((*(*[64]int8)(__ccgo_ptr(bp + 16)))[0]) == int32('@') {
			error1(tls, int32(56), libc.VaList(bp+160, bp+16))
		} /* local variables cannot be public */
		/* Note: block locals may be named identical to locals at higher
		 * compound blocks (as with standard C); so we must check (and add)
		 * the "nesting level" of local variables to verify the
		 * multi-definition of symbols.
		 */
		v2 = findloc(tls, bp+16)
		sym = v2
		if v2 != libc.UintptrFromInt32(0) && (*symbol)(unsafe.Pointer(sym)).Fcompound == nestlevel {
			error1(tls, int32(21), libc.VaList(bp+160, bp+16))
		} /* symbol already defined */
		/* Although valid, a local variable whose name is equal to that
		 * of a global variable or to that of a local variable at a lower
		 * level might indicate a bug.
		 * NOTE - don't bother with the error if there's no valid function!
		 */
		v2 = findloc(tls, bp+16)
		sym = v2
		if v2 != libc.UintptrFromInt32(0) && (*symbol)(unsafe.Pointer(sym)).Fcompound != nestlevel || findglb(tls, bp+16) != libc.UintptrFromInt32(0) {
			if curfunc != libc.UintptrFromInt32(0) && int32((*symbol)(unsafe.Pointer(curfunc)).Fusage)&int32(uNATIVE) != 0 {
				error1(tls, int32(219), libc.VaList(bp+160, bp+16))
			}
		} /* variable shadows another symbol */
		for matchtoken(tls, int32('[')) != 0 {
			ident = int32(iARRAY)
			if numdim == int32(sDIMEN_MAX) {
				error1(tls, int32(53), 0) /* exceeding maximum number of dimensions */
				return ident
			} /* if */
			size = needsub(tls, bp+uintptr(numdim)*4, unsafe.Pointer(&enumroot)) /* get size; size==0 for "var[]" */
			if size > int32(INT_MAX) {
				error1(tls, int32(105), 0)
			} /* overflow, exceeding capacity */
			v4 = numdim
			numdim = numdim + 1
			(*(*[4]int32)(__ccgo_ptr(bp + 128)))[v4] = size
		} /* while */
		if ident == int32(iARRAY) || fstatic != 0 {
			if sc_alignnext != 0 {
				aligndata(tls, sc_dataalign)
				sc_alignnext = FALSE
			} /* if */
			cur_lit = litidx /* save current index in the literal table */
			initials(tls, ident, tag, unsafe.Pointer(&size), __ccgo_ptr(bp+128), numdim, enumroot)
			if size == 0 {
				return ident
			} /* error message already given */
			if numdim == int32(1) {
				(*(*[4]int32)(__ccgo_ptr(bp + 128)))[0] = size
			}
		} /* if */
		/* reserve memory (on the stack) for the variable */
		if fstatic != 0 {
			/* write zeros for uninitialized fields */
			for litidx < cur_lit+size {
				litadd(tls, 0)
			}
			sym = addvariable(tls, bp+16, libc.Int32FromUint64(libc.Uint64FromInt32(cur_lit+glb_declared)*uint64(4)), ident, int32(sSTATIC), tag, bp+128, numdim, bp)
		} else {
			declared = declared + size /* variables are put on stack, adjust "declared" */
			sym = addvariable(tls, bp+16, libc.Int32FromUint64(libc.Uint64FromInt32(-declared)*uint64(4)), ident, int32(sLOCAL), tag, bp+128, numdim, bp)
			if ident == int32(iVARIABLE) {
				if v1 = !(staging != 0); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3371, __ccgo_ts+104, int32(2143), uintptr(unsafe.Pointer(&__func__14)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				stgset(tls, int32(TRUE)) /* start stage-buffering */
				if v1 = stgidx == 0; !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3380, __ccgo_ts+104, int32(2145), uintptr(unsafe.Pointer(&__func__14)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				staging_start = stgidx
			} /* if */
			markexpr(tls, int32(sLDECL), bp+16, libc.Int32FromUint64(libc.Uint64FromInt32(-declared)*uint64(4))) /* mark for better optimization */
			modstk(tls, libc.Int32FromUint64(libc.Uint64FromInt32(-size)*uint64(4)))
			if v1 = curfunc != libc.UintptrFromInt32(0); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+3390, __ccgo_ts+104, int32(2150), uintptr(unsafe.Pointer(&__func__14)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if v1 = int32((*symbol)(unsafe.Pointer(curfunc)).Fusage)&int32(uNATIVE) == 0; !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+3404, __ccgo_ts+104, int32(2151), uintptr(unsafe.Pointer(&__func__14)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if *(*int64)(unsafe.Pointer(curfunc + 112)) < int64(declared+int32(1)) {
				*(*int64)(unsafe.Pointer(curfunc + 112)) = int64(declared + int32(1))
			} /* +1 for PROC opcode */
		} /* if */
		/* now that we have reserved memory for the variable, we can proceed
		 * to initialize it */
		if v1 = sym != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+104, int32(2157), uintptr(unsafe.Pointer(&__func__14)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)     /* we declared it, it must be there */
		(*symbol)(unsafe.Pointer(sym)).Fcompound = nestlevel /* for multiple declaration/shadowing check */
		if fconst != 0 {
			v2 = sym + 94
			*(*int16)(unsafe.Pointer(v2)) = int16(int32(*(*int16)(unsafe.Pointer(v2))) | libc.Int32FromInt32(uCONST))
		}
		if !(fstatic != 0) { /* static variables already initialized */
			if ident == int32(iVARIABLE) {
				/* simple variable, also supports initialization */
				*(*int32)(__ccgo_ptr(bp + 144)) = tag /* set to "tag" by default */
				explicit_init = FALSE                 /* is the variable explicitly initialized? */
				if matchtoken(tls, int32('=')) != 0 {
					doexpr(tls, FALSE, FALSE, FALSE, FALSE, bp+144, libc.UintptrFromInt32(0), int32(TRUE))
					explicit_init = int32(TRUE)
				} else {
					ldconst(tls, 0, int32(sPRI)) /* uninitialized variable, set to zero */
				} /* if */
				/* now try to save the value (still in PRI) in the variable */
				(*(*value)(__ccgo_ptr(bp + 96))).Fsym = sym
				(*(*value)(__ccgo_ptr(bp + 96))).Fident = int8(iVARIABLE)
				(*(*value)(__ccgo_ptr(bp + 96))).Fconstval = 0
				(*(*value)(__ccgo_ptr(bp + 96))).Ftag = tag
				check_userop(tls, libc.UintptrFromInt32(0), *(*int32)(__ccgo_ptr(bp + 144)), (*(*value)(__ccgo_ptr(bp + 96))).Ftag, int32(2), libc.UintptrFromInt32(0), bp+144)
				store(tls, bp+96)
				markexpr(tls, int32(sEXPR), libc.UintptrFromInt32(0), 0) /* full expression ends after the store */
				if v1 = staging != 0; !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3444, __ccgo_ts+104, int32(2180), uintptr(unsafe.Pointer(&__func__14)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* end staging phase (optimize expression) */
				stgout(tls, staging_start)
				stgset(tls, FALSE)
				if !(matchtag(tls, tag, *(*int32)(__ccgo_ptr(bp + 144)), int32(TRUE)) != 0) {
					error1(tls, int32(213), 0)
				} /* tag mismatch */
				/* if the variable was not explicitly initialized, reset the
				 * "uWRITTEN" flag that store() set */
				if !(explicit_init != 0) {
					v2 = sym + 94
					*(*int16)(unsafe.Pointer(v2)) = int16(int32(*(*int16)(unsafe.Pointer(v2))) & ^libc.Int32FromInt32(uWRITTEN))
				}
			} else {
				/* an array */
				if v1 = cur_lit >= 0 && cur_lit <= litidx && litidx <= litmax; !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3452, __ccgo_ts+104, int32(2191), uintptr(unsafe.Pointer(&__func__14)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				/* if the array is not completely filled, set all values to zero first */
				if v1 = size > 0 && size >= (*(*struct {
					Flength cell
					Flevel  int16
				})(unsafe.Pointer(sym + 120))).Flength; !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3500, __ccgo_ts+104, int32(2193), uintptr(unsafe.Pointer(&__func__14)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if v1 = numdim > int32(1) || size == (*(*struct {
					Flength cell
					Flevel  int16
				})(unsafe.Pointer(sym + 120))).Flength; !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3538, __ccgo_ts+104, int32(2194), uintptr(unsafe.Pointer(&__func__14)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if litidx-cur_lit < size {
					fillarray(tls, sym, libc.Int32FromUint64(libc.Uint64FromInt32(size)*uint64(4)), 0)
				}
				if cur_lit < litidx {
					/* check whether the complete array is set to a single value; if
					 * it is, more compact code can be generated */
					first = *(*cell)(__ccgo_ptr(litq + uintptr(cur_lit)*4))
					i = cur_lit
					for {
						if !(i < litidx && *(*cell)(__ccgo_ptr(litq + uintptr(i)*4)) == first) {
							break
						}
						/* nothing */
						goto _16
					_16:
						;
						i = i + 1
					}
					if i == litidx {
						/* all values are the same */
						fillarray(tls, sym, libc.Int32FromUint64(libc.Uint64FromInt32(litidx-cur_lit)*uint64(4)), first)
						litidx = cur_lit /* reset literal table */
					} else {
						/* copy the literals to the array */
						ldconst(tls, libc.Int32FromUint64(libc.Uint64FromInt32(cur_lit+glb_declared)*uint64(4)), int32(sPRI))
						copyarray(tls, sym, libc.Int32FromUint64(libc.Uint64FromInt32(litidx-cur_lit)*uint64(4)))
					} /* if */
				} /* if */
			} /* if */
		} /* if */
	} /* enddo */ /* more? */
	needtoken(tls, int32(tTERM)) /* if not comma, must be semicolumn */
	return ident
}

var __func__14 = [8]int8{'d', 'e', 'c', 'l', 'l', 'o', 'c'}

func calc_arraysize(tls *libc.TLS, dim unsafe.Pointer, numdim int32, cur int32) (r cell) {
	var v1 bool
	_ = v1
	/* the return value is in cells, not bytes */
	if v1 = cur >= 0 && cur <= numdim; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3578, __ccgo_ts+104, int32(2224), uintptr(unsafe.Pointer(&__func__15)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if cur == numdim {
		return 0
	}
	return *(*int32)(unsafe.Add(dim, uintptr(cur)*4)) + *(*int32)(unsafe.Add(dim, uintptr(cur)*4))*calc_arraysize(tls, dim, numdim, cur+int32(1))
}

var __func__15 = [15]int8{'c', 'a', 'l', 'c', '_', 'a', 'r', 'r', 'a', 'y', 's', 'i', 'z', 'e'}

func adjust_indirectiontables(tls *libc.TLS, dim unsafe.Pointer, numdim int32, startlit int32, lastdim unsafe.Pointer, skipdim unsafe.Pointer) {
	var accum, size cell
	var cur, d, i, v5 int32
	var ld uintptr
	var v1 bool
	_, _, _, _, _, _, _, _ = accum, cur, d, i, ld, size, v1, v5
	if v1 = startlit == -int32(1) || startlit >= 0 && startlit <= litidx; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3600, __ccgo_ts+104, int32(2239), uintptr(unsafe.Pointer(&__func__16)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	base = startlit
	size = int32(1)
	cur = 0
	for {
		if !(cur < numdim-int32(1)) {
			break
		}
		/* 2 or more dimensions left, fill in an indirection vector */
		if *(*int32)(unsafe.Add(dim, uintptr(cur+int32(1))*4)) > 0 {
			i = 0
			for {
				if !(i < size) {
					break
				}
				d = 0
				for {
					if !(d < *(*int32)(unsafe.Add(dim, uintptr(cur)*4))) {
						break
					}
					v5 = base
					base = base + 1
					*(*cell)(__ccgo_ptr(litq + uintptr(v5)*4)) = libc.Int32FromUint64(libc.Uint64FromInt32(size**(*int32)(unsafe.Add(dim, uintptr(cur)*4))+(*(*int32)(unsafe.Add(dim, uintptr(cur+int32(1))*4))-libc.Int32FromInt32(1))*(*(*int32)(unsafe.Add(dim, uintptr(cur)*4))*i+d)) * uint64(4))
					goto _4
				_4:
					;
					d = d + 1
				}
				goto _3
			_3:
				;
				i = i + 1
			}
		} else {
			if v1 = *(*int32)(unsafe.Add(dim, uintptr(cur+int32(1))*4)) == 0; !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+3648, __ccgo_ts+104, int32(2251), uintptr(unsafe.Pointer(&__func__16)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if v1 = lastdim != nil; !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+3662, __ccgo_ts+104, int32(2252), uintptr(unsafe.Pointer(&__func__16)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if v1 = skipdim != nil; !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+3676, __ccgo_ts+104, int32(2253), uintptr(unsafe.Pointer(&__func__16)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			accum = 0
			i = 0
			for {
				if !(i < size) {
					break
				}
				/* skip the final dimension sizes for all earlier major dimensions */
				d = 0
				ld = *(*uintptr)(lastdim)
				for {
					if !(d < *(*int32)(skipdim)) {
						break
					}
					if v1 = ld != libc.UintptrFromInt32(0); !v1 {
						libc.X__assert_fail(tls, __ccgo_ts+3690, __ccgo_ts+104, int32(2258), uintptr(unsafe.Pointer(&__func__16)))
					}
					_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
					goto _10
				_10:
					;
					d = d + 1
					ld = (*constvalue)(unsafe.Pointer(ld)).Fnext
				} /* for */
				d = 0
				for {
					if !(d < *(*int32)(unsafe.Add(dim, uintptr(cur)*4))) {
						break
					}
					if v1 = ld != libc.UintptrFromInt32(0); !v1 {
						libc.X__assert_fail(tls, __ccgo_ts+3690, __ccgo_ts+104, int32(2261), uintptr(unsafe.Pointer(&__func__16)))
					}
					_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
					if v1 = libc.Xstrtol(tls, ld+8, libc.UintptrFromInt32(0), int32(16)) == int64(d); !v1 {
						libc.X__assert_fail(tls, __ccgo_ts+3699, __ccgo_ts+104, int32(2262), uintptr(unsafe.Pointer(&__func__16)))
					}
					_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
					v5 = base
					base = base + 1
					*(*cell)(__ccgo_ptr(litq + uintptr(v5)*4)) = libc.Int32FromUint64(libc.Uint64FromInt32(size**(*int32)(unsafe.Add(dim, uintptr(cur)*4))+accum) * uint64(4))
					accum = accum + ((*constvalue)(unsafe.Pointer(ld)).Fvalue - int32(1))
					*(*int32)(skipdim) += int32(1)
					ld = (*constvalue)(unsafe.Pointer(ld)).Fnext
					goto _12
				_12:
					;
					d = d + 1
				} /* for */
				goto _9
			_9:
				;
				i = i + 1
			} /* for */
		} /* if */
		size = size * *(*int32)(unsafe.Add(dim, uintptr(cur)*4))
		goto _2
	_2:
		;
		cur = cur + 1
	} /* for */
}

var __func__16 = [25]int8{'a', 'd', 'j', 'u', 's', 't', '_', 'i', 'n', 'd', 'i', 'r', 'e', 'c', 't', 'i', 'o', 'n', 't', 'a', 'b', 'l', 'e', 's'}

var base int32

// C documentation
//
//	/*  initials
//	 *
//	 *  Initialize global objects and local arrays.
//	 *    size==array cells (count), if 0 on input, the routine counts the number of elements
//	 *    tag==required tagname id (not the returned tag)
//	 *
//	 *  Global references: litidx (altered)
//	 */
func initials2(tls *libc.TLS, ident int32, tag int32, size unsafe.Pointer, dim unsafe.Pointer, numdim int32, enumroot uintptr, eq_match_override int32, curlit_override int32) {
	bp := tls.Alloc(112)
	defer tls.Free(112)
	var curlit, d, err, errorfound, hasEmpty, idx, match, skipdim, v1 int32
	var ld uintptr
	var tablesize cell
	var v4 bool
	var _ /* counteddim at bp+4 */ [4]int32
	var _ /* ctag at bp+0 */ int32
	var _ /* lastdim at bp+24 */ constvalue
	_, _, _, _, _, _, _, _, _, _, _, _ = curlit, d, err, errorfound, hasEmpty, idx, ld, match, skipdim, tablesize, v1, v4
	if curlit_override == -int32(1) {
		v1 = litidx
	} else {
		v1 = curlit_override
	}
	curlit = v1
	err = 0
	if eq_match_override == -int32(1) {
		eq_match_override = matchtoken(tls, int32('='))
	}
	if numdim > int32(2) {
		hasEmpty = 0
		d = 0
		for {
			if !(d < numdim) {
				break
			}
			if *(*int32)(unsafe.Add(dim, uintptr(d)*4)) == 0 {
				hasEmpty = hasEmpty + 1
			}
			goto _2
		_2:
			;
			d = d + 1
		}
		/* Work around ambug 4977 where indirection vectors are computed wrong. */
		if hasEmpty != 0 && hasEmpty < numdim-int32(1) && *(*int32)(unsafe.Add(dim, uintptr(numdim-int32(1))*4)) != 0 {
			error1(tls, int32(112), 0)
			/* This will assert with something like [2][][256] from a separate bug.
			 * To prevent this assert, automatically wipe the rest of the dims.
			 */
			d = 0
			for {
				if !(d < numdim-int32(1)) {
					break
				}
				*(*int32)(unsafe.Add(dim, uintptr(d)*4)) = 0
				goto _3
			_3:
				;
				d = d + 1
			}
		}
	}
	if !(eq_match_override != 0) {
		if v4 = ident != int32(iARRAY) || numdim > 0; !v4 {
			libc.X__assert_fail(tls, __ccgo_ts+3727, __ccgo_ts+104, int32(2312), uintptr(unsafe.Pointer(&__func__17)))
		}
		_ = v4 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if ident == int32(iARRAY) && *(*int32)(unsafe.Add(dim, uintptr(numdim-int32(1))*4)) == 0 {
			/* declared as "myvar[];" which is senseless (note: this *does* make
			 * sense in the case of a iREFARRAY, which is a function parameter)
			 */
			error1(tls, int32(9), 0) /* array has zero length -> invalid size */
		} /* if */
		if ident == int32(iARRAY) {
			if v4 = numdim > 0 && numdim <= int32(sDIMEN_MAX); !v4 {
				libc.X__assert_fail(tls, __ccgo_ts+3753, __ccgo_ts+104, int32(2320), uintptr(unsafe.Pointer(&__func__17)))
			}
			_ = v4 || libc.Bool(libc.Int32FromInt32(0) != 0)
			*(*cell)(size) = calc_arraysize(tls, dim, numdim, 0)
			/* first reserve space for the indirection vectors of the array, then
			 * adjust it to contain the proper values
			 * (do not use dumpzero(), as it bypasses the literal queue)
			 */
			tablesize = calc_arraysize(tls, dim, numdim-int32(1), 0)
			for {
				if !(tablesize > 0) {
					break
				}
				litadd(tls, 0)
				goto _6
			_6:
				;
				tablesize = tablesize - 1
			}
			if *(*int32)(unsafe.Add(dim, uintptr(numdim-int32(1))*4)) != 0 { /* error 9 has already been given */
				adjust_indirectiontables(tls, dim, numdim, curlit, nil, nil)
			}
		} /* if */
		return
	} /* if */
	if ident == int32(iVARIABLE) {
		if v4 = *(*cell)(size) == int32(1); !v4 {
			libc.X__assert_fail(tls, __ccgo_ts+3784, __ccgo_ts+104, int32(2335), uintptr(unsafe.Pointer(&__func__17)))
		}
		_ = v4 || libc.Bool(libc.Int32FromInt32(0) != 0)
		init1(tls, ident, bp, nil)
		if !(matchtag(tls, tag, *(*int32)(__ccgo_ptr(bp)), int32(TRUE)) != 0) {
			error1(tls, int32(213), 0)
		} /* tag mismatch */
	} else {
		if v4 = numdim > 0; !v4 {
			libc.X__assert_fail(tls, __ccgo_ts+3793, __ccgo_ts+104, int32(2340), uintptr(unsafe.Pointer(&__func__17)))
		}
		_ = v4 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if numdim == int32(1) {
			*(*cell)(size) = initvector(tls, ident, tag, *(*int32)(dim), FALSE, enumroot, nil)
		} else {
			errorfound = FALSE
			*(*constvalue)(__ccgo_ptr(bp + 24)) = constvalue{
				Fname: [64]int8{},
			} /* sizes of the final dimension */
			skipdim = 0
			if *(*int32)(unsafe.Add(dim, uintptr(numdim-int32(1))*4)) != 0 {
				*(*cell)(size) = calc_arraysize(tls, dim, numdim, 0)
			} /* calc. full size, if known */
			/* already reserve space for the indirection tables (for an array with
			 * known dimensions)
			 * (do not use dumpzero(), as it bypasses the literal queue)
			 */
			tablesize = calc_arraysize(tls, dim, numdim-int32(1), 0)
			for {
				if !(tablesize > 0) {
					break
				}
				litadd(tls, 0)
				goto _9
			_9:
				;
				tablesize = tablesize - 1
			}
			/* now initialize the sub-arrays */
			libc.Xmemset(tls, bp+4, 0, uint64(16))
			initarray(tls, ident, tag, dim, numdim, 0, curlit, __ccgo_ptr(bp+4), __ccgo_ptr(bp+24), enumroot, unsafe.Pointer(&errorfound))
			/* check the specified array dimensions with the initializer counts */
			idx = 0
			for {
				if !(idx < numdim-int32(1)) {
					break
				}
				if *(*int32)(unsafe.Add(dim, uintptr(idx)*4)) == 0 {
					*(*int32)(unsafe.Add(dim, uintptr(idx)*4)) = (*(*[4]int32)(__ccgo_ptr(bp + 4)))[idx]
				} else {
					if (*(*[4]int32)(__ccgo_ptr(bp + 4)))[idx] < *(*int32)(unsafe.Add(dim, uintptr(idx)*4)) {
						error1(tls, int32(52), 0) /* array is not fully initialized */
						err = err + 1
					} else {
						if (*(*[4]int32)(__ccgo_ptr(bp + 4)))[idx] > *(*int32)(unsafe.Add(dim, uintptr(idx)*4)) {
							error1(tls, int32(18), 0) /* initialization data exceeds declared size */
							err = err + 1
						}
					}
				} /* if */
				goto _10
			_10:
				;
				idx = idx + 1
			} /* for */
			if numdim > int32(1) && *(*int32)(unsafe.Add(dim, uintptr(numdim-int32(1))*4)) == 0 && !(errorfound != 0) && err == 0 {
				/* also look whether, by any chance, all "counted" final dimensions are
				 * the same value; if so, we can store this
				 */
				ld = (*(*constvalue)(__ccgo_ptr(bp + 24))).Fnext
				if v4 = ld != libc.UintptrFromInt32(0); !v4 {
					libc.X__assert_fail(tls, __ccgo_ts+3690, __ccgo_ts+104, int32(2379), uintptr(unsafe.Pointer(&__func__17)))
				}
				_ = v4 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if v4 = libc.Xstrtol(tls, ld+8, libc.UintptrFromInt32(0), int32(16)) == 0; !v4 {
					libc.X__assert_fail(tls, __ccgo_ts+3802, __ccgo_ts+104, int32(2380), uintptr(unsafe.Pointer(&__func__17)))
				}
				_ = v4 || libc.Bool(libc.Int32FromInt32(0) != 0)
				match = (*constvalue)(unsafe.Pointer(ld)).Fvalue
				for (*constvalue)(unsafe.Pointer(ld)).Fnext != 0 {
					ld = (*constvalue)(unsafe.Pointer(ld)).Fnext
					if match != (*constvalue)(unsafe.Pointer(ld)).Fvalue {
						match = 0
						break
					}
				}
				*(*int32)(unsafe.Add(dim, uintptr(numdim-int32(1))*4)) = match
			} /* if */
			/* after all arrays have been initalized, we know the (major) dimensions
			 * of the array and we can properly adjust the indirection vectors
			 */
			if err == 0 {
				adjust_indirectiontables(tls, dim, numdim, curlit, __ccgo_ptr(bp+24), unsafe.Pointer(&skipdim))
			}
			delete_consttable(tls, bp+24) /* clear list of minor dimension sizes */
		} /* if */
	} /* if */
	if *(*cell)(size) == 0 {
		*(*cell)(size) = litidx - curlit
	} /* number of elements defined */
}

var __func__17 = [10]int8{'i', 'n', 'i', 't', 'i', 'a', 'l', 's', '2'}

func initials(tls *libc.TLS, ident int32, tag int32, size unsafe.Pointer, dim unsafe.Pointer, numdim int32, enumroot uintptr) {
	initials2(tls, ident, tag, size, dim, numdim, enumroot, -int32(1), -int32(1))
}

func initarray(tls *libc.TLS, ident int32, tag int32, dim unsafe.Pointer, numdim int32, cur int32, startlit int32, counteddim unsafe.Pointer, lastdim unsafe.Pointer, enumroot uintptr, errorfound unsafe.Pointer) (r cell) {
	var abortparse, idx int32
	var disable int8
	var dsize, totalsize cell
	var v1 bool
	_, _, _, _, _, _ = abortparse, disable, dsize, idx, totalsize, v1
	disable = FALSE
	if v1 = cur >= 0 && cur < numdim; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3830, __ccgo_ts+104, int32(2418), uintptr(unsafe.Pointer(&__func__18)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = startlit >= 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3851, __ccgo_ts+104, int32(2419), uintptr(unsafe.Pointer(&__func__18)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = cur+int32(2) <= numdim; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3863, __ccgo_ts+104, int32(2420), uintptr(unsafe.Pointer(&__func__18)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* there must be 2 dimensions or more to do */
	if v1 = errorfound != nil && *(*int32)(errorfound) == FALSE; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3877, __ccgo_ts+104, int32(2421), uintptr(unsafe.Pointer(&__func__18)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	totalsize = 0
	needtoken(tls, int32('{'))
	idx = 0
	abortparse = libc.Int32FromInt32(FALSE)
	for {
		if !!(abortparse != 0) {
			break
		}
		/* In case the major dimension is zero, we need to store the offset
		 * to the newly detected sub-array into the indirection table; i.e.
		 * this table needs to be expanded and updated.
		 * In the current design, the indirection vectors for a multi-dimensional
		 * array are adjusted after parsing all initiallers. Hence, it is only
		 * necessary at this point to reserve space for an extra cell in the
		 * indirection vector.
		 */
		if *(*int32)(unsafe.Add(dim, uintptr(cur)*4)) == 0 {
			litinsert(tls, 0, startlit)
		} else {
			if idx >= *(*int32)(unsafe.Add(dim, uintptr(cur)*4)) {
				error1(tls, int32(18), 0) /* initialization data exceeds array size */
				break
			}
		} /* if */
		if cur+int32(2) < numdim {
			dsize = initarray(tls, ident, tag, dim, numdim, cur+int32(1), startlit, counteddim, lastdim, enumroot, errorfound)
		} else {
			dsize = initvector(tls, ident, tag, *(*int32)(unsafe.Add(dim, uintptr(cur+int32(1))*4)), int32(TRUE), enumroot, errorfound)
			/* The final dimension may be variable length. We need to keep the
			 * lengths of the final dimensions in order to set the indirection
			 * vectors for the next-to-last dimension.
			 */
			append_constval__ccgo_gp(tls, lastdim, itoh(tls, libc.Uint32FromInt32(idx)), dsize, 0)
		} /* if */
		totalsize = totalsize + dsize
		if *(*int32)(errorfound) != 0 || !(matchtoken(tls, int32(',')) != 0) {
			abortparse = int32(TRUE)
		}
		disable = sLiteralQueueDisabled
		sLiteralQueueDisabled = int8(TRUE)
		if matchtoken(tls, int32('}')) != 0 {
			abortparse = int32(TRUE)
			lexpush(tls)
		}
		sLiteralQueueDisabled = disable
		goto _5
	_5:
		;
		idx = idx + 1
	} /* for */
	needtoken(tls, int32('}'))
	if v1 = counteddim != nil; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3916, __ccgo_ts+104, int32(2462), uintptr(unsafe.Pointer(&__func__18)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if *(*int32)(unsafe.Add(counteddim, uintptr(cur)*4)) > 0 {
		if idx < *(*int32)(unsafe.Add(counteddim, uintptr(cur)*4)) {
			error1(tls, int32(52), 0)
		} else {
			if idx > *(*int32)(unsafe.Add(counteddim, uintptr(cur)*4)) {
				error1(tls, int32(18), 0)
			}
		} /* initialization data exceeds declared size */
	} /* if */
	*(*int32)(unsafe.Add(counteddim, uintptr(cur)*4)) = idx
	return totalsize + *(*int32)(unsafe.Add(dim, uintptr(cur)*4)) /* size of sub-arrays + indirection vector */
}

var __func__18 = [10]int8{'i', 'n', 'i', 't', 'a', 'r', 'r', 'a', 'y'}

// C documentation
//
//	/*  initvector
//	 *  Initialize a single dimensional array
//	 */
func initvector(tls *libc.TLS, ident int32, tag int32, size cell, fillzero int32, enumroot uintptr, errorfound unsafe.Pointer) (r cell) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var curlit, ellips, fieldlit, i, matchbrace, rtag, v3 int32
	var enumfield, symfield, v2 uintptr
	var prev1, prev2, step, step1 cell
	var v1 bool
	var _ /* ctag at bp+0 */ int32
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = curlit, ellips, enumfield, fieldlit, i, matchbrace, prev1, prev2, rtag, step, step1, symfield, v1, v2, v3
	prev1 = 0
	prev2 = 0
	ellips = FALSE
	curlit = litidx
	if v1 = ident == int32(iARRAY) || ident == int32(iREFARRAY); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3933, __ccgo_ts+104, int32(2485), uintptr(unsafe.Pointer(&__func__19)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if matchtoken(tls, int32('{')) != 0 {
		if enumroot != libc.UintptrFromInt32(0) {
			v2 = (*constvalue)(unsafe.Pointer(enumroot)).Fnext
		} else {
			v2 = libc.UintptrFromInt32(0)
		}
		enumfield = v2
		for cond := true; cond; cond = matchtoken(tls, int32(',')) != 0 {
			fieldlit = litidx
			if matchtoken(tls, int32('}')) != 0 { /* to allow for trailing ',' after the initialization */
				lexpush(tls)
				break
			} /* if */
			v3 = matchtoken(tls, int32(tELLIPS))
			ellips = v3
			if v3 != 0 {
				break
			}
			/* for enumeration fields, allow another level of braces ("{...}") */
			matchbrace = 0 /* preset */
			ellips = 0
			if enumfield != libc.UintptrFromInt32(0) {
				matchbrace = matchtoken(tls, int32('{'))
			}
			for {
				prev2 = prev1
				prev1 = init1(tls, ident, bp, errorfound)
				if !(matchbrace != 0) {
					break
				}
				v3 = matchtoken(tls, int32(tELLIPS))
				ellips = v3
				if v3 != 0 {
					break
				}
				if !(matchtoken(tls, int32(',')) != 0) {
					needtoken(tls, int32('}'))
					break
				} /* for */
				goto _4
			_4:
			} /* for */
			/* if this array is based on an enumeration, fill the "field" up with
			 * zeros, and toggle the tag
			 */
			if enumroot != libc.UintptrFromInt32(0) && enumfield == libc.UintptrFromInt32(0) {
				error1(tls, int32(227), 0)
			} /* more initiallers than enum fields */
			rtag = tag /* preset, may be overridden by enum field tag */
			if enumfield != libc.UintptrFromInt32(0) {
				symfield = findconst(tls, enumfield+8)
				if v1 = symfield != libc.UintptrFromInt32(0); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3967, __ccgo_ts+104, int32(2523), uintptr(unsafe.Pointer(&__func__19)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if v1 = fieldlit < litidx; !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3982, __ccgo_ts+104, int32(2524), uintptr(unsafe.Pointer(&__func__19)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if litidx-fieldlit > (*(*struct {
					Flength cell
					Flevel  int16
				})(unsafe.Pointer(symfield + 120))).Flength {
					error1(tls, int32(228), 0)
				} /* length of initialler exceeds size of the enum field */
				if ellips != 0 {
					step = prev1 - prev2
				} else {
					step = 0
					prev1 = 0
				} /* if */
				i = litidx - fieldlit
				for {
					if !(i < (*(*struct {
						Flength cell
						Flevel  int16
					})(unsafe.Pointer(symfield + 120))).Flength) {
						break
					}
					prev1 = prev1 + step
					litadd(tls, prev1)
					goto _8
				_8:
					;
					i = i + 1
				} /* for */
				rtag = *(*int32)(unsafe.Pointer(&(*symbol)(unsafe.Pointer(symfield)).Fx)) /* set the expected tag to the index tag */
				enumfield = (*constvalue)(unsafe.Pointer(enumfield)).Fnext
			} /* if */
			if !(matchtag(tls, rtag, *(*int32)(__ccgo_ptr(bp)), int32(TRUE)) != 0) {
				error1(tls, int32(213), 0)
			} /* tag mismatch */
		} /* do */
		needtoken(tls, int32('}'))
	} else {
		init1(tls, ident, bp, errorfound)
		if !(matchtag(tls, tag, *(*int32)(__ccgo_ptr(bp)), int32(TRUE)) != 0) {
			error1(tls, int32(213), 0)
		} /* tagname mismatch */
	} /* if */
	/* fill up the literal queue with a series */
	if ellips != 0 {
		if litidx-curlit == int32(1) {
			v3 = libc.Int32FromInt32(0)
		} else {
			v3 = prev1 - prev2
		}
		step1 = v3
		if size == 0 || litidx-curlit == 0 {
			error1(tls, int32(41), 0)
		} else {
			if litidx-curlit == size {
				error1(tls, int32(18), 0)
			}
		} /* initialisation data exceeds declared size */
		for litidx-curlit < size {
			prev1 = prev1 + step1
			litadd(tls, prev1)
		} /* while */
	} /* if */
	if fillzero != 0 && size > 0 {
		for litidx-curlit < size {
			litadd(tls, 0)
		}
	} /* if */
	if size == 0 {
		size = litidx - curlit /* number of elements defined */
	} else {
		if litidx-curlit > size { /* e.g. "myvar[3]={1,2,3,4};" */
			error1(tls, int32(18), 0) /* initialisation data exceeds declared size */
			litidx = size + curlit    /* avoid overflow in memory moves */
		}
	} /* if */
	return size
}

var __func__19 = [11]int8{'i', 'n', 'i', 't', 'v', 'e', 'c', 't', 'o', 'r'}

// C documentation
//
//	/*  init
//	 *
//	 *  Evaluate one initializer.
//	 */
func init1(tls *libc.TLS, ident int32, tag uintptr, errorfound unsafe.Pointer) (r cell) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* i at bp+0 */ cell
	*(*cell)(__ccgo_ptr(bp)) = 0
	if matchtoken(tls, int32(tSTRING)) != 0 {
		/* lex() automatically stores strings in the literal table (and
		 * increases "litidx") */
		if ident == int32(iVARIABLE) {
			error1(tls, int32(6), 0) /* must be assigned to an array */
			litidx = int32(1)        /* reset literal queue */
		} /* if */
		*(*int32)(__ccgo_ptr(tag)) = 0
	} else {
		if constexpr(tls, bp, tag, libc.UintptrFromInt32(0)) != 0 {
			litadd(tls, *(*cell)(__ccgo_ptr(bp))) /* store expression result in literal table */
		} else {
			if errorfound != nil {
				*(*int32)(errorfound) = int32(TRUE)
			}
		}
	} /* if */
	return *(*cell)(__ccgo_ptr(bp))
}

// C documentation
//
//	/*  needsub
//	 *
//	 *  Get required array size
//	 */
func needsub(tls *libc.TLS, tag uintptr, enumroot unsafe.Pointer) (r cell) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var v1 bool
	var _ /* sym at bp+8 */ uintptr
	var _ /* val at bp+0 */ cell
	_ = v1
	if v1 = tag != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3998, __ccgo_ts+104, int32(2608), uintptr(unsafe.Pointer(&__func__20)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	*(*int32)(__ccgo_ptr(tag)) = 0
	if enumroot != nil {
		*(*uintptr)(enumroot) = libc.UintptrFromInt32(0)
	} /* preset */
	if matchtoken(tls, int32(']')) != 0 { /* we have already seen "[" */
		return 0
	} /* zero size (like "char msg[]") */
	constexpr(tls, bp, tag, bp+8) /* get value (must be constant expression) */
	if *(*cell)(__ccgo_ptr(bp)) < 0 {
		error1(tls, int32(9), 0) /* negative array size is invalid; assumed zero */
		*(*cell)(__ccgo_ptr(bp)) = 0
	} /* if */
	needtoken(tls, int32(']'))
	if enumroot != nil {
		/* get the field list for an enumeration */
		if v1 = *(*uintptr)(enumroot) == libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+4008, __ccgo_ts+104, int32(2624), uintptr(unsafe.Pointer(&__func__20)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* should have been preset */
		if v1 = *(*uintptr)(__ccgo_ptr(bp + 8)) == libc.UintptrFromInt32(0) || int32((*symbol)(unsafe.Pointer(*(*uintptr)(__ccgo_ptr(bp + 8)))).Fident) == int32(iCONSTEXPR); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+4024, __ccgo_ts+104, int32(2625), uintptr(unsafe.Pointer(&__func__20)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if *(*uintptr)(__ccgo_ptr(bp + 8)) != libc.UintptrFromInt32(0) && int32((*symbol)(unsafe.Pointer(*(*uintptr)(__ccgo_ptr(bp + 8)))).Fusage)&int32(uENUMROOT) == int32(uENUMROOT) {
			if v1 = *(*uintptr)(unsafe.Pointer(*(*uintptr)(__ccgo_ptr(bp + 8)) + 120)) != libc.UintptrFromInt32(0); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+4060, __ccgo_ts+104, int32(2627), uintptr(unsafe.Pointer(&__func__20)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			*(*uintptr)(enumroot) = *(*uintptr)(unsafe.Pointer(*(*uintptr)(__ccgo_ptr(bp + 8)) + 120))
		} /* if */
	} /* if */
	return *(*cell)(__ccgo_ptr(bp)) /* return array size */
}

var __func__20 = [8]int8{'n', 'e', 'e', 'd', 's', 'u', 'b'}

// C documentation
//
//	/*  decl_const  - declare a single constant
//	 *
//	 */
func decl_const(tls *libc.TLS, vclass int32) {
	bp := tls.Alloc(112)
	defer tls.Free(112)
	var orgfline, symbolline, tag int32
	var sym uintptr
	var _ /* constname at bp+0 */ [64]int8
	var _ /* exprtag at bp+80 */ int32
	var _ /* str at bp+72 */ uintptr
	var _ /* val at bp+64 */ cell
	_, _, _, _ = orgfline, sym, symbolline, tag
	insert_docstring_separator(tls) /* see comment in newfunc() */
	tag = pc_addtag(tls, libc.UintptrFromInt32(0))
	if lex(tls, bp+64, bp+72) != int32(tSYMBOL) { /* read in (new) token */
		error1(tls, int32(20), libc.VaList(bp+96, *(*uintptr)(__ccgo_ptr(bp + 72))))
	} /* invalid symbol name */
	symbolline = fline                                      /* save line where symbol was found */
	libc.Xstrcpy(tls, bp, *(*uintptr)(__ccgo_ptr(bp + 72))) /* save symbol name */
	needtoken(tls, int32('='))
	constexpr(tls, bp+64, bp+80, libc.UintptrFromInt32(0)) /* get value */
	needtoken(tls, int32(tTERM))
	/* add_constant() checks for duplicate definitions */
	if !(matchtag(tls, tag, *(*int32)(__ccgo_ptr(bp + 80)), FALSE) != 0) {
		/* temporarily reset the line number to where the symbol was defined */
		orgfline = fline
		fline = symbolline
		error1(tls, int32(213), 0) /* tagname mismatch */
		fline = orgfline
	} /* if */
	sym = add_constant(tls, bp, *(*cell)(__ccgo_ptr(bp + 64)), vclass, tag)
	if sym != libc.UintptrFromInt32(0) {
		sc_attachdocumentation(tls, sym)
	} /* attach any documenation to the function */
}

// C documentation
//
//	/*  decl_enum   - declare enumerated constants
//	 *
//	 */
func decl_enum(tls *libc.TLS, vclass int32) {
	bp := tls.Alloc(192)
	defer tls.Free(192)
	var enumroot, enumsym, sym, v2 uintptr
	var explicittag, idxtag, tag, tok int32
	var v1 cell
	var v5 bool
	var _ /* constname at bp+64 */ [64]int8
	var _ /* enumname at bp+0 */ [64]int8
	var _ /* fieldtag at bp+160 */ int32
	var _ /* increment at bp+152 */ cell
	var _ /* multiplier at bp+156 */ cell
	var _ /* size at bp+136 */ cell
	var _ /* str at bp+144 */ uintptr
	var _ /* val at bp+128 */ cell
	var _ /* value at bp+132 */ cell
	_, _, _, _, _, _, _, _, _, _ = enumroot, enumsym, explicittag, idxtag, sym, tag, tok, v1, v2, v5
	/* get an explicit tag, if any (we need to remember whether an explicit
	 * tag was passed, even if that explicit tag was "_:", so we cannot call
	 * pc_addtag() here
	 */
	if lex(tls, bp+128, bp+144) == int32(tLABEL) {
		tag = pc_addtag(tls, *(*uintptr)(__ccgo_ptr(bp + 144)))
		explicittag = int32(TRUE)
	} else {
		lexpush(tls)
		tag = 0
		explicittag = FALSE
	} /* if */
	/* get optional enum name (also serves as a tag if no explicit tag was set) */
	if lex(tls, bp+128, bp+144) == int32(tSYMBOL) { /* read in (new) token */
		libc.Xstrcpy(tls, bp, *(*uintptr)(__ccgo_ptr(bp + 144))) /* save enum name (last constant) */
		if !(explicittag != 0) {
			tag = pc_addtag(tls, bp)
		}
	} else {
		lexpush(tls) /* analyze again */
		(*(*[64]int8)(__ccgo_ptr(bp)))[0] = int8('\000')
	} /* if */
	/* get increment and multiplier */
	*(*cell)(__ccgo_ptr(bp + 152)) = int32(1)
	*(*cell)(__ccgo_ptr(bp + 156)) = int32(1)
	if matchtoken(tls, int32('(')) != 0 {
		if matchtoken(tls, int32(taADD)) != 0 {
			constexpr(tls, bp+152, libc.UintptrFromInt32(0), libc.UintptrFromInt32(0))
		} else {
			if matchtoken(tls, int32(taMULT)) != 0 {
				constexpr(tls, bp+156, libc.UintptrFromInt32(0), libc.UintptrFromInt32(0))
			} else {
				if matchtoken(tls, int32(taSHL)) != 0 {
					constexpr(tls, bp+128, libc.UintptrFromInt32(0), libc.UintptrFromInt32(0))
					for {
						v1 = *(*cell)(__ccgo_ptr(bp + 128))
						*(*cell)(__ccgo_ptr(bp + 128)) = *(*cell)(__ccgo_ptr(bp + 128)) - 1
						if !(v1 > 0) {
							break
						}
						*(*cell)(__ccgo_ptr(bp + 156)) = *(*cell)(__ccgo_ptr(bp + 156)) * int32(2)
					}
				}
			}
		} /* if */
		needtoken(tls, int32(')'))
	} /* if */
	if libc.Xstrlen(tls, bp) > uint64(0) {
		/* already create the root symbol, so the fields can have it as their "parent" */
		enumsym = add_constant(tls, bp, 0, vclass, tag)
		if enumsym != libc.UintptrFromInt32(0) {
			v2 = enumsym + 94
			*(*int16)(unsafe.Pointer(v2)) = int16(int32(*(*int16)(unsafe.Pointer(v2))) | libc.Int32FromInt32(uENUMROOT))
		}
		/* start a new list for the element names */
		v2 = libc.Xmalloc(tls, uint64(80))
		enumroot = v2
		if v2 == libc.UintptrFromInt32(0) {
			error1(tls, int32(103), 0)
		} /* insufficient memory (fatal error) */
		libc.Xmemset(tls, enumroot, 0, uint64(80))
	} else {
		enumsym = libc.UintptrFromInt32(0)
		enumroot = libc.UintptrFromInt32(0)
	} /* if */
	needtoken(tls, int32('{'))
	/* go through all constants */
	*(*cell)(__ccgo_ptr(bp + 132)) = 0 /* default starting value */
	for cond := true; cond; cond = matchtoken(tls, int32(',')) != 0 {
		if matchtoken(tls, int32('}')) != 0 { /* quick exit if '}' follows ',' */
			lexpush(tls)
			break
		} /* if */
		idxtag = pc_addtag(tls, libc.UintptrFromInt32(0)) /* optional explicit item tag */
		tok = lex(tls, bp+128, bp+144)                    /* read in (new) token */
		if tok != int32(tSYMBOL) {
			error1(tls, int32(20), libc.VaList(bp+176, *(*uintptr)(__ccgo_ptr(bp + 144))))
		} /* invalid symbol name */
		libc.Xstrcpy(tls, bp+64, *(*uintptr)(__ccgo_ptr(bp + 144)))     /* save symbol name */
		*(*cell)(__ccgo_ptr(bp + 136)) = *(*cell)(__ccgo_ptr(bp + 152)) /* default increment of 'val' */
		if matchtoken(tls, int32('[')) != 0 {
			constexpr(tls, bp+136, bp+160, libc.UintptrFromInt32(0)) /* get size */
			needtoken(tls, int32(']'))
		} /* if */
		if matchtoken(tls, int32('=')) != 0 {
			constexpr(tls, bp+132, libc.UintptrFromInt32(0), libc.UintptrFromInt32(0))
		} /* get value */
		/* add_constant() checks whether a variable (global or local) or
		 * a constant with the same name already exists
		 */
		sym = add_constant(tls, bp+64, *(*cell)(__ccgo_ptr(bp + 132)), vclass, tag)
		if sym == libc.UintptrFromInt32(0) {
			continue
		} /* error message already given */
		/* set the item tag and the item size, for use in indexing arrays */
		*(*int32)(unsafe.Pointer(&(*symbol)(unsafe.Pointer(sym)).Fx)) = idxtag
		(*symbol)(unsafe.Pointer(sym)).Ffieldtag = *(*int32)(__ccgo_ptr(bp + 160))
		(*(*struct {
			Flength cell
			Flevel  int16
		})(unsafe.Pointer(sym + 120))).Flength = *(*cell)(__ccgo_ptr(bp + 136))
		(*(*struct {
			Flength cell
			Flevel  int16
		})(unsafe.Pointer(sym + 120))).Flevel = 0
		(*symbol)(unsafe.Pointer(sym)).Fparent = enumsym
		/* add the constant to a separate list as well */
		if enumroot != libc.UintptrFromInt32(0) {
			v2 = sym + 94
			*(*int16)(unsafe.Pointer(v2)) = int16(int32(*(*int16)(unsafe.Pointer(v2))) | libc.Int32FromInt32(uENUMFIELD))
			append_constval__ccgo_gp(tls, unsafe.Pointer(enumroot), bp+64, *(*cell)(__ccgo_ptr(bp + 132)), 0)
		} /* if */
		if *(*cell)(__ccgo_ptr(bp + 156)) == int32(1) {
			*(*cell)(__ccgo_ptr(bp + 132)) = *(*cell)(__ccgo_ptr(bp + 132)) + *(*cell)(__ccgo_ptr(bp + 136))
		} else {
			*(*cell)(__ccgo_ptr(bp + 132)) = *(*cell)(__ccgo_ptr(bp + 132)) * (*(*cell)(__ccgo_ptr(bp + 136)) * *(*cell)(__ccgo_ptr(bp + 156)))
		}
	}
	needtoken(tls, int32('}'))  /* terminates the constant list */
	matchtoken(tls, int32(';')) /* eat an optional ; */
	/* set the enum name to the "next" value (typically the last value plus one) */
	if enumsym != libc.UintptrFromInt32(0) {
		if v5 = int32((*symbol)(unsafe.Pointer(enumsym)).Fusage)&int32(uENUMROOT) != 0; !v5 {
			libc.X__assert_fail(tls, __ccgo_ts+4084, __ccgo_ts+104, int32(2784), uintptr(unsafe.Pointer(&__func__21)))
		}
		_ = v5 || libc.Bool(libc.Int32FromInt32(0) != 0)
		(*symbol)(unsafe.Pointer(enumsym)).Faddr = *(*cell)(__ccgo_ptr(bp + 132))
		/* assign the constant list */
		if v5 = enumroot != libc.UintptrFromInt32(0); !v5 {
			libc.X__assert_fail(tls, __ccgo_ts+4116, __ccgo_ts+104, int32(2787), uintptr(unsafe.Pointer(&__func__21)))
		}
		_ = v5 || libc.Bool(libc.Int32FromInt32(0) != 0)
		*(*uintptr)(unsafe.Pointer(enumsym + 120)) = enumroot
		sc_attachdocumentation(tls, enumsym) /* attach any documenation to the enumeration */
	} /* if */
}

var __func__21 = [10]int8{'d', 'e', 'c', 'l', '_', 'e', 'n', 'u', 'm'}

func getstates(tls *libc.TLS, funcname uintptr) (r int32) {
	bp := tls.Alloc(176)
	defer tls.Free(176)
	var automaton, state uintptr
	var fsa, islabel, state_id, v1 int32
	var v2 bool
	var _ /* count at bp+152 */ int32
	var _ /* fsaname at bp+0 */ [64]int8
	var _ /* list at bp+144 */ uintptr
	var _ /* listsize at bp+156 */ int32
	var _ /* statename at bp+64 */ [64]int8
	var _ /* str at bp+136 */ uintptr
	var _ /* val at bp+128 */ cell
	_, _, _, _, _, _, _ = automaton, fsa, islabel, state, state_id, v1, v2
	if !(matchtoken(tls, int32('<')) != 0) {
		return 0
	}
	if matchtoken(tls, int32('>')) != 0 {
		return -int32(1)
	} /* special construct: all other states (fall-back) */
	*(*int32)(__ccgo_ptr(bp + 152)) = 0
	*(*int32)(__ccgo_ptr(bp + 156)) = 0
	*(*uintptr)(__ccgo_ptr(bp + 144)) = libc.UintptrFromInt32(0)
	fsa = -int32(1)
	for cond := true; cond; cond = matchtoken(tls, int32(',')) != 0 {
		v1 = matchtoken(tls, int32(tLABEL))
		islabel = v1
		if !(v1 != 0) && !(needtoken(tls, int32(tSYMBOL)) != 0) {
			break
		}
		tokeninfo(tls, bp+128, bp+136)
		if v2 = libc.Xstrlen(tls, *(*uintptr)(__ccgo_ptr(bp + 136))) < uint64(64); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+4131, __ccgo_ts+104, int32(2818), uintptr(unsafe.Pointer(&__func__22)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		libc.Xstrcpy(tls, bp, *(*uintptr)(__ccgo_ptr(bp + 136))) /* assume this is the name of the automaton */
		if islabel != 0 || matchtoken(tls, int32(':')) != 0 {
			/* token is an automaton name, add the name and get a new token */
			if !(needtoken(tls, int32(tSYMBOL)) != 0) {
				break
			}
			tokeninfo(tls, bp+128, bp+136)
			if v2 = libc.Xstrlen(tls, *(*uintptr)(__ccgo_ptr(bp + 136))) < uint64(64); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+4158, __ccgo_ts+104, int32(2825), uintptr(unsafe.Pointer(&__func__22)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			libc.Xstrcpy(tls, bp+64, *(*uintptr)(__ccgo_ptr(bp + 136)))
		} else {
			/* the token was the state name (part of an anynymous automaton) */
			if v2 = libc.Xstrlen(tls, bp) < uint64(64); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+4187, __ccgo_ts+104, int32(2829), uintptr(unsafe.Pointer(&__func__22)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			libc.Xstrcpy(tls, bp+64, bp)
			(*(*[64]int8)(__ccgo_ptr(bp)))[0] = int8('\000')
		} /* if */
		if fsa < 0 || int32((*(*[64]int8)(__ccgo_ptr(bp)))[0]) != int32('\000') {
			automaton = automaton_add(tls, bp)
			if v2 = automaton != libc.UintptrFromInt32(0); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+4220, __ccgo_ts+104, int32(2835), uintptr(unsafe.Pointer(&__func__22)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if fsa >= 0 && int32((*constvalue)(unsafe.Pointer(automaton)).Findex) != fsa {
				error1(tls, int32(83), libc.VaList(bp+168, funcname))
			} /* multiple automatons for a single function */
			fsa = int32((*constvalue)(unsafe.Pointer(automaton)).Findex)
		} /* if */
		state = state_add(tls, bp+64, fsa)
		/* add this state to the state combination list (it will be attached to the
		 * automaton later) */
		state_buildlist(tls, bp+144, bp+156, bp+152, (*constvalue)(unsafe.Pointer(state)).Fvalue)
	}
	needtoken(tls, int32('>'))
	if *(*int32)(__ccgo_ptr(bp + 152)) > 0 {
		if v2 = automaton != libc.UintptrFromInt32(0); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+4220, __ccgo_ts+104, int32(2848), uintptr(unsafe.Pointer(&__func__22)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if v2 = fsa >= 0; !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+4236, __ccgo_ts+104, int32(2849), uintptr(unsafe.Pointer(&__func__22)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		state_id = state_addlist(tls, *(*uintptr)(__ccgo_ptr(bp + 144)), *(*int32)(__ccgo_ptr(bp + 152)), fsa)
		if v2 = state_id > 0; !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+4243, __ccgo_ts+104, int32(2851), uintptr(unsafe.Pointer(&__func__22)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
	} else {
		/* error is already given */
		state_id = 0
	} /* if */
	if *(*uintptr)(__ccgo_ptr(bp + 144)) != libc.UintptrFromInt32(0) {
		libc.Xfree(tls, *(*uintptr)(__ccgo_ptr(bp + 144)))
	}
	return state_id
}

var __func__22 = [10]int8{'g', 'e', 't', 's', 't', 'a', 't', 'e', 's'}

func attachstatelist(tls *libc.TLS, sym uintptr, state_id int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var stateptr, v2 uintptr
	var v1 bool
	_, _, _ = stateptr, v1, v2
	if v1 = sym != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+104, int32(2864), uintptr(unsafe.Pointer(&__func__23)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uDEFINE) != 0 && ((*symbol)(unsafe.Pointer(sym)).Fstates == libc.UintptrFromInt32(0) || state_id == 0) {
		error1(tls, int32(21), libc.VaList(bp+8, sym+16))
	} /* function already defined, either without states or the current definition has no states */
	if state_id != 0 {
		if (*symbol)(unsafe.Pointer(sym)).Fstates == libc.UintptrFromInt32(0) {
			v2 = libc.Xmalloc(tls, uint64(80))
			(*symbol)(unsafe.Pointer(sym)).Fstates = v2
			if v2 == libc.UintptrFromInt32(0) {
				error1(tls, int32(103), 0)
			} /* insufficient memory (fatal error) */
			libc.Xmemset(tls, (*symbol)(unsafe.Pointer(sym)).Fstates, 0, uint64(80))
		} /* if */
		/* see whether the id already exists (add new state only if it does not
		 * yet exist
		 */
		if v1 = (*symbol)(unsafe.Pointer(sym)).Fstates != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+4254, __ccgo_ts+104, int32(2879), uintptr(unsafe.Pointer(&__func__23)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		stateptr = (*constvalue)(unsafe.Pointer((*symbol)(unsafe.Pointer(sym)).Fstates)).Fnext
		for {
			if !(stateptr != libc.UintptrFromInt32(0) && int32((*constvalue)(unsafe.Pointer(stateptr)).Findex) != state_id) {
				break
			}
			/* nothing */
			goto _4
		_4:
			;
			stateptr = (*constvalue)(unsafe.Pointer(stateptr)).Fnext
		}
		if v1 = state_id <= int32(SHRT_MAX); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+4272, __ccgo_ts+104, int32(2882), uintptr(unsafe.Pointer(&__func__23)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if stateptr == libc.UintptrFromInt32(0) {
			append_constval__ccgo_gp(tls, unsafe.Pointer((*symbol)(unsafe.Pointer(sym)).Fstates), __ccgo_ts+648, code_idx, int16(state_id))
		} else {
			if (*constvalue)(unsafe.Pointer(stateptr)).Fvalue == 0 {
				(*constvalue)(unsafe.Pointer(stateptr)).Fvalue = code_idx
			} else {
				error1(tls, int32(84), libc.VaList(bp+8, sym+16))
			}
		}
		/* also check for another conflicting situation: a fallback function
		 * without any states
		 */
		if state_id == -int32(1) && sc_status != int32(statFIRST) {
			/* in the second round, all states should have been accumulated */
			if v1 = (*symbol)(unsafe.Pointer(sym)).Fstates != libc.UintptrFromInt32(0); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+4254, __ccgo_ts+104, int32(2894), uintptr(unsafe.Pointer(&__func__23)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			stateptr = (*constvalue)(unsafe.Pointer((*symbol)(unsafe.Pointer(sym)).Fstates)).Fnext
			for {
				if !(stateptr != libc.UintptrFromInt32(0) && int32((*constvalue)(unsafe.Pointer(stateptr)).Findex) == -int32(1)) {
					break
				}
				/* nothing */
				goto _7
			_7:
				;
				stateptr = (*constvalue)(unsafe.Pointer(stateptr)).Fnext
			}
			if stateptr == libc.UintptrFromInt32(0) {
				error1(tls, int32(85), libc.VaList(bp+8, sym+16))
			} /* no states are defined for this function */
		} /* if */
	} /* if */
}

var __func__23 = [16]int8{'a', 't', 't', 'a', 'c', 'h', 's', 't', 'a', 't', 'e', 'l', 'i', 's', 't'}

// C documentation
//
//	/*
//	 *  Finds a function in the global symbol table or creates a new entry.
//	 *  It does some basic processing and error checking.
//	 */
func fetchfunc(tls *libc.TLS, name uintptr, tag int32) (r uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var sym, v1 uintptr
	var v2 bool
	_, _, _ = sym, v1, v2
	v1 = findglb(tls, name)
	sym = v1
	if v1 != uintptr(0) { /* already in symbol table? */
		if int32((*symbol)(unsafe.Pointer(sym)).Fident) != int32(iFUNCTN) {
			error1(tls, int32(21), libc.VaList(bp+8, name)) /* yes, but not as a function */
			return libc.UintptrFromInt32(0)                 /* make sure the old symbol is not damaged */
		} else {
			if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uNATIVE) != 0 {
				error1(tls, int32(21), libc.VaList(bp+8, name)) /* yes, and it is a native */
			}
		} /* if */
		if v2 = int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == sGLOBAL; !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+4291, __ccgo_ts+104, int32(2918), uintptr(unsafe.Pointer(&__func__24)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uPROTOTYPED) != 0 && (*symbol)(unsafe.Pointer(sym)).Ftag != tag {
			error1(tls, int32(25), 0)
		} /* mismatch from earlier prototype */
		if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uDEFINE) == 0 {
			/* as long as the function stays undefined, update the address and the tag */
			if (*symbol)(unsafe.Pointer(sym)).Fstates == libc.UintptrFromInt32(0) {
				(*symbol)(unsafe.Pointer(sym)).Faddr = code_idx
			}
			(*symbol)(unsafe.Pointer(sym)).Ftag = tag
		} /* if */
	} else {
		/* don't set the "uDEFINE" flag; it may be a prototype */
		sym = addsym(tls, name, code_idx, int32(iFUNCTN), sGLOBAL, tag, 0)
		if v2 = sym != libc.UintptrFromInt32(0); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+104, int32(2930), uintptr(unsafe.Pointer(&__func__24)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0) /* fatal error 103 must be given on error */
		/* assume no arguments */
		*(*uintptr)(unsafe.Pointer(sym + 120)) = libc.Xcalloc(tls, uint64(1), uint64(160))
		/* set library ID to NULL (only for native functions) */
		*(*uintptr)(unsafe.Pointer(sym + 112)) = libc.UintptrFromInt32(0)
		/* set the required stack size to zero (only for non-native functions) */
		*(*int64)(unsafe.Pointer(sym + 112)) = int64(1) /* 1 for PROC opcode */
	} /* if */
	if pc_deprecate != libc.UintptrFromInt32(0) {
		if v2 = sym != libc.UintptrFromInt32(0); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+104, int32(2939), uintptr(unsafe.Pointer(&__func__24)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		v1 = sym + 96
		*(*int8)(unsafe.Pointer(v1)) = int8(int32(*(*int8)(unsafe.Pointer(v1))) | libc.Int32FromInt32(flgDEPRECATED))
		if sc_status == int32(statWRITE) {
			if (*symbol)(unsafe.Pointer(sym)).Fdocumentation != libc.UintptrFromInt32(0) {
				libc.Xfree(tls, (*symbol)(unsafe.Pointer(sym)).Fdocumentation)
				(*symbol)(unsafe.Pointer(sym)).Fdocumentation = libc.UintptrFromInt32(0)
			} /* if */
			(*symbol)(unsafe.Pointer(sym)).Fdocumentation = pc_deprecate
		} else {
			libc.Xfree(tls, pc_deprecate)
		} /* if */
		pc_deprecate = libc.UintptrFromInt32(0)
	} /* if */
	return sym
}

var __func__24 = [10]int8{'f', 'e', 't', 'c', 'h', 'f', 'u', 'n', 'c'}

// C documentation
//
//	/* This routine adds symbolic information for each argument.
//	 */
func define_args(tls *libc.TLS) {
	var sym uintptr
	var v1 bool
	_, _ = sym, v1
	/* At this point, no local variables have been declared. All
	 * local symbols are function arguments.
	 */
	sym = loctab.Fnext
	for sym != libc.UintptrFromInt32(0) {
		if v1 = int32((*symbol)(unsafe.Pointer(sym)).Fident) != iLABEL; !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+4312, __ccgo_ts+104, int32(2966), uintptr(unsafe.Pointer(&__func__25)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if v1 = int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == int32(sLOCAL); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+4331, __ccgo_ts+104, int32(2967), uintptr(unsafe.Pointer(&__func__25)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		markexpr(tls, int32(sLDECL), sym+16, (*symbol)(unsafe.Pointer(sym)).Faddr) /* mark for better optimization */
		sym = (*symbol)(unsafe.Pointer(sym)).Fnext
	} /* while */
}

var __func__25 = [12]int8{'d', 'e', 'f', 'i', 'n', 'e', '_', 'a', 'r', 'g', 's'}

func operatorname(tls *libc.TLS, name uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var opertok int32
	var v1 bool
	var _ /* str at bp+0 */ uintptr
	var _ /* val at bp+8 */ cell
	_, _ = opertok, v1
	if v1 = name != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+4351, __ccgo_ts+104, int32(2979), uintptr(unsafe.Pointer(&__func__26)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	/* check the operator */
	opertok = lex(tls, bp+8, bp)
	switch opertok {
	case int32('+'):
		fallthrough
	case int32('-'):
		fallthrough
	case int32('*'):
		fallthrough
	case int32('/'):
		fallthrough
	case int32('%'):
		fallthrough
	case int32('>'):
		fallthrough
	case int32('<'):
		fallthrough
	case int32('!'):
		fallthrough
	case int32('~'):
		fallthrough
	case int32('='):
		*(*int8)(__ccgo_ptr(name)) = int8(opertok)
		*(*int8)(__ccgo_ptr(name + 1)) = int8('\000')
	case int32(tINC):
		libc.Xstrcpy(tls, name, __ccgo_ts+4362)
	case int32(tDEC):
		libc.Xstrcpy(tls, name, __ccgo_ts+4365)
	case int32(tlEQ):
		libc.Xstrcpy(tls, name, __ccgo_ts+4368)
	case int32(tlNE):
		libc.Xstrcpy(tls, name, __ccgo_ts+4371)
	case int32(tlLE):
		libc.Xstrcpy(tls, name, __ccgo_ts+4374)
	case int32(tlGE):
		libc.Xstrcpy(tls, name, __ccgo_ts+4377)
	default:
		*(*int8)(__ccgo_ptr(name)) = int8('\000')
		error1(tls, int32(7), 0) /* operator cannot be redefined (or bad operator name) */
		return 0
	} /* switch */
	return opertok
}

var __func__26 = [13]int8{'o', 'p', 'e', 'r', 'a', 't', 'o', 'r', 'n', 'a', 'm', 'e'}

func operatoradjust(tls *libc.TLS, opertok int32, sym uintptr, opername uintptr, resulttag int32) (r int32) {
	bp := tls.Alloc(224)
	defer tls.Free(224)
	var arg, oldsym, v3 uintptr
	var count, i int32
	var tags [2]int32
	var v1 bool
	var _ /* errname at bp+64 */ [142]int8
	var _ /* tmpname at bp+0 */ [64]int8
	_, _, _, _, _, _, _ = arg, count, i, oldsym, tags, v1, v3
	tags = [2]int32{}
	count = 0
	if opertok == 0 {
		return int32(TRUE)
	}
	if v1 = sym != libc.UintptrFromInt32(0) && int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN) && *(*uintptr)(unsafe.Pointer(sym + 120)) != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+4380, __ccgo_ts+104, int32(3035), uintptr(unsafe.Pointer(&__func__27)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	/* count arguments and save (first two) tags */
	for {
		arg = *(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(count)*160
		if !(int32((*arginfo)(unsafe.Pointer(arg)).Fident) != libc.Int32FromInt32(0)) {
			break
		}
		if count < int32(2) {
			if (*arginfo)(unsafe.Pointer(arg)).Fnumtags > int32(1) {
				error1(tls, int32(65), libc.VaList(bp+216, count+int32(1)))
			} else {
				if (*arginfo)(unsafe.Pointer(arg)).Fnumtags == int32(1) {
					tags[count] = *(*int32)(__ccgo_ptr((*arginfo)(unsafe.Pointer(arg)).Ftags))
				}
			}
		} /* if */
		if opertok == int32('~') && count == 0 {
			if int32((*arginfo)(unsafe.Pointer(arg)).Fident) != int32(iREFARRAY) {
				error1(tls, int32(73), libc.VaList(bp+216, arg))
			} /* must be an array argument */
		} else {
			if int32((*arginfo)(unsafe.Pointer(arg)).Fident) != int32(iVARIABLE) {
				error1(tls, int32(66), libc.VaList(bp+216, arg))
			} /* must be non-reference argument */
		} /* if */
		if (*arginfo)(unsafe.Pointer(arg)).Fhasdefault != 0 {
			error1(tls, int32(59), libc.VaList(bp+216, arg))
		} /* arguments of an operator may not have a default value */
		count = count + 1
	} /* while */
	/* for '!', '++' and '--', count must be 1
	 * for '-', count may be 1 or 2
	 * for '=', count must be 1, and the resulttag is also important
	 * for all other (binary) operators and the special '~' operator, count must be 2
	 */
	switch opertok {
	case int32('!'):
		fallthrough
	case int32('='):
		fallthrough
	case int32(tINC):
		fallthrough
	case int32(tDEC):
		if count != int32(1) {
			error1(tls, int32(62), 0)
		} /* number or placement of the operands does not fit the operator */
	case int32('-'):
		if count != int32(1) && count != int32(2) {
			error1(tls, int32(62), 0)
		} /* number or placement of the operands does not fit the operator */
	default:
		if count != int32(2) {
			error1(tls, int32(62), 0)
		} /* number or placement of the operands does not fit the operator */
	} /* switch */
	if tags[0] == 0 && (opertok != int32('=') && tags[int32(1)] == 0 || opertok == int32('=') && resulttag == 0) {
		error1(tls, int32(64), 0)
	} /* cannot change predefined operators */
	/* change the operator name */
	if v1 = libc.Xstrlen(tls, opername) > uint64(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+4439, __ccgo_ts+104, int32(3082), uintptr(unsafe.Pointer(&__func__27)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	operator_symname(tls, bp, opername, tags[0], tags[int32(1)], count, resulttag)
	v3 = findglb(tls, bp)
	oldsym = v3
	if v3 != libc.UintptrFromInt32(0) {
		if int32((*symbol)(unsafe.Pointer(oldsym)).Fusage)&int32(uDEFINE) != 0 {
			funcdisplayname(tls, bp+64, bp)
			error1(tls, int32(21), libc.VaList(bp+216, bp+64)) /* symbol already defined */
		} /* if */
		v3 = sym + 94
		*(*int16)(unsafe.Pointer(v3)) = int16(int32(*(*int16)(unsafe.Pointer(v3))) | int32((*symbol)(unsafe.Pointer(oldsym)).Fusage)) /* copy flags from the previous definition */
		i = 0
		for {
			if !(i < (*symbol)(unsafe.Pointer(oldsym)).Fnumrefers) {
				break
			}
			if *(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(oldsym)).Frefer + uintptr(i)*8)) != libc.UintptrFromInt32(0) {
				refer_symbol(tls, sym, *(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(oldsym)).Frefer + uintptr(i)*8)))
			}
			goto _5
		_5:
			;
			i = i + 1
		}
		delete_symbol(tls, uintptr(unsafe.Pointer(&glbtab)), oldsym)
	} /* if */
	RemoveFromHashTable(tls, sp_Globals, sym)
	libc.Xstrcpy(tls, sym+16, bp)
	(*symbol)(unsafe.Pointer(sym)).Fhash = NameHash(tls, sym+16) /* calculate new hash */
	AddToHashTable(tls, sp_Globals, sym)
	/* operators should return a value, except the '~' operator */
	if opertok != int32('~') {
		v3 = sym + 94
		*(*int16)(unsafe.Pointer(v3)) = int16(int32(*(*int16)(unsafe.Pointer(v3))) | libc.Int32FromInt32(uRETVALUE))
	}
	return int32(TRUE)
}

var __func__27 = [15]int8{'o', 'p', 'e', 'r', 'a', 't', 'o', 'r', 'a', 'd', 'j', 'u', 's', 't'}

func check_operatortag(tls *libc.TLS, opertok int32, resulttag int32, opername uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var v1 bool
	_ = v1
	if v1 = opername != libc.UintptrFromInt32(0) && libc.Xstrlen(tls, opername) > uint64(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+4458, __ccgo_ts+104, int32(3111), uintptr(unsafe.Pointer(&__func__28)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	switch opertok {
	case int32('!'):
		fallthrough
	case int32('<'):
		fallthrough
	case int32('>'):
		fallthrough
	case int32(tlEQ):
		fallthrough
	case int32(tlNE):
		fallthrough
	case int32(tlLE):
		fallthrough
	case int32(tlGE):
		if resulttag != pc_addtag(tls, __ccgo_ts+2894) {
			error1(tls, int32(63), libc.VaList(bp+8, opername, __ccgo_ts+4495)) /* operator X requires a "bool:" result tag */
			return FALSE
		} /* if */
	case int32('~'):
		if resulttag != 0 {
			error1(tls, int32(63), libc.VaList(bp+8, opername, __ccgo_ts+4501)) /* operator "~" requires a "_:" result tag */
			return FALSE
		} /* if */
		break
	} /* switch */
	return int32(TRUE)
}

var __func__28 = [18]int8{'c', 'h', 'e', 'c', 'k', '_', 'o', 'p', 'e', 'r', 'a', 't', 'o', 'r', 't', 'a', 'g'}

func tag2str(tls *libc.TLS, dest uintptr, tag int32) (r uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var v1 bool
	var v2 uintptr
	_, _ = v1, v2
	tag = libc.Int32FromUint64(uint64(tag) & ^libc.Uint64FromUint64(0x80000000))
	if v1 = tag >= 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+4504, __ccgo_ts+104, int32(3138), uintptr(unsafe.Pointer(&__func__29)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	libc.Xsprintf(tls, dest, __ccgo_ts+4511, libc.VaList(bp+8, tag))
	if libc.BoolInt32(libc.Uint32FromInt8(*(*int8)(__ccgo_ptr(dest + 1)))-uint32('0') < uint32(10)) != 0 {
		v2 = dest + 1
	} else {
		v2 = dest
	}
	return v2
}

var __func__29 = [8]int8{'t', 'a', 'g', '2', 's', 't', 'r'}

func operator_symname(tls *libc.TLS, symname uintptr, opername uintptr, tag1 int32, tag2 int32, numtags int32, resulttag int32) (r uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var opertok, v2 int32
	var v1 bool
	var _ /* tagstr1 at bp+0 */ [10]int8
	var _ /* tagstr2 at bp+10 */ [10]int8
	_, _, _ = opertok, v1, v2
	if v1 = numtags >= int32(1) && numtags <= int32(2); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+4515, __ccgo_ts+104, int32(3148), uintptr(unsafe.Pointer(&__func__30)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if int32(*(*int8)(__ccgo_ptr(opername + 1))) == int32('\000') {
		v2 = int32(*(*int8)(__ccgo_ptr(opername)))
	} else {
		v2 = 0
	}
	opertok = v2
	if opertok == int32('=') {
		libc.Xsprintf(tls, symname, __ccgo_ts+4540, libc.VaList(bp+32, tag2str(tls, bp, resulttag), opername, tag2str(tls, bp+10, tag1)))
	} else {
		if numtags == int32(1) || opertok == int32('~') {
			libc.Xsprintf(tls, symname, __ccgo_ts+4547, libc.VaList(bp+32, opername, tag2str(tls, bp, tag1)))
		} else {
			libc.Xsprintf(tls, symname, __ccgo_ts+4540, libc.VaList(bp+32, tag2str(tls, bp, tag1), opername, tag2str(tls, bp+10, tag2)))
		}
	}
	return symname
}

var __func__30 = [17]int8{'o', 'p', 'e', 'r', 'a', 't', 'o', 'r', '_', 's', 'y', 'm', 'n', 'a', 'm', 'e'}

func parse_funcname(tls *libc.TLS, fname uintptr, tag1 unsafe.Pointer, tag2 unsafe.Pointer, opname uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var name, v4, v5 uintptr
	var unary int32
	var v1 bool
	var _ /* ptr at bp+0 */ uintptr
	_, _, _, _, _ = name, unary, v1, v4, v5
	/* tags are only positive, so if the function name starts with a '-',
	 * the operator is an unary '-' or '--' operator.
	 */
	if int32(*(*int8)(__ccgo_ptr(fname))) == int32('-') {
		*(*int32)(tag1) = 0
		unary = int32(TRUE)
		*(*uintptr)(__ccgo_ptr(bp)) = fname
	} else {
		*(*int32)(tag1) = int32(libc.Xstrtol(tls, fname, bp, int32(16)))
		unary = libc.BoolInt32(*(*uintptr)(__ccgo_ptr(bp)) == fname) /* unary operator if it doesn't start with a tag name */
	} /* if */
	if v1 = !(unary != 0) || *(*int32)(tag1) == 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+4552, __ccgo_ts+104, int32(3175), uintptr(unsafe.Pointer(&__func__31)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = int32(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp))))) != int32('\000'); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+4571, __ccgo_ts+104, int32(3176), uintptr(unsafe.Pointer(&__func__31)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	name = opname
	for {
		if !!(libc.BoolInt32(libc.Uint32FromInt8(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp)))))-libc.Uint32FromUint8('0') < libc.Uint32FromInt32(10)) != 0) {
			break
		}
		v4 = name
		name = name + 1
		v5 = *(*uintptr)(__ccgo_ptr(bp))
		*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(__ccgo_ptr(bp)) + 1
		*(*int8)(__ccgo_ptr(v4)) = *(*int8)(__ccgo_ptr(v5))
		goto _3
	_3:
	}
	*(*int8)(__ccgo_ptr(name)) = int8('\000')
	*(*int32)(tag2) = int32(libc.Xstrtol(tls, *(*uintptr)(__ccgo_ptr(bp)), libc.UintptrFromInt32(0), int32(16)))
	return unary
}

var __func__31 = [15]int8{'p', 'a', 'r', 's', 'e', '_', 'f', 'u', 'n', 'c', 'n', 'a', 'm', 'e'}

func find_tag_byval(tls *libc.TLS, tag int32) (r uintptr) {
	var tagsym uintptr
	_ = tagsym
	tagsym = find_constval_byval(tls, uintptr(unsafe.Pointer(&tagname_tab)), libc.Int32FromUint64(libc.Uint64FromInt32(tag) & ^libc.Uint64FromUint64(0x80000000)))
	if tagsym == libc.UintptrFromInt32(0) {
		tagsym = find_constval_byval(tls, uintptr(unsafe.Pointer(&tagname_tab)), libc.Int32FromUint64(libc.Uint64FromInt32(tag)|uint64(0x80000000)))
	}
	return tagsym
}

func funcdisplayname(tls *libc.TLS, dest uintptr, funcname uintptr) (r uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var tags [2]int32
	var tagsym [2]uintptr
	var unary int32
	var v1 bool
	var _ /* opname at bp+0 */ [10]int8
	_, _, _, _ = tags, tagsym, unary, v1
	if libc.BoolInt32(libc.Uint32FromInt8(*(*int8)(__ccgo_ptr(funcname)))|uint32(32)-uint32('a') < uint32(26)) != 0 || int32(*(*int8)(__ccgo_ptr(funcname))) == int32('_') || int32(*(*int8)(__ccgo_ptr(funcname))) == int32('@') || int32(*(*int8)(__ccgo_ptr(funcname))) == int32('\000') {
		if dest != funcname {
			libc.Xstrcpy(tls, dest, funcname)
		}
		return dest
	} /* if */
	unary = parse_funcname(tls, funcname, unsafe.Pointer(&tags), unsafe.Add(unsafe.Pointer(&tags), 4), bp)
	tagsym[int32(1)] = find_tag_byval(tls, tags[int32(1)])
	if v1 = tagsym[int32(1)] != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+4582, __ccgo_ts+104, int32(3208), uintptr(unsafe.Pointer(&__func__32)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if unary != 0 {
		libc.Xsprintf(tls, dest, __ccgo_ts+4598, libc.VaList(bp+24, bp, tagsym[int32(1)]+8))
	} else {
		tagsym[0] = find_tag_byval(tls, tags[0])
		if v1 = tagsym[0] != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+4614, __ccgo_ts+104, int32(3213), uintptr(unsafe.Pointer(&__func__32)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		/* special case: the assignment operator has the return value as the 2nd tag */
		if int32((*(*[10]int8)(__ccgo_ptr(bp)))[0]) == int32('=') && int32((*(*[10]int8)(__ccgo_ptr(bp)))[int32(1)]) == int32('\000') {
			libc.Xsprintf(tls, dest, __ccgo_ts+4630, libc.VaList(bp+24, tagsym[0]+8, bp, tagsym[int32(1)]+8))
		} else {
			libc.Xsprintf(tls, dest, __ccgo_ts+4649, libc.VaList(bp+24, bp, tagsym[0]+8, tagsym[int32(1)]+8))
		}
	} /* if */
	return dest
}

var __func__32 = [16]int8{'f', 'u', 'n', 'c', 'd', 'i', 's', 'p', 'l', 'a', 'y', 'n', 'a', 'm', 'e'}

func funcstub(tls *libc.TLS, native int32) {
	bp := tls.Alloc(112)
	defer tls.Free(112)
	var numdim, opertok, tag, tok, v2 int32
	var size cell
	var sub, sym, v3 uintptr
	var v1 bool
	var _ /* dim at bp+92 */ [4]int32
	var _ /* idxtag at bp+76 */ [4]int32
	var _ /* str at bp+0 */ uintptr
	var _ /* symbolname at bp+12 */ [64]int8
	var _ /* val at bp+8 */ cell
	_, _, _, _, _, _, _, _, _, _ = numdim, opertok, size, sub, sym, tag, tok, v1, v2, v3
	opertok = 0
	lastst = 0
	litidx = 0 /* clear the literal pool */
	if v1 = loctab.Fnext == libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+4669, __ccgo_ts+104, int32(3238), uintptr(unsafe.Pointer(&__func__33)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* local symbol table should be empty */
	tag = pc_addtag(tls, libc.UintptrFromInt32(0))   /* get the tag of the return value */
	numdim = 0
	for matchtoken(tls, int32('[')) != 0 {
		/* the function returns an array, get this tag for the index and the array
		 * dimensions
		 */
		if numdim == int32(sDIMEN_MAX) {
			error1(tls, int32(53), 0) /* exceeding maximum number of dimensions */
			return
		} /* if */
		size = needsub(tls, bp+76+uintptr(numdim)*4, nil) /* get size; size==0 for "var[]" */
		if size == 0 {
			error1(tls, int32(9), 0)
		} /* invalid array size */
		if size > int32(INT_MAX) {
			error1(tls, int32(105), 0)
		} /* overflow, exceeding capacity */
		v2 = numdim
		numdim = numdim + 1
		(*(*[4]int32)(__ccgo_ptr(bp + 92)))[v2] = size
	} /* while */
	tok = lex(tls, bp+8, bp)
	if native != 0 {
		if tok == int32(tPUBLIC) || tok == int32(tSTOCK) || tok == int32(tSTATIC) || tok == int32(tSYMBOL) && int32(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp))))) == int32('@') {
			error1(tls, int32(42), 0)
		} /* invalid combination of class specifiers */
	} else {
		if tok == int32(tPUBLIC) || tok == int32(tSTOCK) || tok == int32(tSTATIC) {
			tok = lex(tls, bp+8, bp)
		}
	} /* if */
	if tok == int32(tOPERATOR) {
		opertok = operatorname(tls, bp+12)
		if opertok == 0 {
			return
		} /* error message already given */
		check_operatortag(tls, opertok, tag, bp+12)
	} else {
		if tok != int32(tSYMBOL) && freading != 0 {
			error1(tls, int32(10), 0) /* illegal function or declaration */
			return
		} /* if */
		libc.Xstrcpy(tls, bp+12, *(*uintptr)(__ccgo_ptr(bp)))
	} /* if */
	needtoken(tls, int32('('))       /* only functions may be native/forward */
	sym = fetchfunc(tls, bp+12, tag) /* get a pointer to the function entry */
	if sym == libc.UintptrFromInt32(0) {
		return
	}
	if native != 0 {
		(*symbol)(unsafe.Pointer(sym)).Fusage = int16(int8(libc.Int32FromInt32(uNATIVE) | libc.Int32FromInt32(uRETVALUE) | libc.Int32FromInt32(uDEFINE) | int32((*symbol)(unsafe.Pointer(sym)).Fusage)&libc.Int32FromInt32(uPROTOTYPED)))
		*(*uintptr)(unsafe.Pointer(sym + 112)) = curlibrary
	} /* if */
	declargs(tls, sym)
	/* "declargs()" found the ")" */
	sc_attachdocumentation(tls, sym) /* attach any documenation to the function */
	if !(operatoradjust(tls, opertok, sym, bp+12, tag) != 0) {
		v3 = sym + 94
		*(*int16)(unsafe.Pointer(v3)) = int16(int32(*(*int16)(unsafe.Pointer(v3))) & ^libc.Int32FromInt32(uDEFINE))
	}
	if getstates(tls, bp+12) != 0 {
		if native != 0 || opertok != 0 {
			error1(tls, int32(82), 0)
		} else {
			error1(tls, int32(231), 0)
		} /* ignoring state specifications on forward declarations */
	} /* if */
	/* for a native operator, also need to specify an "exported" function name;
	 * for a native function, this is optional
	 */
	if native != 0 {
		if opertok != 0 {
			needtoken(tls, int32('='))
			lexpush(tls) /* push back, for matchtoken() to retrieve again */
		} /* if */
		if matchtoken(tls, int32('=')) != 0 {
			/* allow number or symbol */
			if matchtoken(tls, int32(tSYMBOL)) != 0 {
				tokeninfo(tls, bp+8, bp)
				insert_alias(tls, sym+16, *(*uintptr)(__ccgo_ptr(bp)))
			} else {
				constexpr(tls, bp+8, libc.UintptrFromInt32(0), libc.UintptrFromInt32(0))
				(*symbol)(unsafe.Pointer(sym)).Faddr = *(*cell)(__ccgo_ptr(bp + 8))
				/* At the moment, I have assumed that this syntax is only valid if
				 * val < 0. To properly mix "normal" native functions and indexed
				 * native functions, one should use negative indices anyway.
				 * Special code for a negative index in sym->addr exists in SC4.C
				 * (ffcall()) and in SC6.C (the loops for counting the number of native
				 * variables and for writing them).
				 */
			} /* if */
		} /* if */
	} /* if */
	needtoken(tls, int32(tTERM))
	/* attach the array to the function symbol */
	if numdim > 0 {
		if v1 = sym != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+104, int32(3334), uintptr(unsafe.Pointer(&__func__33)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		sub = addvariable(tls, bp+12, 0, int32(iREFARRAY), sGLOBAL, tag, bp+92, numdim, bp+76)
		(*symbol)(unsafe.Pointer(sub)).Fparent = sym
	} /* if */
	litidx = 0                                                                         /* clear the literal pool */
	delete_symbols(tls, uintptr(unsafe.Pointer(&loctab)), 0, int32(TRUE), int32(TRUE)) /* clear local variables queue */
}

var __func__33 = [9]int8{'f', 'u', 'n', 'c', 's', 't', 'u', 'b'}

// C documentation
//
//	/*  newfunc    - begin a function
//	 *
//	 *  This routine is called from "parse" and tries to make a function
//	 *  out of the following text
//	 *
//	 *  Global references: funcstatus,lastst,litidx
//	 *                     rettype  (altered)
//	 *                     curfunc  (altered)
//	 *                     declared (altered)
//	 *                     glb_declared (altered)
//	 *                     sc_alignnext (altered)
//	 */
func newfunc(tls *libc.TLS, firstname uintptr, firsttag int32, fpublic int32, fstatic int32, stock int32) (r int32) {
	bp := tls.Alloc(256)
	defer tls.Free(256)
	var argcnt, curstatus, funcline, opererror, opertok, state_id, tag, tok, v4 int32
	var cidx, glbdecl cell
	var filenum int16
	var ptr, ptr1, sym, v7 uintptr
	var v1 bool
	var _ /* str at bp+64 */ uintptr
	var _ /* symbolname at bp+0 */ [64]int8
	var _ /* symname at bp+76 */ [142]int8
	var _ /* val at bp+72 */ cell
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = argcnt, cidx, curstatus, filenum, funcline, glbdecl, opererror, opertok, ptr, ptr1, state_id, sym, tag, tok, v1, v4, v7
	if v1 = litidx == 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3326, __ccgo_ts+104, int32(3366), uintptr(unsafe.Pointer(&__func__34)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* literal queue should be empty */
	litidx = 0                                       /* clear the literal pool (should already be empty) */
	opertok = 0
	lastst = 0 /* no statement yet */
	cidx = 0   /* just to avoid compiler warnings */
	glbdecl = 0
	if v1 = loctab.Fnext == libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+4669, __ccgo_ts+104, int32(3372), uintptr(unsafe.Pointer(&__func__34)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* local symbol table should be empty */
	filenum = fcurrent                               /* save file number at the start of the declaration */
	if firstname != libc.UintptrFromInt32(0) {
		if v1 = libc.Xstrlen(tls, firstname) <= uint64(sNAMEMAX); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+3298, __ccgo_ts+104, int32(3376), uintptr(unsafe.Pointer(&__func__34)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		libc.Xstrcpy(tls, bp, firstname) /* save symbol name */
		tag = firsttag
	} else {
		if firsttag >= 0 {
			v4 = firsttag
		} else {
			v4 = pc_addtag(tls, libc.UintptrFromInt32(0))
		}
		tag = v4
		tok = lex(tls, bp+72, bp+64)
		if v1 = !(fpublic != 0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+3042, __ccgo_ts+104, int32(3382), uintptr(unsafe.Pointer(&__func__34)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if tok == int32(tNATIVE) || tok == int32(tPUBLIC) && stock != 0 {
			error1(tls, int32(42), 0)
		} /* invalid combination of class specifiers */
		if tok == int32(tOPERATOR) {
			opertok = operatorname(tls, bp)
			if opertok == 0 {
				return int32(TRUE)
			} /* error message already given */
			check_operatortag(tls, opertok, tag, bp)
		} else {
			if tok != int32(tSYMBOL) && freading != 0 {
				error1(tls, int32(20), libc.VaList(bp+232, *(*uintptr)(__ccgo_ptr(bp + 64)))) /* invalid symbol name */
				return FALSE
			} /* if */
			if v1 = libc.Xstrlen(tls, *(*uintptr)(__ccgo_ptr(bp + 64))) <= uint64(sNAMEMAX); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+3255, __ccgo_ts+104, int32(3395), uintptr(unsafe.Pointer(&__func__34)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			libc.Xstrcpy(tls, bp, *(*uintptr)(__ccgo_ptr(bp + 64)))
		} /* if */
	} /* if */
	/* check whether this is a function or a variable declaration */
	if !(matchtoken(tls, int32('(')) != 0) {
		return FALSE
	}
	/* so it is a function, proceed */
	funcline = fline /* save line at which the function is defined */
	if int32((*(*[64]int8)(__ccgo_ptr(bp)))[0]) == int32('@') {
		fpublic = int32(TRUE) /* implicitly public function */
		if stock != 0 {
			error1(tls, int32(42), 0)
		} /* invalid combination of class specifiers */
	} /* if */
	sym = fetchfunc(tls, bp, tag) /* get a pointer to the function entry */
	if sym == libc.UintptrFromInt32(0) || int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uNATIVE) != 0 {
		return int32(TRUE)
	} /* it was recognized as a function declaration, but not as a valid one */
	if fpublic != 0 {
		v7 = sym + 94
		*(*int16)(unsafe.Pointer(v7)) = int16(int32(*(*int16)(unsafe.Pointer(v7))) | libc.Int32FromInt32(uPUBLIC))
	}
	if fstatic != 0 {
		(*symbol)(unsafe.Pointer(sym)).Ffnumber = int32(filenum)
	}
	/* if the function was used before being declared, and it has a tag for the
	 * result, add a third pass (as second "skimming" parse) because the function
	 * result may have been used with user-defined operators, which have now
	 * been incorrectly flagged (as the return tag was unknown at the time of
	 * the call)
	 */
	if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&(libc.Int32FromInt32(uPROTOTYPED)|libc.Int32FromInt32(uREAD)) == int32(uREAD) && (*symbol)(unsafe.Pointer(sym)).Ftag != 0 {
		curstatus = sc_status
		sc_status = int32(statWRITE) /* temporarily set status to WRITE, so the warning isn't blocked */
		//error(208);         //this is silly, it should be caught the first pass
		sc_status = curstatus
		sc_reparse = int32(TRUE) /* must add another pass to "initial scan" phase */
	} /* if */
	/* declare all arguments */
	argcnt = declargs(tls, sym)
	opererror = libc.BoolInt32(!(operatoradjust(tls, opertok, sym, bp, tag) != 0))
	if libc.Xstrcmp(tls, bp, __ccgo_ts+4687) == 0 || libc.Xstrcmp(tls, bp, __ccgo_ts+4692) == 0 {
		if argcnt > 0 {
			error1(tls, int32(5), 0)
		} /* "main()" and "entry()" functions may not have any arguments */
		v7 = sym + 94
		*(*int16)(unsafe.Pointer(v7)) = int16(int32(*(*int16)(unsafe.Pointer(v7))) | libc.Int32FromInt32(uREAD)) /* "main()" is the program's entry point: always used */
	} /* if */
	state_id = getstates(tls, bp)
	if opertok != 0 && state_id > 0 {
		error1(tls, int32(82), 0)
	} /* operators may not have states */
	attachstatelist(tls, sym, state_id)
	/* "declargs()" found the ")"; if a ";" appears after this, it was a
	 * prototype */
	if matchtoken(tls, int32(';')) != 0 {
		if !(sc_needsemicolon != 0) {
			error1(tls, int32(218), 0)
		} /* old style prototypes used with optional semicolumns */
		delete_symbols(tls, uintptr(unsafe.Pointer(&loctab)), 0, int32(TRUE), int32(TRUE)) /* prototype is done; forget everything */
		return int32(TRUE)
	} /* if */
	/* so it is not a prototype, proceed */
	/* if this is a function that is not referred to (this can only be detected
	 * in the second stage), shut code generation off */
	if sc_status == int32(statWRITE) && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uREAD) == 0 {
		sc_status = int32(statSKIP)
		cidx = code_idx
		glbdecl = glb_declared
	} /* if */
	if int32((*symbol)(unsafe.Pointer(sym)).Fflags)&int32(flgDEPRECATED) != 0 && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uSTOCK) == 0 {
		if (*symbol)(unsafe.Pointer(sym)).Fdocumentation != libc.UintptrFromInt32(0) {
			v7 = (*symbol)(unsafe.Pointer(sym)).Fdocumentation
		} else {
			v7 = __ccgo_ts + 648
		}
		ptr = v7
		error1(tls, int32(233), libc.VaList(bp+232, bp, ptr)) /* deprecated (probably a public function) */
	} /* if */
	begcseg(tls)
	v7 = sym + 94
	*(*int16)(unsafe.Pointer(v7)) = int16(int32(*(*int16)(unsafe.Pointer(v7))) | libc.Int32FromInt32(uDEFINE)) /* set the definition flag */
	if fpublic != 0 {
		v7 = sym + 94
		*(*int16)(unsafe.Pointer(v7)) = int16(int32(*(*int16)(unsafe.Pointer(v7))) | libc.Int32FromInt32(uREAD))
	} /* public functions are always "used" */
	if stock != 0 {
		v7 = sym + 94
		*(*int16)(unsafe.Pointer(v7)) = int16(int32(*(*int16)(unsafe.Pointer(v7))) | libc.Int32FromInt32(uSTOCK))
	}
	if opertok != 0 && opererror != 0 {
		v7 = sym + 94
		*(*int16)(unsafe.Pointer(v7)) = int16(int32(*(*int16)(unsafe.Pointer(v7))) & ^libc.Int32FromInt32(uDEFINE))
	}
	/* if the function has states, dump the label to the start of the function */
	if state_id != 0 {
		ptr1 = (*constvalue)(unsafe.Pointer((*symbol)(unsafe.Pointer(sym)).Fstates)).Fnext
		for ptr1 != libc.UintptrFromInt32(0) {
			if v1 = sc_status != int32(statWRITE) || libc.Xstrlen(tls, ptr1+8) > uint64(0); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+4698, __ccgo_ts+104, int32(3473), uintptr(unsafe.Pointer(&__func__34)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if int32((*constvalue)(unsafe.Pointer(ptr1)).Findex) == state_id {
				setlabel(tls, int32(libc.Xstrtol(tls, ptr1+8, libc.UintptrFromInt32(0), int32(16))))
				break
			} /* if */
			ptr1 = (*constvalue)(unsafe.Pointer(ptr1)).Fnext
		} /* while */
	} /* if */
	startfunc(tls, sym+16) /* creates stack frame */
	insert_dbgline(tls, funcline)
	setline(tls, FALSE)
	if sc_alignnext != 0 {
		alignframe(tls, sc_dataalign)
		sc_alignnext = FALSE
	} /* if */
	declared = 0                                                              /* number of local cells */
	rettype = int32((*symbol)(unsafe.Pointer(sym)).Fusage) & int32(uRETVALUE) /* set "return type" variable */
	curfunc = sym
	define_args(tls) /* add the symbolic info for the function arguments */
	if matchtoken(tls, int32('{')) != 0 {
		lexpush(tls)
	} else {
		/* Insert a separator so that comments following the statement will not
		 * be attached to this function; they should be attached to the next
		 * function. This is not a problem for functions having a compound block,
		 * because the closing brace is an explicit "end token" for the function.
		 * With single statement functions, the preprocessor may overread the
		 * source code before the parser determines an "end of statement".
		 */
		insert_docstring_separator(tls)
	} /* if */
	statement(tls, nil, FALSE)
	if rettype&int32(uRETVALUE) != 0 {
		v7 = sym + 94
		*(*int16)(unsafe.Pointer(v7)) = int16(int32(*(*int16)(unsafe.Pointer(v7))) | libc.Int32FromInt32(uRETVALUE))
	}
	if declared != 0 {
		/* This happens only in a very special (and useless) case, where a function
		 * has only a single statement in its body (no compound block) and that
		 * statement declares a new variable
		 */
		modstk(tls, libc.Int32FromUint64(libc.Uint64FromInt32(declared)*uint64(4))) /* remove all local variables */
		declared = 0
	} /* if */
	if lastst != int32(tRETURN) && lastst != int32(tGOTO) {
		ldconst(tls, 0, int32(sPRI))
		ffret(tls)
		if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uRETVALUE) != 0 { /* allow space for user defined operators */
			funcdisplayname(tls, bp+76, sym+16)
			error1(tls, int32(209), libc.VaList(bp+232, bp+76)) /* function should return a value */
		} /* if */
	} /* if */
	endfunc(tls)
	(*symbol)(unsafe.Pointer(sym)).Fcodeaddr = code_idx
	sc_attachdocumentation(tls, sym) /* attach collected documenation to the function */
	if litidx != 0 {                 /* if there are literals defined */
		glb_declared = glb_declared + litidx
		begdseg(tls)  /* flip to DATA segment */
		dumplits(tls) /* dump literal strings */
		litidx = 0
	} /* if */
	testsymbols(tls, uintptr(unsafe.Pointer(&loctab)), 0, int32(TRUE), int32(TRUE))    /* test for unused arguments and labels */
	delete_symbols(tls, uintptr(unsafe.Pointer(&loctab)), 0, int32(TRUE), int32(TRUE)) /* clear local variables queue */
	if v1 = loctab.Fnext == libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+4669, __ccgo_ts+104, int32(3537), uintptr(unsafe.Pointer(&__func__34)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	curfunc = libc.UintptrFromInt32(0)
	if sc_status == int32(statSKIP) {
		sc_status = int32(statWRITE)
		code_idx = cidx
		glb_declared = glbdecl
	} /* if */
	return int32(TRUE)
}

var __func__34 = [8]int8{'n', 'e', 'w', 'f', 'u', 'n', 'c'}

func argcompare(tls *libc.TLS, a1 uintptr, a2 unsafe.Pointer) (r int32) {
	var i, level, result int32
	_, _, _ = i, level, result
	result = int32(1)
	if result != 0 {
		result = libc.BoolInt32(int32((*arginfo)(unsafe.Pointer(a1)).Fident) == int32(*(*int8)(unsafe.Add(a2, 64))))
	} /* type/class */
	if result != 0 {
		result = libc.BoolInt32(int32((*arginfo)(unsafe.Pointer(a1)).Fusage) == int32(*(*int8)(unsafe.Add(a2, 65))))
	} /* "const" flag */
	if result != 0 {
		result = libc.BoolInt32((*arginfo)(unsafe.Pointer(a1)).Fnumtags == *(*int32)(unsafe.Add(a2, 80)))
	} /* tags (number and names) */
	i = 0
	for {
		if !(result != 0 && i < (*arginfo)(unsafe.Pointer(a1)).Fnumtags) {
			break
		}
		result = libc.BoolInt32(*(*int32)(__ccgo_ptr((*arginfo)(unsafe.Pointer(a1)).Ftags + uintptr(i)*4)) == *(*int32)(__ccgo_ptr(*(*uintptr)(unsafe.Add(a2, 72)) + uintptr(i)*4)))
		goto _1
	_1:
		;
		i = i + 1
	}
	if result != 0 {
		result = libc.BoolInt32((*arginfo)(unsafe.Pointer(a1)).Fnumdim == *(*int32)(unsafe.Add(a2, 116)))
	} /* array dimensions & index tags */
	level = 0
	for {
		if !(result != 0 && level < (*arginfo)(unsafe.Pointer(a1)).Fnumdim) {
			break
		}
		result = libc.BoolInt32(*(*int32)(__ccgo_ptr(a1 + 84 + uintptr(level)*4)) == *(*int32)(unsafe.Add(unsafe.Add(a2, 84), uintptr(level)*4)))
		goto _2
	_2:
		;
		level = level + 1
	}
	level = 0
	for {
		if !(result != 0 && level < (*arginfo)(unsafe.Pointer(a1)).Fnumdim) {
			break
		}
		result = libc.BoolInt32(*(*int32)(__ccgo_ptr(a1 + 100 + uintptr(level)*4)) == *(*int32)(unsafe.Add(unsafe.Add(a2, 100), uintptr(level)*4)))
		goto _3
	_3:
		;
		level = level + 1
	}
	if result != 0 {
		result = libc.BoolInt32(libc.Int32FromUint8((*arginfo)(unsafe.Pointer(a1)).Fhasdefault) == libc.Int32FromUint8(*(*uint8)(unsafe.Add(a2, 120))))
	} /* availability of default value */
	if (*arginfo)(unsafe.Pointer(a1)).Fhasdefault != 0 {
		if int32((*arginfo)(unsafe.Pointer(a1)).Fident) == int32(iREFARRAY) {
			if result != 0 {
				result = libc.BoolInt32((*(*struct {
					Fdata      uintptr
					Fsize      int32
					Farraysize int32
					Faddr      cell
				})(unsafe.Pointer(a1 + 128))).Fsize == *(*int32)(unsafe.Add(a2, 136)))
			}
			if result != 0 {
				result = libc.BoolInt32((*(*struct {
					Fdata      uintptr
					Fsize      int32
					Farraysize int32
					Faddr      cell
				})(unsafe.Pointer(a1 + 128))).Farraysize == *(*int32)(unsafe.Add(a2, 140)))
			}
			/* ??? should also check contents of the default array (these troubles
			 * go away in a 2-pass compiler that forbids double declarations, but
			 * Pawn currently does not forbid them) */
		} else {
			if result != 0 {
				if libc.Int32FromUint8((*arginfo)(unsafe.Pointer(a1)).Fhasdefault)&int32(uSIZEOF) != 0 || libc.Int32FromUint8((*arginfo)(unsafe.Pointer(a1)).Fhasdefault)&int32(uTAGOF) != 0 {
					result = libc.BoolInt32(libc.Int32FromUint8((*arginfo)(unsafe.Pointer(a1)).Fhasdefault) == libc.Int32FromUint8(*(*uint8)(unsafe.Add(a2, 120))) && libc.Xstrcmp(tls, (*(*struct {
						Fsymname uintptr
						Flevel   int16
					})(unsafe.Pointer(&(*arginfo)(unsafe.Pointer(a1)).Fdefvalue))).Fsymname, *(*uintptr)(unsafe.Add(a2, 128))) == 0 && int32((*(*struct {
						Fsymname uintptr
						Flevel   int16
					})(unsafe.Pointer(&(*arginfo)(unsafe.Pointer(a1)).Fdefvalue))).Flevel) == int32(*(*int16)(unsafe.Add(a2, 136))))
				} else {
					result = libc.BoolInt32((*arginfo)(unsafe.Pointer(a1)).Fdefvalue.Fval == *(*cell)(unsafe.Add(a2, 128)))
				}
			} /* if */
		} /* if */
		if result != 0 {
			result = libc.BoolInt32((*arginfo)(unsafe.Pointer(a1)).Fdefvalue_tag == *(*int32)(unsafe.Add(a2, 152)))
		}
	} /* if */
	return result
}

// C documentation
//
//	/*  declargs()
//	 *
//	 *  This routine adds an entry in the local symbol table for each argument
//	 *  found in the argument list. It returns the number of arguments.
//	 */
func declargs(tls *libc.TLS, sym uintptr) (r int32) {
	bp := tls.Alloc(336)
	defer tls.Free(336)
	var altidx, argcnt, fconst, fpublic, ident, idx, numtags, oldargcnt, tok, v1 int32
	var arglist, v11 uintptr
	var v4 bool
	var _ /* arg at bp+80 */ arginfo
	var _ /* name at bp+240 */ [64]int8
	var _ /* ptr at bp+0 */ uintptr
	var _ /* tags at bp+8 */ [16]int32
	var _ /* val at bp+72 */ cell
	_, _, _, _, _, _, _, _, _, _, _, _, _ = altidx, argcnt, arglist, fconst, fpublic, ident, idx, numtags, oldargcnt, tok, v1, v11, v4
	/* if the function is already defined earlier, get the number of arguments
	 * of the existing definition
	 */
	oldargcnt = 0
	if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uPROTOTYPED) != 0 {
		for int32((*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(oldargcnt)*160))).Fident) != 0 {
			oldargcnt = oldargcnt + 1
		}
	}
	argcnt = 0 /* zero aruments up to now */
	ident = int32(iVARIABLE)
	numtags = 0
	fconst = FALSE
	fpublic = libc.BoolInt32(int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uPUBLIC) != 0)
	/* the '(' parantheses has already been parsed */
	if !(matchtoken(tls, int32(')')) != 0) {
		for cond := true; cond; cond = tok == int32('&') || tok == int32(tLABEL) || tok == int32(tCONST) || tok != int32(tELLIPS) && matchtoken(tls, int32(',')) != 0 { /* there are arguments; process them */
			/* any legal name increases argument count (and stack offset) */
			tok = lex(tls, bp+72, bp)
			switch tok {
			case 0:
				/* nothing */
			case int32('&'):
				if ident != int32(iVARIABLE) || numtags > 0 {
					error1(tls, int32(1), libc.VaList(bp+312, __ccgo_ts+4742, __ccgo_ts+4755))
				}
				ident = int32(iREFERENCE)
			case int32(tCONST):
				if ident != int32(iVARIABLE) || numtags > 0 {
					error1(tls, int32(1), libc.VaList(bp+312, __ccgo_ts+4742, __ccgo_ts+4757))
				}
				fconst = int32(TRUE)
			case int32(tLABEL):
				if numtags > 0 {
					error1(tls, int32(1), libc.VaList(bp+312, __ccgo_ts+4742, __ccgo_ts+4763))
				}
				(*(*[16]int32)(__ccgo_ptr(bp + 8)))[0] = pc_addtag(tls, *(*uintptr)(__ccgo_ptr(bp)))
				numtags = int32(1)
			case int32('{'):
				if numtags > 0 {
					error1(tls, int32(1), libc.VaList(bp+312, __ccgo_ts+4742, __ccgo_ts+4763))
				}
				numtags = 0
				for numtags < int32(MAXTAGS) {
					if !(matchtoken(tls, int32('_')) != 0) && !(needtoken(tls, int32(tSYMBOL)) != 0) {
						break
					}
					tokeninfo(tls, bp+72, bp)
					v1 = numtags
					numtags = numtags + 1
					(*(*[16]int32)(__ccgo_ptr(bp + 8)))[v1] = pc_addtag(tls, *(*uintptr)(__ccgo_ptr(bp)))
					if matchtoken(tls, int32('}')) != 0 {
						break
					}
					needtoken(tls, int32(','))
				} /* for */
				needtoken(tls, int32(':'))
				tok = int32(tLABEL) /* for outer loop: flag that we have seen a tagname */
			case int32(tSYMBOL):
				if argcnt >= int32(sMAXARGS) {
					error1(tls, int32(45), 0)
				} /* too many function arguments */
				libc.Xstrcpy(tls, bp+240, *(*uintptr)(__ccgo_ptr(bp))) /* save symbol name */
				if int32((*(*[64]int8)(__ccgo_ptr(bp + 240)))[0]) == int32('@') {
					error1(tls, int32(56), libc.VaList(bp+312, bp+240))
				} /* function arguments cannot be public */
				if numtags == 0 {
					v1 = numtags
					numtags = numtags + 1
					(*(*[16]int32)(__ccgo_ptr(bp + 8)))[v1] = 0
				} /* default tag */
				/* Stack layout:
				 *   base + 0*sizeof(cell)  == previous "base"
				 *   base + 1*sizeof(cell)  == function return address
				 *   base + 2*sizeof(cell)  == number of arguments
				 *   base + 3*sizeof(cell)  == first argument of the function
				 * So the offset of each argument is "(argcnt+3) * sizeof(cell)".
				 */
				doarg(tls, bp+240, ident, libc.Int32FromUint64(libc.Uint64FromInt32(argcnt+libc.Int32FromInt32(3))*uint64(4)), bp+8, numtags, fpublic, fconst, bp+80)
				if fpublic != 0 && (*(*arginfo)(__ccgo_ptr(bp + 80))).Fhasdefault != 0 {
					error1(tls, int32(59), libc.VaList(bp+312, bp+240))
				} /* arguments of a public function may not have a default value */
				if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uPROTOTYPED) == 0 {
					/* redimension the argument list, add the entry */
					*(*uintptr)(unsafe.Pointer(sym + 120)) = libc.Xrealloc(tls, *(*uintptr)(unsafe.Pointer(sym + 120)), libc.Uint64FromInt32(argcnt+libc.Int32FromInt32(2))*uint64(160))
					if *(*uintptr)(unsafe.Pointer(sym + 120)) == uintptr(0) {
						error1(tls, int32(103), 0)
					} /* insufficient memory */
					libc.Xmemset(tls, *(*uintptr)(unsafe.Pointer(sym + 120))+uintptr(argcnt+int32(1))*160, 0, uint64(160)) /* keep the list terminated */
					*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(argcnt)*160)) = *(*arginfo)(__ccgo_ptr(bp + 80))
				} else {
					/* check the argument with the earlier definition */
					if argcnt > oldargcnt || !(argcompare(tls, *(*uintptr)(unsafe.Pointer(sym + 120))+uintptr(argcnt)*160, __ccgo_ptr(bp+80)) != 0) {
						error1(tls, int32(25), 0)
					} /* function definition does not match prototype */
					/* may need to free default array argument and the tag list */
					if int32((*(*arginfo)(__ccgo_ptr(bp + 80))).Fident) == int32(iREFARRAY) && (*(*arginfo)(__ccgo_ptr(bp + 80))).Fhasdefault != 0 {
						libc.Xfree(tls, *(*uintptr)(unsafe.Add(unsafe.Pointer(&(*(*arginfo)(__ccgo_ptr(bp + 80))).Fdefvalue), 0)))
					} else {
						if int32((*(*arginfo)(__ccgo_ptr(bp + 80))).Fident) == int32(iVARIABLE) && (libc.Int32FromUint8((*(*arginfo)(__ccgo_ptr(bp + 80))).Fhasdefault)&int32(uSIZEOF) != 0 || libc.Int32FromUint8((*(*arginfo)(__ccgo_ptr(bp + 80))).Fhasdefault)&int32(uTAGOF) != 0) {
							libc.Xfree(tls, *(*uintptr)(unsafe.Add(unsafe.Pointer(&(*(*arginfo)(__ccgo_ptr(bp + 80))).Fdefvalue), 0)))
						}
					}
					libc.Xfree(tls, (*(*arginfo)(__ccgo_ptr(bp + 80))).Ftags)
				} /* if */
				argcnt = argcnt + 1
				ident = int32(iVARIABLE)
				numtags = 0
				fconst = FALSE
			case int32(tELLIPS):
				if ident != int32(iVARIABLE) {
					error1(tls, int32(10), 0)
				} /* illegal function or declaration */
				if numtags == 0 {
					v1 = numtags
					numtags = numtags + 1
					(*(*[16]int32)(__ccgo_ptr(bp + 8)))[v1] = 0
				} /* default tag */
				if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uPROTOTYPED) == 0 {
					/* redimension the argument list, add the entry iVARARGS */
					*(*uintptr)(unsafe.Pointer(sym + 120)) = libc.Xrealloc(tls, *(*uintptr)(unsafe.Pointer(sym + 120)), libc.Uint64FromInt32(argcnt+libc.Int32FromInt32(2))*uint64(160))
					if *(*uintptr)(unsafe.Pointer(sym + 120)) == uintptr(0) {
						error1(tls, int32(103), 0)
					} /* insufficient memory */
					libc.Xmemset(tls, *(*uintptr)(unsafe.Pointer(sym + 120))+uintptr(argcnt+int32(1))*160, 0, uint64(160)) /* keep the list terminated */
					(*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(argcnt)*160))).Fident = int8(iVARARGS)
					(*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(argcnt)*160))).Fhasdefault = uint8(FALSE)
					*(*cell)(unsafe.Pointer(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(argcnt)*160 + 128)) = 0
					(*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(argcnt)*160))).Fdefvalue_tag = 0
					(*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(argcnt)*160))).Fnumtags = numtags
					(*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(argcnt)*160))).Ftags = libc.Xmalloc(tls, libc.Uint64FromInt32(numtags)*uint64(4))
					if (*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(argcnt)*160))).Ftags == libc.UintptrFromInt32(0) {
						error1(tls, int32(103), 0)
					} /* insufficient memory */
					libc.Xmemcpy(tls, (*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(argcnt)*160))).Ftags, bp+8, libc.Uint64FromInt32(numtags)*uint64(4))
				} else {
					if argcnt > oldargcnt || int32((*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(argcnt)*160))).Fident) != int32(iVARARGS) {
						error1(tls, int32(25), 0)
					} /* function definition does not match prototype */
				} /* if */
				argcnt = argcnt + 1
			default:
				error1(tls, int32(10), 0) /* illegal function or declaration */
			} /* switch */
		} /* more? */
		/* if the next token is not ",", it should be ")" */
		needtoken(tls, int32(')'))
	} /* if */
	/* resolve any "sizeof" arguments (now that all arguments are known) */
	if v4 = *(*uintptr)(unsafe.Pointer(sym + 120)) != libc.UintptrFromInt32(0); !v4 {
		libc.X__assert_fail(tls, __ccgo_ts+4773, __ccgo_ts+104, int32(3738), uintptr(unsafe.Pointer(&__func__35)))
	}
	_ = v4 || libc.Bool(libc.Int32FromInt32(0) != 0)
	arglist = *(*uintptr)(unsafe.Pointer(sym + 120))
	idx = 0
	for {
		if !(idx < argcnt && int32((*(*arginfo)(__ccgo_ptr(arglist + uintptr(idx)*160))).Fident) != 0) {
			break
		}
		if libc.Int32FromUint8((*(*arginfo)(__ccgo_ptr(arglist + uintptr(idx)*160))).Fhasdefault)&int32(uSIZEOF) != 0 || libc.Int32FromUint8((*(*arginfo)(__ccgo_ptr(arglist + uintptr(idx)*160))).Fhasdefault)&int32(uTAGOF) != 0 {
			/* Find the argument with the name mentioned after the "sizeof". Note
			 * that we cannot use findloc here because we need the arginfo struct,
			 * not the symbol.
			 */
			*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(unsafe.Pointer(arglist + uintptr(idx)*160 + 128))
			if v4 = *(*uintptr)(__ccgo_ptr(bp)) != libc.UintptrFromInt32(0); !v4 {
				libc.X__assert_fail(tls, __ccgo_ts+4796, __ccgo_ts+104, int32(3748), uintptr(unsafe.Pointer(&__func__35)))
			}
			_ = v4 || libc.Bool(libc.Int32FromInt32(0) != 0)
			altidx = 0
			for {
				if !(altidx < argcnt && libc.Xstrcmp(tls, *(*uintptr)(__ccgo_ptr(bp)), arglist+uintptr(altidx)*160) != 0) {
					break
				}
				/* nothing */
				goto _7
			_7:
				;
				altidx = altidx + 1
			}
			if altidx >= argcnt {
				error1(tls, int32(17), libc.VaList(bp+312, *(*uintptr)(__ccgo_ptr(bp)))) /* undefined symbol */
			} else {
				if v4 = *(*uintptr)(unsafe.Pointer(arglist + uintptr(idx)*160 + 128)) != libc.UintptrFromInt32(0); !v4 {
					libc.X__assert_fail(tls, __ccgo_ts+4806, __ccgo_ts+104, int32(3754), uintptr(unsafe.Pointer(&__func__35)))
				}
				_ = v4 || libc.Bool(libc.Int32FromInt32(0) != 0)
				/* check the level against the number of dimensions */
				if int32(*(*int16)(unsafe.Pointer(arglist + uintptr(idx)*160 + 128 + 8))) > 0 && int32(*(*int16)(unsafe.Pointer(arglist + uintptr(idx)*160 + 128 + 8))) >= (*(*arginfo)(__ccgo_ptr(arglist + uintptr(altidx)*160))).Fnumdim {
					error1(tls, int32(28), libc.VaList(bp+312, arglist+uintptr(idx)*160))
				} /* invalid subscript */
				/* check the type of the argument whose size to take; for a iVARIABLE
				 * or a iREFERENCE, this is always 1 (so the code is redundant)
				 */
				if v4 = int32((*(*arginfo)(__ccgo_ptr(arglist + uintptr(altidx)*160))).Fident) != int32(iVARARGS); !v4 {
					libc.X__assert_fail(tls, __ccgo_ts+4847, __ccgo_ts+104, int32(3762), uintptr(unsafe.Pointer(&__func__35)))
				}
				_ = v4 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if int32((*(*arginfo)(__ccgo_ptr(arglist + uintptr(altidx)*160))).Fident) != int32(iREFARRAY) && libc.Int32FromUint8((*(*arginfo)(__ccgo_ptr(arglist + uintptr(idx)*160))).Fhasdefault)&int32(uSIZEOF) != 0 {
					if libc.Int32FromUint8((*(*arginfo)(__ccgo_ptr(arglist + uintptr(idx)*160))).Fhasdefault)&int32(uTAGOF) != 0 {
						error1(tls, int32(81), libc.VaList(bp+312, arglist+uintptr(idx)*160)) /* cannot take "tagof" an indexed array */
					} else {
						if v4 = int32((*(*arginfo)(__ccgo_ptr(arglist + uintptr(altidx)*160))).Fident) == int32(iVARIABLE) || int32((*(*arginfo)(__ccgo_ptr(arglist + uintptr(altidx)*160))).Fident) == int32(iREFERENCE); !v4 {
							libc.X__assert_fail(tls, __ccgo_ts+4879, __ccgo_ts+104, int32(3767), uintptr(unsafe.Pointer(&__func__35)))
						}
						_ = v4 || libc.Bool(libc.Int32FromInt32(0) != 0)
						error1(tls, int32(223), libc.VaList(bp+312, *(*uintptr)(__ccgo_ptr(bp)))) /* redundant sizeof */
					} /* if */
				} /* if */
			} /* if */
		} /* if */
		goto _5
	_5:
		;
		idx = idx + 1
	} /* for */
	v11 = sym + 94
	*(*int16)(unsafe.Pointer(v11)) = int16(int32(*(*int16)(unsafe.Pointer(v11))) | libc.Int32FromInt32(uPROTOTYPED))
	errorset(tls, sRESET, 0) /* reset error flag (clear the "panic mode")*/
	return argcnt
}

var __func__35 = [9]int8{'d', 'e', 'c', 'l', 'a', 'r', 'g', 's'}

// C documentation
//
//	/*  doarg       - declare one argument type
//	 *
//	 *  this routine is called from "declargs()" and adds an entry in the local
//	 *  symbol table for one argument.
//	 *
//	 *  "fpublic" indicates whether the function for this argument list is public.
//	 *  The arguments themselves are never public.
//	 */
func doarg(tls *libc.TLS, name uintptr, ident int32, offset int32, tags uintptr, numtags int32, fpublic int32, fconst int32, arg uintptr) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var argsym, enumroot, sym, v3 uintptr
	var i, paranthese, v7 int32
	var size cell
	var size_tag_token uint8
	var v1 bool
	var _ /* name at bp+0 */ uintptr
	var _ /* name at bp+16 */ uintptr
	var _ /* val at bp+24 */ cell
	var _ /* val at bp+8 */ cell
	_, _, _, _, _, _, _, _, _, _ = argsym, enumroot, i, paranthese, size, size_tag_token, sym, v1, v3, v7
	libc.Xstrcpy(tls, arg, name)
	(*arginfo)(unsafe.Pointer(arg)).Fhasdefault = uint8(FALSE) /* preset (most common case) */
	(*arginfo)(unsafe.Pointer(arg)).Fdefvalue.Fval = 0         /* clear */
	(*arginfo)(unsafe.Pointer(arg)).Fdefvalue_tag = 0
	(*arginfo)(unsafe.Pointer(arg)).Fnumdim = 0
	if matchtoken(tls, int32('[')) != 0 {
		if ident == int32(iREFERENCE) {
			error1(tls, int32(67), libc.VaList(bp+40, name))
		} /* illegal declaration ("&name[]" is unsupported) */
		for cond := true; cond; cond = matchtoken(tls, int32('[')) != 0 {
			if (*arginfo)(unsafe.Pointer(arg)).Fnumdim == int32(sDIMEN_MAX) {
				error1(tls, int32(53), 0) /* exceeding maximum number of dimensions */
				return
			} /* if */
			size = needsub(tls, arg+100+uintptr((*arginfo)(unsafe.Pointer(arg)).Fnumdim)*4, unsafe.Pointer(&enumroot)) /* may be zero here, it is a pointer anyway */
			if size > int32(INT_MAX) {
				error1(tls, int32(105), 0)
			} /* overflow, exceeding capacity */
			*(*int32)(__ccgo_ptr(arg + 84 + uintptr((*arginfo)(unsafe.Pointer(arg)).Fnumdim)*4)) = size
			*(*int32)(__ccgo_ptr(arg + 116)) += int32(1)
		}
		ident = int32(iREFARRAY) /* "reference to array" (is a pointer) */
		if matchtoken(tls, int32('=')) != 0 {
			if v1 = litidx == 0; !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+3326, __ccgo_ts+104, int32(3818), uintptr(unsafe.Pointer(&__func__36)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* at the start of a function, this is reset */
			if v1 = numtags > 0; !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+4949, __ccgo_ts+104, int32(3819), uintptr(unsafe.Pointer(&__func__36)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			/* Check if there is a symbol */
			if matchtoken(tls, int32(tSYMBOL)) != 0 {
				tokeninfo(tls, bp+8, bp)
				v3 = findglb(tls, *(*uintptr)(__ccgo_ptr(bp)))
				sym = v3
				if v3 == libc.UintptrFromInt32(0) {
					error1(tls, int32(17), libc.VaList(bp+40, *(*uintptr)(__ccgo_ptr(bp)))) /* undefined symbol */
				} else {
					(*arginfo)(unsafe.Pointer(arg)).Fhasdefault = uint8(TRUE) /* argument as a default value */
					libc.Xmemset(tls, arg+128, 0, uint64(24))
					(*(*struct {
						Fdata      uintptr
						Fsize      int32
						Farraysize int32
						Faddr      cell
					})(unsafe.Pointer(arg + 128))).Fdata = libc.UintptrFromInt32(0)
					(*(*struct {
						Fdata      uintptr
						Fsize      int32
						Farraysize int32
						Faddr      cell
					})(unsafe.Pointer(arg + 128))).Faddr = (*symbol)(unsafe.Pointer(sym)).Faddr
					(*arginfo)(unsafe.Pointer(arg)).Fdefvalue_tag = (*symbol)(unsafe.Pointer(sym)).Ftag
					if sc_status == int32(statWRITE) && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uREAD) == 0 {
						markusage(tls, sym, int32(uREAD))
					}
				}
			} else {
				initials2(tls, ident, *(*int32)(__ccgo_ptr(tags)), unsafe.Pointer(&size), unsafe.Pointer(arg+84), (*arginfo)(unsafe.Pointer(arg)).Fnumdim, enumroot, int32(1), 0)
				if v1 = size >= litidx; !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+4959, __ccgo_ts+104, int32(3840), uintptr(unsafe.Pointer(&__func__36)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				/* allocate memory to hold the initial values */
				(*(*struct {
					Fdata      uintptr
					Fsize      int32
					Farraysize int32
					Faddr      cell
				})(unsafe.Pointer(arg + 128))).Fdata = libc.Xmalloc(tls, libc.Uint64FromInt32(litidx)*uint64(4))
				if (*(*struct {
					Fdata      uintptr
					Fsize      int32
					Farraysize int32
					Faddr      cell
				})(unsafe.Pointer(arg + 128))).Fdata != libc.UintptrFromInt32(0) {
					libc.Xmemcpy(tls, (*(*struct {
						Fdata      uintptr
						Fsize      int32
						Farraysize int32
						Faddr      cell
					})(unsafe.Pointer(arg + 128))).Fdata, litq, libc.Uint64FromInt32(litidx)*uint64(4))
					(*arginfo)(unsafe.Pointer(arg)).Fhasdefault = uint8(TRUE) /* argument has default value */
					(*(*struct {
						Fdata      uintptr
						Fsize      int32
						Farraysize int32
						Faddr      cell
					})(unsafe.Pointer(arg + 128))).Fsize = litidx
					(*(*struct {
						Fdata      uintptr
						Fsize      int32
						Farraysize int32
						Faddr      cell
					})(unsafe.Pointer(arg + 128))).Faddr = -int32(1)
					/* calulate size to reserve on the heap */
					(*(*struct {
						Fdata      uintptr
						Fsize      int32
						Farraysize int32
						Faddr      cell
					})(unsafe.Pointer(arg + 128))).Farraysize = int32(1)
					i = 0
					for {
						if !(i < (*arginfo)(unsafe.Pointer(arg)).Fnumdim) {
							break
						}
						(*(*struct {
							Fdata      uintptr
							Fsize      int32
							Farraysize int32
							Faddr      cell
						})(unsafe.Pointer(arg + 128))).Farraysize *= *(*int32)(__ccgo_ptr(arg + 84 + uintptr(i)*4))
						goto _5
					_5:
						;
						i = i + 1
					}
					if (*(*struct {
						Fdata      uintptr
						Fsize      int32
						Farraysize int32
						Faddr      cell
					})(unsafe.Pointer(arg + 128))).Farraysize < (*(*struct {
						Fdata      uintptr
						Fsize      int32
						Farraysize int32
						Faddr      cell
					})(unsafe.Pointer(arg + 128))).Fsize {
						(*(*struct {
							Fdata      uintptr
							Fsize      int32
							Farraysize int32
							Faddr      cell
						})(unsafe.Pointer(arg + 128))).Farraysize = (*(*struct {
							Fdata      uintptr
							Fsize      int32
							Farraysize int32
							Faddr      cell
						})(unsafe.Pointer(arg + 128))).Fsize
					}
				} /* if */
				litidx = 0 /* reset */
			}
		} /* if */
	} else {
		if matchtoken(tls, int32('=')) != 0 {
			if v1 = ident == int32(iVARIABLE) || ident == int32(iREFERENCE); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+4974, __ccgo_ts+104, int32(3862), uintptr(unsafe.Pointer(&__func__36)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			(*arginfo)(unsafe.Pointer(arg)).Fhasdefault = uint8(TRUE) /* argument has a default value */
			if matchtoken(tls, int32(tSIZEOF)) != 0 {
				v7 = int32(uSIZEOF)
			} else {
				v7 = 0
			}
			size_tag_token = libc.Uint8FromInt32(v7)
			if libc.Int32FromUint8(size_tag_token) == 0 {
				if matchtoken(tls, int32(tTAGOF)) != 0 {
					v7 = int32(uTAGOF)
				} else {
					v7 = 0
				}
				size_tag_token = libc.Uint8FromInt32(v7)
			}
			if libc.Int32FromUint8(size_tag_token) != 0 {
				if ident == int32(iREFERENCE) {
					error1(tls, int32(66), libc.VaList(bp+40, name))
				} /* argument may not be a reference */
				paranthese = 0
				for matchtoken(tls, int32('(')) != 0 {
					paranthese = paranthese + 1
				}
				if needtoken(tls, int32(tSYMBOL)) != 0 {
					tokeninfo(tls, bp+24, bp+16)
					v3 = duplicatestring(tls, *(*uintptr)(__ccgo_ptr(bp + 16)))
					(*(*struct {
						Fsymname uintptr
						Flevel   int16
					})(unsafe.Pointer(&(*arginfo)(unsafe.Pointer(arg)).Fdefvalue))).Fsymname = v3
					if v3 == libc.UintptrFromInt32(0) {
						error1(tls, int32(103), 0)
					} /* insufficient memory */
					(*(*struct {
						Fsymname uintptr
						Flevel   int16
					})(unsafe.Pointer(&(*arginfo)(unsafe.Pointer(arg)).Fdefvalue))).Flevel = 0
					if libc.Int32FromUint8(size_tag_token) == int32(uSIZEOF) {
						for matchtoken(tls, int32('[')) != 0 {
							v3 = arg + 128 + 8
							*(*int16)(unsafe.Pointer(v3)) = int16(int32(*(*int16)(unsafe.Pointer(v3))) + int32(libc.Int16FromInt32(1)))
							needtoken(tls, int32(']'))
						} /* while */
					} /* if */
					if ident == int32(iVARIABLE) { /* make sure we set this only if not a reference */
						v3 = arg + 120
						*(*uint8)(unsafe.Pointer(v3)) = uint8(int32(*(*uint8)(unsafe.Pointer(v3))) | libc.Int32FromUint8(size_tag_token))
					} /* uSIZEOF or uTAGOF */
				} /* if */
				for {
					v7 = paranthese
					paranthese = paranthese - 1
					if !(v7 != 0) {
						break
					}
					needtoken(tls, int32(')'))
				}
			} else {
				constexpr(tls, arg+128, arg+152, libc.UintptrFromInt32(0))
				if v1 = numtags > 0; !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+4949, __ccgo_ts+104, int32(3895), uintptr(unsafe.Pointer(&__func__36)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if !(matchtag(tls, *(*int32)(__ccgo_ptr(tags)), (*arginfo)(unsafe.Pointer(arg)).Fdefvalue_tag, int32(TRUE)) != 0) {
					error1(tls, int32(213), 0)
				} /* tagname mismatch */
			} /* if */
		} /* if */
	} /* if */
	(*arginfo)(unsafe.Pointer(arg)).Fident = int8(ident)
	if fconst != 0 {
		v7 = int32(uCONST)
	} else {
		v7 = 0
	}
	(*arginfo)(unsafe.Pointer(arg)).Fusage = int8(v7)
	(*arginfo)(unsafe.Pointer(arg)).Fnumtags = numtags
	(*arginfo)(unsafe.Pointer(arg)).Ftags = libc.Xmalloc(tls, libc.Uint64FromInt32(numtags)*uint64(4))
	if (*arginfo)(unsafe.Pointer(arg)).Ftags == libc.UintptrFromInt32(0) {
		error1(tls, int32(103), 0)
	} /* insufficient memory */
	libc.Xmemcpy(tls, (*arginfo)(unsafe.Pointer(arg)).Ftags, tags, libc.Uint64FromInt32(numtags)*uint64(4))
	argsym = findloc(tls, name)
	if argsym != libc.UintptrFromInt32(0) {
		error1(tls, int32(21), libc.VaList(bp+40, name)) /* symbol already defined */
	} else {
		v3 = findglb(tls, name)
		argsym = v3
		if v3 != libc.UintptrFromInt32(0) && int32((*symbol)(unsafe.Pointer(argsym)).Fident) != int32(iFUNCTN) && curfunc != libc.UintptrFromInt32(0) {
			error1(tls, int32(219), libc.VaList(bp+40, name))
		} /* variable shadows another symbol */
		/* add details of type and address */
		if v1 = numtags > 0; !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+4949, __ccgo_ts+104, int32(3915), uintptr(unsafe.Pointer(&__func__36)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		argsym = addvariable(tls, name, offset, ident, int32(sLOCAL), *(*int32)(__ccgo_ptr(tags)), arg+84, (*arginfo)(unsafe.Pointer(arg)).Fnumdim, arg+100)
		(*symbol)(unsafe.Pointer(argsym)).Fcompound = 0
		if ident == int32(iREFERENCE) {
			v3 = argsym + 94
			*(*int16)(unsafe.Pointer(v3)) = int16(int32(*(*int16)(unsafe.Pointer(v3))) | libc.Int32FromInt32(uREAD))
		} /* because references are passed back */
		if fpublic != 0 {
			v3 = argsym + 94
			*(*int16)(unsafe.Pointer(v3)) = int16(int32(*(*int16)(unsafe.Pointer(v3))) | libc.Int32FromInt32(uREAD))
		} /* arguments of public functions are always "used" */
		if fconst != 0 {
			v3 = argsym + 94
			*(*int16)(unsafe.Pointer(v3)) = int16(int32(*(*int16)(unsafe.Pointer(v3))) | libc.Int32FromInt32(uCONST))
		}
	} /* if */
}

var __func__36 = [6]int8{'d', 'o', 'a', 'r', 'g'}

func count_referrers(tls *libc.TLS, entry uintptr) (r int32) {
	var count, i int32
	_, _ = count, i
	count = 0
	i = 0
	for {
		if !(i < (*symbol)(unsafe.Pointer(entry)).Fnumrefers) {
			break
		}
		if *(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(entry)).Frefer + uintptr(i)*8)) != libc.UintptrFromInt32(0) {
			count = count + 1
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return count
}

func find_xmltag(tls *libc.TLS, source uintptr, xmltag uintptr, xmlparam uintptr, xmlvalue uintptr, outer_start unsafe.Pointer, outer_length unsafe.Pointer, inner_start unsafe.Pointer, inner_length unsafe.Pointer) (r int32) {
	var inner_end, ptr, v10 uintptr
	var match, xmlparam_len, xmltag_len, xmlvalue_len int32
	var v1 bool
	var v8 uint64
	_, _, _, _, _, _, _, _, _ = inner_end, match, ptr, xmlparam_len, xmltag_len, xmlvalue_len, v1, v10, v8
	if v1 = source != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+5012, __ccgo_ts+104, int32(3948), uintptr(unsafe.Pointer(&__func__37)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = xmltag != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+5025, __ccgo_ts+104, int32(3949), uintptr(unsafe.Pointer(&__func__37)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = outer_start != nil; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+5038, __ccgo_ts+104, int32(3950), uintptr(unsafe.Pointer(&__func__37)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = outer_length != nil; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+5056, __ccgo_ts+104, int32(3951), uintptr(unsafe.Pointer(&__func__37)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = inner_start != nil; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+5075, __ccgo_ts+104, int32(3952), uintptr(unsafe.Pointer(&__func__37)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = inner_length != nil; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+5093, __ccgo_ts+104, int32(3953), uintptr(unsafe.Pointer(&__func__37)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	/* both NULL or both non-NULL */
	if v1 = xmlvalue != libc.UintptrFromInt32(0) && xmlparam != libc.UintptrFromInt32(0) || xmlvalue == libc.UintptrFromInt32(0) && xmlparam == libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+5112, __ccgo_ts+104, int32(3956), uintptr(unsafe.Pointer(&__func__37)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	xmltag_len = libc.Int32FromUint64(libc.Xstrlen(tls, xmltag))
	if xmlparam != libc.UintptrFromInt32(0) {
		v8 = libc.Xstrlen(tls, xmlparam)
	} else {
		v8 = uint64(0)
	}
	xmlparam_len = libc.Int32FromUint64(v8)
	if xmlvalue != libc.UintptrFromInt32(0) {
		v8 = libc.Xstrlen(tls, xmlvalue)
	} else {
		v8 = uint64(0)
	}
	xmlvalue_len = libc.Int32FromUint64(v8)
	ptr = source
	/* find an opening '<' */
	for {
		v10 = libc.Xstrchr(tls, ptr, int32('<'))
		ptr = v10
		if !(v10 != libc.UintptrFromInt32(0)) {
			break
		}
		*(*uintptr)(outer_start) = ptr /* be optimistic... */
		match = FALSE                  /* ...and pessimistic at the same time */
		ptr = ptr + 1                  /* skip '<' */
		for int32(*(*int8)(__ccgo_ptr(ptr))) != int32('\000') && int32(*(*int8)(__ccgo_ptr(ptr))) <= int32(' ') {
			ptr = ptr + 1
		} /* skip white space */
		if libc.Xstrncmp(tls, ptr, xmltag, libc.Uint64FromInt32(xmltag_len)) == 0 && (int32(*(*int8)(__ccgo_ptr(ptr + uintptr(xmltag_len)))) <= int32(' ') || int32(*(*int8)(__ccgo_ptr(ptr + uintptr(xmltag_len)))) == int32('>')) {
			/* xml tag found, optionally check the parameter */
			ptr = ptr + uintptr(xmltag_len)
			for int32(*(*int8)(__ccgo_ptr(ptr))) != int32('\000') && int32(*(*int8)(__ccgo_ptr(ptr))) <= int32(' ') {
				ptr = ptr + 1
			} /* skip white space */
			if xmlparam != libc.UintptrFromInt32(0) {
				if libc.Xstrncmp(tls, ptr, xmlparam, libc.Uint64FromInt32(xmlparam_len)) == 0 && (int32(*(*int8)(__ccgo_ptr(ptr + uintptr(xmlparam_len)))) <= int32(' ') || int32(*(*int8)(__ccgo_ptr(ptr + uintptr(xmlparam_len)))) == int32('=')) {
					ptr = ptr + uintptr(xmlparam_len)
					for int32(*(*int8)(__ccgo_ptr(ptr))) != int32('\000') && int32(*(*int8)(__ccgo_ptr(ptr))) <= int32(' ') {
						ptr = ptr + 1
					} /* skip white space */
					if int32(*(*int8)(__ccgo_ptr(ptr))) == int32('=') {
						ptr = ptr + 1 /* skip '=' */
						for int32(*(*int8)(__ccgo_ptr(ptr))) != int32('\000') && int32(*(*int8)(__ccgo_ptr(ptr))) <= int32(' ') {
							ptr = ptr + 1
						} /* skip white space */
						if int32(*(*int8)(__ccgo_ptr(ptr))) == int32('"') || int32(*(*int8)(__ccgo_ptr(ptr))) == int32('\'') {
							ptr = ptr + 1
						} /* skip " or ' */
						if v1 = xmlvalue != libc.UintptrFromInt32(0); !v1 {
							libc.X__assert_fail(tls, __ccgo_ts+5181, __ccgo_ts+104, int32(3985), uintptr(unsafe.Pointer(&__func__37)))
						}
						_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
						if libc.Xstrncmp(tls, ptr, xmlvalue, libc.Uint64FromInt32(xmlvalue_len)) == 0 && (int32(*(*int8)(__ccgo_ptr(ptr + uintptr(xmlvalue_len)))) <= int32(' ') || int32(*(*int8)(__ccgo_ptr(ptr + uintptr(xmlvalue_len)))) == int32('>') || int32(*(*int8)(__ccgo_ptr(ptr + uintptr(xmlvalue_len)))) == int32('"') || int32(*(*int8)(__ccgo_ptr(ptr + uintptr(xmlvalue_len)))) == int32('\'')) {
							match = int32(TRUE)
						} /* found it */
					} /* if */
				} /* if */
			} else {
				match = int32(TRUE) /* don't check the parameter */
			} /* if */
		} /* if */
		if match != 0 {
			/* now find the end of the opening tag */
			for int32(*(*int8)(__ccgo_ptr(ptr))) != int32('\000') && int32(*(*int8)(__ccgo_ptr(ptr))) != int32('>') {
				ptr = ptr + 1
			}
			if int32(*(*int8)(__ccgo_ptr(ptr))) == int32('>') {
				ptr = ptr + 1
			}
			for int32(*(*int8)(__ccgo_ptr(ptr))) != int32('\000') && int32(*(*int8)(__ccgo_ptr(ptr))) <= int32(' ') {
				ptr = ptr + 1
			} /* skip white space */
			*(*uintptr)(inner_start) = ptr
			/* find the start of the closing tag (assume no nesting) */
			for {
				v10 = libc.Xstrchr(tls, ptr, int32('<'))
				ptr = v10
				if !(v10 != libc.UintptrFromInt32(0)) {
					break
				}
				inner_end = ptr
				ptr = ptr + 1 /* skip '<' */
				for int32(*(*int8)(__ccgo_ptr(ptr))) != int32('\000') && int32(*(*int8)(__ccgo_ptr(ptr))) <= int32(' ') {
					ptr = ptr + 1
				} /* skip white space */
				if int32(*(*int8)(__ccgo_ptr(ptr))) == int32('/') {
					ptr = ptr + 1 /* skip / */
					for int32(*(*int8)(__ccgo_ptr(ptr))) != int32('\000') && int32(*(*int8)(__ccgo_ptr(ptr))) <= int32(' ') {
						ptr = ptr + 1
					} /* skip white space */
					if libc.Xstrncmp(tls, ptr, xmltag, libc.Uint64FromInt32(xmltag_len)) == 0 && (int32(*(*int8)(__ccgo_ptr(ptr + uintptr(xmltag_len)))) <= int32(' ') || int32(*(*int8)(__ccgo_ptr(ptr + uintptr(xmltag_len)))) == int32('>')) {
						/* find the end of the closing tag */
						for int32(*(*int8)(__ccgo_ptr(ptr))) != int32('\000') && int32(*(*int8)(__ccgo_ptr(ptr))) != int32('>') {
							ptr = ptr + 1
						}
						if int32(*(*int8)(__ccgo_ptr(ptr))) == int32('>') {
							ptr = ptr + 1
						}
						/* set the lengths of the inner and outer segment */
						if v1 = *(*uintptr)(inner_start) != libc.UintptrFromInt32(0); !v1 {
							libc.X__assert_fail(tls, __ccgo_ts+5196, __ccgo_ts+104, int32(4024), uintptr(unsafe.Pointer(&__func__37)))
						}
						_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
						*(*int32)(inner_length) = int32(int64(inner_end) - int64(*(*uintptr)(inner_start)))
						if v1 = *(*uintptr)(outer_start) != libc.UintptrFromInt32(0); !v1 {
							libc.X__assert_fail(tls, __ccgo_ts+5215, __ccgo_ts+104, int32(4026), uintptr(unsafe.Pointer(&__func__37)))
						}
						_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
						*(*int32)(outer_length) = int32(int64(ptr) - int64(*(*uintptr)(outer_start)))
						break /* break out of the loop */
					} /* if */
				} /* if */
			} /* while */
			return int32(TRUE)
		} /* if */
	} /* while */
	return FALSE /* not found */
}

var __func__37 = [12]int8{'f', 'i', 'n', 'd', '_', 'x', 'm', 'l', 't', 'a', 'g'}

func xmlencode(tls *libc.TLS, dest uintptr, source unsafe.Pointer) (r uintptr) {
	bp := tls.Alloc(160)
	defer tls.Free(160)
	var ptr, v1 uintptr
	var _ /* temp at bp+0 */ [146]int8
	_, _ = ptr, v1
	/* replace < by &lt; and such; normally, such a symbol occurs at most once in
	 * a symbol name (e.g. "operator<")
	 */
	ptr = bp
	for int32(*(*int8)(source)) != int32('\000') {
		switch int32(*(*int8)(source)) {
		case int32('<'):
			libc.Xstrcpy(tls, ptr, __ccgo_ts+5234)
			ptr = ptr + uintptr(4)
		case int32('>'):
			libc.Xstrcpy(tls, ptr, __ccgo_ts+5239)
			ptr = ptr + uintptr(4)
		case int32('&'):
			libc.Xstrcpy(tls, ptr, __ccgo_ts+5244)
			ptr = ptr + uintptr(5)
		default:
			v1 = ptr
			ptr = ptr + 1
			*(*int8)(__ccgo_ptr(v1)) = *(*int8)(source)
		} /* switch */
		source = unsafe.Add(source, 1)
	} /* while */
	*(*int8)(__ccgo_ptr(ptr)) = int8('\000')
	libc.Xstrcpy(tls, dest, bp)
	return dest
}

func make_report(tls *libc.TLS, root uintptr, log uintptr, sourcefile uintptr) {
	bp := tls.Alloc(176)
	defer tls.Free(176)
	var arg, dim, dim1, i, inner_length, outer_length, paraminfo int32
	var enumroot, inner_start, outer_start, ptr, ref, stlist, sym, tagsym, tail, v4 uintptr
	var v2 bool
	var _ /* symname at bp+0 */ [146]int8
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = arg, dim, dim1, enumroot, i, inner_length, inner_start, outer_length, outer_start, paraminfo, ptr, ref, stlist, sym, tagsym, tail, v2, v4
	/* the XML header */
	libc.Xfprintf(tls, log, __ccgo_ts+5250, 0)
	libc.Xfprintf(tls, log, __ccgo_ts+5295, 0)
	libc.Xfprintf(tls, log, __ccgo_ts+5350, libc.VaList(bp+160, sourcefile))
	ptr = libc.Xstrrchr(tls, sourcefile, int32('/'))
	if ptr != libc.UintptrFromInt32(0) {
		ptr = ptr + 1
	} else {
		ptr = sourcefile
	}
	libc.Xfprintf(tls, log, __ccgo_ts+5369, libc.VaList(bp+160, ptr))
	/* attach the global documentation, if any */
	if sc_documentation != libc.UintptrFromInt32(0) {
		libc.Xfprintf(tls, log, __ccgo_ts+5413, 0)
		libc.Xfprintf(tls, log, __ccgo_ts+5433, 0)
		libc.Xfputs(tls, sc_documentation, log)
		libc.Xfprintf(tls, log, __ccgo_ts+5447, 0)
	} /* if */
	/* use multiple passes to print constants variables and functions in
	 * separate sections
	 */
	libc.Xfprintf(tls, log, __ccgo_ts+5462, 0)
	libc.Xfprintf(tls, log, __ccgo_ts+5474, 0)
	sym = (*symbol)(unsafe.Pointer(root)).Fnext
	for {
		if !(sym != libc.UintptrFromInt32(0)) {
			break
		}
		if (*symbol)(unsafe.Pointer(sym)).Fparent != libc.UintptrFromInt32(0) {
			goto _1
		} /* hierarchical data type */
		if v2 = int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iCONSTEXPR) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iVARIABLE) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iARRAY) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+5500, __ccgo_ts+104, int32(4107), uintptr(unsafe.Pointer(&__func__38)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if int32((*symbol)(unsafe.Pointer(sym)).Fident) != int32(iCONSTEXPR) || int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uENUMROOT) == 0 {
			goto _1
		}
		if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uREAD) == 0 {
			goto _1
		}
		libc.Xfprintf(tls, log, __ccgo_ts+5593, libc.VaList(bp+160, funcdisplayname(tls, bp, sym+16), int64((*symbol)(unsafe.Pointer(sym)).Faddr)))
		if (*symbol)(unsafe.Pointer(sym)).Ftag != 0 {
			tagsym = find_tag_byval(tls, (*symbol)(unsafe.Pointer(sym)).Ftag)
			if v2 = tagsym != libc.UintptrFromInt32(0); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+5629, __ccgo_ts+104, int32(4116), uintptr(unsafe.Pointer(&__func__38)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			libc.Xfprintf(tls, log, __ccgo_ts+5642, libc.VaList(bp+160, tagsym+8))
		} /* if */
		/* browse through all fields */
		v4 = *(*uintptr)(unsafe.Pointer(sym + 120))
		enumroot = v4
		if v4 != libc.UintptrFromInt32(0) {
			enumroot = (*constvalue)(unsafe.Pointer(enumroot)).Fnext /* skip root */
			for enumroot != libc.UintptrFromInt32(0) {
				libc.Xfprintf(tls, log, __ccgo_ts+5668, libc.VaList(bp+160, funcdisplayname(tls, bp, enumroot+8), int64((*constvalue)(unsafe.Pointer(enumroot)).Fvalue)))
				/* find the constant with this name and get the tag */
				ref = findglb(tls, enumroot+8)
				if ref != libc.UintptrFromInt32(0) {
					if *(*int32)(unsafe.Pointer(&(*symbol)(unsafe.Pointer(ref)).Fx)) != 0 {
						tagsym = find_tag_byval(tls, *(*int32)(unsafe.Pointer(&(*symbol)(unsafe.Pointer(ref)).Fx)))
						if v2 = tagsym != libc.UintptrFromInt32(0); !v2 {
							libc.X__assert_fail(tls, __ccgo_ts+5629, __ccgo_ts+104, int32(4129), uintptr(unsafe.Pointer(&__func__38)))
						}
						_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
						libc.Xfprintf(tls, log, __ccgo_ts+5705, libc.VaList(bp+160, tagsym+8))
					} /* if */
					if (*(*struct {
						Flength cell
						Flevel  int16
					})(unsafe.Pointer(ref + 120))).Flength != int32(1) {
						libc.Xfprintf(tls, log, __ccgo_ts+5732, libc.VaList(bp+160, int64((*(*struct {
							Flength cell
							Flevel  int16
						})(unsafe.Pointer(ref + 120))).Flength)))
					}
				} /* if */
				libc.Xfprintf(tls, log, __ccgo_ts+5757, 0)
				enumroot = (*constvalue)(unsafe.Pointer(enumroot)).Fnext
			} /* while */
		} /* if */
		if v2 = (*symbol)(unsafe.Pointer(sym)).Frefer != libc.UintptrFromInt32(0); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+5771, __ccgo_ts+104, int32(4139), uintptr(unsafe.Pointer(&__func__38)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		i = 0
		for {
			if !(i < (*symbol)(unsafe.Pointer(sym)).Fnumrefers) {
				break
			}
			v4 = *(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(sym)).Frefer + uintptr(i)*8))
			ref = v4
			if v4 != libc.UintptrFromInt32(0) {
				libc.Xfprintf(tls, log, __ccgo_ts+5788, libc.VaList(bp+160, xmlencode(tls, bp, unsafe.Pointer(funcdisplayname(tls, bp, ref+16)))))
			}
			goto _7
		_7:
			;
			i = i + 1
		} /* for */
		if (*symbol)(unsafe.Pointer(sym)).Fdocumentation != libc.UintptrFromInt32(0) {
			libc.Xfprintf(tls, log, __ccgo_ts+5814, libc.VaList(bp+160, (*symbol)(unsafe.Pointer(sym)).Fdocumentation))
		}
		libc.Xfprintf(tls, log, __ccgo_ts+5821, 0)
		goto _1
	_1:
		;
		sym = (*symbol)(unsafe.Pointer(sym)).Fnext
	} /* for */
	libc.Xfprintf(tls, log, __ccgo_ts+5834, 0)
	sym = (*symbol)(unsafe.Pointer(root)).Fnext
	for {
		if !(sym != libc.UintptrFromInt32(0)) {
			break
		}
		if (*symbol)(unsafe.Pointer(sym)).Fparent != libc.UintptrFromInt32(0) {
			goto _9
		} /* hierarchical data type */
		if v2 = int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iCONSTEXPR) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iVARIABLE) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iARRAY) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+5500, __ccgo_ts+104, int32(4153), uintptr(unsafe.Pointer(&__func__38)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if int32((*symbol)(unsafe.Pointer(sym)).Fident) != int32(iCONSTEXPR) {
			goto _9
		}
		if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uREAD) == 0 || int32((*symbol)(unsafe.Pointer(sym)).Fusage)&(libc.Int32FromInt32(uENUMFIELD)|libc.Int32FromInt32(uENUMROOT)) != 0 {
			goto _9
		}
		libc.Xfprintf(tls, log, __ccgo_ts+5857, libc.VaList(bp+160, funcdisplayname(tls, bp, sym+16), int64((*symbol)(unsafe.Pointer(sym)).Faddr)))
		if (*symbol)(unsafe.Pointer(sym)).Ftag != 0 {
			tagsym = find_tag_byval(tls, (*symbol)(unsafe.Pointer(sym)).Ftag)
			if v2 = tagsym != libc.UintptrFromInt32(0); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+5629, __ccgo_ts+104, int32(4162), uintptr(unsafe.Pointer(&__func__38)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			libc.Xfprintf(tls, log, __ccgo_ts+5642, libc.VaList(bp+160, tagsym+8))
		} /* if */
		if v2 = (*symbol)(unsafe.Pointer(sym)).Frefer != libc.UintptrFromInt32(0); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+5771, __ccgo_ts+104, int32(4165), uintptr(unsafe.Pointer(&__func__38)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		i = 0
		for {
			if !(i < (*symbol)(unsafe.Pointer(sym)).Fnumrefers) {
				break
			}
			v4 = *(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(sym)).Frefer + uintptr(i)*8))
			ref = v4
			if v4 != libc.UintptrFromInt32(0) {
				libc.Xfprintf(tls, log, __ccgo_ts+5788, libc.VaList(bp+160, xmlencode(tls, bp, unsafe.Pointer(funcdisplayname(tls, bp, ref+16)))))
			}
			goto _13
		_13:
			;
			i = i + 1
		} /* for */
		if (*symbol)(unsafe.Pointer(sym)).Fdocumentation != libc.UintptrFromInt32(0) {
			libc.Xfprintf(tls, log, __ccgo_ts+5814, libc.VaList(bp+160, (*symbol)(unsafe.Pointer(sym)).Fdocumentation))
		}
		libc.Xfprintf(tls, log, __ccgo_ts+5821, 0)
		goto _9
	_9:
		;
		sym = (*symbol)(unsafe.Pointer(sym)).Fnext
	} /* for */
	libc.Xfprintf(tls, log, __ccgo_ts+5893, 0)
	sym = (*symbol)(unsafe.Pointer(root)).Fnext
	for {
		if !(sym != libc.UintptrFromInt32(0)) {
			break
		}
		if (*symbol)(unsafe.Pointer(sym)).Fparent != libc.UintptrFromInt32(0) {
			goto _15
		} /* hierarchical data type */
		if int32((*symbol)(unsafe.Pointer(sym)).Fident) != int32(iVARIABLE) && int32((*symbol)(unsafe.Pointer(sym)).Fident) != int32(iARRAY) {
			goto _15
		}
		libc.Xfprintf(tls, log, __ccgo_ts+5916, libc.VaList(bp+160, funcdisplayname(tls, bp, sym+16)))
		if (*symbol)(unsafe.Pointer(sym)).Ftag != 0 {
			tagsym = find_tag_byval(tls, (*symbol)(unsafe.Pointer(sym)).Ftag)
			if v2 = tagsym != libc.UintptrFromInt32(0); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+5629, __ccgo_ts+104, int32(4184), uintptr(unsafe.Pointer(&__func__38)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			libc.Xfprintf(tls, log, __ccgo_ts+5642, libc.VaList(bp+160, tagsym+8))
		} /* if */
		if v2 = (*symbol)(unsafe.Pointer(sym)).Frefer != libc.UintptrFromInt32(0); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+5771, __ccgo_ts+104, int32(4187), uintptr(unsafe.Pointer(&__func__38)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uPUBLIC) != 0 {
			libc.Xfprintf(tls, log, __ccgo_ts+5940, 0)
		}
		i = 0
		for {
			if !(i < (*symbol)(unsafe.Pointer(sym)).Fnumrefers) {
				break
			}
			v4 = *(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(sym)).Frefer + uintptr(i)*8))
			ref = v4
			if v4 != libc.UintptrFromInt32(0) {
				libc.Xfprintf(tls, log, __ccgo_ts+5788, libc.VaList(bp+160, xmlencode(tls, bp, unsafe.Pointer(funcdisplayname(tls, bp, ref+16)))))
			}
			goto _18
		_18:
			;
			i = i + 1
		} /* for */
		if (*symbol)(unsafe.Pointer(sym)).Fdocumentation != libc.UintptrFromInt32(0) {
			libc.Xfprintf(tls, log, __ccgo_ts+5814, libc.VaList(bp+160, (*symbol)(unsafe.Pointer(sym)).Fdocumentation))
		}
		libc.Xfprintf(tls, log, __ccgo_ts+5821, 0)
		goto _15
	_15:
		;
		sym = (*symbol)(unsafe.Pointer(sym)).Fnext
	} /* for */
	libc.Xfprintf(tls, log, __ccgo_ts+5971, 0)
	sym = (*symbol)(unsafe.Pointer(root)).Fnext
	for {
		if !(sym != libc.UintptrFromInt32(0)) {
			break
		}
		if (*symbol)(unsafe.Pointer(sym)).Fparent != libc.UintptrFromInt32(0) {
			goto _20
		} /* hierarchical data type */
		if int32((*symbol)(unsafe.Pointer(sym)).Fident) != int32(iFUNCTN) {
			goto _20
		}
		if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&(libc.Int32FromInt32(uREAD)|libc.Int32FromInt32(uNATIVE)) == int32(uNATIVE) {
			goto _20
		} /* unused native function */
		funcdisplayname(tls, bp, sym+16)
		xmlencode(tls, bp, __ccgo_ptr(bp))
		libc.Xfprintf(tls, log, __ccgo_ts+5994, libc.VaList(bp+160, bp, bp))
		/* print only the names of the parameters between the parentheses */
		if v2 = *(*uintptr)(unsafe.Pointer(sym + 120)) != libc.UintptrFromInt32(0); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+4773, __ccgo_ts+104, int32(4211), uintptr(unsafe.Pointer(&__func__38)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		arg = 0
		for {
			if !(int32((*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160))).Fident) != 0) {
				break
			}
			if arg > 0 {
				libc.Xfprintf(tls, log, __ccgo_ts+6028, 0)
			}
			switch int32((*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160))).Fident) {
			case int32(iVARIABLE):
				libc.Xfprintf(tls, log, __ccgo_ts+6031, libc.VaList(bp+160, *(*uintptr)(unsafe.Pointer(sym + 120))+uintptr(arg)*160))
			case int32(iREFERENCE):
				libc.Xfprintf(tls, log, __ccgo_ts+6034, libc.VaList(bp+160, *(*uintptr)(unsafe.Pointer(sym + 120))+uintptr(arg)*160))
			case int32(iREFARRAY):
				libc.Xfprintf(tls, log, __ccgo_ts+6031, libc.VaList(bp+160, *(*uintptr)(unsafe.Pointer(sym + 120))+uintptr(arg)*160))
				dim = 0
				for {
					if !(dim < (*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160))).Fnumdim) {
						break
					}
					libc.Xfprintf(tls, log, __ccgo_ts+6042, 0)
					goto _23
				_23:
					;
					dim = dim + 1
				}
			case int32(iVARARGS):
				libc.Xfprintf(tls, log, __ccgo_ts+6045, 0)
				break
			} /* switch */
			goto _22
		_22:
			;
			arg = arg + 1
		} /* for */
		/* ??? should also print an "array return" size */
		libc.Xfprintf(tls, log, __ccgo_ts+6049, 0)
		if (*symbol)(unsafe.Pointer(sym)).Ftag != 0 {
			tagsym = find_tag_byval(tls, (*symbol)(unsafe.Pointer(sym)).Ftag)
			if v2 = tagsym != libc.UintptrFromInt32(0); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+5629, __ccgo_ts+104, int32(4237), uintptr(unsafe.Pointer(&__func__38)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			libc.Xfprintf(tls, log, __ccgo_ts+5642, libc.VaList(bp+160, tagsym+8))
		} /* if */
		/* check whether this function is called from the outside */
		if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uNATIVE) != 0 {
			libc.Xfprintf(tls, log, __ccgo_ts+6054, 0)
		}
		if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uPUBLIC) != 0 {
			libc.Xfprintf(tls, log, __ccgo_ts+5940, 0)
		}
		if libc.Xstrcmp(tls, sym+16, __ccgo_ts+4687) == 0 || libc.Xstrcmp(tls, sym+16, __ccgo_ts+4692) == 0 {
			libc.Xfprintf(tls, log, __ccgo_ts+6085, 0)
		}
		if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uNATIVE) == 0 {
			libc.Xfprintf(tls, log, __ccgo_ts+6115, libc.VaList(bp+160, *(*int64)(unsafe.Pointer(sym + 112))))
		}
		if (*symbol)(unsafe.Pointer(sym)).Fstates != libc.UintptrFromInt32(0) {
			stlist = (*constvalue)(unsafe.Pointer((*symbol)(unsafe.Pointer(sym)).Fstates)).Fnext
			if v2 = stlist != libc.UintptrFromInt32(0); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+6144, __ccgo_ts+104, int32(4251), uintptr(unsafe.Pointer(&__func__38)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0) /* there should be at least one state item */
			for stlist != libc.UintptrFromInt32(0) && int32((*constvalue)(unsafe.Pointer(stlist)).Findex) == -int32(1) {
				stlist = (*constvalue)(unsafe.Pointer(stlist)).Fnext
			}
			if v2 = stlist != libc.UintptrFromInt32(0); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+6144, __ccgo_ts+104, int32(4254), uintptr(unsafe.Pointer(&__func__38)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0) /* state id should be found */
			i = state_getfsa(tls, int32((*constvalue)(unsafe.Pointer(stlist)).Findex))
			if v2 = i >= 0; !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+6157, __ccgo_ts+104, int32(4256), uintptr(unsafe.Pointer(&__func__38)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0) /* automaton 0 exists */
			stlist = automaton_findid(tls, i)
			if v2 = stlist != libc.UintptrFromInt32(0); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+6144, __ccgo_ts+104, int32(4258), uintptr(unsafe.Pointer(&__func__38)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0) /* automaton should be found */
			if libc.Xstrlen(tls, stlist+8) > uint64(0) {
				v4 = stlist + 8
			} else {
				v4 = __ccgo_ts + 6162
			}
			libc.Xfprintf(tls, log, __ccgo_ts+6174, libc.VaList(bp+160, v4))
			//??? dump state decision table
		} /* if */
		if v2 = (*symbol)(unsafe.Pointer(sym)).Frefer != libc.UintptrFromInt32(0); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+5771, __ccgo_ts+104, int32(4262), uintptr(unsafe.Pointer(&__func__38)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		i = 0
		for {
			if !(i < (*symbol)(unsafe.Pointer(sym)).Fnumrefers) {
				break
			}
			v4 = *(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(sym)).Frefer + uintptr(i)*8))
			ref = v4
			if v4 != libc.UintptrFromInt32(0) {
				libc.Xfprintf(tls, log, __ccgo_ts+5788, libc.VaList(bp+160, xmlencode(tls, bp, unsafe.Pointer(funcdisplayname(tls, bp, ref+16)))))
			}
			goto _31
		_31:
			;
			i = i + 1
		}
		/* print all symbols that are required for this function to compile */
		ref = (*symbol)(unsafe.Pointer(root)).Fnext
		for {
			if !(ref != libc.UintptrFromInt32(0)) {
				break
			}
			if ref == sym {
				goto _33
			}
			i = 0
			for {
				if !(i < (*symbol)(unsafe.Pointer(ref)).Fnumrefers) {
					break
				}
				if *(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(ref)).Frefer + uintptr(i)*8)) == sym {
					libc.Xfprintf(tls, log, __ccgo_ts+6201, libc.VaList(bp+160, xmlencode(tls, bp, unsafe.Pointer(funcdisplayname(tls, bp, ref+16)))))
				}
				goto _34
			_34:
				;
				i = i + 1
			}
			goto _33
		_33:
			;
			ref = (*symbol)(unsafe.Pointer(ref)).Fnext
		} /* for */
		/* print parameter list, with tag & const information, plus descriptions */
		if v2 = *(*uintptr)(unsafe.Pointer(sym + 120)) != libc.UintptrFromInt32(0); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+4773, __ccgo_ts+104, int32(4275), uintptr(unsafe.Pointer(&__func__38)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		arg = 0
		for {
			if !(int32((*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160))).Fident) != 0) {
				break
			}
			outer_length = 0
			inner_length = 0
			if int32((*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160))).Fident) == int32(iVARARGS) {
				libc.Xfprintf(tls, log, __ccgo_ts+6229, 0)
			} else {
				libc.Xfprintf(tls, log, __ccgo_ts+6252, libc.VaList(bp+160, *(*uintptr)(unsafe.Pointer(sym + 120))+uintptr(arg)*160))
			}
			/* print the tag name(s) for each parameter */
			if v2 = (*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160))).Fnumtags > 0; !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+6274, __ccgo_ts+104, int32(4285), uintptr(unsafe.Pointer(&__func__38)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if v2 = (*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160))).Ftags != libc.UintptrFromInt32(0); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+6306, __ccgo_ts+104, int32(4286), uintptr(unsafe.Pointer(&__func__38)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			paraminfo = libc.BoolInt32((*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160))).Fnumtags > int32(1) || *(*int32)(__ccgo_ptr((*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160))).Ftags)) != 0 || int32((*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160))).Fident) == int32(iREFERENCE) || int32((*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160))).Fident) == int32(iREFARRAY))
			if paraminfo != 0 {
				libc.Xfprintf(tls, log, __ccgo_ts+6339, 0)
			}
			if (*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160))).Fnumtags > int32(1) || *(*int32)(__ccgo_ptr((*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160))).Ftags)) != 0 {
				if v2 = paraminfo != 0; !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+6355, __ccgo_ts+104, int32(4293), uintptr(unsafe.Pointer(&__func__38)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if (*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160))).Fnumtags > int32(1) {
					libc.Xfprintf(tls, log, __ccgo_ts+6365, 0)
				}
				i = 0
				for {
					if !(i < (*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160))).Fnumtags) {
						break
					}
					if i > 0 {
						libc.Xfprintf(tls, log, __ccgo_ts+6368, 0)
					}
					tagsym = find_tag_byval(tls, *(*int32)(__ccgo_ptr((*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160))).Ftags + uintptr(i)*4)))
					if v2 = tagsym != libc.UintptrFromInt32(0); !v2 {
						libc.X__assert_fail(tls, __ccgo_ts+5629, __ccgo_ts+104, int32(4300), uintptr(unsafe.Pointer(&__func__38)))
					}
					_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
					libc.Xfprintf(tls, log, __ccgo_ts+6031, libc.VaList(bp+160, tagsym+8))
					goto _40
				_40:
					;
					i = i + 1
				} /* for */
				if (*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160))).Fnumtags > int32(1) {
					libc.Xfprintf(tls, log, __ccgo_ts+6370, 0)
				}
			} /* if */
			switch int32((*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160))).Fident) {
			case int32(iREFERENCE):
				libc.Xfprintf(tls, log, __ccgo_ts+6372, 0)
			case int32(iREFARRAY):
				libc.Xfprintf(tls, log, __ccgo_ts+3077, 0)
				dim1 = 0
				for {
					if !(dim1 < (*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160))).Fnumdim) {
						break
					}
					if *(*int32)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160 + 84 + uintptr(dim1)*4)) == 0 {
						libc.Xfprintf(tls, log, __ccgo_ts+6042, 0)
					} else {
						//??? find index tag
						libc.Xfprintf(tls, log, __ccgo_ts+6379, libc.VaList(bp+160, *(*int32)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 120)) + uintptr(arg)*160 + 84 + uintptr(dim1)*4))))
					} /* if */
					goto _42
				_42:
					;
					dim1 = dim1 + 1
				} /* for */
				break
			} /* switch */
			if paraminfo != 0 {
				libc.Xfprintf(tls, log, __ccgo_ts+6384, 0)
			}
			/* print the user description of the parameter (parse through
			 * sym->documentation)
			 */
			if (*symbol)(unsafe.Pointer(sym)).Fdocumentation != libc.UintptrFromInt32(0) && find_xmltag(tls, (*symbol)(unsafe.Pointer(sym)).Fdocumentation, __ccgo_ts+6399, __ccgo_ts+6405, *(*uintptr)(unsafe.Pointer(sym + 120))+uintptr(arg)*160, unsafe.Pointer(&outer_start), unsafe.Pointer(&outer_length), unsafe.Pointer(&inner_start), unsafe.Pointer(&inner_length)) != 0 {
				libc.Xfprintf(tls, log, __ccgo_ts+6410, libc.VaList(bp+160, inner_length, inner_start))
				/* delete from documentation string */
				tail = outer_start + uintptr(outer_length)
				libc.Xmemmove(tls, outer_start, tail, libc.Xstrlen(tls, tail)+uint64(1))
			} /* if */
			libc.Xfprintf(tls, log, __ccgo_ts+6420, 0)
			goto _36
		_36:
			;
			arg = arg + 1
		} /* for */
		if (*symbol)(unsafe.Pointer(sym)).Fdocumentation != libc.UintptrFromInt32(0) {
			libc.Xfprintf(tls, log, __ccgo_ts+5814, libc.VaList(bp+160, (*symbol)(unsafe.Pointer(sym)).Fdocumentation))
		}
		libc.Xfprintf(tls, log, __ccgo_ts+5821, 0)
		goto _20
	_20:
		;
		sym = (*symbol)(unsafe.Pointer(sym)).Fnext
	} /* for */
	libc.Xfprintf(tls, log, __ccgo_ts+6433, 0)
	libc.Xfprintf(tls, log, __ccgo_ts+6447, 0)
}

var __func__38 = [12]int8{'m', 'a', 'k', 'e', '_', 'r', 'e', 'p', 'o', 'r', 't'}

// C documentation
//
//	/* Every symbol has a referrer list, that contains the functions that use
//	 * the symbol. Now, if function "apple" is accessed by functions "banana" and
//	 * "citron", but neither function "banana" nor "citron" are used by anyone
//	 * else, then, by inference, function "apple" is not used either.
//	 */
func reduce_referrers(tls *libc.TLS, root uintptr) {
	var i, restart int32
	var ref, sym, v2 uintptr
	var v4 bool
	_, _, _, _, _, _ = i, ref, restart, sym, v2, v4
	for cond := true; cond; cond = restart > 0 {
		restart = 0
		sym = (*symbol)(unsafe.Pointer(root)).Fnext
		for {
			if !(sym != libc.UintptrFromInt32(0)) {
				break
			}
			if (*symbol)(unsafe.Pointer(sym)).Fparent != libc.UintptrFromInt32(0) {
				goto _1
			} /* hierarchical data type */
			if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN) && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uNATIVE) == 0 && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uPUBLIC) == 0 && libc.Xstrcmp(tls, sym+16, __ccgo_ts+4687) != 0 && libc.Xstrcmp(tls, sym+16, __ccgo_ts+4692) != 0 && count_referrers(tls, sym) == 0 {
				v2 = sym + 94
				*(*int16)(unsafe.Pointer(v2)) = int16(int32(*(*int16)(unsafe.Pointer(v2))) & ^(libc.Int32FromInt32(uREAD) | libc.Int32FromInt32(uWRITTEN))) /* erase usage bits if there is no referrer */
				/* find all symbols that are referred by this symbol */
				ref = (*symbol)(unsafe.Pointer(root)).Fnext
				for {
					if !(ref != libc.UintptrFromInt32(0)) {
						break
					}
					if (*symbol)(unsafe.Pointer(ref)).Fparent != libc.UintptrFromInt32(0) {
						goto _3
					} /* hierarchical data type */
					if v4 = (*symbol)(unsafe.Pointer(ref)).Frefer != libc.UintptrFromInt32(0); !v4 {
						libc.X__assert_fail(tls, __ccgo_ts+6455, __ccgo_ts+104, int32(4374), uintptr(unsafe.Pointer(&__func__39)))
					}
					_ = v4 || libc.Bool(libc.Int32FromInt32(0) != 0)
					i = 0
					for {
						if !(i < (*symbol)(unsafe.Pointer(ref)).Fnumrefers && *(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(ref)).Frefer + uintptr(i)*8)) != sym) {
							break
						}
						/* nothing */
						goto _5
					_5:
						;
						i = i + 1
					}
					if i < (*symbol)(unsafe.Pointer(ref)).Fnumrefers {
						if v4 = *(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(ref)).Frefer + uintptr(i)*8)) == sym; !v4 {
							libc.X__assert_fail(tls, __ccgo_ts+6472, __ccgo_ts+104, int32(4378), uintptr(unsafe.Pointer(&__func__39)))
						}
						_ = v4 || libc.Bool(libc.Int32FromInt32(0) != 0)
						*(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(ref)).Frefer + uintptr(i)*8)) = libc.UintptrFromInt32(0)
						restart = restart + 1
					} /* if */
					goto _3
				_3:
					;
					ref = (*symbol)(unsafe.Pointer(ref)).Fnext
				} /* for */
			} else {
				if (int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iVARIABLE) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iARRAY)) && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uPUBLIC) == 0 && (*symbol)(unsafe.Pointer(sym)).Fparent == libc.UintptrFromInt32(0) && count_referrers(tls, sym) == 0 {
					v2 = sym + 94
					*(*int16)(unsafe.Pointer(v2)) = int16(int32(*(*int16)(unsafe.Pointer(v2))) & ^(libc.Int32FromInt32(uREAD) | libc.Int32FromInt32(uWRITTEN))) /* erase usage bits if there is no referrer */
				}
			} /* if */
			goto _1
		_1:
			;
			sym = (*symbol)(unsafe.Pointer(sym)).Fnext
		} /* for */
		/* after removing a symbol, check whether more can be removed */
	}
}

var __func__39 = [17]int8{'r', 'e', 'd', 'u', 'c', 'e', '_', 'r', 'e', 'f', 'e', 'r', 'r', 'e', 'r', 's'}

// C documentation
//
//	/*  testsymbols - test for unused local or global variables
//	 *
//	 *  "Public" functions are excluded from the check, since these
//	 *  may be exported to other object modules.
//	 *  Labels are excluded from the check if the argument 'testlabs'
//	 *  is 0. Thus, labels are not tested until the end of the function.
//	 *  Constants may also be excluded (convenient for global constants).
//	 *
//	 *  When the nesting level drops below "level", the check stops.
//	 *
//	 *  The function returns whether there is an "entry" point for the file.
//	 *  This flag will only be 1 when browsing the global symbol table.
//	 */
func testsymbols(tls *libc.TLS, root uintptr, level int32, testlabs int32, testconst int32) (r int32) {
	bp := tls.Alloc(176)
	defer tls.Free(176)
	var entry int32
	var sym uintptr
	var _ /* symname at bp+0 */ [142]int8
	_, _ = entry, sym
	entry = FALSE
	sym = (*symbol)(unsafe.Pointer(root)).Fnext
	for sym != libc.UintptrFromInt32(0) && get_actual_compound(tls, sym) >= level {
		switch int32((*symbol)(unsafe.Pointer(sym)).Fident) {
		case iLABEL:
			if testlabs != 0 {
				if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uDEFINE) == 0 {
					error1(tls, int32(19), libc.VaList(bp+152, sym+16)) /* not a label: ... */
				} else {
					if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uREAD) == 0 {
						errorset(tls, int32(sSETFILE), (*symbol)(unsafe.Pointer(sym)).Ffnumber)
						errorset(tls, int32(sSETLINE), (*symbol)(unsafe.Pointer(sym)).Flnumber)
						error1(tls, int32(203), libc.VaList(bp+152, sym+16)) /* symbol isn't used: ... */
					}
				} /* if */
			} /* if */
		case int32(iFUNCTN):
			if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&(libc.Int32FromInt32(uDEFINE)|libc.Int32FromInt32(uREAD)|libc.Int32FromInt32(uNATIVE)|libc.Int32FromInt32(uSTOCK)) == int32(uDEFINE) {
				funcdisplayname(tls, bp, sym+16)
				if libc.Xstrlen(tls, bp) > uint64(0) {
					errorset(tls, int32(sSETFILE), (*symbol)(unsafe.Pointer(sym)).Ffnumber)
					errorset(tls, int32(sSETLINE), (*symbol)(unsafe.Pointer(sym)).Flnumber)
					error1(tls, int32(203), libc.VaList(bp+152, bp)) /* symbol isn't used ... (and not native/stock) */
				} /* if */
			} /* if */
			if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uPUBLIC) != 0 || libc.Xstrcmp(tls, sym+16, __ccgo_ts+4687) == 0 {
				entry = int32(TRUE)
			} /* there is an entry point */
			/* also mark the function to the debug information */
			if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uREAD) != 0 && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uNATIVE) == 0 {
				insert_dbgsymbol(tls, sym)
			}
		case int32(iCONSTEXPR):
			if testconst != 0 && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uREAD) == 0 {
				errorset(tls, int32(sSETFILE), (*symbol)(unsafe.Pointer(sym)).Ffnumber)
				errorset(tls, int32(sSETLINE), (*symbol)(unsafe.Pointer(sym)).Flnumber)
				error1(tls, int32(203), libc.VaList(bp+152, sym+16)) /* symbol isn't used: ... */
			} /* if */
		default:
			/* a variable */
			if (*symbol)(unsafe.Pointer(sym)).Fparent != libc.UintptrFromInt32(0) {
				break
			} /* hierarchical data type */
			if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&(libc.Int32FromInt32(uWRITTEN)|libc.Int32FromInt32(uREAD)|libc.Int32FromInt32(uSTOCK)) == 0 {
				errorset(tls, int32(sSETFILE), (*symbol)(unsafe.Pointer(sym)).Ffnumber)
				errorset(tls, int32(sSETLINE), (*symbol)(unsafe.Pointer(sym)).Flnumber)
				error1(tls, int32(203), libc.VaList(bp+152, sym+16, (*symbol)(unsafe.Pointer(sym)).Flnumber)) /* symbol isn't used (and not stock) */
			} else {
				if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&(libc.Int32FromInt32(uREAD)|libc.Int32FromInt32(uSTOCK)|libc.Int32FromInt32(uPUBLIC)) == 0 {
					errorset(tls, int32(sSETFILE), (*symbol)(unsafe.Pointer(sym)).Ffnumber)
					errorset(tls, int32(sSETLINE), (*symbol)(unsafe.Pointer(sym)).Flnumber)
					error1(tls, int32(204), libc.VaList(bp+152, sym+16)) /* value assigned to symbol is never used */
				}
			} /* if */
			/* also mark the variable (local or global) to the debug information */
			if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&(libc.Int32FromInt32(uWRITTEN)|libc.Int32FromInt32(uREAD)) != 0 && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uNATIVE) == 0 {
				insert_dbgsymbol(tls, sym)
			}
		} /* if */
		sym = (*symbol)(unsafe.Pointer(sym)).Fnext
	} /* while */
	errorset(tls, int32(sEXPRRELEASE), 0) /* clear error data */
	errorset(tls, sRESET, 0)
	return entry
}

func calc_array_datasize(tls *libc.TLS, sym uintptr, offset unsafe.Pointer) (r cell) {
	var length, sublength cell
	var v1 bool
	_, _, _ = length, sublength, v1
	if v1 = sym != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+104, int32(4484), uintptr(unsafe.Pointer(&__func__40)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iARRAY) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFARRAY); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+6491, __ccgo_ts+104, int32(4485), uintptr(unsafe.Pointer(&__func__40)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	length = (*(*struct {
		Flength cell
		Flevel  int16
	})(unsafe.Pointer(sym + 120))).Flength
	if int32((*(*struct {
		Flength cell
		Flevel  int16
	})(unsafe.Pointer(sym + 120))).Flevel) > 0 {
		sublength = calc_array_datasize(tls, finddepend(tls, sym), offset)
		if offset != nil {
			*(*cell)(offset) = libc.Int32FromUint64(libc.Uint64FromInt32(length) * (libc.Uint64FromInt32(*(*cell)(offset)) + uint64(4)))
		}
		if sublength > 0 {
			length = length * (length * sublength)
		} else {
			length = 0
		}
	} else {
		if offset != nil {
			*(*cell)(offset) = 0
		}
	} /* if */
	return length
}

var __func__40 = [20]int8{'c', 'a', 'l', 'c', '_', 'a', 'r', 'r', 'a', 'y', '_', 'd', 'a', 't', 'a', 's', 'i', 'z', 'e'}

func destructsymbols(tls *libc.TLS, root uintptr, level int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var elements, offset cell
	var opsym, sym, v1 uintptr
	var savepri int32
	var v2 bool
	var _ /* symbolname at bp+0 */ [16]int8
	_, _, _, _, _, _, _ = elements, offset, opsym, savepri, sym, v1, v2
	offset = 0
	savepri = FALSE
	sym = (*symbol)(unsafe.Pointer(root)).Fnext
	for sym != libc.UintptrFromInt32(0) && (*symbol)(unsafe.Pointer(sym)).Fcompound >= level {
		if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iVARIABLE) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iARRAY) {
			/* check that the '~' operator is defined for this tag */
			operator_symname(tls, bp, __ccgo_ts+6535, (*symbol)(unsafe.Pointer(sym)).Ftag, 0, int32(1), 0)
			v1 = findglb(tls, bp)
			opsym = v1
			if v1 != libc.UintptrFromInt32(0) {
				/* save PRI, in case of a return statment */
				if !(savepri != 0) {
					pushreg(tls, int32(sPRI)) /* right-hand operand is in PRI */
					savepri = int32(TRUE)
				} /* if */
				/* if the variable is an array, get the number of elements */
				if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iARRAY) {
					elements = calc_array_datasize(tls, sym, unsafe.Pointer(&offset))
					/* "elements" can be zero when the variable is declared like
					 *    new mytag: myvar[2][] = { {1, 2}, {3, 4} }
					 * one should declare all dimensions!
					 */
					if elements == 0 {
						error1(tls, int32(46), libc.VaList(bp+24, sym+16))
					} /* array size is unknown */
				} else {
					elements = int32(1)
					offset = 0
				} /* if */
				pushval(tls, elements)
				/* call the '~' operator */
				address(tls, sym, int32(sPRI))
				addconst(tls, offset) /* add offset to array data to the address */
				pushreg(tls, int32(sPRI))
				pushval(tls, libc.Int32FromUint64(libc.Uint64FromInt32(2)*libc.Uint64FromInt64(4))) /* 2 parameters */
				if v2 = int32((*symbol)(unsafe.Pointer(opsym)).Fident) == int32(iFUNCTN); !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+6537, __ccgo_ts+104, int32(4539), uintptr(unsafe.Pointer(&__func__41)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				ffcall(tls, opsym, libc.UintptrFromInt32(0), int32(1))
				if sc_status != int32(statSKIP) {
					markusage(tls, opsym, int32(uREAD))
				} /* do not mark as "used" when this call itself is skipped */
				if int32((*symbol)(unsafe.Pointer(opsym)).Fusage)&int32(uNATIVE) != 0 && *(*uintptr)(unsafe.Pointer(opsym + 112)) != libc.UintptrFromInt32(0) {
					*(*cell)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(opsym + 112)) + 72)) += int32(1)
				} /* increment "usage count" of the library */
			} /* if */
		} /* if */
		sym = (*symbol)(unsafe.Pointer(sym)).Fnext
	} /* while */
	/* restore PRI, if it was saved */
	if savepri != 0 {
		popreg(tls, int32(sPRI))
	}
}

var __func__41 = [16]int8{'d', 'e', 's', 't', 'r', 'u', 'c', 't', 's', 'y', 'm', 'b', 'o', 'l', 's'}

func insert_constval(tls *libc.TLS, prev unsafe.Pointer, next uintptr, name uintptr, val cell, index int16) (r uintptr) {
	var cur, v1 uintptr
	var v2 bool
	_, _, _ = cur, v1, v2
	v1 = libc.Xmalloc(tls, uint64(80))
	cur = v1
	if v1 == libc.UintptrFromInt32(0) {
		error1(tls, int32(103), 0)
	} /* insufficient memory (fatal error) */
	libc.Xmemset(tls, cur, 0, uint64(80))
	if name != libc.UintptrFromInt32(0) {
		if v2 = libc.Xstrlen(tls, name) <= uint64(sNAMEMAX); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+6559, __ccgo_ts+104, int32(4563), uintptr(unsafe.Pointer(&__func__42)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		libc.Xstrcpy(tls, cur+8, name)
	} /* if */
	(*constvalue)(unsafe.Pointer(cur)).Fvalue = val
	(*constvalue)(unsafe.Pointer(cur)).Findex = index
	(*constvalue)(unsafe.Pointer(cur)).Fnext = next
	*(*uintptr)(prev) = cur
	return cur
}

var __func__42 = [16]int8{'i', 'n', 's', 'e', 'r', 't', '_', 'c', 'o', 'n', 's', 't', 'v', 'a', 'l'}

func append_constval__ccgo_gp(tls *libc.TLS, table unsafe.Pointer, name uintptr, val cell, index int16) (r uintptr) {
	var cur uintptr
	var prev unsafe.Pointer
	_, _ = cur, prev
	/* find the end of the constant table */
	prev = table
	cur = *(*uintptr)(table)
	for {
		if !(cur != libc.UintptrFromInt32(0)) {
			break
		}
		/* nothing */
		goto _1
	_1:
		;
		prev = unsafe.Pointer(cur)
		cur = (*constvalue)(unsafe.Pointer(cur)).Fnext
	}
	return insert_constval(tls, prev, libc.UintptrFromInt32(0), name, val, index)
}

func append_constval(tls *libc.TLS, table uintptr, name uintptr, val cell, index int16) uintptr {
	return append_constval__ccgo_gp(tls, unsafe.Pointer(table), name, val, index)
}

func find_constval(tls *libc.TLS, table uintptr, name uintptr, index int16) (r uintptr) {
	var ptr uintptr
	_ = ptr
	ptr = (*constvalue)(unsafe.Pointer(table)).Fnext
	for ptr != libc.UintptrFromInt32(0) {
		if libc.Xstrcmp(tls, name, ptr+8) == 0 && int32((*constvalue)(unsafe.Pointer(ptr)).Findex) == int32(index) {
			return ptr
		}
		ptr = (*constvalue)(unsafe.Pointer(ptr)).Fnext
	} /* while */
	return libc.UintptrFromInt32(0)
}

func find_constval_byval(tls *libc.TLS, table uintptr, val cell) (r uintptr) {
	var ptr uintptr
	_ = ptr
	ptr = (*constvalue)(unsafe.Pointer(table)).Fnext
	for ptr != libc.UintptrFromInt32(0) {
		if (*constvalue)(unsafe.Pointer(ptr)).Fvalue == val {
			return ptr
		}
		ptr = (*constvalue)(unsafe.Pointer(ptr)).Fnext
	} /* while */
	return libc.UintptrFromInt32(0)
}

func delete_consttable(tls *libc.TLS, table uintptr) {
	var cur, next uintptr
	_, _ = cur, next
	cur = (*constvalue)(unsafe.Pointer(table)).Fnext
	for cur != libc.UintptrFromInt32(0) {
		next = (*constvalue)(unsafe.Pointer(cur)).Fnext
		libc.Xfree(tls, cur)
		cur = next
	} /* while */
	libc.Xmemset(tls, table, 0, uint64(80))
}

// C documentation
//
//	/*  add_constant
//	 *
//	 *  Adds a symbol to the #define symbol table. Returns NULL on failure.
//	 */
func add_constant(tls *libc.TLS, name uintptr, val cell, vclass int32, tag int32) (r uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var sym, v2 uintptr
	var v1 bool
	_, _, _ = sym, v1, v2
	/* Test whether a global or local symbol with the same name exists. Since
	 * constants are stored in the symbols table, this also finds previously
	 * defind constants. */
	sym = findglb(tls, name)
	if !(sym != 0) {
		sym = findloc(tls, name)
	}
	if sym != 0 {
		/* silently ignore redefinitions of constants with the same value */
		if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iCONSTEXPR) {
			if (*symbol)(unsafe.Pointer(sym)).Faddr != val {
				error1(tls, int32(201), libc.VaList(bp+8, name))
			} /* redefinition of constant (different value) */
		} else {
			error1(tls, int32(21), libc.VaList(bp+8, name)) /* symbol already defined */
			return libc.UintptrFromInt32(0)
		} /* if */
		return sym
	} /* if */
	/* constant doesn't exist yet, an entry must be created */
	sym = addsym(tls, name, val, int32(iCONSTEXPR), vclass, tag, int32(uDEFINE))
	if v1 = sym != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+104, int32(4666), uintptr(unsafe.Pointer(&__func__43)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* fatal error 103 must be given on error */
	if sc_status == int32(statIDLE) {
		v2 = sym + 94
		*(*int16)(unsafe.Pointer(v2)) = int16(int32(*(*int16)(unsafe.Pointer(v2))) | libc.Int32FromInt32(uPREDEF))
	}
	return sym
}

var __func__43 = [13]int8{'a', 'd', 'd', '_', 'c', 'o', 'n', 's', 't', 'a', 'n', 't'}

// C documentation
//
//	/*  statement           - The Statement Parser
//	 *
//	 *  This routine is called whenever the parser needs to know what statement
//	 *  it encounters (i.e. whenever program syntax requires a statement).
//	 */
func statement(tls *libc.TLS, lastindent unsafe.Pointer, allow_decl int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var tok int32
	var _ /* st at bp+8 */ uintptr
	var _ /* val at bp+0 */ cell
	_ = tok
	if !(freading != 0) {
		error1(tls, int32(36), 0) /* empty statement */
		return
	} /* if */
	errorset(tls, sRESET, 0)
	tok = lex(tls, bp, bp+8)
	if tok != int32('{') {
		insert_dbgline(tls, fline)
		setline(tls, int32(TRUE))
	} /* if */
	/* lex() has set stmtindent */
	if lastindent != nil && tok != int32(tLABEL) {
		if *(*int32)(lastindent) >= 0 && *(*int32)(lastindent) != stmtindent && !(indent_nowarn != 0) && sc_tabsize > 0 {
			error1(tls, int32(217), 0)
		} /* loose indentation */
		*(*int32)(lastindent) = stmtindent
		indent_nowarn = FALSE /* if warning was blocked, re-enable it */
	} /* if */
	switch tok {
	case 0:
		/* nothing */
	case int32(tNEW):
		if allow_decl != 0 {
			declloc(tls, FALSE)
			lastst = int32(tNEW)
		} else {
			error1(tls, int32(3), 0) /* declaration only valid in a block */
		} /* if */
	case int32(tSTATIC):
		if allow_decl != 0 {
			declloc(tls, int32(TRUE))
			lastst = int32(tNEW)
		} else {
			error1(tls, int32(3), 0) /* declaration only valid in a block */
		} /* if */
	case int32('{'):
		tok = fline
		if !(matchtoken(tls, int32('}')) != 0) { /* {} is the empty statement */
			compound(tls, libc.BoolInt32(tok == fline))
		} else {
			lastst = int32(tEMPTYBLOCK)
		}
		/* lastst (for "last statement") does not change
		   you're not my father, don't tell me what to do */
	case int32(';'):
		error1(tls, int32(36), 0) /* empty statement */
	case int32(tIF):
		lastst = doif(tls)
	case int32(tWHILE):
		dowhile(tls)
		lastst = int32(tWHILE)
	case int32(tDO):
		dodo(tls)
		lastst = int32(tDO)
	case int32(tFOR):
		dofor(tls)
		lastst = int32(tFOR)
	case int32(tSWITCH):
		doswitch(tls)
		lastst = int32(tSWITCH)
	case int32(tCASE):
		fallthrough
	case int32(tDEFAULT):
		error1(tls, int32(14), 0) /* not in switch */
	case int32(tGOTO):
		dogoto(tls)
		lastst = int32(tGOTO)
	case int32(tLABEL):
		dolabel(tls)
		lastst = int32(tLABEL)
	case int32(tRETURN):
		doreturn(tls)
		lastst = int32(tRETURN)
	case int32(tBREAK):
		dobreak(tls)
		lastst = int32(tBREAK)
	case int32(tCONTINUE):
		docont(tls)
		lastst = int32(tCONTINUE)
	case int32(tEXIT):
		doexit(tls)
		lastst = int32(tEXIT)
	case int32(tASSERT):
		doassert(tls)
		lastst = int32(tASSERT)
	case int32(tSLEEP):
		dosleep(tls)
		lastst = int32(tSLEEP)
	case int32(tSTATE):
		dostate(tls)
		lastst = int32(tSTATE)
	case int32(tCONST):
		decl_const(tls, int32(sLOCAL))
	case int32(tENUM):
		decl_enum(tls, int32(sLOCAL))
	default: /* non-empty expression */
		sc_allowproccall = optproccall
		lexpush(tls) /* analyze token later */
		doexpr(tls, int32(TRUE), int32(TRUE), int32(TRUE), int32(TRUE), libc.UintptrFromInt32(0), libc.UintptrFromInt32(0), FALSE)
		needtoken(tls, int32(tTERM))
		lastst = int32(tEXPR)
		sc_allowproccall = FALSE
	} /* switch */
}

func compound(tls *libc.TLS, stmt_sameline int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var block_start, count_stmt, i, indent int32
	var p uintptr
	var save_decl cell
	var v1 bool
	_, _, _, _, _, _, _ = block_start, count_stmt, i, indent, p, save_decl, v1
	indent = -int32(1)
	save_decl = declared
	count_stmt = 0
	block_start = fline /* save line where the compound block started */
	/* if there is more text on this line, we should adjust the statement indent */
	if stmt_sameline != 0 {
		p = lptr
		/* go back to the opening brace */
		for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(p))) != int32('{') {
			if v1 = p > uintptr(unsafe.Pointer(&pline)); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+6582, __ccgo_ts+104, int32(4822), uintptr(unsafe.Pointer(&__func__44)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			p = p - 1
		} /* while */
		if v1 = libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(p))) == int32('{'); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+6590, __ccgo_ts+104, int32(4825), uintptr(unsafe.Pointer(&__func__44)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* it should be found */
		/* go forward, skipping white-space */
		p = p + 1
		for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(p))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(p))) != int32('\000') {
			p = p + 1
		}
		if v1 = libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(p))) != int32('\000'); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+6598, __ccgo_ts+104, int32(4830), uintptr(unsafe.Pointer(&__func__44)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* a token should be found */
		stmtindent = 0
		i = 0
		for {
			if !(i < int32(int64(p)-__predefined_ptrdiff_t(uintptr(unsafe.Pointer(&pline))))) {
				break
			}
			if libc.Int32FromUint8(pline[i]) == int32('\t') && sc_tabsize > 0 {
				stmtindent = stmtindent + (sc_tabsize - (stmtindent+sc_tabsize)%sc_tabsize)
			} else {
				stmtindent = stmtindent + 1
			}
			goto _4
		_4:
			;
			i = i + 1
		}
	} /* if */
	nestlevel = nestlevel + int32(1)       /* increase compound statement level */
	for matchtoken(tls, int32('}')) == 0 { /* repeat until compound statement is closed */
		if !(freading != 0) {
			error1(tls, int32(30), libc.VaList(bp+8, block_start)) /* compound block not closed at end of file */
			break
		} else {
			if count_stmt > 0 && (lastst == int32(tRETURN) || lastst == int32(tBREAK) || lastst == int32(tCONTINUE)) {
				error1(tls, int32(225), 0)
			} /* unreachable code */
			statement(tls, unsafe.Pointer(&indent), int32(TRUE)) /* do a statement */
			count_stmt = count_stmt + 1
		} /* if */
	} /* while */
	if lastst != int32(tRETURN) {
		destructsymbols(tls, uintptr(unsafe.Pointer(&loctab)), nestlevel)
	}
	if lastst != int32(tRETURN) && lastst != int32(tGOTO) {
		modstk(tls, libc.Int32FromUint64(libc.Uint64FromInt32(declared-save_decl)*uint64(4)))
	} /* delete local variable space */
	testsymbols(tls, uintptr(unsafe.Pointer(&loctab)), nestlevel, FALSE, int32(TRUE)) /* look for unused block locals */
	declared = save_decl
	delete_symbols(tls, uintptr(unsafe.Pointer(&loctab)), nestlevel, FALSE, int32(TRUE)) /* erase local symbols, but
	 * retain block local labels
	 * (within the function) */
	nestlevel = nestlevel - int32(1) /* decrease compound statement level */
}

var __func__44 = [9]int8{'c', 'o', 'm', 'p', 'o', 'u', 'n', 'd'}

// C documentation
//
//	/*  doexpr
//	 *
//	 *  Global references: stgidx   (referred to only)
//	 */
func doexpr(tls *libc.TLS, comma int32, chkeffect int32, allowarray int32, mark_endexpr int32, tag uintptr, symptr uintptr, chkfuncresult int32) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var ident, index, localstaging int32
	var v1 bool
	var _ /* val at bp+0 */ cell
	_, _, _, _ = ident, index, localstaging, v1
	localstaging = FALSE
	if !(staging != 0) {
		stgset(tls, int32(TRUE)) /* start stage-buffering */
		localstaging = int32(TRUE)
		if v1 = stgidx == 0; !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+3380, __ccgo_ts+104, int32(4877), uintptr(unsafe.Pointer(&__func__45)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	} /* if */
	index = stgidx
	errorset(tls, int32(sEXPRMARK), 0)
	for cond := true; cond; cond = comma != 0 && matchtoken(tls, int32(',')) != 0 {
		/* on second round through, mark the end of the previous expression */
		if index != stgidx {
			markexpr(tls, int32(sEXPR), libc.UintptrFromInt32(0), 0)
		}
		sideeffect = FALSE
		ident = expression(tls, bp, tag, symptr, chkfuncresult)
		if !(allowarray != 0) && (ident == int32(iARRAY) || ident == int32(iREFARRAY)) {
			error1(tls, int32(33), libc.VaList(bp+16, __ccgo_ts+6607))
		} /* array must be indexed */
		if chkeffect != 0 && !(sideeffect != 0) {
			error1(tls, int32(215), 0)
		} /* expression has no effect */
		sc_allowproccall = FALSE /* cannot use "procedure call" syntax anymore */
	} /* more? */
	if mark_endexpr != 0 {
		markexpr(tls, int32(sEXPR), libc.UintptrFromInt32(0), 0)
	} /* optionally, mark the end of the expression */
	errorset(tls, int32(sEXPRRELEASE), 0)
	if localstaging != 0 {
		stgout(tls, index)
		stgset(tls, FALSE) /* stop staging */
	} /* if */
	return ident
}

var __func__45 = [7]int8{'d', 'o', 'e', 'x', 'p', 'r'}

// C documentation
//
//	/*  constexpr
//	 */
func constexpr(tls *libc.TLS, val uintptr, tag uintptr, symptr uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var ident int32
	var _ /* cidx at bp+4 */ cell
	var _ /* index at bp+0 */ int32
	_ = ident
	stgset(tls, int32(TRUE)) /* start stage-buffering */
	stgget(tls, bp, bp+4)    /* mark position in code generator */
	errorset(tls, int32(sEXPRMARK), 0)
	ident = expression(tls, val, tag, symptr, FALSE)
	stgdel(tls, *(*int32)(__ccgo_ptr(bp)), *(*cell)(__ccgo_ptr(bp + 4))) /* scratch generated code */
	stgset(tls, FALSE)                                                   /* stop stage-buffering */
	if ident != int32(iCONSTEXPR) {
		error1(tls, int32(8), 0) /* must be constant expression */
		if val != libc.UintptrFromInt32(0) {
			*(*cell)(__ccgo_ptr(val)) = 0
		}
		if tag != libc.UintptrFromInt32(0) {
			*(*int32)(__ccgo_ptr(tag)) = 0
		}
		if symptr != libc.UintptrFromInt32(0) {
			*(*uintptr)(__ccgo_ptr(symptr)) = libc.UintptrFromInt32(0)
		}
	} /* if */
	errorset(tls, int32(sEXPRRELEASE), 0)
	return libc.BoolInt32(ident == int32(iCONSTEXPR))
}

// C documentation
//
//	/*  test
//	 *
//	 *  In the case a "simple assignment" operator ("=") is used within a test,
//	 *  the warning "possibly unintended assignment" is displayed. This routine
//	 *  sets the global variable "sc_intest" to true, it is restored upon termination.
//	 *  In the case the assignment was intended, use parantheses around the
//	 *  expression to avoid the warning; primary() sets "sc_intest" to 0.
//	 *
//	 *  Global references: sc_intest (altered, but restored upon termination)
//	 */
func test(tls *libc.TLS, label int32, parens int32, invert int32) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var ident, localstaging, tok int32
	var ptr, v2 uintptr
	var s_ stkitem
	var v1 bool
	var _ /* cidx at bp+20 */ cell
	var _ /* constval at bp+28 */ cell
	var _ /* index at bp+16 */ int32
	var _ /* sym at bp+32 */ uintptr
	var _ /* tag at bp+24 */ int32
	_, _, _, _, _, _, _ = ident, localstaging, ptr, s_, tok, v1, v2
	localstaging = FALSE
	if !(staging != 0) {
		stgset(tls, int32(TRUE)) /* start staging */
		localstaging = int32(TRUE)
		stgget(tls, bp+16, bp+20) /* should start at zero if started locally */
		if v1 = *(*int32)(__ccgo_ptr(bp + 16)) == 0; !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+6617, __ccgo_ts+104, int32(4953), uintptr(unsafe.Pointer(&__func__46)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	} /* if */
	*(*int32)(unsafe.Pointer(&s_)) = int32(sc_intest)
	pushstk(tls, s_)
	sc_intest = int16(TRUE)
	if parens != 0 {
		needtoken(tls, int32('('))
	}
	for cond := true; cond; cond = tok != 0 {
		stgget(tls, bp+16, bp+20) /* mark position (of last expression) in
		 * code generator */
		ident = expression(tls, bp+28, bp+24, bp+32, int32(TRUE))
		tok = matchtoken(tls, int32(','))
		if tok != 0 {
			markexpr(tls, int32(sEXPR), libc.UintptrFromInt32(0), 0)
		}
	} /* do */
	if parens != 0 {
		needtoken(tls, int32(')'))
	}
	if ident == int32(iARRAY) || ident == int32(iREFARRAY) {
		if *(*uintptr)(__ccgo_ptr(bp + 32)) != libc.UintptrFromInt32(0) {
			v2 = *(*uintptr)(__ccgo_ptr(bp + 32)) + 16
		} else {
			v2 = __ccgo_ts + 6607
		}
		ptr = v2
		error1(tls, int32(33), libc.VaList(bp+48, ptr)) /* array must be indexed */
	} /* if */
	if ident == int32(iCONSTEXPR) { /* constant expression */
		*(*stkitem)(unsafe.Pointer(bp)) = popstk(tls)
		sc_intest = int16(*(*int32)(unsafe.Pointer(bp))) /* restore stack */
		stgdel(tls, *(*int32)(__ccgo_ptr(bp + 16)), *(*cell)(__ccgo_ptr(bp + 20)))
		if *(*cell)(__ccgo_ptr(bp + 28)) != 0 { /* code always executed */
			error1(tls, int32(206), 0) /* redundant test: always non-zero */
		} else {
			error1(tls, int32(205), 0) /* redundant code: never executed */
			jumplabel(tls, label)
		} /* if */
		if localstaging != 0 {
			stgout(tls, 0)     /* write "jumplabel" code */
			stgset(tls, FALSE) /* stop staging */
		} /* if */
		return
	} /* if */
	if *(*int32)(__ccgo_ptr(bp + 24)) != 0 && *(*int32)(__ccgo_ptr(bp + 24)) != pc_addtag(tls, __ccgo_ts+2894) {
		if check_userop(tls, __ccgo_fp(lneg), *(*int32)(__ccgo_ptr(bp + 24)), 0, int32(1), libc.UintptrFromInt32(0), bp+24) != 0 {
			invert = libc.BoolInt32(!(invert != 0))
		}
	} /* user-defined ! operator inverted result */
	if invert != 0 {
		jmp_ne0(tls, label)
	} else {
		jmp_eq0(tls, label)
	} /* jump to label if false (equal to 0) */
	markexpr(tls, int32(sEXPR), libc.UintptrFromInt32(0), 0) /* end expression (give optimizer a chance) */
	*(*stkitem)(unsafe.Pointer(bp + 8)) = popstk(tls)
	sc_intest = int16(*(*int32)(unsafe.Pointer(bp + 8))) /* double typecast to avoid warning with Microsoft C */
	if localstaging != 0 {
		stgout(tls, 0) /* output queue from the very beginning (see
		 * assert() when localstaging is set to TRUE) */
		stgset(tls, FALSE) /* stop staging */
	} /* if */
}

var __func__46 = [5]int8{'t', 'e', 's', 't'}

func doif(tls *libc.TLS) (r int32) {
	var flab1, flab2, ifindent, lastst_true int32
	_, _, _, _ = flab1, flab2, ifindent, lastst_true
	ifindent = stmtindent                   /* save the indent of the "if" instruction */
	flab1 = getlabel(tls)                   /* get label number for false branch */
	test(tls, flab1, int32(TRUE), FALSE)    /* get expression, branch to flab1 if false */
	statement(tls, nil, FALSE)              /* if true, do a statement */
	if matchtoken(tls, int32(tELSE)) == 0 { /* if...else ? */
		setlabel(tls, flab1) /* no, simple if..., print false label */
	} else {
		lastst_true = lastst
		/* to avoid the "dangling else" error, we want a warning if the "else"
		 * has a lower indent than the matching "if" */
		if stmtindent < ifindent && sc_tabsize > 0 {
			error1(tls, int32(217), 0)
		} /* loose indentation */
		flab2 = getlabel(tls)
		if lastst != int32(tRETURN) && lastst != int32(tGOTO) {
			jumplabel(tls, flab2)
		}
		setlabel(tls, flab1)       /* print false label */
		statement(tls, nil, FALSE) /* do "else" clause */
		setlabel(tls, flab2)       /* print true label */
		/* if both the "true" branch and the "false" branch ended with the same
		 * kind of statement, set the last statement id to that kind, rather than
		 * to the generic tIF; this allows for better "unreachable code" checking
		 */
		if lastst == lastst_true {
			return lastst
		}
	} /* endif */
	return int32(tIF)
}

func dowhile(tls *libc.TLS) {
	var wq [4]int32
	_ = wq                             /* allocate local queue */
	addwhile(tls, unsafe.Pointer(&wq)) /* add entry to queue for "break" */
	setlabel(tls, wq[int32(wqLOOP)])   /* loop label */
	/* The debugger uses the "line" opcode to be able to "break" out of
	 * a loop. To make sure that each loop has a line opcode, even for the
	 * tiniest loop, set it below the top of the loop
	 */
	setline(tls, int32(TRUE))
	test(tls, wq[int32(wqEXIT)], int32(TRUE), FALSE) /* branch to wq[wqEXIT] if false */
	statement(tls, nil, FALSE)                       /* if so, do a statement */
	jumplabel(tls, wq[int32(wqLOOP)])                /* and loop to "while" start */
	setlabel(tls, wq[int32(wqEXIT)])                 /* exit label */
	delwhile(tls)                                    /* delete queue entry */
}

// C documentation
//
//	/*
//	 *  Note that "continue" will in this case not jump to the top of the loop, but
//	 *  to the end: just before the TRUE-or-FALSE testing code.
//	 */
func dodo(tls *libc.TLS) {
	var top int32
	var wq [4]int32
	_, _ = top, wq
	addwhile(tls, unsafe.Pointer(&wq)) /* see "dowhile" for more info */
	top = getlabel(tls)                /* make a label first */
	setlabel(tls, top)                 /* loop label */
	statement(tls, nil, FALSE)
	needtoken(tls, int32(tWHILE))
	setlabel(tls, wq[int32(wqLOOP)]) /* "continue" always jumps to WQLOOP. */
	setline(tls, int32(TRUE))
	test(tls, wq[int32(wqEXIT)], int32(TRUE), FALSE)
	jumplabel(tls, top)
	setlabel(tls, wq[int32(wqEXIT)])
	delwhile(tls)
	needtoken(tls, int32(tTERM))
}

func dofor(tls *libc.TLS) {
	var index, save_nestlevel, skiplab int32
	var ptr uintptr
	var save_decl cell
	var wq [4]int32
	var v1 bool
	_, _, _, _, _, _, _ = index, ptr, save_decl, save_nestlevel, skiplab, wq, v1
	save_decl = declared
	save_nestlevel = nestlevel
	addwhile(tls, unsafe.Pointer(&wq))
	skiplab = getlabel(tls)
	needtoken(tls, int32('('))
	if matchtoken(tls, int32(';')) == 0 {
		/* new variable declarations are allowed here */
		if matchtoken(tls, int32(tNEW)) != 0 {
			/* The variable in expr1 of the for loop is at a
			 * 'compound statement' level of it own.
			 */
			nestlevel = nestlevel + 1
			declloc(tls, FALSE) /* declare local variable */
		} else {
			doexpr(tls, int32(TRUE), int32(TRUE), int32(TRUE), int32(TRUE), libc.UintptrFromInt32(0), libc.UintptrFromInt32(0), FALSE) /* expression 1 */
			needtoken(tls, int32(';'))
		} /* if */
	} /* if */
	/* Adjust the "declared" field in the "while queue", in case that
	 * local variables were declared in the first expression of the
	 * "for" loop. These are deleted in separately, so a "break" or a "continue"
	 * must ignore these fields.
	 */
	ptr = readwhile(tls)
	if v1 = ptr != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+4796, __ccgo_ts+104, int32(5112), uintptr(unsafe.Pointer(&__func__47)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	*(*int32)(__ccgo_ptr(ptr + uintptr(wqBRK)*4)) = declared
	*(*int32)(__ccgo_ptr(ptr + uintptr(wqCONT)*4)) = declared
	jumplabel(tls, skiplab)          /* skip expression 3 1st time */
	setlabel(tls, wq[int32(wqLOOP)]) /* "continue" goes to this label: expr3 */
	setline(tls, int32(TRUE))
	/* Expressions 2 and 3 are reversed in the generated code: expression 3
	 * precedes expression 2. When parsing, the code is buffered and marks for
	 * the start of each expression are insterted in the buffer.
	 */
	if v1 = !(staging != 0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3371, __ccgo_ts+104, int32(5122), uintptr(unsafe.Pointer(&__func__47)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	stgset(tls, int32(TRUE)) /* start staging */
	if v1 = stgidx == 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3380, __ccgo_ts+104, int32(5124), uintptr(unsafe.Pointer(&__func__47)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	index = stgidx
	stgmark(tls, int8(sSTARTREORDER))
	stgmark(tls, int8(libc.Int32FromInt32(sEXPRSTART)+libc.Int32FromInt32(0))) /* mark start of 2nd expression in stage */
	setlabel(tls, skiplab)                                                     /* jump to this point after 1st expression */
	if matchtoken(tls, int32(';')) == 0 {
		test(tls, wq[int32(wqEXIT)], FALSE, FALSE) /* expression 2 (jump to wq[wqEXIT] if false) */
		needtoken(tls, int32(';'))
	} /* if */
	stgmark(tls, int8(libc.Int32FromInt32(sEXPRSTART)+libc.Int32FromInt32(1))) /* mark start of 3th expression in stage */
	if matchtoken(tls, int32(')')) == 0 {
		doexpr(tls, int32(TRUE), int32(TRUE), int32(TRUE), int32(TRUE), libc.UintptrFromInt32(0), libc.UintptrFromInt32(0), FALSE) /* expression 3 */
		needtoken(tls, int32(')'))
	} /* if */
	stgmark(tls, int8(sENDREORDER)) /* mark end of reversed evaluation */
	stgout(tls, index)
	stgset(tls, FALSE) /* stop staging */
	statement(tls, nil, FALSE)
	jumplabel(tls, wq[int32(wqLOOP)])
	setlabel(tls, wq[int32(wqEXIT)])
	delwhile(tls)
	if v1 = nestlevel >= save_nestlevel; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+6626, __ccgo_ts+104, int32(5146), uintptr(unsafe.Pointer(&__func__47)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if nestlevel > save_nestlevel {
		/* Clean up the space and the symbol table for the local
		 * variable in "expr1".
		 */
		destructsymbols(tls, uintptr(unsafe.Pointer(&loctab)), nestlevel)
		modstk(tls, libc.Int32FromUint64(libc.Uint64FromInt32(declared-save_decl)*uint64(4)))
		testsymbols(tls, uintptr(unsafe.Pointer(&loctab)), nestlevel, FALSE, int32(TRUE)) /* look for unused block locals */
		declared = save_decl
		delete_symbols(tls, uintptr(unsafe.Pointer(&loctab)), nestlevel, FALSE, int32(TRUE))
		nestlevel = save_nestlevel /* reset 'compound statement' nesting level */
	} /* if */
}

var __func__47 = [6]int8{'d', 'o', 'f', 'o', 'r'}

// C documentation
//
//	/* The switch statement is incompatible with its C sibling:
//	 * 1. the cases are not drop through
//	 * 2. only one instruction may appear below each case, use a compound
//	 *    instruction to execute multiple instructions
//	 * 3. the "case" keyword accepts a comma separated list of values to
//	 *    match, it also accepts a range using the syntax "1 .. 4"
//	 *
//	 * SWITCH param
//	 *   PRI = expression result
//	 *   param = table offset (code segment)
//	 *
//	 */
func doswitch(tls *libc.TLS) {
	bp := tls.Alloc(192)
	defer tls.Free(192)
	var casecount, lbl_case, lbl_exit, lbl_table, swdefault, tok int32
	var cse uintptr
	var csp unsafe.Pointer
	var s_ stkitem
	var v2 bool
	var v4 cell
	var _ /* caselist at bp+24 */ constvalue
	var _ /* end at bp+168 */ cell
	var _ /* labelname at bp+104 */ [64]int8
	var _ /* str at bp+16 */ uintptr
	var _ /* val at bp+8 */ cell
	_, _, _, _, _, _, _, _, _, _, _ = casecount, cse, csp, lbl_case, lbl_exit, lbl_table, s_, swdefault, tok, v2, v4
	*(*constvalue)(__ccgo_ptr(bp + 24)) = constvalue{
		Fname: [64]int8{},
	}
	needtoken(tls, int32('('))
	doexpr(tls, int32(TRUE), FALSE, FALSE, FALSE, libc.UintptrFromInt32(0), libc.UintptrFromInt32(0), int32(TRUE)) /* evaluate switch expression */
	needtoken(tls, int32(')'))
	/* generate the code for the switch statement, the label is the address
	 * of the case table (to be generated later).
	 */
	lbl_table = getlabel(tls)
	lbl_case = 0 /* just to avoid a compiler warning */
	ffswitch(tls, lbl_table)
	needtoken(tls, int32('{'))
	lbl_exit = getlabel(tls) /* get label number for jumping out of switch */
	swdefault = FALSE
	casecount = 0
	for cond := true; cond; cond = tok != int32('}') {
		tok = lex(tls, bp+8, bp+16) /* read in (new) token */
		switch tok {
		case int32(tCASE):
			if swdefault != FALSE {
				error1(tls, int32(15), 0)
			} /* "default" case must be last in switch statement */
			lbl_case = getlabel(tls)
			*(*int32)(unsafe.Pointer(&s_)) = int32(sc_allowtags)
			pushstk(tls, s_)
			sc_allowtags = FALSE /* do not allow tagnames here */
			for cond := true; cond; cond = matchtoken(tls, int32(',')) != 0 {
				casecount = casecount + 1
				/* ??? enforce/document that, in a switch, a statement cannot start
				 *     with a label. Then, you can search for:
				 *     * the first semicolon (marks the end of a statement)
				 *     * an opening brace (marks the start of a compound statement)
				 *     and search for the right-most colon before that statement
				 *     Now, by replacing the ':' by a special COLON token, you can
				 *     parse all expressions until that special token.
				 */
				constexpr(tls, bp+8, libc.UintptrFromInt32(0), libc.UintptrFromInt32(0))
				/* Search the insertion point (the table is kept in sorted order, so
				 * that advanced abstract machines can sift the case table with a
				 * binary search). Check for duplicate case values at the same time.
				 */
				csp = __ccgo_ptr(bp + 24)
				cse = (*(*constvalue)(__ccgo_ptr(bp + 24))).Fnext
				for {
					if !(cse != libc.UintptrFromInt32(0) && (*constvalue)(unsafe.Pointer(cse)).Fvalue < *(*cell)(__ccgo_ptr(bp + 8))) {
						break
					}
					/* nothing */
					goto _1
				_1:
					;
					csp = unsafe.Pointer(cse)
					cse = (*constvalue)(unsafe.Pointer(cse)).Fnext
				}
				if cse != libc.UintptrFromInt32(0) && (*constvalue)(unsafe.Pointer(cse)).Fvalue == *(*cell)(__ccgo_ptr(bp + 8)) {
					error1(tls, int32(40), libc.VaList(bp+184, *(*cell)(__ccgo_ptr(bp + 8))))
				} /* duplicate "case" label */
				/* Since the label is stored as a string in the "constvalue", the
				 * size of an identifier must be at least 8, as there are 8
				 * hexadecimal digits in a 32-bit number.
				 */
				if v2 = csp != nil; !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+6652, __ccgo_ts+104, int32(5235), uintptr(unsafe.Pointer(&__func__48)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if v2 = *(*uintptr)(csp) == cse; !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+6662, __ccgo_ts+104, int32(5236), uintptr(unsafe.Pointer(&__func__48)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				insert_constval(tls, csp, cse, itoh(tls, libc.Uint32FromInt32(lbl_case)), *(*cell)(__ccgo_ptr(bp + 8)), 0)
				if matchtoken(tls, int32(tDBLDOT)) != 0 {
					constexpr(tls, bp+168, libc.UintptrFromInt32(0), libc.UintptrFromInt32(0))
					if *(*cell)(__ccgo_ptr(bp + 168)) <= *(*cell)(__ccgo_ptr(bp + 8)) {
						error1(tls, int32(50), 0)
					} /* invalid range */
					for {
						*(*cell)(__ccgo_ptr(bp + 8)) = *(*cell)(__ccgo_ptr(bp + 8)) + 1
						v4 = *(*cell)(__ccgo_ptr(bp + 8))
						if !(v4 <= *(*cell)(__ccgo_ptr(bp + 168))) {
							break
						}
						casecount = casecount + 1
						/* find the new insertion point */
						csp = __ccgo_ptr(bp + 24)
						cse = (*(*constvalue)(__ccgo_ptr(bp + 24))).Fnext
						for {
							if !(cse != libc.UintptrFromInt32(0) && (*constvalue)(unsafe.Pointer(cse)).Fvalue < *(*cell)(__ccgo_ptr(bp + 8))) {
								break
							}
							/* nothing */
							goto _5
						_5:
							;
							csp = unsafe.Pointer(cse)
							cse = (*constvalue)(unsafe.Pointer(cse)).Fnext
						}
						if cse != libc.UintptrFromInt32(0) && (*constvalue)(unsafe.Pointer(cse)).Fvalue == *(*cell)(__ccgo_ptr(bp + 8)) {
							error1(tls, int32(40), libc.VaList(bp+184, *(*cell)(__ccgo_ptr(bp + 8))))
						} /* duplicate "case" label */
						if v2 = csp != nil; !v2 {
							libc.X__assert_fail(tls, __ccgo_ts+6652, __ccgo_ts+104, int32(5252), uintptr(unsafe.Pointer(&__func__48)))
						}
						_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
						if v2 = *(*uintptr)(csp) == cse; !v2 {
							libc.X__assert_fail(tls, __ccgo_ts+6662, __ccgo_ts+104, int32(5253), uintptr(unsafe.Pointer(&__func__48)))
						}
						_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
						insert_constval(tls, csp, cse, itoh(tls, libc.Uint32FromInt32(lbl_case)), *(*cell)(__ccgo_ptr(bp + 8)), 0)
					} /* if */
				} /* if */
			}
			needtoken(tls, int32(':')) /* ':' ends the case */
			*(*stkitem)(unsafe.Pointer(bp)) = popstk(tls)
			sc_allowtags = int16(*(*int32)(unsafe.Pointer(bp))) /* reset */
			setlabel(tls, lbl_case)
			statement(tls, nil, FALSE)
			jumplabel(tls, lbl_exit)
		case int32(tDEFAULT):
			if swdefault != FALSE {
				error1(tls, int32(16), 0)
			} /* multiple defaults in switch */
			lbl_case = getlabel(tls)
			setlabel(tls, lbl_case)
			needtoken(tls, int32(':'))
			swdefault = int32(TRUE)
			statement(tls, nil, FALSE)
			/* Jump to lbl_exit, even thouh this is the last clause in the
			 * switch, because the jump table is generated between the last
			 * clause of the switch and the exit label.
			 */
			jumplabel(tls, lbl_exit)
		case int32('}'):
			/* nothing, but avoid dropping into "default" */
		default:
			error1(tls, int32(2), 0)
			indent_nowarn = int32(TRUE) /* disable this check */
			tok = int32('}')            /* break out of the loop after an error */
		} /* switch */
	}
	/* verify that the case table is sorted (unfortunatly, duplicates can
	 * occur; there really shouldn't be duplicate cases, but the compiler
	 * may not crash or drop into an assertion for a user error). */
	cse = (*(*constvalue)(__ccgo_ptr(bp + 24))).Fnext
	for {
		if !(cse != libc.UintptrFromInt32(0) && (*constvalue)(unsafe.Pointer(cse)).Fnext != libc.UintptrFromInt32(0)) {
			break
		}
		if v2 = (*constvalue)(unsafe.Pointer(cse)).Fvalue <= (*s_constvalue)(unsafe.Pointer((*constvalue)(unsafe.Pointer(cse)).Fnext)).Fvalue; !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+6677, __ccgo_ts+104, int32(5293), uintptr(unsafe.Pointer(&__func__48)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		goto _8
	_8:
		;
		cse = (*constvalue)(unsafe.Pointer(cse)).Fnext
	}
	/* generate the table here, before lbl_exit (general jump target) */
	setlabel(tls, lbl_table)
	if v2 = swdefault == FALSE || swdefault == int32(TRUE); !v2 {
		libc.X__assert_fail(tls, __ccgo_ts+6708, __ccgo_ts+104, int32(5297), uintptr(unsafe.Pointer(&__func__48)))
	}
	_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if swdefault == FALSE {
		/* store lbl_exit as the "none-matched" label in the switch table */
		libc.Xstrcpy(tls, bp+104, itoh(tls, libc.Uint32FromInt32(lbl_exit)))
	} else {
		/* lbl_case holds the label of the "default" clause */
		libc.Xstrcpy(tls, bp+104, itoh(tls, libc.Uint32FromInt32(lbl_case)))
	} /* if */
	ffcase(tls, casecount, bp+104, int32(TRUE))
	/* generate the rest of the table */
	cse = (*(*constvalue)(__ccgo_ptr(bp + 24))).Fnext
	for {
		if !(cse != libc.UintptrFromInt32(0)) {
			break
		}
		ffcase(tls, (*constvalue)(unsafe.Pointer(cse)).Fvalue, cse+8, FALSE)
		goto _11
	_11:
		;
		cse = (*constvalue)(unsafe.Pointer(cse)).Fnext
	}
	setlabel(tls, lbl_exit)
	delete_consttable(tls, bp+24) /* clear list of case labels */
}

var __func__48 = [9]int8{'d', 'o', 's', 'w', 'i', 't', 'c', 'h'}

func doassert(tls *libc.TLS) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var flab1 int32
	var _ /* cidx at bp+4 */ cell
	var _ /* index at bp+0 */ int32
	_ = flab1
	if sc_debug&int32(sCHKBOUNDS) != 0 {
		flab1 = getlabel(tls)                /* get label number for "OK" branch */
		test(tls, flab1, FALSE, int32(TRUE)) /* get expression and branch to flab1 if true */
		insert_dbgline(tls, fline)           /* make sure we can find the correct line number */
		ffabort(tls, int32(xASSERTION))
		setlabel(tls, flab1)
	} else {
		stgset(tls, int32(TRUE)) /* start staging */
		stgget(tls, bp, bp+4)    /* mark position in code generator */
		for cond := true; cond; cond = matchtoken(tls, int32(',')) != 0 {
			expression(tls, libc.UintptrFromInt32(0), libc.UintptrFromInt32(0), libc.UintptrFromInt32(0), FALSE)
			stgdel(tls, *(*int32)(__ccgo_ptr(bp)), *(*cell)(__ccgo_ptr(bp + 4))) /* just scrap the code */
		}
		stgset(tls, FALSE) /* stop staging */
	} /* if */
	needtoken(tls, int32(tTERM))
}

func dogoto(tls *libc.TLS) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var sym, v1 uintptr
	var _ /* st at bp+0 */ uintptr
	var _ /* val at bp+8 */ cell
	_, _ = sym, v1
	if lex(tls, bp+8, bp) == int32(tSYMBOL) {
		sym = fetchlab(tls, *(*uintptr)(__ccgo_ptr(bp)))
		jumplabel(tls, (*symbol)(unsafe.Pointer(sym)).Faddr)
		v1 = sym + 94
		*(*int16)(unsafe.Pointer(v1)) = int16(int32(*(*int16)(unsafe.Pointer(v1))) | libc.Int32FromInt32(uREAD)) /* set "uREAD" bit */
		// ??? if the label is defined (check sym->usage & uDEFINE), check
		//     sym->compound (nesting level of the label) against nestlevel;
		//     if sym->compound < nestlevel, call the destructor operator
	} else {
		error1(tls, int32(20), libc.VaList(bp+24, *(*uintptr)(__ccgo_ptr(bp)))) /* illegal symbol name */
	} /* if */
	needtoken(tls, int32(tTERM))
}

func dolabel(tls *libc.TLS) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var sym, v1 uintptr
	var _ /* st at bp+0 */ uintptr
	var _ /* val at bp+8 */ cell
	_, _ = sym, v1
	tokeninfo(tls, bp+8, bp) /* retrieve label name again */
	if find_constval(tls, uintptr(unsafe.Pointer(&tagname_tab)), *(*uintptr)(__ccgo_ptr(bp)), 0) != libc.UintptrFromInt32(0) {
		error1(tls, int32(221), libc.VaList(bp+24, *(*uintptr)(__ccgo_ptr(bp))))
	} /* label name shadows tagname */
	sym = fetchlab(tls, *(*uintptr)(__ccgo_ptr(bp)))
	setlabel(tls, (*symbol)(unsafe.Pointer(sym)).Faddr)
	/* since one can jump around variable declarations or out of compound
	 * blocks, the stack must be manually adjusted
	 */
	setstk(tls, libc.Int32FromUint64(libc.Uint64FromInt32(-declared)*uint64(4)))
	v1 = sym + 94
	*(*int16)(unsafe.Pointer(v1)) = int16(int32(*(*int16)(unsafe.Pointer(v1))) | libc.Int32FromInt32(uDEFINE)) /* label is now defined */
}

// C documentation
//
//	/*  fetchlab
//	 *
//	 *  Finds a label from the (local) symbol table or adds one to it.
//	 *  Labels are local in scope.
//	 *
//	 *  Note: The "_usage" bit is set to zero. The routines that call "fetchlab()"
//	 *        must set this bit accordingly.
//	 */
func fetchlab(tls *libc.TLS, name uintptr) (r uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var sym uintptr
	var v1 bool
	_, _ = sym, v1
	sym = findloc(tls, name) /* labels are local in scope */
	if sym != 0 {
		if int32((*symbol)(unsafe.Pointer(sym)).Fident) != iLABEL {
			error1(tls, int32(19), libc.VaList(bp+8, sym+16))
		} /* not a label: ... */
	} else {
		sym = addsym(tls, name, getlabel(tls), iLABEL, int32(sLOCAL), 0, 0)
		if v1 = sym != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+104, int32(5392), uintptr(unsafe.Pointer(&__func__49)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* fatal error 103 must be given on error */
		(*symbol)(unsafe.Pointer(sym)).Fx.Fdeclared = declared
		(*symbol)(unsafe.Pointer(sym)).Fcompound = nestlevel
	} /* if */
	return sym
}

var __func__49 = [9]int8{'f', 'e', 't', 'c', 'h', 'l', 'a', 'b'}

func is_variadic(tls *libc.TLS, sym uintptr) (r int32) {
	var arg uintptr
	var v1 bool
	_, _ = arg, v1
	if v1 = int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+6744, __ccgo_ts+104, int32(5403), uintptr(unsafe.Pointer(&__func__50)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	arg = *(*uintptr)(unsafe.Pointer(sym + 120))
	for {
		if !((*arginfo)(unsafe.Pointer(arg)).Fident != 0) {
			break
		}
		if int32((*arginfo)(unsafe.Pointer(arg)).Fident) == int32(iVARARGS) {
			return int32(TRUE)
		}
		goto _2
	_2:
		;
		arg += 160
	}
	return FALSE
}

var __func__50 = [12]int8{'i', 's', '_', 'v', 'a', 'r', 'i', 'a', 'd', 'i', 'c'}

// C documentation
//
//	/*  doreturn
//	 *
//	 *  Global references: rettype  (altered)
//	 */
func doreturn(tls *libc.TLS) {
	bp := tls.Alloc(208)
	defer tls.Free(208)
	var argcount, ident, level, numdim, retarray int32
	var arraysize cell
	var sub uintptr
	var v1 bool
	var _ /* dim at bp+16 */ [4]int32
	var _ /* idxtag at bp+32 */ [4]int32
	var _ /* sym at bp+8 */ uintptr
	var _ /* symname at bp+48 */ [142]int8
	var _ /* tag at bp+0 */ int32
	_, _, _, _, _, _, _, _ = argcount, arraysize, ident, level, numdim, retarray, sub, v1
	if !(matchtoken(tls, int32(tTERM)) != 0) {
		/* "return <value>" */
		if rettype&int32(uRETNONE) != 0 {
			error1(tls, int32(78), 0)
		} /* mix "return;" and "return value;" */
		ident = doexpr(tls, int32(TRUE), FALSE, int32(TRUE), FALSE, bp, bp+8, int32(TRUE))
		needtoken(tls, int32(tTERM))
		if ident == int32(iARRAY) && *(*uintptr)(__ccgo_ptr(bp + 8)) == libc.UintptrFromInt32(0) {
			/* returning a literal string is not supported (it must be a variable) */
			error1(tls, int32(39), 0)
			ident = int32(iCONSTEXPR) /* avoid handling an "array" case */
		} /* if */
		/* see if this function already has a sub type (an array attached) */
		sub = finddepend(tls, curfunc)
		if v1 = sub == libc.UintptrFromInt32(0) || int32((*symbol)(unsafe.Pointer(sub)).Fident) == int32(iREFARRAY); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+6764, __ccgo_ts+104, int32(5434), uintptr(unsafe.Pointer(&__func__51)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if rettype&int32(uRETVALUE) != 0 {
			retarray = libc.BoolInt32(ident == int32(iARRAY) || ident == int32(iREFARRAY))
			/* there was an earlier "return" statement in this function */
			if sub == libc.UintptrFromInt32(0) && retarray != 0 || sub != libc.UintptrFromInt32(0) && !(retarray != 0) {
				error1(tls, int32(79), 0)
			} /* mixing "return array;" and "return value;" */
		} /* if */
		rettype = rettype | int32(uRETVALUE) /* function returns a value */
		/* check tagname with function tagname */
		if v1 = curfunc != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+3390, __ccgo_ts+104, int32(5443), uintptr(unsafe.Pointer(&__func__51)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if !(matchtag(tls, (*symbol)(unsafe.Pointer(curfunc)).Ftag, *(*int32)(__ccgo_ptr(bp)), int32(TRUE)) != 0) {
			error1(tls, int32(213), 0)
		} /* tagname mismatch */
		if ident == int32(iARRAY) || ident == int32(iREFARRAY) {
			numdim = 0
			if v1 = *(*uintptr)(__ccgo_ptr(bp + 8)) != libc.UintptrFromInt32(0); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+104, int32(5449), uintptr(unsafe.Pointer(&__func__51)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if sub != libc.UintptrFromInt32(0) {
				if v1 = int32((*symbol)(unsafe.Pointer(sub)).Fident) == int32(iREFARRAY); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+6799, __ccgo_ts+104, int32(5451), uintptr(unsafe.Pointer(&__func__51)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				/* this function has an array attached already; check that the current
				 * "return" statement returns exactly the same array
				 */
				level = int32((*(*struct {
					Flength cell
					Flevel  int16
				})(unsafe.Pointer(*(*uintptr)(__ccgo_ptr(bp + 8)) + 120))).Flevel)
				if int32((*(*struct {
					Flength cell
					Flevel  int16
				})(unsafe.Pointer(sub + 120))).Flevel) != level {
					error1(tls, int32(48), 0) /* array dimensions must match */
				} else {
					numdim = 0
					for {
						if !(numdim <= level) {
							break
						}
						(*(*[4]int32)(__ccgo_ptr(bp + 16)))[numdim] = (*(*struct {
							Flength cell
							Flevel  int16
						})(unsafe.Pointer(sub + 120))).Flength
						if (*(*struct {
							Flength cell
							Flevel  int16
						})(unsafe.Pointer(*(*uintptr)(__ccgo_ptr(bp + 8)) + 120))).Flength != (*(*[4]int32)(__ccgo_ptr(bp + 16)))[numdim] {
							error1(tls, int32(47), 0)
						} /* array sizes must match */
						if numdim < level {
							*(*uintptr)(__ccgo_ptr(bp + 8)) = finddepend(tls, *(*uintptr)(__ccgo_ptr(bp + 8)))
							sub = finddepend(tls, sub)
							if v1 = *(*uintptr)(__ccgo_ptr(bp + 8)) != libc.UintptrFromInt32(0) && sub != libc.UintptrFromInt32(0); !v1 {
								libc.X__assert_fail(tls, __ccgo_ts+6821, __ccgo_ts+104, int32(5466), uintptr(unsafe.Pointer(&__func__51)))
							}
							_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
							/* ^^^ both arrays have the same dimensions (this was checked
							 *     earlier) so the dependend should always be found
							 */
						} /* if */
						goto _5
					_5:
						;
						numdim = numdim + 1
					} /* for */
				} /* if */
			} else {
				/* this function does not yet have an array attached; clone the
				 * returned symbol beneath the current function
				 */
				sub = *(*uintptr)(__ccgo_ptr(bp + 8))
				if v1 = sub != libc.UintptrFromInt32(0); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+6844, __ccgo_ts+104, int32(5480), uintptr(unsafe.Pointer(&__func__51)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				level = int32((*(*struct {
					Flength cell
					Flevel  int16
				})(unsafe.Pointer(sub + 120))).Flevel)
				numdim = 0
				for {
					if !(numdim <= level) {
						break
					}
					(*(*[4]int32)(__ccgo_ptr(bp + 16)))[numdim] = (*(*struct {
						Flength cell
						Flevel  int16
					})(unsafe.Pointer(sub + 120))).Flength
					(*(*[4]int32)(__ccgo_ptr(bp + 32)))[numdim] = *(*int32)(unsafe.Pointer(&(*symbol)(unsafe.Pointer(sub)).Fx))
					if numdim < level {
						sub = finddepend(tls, sub)
						if v1 = sub != libc.UintptrFromInt32(0); !v1 {
							libc.X__assert_fail(tls, __ccgo_ts+6844, __ccgo_ts+104, int32(5487), uintptr(unsafe.Pointer(&__func__51)))
						}
						_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
					} /* if */
					/* check that all dimensions are known */
					if (*(*[4]int32)(__ccgo_ptr(bp + 16)))[numdim] <= 0 {
						error1(tls, int32(46), libc.VaList(bp+200, *(*uintptr)(__ccgo_ptr(bp + 8))+16))
					}
					goto _8
				_8:
					;
					numdim = numdim + 1
				} /* for */
				/* the address of the array is stored in a hidden parameter; the address
				 * of this parameter is 1 + the number of parameters (times the size of
				 * a cell) + the size of the stack frame and the return address
				 *   base + 0*sizeof(cell)         == previous "base"
				 *   base + 1*sizeof(cell)         == function return address
				 *   base + 2*sizeof(cell)         == number of arguments
				 *   base + 3*sizeof(cell)         == first argument of the function
				 *   ...
				 *   base + ((n-1)+3)*sizeof(cell) == last argument of the function
				 *   base + (n+3)*sizeof(cell)     == hidden parameter with array address
				 */
				if v1 = curfunc != libc.UintptrFromInt32(0); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3390, __ccgo_ts+104, int32(5504), uintptr(unsafe.Pointer(&__func__51)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if v1 = *(*uintptr)(unsafe.Pointer(curfunc + 120)) != libc.UintptrFromInt32(0); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+6854, __ccgo_ts+104, int32(5505), uintptr(unsafe.Pointer(&__func__51)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				argcount = 0
				for {
					if !(int32((*(*arginfo)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(curfunc + 120)) + uintptr(argcount)*160))).Fident) != 0) {
						break
					}
					/* nothing */
					goto _12
				_12:
					;
					argcount = argcount + 1
				}
				sub = addvariable(tls, curfunc+16, libc.Int32FromUint64(libc.Uint64FromInt32(argcount+libc.Int32FromInt32(3))*uint64(4)), int32(iREFARRAY), sGLOBAL, (*symbol)(unsafe.Pointer(curfunc)).Ftag, bp+16, numdim, bp+32)
				(*symbol)(unsafe.Pointer(sub)).Fparent = curfunc
				/* Function that returns array can be used before it is defined, so at
				 * the call point (if it is before definition) we may not know if this
				 * function returns array and what is its size (for example inside the
				 * conditional operator), so we don't know how many cells on the heap
				 * we need. Calculating heap consumption is required for the fix of
				 * incorrect heap deallocation on conditional operator. That's why we
				 * need an additional pass.
				 */
				if int32((*symbol)(unsafe.Pointer(curfunc)).Fusage)&int32(uREAD) != 0 {
					sc_reparse = int32(TRUE)
				}
			} /* if */
			/* get the hidden parameter, copy the array (the array is on the heap;
			 * it stays on the heap for the moment, and it is removed -usually- at
			 * the end of the expression/statement, see expression() in SC3.C)
			 */
			if is_variadic(tls, curfunc) != 0 {
				load_hidden_arg(tls)
			} else {
				address(tls, sub, int32(sALT)) /* ALT = destination */
			}
			arraysize = calc_arraysize(tls, __ccgo_ptr(bp+16), numdim, 0)
			memcopy(tls, libc.Int32FromUint64(libc.Uint64FromInt32(arraysize)*uint64(4))) /* source already in PRI */
			/* moveto1(); is not necessary, callfunction() does a popreg() */
		} /* if */
	} else {
		/* this return statement contains no expression */
		ldconst(tls, 0, int32(sPRI))
		if rettype&int32(uRETVALUE) != 0 { /* allow space for user defined operators */
			if v1 = curfunc != libc.UintptrFromInt32(0); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+3390, __ccgo_ts+104, int32(5539), uintptr(unsafe.Pointer(&__func__51)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			funcdisplayname(tls, bp+48, curfunc+16)
			error1(tls, int32(209), libc.VaList(bp+200, bp+48)) /* function should return a value */
		} /* if */
		rettype = rettype | int32(uRETNONE) /* function does not return anything */
	} /* if */
	destructsymbols(tls, uintptr(unsafe.Pointer(&loctab)), 0)                   /* call destructor for *all* locals */
	modstk(tls, libc.Int32FromUint64(libc.Uint64FromInt32(declared)*uint64(4))) /* end of function, remove *all*
	 * local variables */
	ffret(tls)
}

var __func__51 = [9]int8{'d', 'o', 'r', 'e', 't', 'u', 'r', 'n'}

func dobreak(tls *libc.TLS) {
	var ptr uintptr
	_ = ptr
	ptr = readwhile(tls) /* readwhile() gives an error if not in loop */
	needtoken(tls, int32(tTERM))
	if ptr == libc.UintptrFromInt32(0) {
		return
	}
	destructsymbols(tls, uintptr(unsafe.Pointer(&loctab)), nestlevel)
	modstk(tls, libc.Int32FromUint64(libc.Uint64FromInt32(declared-*(*int32)(__ccgo_ptr(ptr + uintptr(wqBRK)*4)))*uint64(4)))
	jumplabel(tls, *(*int32)(__ccgo_ptr(ptr + uintptr(wqEXIT)*4)))
}

func docont(tls *libc.TLS) {
	var ptr uintptr
	_ = ptr
	ptr = readwhile(tls) /* readwhile() gives an error if not in loop */
	needtoken(tls, int32(tTERM))
	if ptr == libc.UintptrFromInt32(0) {
		return
	}
	destructsymbols(tls, uintptr(unsafe.Pointer(&loctab)), nestlevel)
	modstk(tls, libc.Int32FromUint64(libc.Uint64FromInt32(declared-*(*int32)(__ccgo_ptr(ptr + uintptr(wqCONT)*4)))*uint64(4)))
	jumplabel(tls, *(*int32)(__ccgo_ptr(ptr + uintptr(wqLOOP)*4)))
}

func exporttag(tls *libc.TLS, tag int32) {
	var ptr, v2 uintptr
	_, _ = ptr, v2
	/* find the tag by value in the table, then set the top bit to mark it
	 * "public"
	 */
	if tag != 0 && libc.Uint64FromInt32(tag)&uint64(0x80000000) == uint64(0) {
		ptr = tagname_tab.Fnext
		for {
			if !(ptr != libc.UintptrFromInt32(0) && tag != libc.Int32FromUint64(libc.Uint64FromInt32((*constvalue)(unsafe.Pointer(ptr)).Fvalue) & ^libc.Uint64FromUint64(0x80000000))) {
				break
			}
			/* nothing */
			goto _1
		_1:
			;
			ptr = (*constvalue)(unsafe.Pointer(ptr)).Fnext
		}
		if ptr != libc.UintptrFromInt32(0) {
			v2 = ptr + 72
			*(*cell)(unsafe.Pointer(v2)) = cell(uint64(*(*cell)(unsafe.Pointer(v2))) | libc.Uint64FromUint64(0x80000000))
		}
	} /* if */
}

func doexit(tls *libc.TLS) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* tag at bp+0 */ int32
	*(*int32)(__ccgo_ptr(bp)) = 0
	if matchtoken(tls, int32(tTERM)) == 0 {
		doexpr(tls, int32(TRUE), FALSE, FALSE, FALSE, bp, libc.UintptrFromInt32(0), int32(TRUE))
		needtoken(tls, int32(tTERM))
	} else {
		ldconst(tls, 0, int32(sPRI))
	} /* if */
	ldconst(tls, *(*int32)(__ccgo_ptr(bp)), int32(sALT))
	exporttag(tls, *(*int32)(__ccgo_ptr(bp)))
	destructsymbols(tls, uintptr(unsafe.Pointer(&loctab)), 0) /* call destructor for *all* locals */
	ffabort(tls, int32(xEXIT))
}

func dosleep(tls *libc.TLS) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var _ /* tag at bp+0 */ int32
	*(*int32)(__ccgo_ptr(bp)) = 0
	if matchtoken(tls, int32(tTERM)) == 0 {
		doexpr(tls, int32(TRUE), FALSE, FALSE, FALSE, bp, libc.UintptrFromInt32(0), int32(TRUE))
		needtoken(tls, int32(tTERM))
	} else {
		ldconst(tls, 0, int32(sPRI))
	} /* if */
	ldconst(tls, *(*int32)(__ccgo_ptr(bp)), int32(sALT))
	exporttag(tls, *(*int32)(__ccgo_ptr(bp)))
	ffabort(tls, int32(xSLEEP))
}

func dostate(tls *libc.TLS) {
	bp := tls.Alloc(112)
	defer tls.Free(112)
	var automaton, doc, fsaname, state, stlist, sym, v11 uintptr
	var flabel, fsa, index, islabel, length, listid, listindex, stateindex, v1 int32
	var v2 bool
	var _ /* name at bp+0 */ [64]int8
	var _ /* str at bp+72 */ uintptr
	var _ /* val at bp+64 */ cell
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = automaton, doc, flabel, fsa, fsaname, index, islabel, length, listid, listindex, state, stateindex, stlist, sym, v1, v11, v2
	/* check for an optional condition */
	if matchtoken(tls, int32('(')) != 0 {
		flabel = getlabel(tls)          /* get label number for "false" branch */
		pc_docexpr = int32(TRUE)        /* attach expression as a documentation string */
		test(tls, flabel, FALSE, FALSE) /* get expression, branch to flabel if false */
		pc_docexpr = FALSE
		pc_deprecate = libc.UintptrFromInt32(0)
		needtoken(tls, int32(')'))
	} else {
		flabel = -int32(1)
	} /* if */
	fsa = 0
	v1 = matchtoken(tls, int32(tLABEL))
	islabel = v1
	if !(v1 != 0) && !(needtoken(tls, int32(tSYMBOL)) != 0) {
		delete_autolisttable(tls)
		return
	} /* if */
	tokeninfo(tls, bp+64, bp+72)
	if v2 = libc.Xstrlen(tls, *(*uintptr)(__ccgo_ptr(bp + 72))) < uint64(64); !v2 {
		libc.X__assert_fail(tls, __ccgo_ts+6881, __ccgo_ts+104, int32(5657), uintptr(unsafe.Pointer(&__func__52)))
	}
	_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
	libc.Xstrcpy(tls, bp, *(*uintptr)(__ccgo_ptr(bp + 72)))
	if islabel != 0 || matchtoken(tls, int32(':')) != 0 {
		/* token is an automaton name, add the name and get a new token */
		automaton = automaton_find(tls, bp)
		if automaton == libc.UintptrFromInt32(0) {
			error1(tls, int32(86), libc.VaList(bp+88, bp))
		} else {
			fsa = int32((*constvalue)(unsafe.Pointer(automaton)).Findex)
		}
		if !(needtoken(tls, int32(tSYMBOL)) != 0) {
			delete_autolisttable(tls)
			return
		} /* if */
		tokeninfo(tls, bp+64, bp+72)
		if v2 = libc.Xstrlen(tls, *(*uintptr)(__ccgo_ptr(bp + 72))) < uint64(64); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+6881, __ccgo_ts+104, int32(5671), uintptr(unsafe.Pointer(&__func__52)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		libc.Xstrcpy(tls, bp, *(*uintptr)(__ccgo_ptr(bp + 72)))
	} else {
		automaton = automaton_find(tls, __ccgo_ts+648)
		if v2 = automaton != libc.UintptrFromInt32(0); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+4220, __ccgo_ts+104, int32(5675), uintptr(unsafe.Pointer(&__func__52)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
	} /* if */
	if automaton != libc.UintptrFromInt32(0) {
		state = state_find(tls, bp, fsa)
		if state == libc.UintptrFromInt32(0) {
			fsaname = automaton + 8
			if int32(*(*int8)(__ccgo_ptr(fsaname))) == int32('\000') {
				fsaname = __ccgo_ts + 6905
			}
			error1(tls, int32(87), libc.VaList(bp+88, bp, fsaname)) /* unknown state for automaton */
		} else {
			ldconst(tls, (*constvalue)(unsafe.Pointer(state)).Fvalue, int32(sPRI))
			storereg(tls, (*constvalue)(unsafe.Pointer(automaton)).Fvalue, int32(sPRI))
			/* find the optional entry() function for the state */
			sym = findglb(tls, __ccgo_ts+4692)
			if sc_status == int32(statWRITE) && sym != libc.UintptrFromInt32(0) && int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN) && (*symbol)(unsafe.Pointer(sym)).Fstates != libc.UintptrFromInt32(0) {
				stlist = (*constvalue)(unsafe.Pointer((*symbol)(unsafe.Pointer(sym)).Fstates)).Fnext
				for {
					if !(stlist != libc.UintptrFromInt32(0)) {
						break
					}
					if v2 = libc.Xstrlen(tls, stlist+8) != uint64(0); !v2 {
						libc.X__assert_fail(tls, __ccgo_ts+6912, __ccgo_ts+104, int32(5691), uintptr(unsafe.Pointer(&__func__52)))
					}
					_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
					if state_getfsa(tls, int32((*constvalue)(unsafe.Pointer(stlist)).Findex)) == fsa && state_inlist(tls, int32((*constvalue)(unsafe.Pointer(stlist)).Findex), (*constvalue)(unsafe.Pointer(state)).Fvalue) != 0 {
						break
					} /* found! */
					goto _5
				_5:
					;
					stlist = (*constvalue)(unsafe.Pointer(stlist)).Fnext
				} /* for */
				if v2 = stlist == libc.UintptrFromInt32(0) || state_inlist(tls, int32((*constvalue)(unsafe.Pointer(stlist)).Findex), (*constvalue)(unsafe.Pointer(state)).Fvalue) != 0; !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+6936, __ccgo_ts+104, int32(5695), uintptr(unsafe.Pointer(&__func__52)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if stlist != libc.UintptrFromInt32(0) {
					/* the label to jump to is in stlist->name */
					ffcall(tls, sym, stlist+8, 0)
				} /* if */
			} /* if */
		} /* if */
	} /* if */
	needtoken(tls, int32(tTERM))
	if flabel >= 0 {
		setlabel(tls, flabel)
	} /* condition was false, jump around the state switch */
	/* mark for documentation */
	if sc_status == int32(statFIRST) {
		/* get the last list id attached to the function, this contains the source states */
		if v2 = curfunc != libc.UintptrFromInt32(0); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+3390, __ccgo_ts+104, int32(5712), uintptr(unsafe.Pointer(&__func__52)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if (*symbol)(unsafe.Pointer(curfunc)).Fstates != libc.UintptrFromInt32(0) {
			stlist = (*constvalue)(unsafe.Pointer((*symbol)(unsafe.Pointer(curfunc)).Fstates)).Fnext
			if v2 = stlist != libc.UintptrFromInt32(0); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+6144, __ccgo_ts+104, int32(5715), uintptr(unsafe.Pointer(&__func__52)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			for (*constvalue)(unsafe.Pointer(stlist)).Fnext != libc.UintptrFromInt32(0) {
				stlist = (*constvalue)(unsafe.Pointer(stlist)).Fnext
			}
			listid = int32((*constvalue)(unsafe.Pointer(stlist)).Findex)
		} else {
			listid = -int32(1)
		} /* if */
		listindex = 0
		length = libc.Int32FromUint64(libc.Xstrlen(tls, bp) + uint64(70)) /* +70 for the fixed part "<transition ... />\n" */
		/* see if there are any condition strings to attach */
		index = 0
		for {
			v11 = get_autolist(tls, index)
			*(*uintptr)(__ccgo_ptr(bp + 72)) = v11
			if !(v11 != libc.UintptrFromInt32(0)) {
				break
			}
			length = libc.Int32FromUint64(uint64(length) + libc.Xstrlen(tls, *(*uintptr)(__ccgo_ptr(bp + 72))))
			goto _10
		_10:
			;
			index = index + 1
		}
		v11 = libc.Xmalloc(tls, libc.Uint64FromInt32(length)*uint64(1))
		doc = v11
		if v11 != libc.UintptrFromInt32(0) {
			for {
				libc.Xsprintf(tls, doc, __ccgo_ts+6993, libc.VaList(bp+88, bp))
				if listid >= 0 {
					/* get the source state */
					stateindex = state_listitem(tls, listid, listindex)
					state = state_findid(tls, stateindex)
					if v2 = state != libc.UintptrFromInt32(0); !v2 {
						libc.X__assert_fail(tls, __ccgo_ts+7017, __ccgo_ts+104, int32(5734), uintptr(unsafe.Pointer(&__func__52)))
					}
					_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
					libc.Xsprintf(tls, doc+uintptr(libc.Xstrlen(tls, doc)), __ccgo_ts+7029, libc.VaList(bp+88, state+8))
				} /* if */
				if get_autolist(tls, 0) != libc.UintptrFromInt32(0) {
					/* add the condition */
					libc.Xstrcat(tls, doc, __ccgo_ts+7042)
					index = 0
					for {
						v11 = get_autolist(tls, index)
						*(*uintptr)(__ccgo_ptr(bp + 72)) = v11
						if !(v11 != libc.UintptrFromInt32(0)) {
							break
						}
						/* remove the ')' token that may be appended before detecting that the expression has ended */
						if int32(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp + 72))))) != int32(')') || int32(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp + 72)) + libc.UintptrFromInt32(1)))) != int32('\000') || get_autolist(tls, index+int32(1)) != libc.UintptrFromInt32(0) {
							libc.Xstrcat(tls, doc, *(*uintptr)(__ccgo_ptr(bp + 72)))
						}
						goto _17
					_17:
						;
						index = index + 1
					} /* for */
					libc.Xstrcat(tls, doc, __ccgo_ts+7055)
				} /* if */
				libc.Xstrcat(tls, doc, __ccgo_ts+7057)
				insert_docstring(tls, doc)
				goto _15
			_15:
				;
				if v2 = listid >= 0; v2 {
					listindex = listindex + 1
					v1 = listindex
				}
				if !(v2 && v1 < state_count(tls, listid)) {
					break
				}
			}
			libc.Xfree(tls, doc)
		} /* if */
	} /* if */
	delete_autolisttable(tls)
}

var __func__52 = [8]int8{'d', 'o', 's', 't', 'a', 't', 'e'}

func addwhile(tls *libc.TLS, ptr unsafe.Pointer) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var k int32
	_ = k
	*(*int32)(ptr) = declared                /* stack pointer (for "break") */
	*(*int32)(unsafe.Add(ptr, 4)) = declared /* for "continue", possibly adjusted later */
	*(*int32)(unsafe.Add(ptr, 8)) = getlabel(tls)
	*(*int32)(unsafe.Add(ptr, 12)) = getlabel(tls)
	if wqptr >= uintptr(unsafe.Pointer(&wq))+uintptr(libc.Int32FromInt32(24)*int32(wqSIZE))*4-uintptr(wqSIZE)*4 {
		error1(tls, int32(102), libc.VaList(bp+8, __ccgo_ts+7061))
	} /* loop table overflow (too many active loops)*/
	k = 0
	for k < int32(wqSIZE) { /* copy "ptr" to while queue table */
		*(*int32)(__ccgo_ptr(wqptr)) = *(*int32)(ptr)
		wqptr = wqptr + uintptr(1)*4
		ptr = unsafe.Add(ptr, 4)
		k = k + int32(1)
	} /* while */
}

func delwhile(tls *libc.TLS) {
	if wqptr > uintptr(unsafe.Pointer(&wq)) {
		wqptr = wqptr - uintptr(wqSIZE)*4
	}
}

func readwhile(tls *libc.TLS) (r uintptr) {
	if wqptr <= uintptr(unsafe.Pointer(&wq)) {
		error1(tls, int32(24), 0) /* out of context */
		return libc.UintptrFromInt32(0)
	} else {
		return wqptr - uintptr(wqSIZE)*4
	} /* if */
}

func max_stacksize_recurse(tls *libc.TLS, sourcesym uintptr, sym uintptr, rsourcesym uintptr, basesize int64, pubfuncparams unsafe.Pointer, recursion unsafe.Pointer) (r int64) {
	var arg uintptr
	var count, i, stkpos int32
	var maxsize, size int64
	var v1 bool
	_, _, _, _, _, _, _ = arg, count, i, maxsize, size, stkpos, v1
	if v1 = sourcesym != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+7072, __ccgo_ts+104, int32(5799), uintptr(unsafe.Pointer(&__func__53)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = sym != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+7090, __ccgo_ts+104, int32(5800), uintptr(unsafe.Pointer(&__func__53)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+7102, __ccgo_ts+104, int32(5801), uintptr(unsafe.Pointer(&__func__53)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uNATIVE) == 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+7124, __ccgo_ts+104, int32(5802), uintptr(unsafe.Pointer(&__func__53)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = recursion != nil; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+7152, __ccgo_ts+104, int32(5803), uintptr(unsafe.Pointer(&__func__53)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	maxsize = *(*int64)(unsafe.Pointer(sym + 112))
	i = 0
	for {
		if !(i < (*symbol)(unsafe.Pointer(sym)).Fnumrefers) {
			break
		}
		if *(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(sym)).Frefer + uintptr(i)*8)) != libc.UintptrFromInt32(0) {
			if v1 = int32((*s_symbol)(unsafe.Pointer(*(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(sym)).Frefer + uintptr(i)*8)))).Fident) == int32(iFUNCTN); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+7170, __ccgo_ts+104, int32(5808), uintptr(unsafe.Pointer(&__func__53)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if v1 = int32((*s_symbol)(unsafe.Pointer(*(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(sym)).Frefer + uintptr(i)*8)))).Fusage)&int32(uNATIVE) == 0; !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+7202, __ccgo_ts+104, int32(5809), uintptr(unsafe.Pointer(&__func__53)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* a native function cannot refer to a user-function */
			*(*uintptr)(__ccgo_ptr(rsourcesym)) = sym
			*(*uintptr)(__ccgo_ptr(rsourcesym + libc.UintptrFromInt32(1)*8)) = libc.UintptrFromInt32(0)
			stkpos = 0
			for {
				if !(*(*uintptr)(__ccgo_ptr(sourcesym + uintptr(stkpos)*8)) != libc.UintptrFromInt32(0)) {
					break
				}
				if *(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(sym)).Frefer + uintptr(i)*8)) == *(*uintptr)(__ccgo_ptr(sourcesym + uintptr(stkpos)*8)) { /* recursion detection */
					*(*int32)(recursion) = int32(1)
					goto break_recursion /* recursion was detected, quit loop */
				} /* if */
				goto _9
			_9:
				;
				stkpos = stkpos + 1
			} /* for */
			/* add this symbol to the stack */
			*(*uintptr)(__ccgo_ptr(sourcesym + uintptr(stkpos)*8)) = sym
			*(*uintptr)(__ccgo_ptr(sourcesym + uintptr(stkpos+int32(1))*8)) = libc.UintptrFromInt32(0)
			/* check size of callee */
			size = max_stacksize_recurse(tls, sourcesym, *(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(sym)).Frefer + uintptr(i)*8)), rsourcesym+uintptr(1)*8, *(*int64)(unsafe.Pointer(sym + 112)), pubfuncparams, recursion)
			if maxsize < size {
				maxsize = size
			}
			/* remove this symbol from the stack */
			*(*uintptr)(__ccgo_ptr(sourcesym + uintptr(stkpos)*8)) = libc.UintptrFromInt32(0)
		} /* if */
		goto _6
	_6:
		;
		i = i + 1
	} /* for */
	goto break_recursion
break_recursion:
	;
	if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uPUBLIC) != 0 {
		/* Find out how many parameters a public function has, then see if this
		 * is bigger than some maximum
		 */
		arg = *(*uintptr)(unsafe.Pointer(sym + 120))
		count = 0
		if v1 = arg != uintptr(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+7240, __ccgo_ts+104, int32(5837), uintptr(unsafe.Pointer(&__func__53)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		for int32((*arginfo)(unsafe.Pointer(arg)).Fident) != 0 {
			count = count + 1
			arg += 160
		} /* while */
		if v1 = pubfuncparams != nil; !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+7249, __ccgo_ts+104, int32(5842), uintptr(unsafe.Pointer(&__func__53)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if count > *(*int32)(pubfuncparams) {
			*(*int32)(pubfuncparams) = count
		}
	} /* if */
	return maxsize + basesize
}

var __func__53 = [22]int8{'m', 'a', 'x', '_', 's', 't', 'a', 'c', 'k', 's', 'i', 'z', 'e', '_', 'r', 'e', 'c', 'u', 'r', 's', 'e'}

func max_stacksize(tls *libc.TLS, root uintptr, recursion unsafe.Pointer) (r int64) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var i, maxparams, numfunctions, recursion_detected int32
	var maxsize, size int64
	var rsymstack, sym, symstack uintptr
	var v1 bool
	_, _, _, _, _, _, _, _, _, _ = i, maxparams, maxsize, numfunctions, recursion_detected, rsymstack, size, sym, symstack, v1
	if v1 = root != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+7268, __ccgo_ts+104, int32(5867), uintptr(unsafe.Pointer(&__func__54)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = recursion != nil; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+7152, __ccgo_ts+104, int32(5868), uintptr(unsafe.Pointer(&__func__54)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	/* count number of functions (for allocating the stack for recursion detection) */
	numfunctions = 0
	sym = (*symbol)(unsafe.Pointer(root)).Fnext
	for {
		if !(sym != libc.UintptrFromInt32(0)) {
			break
		}
		if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN) {
			if v1 = (*symbol)(unsafe.Pointer(sym)).Fcompound == 0; !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+7281, __ccgo_ts+104, int32(5873), uintptr(unsafe.Pointer(&__func__54)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uNATIVE) == 0 {
				numfunctions = numfunctions + 1
			}
		} /* if */
		goto _3
	_3:
		;
		sym = (*symbol)(unsafe.Pointer(sym)).Fnext
	} /* if */
	/* allocate function symbol stack */
	symstack = libc.Xmalloc(tls, libc.Uint64FromInt32(numfunctions+libc.Int32FromInt32(1))*uint64(8))
	rsymstack = libc.Xmalloc(tls, libc.Uint64FromInt32(numfunctions+libc.Int32FromInt32(1))*uint64(8))
	if symstack == libc.UintptrFromInt32(0) || rsymstack == libc.UintptrFromInt32(0) {
		error1(tls, int32(103), 0)
	} /* insufficient memory (fatal error) */
	libc.Xmemset(tls, symstack, 0, libc.Uint64FromInt32(numfunctions+libc.Int32FromInt32(1))*uint64(8))
	libc.Xmemset(tls, rsymstack, 0, libc.Uint64FromInt32(numfunctions+libc.Int32FromInt32(1))*uint64(8))
	maxsize = 0
	maxparams = 0
	*(*int32)(recursion) = 0 /* assume no recursion */
	sym = (*symbol)(unsafe.Pointer(root)).Fnext
	for {
		if !(sym != libc.UintptrFromInt32(0)) {
			break
		}
		/* drop out if this is not a user-implemented function */
		if int32((*symbol)(unsafe.Pointer(sym)).Fident) != int32(iFUNCTN) || int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uNATIVE) != 0 {
			goto _5
		}
		/* accumulate stack size for this symbol */
		*(*uintptr)(__ccgo_ptr(symstack)) = sym
		if v1 = *(*uintptr)(__ccgo_ptr(symstack + 1*8)) == libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+7300, __ccgo_ts+104, int32(5896), uintptr(unsafe.Pointer(&__func__54)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		recursion_detected = 0
		size = max_stacksize_recurse(tls, symstack, sym, rsymstack, 0, unsafe.Pointer(&maxparams), unsafe.Pointer(&recursion_detected))
		if recursion_detected != 0 {
			if *(*uintptr)(__ccgo_ptr(rsymstack + 1*8)) == libc.UintptrFromInt32(0) {
				pc_printf(tls, __ccgo_ts+7320, libc.VaList(bp+8, sym+16))
			} else {
				pc_printf(tls, __ccgo_ts+7375, libc.VaList(bp+8, sym+16))
				pc_printf(tls, __ccgo_ts+7433, libc.VaList(bp+8, sym+16))
				i = int32(1)
				for {
					if !(*(*uintptr)(__ccgo_ptr(rsymstack + uintptr(i)*8)) != libc.UintptrFromInt32(0)) {
						break
					}
					pc_printf(tls, __ccgo_ts+7437, libc.VaList(bp+8, *(*uintptr)(__ccgo_ptr(rsymstack + uintptr(i)*8))+16))
					goto _7
				_7:
					;
					i = i + 1
				}
				pc_printf(tls, __ccgo_ts+7444, libc.VaList(bp+8, sym+16))
			}
			*(*int32)(recursion) = recursion_detected
		}
		if v1 = size >= 0; !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+7451, __ccgo_ts+104, int32(5914), uintptr(unsafe.Pointer(&__func__54)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if maxsize < size {
			maxsize = size
		}
		goto _5
	_5:
		;
		sym = (*symbol)(unsafe.Pointer(sym)).Fnext
	} /* for */
	libc.Xfree(tls, symstack)
	libc.Xfree(tls, rsymstack)
	maxsize = maxsize + 1 /* +1 because a zero cell is always pushed on top
	 * of the stack to catch stack overwrites */
	return maxsize + int64(maxparams+libc.Int32FromInt32(1)) /* +1 because # of parameters is always pushed on entry */
}

var __func__54 = [14]int8{'m', 'a', 'x', '_', 's', 't', 'a', 'c', 'k', 's', 'i', 'z', 'e'}

const COMMENT_LIMIT = 100
const COMMENT_MARGIN = 40
const CTRL_CHAR1 = '^'
const FIXEDTAG1 = "0x40000000Lu"
const FP_FAST_FMA = 1
const FP_FAST_FMAF = 1
const FP_ILOGB0 = "FP_ILOGBNAN"
const FP_INFINITE = 1
const FP_NAN = 0
const FP_NORMAL = 4
const FP_SUBNORMAL = 3
const FP_ZERO = 2
const HANDLED_ELSE = 4
const HUGE = 3.40282346638528859812e+38
const HUGE_VALF = "INFINITY"
const INT32_MAX1 = 0x7fffffff
const INT_MAX1 = 0x7fffffff
const ISPACKED = 4
const MATH_ERREXCEPT = 2
const MATH_ERRNO = 1
const M_1_PI = 0.31830988618379067154
const M_2_PI = 0.63661977236758134308
const M_2_SQRTPI = 1.12837916709551257390
const M_E = 2.7182818284590452354
const M_LN10 = 2.30258509299404568402
const M_LN2 = 0.69314718055994530942
const M_LOG10E = 0.43429448190325182765
const M_LOG2E = 1.4426950408889634074
const M_PI = 3.14159265358979323846
const M_PI_2 = 1.57079632679489661923
const M_PI_4 = 0.78539816339744830962
const M_SQRT1_2 = 0.70710678118654752440
const M_SQRT2 = 1.41421356237309504880
const PARSEMODE = 2
const PREPROC_TERM1 = 127
const PUBLICTAG1 = "0x80000000Lu"
const P_tmpdir1 = "/tmp"
const RAWMODE = 1
const SHRT_MAX1 = 0x7fff
const SKIPMODE = 1
const UTF8MODE = 2
const flgDEPRECATED1 = 0x01
const math_errhandling = 2
const sDOCSEP1 = 0x01
const sENDREORDER1 = 0x02
const sEXPRSTART1 = 0x80
const sSTARTREORDER1 = 0x01
const uCONST1 = 0x08
const uMISSING1 = 128
const uPUBLIC1 = 0x10
const uRETNONE1 = 0x10
const uRETVALUE1 = 0x04
const uSTOCK1 = 0x40
const uVISITED1 = 256

type float_t = float32

type double_t = float64

var icomment int16   /* currently in multiline comment? */
var ifstack [32]int8 /* "#if" stack */
var iflevel int16    /* nesting level if #if/#else/#endif */
var skiplevel int16  /* level at which we started skipping (including nested #if .. #endif) */
var term_expr = [1]uint8{}
var listline = -int32(1) /* "current line" for the list file */

// C documentation
//
//	/*  pushstk & popstk
//	 *
//	 *  Uses a LIFO stack to store information. The stack is used by doinclude(),
//	 *  doswitch() (to hold the state of "swactive") and some other routines.
//	 *
//	 *  Porting note: I made the bold assumption that an integer will not be
//	 *  larger than a pointer (it may be smaller). That is, the stack element
//	 *  is typedef'ed as a pointer type, but I also store integers on it. See
//	 *  SC.H for "stkitem"
//	 *
//	 *  Global references: stack,stkidx,stktop (private to pushstk(), popstk()
//	 *                     and clearstk())
//	 */
var stack = libc.UintptrFromInt32(0)
var stkidx = int32(0)
var stktop = int32(0)

func pushstk(tls *libc.TLS, val stkitem) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var newsize, v2 int32
	var newstack uintptr
	var v1 bool
	_, _, _, _ = newsize, newstack, v1, v2
	if v1 = stkidx <= stktop; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+7866, __ccgo_ts+7881, int32(79), uintptr(unsafe.Pointer(&__func__55)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if stkidx == stktop {
		if stktop == 0 {
			v2 = int32(16)
		} else {
			v2 = int32(2) * stktop
		}
		newsize = v2
		/* try to resize the stack */
		if v1 = newsize > stktop; !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+7887, __ccgo_ts+7881, int32(84), uintptr(unsafe.Pointer(&__func__55)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		newstack = libc.Xmalloc(tls, libc.Uint64FromInt32(newsize)*uint64(8))
		if newstack == libc.UintptrFromInt32(0) {
			error1(tls, int32(102), libc.VaList(bp+8, __ccgo_ts+7902))
		} /* stack overflow (recursive include?) */
		/* swap the stacks */
		libc.Xmemcpy(tls, newstack, stack, libc.Uint64FromInt32(stkidx)*uint64(8))
		libc.Xfree(tls, stack)
		stack = newstack
		stktop = newsize
	} /* if */
	if v1 = stkidx < stktop; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+7915, __ccgo_ts+7881, int32(94), uintptr(unsafe.Pointer(&__func__55)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	*(*stkitem)(__ccgo_ptr(stack + uintptr(stkidx)*8)) = val
	stkidx = stkidx + int32(1)
}

var __func__55 = [8]int8{'p', 'u', 's', 'h', 's', 't', 'k'}

func popstk(tls *libc.TLS) (r stkitem) {
	var s stkitem
	var v1 bool
	_, _ = s, v1
	if stkidx == 0 {
		*(*int32)(unsafe.Pointer(&s)) = -int32(1) /* stack is empty */
		return s
	} /* if */
	stkidx = stkidx - 1
	if v1 = stack != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+7929, __ccgo_ts+7881, int32(107), uintptr(unsafe.Pointer(&__func__56)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	return *(*stkitem)(__ccgo_ptr(stack + uintptr(stkidx)*8))
}

var __func__56 = [7]int8{'p', 'o', 'p', 's', 't', 'k'}

func clearstk(tls *libc.TLS) {
	var v1 bool
	_ = v1
	if v1 = stack != libc.UintptrFromInt32(0) || stktop == 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+7941, __ccgo_ts+7881, int32(113), uintptr(unsafe.Pointer(&__func__57)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if stack != libc.UintptrFromInt32(0) {
		libc.Xfree(tls, stack)
		stack = libc.UintptrFromInt32(0)
		stktop = 0
	} /* if */
	if v1 = stktop == 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+7966, __ccgo_ts+7881, int32(119), uintptr(unsafe.Pointer(&__func__57)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
}

var __func__57 = [9]int8{'c', 'l', 'e', 'a', 'r', 's', 't', 'k'}

func plungequalifiedfile(tls *libc.TLS, name uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var ext, fp uintptr
	var ext_idx int32
	var s_, s_1, s_2, s_3, s_4, s_5, s_6 stkitem
	var v1 bool
	_, _, _, _, _, _, _, _, _, _, _ = ext, ext_idx, fp, s_, s_1, s_2, s_3, s_4, s_5, s_6, v1
	ext_idx = 0
	for cond := true; cond; cond = fp == libc.UintptrFromInt32(0) && libc.Uint64FromInt32(ext_idx) < libc.Uint64FromInt64(24)/libc.Uint64FromInt64(8) {
		fp = pc_opensrc(tls, name)
		ext = libc.Xstrchr(tls, name, int32('\000')) /* save position */
		if fp == libc.UintptrFromInt32(0) {
			/* try to append an extension */
			libc.Xstrcpy(tls, ext, extensions[ext_idx])
			fp = pc_opensrc(tls, name)
			if fp == libc.UintptrFromInt32(0) {
				*(*int8)(__ccgo_ptr(ext)) = int8('\000')
			} /* on failure, restore filename */
		} /* if */
		ext_idx = ext_idx + 1
	}
	if fp == libc.UintptrFromInt32(0) {
		*(*int8)(__ccgo_ptr(ext)) = int8('\000') /* restore filename */
		return FALSE
	} /* if */
	if sc_showincludes != 0 && sc_status == int32(statFIRST) {
		libc.Xfprintf(tls, libc.Xstdout, __ccgo_ts+7987, libc.VaList(bp+8, name))
	}
	*(*uintptr)(unsafe.Pointer(&s_)) = inpf
	pushstk(tls, s_)
	*(*uintptr)(unsafe.Pointer(&s_1)) = inpfname
	pushstk(tls, s_1) /* pointer to current file name */
	*(*uintptr)(unsafe.Pointer(&s_2)) = curlibrary
	pushstk(tls, s_2)
	*(*int32)(unsafe.Pointer(&s_3)) = int32(iflevel)
	pushstk(tls, s_3)
	if v1 = !(int32(skiplevel) > 0 && int32(ifstack[int32(skiplevel)-int32(1)])&int32(SKIPMODE) == int32(SKIPMODE)); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+8013, __ccgo_ts+7881, int32(153), uintptr(unsafe.Pointer(&__func__58)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = int32(skiplevel) == int32(iflevel); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+8023, __ccgo_ts+7881, int32(154), uintptr(unsafe.Pointer(&__func__58)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* these two are always the same when "parsing" */
	*(*int32)(unsafe.Pointer(&s_4)) = int32(icomment)
	pushstk(tls, s_4)
	*(*int32)(unsafe.Pointer(&s_5)) = int32(fcurrent)
	pushstk(tls, s_5)
	*(*int32)(unsafe.Pointer(&s_6)) = fline
	pushstk(tls, s_6)
	inpfname = duplicatestring(tls, name) /* set name of include file */
	if inpfname == libc.UintptrFromInt32(0) {
		error1(tls, int32(103), 0)
	} /* insufficient memory */
	inpf = fp /* set input file pointer to include file */
	fnumber = fnumber + 1
	fline = 0 /* set current line number to 0 */
	fcurrent = fnumber
	icomment = 0                    /* not in a comment */
	insert_dbgfile(tls, inpfname)   /* attach to debug information */
	insert_inputfile(tls, inpfname) /* save for the error system */
	if v1 = sc_status == int32(statFIRST) || libc.Xstrcmp(tls, get_inputfile(tls, int32(fcurrent)), inpfname) == 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+8042, __ccgo_ts+7881, int32(168), uintptr(unsafe.Pointer(&__func__58)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	setfiledirect(tls, inpfname) /* (optionally) set in the list file */
	listline = -int32(1)         /* force a #line directive when changing the file */
	return int32(TRUE)
}

var __func__58 = [20]int8{'p', 'l', 'u', 'n', 'g', 'e', 'q', 'u', 'a', 'l', 'i', 'f', 'i', 'e', 'd', 'f', 'i', 'l', 'e'}

var extensions = [3]uintptr{
	0: __ccgo_ts + 7976,
	1: __ccgo_ts + 849,
	2: __ccgo_ts + 7981,
}

func plungefile(tls *libc.TLS, name uintptr, try_currentpath int32, try_includepaths int32) (r int32) {
	bp := tls.Alloc(8192)
	defer tls.Free(8192)
	var i, len1, result int32
	var ptr, ptr1, v1 uintptr
	var v4 bool
	var _ /* path at bp+0 */ [4096]int8
	var _ /* path at bp+4096 */ [4096]int8
	_, _, _, _, _, _, _ = i, len1, ptr, ptr1, result, v1, v4
	result = FALSE
	if try_currentpath != 0 {
		result = plungequalifiedfile(tls, name)
		if !(result != 0) {
			v1 = libc.Xstrrchr(tls, inpfname, int32('/'))
			ptr = v1
			if v1 != uintptr(0) {
				len1 = int32(int64(ptr)-int64(inpfname)) + int32(1)
				if libc.Uint64FromInt32(len1)+libc.Xstrlen(tls, name) < uint64(PATH_MAX) {
					libc.Xstrncpy(tls, bp, inpfname, libc.Uint64FromInt32(len1))
					libc.Xstrcpy(tls, bp+uintptr(len1), name)
					result = plungequalifiedfile(tls, bp)
				} /* if */
			} /* if */
		} /* if */
	} /* if */
	if try_includepaths != 0 && int32(*(*int8)(__ccgo_ptr(name))) != int32('/') {
		i = 0
		for {
			if v4 = !(result != 0); v4 {
				v1 = get_path(tls, i)
				ptr1 = v1
			}
			if !(v4 && v1 != libc.UintptrFromInt32(0)) {
				break
			}
			libc.Xstrncpy(tls, bp+4096, ptr1, uint64(4096))
			(*(*[4096]int8)(__ccgo_ptr(bp + 4096)))[libc.Uint64FromInt64(4096)-libc.Uint64FromInt32(1)] = int8('\000') /* force '\0' termination */
			libc.Xstrncat(tls, bp+4096, name, uint64(4096)-libc.Xstrlen(tls, bp+4096)-uint64(1))
			(*(*[4096]int8)(__ccgo_ptr(bp + 4096)))[libc.Uint64FromInt64(4096)-libc.Uint64FromInt32(1)] = int8('\000')
			result = plungequalifiedfile(tls, bp+4096)
			goto _2
		_2:
			;
			i = i + 1
		} /* while */
	} /* if */
	return result
}

func check_empty(tls *libc.TLS, lptr uintptr) {
	/* verifies that the string contains only whitespace */
	for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
		lptr = lptr + 1
	}
	if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
		error1(tls, int32(38), 0)
	} /* extra characters on line */
}

// C documentation
//
//	/*  doinclude
//	 *
//	 *  Gets the name of an include file, pushes the old file on the stack and
//	 *  sets some options. This routine doesn't use lex(), since lex() doesn't
//	 *  recognize file names (and directories).
//	 *
//	 *  Global references: inpf     (altered)
//	 *                     inpfname (altered)
//	 *                     fline    (altered)
//	 *                     lptr     (altered)
//	 */
func doinclude(tls *libc.TLS, silent int32) {
	bp := tls.Alloc(4112)
	defer tls.Free(4112)
	var c int8
	var i, result, v1 int32
	var v3 uintptr
	var v4 bool
	var _ /* name at bp+0 */ [4096]int8
	_, _, _, _, _, _ = c, i, result, v1, v3, v4
	for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') { /* skip leading whitespace */
		lptr = lptr + 1
	}
	if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('<') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('"') {
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('"') {
			v1 = int32('"')
		} else {
			v1 = int32('>')
		}
		c = int8(v1) /* termination character */
		lptr = lptr + 1
		for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') { /* skip whitespace after quote */
			lptr = lptr + 1
		}
	} else {
		c = int8('\000')
	} /* if */
	i = 0
	for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32(c) && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') && libc.Uint64FromInt32(i) < libc.Uint64FromInt64(4096)-libc.Uint64FromInt32(1) { /* find the end of the string */
		v1 = i
		i = i + 1
		v3 = lptr
		lptr = lptr + 1
		(*(*[4096]int8)(__ccgo_ptr(bp)))[v1] = libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(v3)))
	}
	for i > 0 && int32((*(*[4096]int8)(__ccgo_ptr(bp)))[i-int32(1)]) <= int32(' ') {
		i = i - 1
	} /* strip trailing whitespace */
	if v4 = i >= 0 && libc.Uint64FromInt32(i) < uint64(4096); !v4 {
		libc.X__assert_fail(tls, __ccgo_ts+8115, __ccgo_ts+7881, int32(254), uintptr(unsafe.Pointer(&__func__59)))
	}
	_ = v4 || libc.Bool(libc.Int32FromInt32(0) != 0)
	(*(*[4096]int8)(__ccgo_ptr(bp)))[i] = int8('\000')                /* zero-terminate the string */
	if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32(c) { /* verify correct string termination */
		error1(tls, int32(37), 0) /* invalid string */
		return
	} /* if */
	if int32(c) != int32('\000') {
		check_empty(tls, lptr+uintptr(1))
	} /* verify that the rest of the line is whitespace */
	/* Include files between "..." or without quotes are read from the current
	 * directory, or from a list of "include directories". Include files
	 * between <...> are only read from the list of include directories.
	 */
	result = plungefile(tls, bp, libc.BoolInt32(int32(c) != int32('>')), int32(TRUE))
	if !(result != 0) && !(silent != 0) {
		error1(tls, int32(100), libc.VaList(bp+4104, bp))
	} /* cannot read from ... (fatal error) */
	if result != 0 {
		inst_file_name(tls, bp, FALSE)
	}
}

var __func__59 = [10]int8{'d', 'o', 'i', 'n', 'c', 'l', 'u', 'd', 'e'}

// C documentation
//
//	/*  readline
//	 *
//	 *  Reads in a new line from the input file pointed to by "inpf". readline()
//	 *  concatenates lines that end with a \ with the next line. If no more data
//	 *  can be read from the file, readline() attempts to pop off the previous file
//	 *  from the stack. If that fails too, it sets "freading" to 0.
//	 *
//	 *  Global references: inpf,fline,inpfname,freading,icomment (altered)
//	 */
func readline(tls *libc.TLS, line uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var cont, i, num int32
	var ptr, ptr1, sym, v7 uintptr
	var v1 bool
	var v3 stkitem
	_, _, _, _, _, _, _, _, _ = cont, i, num, ptr, ptr1, sym, v1, v3, v7
	if lptr == uintptr(unsafe.Pointer(&term_expr)) {
		return
	}
	num = int32(sLINEMAX)
	cont = FALSE
	for cond := true; cond; cond = num >= 0 && cont != 0 {
		if inpf == libc.UintptrFromInt32(0) || pc_eofsrc(tls, inpf) != 0 {
			if cont != 0 {
				error1(tls, int32(49), 0)
			} /* invalid line continuation */
			if inpf != libc.UintptrFromInt32(0) && inpf != inpf_org {
				pc_closesrc(tls, inpf)
			}
			*(*stkitem)(unsafe.Pointer(bp)) = popstk(tls)
			i = *(*int32)(unsafe.Pointer(bp))
			if i == -int32(1) { /* All's done; popstk() returns "stack is empty" */
				freading = FALSE
				*(*uint8)(__ccgo_ptr(line)) = uint8('\000')
				/* when there is nothing more to read, the #if/#else stack should
				 * be empty and we should not be in a comment
				 */
				if v1 = int32(iflevel) >= 0; !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+8137, __ccgo_ts+7881, int32(310), uintptr(unsafe.Pointer(&__func__60)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if int32(iflevel) > 0 {
					error1(tls, int32(1), libc.VaList(bp+40, __ccgo_ts+7727, __ccgo_ts+8148))
				} else {
					if int32(icomment) != 0 {
						error1(tls, int32(1), libc.VaList(bp+40, __ccgo_ts+8162, __ccgo_ts+8148))
					}
				}
				return
			} /* if */
			fline = i
			*(*stkitem)(unsafe.Pointer(bp + 8)) = popstk(tls)
			fcurrent = int16(*(*int32)(unsafe.Pointer(bp + 8)))
			*(*stkitem)(unsafe.Pointer(bp + 16)) = popstk(tls)
			icomment = int16(*(*int32)(unsafe.Pointer(bp + 16)))
			*(*stkitem)(unsafe.Pointer(bp + 24)) = popstk(tls)
			iflevel = int16(*(*int32)(unsafe.Pointer(bp + 24)))
			skiplevel = iflevel /* this condition held before including the file */
			if v1 = !(int32(skiplevel) > 0 && int32(ifstack[int32(skiplevel)-int32(1)])&int32(SKIPMODE) == int32(SKIPMODE)); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+8013, __ccgo_ts+7881, int32(322), uintptr(unsafe.Pointer(&__func__60)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* idem ditto */
			v3 = popstk(tls)
			curlibrary = v3.Fpv
			libc.Xfree(tls, inpfname) /* return memory allocated for the include file name */
			v3 = popstk(tls)
			inpfname = v3.Fpv
			v3 = popstk(tls)
			inpf = v3.Fpv
			insert_dbgfile(tls, inpfname)
			setfiledirect(tls, inpfname)
			inst_file_name(tls, inpfname, int32(TRUE))
			if v1 = sc_status == int32(statFIRST) || libc.Xstrcmp(tls, get_inputfile(tls, int32(fcurrent)), inpfname) == 0; !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+8165, __ccgo_ts+7881, int32(332), uintptr(unsafe.Pointer(&__func__60)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			listline = -int32(1) /* force a #line directive when changing the file */
		} /* if */
		if pc_readsrc(tls, inpf, line, num) == libc.UintptrFromInt32(0) {
			*(*uint8)(__ccgo_ptr(line)) = uint8('\000') /* delete line */
			cont = FALSE
		} else {
			/* check whether to erase leading spaces */
			if cont != 0 {
				ptr1 = line
				for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr1))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr1))) != int32('\000') {
					ptr1 = ptr1 + 1
				}
				if ptr1 != line {
					libc.Xmemmove(tls, line, ptr1, libc.Xstrlen(tls, ptr1)+uint64(1))
				}
			} /* if */
			cont = FALSE
			/* check whether a full line was read */
			if libc.Xstrchr(tls, line, int32('\n')) == libc.UintptrFromInt32(0) && !(pc_eofsrc(tls, inpf) != 0) {
				error1(tls, int32(75), 0)
			} /* line too long */
			/* check if the next line must be concatenated to this line */
			v7 = libc.Xstrchr(tls, line, int32('\n'))
			ptr = v7
			if v7 == libc.UintptrFromInt32(0) {
				ptr = libc.Xstrchr(tls, line, int32('\r'))
			}
			if ptr != libc.UintptrFromInt32(0) && ptr > line {
				if v1 = libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr + libc.UintptrFromInt32(1)))) == int32('\000'); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+8233, __ccgo_ts+7881, int32(356), uintptr(unsafe.Pointer(&__func__60)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* '\n' or '\r' should be last in the string */
				for ptr > line && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) <= int32(' ') {
					ptr = ptr - 1
				} /* skip trailing whitespace */
				if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) == int32('\\') {
					cont = int32(TRUE)
					/* set '\a' at the position of '\\' to make it possible to check
					 * for a line continuation in a single line comment (error 49)
					 */
					v7 = ptr
					ptr = ptr + 1
					*(*uint8)(__ccgo_ptr(v7)) = uint8('\a')
					*(*uint8)(__ccgo_ptr(ptr)) = uint8('\000') /* erase '\n' (and any trailing whitespace) */
				} /* if */
			} /* if */
			num = libc.Int32FromUint64(uint64(num) - libc.Xstrlen(tls, line))
			line = line + uintptr(libc.Xstrlen(tls, line))
		} /* if */
		fline = fline + int32(1)
		sym = findconst(tls, __ccgo_ts+2969)
		if v1 = sym != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+7881, int32(373), uintptr(unsafe.Pointer(&__func__60)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		(*symbol)(unsafe.Pointer(sym)).Faddr = fline
	}
}

var __func__60 = [9]int8{'r', 'e', 'a', 'd', 'l', 'i', 'n', 'e'}

// C documentation
//
//	/*  stripcom
//	 *
//	 *  Replaces all comments from the line by space characters. It updates
//	 *  a global variable ("icomment") for multiline comments.
//	 *
//	 *  This routine also supports the C++ extension for single line comments.
//	 *  These comments are started with "//" and end at the end of the line.
//	 *
//	 *  The function also detects (and manages) "documentation comments". The
//	 *  global variable "icomment" is set to 2 for documentation comments.
//	 *
//	 *  Global references: icomment  (private to "stripcom")
//	 */
func stripcom(tls *libc.TLS, line uintptr) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var c int8
	var commentidx, singleline, skipstar, v2, v3 int32
	var end, str, v4 uintptr
	var v1 bool
	var _ /* comment at bp+0 */ [140]int8
	_, _, _, _, _, _, _, _, _, _ = c, commentidx, end, singleline, skipstar, str, v1, v2, v3, v4
	commentidx = 0
	skipstar = int32(TRUE)
	singleline = prev_singleline
	prev_singleline = FALSE /* preset */
	for *(*uint8)(__ccgo_ptr(line)) != 0 {
		if int32(icomment) != 0 {
			if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line))) == int32('*') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line + libc.UintptrFromInt32(1)))) == int32('/') {
				if int32(icomment) == int32(2) {
					if v1 = commentidx < libc.Int32FromInt32(COMMENT_LIMIT)+libc.Int32FromInt32(COMMENT_MARGIN); !v1 {
						libc.X__assert_fail(tls, __ccgo_ts+8248, __ccgo_ts+7881, int32(411), uintptr(unsafe.Pointer(&__func__61)))
					}
					_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
					(*(*[140]int8)(__ccgo_ptr(bp)))[commentidx] = int8('\000')
					if libc.Xstrlen(tls, bp) > uint64(0) {
						insert_docstring(tls, bp)
					}
				} /* if */
				icomment = 0                             /* comment has ended */
				*(*uint8)(__ccgo_ptr(line)) = uint8(' ') /* replace '*' and '/' characters by spaces */
				*(*uint8)(__ccgo_ptr(line + libc.UintptrFromInt32(1))) = uint8(' ')
				line = line + uintptr(2)
			} else {
				if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line))) == int32('/') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line + libc.UintptrFromInt32(1)))) == int32('*') {
					error1(tls, int32(216), 0)
				} /* nested comment */
				/* collect the comment characters in a string */
				if int32(icomment) == int32(2) {
					if skipstar != 0 && (libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line))) != int32('\000') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line))) <= int32(' ') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line))) == int32('*')) {
						/* ignore leading whitespace and '*' characters */
					} else {
						if commentidx < libc.Int32FromInt32(COMMENT_LIMIT)+libc.Int32FromInt32(COMMENT_MARGIN)-libc.Int32FromInt32(1) {
							v2 = commentidx
							commentidx = commentidx + 1
							if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line))) != int32('\n') {
								v3 = libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line)))
							} else {
								v3 = int32(' ')
							}
							(*(*[140]int8)(__ccgo_ptr(bp)))[v2] = int8(v3)
							if commentidx > int32(COMMENT_LIMIT) && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line))) != int32('\000') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line))) <= int32(' ') {
								(*(*[140]int8)(__ccgo_ptr(bp)))[commentidx] = int8('\000')
								insert_docstring(tls, bp)
								commentidx = 0
							} /* if */
							skipstar = FALSE
						}
					} /* if */
				} /* if */
				*(*uint8)(__ccgo_ptr(line)) = uint8(' ') /* replace comments by spaces */
				line = line + uintptr(1)
			} /* if */
		} else {
			if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line))) == int32('/') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line + libc.UintptrFromInt32(1)))) == int32('*') {
				icomment = int16(1) /* start comment */
				/* there must be two "*" behind the slash and then white space */
				if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line + libc.UintptrFromInt32(2)))) == int32('*') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line + libc.UintptrFromInt32(3)))) <= int32(' ') {
					/* if we are not in a function, we must attach the previous block
					 * to the global documentation
					 */
					if curfunc == libc.UintptrFromInt32(0) && get_docstring(tls, 0) != libc.UintptrFromInt32(0) {
						sc_attachdocumentation(tls, libc.UintptrFromInt32(0))
					}
					icomment = int16(2) /* documentation comment */
				} /* if */
				commentidx = 0
				skipstar = int32(TRUE)
				*(*uint8)(__ccgo_ptr(line)) = uint8(' ') /* replace '/' and '*' characters by spaces */
				*(*uint8)(__ccgo_ptr(line + libc.UintptrFromInt32(1))) = uint8(' ')
				line = line + uintptr(2)
				if int32(icomment) == int32(2) {
					v4 = line
					line = line + 1
					*(*uint8)(__ccgo_ptr(v4)) = uint8(' ')
				}
			} else {
				if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line))) == int32('/') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line + libc.UintptrFromInt32(1)))) == int32('/') { /* comment to end of line */
					if libc.Xstrchr(tls, line, int32('\a')) != libc.UintptrFromInt32(0) {
						error1(tls, int32(49), 0)
					} /* invalid line continuation */
					if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line + libc.UintptrFromInt32(2)))) == int32('/') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line + libc.UintptrFromInt32(3)))) <= int32(' ') {
						/* documentation comment */
						str = line + uintptr(3)
						for int32(*(*int8)(__ccgo_ptr(str))) <= int32(' ') && int32(*(*int8)(__ccgo_ptr(str))) != int32('\000') {
							str = str + 1
						} /* skip leading whitespace */
						v4 = libc.Xstrrchr(tls, str, int32('\n'))
						end = v4
						if v4 != libc.UintptrFromInt32(0) {
							*(*int8)(__ccgo_ptr(end)) = int8('\000')
						} /* erase trailing '\n' */
						/* if there is a disjunct block, we may need to attach the previous
						 * block to the global documentation
						 */
						if !(singleline != 0) && curfunc == libc.UintptrFromInt32(0) && get_docstring(tls, 0) != libc.UintptrFromInt32(0) {
							sc_attachdocumentation(tls, libc.UintptrFromInt32(0))
						}
						insert_docstring(tls, str)
						prev_singleline = int32(TRUE)
					} /* if */
					v4 = line
					line = line + 1
					*(*uint8)(__ccgo_ptr(v4)) = uint8('\n')     /* put "newline" at first slash */
					*(*uint8)(__ccgo_ptr(line)) = uint8('\000') /* put "zero-terminator" at second slash */
				} else {
					if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line))) == int32('"') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line))) == int32('\'') { /* leave literals unaltered */
						c = libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(line))) /* ending quote, single or double */
						line = line + uintptr(1)
						for (libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line))) != int32(c) || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line - libc.UintptrFromInt32(1)))) == int32(sc_ctrlchar)) && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line))) != int32('\000') {
							line = line + uintptr(1)
						}
						line = line + uintptr(1) /* skip final quote */
					} else {
						line = line + uintptr(1)
					} /* if */
				}
			} /* if */
		} /* if */
	} /* while */
	if int32(icomment) == int32(2) {
		if v1 = commentidx < libc.Int32FromInt32(COMMENT_LIMIT)+libc.Int32FromInt32(COMMENT_MARGIN); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+8248, __ccgo_ts+7881, int32(502), uintptr(unsafe.Pointer(&__func__61)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		(*(*[140]int8)(__ccgo_ptr(bp)))[commentidx] = int8('\000')
		if libc.Xstrlen(tls, bp) > uint64(0) {
			insert_docstring(tls, bp)
		}
	} /* if */
}

var __func__61 = [9]int8{'s', 't', 'r', 'i', 'p', 'c', 'o', 'm'}

var prev_singleline int32

// C documentation
//
//	/*  btoi
//	 *
//	 *  Attempts to interpret a numeric symbol as a boolean value. On success
//	 *  it returns the number of characters processed (so the line pointer can be
//	 *  adjusted) and the value is stored in "val". Otherwise it returns 0 and
//	 *  "val" is garbage.
//	 *
//	 *  A boolean value must start with "0b"
//	 */
func btoi(tls *libc.TLS, val unsafe.Pointer, curptr uintptr) (r int32) {
	var ptr uintptr
	_ = ptr
	*(*cell)(val) = 0
	ptr = curptr
	if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) == int32('0') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr + libc.UintptrFromInt32(1)))) == int32('b') {
		ptr = ptr + uintptr(2)
		for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) == int32('0') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) == int32('1') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) == int32('_') {
			if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) != int32('_') {
				*(*cell)(val) = *(*cell)(val)<<libc.Int32FromInt32(1) | (libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) - int32('0'))
			}
			ptr = ptr + 1
		} /* while */
	} else {
		return 0
	} /* if */
	if alphanum(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(ptr)))) != 0 { /* number must be delimited by non-alphanumeric char */
		return 0
	} else {
		return int32(int64(ptr) - int64(curptr))
	}
}

// C documentation
//
//	/*  dtoi
//	 *
//	 *  Attempts to interpret a numeric symbol as a decimal value. On success
//	 *  it returns the number of characters processed and the value is stored in
//	 *  "val". Otherwise it returns 0 and "val" is garbage.
//	 */
func dtoi(tls *libc.TLS, val unsafe.Pointer, curptr uintptr) (r int32) {
	var ptr uintptr
	_ = ptr
	*(*cell)(val) = 0
	ptr = curptr
	if !(libc.BoolInt32(uint32(*(*uint8)(__ccgo_ptr(ptr)))-libc.Uint32FromUint8('0') < libc.Uint32FromInt32(10)) != 0) { /* should start with digit */
		return 0
	}
	for libc.BoolInt32(uint32(*(*uint8)(__ccgo_ptr(ptr)))-uint32('0') < uint32(10)) != 0 || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) == int32('_') {
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) != int32('_') {
			*(*cell)(val) = *(*cell)(val)*int32(10) + (libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) - int32('0'))
		}
		ptr = ptr + 1
	} /* while */
	if alphanum(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(ptr)))) != 0 { /* number must be delimited by non-alphanumerical */
		return 0
	}
	if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) == int32('.') && libc.BoolInt32(uint32(*(*uint8)(__ccgo_ptr(ptr + libc.UintptrFromInt32(1))))-uint32('0') < uint32(10)) != 0 {
		return 0
	} /* but a fractional part must not be present */
	return int32(int64(ptr) - int64(curptr))
}

// C documentation
//
//	/*  htoi
//	 *
//	 *  Attempts to interpret a numeric symbol as a hexadecimal value. On
//	 *  success it returns the number of characters processed and the value is
//	 *  stored in "val". Otherwise it return 0 and "val" is garbage.
//	 */
func htoi(tls *libc.TLS, val unsafe.Pointer, curptr uintptr) (r int32) {
	var ptr uintptr
	var v1 bool
	_, _ = ptr, v1
	*(*cell)(val) = 0
	ptr = curptr
	if !(libc.BoolInt32(uint32(*(*uint8)(__ccgo_ptr(ptr)))-libc.Uint32FromUint8('0') < libc.Uint32FromInt32(10)) != 0) { /* should start with digit */
		return 0
	}
	if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) == int32('0') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr + libc.UintptrFromInt32(1)))) == int32('x') { /* C style hexadecimal notation */
		ptr = ptr + uintptr(2)
		for ishex(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(ptr)))) != 0 || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) == int32('_') {
			if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) != int32('_') {
				if v1 = ishex(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(ptr)))) != 0; !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+8288, __ccgo_ts+7881, int32(585), uintptr(unsafe.Pointer(&__func__62)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				*(*cell)(val) = *(*cell)(val) << int32(4)
				if libc.BoolInt32(uint32(*(*uint8)(__ccgo_ptr(ptr)))-uint32('0') < uint32(10)) != 0 {
					*(*cell)(val) += libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) - int32('0')
				} else {
					*(*cell)(val) += libc.Xtolower(tls, libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr)))) - int32('a') + int32(10)
				}
			} /* if */
			ptr = ptr + 1
		} /* while */
	} else {
		return 0
	} /* if */
	if alphanum(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(ptr)))) != 0 {
		return 0
	} else {
		return int32(int64(ptr) - int64(curptr))
	}
}

var __func__62 = [5]int8{'h', 't', 'o', 'i'}

// C documentation
//
//	/*  ftoi
//	 *
//	 *  Attempts to interpret a numeric symbol as a rational number, either as
//	 *  IEEE 754 single/double precision floating point or as a fixed point integer.
//	 *  On success it returns the number of characters processed and the value is
//	 *  stored in "val". Otherwise it returns 0 and "val" is unchanged.
//	 *
//	 *  Pawn has stricter definition for rational numbers than most:
//	 *  o  the value must start with a digit; ".5" is not a valid number, you
//	 *     should write "0.5"
//	 *  o  a period must appear in the value, even if an exponent is given; "2e3"
//	 *     is not a valid number, you should write "2.0e3"
//	 *  o  at least one digit must follow the period; "6." is not a valid number,
//	 *     you should write "6.0"
//	 */
func ftoi(tls *libc.TLS, val uintptr, curptr uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var bit uint32_t
	var dbase, dnum uint64
	var exp, i, ignore, sign int32
	var ffrac, fmult, fnum float64
	var ptr uintptr
	var v1 bool
	var _ /* test1 at bp+4 */ float32
	var _ /* test2 at bp+8 */ float32
	var _ /* test3 at bp+12 */ float32
	var _ /* value at bp+0 */ float32
	_, _, _, _, _, _, _, _, _, _, _, _ = bit, dbase, dnum, exp, ffrac, fmult, fnum, i, ignore, ptr, sign, v1
	if v1 = rational_digits >= 0 && rational_digits < int32(9); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+8300, __ccgo_ts+7881, int32(625), uintptr(unsafe.Pointer(&__func__63)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	i = 0
	dbase = libc.Uint64FromInt32(1)
	for {
		if !(i < rational_digits) {
			break
		}
		dbase = dbase * uint64(10)
		goto _2
	_2:
		;
		i = i + 1
	}
	fnum = float64(0)
	dnum = uint64(0)
	ptr = curptr
	if !(libc.BoolInt32(uint32(*(*uint8)(__ccgo_ptr(ptr)))-libc.Uint32FromUint8('0') < libc.Uint32FromInt32(10)) != 0) { /* should start with digit */
		return 0
	}
	for libc.BoolInt32(uint32(*(*uint8)(__ccgo_ptr(ptr)))-uint32('0') < uint32(10)) != 0 || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) == int32('_') {
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) != int32('_') {
			fnum = float64(fnum*float64(10)) + float64(libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr)))-libc.Int32FromUint8('0'))
			dnum = dnum*uint64(10) + libc.Uint64FromInt32(libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr)))-libc.Int32FromUint8('0'))*dbase
		} /* if */
		ptr = ptr + 1
	} /* while */
	if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) != int32('.') {
		return 0
	} /* there must be a period */
	ptr = ptr + 1
	if !(libc.BoolInt32(uint32(*(*uint8)(__ccgo_ptr(ptr)))-libc.Uint32FromUint8('0') < libc.Uint32FromInt32(10)) != 0) { /* there must be at least one digit after the dot */
		return 0
	}
	ffrac = float64(0)
	fmult = float64(1)
	ignore = FALSE
	for libc.BoolInt32(uint32(*(*uint8)(__ccgo_ptr(ptr)))-uint32('0') < uint32(10)) != 0 || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) == int32('_') {
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) != int32('_') {
			ffrac = float64(ffrac*float64(10)) + float64(libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr)))-libc.Int32FromUint8('0'))
			fmult = fmult / float64(10)
			dbase = dbase / uint64(10)
			dnum = dnum + libc.Uint64FromInt32(libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr)))-libc.Int32FromUint8('0'))*dbase
			if dbase == uint64(0) && sc_rationaltag != 0 && rational_digits > 0 && !(ignore != 0) {
				error1(tls, int32(222), 0) /* number of digits exceeds rational number precision */
				ignore = int32(TRUE)
			} /* if */
		} /* if */
		ptr = ptr + 1
	} /* while */
	fnum = fnum + float64(ffrac*fmult) /* form the number so far */
	if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) == int32('e') {
		ptr = ptr + 1
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) == int32('-') {
			sign = -int32(1)
			ptr = ptr + 1
		} else {
			sign = int32(1)
		} /* if */
		if !(libc.BoolInt32(uint32(*(*uint8)(__ccgo_ptr(ptr)))-libc.Uint32FromUint8('0') < libc.Uint32FromInt32(10)) != 0) { /* 'e' should be followed by a digit */
			return 0
		}
		exp = 0
		for libc.BoolInt32(uint32(*(*uint8)(__ccgo_ptr(ptr)))-uint32('0') < uint32(10)) != 0 {
			exp = exp*int32(10) + (libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) - int32('0'))
			ptr = ptr + 1
		} /* while */
		fmult = libc.Xpow(tls, libc.Float64FromInt32(10), float64(exp*sign))
		fnum = float64(fnum * fmult)
		dnum = dnum * uint64(fmult+libc.Float64FromFloat64(0.5))
	} /* if */
	/* decide how to store the number */
	if sc_rationaltag == 0 {
		error1(tls, int32(70), 0) /* rational number support was not enabled */
		*(*cell)(__ccgo_ptr(val)) = 0
	} else {
		if rational_digits == 0 {
			/* floating point */
			*(*float32)(__ccgo_ptr(bp)) = float32(fnum)
			*(*cell)(__ccgo_ptr(val)) = *(*cell)(__ccgo_ptr(bp))
			/* I assume that the C/C++ compiler stores "float" values in IEEE 754
			 * format (as mandated in the ANSI standard). Test this assumption
			 * anyway.
			 * Note: problems have been reported with GCC 3.2.x, version 3.3.x works.
			 */
			*(*float32)(__ccgo_ptr(bp + 4)) = float32(0)
			*(*float32)(__ccgo_ptr(bp + 8)) = float32(50)
			*(*float32)(__ccgo_ptr(bp + 12)) = float32(-libc.Float64FromFloat64(50))
			bit = uint32(1)
			/* test 0.0 == all bits 0 */
			if v1 = libc.Int64FromUint32(*(*uint32_t)(__ccgo_ptr(bp + 4))) == 0x00000000; !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+8340, __ccgo_ts+7881, int32(701), uintptr(unsafe.Pointer(&__func__63)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			/* test sign & magnitude format */
			if v1 = *(*uint32_t)(__ccgo_ptr(bp + 8))^*(*uint32_t)(__ccgo_ptr(bp + 12)) == bit<<(libc.Int32FromInt32(PAWN_CELL_SIZE)-libc.Int32FromInt32(1)); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+8372, __ccgo_ts+7881, int32(703), uintptr(unsafe.Pointer(&__func__63)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			/* test a known value */
			if v1 = libc.Int64FromUint32(*(*uint32_t)(__ccgo_ptr(bp + 8))) == int64(0x42480000); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+8449, __ccgo_ts+7881, int32(705), uintptr(unsafe.Pointer(&__func__63)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		} else {
			/* fixed point */
			*(*cell)(__ccgo_ptr(val)) = libc.Int32FromUint64(dnum)
		}
	} /* if */
	return int32(int64(ptr) - int64(curptr))
}

var __func__63 = [5]int8{'f', 't', 'o', 'i'}

// C documentation
//
//	/*  number
//	 *
//	 *  Reads in a number (binary, decimal or hexadecimal). It returns the number
//	 *  of characters processed or 0 if the symbol couldn't be interpreted as a
//	 *  number (in this case the argument "val" remains unchanged). This routine
//	 *  relies on the 'early dropout' implementation of the logical or (||)
//	 *  operator.
//	 *
//	 *  Note: the routine doesn't check for a sign (+ or -). The - is checked
//	 *        for at "hier2()" (in fact, it is viewed as an operator, not as a
//	 *        sign) and the + is invalid (as in K&R C, and unlike ANSI C).
//	 */
func number(tls *libc.TLS, val uintptr, curptr uintptr) (r int32) {
	var i, v1, v2, v4 int32
	var value cell
	var v3, v5 bool
	_, _, _, _, _, _, _ = i, value, v1, v2, v3, v4, v5
	v1 = btoi(tls, unsafe.Pointer(&value), curptr)
	i = v1
	if v3 = v1 != 0; !v3 {
		v2 = htoi(tls, unsafe.Pointer(&value), curptr)
		i = v2
	}
	if v5 = v3 || v2 != 0; !v5 {
		v4 = dtoi(tls, unsafe.Pointer(&value), curptr)
		i = v4
	}
	if v5 || v4 != 0 { /* decimal? */
		*(*cell)(__ccgo_ptr(val)) = value
		return i
	} else {
		return 0 /* else not a number */
	} /* if */
}

func chrcat(tls *libc.TLS, str uintptr, chr int8) {
	var v1 uintptr
	_ = v1
	str = libc.Xstrchr(tls, str, int32('\000'))
	v1 = str
	str = str + 1
	*(*int8)(__ccgo_ptr(v1)) = chr
	*(*int8)(__ccgo_ptr(str)) = int8('\000')
}

func preproc_expr(tls *libc.TLS, val uintptr, tag uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var result int32
	var term uintptr
	var v1 bool
	var _ /* code_index at bp+4 */ cell
	var _ /* index at bp+0 */ int32
	_, _, _ = result, term, v1
	/* Disable staging; it should be disabled already because
	 * expressions may not be cut off half-way between conditional
	 * compilations. Reset the staging index, but keep the code
	 * index.
	 */
	if stgget(tls, bp, bp+4) != 0 {
		error1(tls, int32(57), 0) /* unfinished expression */
		stgdel(tls, 0, *(*cell)(__ccgo_ptr(bp + 4)))
		stgset(tls, FALSE)
	} /* if */
	if v1 = int64(lptr)-__predefined_ptrdiff_t(uintptr(unsafe.Pointer(&pline))) < int64(libc.Int32FromUint64(libc.Xstrlen(tls, uintptr(unsafe.Pointer(&pline))))); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+8481, __ccgo_ts+7881, int32(773), uintptr(unsafe.Pointer(&__func__64)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* lptr must point inside the string */
	/* preprocess the string */
	substallpatterns(tls, uintptr(unsafe.Pointer(&pline)), int32(sLINEMAX))
	if v1 = int64(lptr)-__predefined_ptrdiff_t(uintptr(unsafe.Pointer(&pline))) < int64(libc.Int32FromUint64(libc.Xstrlen(tls, uintptr(unsafe.Pointer(&pline))))); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+8481, __ccgo_ts+7881, int32(777), uintptr(unsafe.Pointer(&__func__64)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* lptr must STILL point inside the string */
	/* append a special symbol to the string, so the expression
	 * analyzer won't try to read a next line when it encounters
	 * an end-of-line
	 */
	if v1 = libc.Xstrlen(tls, uintptr(unsafe.Pointer(&pline))) < uint64(sLINEMAX); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+8520, __ccgo_ts+7881, int32(783), uintptr(unsafe.Pointer(&__func__64)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	term = libc.Xstrchr(tls, uintptr(unsafe.Pointer(&pline)), int32('\000'))
	if v1 = term != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+8550, __ccgo_ts+7881, int32(785), uintptr(unsafe.Pointer(&__func__64)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	chrcat(tls, uintptr(unsafe.Pointer(&pline)), int8('\x7f'))  /* the "DEL" code (see SC.H) */
	result = constexpr(tls, val, tag, libc.UintptrFromInt32(0)) /* get value (or 0 on error) */
	*(*int8)(__ccgo_ptr(term)) = int8('\000')                   /* erase the token (if still present) */
	lexclr(tls, FALSE)                                          /* clear any "pushed" tokens */
	return result
}

var __func__64 = [13]int8{'p', 'r', 'e', 'p', 'r', 'o', 'c', '_', 'e', 'x', 'p', 'r'}

// C documentation
//
//	/* getstring
//	 * Returns returns a pointer behind the closing quote or to the other
//	 * character that caused the input to be ended.
//	 */
func getstring(tls *libc.TLS, dest unsafe.Pointer, max int32, line uintptr) (r uintptr) {
	var len1, v2 int32
	var v1 bool
	_, _, _ = len1, v1, v2
	if v1 = dest != nil && line != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+8561, __ccgo_ts+7881, int32(799), uintptr(unsafe.Pointer(&__func__65)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	*(*uint8)(dest) = uint8('\000')
	for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line))) != int32('\000') {
		line = line + 1
	} /* skip whitespace */
	if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line))) == int32('"') {
		len1 = 0
		line = line + 1 /* skip " */
		for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line))) != int32('"') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line))) != int32('\000') {
			if len1 < max-int32(1) {
				v2 = len1
				len1 = len1 + 1
				*(*uint8)(unsafe.Add(dest, uintptr(v2))) = *(*uint8)(__ccgo_ptr(line))
			}
			line = line + 1
		} /* if */
		*(*uint8)(unsafe.Add(dest, uintptr(len1))) = uint8('\000')
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(line))) == int32('"') {
			line = line + 1
		} else {
			error1(tls, int32(37), 0)
		} /* invalid string */
	} else {
		error1(tls, int32(37), 0) /* invalid string */
	} /* if */
	return line
}

var __func__65 = [10]int8{'g', 'e', 't', 's', 't', 'r', 'i', 'n', 'g'}

const CMD_NONE = 0
const CMD_TERM = 1
const CMD_EMPTYLINE = 2
const CMD_CONDFALSE = 3
const CMD_INCLUDE = 4
const CMD_DEFINE = 5
const CMD_IF = 6
const CMD_DIRECTIVE = 7

// C documentation
//
//	/*  command
//	 *
//	 *  Recognizes the compiler directives. The function returns:
//	 *     CMD_NONE         the line must be processed
//	 *     CMD_TERM         a pending expression must be completed before processing further lines
//	 *     Other value: the line must be skipped, because:
//	 *     CMD_CONDFALSE    false "#if.." code
//	 *     CMD_EMPTYLINE    line is empty
//	 *     CMD_INCLUDE      the line contains a #include directive
//	 *     CMD_DEFINE       the line contains a #subst directive
//	 *     CMD_IF           the line contains a #if/#else/#endif directive
//	 *     CMD_DIRECTIVE    the line contains some other compiler directive
//	 *
//	 *  Global variables: iflevel, ifstack (altered)
//	 *                    lptr      (altered)
//	 */
func command(tls *libc.TLS) (r int32) {
	bp := tls.Alloc(4608)
	defer tls.Free(4608)
	var comma, count, flag, i, i1, i2, i3, i4, prefixlen, ret, tok, v1, v2 int32
	var def, end, pattern, prefix, start, str, substitution, sym, sym1, v25 uintptr
	var len1 size_t
	var v21 bool
	var _ /* code_index at bp+8 */ cell
	var _ /* digits at bp+4436 */ cell
	var _ /* index at bp+4 */ int32
	var _ /* name at bp+4108 */ [64]int8
	var _ /* name at bp+4176 */ [64]int8
	var _ /* name at bp+4372 */ [64]int8
	var _ /* name at bp+4448 */ [64]int8
	var _ /* name at bp+4512 */ [40]int8
	var _ /* newname at bp+4304 */ [64]int8
	var _ /* pathname at bp+12 */ [4096]int8
	var _ /* s2 at bp+4552 */ [20]int8
	var _ /* sname at bp+4240 */ [64]int8
	var _ /* val at bp+0 */ cell
	var _ /* val at bp+4172 */ cell
	var _ /* val at bp+4368 */ cell
	var _ /* val at bp+4440 */ cell
	var _ /* val at bp+4444 */ cell
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = comma, count, def, end, flag, i, i1, i2, i3, i4, len1, pattern, prefix, prefixlen, ret, start, str, substitution, sym, sym1, tok, v1, v2, v21, v25
	for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
		lptr = lptr + uintptr(1)
	}
	if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('\000') {
		return int32(CMD_EMPTYLINE)
	} /* empty line */
	if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('#') {
		if int32(skiplevel) > 0 && int32(ifstack[int32(skiplevel)-int32(1)])&int32(SKIPMODE) == int32(SKIPMODE) {
			v1 = int32(CMD_CONDFALSE)
		} else {
			v1 = int32(CMD_NONE)
		}
		return v1
	} /* it is not a compiler directive */
	/* compiler directive found */
	indent_nowarn = int32(TRUE) /* allow loose indentation" */
	lexclr(tls, FALSE)          /* clear any "pushed" tokens */
	/* on a pending expression, force to return a silent ';' token and force to
	 * re-read the line
	 */
	if !(sc_needsemicolon != 0) && stgget(tls, bp+4, bp+8) != 0 {
		lptr = uintptr(unsafe.Pointer(&term_expr))
		return int32(CMD_TERM)
	} /* if */
	tok = lex__ccgo_gp(tls, __ccgo_ptr(bp), unsafe.Pointer(&str))
	if int32(skiplevel) > 0 && int32(ifstack[int32(skiplevel)-int32(1)])&int32(SKIPMODE) == int32(SKIPMODE) {
		v1 = int32(CMD_CONDFALSE)
	} else {
		v1 = int32(CMD_DIRECTIVE)
	}
	ret = v1 /* preset 'ret' to CMD_DIRECTIVE (most common case) */
	switch tok {
	case int32(tpIF):
		goto _3
	case int32(tpELSEIF):
		goto _4
	case int32(tpELSE):
		goto _5
	case int32(tpENDIF):
		goto _6
	case int32(tpTRYINCLUDE):
		goto _7
	case int32(tINCLUDE):
		goto _8
	case int32(tpFILE):
		goto _9
	case int32(tpLINE):
		goto _10
	case int32(tpASSERT):
		goto _11
	case int32(tpPRAGMA):
		goto _12
	case int32(tpENDSCRPT):
		goto _13
	case int32(tpENDINPUT):
		goto _14
	case int32(tpEMIT):
		goto _15
	case int32(tpDEFINE):
		goto _16
	case int32(tpUNDEF):
		goto _17
	case int32(tpERROR):
		goto _18
	default:
		goto _19
	}
_3:
	; /* conditional compilation */
	ret = int32(CMD_IF)
	if v21 = int32(iflevel) >= 0; !v21 {
		libc.X__assert_fail(tls, __ccgo_ts+8137, __ccgo_ts+7881, int32(879), uintptr(unsafe.Pointer(&__func__110)))
	}
	_ = v21 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if int32(iflevel) >= int32(sCOMP_STACK) {
		error1(tls, int32(102), libc.VaList(bp+4584, __ccgo_ts+8586))
	} /* table overflow */
	iflevel = iflevel + 1
	if int32(skiplevel) > 0 && int32(ifstack[int32(skiplevel)-int32(1)])&int32(SKIPMODE) == int32(SKIPMODE) {
		goto _20
	} /* break out of switch */
	skiplevel = iflevel
	preproc_expr(tls, bp, libc.UintptrFromInt32(0)) /* get value (or 0 on error) */
	if *(*cell)(__ccgo_ptr(bp)) != 0 {
		v1 = int32(PARSEMODE)
	} else {
		v1 = int32(SKIPMODE)
	}
	ifstack[int32(iflevel)-int32(1)] = int8(v1)
	check_empty(tls, lptr)
	goto _20
_5:
	;
_4:
	;
	ret = int32(CMD_IF)
	if v21 = int32(iflevel) >= 0; !v21 {
		libc.X__assert_fail(tls, __ccgo_ts+8137, __ccgo_ts+7881, int32(893), uintptr(unsafe.Pointer(&__func__110)))
	}
	_ = v21 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if int32(iflevel) == 0 {
		error1(tls, int32(26), 0) /* no matching #if */
		errorset(tls, sRESET, 0)
	} else {
		/* check for earlier #else */
		if int32(ifstack[int32(iflevel)-int32(1)])&int32(HANDLED_ELSE) == int32(HANDLED_ELSE) {
			if tok == int32(tpELSEIF) {
				error1(tls, int32(61), 0)
			} else {
				error1(tls, int32(60), 0)
			} /* multiple #else directives between #if ... #endif */
			errorset(tls, sRESET, 0)
		} else {
			if v21 = int32(iflevel) > 0; !v21 {
				libc.X__assert_fail(tls, __ccgo_ts+8616, __ccgo_ts+7881, int32(906), uintptr(unsafe.Pointer(&__func__110)))
			}
			_ = v21 || libc.Bool(libc.Int32FromInt32(0) != 0)
			/* if there has been a "parse mode" on this level, set "skip mode",
			 * otherwise, clear "skip mode"
			 */
			if int32(ifstack[int32(iflevel)-int32(1)])&int32(PARSEMODE) == int32(PARSEMODE) {
				/* there has been a parse mode already on this level, so skip the rest */
				v25 = uintptr(unsafe.Pointer(&ifstack)) + uintptr(int32(iflevel)-int32(1))
				*(*int8)(unsafe.Pointer(v25)) = int8(int32(*(*int8)(unsafe.Pointer(v25))) | int32(libc.Int8FromInt32(SKIPMODE)))
				/* if we were already skipping this section, allow expressions with
				 * undefined symbols; otherwise check the expression to catch errors
				 */
				if tok == int32(tpELSEIF) {
					if int32(skiplevel) == int32(iflevel) {
						preproc_expr(tls, bp, libc.UintptrFromInt32(0))
					} else {
						lptr = libc.Xstrchr(tls, lptr, int32('\000'))
					}
				} /* if */
			} else {
				/* previous conditions were all FALSE */
				if tok == int32(tpELSEIF) {
					/* if we were already skipping this section, allow expressions with
					 * undefined symbols; otherwise check the expression to catch errors
					 */
					if int32(skiplevel) == int32(iflevel) {
						preproc_expr(tls, bp, libc.UintptrFromInt32(0)) /* get value (or 0 on error) */
					} else {
						lptr = libc.Xstrchr(tls, lptr, int32('\000'))
						*(*cell)(__ccgo_ptr(bp)) = 0
					} /* if */
					if *(*cell)(__ccgo_ptr(bp)) != 0 {
						v1 = int32(PARSEMODE)
					} else {
						v1 = int32(SKIPMODE)
					}
					ifstack[int32(iflevel)-int32(1)] = int8(v1)
				} else {
					/* a simple #else, clear skip mode */
					v25 = uintptr(unsafe.Pointer(&ifstack)) + uintptr(int32(iflevel)-int32(1))
					*(*int8)(unsafe.Pointer(v25)) = int8(int32(*(*int8)(unsafe.Pointer(v25))) & int32(int8(^libc.Int32FromInt32(SKIPMODE))))
				} /* if */
			} /* if */
		} /* if */
	} /* if */
	check_empty(tls, lptr)
	goto _20
_6:
	;
	ret = int32(CMD_IF)
	if int32(iflevel) == 0 {
		error1(tls, int32(26), 0) /* no matching "#if" */
		errorset(tls, sRESET, 0)
	} else {
		iflevel = iflevel - 1
		if int32(iflevel) < int32(skiplevel) {
			skiplevel = iflevel
		}
	} /* if */
	check_empty(tls, lptr)
	goto _20
_8:
	; /* #include directive */
_7:
	;
	ret = int32(CMD_INCLUDE)
	if !(int32(skiplevel) > 0 && int32(ifstack[int32(skiplevel)-int32(1)])&int32(SKIPMODE) == int32(SKIPMODE)) {
		doinclude(tls, libc.BoolInt32(tok == int32(tpTRYINCLUDE)))
	}
	goto _20
_9:
	;
	if !(int32(skiplevel) > 0 && int32(ifstack[int32(skiplevel)-int32(1)])&int32(SKIPMODE) == int32(SKIPMODE)) {
		lptr = getstring(tls, __ccgo_ptr(bp+12), int32(4096), lptr)
		if libc.Xstrlen(tls, bp+12) > uint64(0) {
			libc.Xfree(tls, inpfname)
			inpfname = duplicatestring(tls, bp+12)
			if inpfname == libc.UintptrFromInt32(0) {
				error1(tls, int32(103), 0) /* insufficient memory */
			} else {
				inst_file_name(tls, inpfname, int32(TRUE))
			}
		} /* if */
	} /* if */
	check_empty(tls, lptr)
	goto _20
_10:
	;
	if !(int32(skiplevel) > 0 && int32(ifstack[int32(skiplevel)-int32(1)])&int32(SKIPMODE) == int32(SKIPMODE)) {
		if lex__ccgo_gp(tls, __ccgo_ptr(bp), unsafe.Pointer(&str)) != int32(tNUMBER) {
			error1(tls, int32(8), 0)
		} /* invalid/non-constant expression */
		fline = *(*cell)(__ccgo_ptr(bp))
	} /* if */
	check_empty(tls, lptr)
	goto _20
_11:
	;
	if !(int32(skiplevel) > 0 && int32(ifstack[int32(skiplevel)-int32(1)])&int32(SKIPMODE) == int32(SKIPMODE)) && sc_debug&int32(sCHKBOUNDS) != 0 {
		str = lptr
		for {
			if !(int32(*(*int8)(__ccgo_ptr(str))) <= int32(' ') && int32(*(*int8)(__ccgo_ptr(str))) != int32('\000')) {
				break
			}
			/* nothing */
			goto _28
		_28:
			;
			str = str + 1
		} /* save start of expression */
		preproc_expr(tls, bp, libc.UintptrFromInt32(0)) /* get constant expression (or 0 on error) */
		if !(*(*cell)(__ccgo_ptr(bp)) != 0) {
			error1(tls, int32(110), libc.VaList(bp+4584, str))
		} /* assertion failed */
		check_empty(tls, lptr)
	} /* if */
	goto _20
_12:
	;
	if !(int32(skiplevel) > 0 && int32(ifstack[int32(skiplevel)-int32(1)])&int32(SKIPMODE) == int32(SKIPMODE)) {
		if lex__ccgo_gp(tls, __ccgo_ptr(bp), unsafe.Pointer(&str)) == int32(tSYMBOL) {
			if libc.Xstrcmp(tls, str, __ccgo_ts+8626) == 0 {
				preproc_expr(tls, uintptr(unsafe.Pointer(&sc_amxlimit)), libc.UintptrFromInt32(0))
			} else {
				if libc.Xstrcmp(tls, str, __ccgo_ts+902) == 0 {
					for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
						lptr = lptr + 1
					}
					if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('"') {
						lptr = getstring(tls, __ccgo_ptr(bp+4108), int32(64), lptr)
					} else {
						i = 0
						for {
							if !(libc.Uint64FromInt32(i) < uint64(64) && alphanum(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(lptr)))) != 0) {
								break
							}
							(*(*[64]int8)(__ccgo_ptr(bp + 4108)))[i] = libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(lptr)))
							goto _29
						_29:
							;
							i = i + 1
							lptr = lptr + 1
						}
						(*(*[64]int8)(__ccgo_ptr(bp + 4108)))[i] = int8('\000')
					} /* if */
					if !(cp_set(tls, bp+4108) != 0) {
						error1(tls, int32(108), 0)
					} /* codepage mapping file not found */
				} else {
					if libc.Xstrcmp(tls, str, __ccgo_ts+8635) == 0 {
						preproc_expr(tls, bp+4172, libc.UintptrFromInt32(0))
						sc_compress = *(*cell)(__ccgo_ptr(bp + 4172)) /* switch code packing on/off */
					} else {
						if libc.Xstrcmp(tls, str, __ccgo_ts+8644) == 0 {
							for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
								lptr = lptr + 1
							}
							if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('\000') {
								sc_ctrlchar = sc_ctrlchar_org
							} else {
								if lex__ccgo_gp(tls, __ccgo_ptr(bp), unsafe.Pointer(&str)) != int32(tNUMBER) {
									error1(tls, int32(27), 0)
								} /* invalid character constant */
								sc_ctrlchar = int8(*(*cell)(__ccgo_ptr(bp)))
							} /* if */
						} else {
							if libc.Xstrcmp(tls, str, __ccgo_ts+8653) == 0 {
								for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
									lptr = lptr + 1
								}
								len1 = libc.Xstrlen(tls, lptr)
								pc_deprecate = libc.Xmalloc(tls, len1+uint64(1))
								if pc_deprecate != libc.UintptrFromInt32(0) {
									libc.Xstrcpy(tls, pc_deprecate, lptr)
									if int32(*(*int8)(__ccgo_ptr(pc_deprecate + uintptr(len1-uint64(1))))) == int32('\n') { /* remove extra \n as already appended in .scp file */
										*(*int8)(__ccgo_ptr(pc_deprecate + uintptr(len1-uint64(1)))) = int8('\000')
									}
								}
								lptr = libc.Xstrchr(tls, lptr, int32('\000')) /* skip to end (ignore "extra characters on line") */
							} else {
								if libc.Xstrcmp(tls, str, __ccgo_ts+8664) == 0 {
									preproc_expr(tls, uintptr(unsafe.Pointer(&sc_stksize)), libc.UintptrFromInt32(0))
								} else {
									if !(libc.Xstrcmp(tls, str, __ccgo_ts+8672) != 0) || !(libc.Xstrcmp(tls, str, __ccgo_ts+8680) != 0) || !(libc.Xstrcmp(tls, str, __ccgo_ts+8687) != 0) || !(libc.Xstrcmp(tls, str, __ccgo_ts+8696) != 0) || !(libc.Xstrcmp(tls, str, __ccgo_ts+8704) != 0) || !(libc.Xstrcmp(tls, str, __ccgo_ts+8711) != 0) || !(libc.Xstrcmp(tls, str, __ccgo_ts+8720) != 0) {
										prefix = __ccgo_ts + 648
										(*(*[64]int8)(__ccgo_ptr(bp + 4240)))[0] = int8('\000')
										(*(*[64]int8)(__ccgo_ptr(bp + 4240)))[int32(1)] = int8('\000')
										if !(libc.Xstrcmp(tls, str, __ccgo_ts+8680) != 0) {
											prefix = __ccgo_ts + 8732
										} else {
											if !(libc.Xstrcmp(tls, str, __ccgo_ts+8687) != 0) {
												prefix = __ccgo_ts + 8737
											} else {
												if !(libc.Xstrcmp(tls, str, __ccgo_ts+8696) != 0) {
													prefix = __ccgo_ts + 8742
												} else {
													if !(libc.Xstrcmp(tls, str, __ccgo_ts+8704) != 0) {
														prefix = __ccgo_ts + 8746
													} else {
														if !(libc.Xstrcmp(tls, str, __ccgo_ts+8711) != 0) {
															prefix = __ccgo_ts + 8751
														} else {
															if !(libc.Xstrcmp(tls, str, __ccgo_ts+8720) != 0) {
																prefix = __ccgo_ts + 8756
															}
														}
													}
												}
											}
										}
										for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
											lptr = lptr + 1
										}
										if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('"') {
											lptr = getstring(tls, __ccgo_ptr(bp+4176), int32(64), lptr)
										} else {
											i1 = 0
											for {
												if !(libc.Uint64FromInt32(i1) < uint64(64) && (alphanum(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(lptr)))) != 0 || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('-'))) {
													break
												}
												(*(*[64]int8)(__ccgo_ptr(bp + 4176)))[i1] = libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(lptr)))
												goto _30
											_30:
												;
												i1 = i1 + 1
												lptr = lptr + 1
											}
											(*(*[64]int8)(__ccgo_ptr(bp + 4176)))[i1] = int8('\000')
											if !(libc.Xstrncmp(tls, str, __ccgo_ts+8760, uint64(3)) != 0) || !(libc.Xstrncmp(tls, str, __ccgo_ts+8764, uint64(3)) != 0) {
												for {
													if v21 = *(*uint8)(__ccgo_ptr(lptr)) != 0; v21 {
														v1 = libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr)))
														v2 = libc.BoolInt32(v1 == int32(' ') || libc.Uint32FromInt32(v1)-uint32('\t') < uint32(5))
														goto _33
													_33:
													}
													if !(v21 && v2 != 0) {
														break
													}
													lptr = lptr + 1
												}
												i1 = int32(1)
												for {
													if !(libc.Uint64FromInt32(i1) < uint64(64) && alphanum(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(lptr)))) != 0) {
														break
													}
													(*(*[64]int8)(__ccgo_ptr(bp + 4240)))[i1] = libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(lptr)))
													goto _35
												_35:
													;
													i1 = i1 + 1
													lptr = lptr + 1
												}
												(*(*[64]int8)(__ccgo_ptr(bp + 4240)))[i1] = int8('\000')
												if !((*(*[64]int8)(__ccgo_ptr(bp + 4240)))[int32(1)] != 0) {
													error1(tls, int32(45), 0)
												} else {
													(*(*[64]int8)(__ccgo_ptr(bp + 4240)))[0] = int8('_')
												}
											}
										} /* if */
										if libc.Xstrlen(tls, bp+4176) == uint64(0) {
											curlibrary = libc.UintptrFromInt32(0)
										} else {
											if libc.Xstrcmp(tls, bp+4176, __ccgo_ts+8768) == 0 {
												pc_addlibtable = FALSE
											} else {
												if libc.Xstrlen(tls, bp+4176)+libc.Xstrlen(tls, prefix)+libc.Xstrlen(tls, bp+4240) <= uint64(sNAMEMAX) {
													libc.Xstrcpy(tls, bp+4304, prefix)
													libc.Xstrcat(tls, bp+4304, bp+4176)
													libc.Xstrcat(tls, bp+4304, bp+4240)
													if int32((*(*[64]int8)(__ccgo_ptr(bp + 4304)))[0]) != int32('?') {
														if find_constval(tls, uintptr(unsafe.Pointer(&libname_tab)), bp+4304, 0) == libc.UintptrFromInt32(0) {
															curlibrary = append_constval(tls, uintptr(unsafe.Pointer(&libname_tab)), bp+4304, 0, 0)
														}
													} else {
														exporttag(tls, pc_addtag(tls, bp+4304))
													}
												}
											}
										} /* if */
									} else {
										if libc.Xstrcmp(tls, str, __ccgo_ts+8770) == 0 {
											preproc_expr(tls, bp+4368, libc.UintptrFromInt32(0)) /* default = packed/unpacked */
											sc_packstr = *(*cell)(__ccgo_ptr(bp + 4368))
										} else {
											if libc.Xstrcmp(tls, str, __ccgo_ts+8775) == 0 {
												*(*cell)(__ccgo_ptr(bp + 4436)) = 0
												/* first gather all information, start with the tag name */
												for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
													lptr = lptr + 1
												}
												i2 = 0
												for {
													if !(libc.Uint64FromInt32(i2) < uint64(64) && alphanum(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(lptr)))) != 0) {
														break
													}
													(*(*[64]int8)(__ccgo_ptr(bp + 4372)))[i2] = libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(lptr)))
													goto _36
												_36:
													;
													i2 = i2 + 1
													lptr = lptr + 1
												}
												(*(*[64]int8)(__ccgo_ptr(bp + 4372)))[i2] = int8('\000')
												/* then the precision (for fixed point arithmetic) */
												for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
													lptr = lptr + 1
												}
												if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('(') {
													preproc_expr(tls, bp+4436, libc.UintptrFromInt32(0))
													if *(*cell)(__ccgo_ptr(bp + 4436)) <= 0 || *(*cell)(__ccgo_ptr(bp + 4436)) > int32(9) {
														error1(tls, int32(68), 0) /* invalid rational number precision */
														*(*cell)(__ccgo_ptr(bp + 4436)) = 0
													} /* if */
													if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32(')') {
														lptr = lptr + 1
													}
												} /* if */
												/* add the tag (make it public) and check the values */
												i2 = pc_addtag(tls, bp+4372)
												exporttag(tls, i2)
												if sc_rationaltag == 0 || sc_rationaltag == i2 && rational_digits == *(*cell)(__ccgo_ptr(bp + 4436)) {
													sc_rationaltag = i2
													rational_digits = *(*cell)(__ccgo_ptr(bp + 4436))
												} else {
													error1(tls, int32(69), 0) /* rational number format already set, can only be set once */
												} /* if */
											} else {
												if libc.Xstrcmp(tls, str, __ccgo_ts+8784) == 0 {
													preproc_expr(tls, bp+4440, libc.UintptrFromInt32(0))
													sc_needsemicolon = *(*cell)(__ccgo_ptr(bp + 4440))
												} else {
													if libc.Xstrcmp(tls, str, __ccgo_ts+8794) == 0 {
														preproc_expr(tls, bp+4444, libc.UintptrFromInt32(0))
														if *(*cell)(__ccgo_ptr(bp + 4444)) > 0 {
															sc_tabsize = *(*cell)(__ccgo_ptr(bp + 4444))
														}
													} else {
														if libc.Xstrcmp(tls, str, __ccgo_ts+8802) == 0 {
															sc_alignnext = int32(TRUE)
														} else {
															if libc.Xstrcmp(tls, str, __ccgo_ts+8808) == 0 {
																for cond := true; cond; cond = comma != 0 {
																	/* get the name */
																	for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
																		lptr = lptr + 1
																	}
																	i3 = 0
																	for {
																		if !(libc.Uint64FromInt32(i3) < uint64(64) && alphanum(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(lptr)))) != 0) {
																			break
																		}
																		(*(*[64]int8)(__ccgo_ptr(bp + 4448)))[i3] = libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(lptr)))
																		goto _37
																	_37:
																		;
																		i3 = i3 + 1
																		lptr = lptr + 1
																	}
																	(*(*[64]int8)(__ccgo_ptr(bp + 4448)))[i3] = int8('\000')
																	/* get the symbol */
																	sym = findloc(tls, bp+4448)
																	if sym == libc.UintptrFromInt32(0) {
																		sym = findglb(tls, bp+4448)
																	}
																	if sym != libc.UintptrFromInt32(0) {
																		v25 = sym + 94
																		*(*int16)(unsafe.Pointer(v25)) = int16(int32(*(*int16)(unsafe.Pointer(v25))) | libc.Int32FromInt32(uREAD))
																		if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iVARIABLE) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFERENCE) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iARRAY) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFARRAY) {
																			v25 = sym + 94
																			*(*int16)(unsafe.Pointer(v25)) = int16(int32(*(*int16)(unsafe.Pointer(v25))) | libc.Int32FromInt32(uWRITTEN))
																		}
																	} else {
																		error1(tls, int32(17), libc.VaList(bp+4584, bp+4448)) /* undefined symbol */
																	} /* if */
																	/* see if a comma follows the name */
																	for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
																		lptr = lptr + 1
																	}
																	comma = libc.BoolInt32(libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32(','))
																	if comma != 0 {
																		lptr = lptr + 1
																	}
																}
															} else {
																if libc.Xstrcmp(tls, str, __ccgo_ts+8815) == 0 {
																	sc_stkusageinfo = int32(TRUE)
																} else {
																	error1(tls, int32(207), 0) /* unknown #pragma */
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			} /* if */
		} else {
			error1(tls, int32(207), 0) /* unknown #pragma */
		} /* if */
		check_empty(tls, lptr)
	} /* if */
	goto _20
_14:
	;
_13:
	;
	if !(int32(skiplevel) > 0 && int32(ifstack[int32(skiplevel)-int32(1)])&int32(SKIPMODE) == int32(SKIPMODE)) {
		check_empty(tls, lptr)
		if v21 = inpf != libc.UintptrFromInt32(0); !v21 {
			libc.X__assert_fail(tls, __ccgo_ts+8834, __ccgo_ts+7881, int32(1208), uintptr(unsafe.Pointer(&__func__110)))
		}
		_ = v21 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if inpf != inpf_org {
			pc_closesrc(tls, inpf)
		}
		inpf = libc.UintptrFromInt32(0)
	} /* if */
	goto _20
_15:
	;
	for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
		lptr = lptr + 1
	}
	i4 = 0
	for {
		if !(i4 < int32(40) && (libc.BoolInt32(uint32(*(*uint8)(__ccgo_ptr(lptr)))|uint32(32)-uint32('a') < uint32(26)) != 0 || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('.'))) {
			break
		}
		(*(*[40]int8)(__ccgo_ptr(bp + 4512)))[i4] = int8(libc.Xtolower(tls, libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr)))))
		goto _41
	_41:
		;
		i4 = i4 + 1
		lptr = lptr + 1
	}
	(*(*[40]int8)(__ccgo_ptr(bp + 4512)))[i4] = int8('\000')
	stgwrite(tls, __ccgo_ts+8845)
	stgwrite(tls, bp+4512)
	stgwrite(tls, __ccgo_ts+3077)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
	/* write parameter (if any) */
	for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
		lptr = lptr + 1
	}
	if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
		tok = lex__ccgo_gp(tls, __ccgo_ptr(bp), unsafe.Pointer(&str))
		switch tok {
		case int32(tNUMBER):
			fallthrough
		case int32(tRATIONAL):
			outval(tls, *(*cell)(__ccgo_ptr(bp)), FALSE)
			code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
		case int32(tSYMBOL):
			sym1 = findloc(tls, str)
			if sym1 == libc.UintptrFromInt32(0) {
				sym1 = findglb(tls, str)
			}
			if sym1 == libc.UintptrFromInt32(0) || int32((*symbol)(unsafe.Pointer(sym1)).Fident) != int32(iFUNCTN) && int32((*symbol)(unsafe.Pointer(sym1)).Fident) != int32(iREFFUNC) && int32((*symbol)(unsafe.Pointer(sym1)).Fusage)&int32(uDEFINE) == 0 {
				error1(tls, int32(17), libc.VaList(bp+4584, str)) /* undefined symbol */
			} else {
				outval(tls, (*symbol)(unsafe.Pointer(sym1)).Faddr, FALSE)
				/* mark symbol as "used", unknown whether for read or write */
				markusage(tls, sym1, libc.Int32FromInt32(uREAD)|libc.Int32FromInt32(uWRITTEN))
				code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
			} /* if */
		default: /* forward declaration */
			if tok < int32(256) {
				libc.Xsprintf(tls, bp+4552, __ccgo_ts+8847, libc.VaList(bp+4584, int32(int8(tok))))
			} else {
				libc.Xstrcpy(tls, bp+4552, sc_tokens[tok-int32(tFIRST)])
			}
			error1(tls, int32(1), libc.VaList(bp+4584, sc_tokens[libc.Int32FromInt32(tSYMBOL)-libc.Int32FromInt32(tFIRST)], bp+4552))
			break
			/* case */
		} /* switch */
	} /* if */
	stgwrite(tls, __ccgo_ts+134)
	check_empty(tls, lptr)
	goto _20
	/* case */
_16:
	;
	flag = 0
	ret = int32(CMD_DEFINE)
	if !(int32(skiplevel) > 0 && int32(ifstack[int32(skiplevel)-int32(1)])&int32(SKIPMODE) == int32(SKIPMODE)) {
		/* find the pattern to match */
		for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
			lptr = lptr + 1
		}
		start = lptr /* save starting point of the match pattern */
		count = 0
		for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
			if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('(') {
				flag = int32(1)
			}
			if flag != 0 && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32(')') {
				flag = 0
			}
			if !(flag != 0) && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') {
				break
			}
			litchar(tls, unsafe.Pointer(&lptr), 0) /* litchar() advances "lptr" and handles escape characters */
			count = count + 1
		} /* while */
		end = lptr
		/* check pattern to match */
		if !(alpha(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(start)))) != 0) {
			error1(tls, int32(74), 0) /* pattern must start with an alphabetic character */
			goto _20
		} /* if */
		/* store matched pattern */
		pattern = libc.Xmalloc(tls, libc.Uint64FromInt32(count+int32(1)))
		if pattern == libc.UintptrFromInt32(0) {
			error1(tls, int32(103), 0)
		} /* insufficient memory */
		lptr = start
		count = 0
		for lptr != end {
			if v21 = lptr < end; !v21 {
				libc.X__assert_fail(tls, __ccgo_ts+8850, __ccgo_ts+7881, int32(1307), uintptr(unsafe.Pointer(&__func__110)))
			}
			_ = v21 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if v21 = libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000'); !v21 {
				libc.X__assert_fail(tls, __ccgo_ts+8859, __ccgo_ts+7881, int32(1308), uintptr(unsafe.Pointer(&__func__110)))
			}
			_ = v21 || libc.Bool(libc.Int32FromInt32(0) != 0)
			v1 = count
			count = count + 1
			*(*int8)(__ccgo_ptr(pattern + uintptr(v1))) = int8(litchar(tls, unsafe.Pointer(&lptr), 0))
		} /* while */
		*(*int8)(__ccgo_ptr(pattern + uintptr(count))) = int8('\000')
		/* special case, erase trailing variable, because it could match anything */
		if count >= int32(2) && libc.BoolInt32(libc.Uint32FromInt8(*(*int8)(__ccgo_ptr(pattern + uintptr(count-int32(1)))))-uint32('0') < uint32(10)) != 0 && int32(*(*int8)(__ccgo_ptr(pattern + uintptr(count-int32(2))))) == int32('%') {
			*(*int8)(__ccgo_ptr(pattern + uintptr(count-int32(2)))) = int8('\000')
		}
		/* find substitution string */
		for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
			lptr = lptr + 1
		}
		start = lptr /* save starting point of the match pattern */
		count = 0
		end = libc.UintptrFromInt32(0)
		for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
			/* keep position of the start of trailing whitespace */
			if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') {
				if end == libc.UintptrFromInt32(0) {
					end = lptr
				}
			} else {
				end = libc.UintptrFromInt32(0)
			} /* if */
			count = count + 1
			lptr = lptr + 1
		} /* while */
		if end == libc.UintptrFromInt32(0) {
			end = lptr
		}
		/* store matched substitution */
		substitution = libc.Xmalloc(tls, libc.Uint64FromInt32(count+int32(1))) /* +1 for '\0' */
		if substitution == libc.UintptrFromInt32(0) {
			error1(tls, int32(103), 0)
		} /* insufficient memory */
		lptr = start
		count = 0
		for lptr != end {
			if v21 = lptr < end; !v21 {
				libc.X__assert_fail(tls, __ccgo_ts+8850, __ccgo_ts+7881, int32(1341), uintptr(unsafe.Pointer(&__func__110)))
			}
			_ = v21 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if v21 = libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000'); !v21 {
				libc.X__assert_fail(tls, __ccgo_ts+8859, __ccgo_ts+7881, int32(1342), uintptr(unsafe.Pointer(&__func__110)))
			}
			_ = v21 || libc.Bool(libc.Int32FromInt32(0) != 0)
			v1 = count
			count = count + 1
			v25 = lptr
			lptr = lptr + 1
			*(*int8)(__ccgo_ptr(substitution + uintptr(v1))) = libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(v25)))
		} /* while */
		*(*int8)(__ccgo_ptr(substitution + uintptr(count))) = int8('\000')
		/* check whether the definition already exists */
		prefixlen = 0
		start = pattern
		for {
			if !(alphanum(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(start)))) != 0) {
				break
			}
			/* nothing */
			goto _49
		_49:
			;
			prefixlen = prefixlen + 1
			start = start + 1
		}
		if v21 = prefixlen > 0; !v21 {
			libc.X__assert_fail(tls, __ccgo_ts+8871, __ccgo_ts+7881, int32(1349), uintptr(unsafe.Pointer(&__func__110)))
		}
		_ = v21 || libc.Bool(libc.Int32FromInt32(0) != 0)
		v25 = find_subst(tls, pattern, prefixlen)
		def = v25
		if v25 != libc.UintptrFromInt32(0) {
			if libc.Xstrcmp(tls, (*stringpair)(unsafe.Pointer(def)).Ffirst, pattern) != 0 || libc.Xstrcmp(tls, (*stringpair)(unsafe.Pointer(def)).Fsecond, substitution) != 0 {
				error1(tls, int32(201), libc.VaList(bp+4584, pattern))
			} /* redefinition of macro (non-identical) */
			delete_subst(tls, pattern, prefixlen)
		} /* if */
		/* add the pattern/substitution pair to the list */
		if v21 = libc.Xstrlen(tls, pattern) > uint64(0); !v21 {
			libc.X__assert_fail(tls, __ccgo_ts+8883, __ccgo_ts+7881, int32(1356), uintptr(unsafe.Pointer(&__func__110)))
		}
		_ = v21 || libc.Bool(libc.Int32FromInt32(0) != 0)
		insert_subst(tls, pattern, substitution, prefixlen)
		libc.Xfree(tls, pattern)
		libc.Xfree(tls, substitution)
	} /* if */
	goto _20
	/* case */
_17:
	;
	if !(int32(skiplevel) > 0 && int32(ifstack[int32(skiplevel)-int32(1)])&int32(SKIPMODE) == int32(SKIPMODE)) {
		if lex__ccgo_gp(tls, __ccgo_ptr(bp), unsafe.Pointer(&str)) == int32(tSYMBOL) {
			if !(delete_subst(tls, str, libc.Int32FromUint64(libc.Xstrlen(tls, str))) != 0) {
				error1(tls, int32(17), libc.VaList(bp+4584, str))
			} /* undefined symbol */
		} else {
			error1(tls, int32(20), libc.VaList(bp+4584, str)) /* invalid symbol name */
		} /* if */
		check_empty(tls, lptr)
	} /* if */
	goto _20
_18:
	;
_54:
	;
	if !(libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000')) {
		goto _53
	}
	lptr = lptr + 1
	goto _54
_53:
	;
	if !(int32(skiplevel) > 0 && int32(ifstack[int32(skiplevel)-int32(1)])&int32(SKIPMODE) == int32(SKIPMODE)) {
		error1(tls, int32(111), libc.VaList(bp+4584, lptr))
	} /* user error */
	goto _20
_19:
	;
	error1(tls, int32(31), 0) /* unknown compiler directive */
	if int32(skiplevel) > 0 && int32(ifstack[int32(skiplevel)-int32(1)])&int32(SKIPMODE) == int32(SKIPMODE) {
		v1 = int32(CMD_CONDFALSE)
	} else {
		v1 = int32(CMD_NONE)
	}
	ret = v1 /* process as normal line */
_20:
	; /* switch */
	return ret
}

var __func__110 = [8]int8{'c', 'o', 'm', 'm', 'a', 'n', 'd'}

func is_startstring(tls *libc.TLS, string1 uintptr) (r int32) {
	if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) == int32('"') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) == int32('\'') {
		return int32(TRUE)
	} /* "..." */
	if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) == int32('!') {
		string1 = string1 + 1
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) == int32('"') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) == int32('\'') {
			return int32(TRUE)
		} /* !"..." */
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) == int32(sc_ctrlchar) {
			string1 = string1 + 1
			if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) == int32('"') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) == int32('\'') {
				return int32(TRUE)
			} /* !\"..." */
		} /* if */
	} else {
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) == int32(sc_ctrlchar) {
			string1 = string1 + 1
			if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) == int32('"') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) == int32('\'') {
				return int32(TRUE)
			} /* \"..." */
			if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) == int32('!') {
				string1 = string1 + 1
				if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) == int32('"') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) == int32('\'') {
					return int32(TRUE)
				} /* \!"..." */
			} /* if */
		}
	} /* if */
	return FALSE
}

func skipstring(tls *libc.TLS, string1 uintptr) (r uintptr) {
	var endquote int8
	var flags int32
	var v1 bool
	_, _, _ = endquote, flags, v1
	flags = 0
	for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) == int32('!') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) == int32(sc_ctrlchar) {
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) == int32(sc_ctrlchar) {
			flags = int32(RAWMODE)
		}
		string1 = string1 + 1
	} /* while */
	endquote = libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(string1)))
	if v1 = int32(endquote) == int32('"') || int32(endquote) == int32('\''); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+8901, __ccgo_ts+7881, int32(1429), uintptr(unsafe.Pointer(&__func__66)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	string1 = string1 + 1 /* skip open quote */
	for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) != int32(endquote) && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) != int32('\000') {
		litchar(tls, unsafe.Pointer(&string1), flags)
	}
	return string1
}

var __func__66 = [11]int8{'s', 'k', 'i', 'p', 's', 't', 'r', 'i', 'n', 'g'}

func skippgroup(tls *libc.TLS, string1 uintptr) (r uintptr) {
	var close1, open int8
	var nest int32
	var v1 bool
	_, _, _, _ = close1, nest, open, v1
	nest = 0
	open = libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(string1)))
	switch int32(open) {
	case int32('('):
		close1 = int8(')')
	case int32('{'):
		close1 = int8('}')
	case int32('['):
		close1 = int8(']')
	case int32('<'):
		close1 = int8('>')
	default:
		if v1 = libc.Bool(0 != 0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+8933, __ccgo_ts+7881, int32(1456), uintptr(unsafe.Pointer(&__func__67)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		close1 = int8('\000') /* only to avoid a compiler warning */
	} /* switch */
	string1 = string1 + 1
	for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) != int32(close1) || nest > 0 {
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) == int32(open) {
			nest = nest + 1
		} else {
			if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) == int32(close1) {
				nest = nest - 1
			} else {
				if is_startstring(tls, string1) != 0 {
					string1 = skipstring(tls, string1)
				}
			}
		}
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))) == int32('\000') {
			break
		}
		string1 = string1 + 1
	} /* while */
	return string1
}

var __func__67 = [11]int8{'s', 'k', 'i', 'p', 'p', 'g', 'r', 'o', 'u', 'p'}

func strdel(tls *libc.TLS, str uintptr, len1 size_t) (r uintptr) {
	var length size_t
	_ = length
	length = libc.Xstrlen(tls, str)
	if len1 > length {
		len1 = length
	}
	libc.Xmemmove(tls, str, str+uintptr(len1), length-len1+uint64(1)) /* include EOS byte */
	return str
}

func strins(tls *libc.TLS, dest uintptr, src uintptr, srclen size_t) (r uintptr) {
	var destlen size_t
	var v1 bool
	_, _ = destlen, v1
	destlen = libc.Xstrlen(tls, dest)
	if v1 = srclen <= libc.Xstrlen(tls, src); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+8935, __ccgo_ts+7881, int32(1487), uintptr(unsafe.Pointer(&__func__68)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	libc.Xmemmove(tls, dest+uintptr(srclen), dest, destlen+uint64(1)) /* include EOS byte */
	libc.Xmemcpy(tls, dest, src, srclen)
	return dest
}

var __func__68 = [7]int8{'s', 't', 'r', 'i', 'n', 's'}

func substpattern(tls *libc.TLS, line uintptr, buffersize size_t, pattern uintptr, substitution uintptr) (r int32) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var arg, argsnum, len1, match, prefixlen, stringize int32
	var ch cell
	var e, p, s, v14 uintptr
	var v2 bool
	var _ /* args at bp+0 */ [10]uintptr
	_, _, _, _, _, _, _, _, _, _, _, _ = arg, argsnum, ch, e, len1, match, p, prefixlen, s, stringize, v14, v2
	argsnum = 0
	libc.Xmemset(tls, bp, 0, uint64(80))
	/* check the length of the prefix */
	prefixlen = 0
	s = pattern
	for {
		if !(alphanum(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(s)))) != 0) {
			break
		}
		/* nothing */
		goto _1
	_1:
		;
		prefixlen = prefixlen + 1
		s = s + 1
	}
	if v2 = prefixlen > 0; !v2 {
		libc.X__assert_fail(tls, __ccgo_ts+8871, __ccgo_ts+7881, int32(1506), uintptr(unsafe.Pointer(&__func__69)))
	}
	_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v2 = libc.Xstrncmp(tls, line, pattern, libc.Uint64FromInt32(prefixlen)) == 0; !v2 {
		libc.X__assert_fail(tls, __ccgo_ts+8955, __ccgo_ts+7881, int32(1507), uintptr(unsafe.Pointer(&__func__69)))
	}
	_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
	/* pattern prefix matches; match the rest of the pattern, gather
	 * the parameters
	 */
	s = line + uintptr(prefixlen)
	p = pattern + uintptr(prefixlen)
	match = int32(TRUE) /* so far, pattern matches */
	for match != 0 && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(s))) != int32('\000') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(p))) != int32('\000') {
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(p))) == int32('%') {
			p = p + 1 /* skip '%' */
			if libc.BoolInt32(uint32(*(*uint8)(__ccgo_ptr(p)))-uint32('0') < uint32(10)) != 0 {
				arg = libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(p))) - int32('0')
				if v2 = arg >= 0 && arg <= int32(9); !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+8997, __ccgo_ts+7881, int32(1520), uintptr(unsafe.Pointer(&__func__69)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				p = p + 1 /* skip parameter id */
				if v2 = libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(p))) != int32('\000'); !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+6598, __ccgo_ts+7881, int32(1522), uintptr(unsafe.Pointer(&__func__69)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				/* match the source string up to the character after the digit
				 * (skipping strings in the process
				 */
				e = s
				for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e))) != libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(p))) && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e))) != int32('\000') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e))) != int32('\n') {
					if is_startstring(tls, e) != 0 { /* skip strings */
						e = skipstring(tls, e)
					} else {
						if libc.Xstrchr(tls, __ccgo_ts+9014, libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e)))) != libc.UintptrFromInt32(0) { /* skip parenthized groups */
							e = skippgroup(tls, e)
						}
					}
					if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e))) != int32('\000') {
						e = e + 1
					} /* skip non-alphapetic character (or closing quote of
					 * a string, or the closing paranthese of a group) */
				} /* while */
				/* store the parameter (overrule any earlier) */
				if (*(*[10]uintptr)(__ccgo_ptr(bp)))[arg] != libc.UintptrFromInt32(0) {
					libc.Xfree(tls, (*(*[10]uintptr)(__ccgo_ptr(bp)))[arg])
				} else {
					argsnum = argsnum + 1
				}
				len1 = int32(int64(e) - int64(s))
				(*(*[10]uintptr)(__ccgo_ptr(bp)))[arg] = libc.Xmalloc(tls, libc.Uint64FromInt32(len1+int32(1)))
				if (*(*[10]uintptr)(__ccgo_ptr(bp)))[arg] == libc.UintptrFromInt32(0) {
					error1(tls, int32(103), 0)
				} /* insufficient memory */
				libc.Xstrncpy(tls, (*(*[10]uintptr)(__ccgo_ptr(bp)))[arg], s, libc.Uint64FromInt32(len1))
				*(*uint8)(__ccgo_ptr((*(*[10]uintptr)(__ccgo_ptr(bp)))[arg] + uintptr(len1))) = uint8('\000')
				/* character behind the pattern was matched too */
				if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e))) == libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(p))) {
					s = e + uintptr(1)
				} else {
					if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e))) == int32('\n') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(p))) == int32(';') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(p + libc.UintptrFromInt32(1)))) == int32('\000') && !(sc_needsemicolon != 0) {
						s = e /* allow a trailing ; in the pattern match to end of line */
					} else {
						if v2 = libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e))) == int32('\000') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e))) == int32('\n'); !v2 {
							libc.X__assert_fail(tls, __ccgo_ts+9018, __ccgo_ts+7881, int32(1553), uintptr(unsafe.Pointer(&__func__69)))
						}
						_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
						match = FALSE
						s = e
					}
				} /* if */
				p = p + 1
			} else {
				match = FALSE
			} /* if */
		} else {
			if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(p))) == int32(';') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(p + libc.UintptrFromInt32(1)))) == int32('\000') && !(sc_needsemicolon != 0) {
				/* source may be ';' or end of the line */
				for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(s))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(s))) != int32('\000') {
					s = s + 1
				} /* skip white space */
				if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(s))) != int32(';') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(s))) != int32('\000') {
					match = FALSE
				}
				p = p + 1 /* skip the semicolon in the pattern */
			} else {
				/* skip whitespace between two non-alphanumeric characters, except
				 * for two identical symbols
				 */
				if v2 = p > pattern; !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+9039, __ccgo_ts+7881, int32(1573), uintptr(unsafe.Pointer(&__func__69)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if !(alphanum(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(p)))) != 0) && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(p - libc.UintptrFromInt32(1)))) != libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(p))) {
					for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(s))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(s))) != int32('\000') {
						s = s + 1
					}
				} /* skip white space */
				ch = litchar(tls, unsafe.Pointer(&p), 0) /* this increments "p" */
				if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(s))) != ch {
					match = FALSE
				} else {
					s = s + 1
				} /* this character matches */
			}
		} /* if */
	} /* while */
	if match != 0 && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(p))) == int32('\000') {
		/* if the last character to match is an alphanumeric character, the
		 * current character in the source may not be alphanumeric
		 */
		if v2 = p > pattern; !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+9056, __ccgo_ts+7881, int32(1589), uintptr(unsafe.Pointer(&__func__69)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if alphanum(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(p - libc.UintptrFromInt32(1))))) != 0 && alphanum(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(s)))) != 0 {
			match = FALSE
		}
	} /* if */
	if match != 0 {
		/* calculate the length of the substituted string */
		e = substitution
		len1 = libc.Int32FromInt32(0)
		for {
			if !(libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e))) != int32('\000')) {
				break
			}
			if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e))) == int32('#') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e + libc.UintptrFromInt32(1)))) == int32('%') && libc.BoolInt32(uint32(*(*uint8)(__ccgo_ptr(e + libc.UintptrFromInt32(2))))-uint32('0') < uint32(10)) != 0 {
				stringize = int32(1)
				e = e + 1 /* skip '#' */
			} else {
				stringize = 0
			} /* if */
			if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e))) == int32('%') && libc.BoolInt32(uint32(*(*uint8)(__ccgo_ptr(e + libc.UintptrFromInt32(1))))-uint32('0') < uint32(10)) != 0 && argsnum != 0 {
				arg = libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e + libc.UintptrFromInt32(1)))) - int32('0')
				if v2 = arg >= 0 && arg <= int32(9); !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+8997, __ccgo_ts+7881, int32(1605), uintptr(unsafe.Pointer(&__func__69)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if v2 = stringize == 0 || stringize == int32(1); !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+9082, __ccgo_ts+7881, int32(1606), uintptr(unsafe.Pointer(&__func__69)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if (*(*[10]uintptr)(__ccgo_ptr(bp)))[arg] != libc.UintptrFromInt32(0) {
					len1 = libc.Int32FromUint64(uint64(len1) + (libc.Xstrlen(tls, (*(*[10]uintptr)(__ccgo_ptr(bp)))[arg]) + libc.Uint64FromInt32(libc.Int32FromInt32(2)*stringize)))
					e = e + 1 /* skip %, digit is skipped later */
				} else {
					len1 = len1 + 1
				}
			} else {
				len1 = len1 + 1
			} /* if */
			goto _9
		_9:
			;
			e = e + 1
		} /* for */
		/* check length of the string after substitution */
		if libc.Xstrlen(tls, line)+libc.Uint64FromInt32(len1)-libc.Uint64FromInt32(int32(int64(s)-int64(line))) > buffersize {
			error1(tls, int32(75), 0) /* line too long */
		} else {
			/* substitute pattern */
			strdel(tls, line, libc.Uint64FromInt32(int32(int64(s)-int64(line))))
			e = substitution
			s = line
			for {
				if !(libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e))) != int32('\000')) {
					break
				}
				if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e))) == int32('#') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e + libc.UintptrFromInt32(1)))) == int32('%') && libc.BoolInt32(uint32(*(*uint8)(__ccgo_ptr(e + libc.UintptrFromInt32(2))))-uint32('0') < uint32(10)) != 0 {
					stringize = int32(1)
					e = e + 1 /* skip '#' */
				} else {
					stringize = 0
				} /* if */
				if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e))) == int32('%') && libc.BoolInt32(uint32(*(*uint8)(__ccgo_ptr(e + libc.UintptrFromInt32(1))))-uint32('0') < uint32(10)) != 0 {
					arg = libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e + libc.UintptrFromInt32(1)))) - int32('0')
					if v2 = arg >= 0 && arg <= int32(9); !v2 {
						libc.X__assert_fail(tls, __ccgo_ts+8997, __ccgo_ts+7881, int32(1632), uintptr(unsafe.Pointer(&__func__69)))
					}
					_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
					if (*(*[10]uintptr)(__ccgo_ptr(bp)))[arg] != libc.UintptrFromInt32(0) {
						if stringize != 0 {
							v14 = s
							s = s + 1
							strins(tls, v14, __ccgo_ts+7055, uint64(1))
						}
						strins(tls, s, (*(*[10]uintptr)(__ccgo_ptr(bp)))[arg], libc.Xstrlen(tls, (*(*[10]uintptr)(__ccgo_ptr(bp)))[arg]))
						s = s + uintptr(libc.Xstrlen(tls, (*(*[10]uintptr)(__ccgo_ptr(bp)))[arg]))
						if stringize != 0 {
							v14 = s
							s = s + 1
							strins(tls, v14, __ccgo_ts+7055, uint64(1))
						}
						e = e + 1 /* skip %, digit is skipped later */
					} else {
						strins(tls, s, e, uint64(1))
						s = s + 1
					} /* if */
				} else {
					if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(e))) == int32('"') {
						p = e
						if is_startstring(tls, e) != 0 { /* skip strings */
							e = skipstring(tls, e)
							strins(tls, s, p, libc.Uint64FromInt64(int64(e)-int64(p)+libc.Int64FromInt32(1)))
							s = s + uintptr(int64(e)-int64(p)+libc.Int64FromInt32(1))
						} else {
							strins(tls, s, e, uint64(1))
							s = s + 1
						}
					} else {
						strins(tls, s, e, uint64(1))
						s = s + 1
					}
				} /* if */
				goto _12
			_12:
				;
				e = e + 1
			} /* for */
		} /* if */
	} /* if */
	arg = 0
	for {
		if !(arg < int32(10)) {
			break
		}
		if (*(*[10]uintptr)(__ccgo_ptr(bp)))[arg] != libc.UintptrFromInt32(0) {
			libc.Xfree(tls, (*(*[10]uintptr)(__ccgo_ptr(bp)))[arg])
		}
		goto _16
	_16:
		;
		arg = arg + 1
	}
	return match
}

var __func__69 = [13]int8{'s', 'u', 'b', 's', 't', 'p', 'a', 't', 't', 'e', 'r', 'n'}

func substallpatterns(tls *libc.TLS, line uintptr, buffersize int32) {
	var end, start, subst uintptr
	var prefixlen int32
	var v1 bool
	_, _, _, _, _ = end, prefixlen, start, subst, v1
	start = line
	for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(start))) != int32('\000') {
		/* find the start of a prefix (skip all non-alphabetic characters),
		 * also skip strings
		 */
		for !(alpha(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(start)))) != 0) && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(start))) != int32('\000') {
			/* skip strings */
			if is_startstring(tls, start) != 0 {
				start = skipstring(tls, start)
				if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(start))) == int32('\000') {
					break
				} /* abort loop on error */
			} /* if */
			start = start + 1 /* skip non-alphapetic character (or closing quote of a string) */
		} /* while */
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(start))) == int32('\000') {
			break
		} /* abort loop on error */
		/* if matching the operator "defined", skip it plus the symbol behind it */
		if libc.Xstrncmp(tls, start, __ccgo_ts+7560, uint64(7)) == 0 && !(libc.BoolInt32(libc.Uint32FromInt8(libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(start + libc.UintptrFromInt32(7)))))|libc.Uint32FromInt32(32)-libc.Uint32FromUint8('a') < libc.Uint32FromInt32(26)) != 0) {
			start = start + uintptr(7) /* skip "defined" */
			/* skip white space & parantheses */
			for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(start))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(start))) != int32('\000') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(start))) == int32('(') {
				start = start + 1
			}
			/* skip the symbol behind it */
			for alphanum(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(start)))) != 0 {
				start = start + 1
			}
			/* drop back into the main loop */
			continue
		} /* if */
		/* get the prefix (length), look for a matching definition */
		prefixlen = 0
		end = start
		for alphanum(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(end)))) != 0 {
			prefixlen = prefixlen + 1
			end = end + 1
		} /* while */
		if v1 = prefixlen > 0; !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+8871, __ccgo_ts+7881, int32(1711), uintptr(unsafe.Pointer(&__func__70)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		subst = find_subst(tls, start, prefixlen)
		if subst != libc.UintptrFromInt32(0) {
			/* properly match the pattern and substitute */
			if !(substpattern(tls, start, libc.Uint64FromInt32(buffersize-int32(int64(start)-int64(line))), (*stringpair)(unsafe.Pointer(subst)).Ffirst, (*stringpair)(unsafe.Pointer(subst)).Fsecond) != 0) {
				start = end
			} /* match failed, skip this prefix */
			/* match succeeded: do not update "start", because the substitution text
			 * may be matched by other macros
			 */
		} else {
			start = end /* no macro with this prefix, skip this prefix */
		} /* if */
	} /* while */
}

var __func__70 = [17]int8{'s', 'u', 'b', 's', 't', 'a', 'l', 'l', 'p', 'a', 't', 't', 'e', 'r', 'n', 's'}

// C documentation
//
//	/*  scanplus
//	 *  Look for + in the string and (if not there) in the remainder of the file,
//	 *  but restore (or keep intact):
//	 *  - the current position in the file
//	 *  - the comment parsing state
//	 *  - the line buffer used by the lexical analyser
//	 *  - the active line number and the active file
//	 *
//	 *  The function returns 1 if a plus was found and 0 if not
//	 */
func scanplus(tls *libc.TLS, lptr uintptr) (r int32) {
	var found, localcomment int16
	var localbuf, v1 uintptr
	_, _, _, _ = found, localbuf, localcomment, v1
	/* first look for the plus in the remainder of the string */
	for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
		lptr = lptr + 1
	}
	if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('+') {
		return int32(1)
	}
	if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
		return 0
	} /* stumbled on something that is not a plus and not white-space */
	/* the plus was not on the active line, read more lines from the current
	 * file (but save its position first)
	 */
	if inpf == libc.UintptrFromInt32(0) || pc_eofsrc(tls, inpf) != 0 {
		return 0
	} /* quick exit: cannot read after EOF */
	v1 = libc.Xmalloc(tls, libc.Uint64FromInt32(libc.Int32FromInt32(sLINEMAX)+libc.Int32FromInt32(1))*libc.Uint64FromInt64(1))
	localbuf = v1
	if v1 == libc.UintptrFromInt32(0) {
		return 0
	}
	inpfmark = pc_getpossrc(tls, inpf)
	localcomment = icomment
	found = 0
	/* read from the file, skip preprocessing, but strip off comments */
	for !(found != 0) && pc_readsrc(tls, inpf, localbuf, int32(sLINEMAX)) != libc.UintptrFromInt32(0) {
		stripcom(tls, localbuf)
		lptr = localbuf
		/* skip white space */
		for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
			lptr = lptr + 1
		}
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('+') {
			found = int16(1)
		} else {
			if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
				break
			}
		} /* stumbled on something that is not a plus and not white-space */
	} /* while */
	/* clean up & reset */
	libc.Xfree(tls, localbuf)
	pc_resetsrc(tls, inpf, inpfmark)
	icomment = localcomment
	return int32(found)
}

var inpfmark = libc.UintptrFromInt32(0)

// C documentation
//
//	/*  preprocess
//	 *
//	 *  Reads a line by readline() into "pline" and performs basic preprocessing:
//	 *  deleting comments, skipping lines with false "#if.." code and recognizing
//	 *  other compiler directives. There is an indirect recursion: lex() calls
//	 *  preprocess() if a new line must be read, preprocess() calls command(),
//	 *  which at his turn calls lex() to identify the token.
//	 *
//	 *  Global references: lptr     (altered)
//	 *                     pline    (altered)
//	 *                     freading (referred to only)
//	 */
func preprocess(tls *libc.TLS) {
	var iscommand int32
	var v1 bool
	_, _ = iscommand, v1
	if !(freading != 0) {
		return
	}
	for cond := true; cond; cond = iscommand != int32(CMD_NONE) && iscommand != int32(CMD_TERM) && freading != 0 {
		readline(tls, uintptr(unsafe.Pointer(&pline)))
		stripcom(tls, uintptr(unsafe.Pointer(&pline))) /* ??? no need for this when reading back from list file (in the second pass) */
		lptr = uintptr(unsafe.Pointer(&pline))         /* set "line pointer" to start of the parsing buffer */
		iscommand = command(tls)
		if iscommand != int32(CMD_NONE) {
			errorset(tls, sRESET, 0)
		} /* reset error flag ("panic mode") on empty line or directive */
		if iscommand == int32(CMD_NONE) {
			if v1 = lptr != uintptr(unsafe.Pointer(&term_expr)); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+9115, __ccgo_ts+7881, int32(1809), uintptr(unsafe.Pointer(&__func__71)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			substallpatterns(tls, uintptr(unsafe.Pointer(&pline)), int32(sLINEMAX))
			lptr = uintptr(unsafe.Pointer(&pline)) /* reset "line pointer" to start of the parsing buffer */
		} /* if */
		if sc_status == int32(statFIRST) && sc_listing != 0 && freading != 0 && (iscommand == int32(CMD_NONE) || iscommand == int32(CMD_EMPTYLINE) || iscommand == int32(CMD_DIRECTIVE)) {
			listline = listline + 1
			if fline != listline {
				listline = fline
				setlinedirect(tls, fline)
			} /* if */
			if iscommand == int32(CMD_EMPTYLINE) {
				pc_writeasm(tls, outf, __ccgo_ts+134)
			} else {
				pc_writeasm(tls, outf, uintptr(unsafe.Pointer(&pline)))
			}
		} /* if */
	} /* enddo */
}

var __func__71 = [11]int8{'p', 'r', 'e', 'p', 'r', 'o', 'c', 'e', 's', 's'}

func unpackedstring(tls *libc.TLS, lptr uintptr, flags int32) (r uintptr) {
	for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('"') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('\a') { /* ignore '\a' (which was inserted at a line concatenation) */
			lptr = lptr + 1
			continue
		} /* if */
		litadd(tls, litchar(tls, unsafe.Pointer(&lptr), flags|int32(UTF8MODE))) /* litchar() alters "lptr" */
	} /* while */
	litadd(tls, 0) /* terminate string */
	return lptr
}

func packedstring(tls *libc.TLS, lptr uintptr, flags int32) (r uintptr) {
	var c, val ucell
	var i int32
	_, _, _ = c, i, val
	i = libc.Int32FromUint64(libc.Uint64FromInt64(4) - libc.Uint64FromInt32(libc.Int32FromInt32(sCHARBITS)/libc.Int32FromInt32(8))) /* start at most significant byte */
	val = uint32(0)
	for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('"') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') {
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('\a') { /* ignore '\a' (which was inserted at a line concatenation) */
			lptr = lptr + 1
			continue
		} /* if */
		c = libc.Uint32FromInt32(litchar(tls, unsafe.Pointer(&lptr), flags)) /* litchar() alters "lptr" */
		if c >= libc.Uint32FromInt32(libc.Int32FromInt32(1)<<libc.Int32FromInt32(sCHARBITS)) {
			error1(tls, int32(43), 0)
		} /* character constant exceeds range */
		val = val | c<<(libc.Int32FromInt32(8)*i)
		if i == 0 {
			litadd(tls, libc.Int32FromUint32(val))
			val = uint32(0)
		} /* if */
		i = libc.Int32FromUint64((libc.Uint64FromInt32(i) + uint64(4) - libc.Uint64FromInt32(libc.Int32FromInt32(sCHARBITS)/libc.Int32FromInt32(8))) % uint64(4))
	} /* if */
	/* save last code; make sure there is at least one terminating zero character */
	if i != libc.Int32FromUint64(libc.Uint64FromInt64(4)-libc.Uint64FromInt32(libc.Int32FromInt32(sCHARBITS)/libc.Int32FromInt32(8))) {
		litadd(tls, libc.Int32FromUint32(val))
	} else {
		litadd(tls, 0)
	} /* add full cell of zeros */
	return lptr
}

/*  lex(lexvalue,lexsym)        Lexical Analysis
 *
 *  lex() first deletes leading white space, then checks for multi-character
 *  operators, keywords (including most compiler directives), numbers,
 *  labels, symbols and literals (literal characters are converted to a number
 *  and are returned as such). If every check fails, the line must contain
 *  a single-character operator. So, lex() returns this character. In the other
 *  case (something did match), lex() returns the number of the token. All
 *  these tokens have been assigned numbers above 255.
 *
 *  Some tokens have "attributes":
 *     tNUMBER        the value of the number is return in "lexvalue".
 *     tRATIONAL      the value is in IEEE 754 encoding or in fixed point
 *                    encoding in "lexvalue".
 *     tSYMBOL        the first sNAMEMAX characters of the symbol are
 *                    stored in a buffer, a pointer to this buffer is
 *                    returned in "lexsym".
 *     tLABEL         the first sNAMEMAX characters of the label are
 *                    stored in a buffer, a pointer to this buffer is
 *                    returned in "lexsym".
 *     tSTRING        the string is stored in the literal pool, the index
 *                    in the literal pool to this string is stored in
 *                    "lexvalue".
 *
 *  lex() stores all information (the token found and possibly its attribute)
 *  in global variables. This allows a token to be examined twice. If "_pushed"
 *  is true, this information is returned.
 *
 *  Global references: lptr          (altered)
 *                     fline         (referred to only)
 *                     litidx        (referred to only)
 *                     _lextok, _lexval, _lexstr
 *                     _pushed
 */

var _pushed int32
var _lextok int32
var _lexval cell
var _lexstr [4096]int8
var _lexnewline int32

func lexinit(tls *libc.TLS) {
	stkidx = 0      /* index for pushstk() and popstk() */
	iflevel = 0     /* preprocessor: nesting of "#if" is currently 0 */
	skiplevel = 0   /* preprocessor: not currently skipping */
	icomment = 0    /* currently not in a multiline comment */
	_pushed = FALSE /* no token pushed back into lex */
	_lexnewline = FALSE
}

func lex__ccgo_gp(tls *libc.TLS, lexvalue unsafe.Pointer, lexsym unsafe.Pointer) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var cat, docstr, starttoken, tokptr, v11, v12 uintptr
	var i, newline, segmentflags, stringflags, toolong, v1 int32
	var v9 bool
	var v5 cell
	_, _, _, _, _, _, _, _, _, _, _, _, _, _ = cat, docstr, i, newline, segmentflags, starttoken, stringflags, tokptr, toolong, v1, v11, v12, v5, v9
	if _pushed != 0 {
		_pushed = FALSE /* reset "_pushed" flag */
		*(*cell)(lexvalue) = _lexval
		*(*uintptr)(lexsym) = uintptr(unsafe.Pointer(&_lexstr))
		return _lextok
	} /* if */
	_lextok = 0 /* preset all values */
	_lexval = 0
	_lexstr[0] = int8('\000')
	*(*cell)(lexvalue) = _lexval
	*(*uintptr)(lexsym) = uintptr(unsafe.Pointer(&_lexstr))
	_lexnewline = FALSE
	if !(freading != 0) {
		return 0
	}
	newline = libc.BoolInt32(lptr == uintptr(unsafe.Pointer(&pline)))    /* does lptr point to start of line buffer */
	for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') { /* delete leading white space */
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('\000') {
			preprocess(tls) /* preprocess resets "lptr" */
			if !(freading != 0) {
				return 0
			}
			if lptr == uintptr(unsafe.Pointer(&term_expr)) { /* special sequence to terminate a pending expression */
				v1 = libc.Int32FromInt32(tENDEXPR)
				_lextok = v1
				return v1
			}
			_lexnewline = int32(TRUE) /* set this after preprocess(), because
			 * preprocess() calls lex() recursively */
			newline = int32(TRUE)
		} else {
			lptr = lptr + uintptr(1)
		} /* if */
	} /* while */
	if newline != 0 {
		stmtindent = 0
		i = 0
		for {
			if !(i < int32(int64(lptr)-__predefined_ptrdiff_t(uintptr(unsafe.Pointer(&pline))))) {
				break
			}
			if libc.Int32FromUint8(pline[i]) == int32('\t') && sc_tabsize > 0 {
				stmtindent = stmtindent + (sc_tabsize - (stmtindent+sc_tabsize)%sc_tabsize)
			} else {
				stmtindent = stmtindent + 1
			}
			goto _2
		_2:
			;
			i = i + 1
		}
	} /* if */
	i = int32(tFIRST)
	tokptr = uintptr(unsafe.Pointer(&sc_tokens))
	for i <= int32(tMIDDLE) { /* match multi-character operators */
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(tokptr))))) && match(tls, *(*uintptr)(__ccgo_ptr(tokptr)), FALSE) != 0 {
			_lextok = i
			if pc_docexpr != 0 { /* optionally concatenate to documentation string */
				insert_autolist(tls, *(*uintptr)(__ccgo_ptr(tokptr)))
			}
			return _lextok
		} /* if */
		i = i + int32(1)
		tokptr = tokptr + uintptr(1)*8
	} /* while */
	for i <= int32(tLAST) { /* match reserved words and compiler directives */
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(tokptr))))) && match(tls, *(*uintptr)(__ccgo_ptr(tokptr)), int32(TRUE)) != 0 {
			_lextok = i
			errorset(tls, sRESET, 0) /* reset error flag (clear the "panic mode")*/
			if pc_docexpr != 0 {     /* optionally concatenate to documentation string */
				insert_autolist(tls, *(*uintptr)(__ccgo_ptr(tokptr)))
			}
			return _lextok
		} /* if */
		i = i + int32(1)
		tokptr = tokptr + uintptr(1)*8
	} /* while */
	starttoken = lptr /* save start pointer (for concatenating to documentation string) */
	v1 = number(tls, uintptr(unsafe.Pointer(&_lexval)), lptr)
	i = v1
	if v1 != 0 { /* number */
		_lextok = int32(tNUMBER)
		*(*cell)(lexvalue) = _lexval
		lptr = lptr + uintptr(i)
	} else {
		v1 = ftoi(tls, uintptr(unsafe.Pointer(&_lexval)), lptr)
		i = v1
		if v1 != 0 {
			_lextok = int32(tRATIONAL)
			*(*cell)(lexvalue) = _lexval
			lptr = lptr + uintptr(i)
		} else {
			if alpha(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(lptr)))) != 0 { /* symbol or label */
				/*  Note: only sNAMEMAX characters are significant. The compiler
				 *        generates a warning if a symbol exceeds this length.
				 */
				_lextok = int32(tSYMBOL)
				i = 0
				toolong = 0
				for alphanum(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(lptr)))) != 0 {
					_lexstr[i] = libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(lptr)))
					lptr = lptr + uintptr(1)
					if i < int32(sNAMEMAX) {
						i = i + int32(1)
					} else {
						toolong = int32(1)
					}
				} /* while */
				_lexstr[i] = int8('\000')
				if toolong != 0 {
					error1(tls, int32(200), libc.VaList(bp+8, uintptr(unsafe.Pointer(&_lexstr)), int32(sNAMEMAX)))
				} /* symbol too long, truncated to sNAMEMAX chars */
				if int32(_lexstr[0]) == int32('@') && int32(_lexstr[int32(1)]) == int32('\000') {
					_lextok = int32('@') /* '@' all alone is not a symbol, it is an operator */
				} else {
					if int32(_lexstr[0]) == int32('_') && int32(_lexstr[int32(1)]) == int32('\000') {
						_lextok = int32('_') /* '_' by itself is not a symbol, it is a placeholder */
					}
				} /* if */
				if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32(':') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr + libc.UintptrFromInt32(1)))) != int32(':') && _lextok != int32('@') {
					if sc_allowtags != 0 {
						_lextok = int32(tLABEL)  /* it wasn't a normal symbol, it was a label/tagname */
						lptr = lptr + uintptr(1) /* skip colon */
					} else {
						if find_constval(tls, uintptr(unsafe.Pointer(&tagname_tab)), uintptr(unsafe.Pointer(&_lexstr)), 0) != libc.UintptrFromInt32(0) {
							/* this looks like a tag override (because a tag with this name
							 * exists), but tags are not allowed right now, so it is probably an
							 * error
							 */
							error1(tls, int32(220), 0)
						}
					} /* if */
				} /* if */
			} else {
				if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('"') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32(sc_ctrlchar) && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr + libc.UintptrFromInt32(1)))) == int32('"') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('!') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr + libc.UintptrFromInt32(1)))) == int32('"') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('!') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr + libc.UintptrFromInt32(1)))) == int32(sc_ctrlchar) && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr + libc.UintptrFromInt32(2)))) == int32('"') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32(sc_ctrlchar) && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr + libc.UintptrFromInt32(1)))) == int32('!') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr + libc.UintptrFromInt32(2)))) == int32('"') { /* packed raw string */
					if sLiteralQueueDisabled != 0 {
						_lextok = int32(tPENDING_STRING)
						return _lextok
					}
					_lextok = int32(tSTRING)
					v5 = litidx
					_lexval = v5
					*(*cell)(lexvalue) = v5
					_lexstr[0] = int8('\000')
					stringflags = -int32(1) /* to mark the first segment */
					for {
						if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('!') {
							if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr + libc.UintptrFromInt32(1)))) == int32(sc_ctrlchar) {
								v1 = libc.Int32FromInt32(RAWMODE) | libc.Int32FromInt32(ISPACKED)
							} else {
								v1 = int32(ISPACKED)
							}
							segmentflags = v1
						} else {
							if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32(sc_ctrlchar) {
								if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr + libc.UintptrFromInt32(1)))) == int32('!') {
									v1 = libc.Int32FromInt32(RAWMODE) | libc.Int32FromInt32(ISPACKED)
								} else {
									v1 = int32(RAWMODE)
								}
								segmentflags = v1
							} else {
								segmentflags = 0
							}
						}
						if segmentflags&int32(ISPACKED) != 0 {
							lptr = lptr + uintptr(1)
						} /* skip '!' character */
						if segmentflags&int32(RAWMODE) != 0 {
							lptr = lptr + uintptr(1)
						} /* skip "escape" character too */
						if v9 = libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('"'); !v9 {
							libc.X__assert_fail(tls, __ccgo_ts+9131, __ccgo_ts+7881, int32(2080), uintptr(unsafe.Pointer(&__func__72)))
						}
						_ = v9 || libc.Bool(libc.Int32FromInt32(0) != 0)
						lptr = lptr + uintptr(1) /* skip double quote too */
						if stringflags == -int32(1) {
							stringflags = segmentflags
						} else {
							if stringflags != segmentflags {
								error1(tls, int32(238), 0)
							}
						} /* mixing packed/unpacked/raw strings in concatenation */
						cat = libc.Xstrchr(tls, uintptr(unsafe.Pointer(&_lexstr)), int32('\000'))
						if v9 = cat != libc.UintptrFromInt32(0); !v9 {
							libc.X__assert_fail(tls, __ccgo_ts+9143, __ccgo_ts+7881, int32(2087), uintptr(unsafe.Pointer(&__func__72)))
						}
						_ = v9 || libc.Bool(libc.Int32FromInt32(0) != 0)
						for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('"') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\000') && int64(cat)-__predefined_ptrdiff_t(uintptr(unsafe.Pointer(&_lexstr))) < int64(sLINEMAX) {
							if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) != int32('\a') { /* ignore '\a' (which was inserted at a line concatenation) */
								v11 = cat
								cat = cat + 1
								*(*int8)(__ccgo_ptr(v11)) = libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(lptr)))
								if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32(sc_ctrlchar) && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr + libc.UintptrFromInt32(1)))) != int32('\000') {
									v11 = cat
									cat = cat + 1
									lptr = lptr + 1
									v12 = lptr
									*(*int8)(__ccgo_ptr(v11)) = libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(v12)))
								} /* skip escape character plus the escaped character */
							} /* if */
							lptr = lptr + 1
						} /* while */
						*(*int8)(__ccgo_ptr(cat)) = int8('\000') /* terminate string */
						if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('"') {
							lptr = lptr + uintptr(1)
						} else {
							error1(tls, int32(37), 0)
						} /* invalid (non-terminated) string */
						/* see whether an ellipsis is following the string */
						if !(scanplus(tls, lptr) != 0) {
							break
						} /* no concatenation of string literals */
						/* there is an ellipses, go on parsing (this time with full preprocessing) */
						for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') {
							if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('\000') {
								preprocess(tls) /* preprocess resets "lptr" */
								if v9 = freading != 0 && lptr != uintptr(unsafe.Pointer(&term_expr)); !v9 {
									libc.X__assert_fail(tls, __ccgo_ts+9153, __ccgo_ts+7881, int32(2108), uintptr(unsafe.Pointer(&__func__72)))
								}
								_ = v9 || libc.Bool(libc.Int32FromInt32(0) != 0)
							} else {
								lptr = lptr + 1
							} /* if */
						} /* while */
						if v9 = freading != 0 && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('+'); !v9 {
							libc.X__assert_fail(tls, __ccgo_ts+9181, __ccgo_ts+7881, int32(2113), uintptr(unsafe.Pointer(&__func__72)))
						}
						_ = v9 || libc.Bool(libc.Int32FromInt32(0) != 0)
						lptr = lptr + uintptr(1)
						for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) <= int32(' ') {
							if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('\000') {
								preprocess(tls) /* preprocess resets "lptr" */
								if v9 = freading != 0 && lptr != uintptr(unsafe.Pointer(&term_expr)); !v9 {
									libc.X__assert_fail(tls, __ccgo_ts+9153, __ccgo_ts+7881, int32(2118), uintptr(unsafe.Pointer(&__func__72)))
								}
								_ = v9 || libc.Bool(libc.Int32FromInt32(0) != 0)
							} else {
								lptr = lptr + 1
							} /* if */
						} /* while */
						if !(freading != 0) || !(libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('"') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32(sc_ctrlchar) && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr + libc.UintptrFromInt32(1)))) == int32('"') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('!') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr + libc.UintptrFromInt32(1)))) == int32('"') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('!') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr + libc.UintptrFromInt32(1)))) == int32(sc_ctrlchar) && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr + libc.UintptrFromInt32(2)))) == int32('"') || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32(sc_ctrlchar) && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr + libc.UintptrFromInt32(1)))) == int32('!') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr + libc.UintptrFromInt32(2)))) == int32('"')) {
							error1(tls, int32(37), 0) /* invalid string concatenation */
							break
						} /* if */
						goto _6
					_6:
					} /* for */
					if sc_packstr != 0 {
						stringflags = stringflags ^ int32(ISPACKED)
					} /* invert packed/unpacked parameters */
					if stringflags&int32(ISPACKED) != 0 {
						packedstring(tls, uintptr(unsafe.Pointer(&_lexstr)), stringflags)
					} else {
						unpackedstring(tls, uintptr(unsafe.Pointer(&_lexstr)), stringflags)
					}
				} else {
					if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('\'') { /* character literal */
						lptr = lptr + uintptr(1) /* skip quote */
						_lextok = int32(tNUMBER)
						v5 = litchar(tls, unsafe.Pointer(&lptr), int32(UTF8MODE))
						_lexval = v5
						*(*cell)(lexvalue) = v5
						if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32('\'') {
							lptr = lptr + uintptr(1)
						} else {
							error1(tls, int32(27), 0)
						} /* invalid character constant (must be one character) */
					} else {
						if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) == int32(';') { /* semicolumn resets "error" flag */
							_lextok = int32(';')
							lptr = lptr + uintptr(1)
							errorset(tls, sRESET, 0) /* reset error flag (clear the "panic mode")*/
						} else {
							_lextok = libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(lptr))) /* if every match fails, return the character */
							lptr = lptr + uintptr(1)                                   /* increase the "lptr" pointer */
						}
					}
				}
			}
		}
	} /* if */
	if pc_docexpr != 0 { /* optionally concatenate to documentation string */
		docstr = libc.Xmalloc(tls, libc.Uint64FromInt32(int32(int64(lptr)-int64(starttoken))+libc.Int32FromInt32(1))*uint64(1))
		if docstr != libc.UintptrFromInt32(0) {
			libc.Xstrncpy(tls, docstr, starttoken, libc.Uint64FromInt32(int32(int64(lptr)-int64(starttoken))))
			*(*int8)(__ccgo_ptr(docstr + uintptr(int32(int64(lptr)-int64(starttoken))))) = int8('\000')
			insert_autolist(tls, docstr)
			libc.Xfree(tls, docstr)
		} /* if */
	} /* if */
	return _lextok
}

var __func__72 = [4]int8{'l', 'e', 'x'}

func lex(tls *libc.TLS, lexvalue uintptr, lexsym uintptr) int32 {
	return lex__ccgo_gp(tls, unsafe.Pointer(lexvalue), unsafe.Pointer(lexsym))
}

// C documentation
//
//	/*  lexpush
//	 *
//	 *  Pushes a token back, so the next call to lex() will return the token
//	 *  last examined, instead of a new token.
//	 *
//	 *  Only one token can be pushed back.
//	 *
//	 *  In fact, lex() already stores the information it finds into global
//	 *  variables, so all that is to be done is set a flag that informs lex()
//	 *  to read and return the information from these variables, rather than
//	 *  to read in a new token from the input file.
//	 */
func lexpush(tls *libc.TLS) {
	var v1 bool
	_ = v1
	if _lextok == int32(tPENDING_STRING) {
		// Don't push back fake tokens.
		return
	}
	if v1 = _pushed == FALSE; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9206, __ccgo_ts+7881, int32(2186), uintptr(unsafe.Pointer(&__func__73)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	_pushed = int32(TRUE)
}

var __func__73 = [8]int8{'l', 'e', 'x', 'p', 'u', 's', 'h'}

// C documentation
//
//	/*  lexclr
//	 *
//	 *  Sets the variable "_pushed" to 0 to make sure lex() will read in a new
//	 *  symbol (a not continue with some old one). This is required upon return
//	 *  from Assembler mode.
//	 */
func lexclr(tls *libc.TLS, clreol int32) {
	var v1 bool
	_ = v1
	_pushed = FALSE
	if clreol != 0 {
		lptr = libc.Xstrchr(tls, uintptr(unsafe.Pointer(&pline)), int32('\000'))
		if v1 = lptr != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+9221, __ccgo_ts+7881, int32(2201), uintptr(unsafe.Pointer(&__func__74)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	} /* if */
}

var __func__74 = [7]int8{'l', 'e', 'x', 'c', 'l', 'r'}

// C documentation
//
//	/*  matchtoken
//	 *
//	 *  This routine is useful if only a simple check is needed. If the token
//	 *  differs from the one expected, it is pushed back.
//	 *  This function returns 1 for "token found" and 2 for "implied statement
//	 *  termination token" found --the statement termination is an end of line in
//	 *  an expression where there is no pending operation. Such an implied token
//	 *  (i.e. not present in the source code) should not be pushed back, which is
//	 *  why it is sometimes important to distinguish the two.
//	 */
func matchtoken(tls *libc.TLS, token int32) (r int32) {
	var str uintptr
	var tok int32
	var val cell
	_, _, _ = str, tok, val
	tok = lex__ccgo_gp(tls, unsafe.Pointer(&val), unsafe.Pointer(&str))
	if tok == token || token == int32(tTERM) && (tok == int32(';') || tok == int32(tENDEXPR)) {
		return int32(1)
	} else {
		if !(sc_needsemicolon != 0) && token == int32(tTERM) && (_lexnewline != 0 || !(freading != 0)) {
			/* Push "tok" back, because it is the token following the implicit statement
			 * termination (newline) token.
			 */
			lexpush(tls)
			return int32(2)
		} else {
			lexpush(tls)
			return 0
		}
	} /* if */
}

// C documentation
//
//	/*  tokeninfo
//	 *
//	 *  Returns additional information of a token after using "matchtoken()"
//	 *  or needtoken(). It does no harm using this routine after a call to
//	 *  "lex()", but lex() already returns the same information.
//	 *
//	 *  The token itself is the return value. Normally, this one is already known.
//	 */
func tokeninfo(tls *libc.TLS, val uintptr, str uintptr) (r int32) {
	var v1 bool
	_ = v1
	/* if the token was pushed back, tokeninfo() returns the token and
	 * parameters of the *next* token, not of the *current* token.
	 */
	if v1 = !(_pushed != 0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9232, __ccgo_ts+7881, int32(2249), uintptr(unsafe.Pointer(&__func__75)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	*(*cell)(__ccgo_ptr(val)) = _lexval
	*(*uintptr)(__ccgo_ptr(str)) = uintptr(unsafe.Pointer(&_lexstr))
	return _lextok
}

var __func__75 = [10]int8{'t', 'o', 'k', 'e', 'n', 'i', 'n', 'f', 'o'}

// C documentation
//
//	/*  needtoken
//	 *
//	 *  This routine checks for a required token and gives an error message if
//	 *  it isn't there (and returns 0/FALSE in that case). Like function matchtoken(),
//	 *  this function returns 1 for "token found" and 2 for "statement termination
//	 *  token" found; see function matchtoken() for details.
//	 *
//	 *  Global references: _lextok;
//	 */
func needtoken(tls *libc.TLS, token int32) (r int32) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var t, v1 int32
	var v2 bool
	var _ /* s1 at bp+0 */ [20]int8
	var _ /* s2 at bp+20 */ [20]int8
	_, _, _ = t, v1, v2
	v1 = matchtoken(tls, token)
	t = v1
	if v1 != 0 {
		return t
	} else {
		/* token already pushed back */
		if v2 = _pushed != 0; !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+9241, __ccgo_ts+7881, int32(2273), uintptr(unsafe.Pointer(&__func__76)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if token < int32(256) {
			libc.Xsprintf(tls, bp, __ccgo_ts+8847, libc.VaList(bp+48, int32(int8(token))))
		} else {
			libc.Xstrcpy(tls, bp, sc_tokens[token-int32(tFIRST)])
		} /* multi-character symbol */
		if !(freading != 0) {
			libc.Xstrcpy(tls, bp+20, __ccgo_ts+8148)
		} else {
			if _lextok < int32(256) {
				libc.Xsprintf(tls, bp+20, __ccgo_ts+8847, libc.VaList(bp+48, int32(int8(_lextok))))
			} else {
				libc.Xstrcpy(tls, bp+20, sc_tokens[_lextok-int32(tFIRST)])
			}
		}
		error1(tls, int32(1), libc.VaList(bp+48, bp, bp+20)) /* expected ..., but found ... */
		return FALSE
	} /* if */
}

var __func__76 = [10]int8{'n', 'e', 'e', 'd', 't', 'o', 'k', 'e', 'n'}

// C documentation
//
//	/*  match
//	 *
//	 *  Compares a series of characters from the input file with the characters
//	 *  in "st" (that contains a token). If the token on the input file matches
//	 *  "st", the input file pointer "lptr" is adjusted to point to the next
//	 *  token, otherwise "lptr" remains unaltered.
//	 *
//	 *  If the parameter "end: is true, match() requires that the first character
//	 *  behind the recognized token is non-alphanumeric.
//	 *
//	 *  Global references: lptr   (altered)
//	 */
func match(tls *libc.TLS, st uintptr, end int32) (r int32) {
	var k int32
	var ptr uintptr
	_, _ = k, ptr
	k = 0
	ptr = lptr
	for *(*int8)(__ccgo_ptr(st + uintptr(k))) != 0 {
		if libc.Int32FromUint8(libc.Uint8FromInt8(*(*int8)(__ccgo_ptr(st + uintptr(k))))) != libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(ptr))) {
			return 0
		}
		k = k + int32(1)
		ptr = ptr + uintptr(1)
	} /* while */
	if end != 0 { /* symbol must terminate with non-alphanumeric char */
		if alphanum(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(ptr)))) != 0 {
			return 0
		}
	} /* if */
	lptr = ptr /* match found, skip symbol */
	return int32(1)
}

func chk_grow_litq(tls *libc.TLS) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var p uintptr
	_ = p
	if litidx >= litmax {
		litmax = litmax + int32(sDEF_LITMAX)
		p = libc.Xrealloc(tls, litq, libc.Uint64FromInt32(litmax)*uint64(4))
		if p == libc.UintptrFromInt32(0) {
			error1(tls, int32(102), libc.VaList(bp+8, __ccgo_ts+9249))
		} /* literal table overflow (fatal error) */
		litq = p
	} /* if */
}

// C documentation
//
//	/*  litadd
//	 *
//	 *  Adds a value at the end of the literal queue. The literal queue is used
//	 *  for literal strings used in functions and for initializing array variables.
//	 *
//	 *  Global references: litidx  (altered)
//	 *                     litq    (altered)
//	 */
func litadd(tls *libc.TLS, value cell) {
	var v1 bool
	var v3 int32
	_, _ = v1, v3
	if v1 = !(sLiteralQueueDisabled != 0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9263, __ccgo_ts+7881, int32(2345), uintptr(unsafe.Pointer(&__func__77)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	chk_grow_litq(tls)
	if v1 = litidx < litmax; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9286, __ccgo_ts+7881, int32(2347), uintptr(unsafe.Pointer(&__func__77)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	v3 = litidx
	litidx = litidx + 1
	*(*cell)(__ccgo_ptr(litq + uintptr(v3)*4)) = value
}

var __func__77 = [7]int8{'l', 'i', 't', 'a', 'd', 'd'}

// C documentation
//
//	/*  litinsert
//	 *
//	 *  Inserts a value into the literal queue. This is sometimes necessary for
//	 *  initializing multi-dimensional arrays.
//	 *
//	 *  Global references: litidx  (altered)
//	 *                     litq    (altered)
//	 */
func litinsert(tls *libc.TLS, value cell, pos int32) {
	var v1 bool
	_ = v1
	if v1 = !(sLiteralQueueDisabled != 0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9263, __ccgo_ts+7881, int32(2361), uintptr(unsafe.Pointer(&__func__78)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	chk_grow_litq(tls)
	if v1 = litidx < litmax; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9286, __ccgo_ts+7881, int32(2363), uintptr(unsafe.Pointer(&__func__78)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = pos >= 0 && pos <= litidx; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9300, __ccgo_ts+7881, int32(2364), uintptr(unsafe.Pointer(&__func__78)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	libc.Xmemmove(tls, litq+uintptr(pos+libc.Int32FromInt32(1))*4, litq+uintptr(pos)*4, libc.Uint64FromInt32(litidx-pos)*uint64(4))
	litidx = litidx + 1
	*(*cell)(__ccgo_ptr(litq + uintptr(pos)*4)) = value
}

var __func__78 = [10]int8{'l', 'i', 't', 'i', 'n', 's', 'e', 'r', 't'}

// C documentation
//
//	/*  litchar
//	 *
//	 *  Return current literal character and increase the pointer to point
//	 *  just behind this literal character.
//	 *
//	 *  Note: standard "escape sequences" are suported, but the backslash may be
//	 *        replaced by another character; the syntax '\ddd' is supported,
//	 *        but ddd must be decimal!
//	 */
func litchar(tls *libc.TLS, lptr unsafe.Pointer, flags int32) (r cell) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var c cell
	var v1 uintptr
	var v2 bool
	var _ /* cptr at bp+0 */ uintptr
	_, _, _ = c, v1, v2
	c = 0
	*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(lptr)
	if flags&int32(RAWMODE) != 0 || libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp))))) != int32(sc_ctrlchar) { /* no escape character */
		c = cp_translate(tls, *(*uintptr)(__ccgo_ptr(bp)), bp)
	} else {
		*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(__ccgo_ptr(bp)) + uintptr(1)
		if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp))))) == int32(sc_ctrlchar) {
			c = libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp))))) /* \\ == \ (the escape character itself) */
			*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(__ccgo_ptr(bp)) + uintptr(1)
		} else {
			switch libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp))))) {
			case int32('a'): /* \a == audible alarm */
				c = int32(7)
				*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(__ccgo_ptr(bp)) + uintptr(1)
			case int32('b'): /* \b == backspace */
				c = int32(8)
				*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(__ccgo_ptr(bp)) + uintptr(1)
			case int32('e'): /* \e == escape */
				c = int32(27)
				*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(__ccgo_ptr(bp)) + uintptr(1)
			case int32('f'): /* \f == form feed */
				c = int32(12)
				*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(__ccgo_ptr(bp)) + uintptr(1)
			case int32('n'): /* \n == NewLine character */
				c = int32(10)
				*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(__ccgo_ptr(bp)) + uintptr(1)
			case int32('r'): /* \r == carriage return */
				c = int32(13)
				*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(__ccgo_ptr(bp)) + uintptr(1)
			case int32('t'): /* \t == horizontal TAB */
				c = int32(9)
				*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(__ccgo_ptr(bp)) + uintptr(1)
			case int32('v'): /* \v == vertical TAB */
				c = int32(11)
				*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(__ccgo_ptr(bp)) + uintptr(1)
			case int32('x'):
				*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(__ccgo_ptr(bp)) + uintptr(1)
				c = 0
				for ishex(tls, libc.Int8FromUint8(*(*uint8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp)))))) != 0 {
					if libc.BoolInt32(uint32(*(*uint8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp)))))-uint32('0') < uint32(10)) != 0 {
						c = c<<libc.Int32FromInt32(4) + (libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp))))) - int32('0'))
					} else {
						c = c<<libc.Int32FromInt32(4) + (libc.Xtolower(tls, libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp)))))) - int32('a') + int32(10))
					}
					*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(__ccgo_ptr(bp)) + 1
				} /* while */
				if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp))))) == int32(';') {
					*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(__ccgo_ptr(bp)) + 1
				} /* swallow a trailing ';' */
			case int32('\''): /* \' == ' (single quote) */
				fallthrough
			case int32('"'): /* \" == " (single quote) */
				fallthrough
			case int32('%'): /* \% == % (percent) */
				c = libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp)))))
				*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(__ccgo_ptr(bp)) + uintptr(1)
			default:
				if libc.BoolInt32(uint32(*(*uint8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp)))))-uint32('0') < uint32(10)) != 0 { /* \ddd */
					c = 0
					for libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp))))) >= int32('0') && libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp))))) <= int32('9') { /* decimal! */
						v1 = *(*uintptr)(__ccgo_ptr(bp))
						*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(__ccgo_ptr(bp)) + 1
						c = c*int32(10) + libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(v1))) - int32('0')
					}
					if libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp))))) == int32(';') {
						*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(__ccgo_ptr(bp)) + 1
					} /* swallow a trailing ';' */
				} else {
					error1(tls, int32(27), 0) /* invalid character constant */
				} /* if */
			} /* switch */
		} /* if */
	} /* if */
	*(*uintptr)(lptr) = *(*uintptr)(__ccgo_ptr(bp))
	if v2 = c >= 0; !v2 {
		libc.X__assert_fail(tls, __ccgo_ts+9322, __ccgo_ts+7881, int32(2464), uintptr(unsafe.Pointer(&__func__79)))
	}
	_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
	return c
}

var __func__79 = [8]int8{'l', 'i', 't', 'c', 'h', 'a', 'r'}

// C documentation
//
//	/*  alpha
//	 *
//	 *  Test if character "c" is alphabetic ("a".."z"), an underscore ("_")
//	 *  or an "at" sign ("@"). The "@" is an extension to standard C.
//	 */
func alpha(tls *libc.TLS, c int8) (r int32) {
	return libc.BoolInt32(libc.BoolInt32(libc.Uint32FromInt8(c)|uint32(32)-uint32('a') < uint32(26)) != 0 || int32(c) == int32('_') || int32(c) == int32('@'))
}

// C documentation
//
//	/*  alphanum
//	 *
//	 *  Test if character "c" is alphanumeric ("a".."z", "0".."9", "_" or "@")
//	 */
func alphanum(tls *libc.TLS, c int8) (r int32) {
	return libc.BoolInt32(alpha(tls, c) != 0 || libc.BoolInt32(libc.Uint32FromInt8(c)-uint32('0') < uint32(10)) != 0)
}

// C documentation
//
//	/*  ishex
//	 *
//	 *  Test if character "c" is a hexadecimal digit ("0".."9" or "a".."f").
//	 */
func ishex(tls *libc.TLS, c int8) (r int32) {
	return libc.BoolInt32(int32(c) >= int32('0') && int32(c) <= int32('9') || int32(c) >= int32('a') && int32(c) <= int32('f') || int32(c) >= int32('A') && int32(c) <= int32('F'))
}

// C documentation
//
//	/* The local variable table must be searched backwards, so that the deepest
//	 * nesting of local variables is searched first. The simplest way to do
//	 * this is to insert all new items at the head of the list.
//	 * In the global list, the symbols are kept in sorted order, so that the
//	 * public functions are written in sorted order.
//	 */
func add_symbol(tls *libc.TLS, root uintptr, entry uintptr, sort int32) (r uintptr) {
	var global int32
	var newsym, v1 uintptr
	_, _, _ = global, newsym, v1
	global = libc.BoolInt32(root == uintptr(unsafe.Pointer(&glbtab)))
	if sort != 0 {
		for (*symbol)(unsafe.Pointer(root)).Fnext != libc.UintptrFromInt32(0) && libc.Xstrcmp(tls, entry+16, (*symbol)(unsafe.Pointer(root)).Fnext+16) > 0 {
			root = (*symbol)(unsafe.Pointer(root)).Fnext
		}
	}
	v1 = libc.Xmalloc(tls, uint64(168))
	newsym = v1
	if v1 == libc.UintptrFromInt32(0) {
		error1(tls, int32(103), 0)
		return libc.UintptrFromInt32(0)
	} /* if */
	libc.Xmemcpy(tls, newsym, entry, uint64(168))
	(*symbol)(unsafe.Pointer(newsym)).Fnext = (*symbol)(unsafe.Pointer(root)).Fnext
	(*symbol)(unsafe.Pointer(root)).Fnext = newsym
	if global != 0 {
		AddToHashTable(tls, sp_Globals, newsym)
	}
	return newsym
}

func free_symbol(tls *libc.TLS, sym uintptr) {
	var arg uintptr
	var v1 bool
	_, _ = arg, v1
	/* free all sub-symbol allocated memory blocks, depending on the
	 * kind of the symbol
	 */
	if v1 = sym != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+7881, int32(2530), uintptr(unsafe.Pointer(&__func__80)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN) {
		/* run through the argument list; "default array" arguments
		 * must be freed explicitly; the tag list must also be freed */
		if v1 = *(*uintptr)(unsafe.Pointer(sym + 120)) != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+4773, __ccgo_ts+7881, int32(2534), uintptr(unsafe.Pointer(&__func__80)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		arg = *(*uintptr)(unsafe.Pointer(sym + 120))
		for {
			if !(int32((*arginfo)(unsafe.Pointer(arg)).Fident) != 0) {
				break
			}
			if int32((*arginfo)(unsafe.Pointer(arg)).Fident) == int32(iREFARRAY) && (*arginfo)(unsafe.Pointer(arg)).Fhasdefault != 0 {
				libc.Xfree(tls, (*(*struct {
					Fdata      uintptr
					Fsize      int32
					Farraysize int32
					Faddr      cell
				})(unsafe.Pointer(arg + 128))).Fdata)
			} else {
				if int32((*arginfo)(unsafe.Pointer(arg)).Fident) == int32(iVARIABLE) && (libc.Int32FromUint8((*arginfo)(unsafe.Pointer(arg)).Fhasdefault)&int32(uSIZEOF) != 0 || libc.Int32FromUint8((*arginfo)(unsafe.Pointer(arg)).Fhasdefault)&int32(uTAGOF) != 0) {
					libc.Xfree(tls, (*(*struct {
						Fsymname uintptr
						Flevel   int16
					})(unsafe.Pointer(&(*arginfo)(unsafe.Pointer(arg)).Fdefvalue))).Fsymname)
				}
			}
			if v1 = (*arginfo)(unsafe.Pointer(arg)).Ftags != libc.UintptrFromInt32(0); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+9327, __ccgo_ts+7881, int32(2541), uintptr(unsafe.Pointer(&__func__80)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			libc.Xfree(tls, (*arginfo)(unsafe.Pointer(arg)).Ftags)
			goto _3
		_3:
			;
			arg += 160
		} /* for */
		libc.Xfree(tls, *(*uintptr)(unsafe.Pointer(sym + 120)))
		if (*symbol)(unsafe.Pointer(sym)).Fstates != libc.UintptrFromInt32(0) {
			delete_consttable(tls, (*symbol)(unsafe.Pointer(sym)).Fstates)
			libc.Xfree(tls, (*symbol)(unsafe.Pointer(sym)).Fstates)
		} /* if */
	} else {
		if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iCONSTEXPR) && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uENUMROOT) == int32(uENUMROOT) {
			/* free the constant list of an enum root */
			if v1 = *(*uintptr)(unsafe.Pointer(sym + 120)) != libc.UintptrFromInt32(0); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+4060, __ccgo_ts+7881, int32(2551), uintptr(unsafe.Pointer(&__func__80)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			delete_consttable(tls, *(*uintptr)(unsafe.Pointer(sym + 120)))
			libc.Xfree(tls, *(*uintptr)(unsafe.Pointer(sym + 120)))
		}
	} /* if */
	if v1 = (*symbol)(unsafe.Pointer(sym)).Frefer != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+5771, __ccgo_ts+7881, int32(2555), uintptr(unsafe.Pointer(&__func__80)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	libc.Xfree(tls, (*symbol)(unsafe.Pointer(sym)).Frefer)
	if (*symbol)(unsafe.Pointer(sym)).Fdocumentation != libc.UintptrFromInt32(0) {
		libc.Xfree(tls, (*symbol)(unsafe.Pointer(sym)).Fdocumentation)
	}
	libc.Xfree(tls, sym)
}

var __func__80 = [12]int8{'f', 'r', 'e', 'e', '_', 's', 'y', 'm', 'b', 'o', 'l'}

func delete_symbol(tls *libc.TLS, root uintptr, sym uintptr) {
	var origRoot uintptr
	var v1 bool
	_, _ = origRoot, v1
	origRoot = root
	/* find the symbol and its predecessor
	 * (this function assumes that you will never delete a symbol that is not
	 * in the table pointed at by "root")
	 */
	if v1 = root != sym; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9343, __ccgo_ts+7881, int32(2569), uintptr(unsafe.Pointer(&__func__81)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	for (*symbol)(unsafe.Pointer(root)).Fnext != sym {
		root = (*symbol)(unsafe.Pointer(root)).Fnext
		if v1 = root != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+9353, __ccgo_ts+7881, int32(2572), uintptr(unsafe.Pointer(&__func__81)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	} /* while */
	if origRoot == uintptr(unsafe.Pointer(&glbtab)) {
		RemoveFromHashTable(tls, sp_Globals, sym)
	}
	/* unlink it, then free it */
	(*symbol)(unsafe.Pointer(root)).Fnext = (*symbol)(unsafe.Pointer(sym)).Fnext
	free_symbol(tls, sym)
}

var __func__81 = [14]int8{'d', 'e', 'l', 'e', 't', 'e', '_', 's', 'y', 'm', 'b', 'o', 'l'}

func get_actual_compound(tls *libc.TLS, sym uintptr) (r int32) {
	if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iARRAY) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFARRAY) {
		for (*symbol)(unsafe.Pointer(sym)).Fparent != 0 {
			sym = (*symbol)(unsafe.Pointer(sym)).Fparent
		}
	}
	return (*symbol)(unsafe.Pointer(sym)).Fcompound
}

func delete_symbols(tls *libc.TLS, root uintptr, level int32, delete_labels int32, delete_functions int32) {
	var base, child_sym, parent_sym, stateptr, sym, v6 uintptr
	var count, mustdelete int32
	var v2 bool
	_, _, _, _, _, _, _, _, _ = base, child_sym, count, mustdelete, parent_sym, stateptr, sym, v2, v6
	mustdelete = 0
	/* erase only the symbols with a deeper nesting level than the
	 * specified nesting level */
	base = root
	for (*symbol)(unsafe.Pointer(base)).Fnext != libc.UintptrFromInt32(0) {
		sym = (*symbol)(unsafe.Pointer(base)).Fnext
		if get_actual_compound(tls, sym) < level {
			break
		}
		if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uVISITED1) != 0 {
			base = sym /* skip the symbol */
			continue
		}
		switch int32((*symbol)(unsafe.Pointer(sym)).Fident) {
		case iLABEL:
			mustdelete = delete_labels
		case int32(iVARIABLE):
			fallthrough
		case int32(iARRAY):
			/* do not delete global variables if functions are preserved */
			mustdelete = delete_functions
		case int32(iREFERENCE):
			/* always delete references (only exist as function parameters) */
			mustdelete = int32(TRUE)
		case int32(iREFARRAY):
			/* a global iREFARRAY symbol is the return value of a function: delete
			 * this only if "globals" must be deleted; other iREFARRAY instances
			 * (locals) are also deleted
			 */
			mustdelete = delete_functions
			parent_sym = (*symbol)(unsafe.Pointer(sym)).Fparent
			for {
				if !(parent_sym != libc.UintptrFromInt32(0) && int32((*symbol)(unsafe.Pointer(parent_sym)).Fident) != int32(iFUNCTN)) {
					break
				}
				if v2 = int32((*symbol)(unsafe.Pointer(parent_sym)).Fident) == int32(iREFARRAY); !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+9364, __ccgo_ts+7881, int32(2631), uintptr(unsafe.Pointer(&__func__82)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				goto _1
			_1:
				;
				parent_sym = (*symbol)(unsafe.Pointer(parent_sym)).Fparent
			}
			if v2 = parent_sym == libc.UintptrFromInt32(0) || int32((*symbol)(unsafe.Pointer(parent_sym)).Fident) == int32(iFUNCTN) && (*symbol)(unsafe.Pointer(parent_sym)).Fparent == libc.UintptrFromInt32(0); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+9393, __ccgo_ts+7881, int32(2632), uintptr(unsafe.Pointer(&__func__82)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if parent_sym == libc.UintptrFromInt32(0) || int32((*symbol)(unsafe.Pointer(parent_sym)).Fident) != int32(iFUNCTN) {
				mustdelete = int32(TRUE)
			}
		case int32(iCONSTEXPR):
			/* delete constants, except predefined constants */
			mustdelete = libc.BoolInt32(delete_functions != 0 || int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uPREDEF) == 0)
		case int32(iFUNCTN):
			/* optionally preserve globals (variables & functions), but NOT native functions */
			mustdelete = libc.BoolInt32(delete_functions != 0 || int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uNATIVE) != 0)
			if v2 = (*symbol)(unsafe.Pointer(sym)).Fparent == libc.UintptrFromInt32(0); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+9470, __ccgo_ts+7881, int32(2643), uintptr(unsafe.Pointer(&__func__82)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		case int32(iARRAYCELL):
			fallthrough
		case int32(iARRAYCHAR):
			fallthrough
		case int32(iEXPRESSION):
			fallthrough
		case int32(iVARARGS):
			fallthrough
		default:
			if v2 = libc.Bool(0 != 0); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+8933, __ccgo_ts+7881, int32(2650), uintptr(unsafe.Pointer(&__func__82)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			break
		} /* switch */
		if mustdelete != 0 {
			/* first delete children, if any */
			count = 0
			for {
				v6 = finddepend(tls, sym)
				child_sym = v6
				if !(v6 != libc.UintptrFromInt32(0)) {
					break
				}
				delete_symbol(tls, root, child_sym)
				count = count + 1
			} /* while */
			if count == 0 {
				if root == uintptr(unsafe.Pointer(&glbtab)) {
					RemoveFromHashTable(tls, sp_Globals, sym)
				}
				(*symbol)(unsafe.Pointer(base)).Fnext = (*symbol)(unsafe.Pointer(sym)).Fnext
				free_symbol(tls, sym)
			} else {
				/* chain has changed */
				delete_symbol(tls, root, sym)
				base = root /* restart */
			} /* if */
		} else {
			/* if the function was prototyped, but not implemented in this source,
			 * mark it as such, so that its use can be flagged
			 */
			if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN) && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uDEFINE) == 0 {
				v6 = sym + 94
				*(*int16)(unsafe.Pointer(v6)) = int16(int32(*(*int16)(unsafe.Pointer(v6))) | libc.Int32FromInt32(uMISSING1))
			}
			if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iVARIABLE) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iARRAY) {
				v6 = sym + 94
				*(*int16)(unsafe.Pointer(v6)) = int16(int32(*(*int16)(unsafe.Pointer(v6))) & ^libc.Int32FromInt32(uDEFINE))
			} /* clear "defined" flag */
			/* set all states as "undefined" too */
			if (*symbol)(unsafe.Pointer(sym)).Fstates != libc.UintptrFromInt32(0) {
				stateptr = (*constvalue)(unsafe.Pointer((*symbol)(unsafe.Pointer(sym)).Fstates)).Fnext
				for {
					if !(stateptr != libc.UintptrFromInt32(0)) {
						break
					}
					(*constvalue)(unsafe.Pointer(stateptr)).Fvalue = 0
					goto _9
				_9:
					;
					stateptr = (*constvalue)(unsafe.Pointer(stateptr)).Fnext
				}
			}
			/* for user defined operators, also remove the "prototyped" flag, as
			 * user-defined operators *must* be declared before use
			 */
			if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN) && !(alpha(tls, *(*int8)(__ccgo_ptr(sym + 16))) != 0) {
				v6 = sym + 94
				*(*int16)(unsafe.Pointer(v6)) = int16(int32(*(*int16)(unsafe.Pointer(v6))) & ^libc.Int32FromInt32(uPROTOTYPED))
			}
			/* mark the symbol as "visited", so we won't process it twice */
			v6 = sym + 94
			*(*int16)(unsafe.Pointer(v6)) = int16(int32(*(*int16)(unsafe.Pointer(v6))) | libc.Int32FromInt32(uVISITED1))
			base = sym /* skip the symbol */
		} /* if */
	} /* if */
	/* go through the symbols again to erase any "visited" marks */
	sym = (*symbol)(unsafe.Pointer(root)).Fnext
	for {
		if !(sym != libc.UintptrFromInt32(0)) {
			break
		}
		v6 = sym + 94
		*(*int16)(unsafe.Pointer(v6)) = int16(int32(*(*int16)(unsafe.Pointer(v6))) & ^libc.Int32FromInt32(uVISITED1))
		goto _12
	_12:
		;
		sym = (*symbol)(unsafe.Pointer(sym)).Fnext
	}
}

var __func__82 = [15]int8{'d', 'e', 'l', 'e', 't', 'e', '_', 's', 'y', 'm', 'b', 'o', 'l', 's'}

func find_symbol(tls *libc.TLS, root uintptr, name uintptr, fnumber int32, includechildren int32) (r uintptr) {
	var hash uint64
	var ptr uintptr
	_, _ = hash, ptr
	ptr = (*symbol)(unsafe.Pointer(root)).Fnext
	hash = uint64(NameHash(tls, name))
	for ptr != libc.UintptrFromInt32(0) {
		if hash == uint64((*symbol)(unsafe.Pointer(ptr)).Fhash) && libc.Xstrcmp(tls, name, ptr+16) == 0 && ((*symbol)(unsafe.Pointer(ptr)).Fparent == libc.UintptrFromInt32(0) || includechildren != 0) && (fnumber < 0 || ((*symbol)(unsafe.Pointer(ptr)).Ffnumber < 0 || (*symbol)(unsafe.Pointer(ptr)).Ffnumber == fnumber)) {
			return ptr
		}
		ptr = (*symbol)(unsafe.Pointer(ptr)).Fnext
	} /* while */
	return libc.UintptrFromInt32(0)
}

func find_symbol_child(tls *libc.TLS, root uintptr, sym uintptr) (r uintptr) {
	var ptr uintptr
	_ = ptr
	ptr = (*symbol)(unsafe.Pointer(root)).Fnext
	for ptr != libc.UintptrFromInt32(0) {
		if (*symbol)(unsafe.Pointer(ptr)).Fparent == sym {
			return ptr
		}
		ptr = (*symbol)(unsafe.Pointer(ptr)).Fnext
	} /* while */
	return libc.UintptrFromInt32(0)
}

// C documentation
//
//	/* Adds "bywhom" to the list of referrers of "entry". Typically,
//	 * bywhom will be the function that uses a variable or that calls
//	 * the function.
//	 */
func refer_symbol(tls *libc.TLS, entry uintptr, bywhom uintptr) (r int32) {
	var count, newsize int32
	var refer uintptr
	var v1 bool
	_, _, _, _ = count, newsize, refer, v1
	if v1 = bywhom != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9488, __ccgo_ts+7881, int32(2732), uintptr(unsafe.Pointer(&__func__83)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* it makes no sense to add a "void" referrer */
	if v1 = entry != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9501, __ccgo_ts+7881, int32(2733), uintptr(unsafe.Pointer(&__func__83)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = (*symbol)(unsafe.Pointer(entry)).Frefer != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9513, __ccgo_ts+7881, int32(2734), uintptr(unsafe.Pointer(&__func__83)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	/* see if it is already there */
	count = 0
	for {
		if !(count < (*symbol)(unsafe.Pointer(entry)).Fnumrefers && *(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(entry)).Frefer + uintptr(count)*8)) != bywhom) {
			break
		}
		/* nothing */
		goto _4
	_4:
		;
		count = count + 1
	}
	if count < (*symbol)(unsafe.Pointer(entry)).Fnumrefers {
		if v1 = *(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(entry)).Frefer + uintptr(count)*8)) == bywhom; !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+9532, __ccgo_ts+7881, int32(2740), uintptr(unsafe.Pointer(&__func__83)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		return int32(TRUE)
	} /* if */
	/* see if there is an empty spot in the referrer list */
	count = 0
	for {
		if !(count < (*symbol)(unsafe.Pointer(entry)).Fnumrefers && *(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(entry)).Frefer + uintptr(count)*8)) != libc.UintptrFromInt32(0)) {
			break
		}
		/* nothing */
		goto _6
	_6:
		;
		count = count + 1
	}
	if v1 = count <= (*symbol)(unsafe.Pointer(entry)).Fnumrefers; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9560, __ccgo_ts+7881, int32(2747), uintptr(unsafe.Pointer(&__func__83)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if count == (*symbol)(unsafe.Pointer(entry)).Fnumrefers {
		newsize = int32(2) * (*symbol)(unsafe.Pointer(entry)).Fnumrefers
		if v1 = newsize > 0; !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+9586, __ccgo_ts+7881, int32(2751), uintptr(unsafe.Pointer(&__func__83)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		/* grow the referrer list */
		refer = libc.Xrealloc(tls, (*symbol)(unsafe.Pointer(entry)).Frefer, libc.Uint64FromInt32(newsize)*uint64(8))
		if refer == libc.UintptrFromInt32(0) {
			return FALSE
		} /* insufficient memory */
		/* initialize the new entries */
		(*symbol)(unsafe.Pointer(entry)).Frefer = refer
		count = (*symbol)(unsafe.Pointer(entry)).Fnumrefers
		for {
			if !(count < newsize) {
				break
			}
			*(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(entry)).Frefer + uintptr(count)*8)) = libc.UintptrFromInt32(0)
			goto _9
		_9:
			;
			count = count + 1
		}
		count = (*symbol)(unsafe.Pointer(entry)).Fnumrefers /* first empty spot */
		(*symbol)(unsafe.Pointer(entry)).Fnumrefers = newsize
	} /* if */
	/* add the referrer */
	if v1 = *(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(entry)).Frefer + uintptr(count)*8)) == libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9596, __ccgo_ts+7881, int32(2765), uintptr(unsafe.Pointer(&__func__83)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	*(*uintptr)(__ccgo_ptr((*symbol)(unsafe.Pointer(entry)).Frefer + uintptr(count)*8)) = bywhom
	return int32(TRUE)
}

var __func__83 = [13]int8{'r', 'e', 'f', 'e', 'r', '_', 's', 'y', 'm', 'b', 'o', 'l'}

func markusage(tls *libc.TLS, sym uintptr, usage int32) {
	var v1 bool
	var v2 uintptr
	_, _ = v1, v2
	if v1 = sym != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+7881, int32(2772), uintptr(unsafe.Pointer(&__func__84)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	v2 = sym + 94
	*(*int16)(unsafe.Pointer(v2)) = int16(int32(*(*int16)(unsafe.Pointer(v2))) | int32(int8(usage)))
	if usage&int32(uWRITTEN) != 0 {
		(*symbol)(unsafe.Pointer(sym)).Flnumber = fline
	}
	/* check if (global) reference must be added to the symbol */
	if usage&(libc.Int32FromInt32(uREAD)|libc.Int32FromInt32(uWRITTEN)) != 0 {
		/* only do this for global symbols */
		if int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == sGLOBAL {
			/* "curfunc" should always be valid, since statements may not occurs
			 * outside functions; in the case of syntax errors, however, the
			 * compiler may arrive through this function
			 */
			if curfunc != libc.UintptrFromInt32(0) {
				refer_symbol(tls, sym, curfunc)
			}
		} /* if */
	} /* if */
}

var __func__84 = [10]int8{'m', 'a', 'r', 'k', 'u', 's', 'a', 'g', 'e'}

// C documentation
//
//	/*  findglb
//	 *
//	 *  Returns a pointer to the global symbol (if found) or NULL (if not found)
//	 */
func findglb(tls *libc.TLS, name uintptr) (r uintptr) {
	return find_symbol(tls, uintptr(unsafe.Pointer(&glbtab)), name, int32(fcurrent), FALSE)
}

// C documentation
//
//	/*  findloc
//	 *
//	 *  Returns a pointer to the local symbol (if found) or NULL (if not found).
//	 *  See add_symbol() how the deepest nesting level is searched first.
//	 */
func findloc(tls *libc.TLS, name uintptr) (r uintptr) {
	return find_symbol(tls, uintptr(unsafe.Pointer(&loctab)), name, -int32(1), FALSE)
}

func findconst(tls *libc.TLS, name uintptr) (r uintptr) {
	var sym uintptr
	var v1 bool
	_, _ = sym, v1
	sym = find_symbol(tls, uintptr(unsafe.Pointer(&loctab)), name, -int32(1), int32(TRUE))                    /* try local symbols first */
	if sym == libc.UintptrFromInt32(0) || int32((*symbol)(unsafe.Pointer(sym)).Fident) != int32(iCONSTEXPR) { /* not found, or not a constant */
		sym = FindInHashTable(tls, sp_Globals, name, int32(fcurrent))
	}
	if sym == libc.UintptrFromInt32(0) || int32((*symbol)(unsafe.Pointer(sym)).Fident) != int32(iCONSTEXPR) {
		return libc.UintptrFromInt32(0)
	}
	if v1 = (*symbol)(unsafe.Pointer(sym)).Fparent == libc.UintptrFromInt32(0) || int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uENUMFIELD) != 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9622, __ccgo_ts+7881, int32(2819), uintptr(unsafe.Pointer(&__func__85)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	/* ^^^ constants have no hierarchy, but enumeration fields may have a parent */
	return sym
}

var __func__85 = [10]int8{'f', 'i', 'n', 'd', 'c', 'o', 'n', 's', 't'}

func finddepend(tls *libc.TLS, parent uintptr) (r uintptr) {
	var sym uintptr
	_ = sym
	sym = find_symbol_child(tls, uintptr(unsafe.Pointer(&loctab)), parent) /* try local symbols first */
	if sym == libc.UintptrFromInt32(0) {                                   /* not found */
		sym = find_symbol_child(tls, uintptr(unsafe.Pointer(&glbtab)), parent)
	}
	return sym
}

// C documentation
//
//	/*  addsym
//	 *
//	 *  Adds a symbol to the symbol table (either global or local variables,
//	 *  or global and local constants).
//	 */
func addsym(tls *libc.TLS, name uintptr, addr cell, ident int32, vclass int32, tag int32, usage int32) (r uintptr) {
	bp := tls.Alloc(176)
	defer tls.Free(176)
	var refer, v3 uintptr
	var v1 bool
	var _ /* entry at bp+0 */ symbol
	_, _, _ = refer, v1, v3
	/* global variables/constants/functions may only be defined once */
	if v1 = !(ident == int32(iFUNCTN) || ident == int32(iCONSTEXPR)) || vclass != sGLOBAL || findglb(tls, name) == libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9672, __ccgo_ts+7881, int32(2844), uintptr(unsafe.Pointer(&__func__86)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	/* labels may only be defined once */
	if v1 = ident != iLABEL || findloc(tls, name) == libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9753, __ccgo_ts+7881, int32(2846), uintptr(unsafe.Pointer(&__func__86)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	/* create an empty referrer list */
	v3 = libc.Xmalloc(tls, uint64(8))
	refer = v3
	if v3 == libc.UintptrFromInt32(0) {
		error1(tls, int32(103), 0) /* insufficient memory */
		return libc.UintptrFromInt32(0)
	} /* if */
	*(*uintptr)(__ccgo_ptr(refer)) = libc.UintptrFromInt32(0)
	/* first fill in the entry */
	libc.Xstrcpy(tls, bp+16, name)
	(*(*symbol)(__ccgo_ptr(bp))).Fhash = NameHash(tls, name)
	(*(*symbol)(__ccgo_ptr(bp))).Faddr = addr
	(*(*symbol)(__ccgo_ptr(bp))).Fcodeaddr = code_idx
	(*(*symbol)(__ccgo_ptr(bp))).Fvclass = int8(vclass)
	(*(*symbol)(__ccgo_ptr(bp))).Fident = int8(ident)
	(*(*symbol)(__ccgo_ptr(bp))).Ftag = tag
	(*(*symbol)(__ccgo_ptr(bp))).Fusage = int16(int8(usage))
	(*(*symbol)(__ccgo_ptr(bp))).Fflags = 0
	(*(*symbol)(__ccgo_ptr(bp))).Fcompound = 0 /* may be overridden later */
	(*(*symbol)(__ccgo_ptr(bp))).Fstates = libc.UintptrFromInt32(0)
	(*(*symbol)(__ccgo_ptr(bp))).Ffnumber = -int32(1) /* assume global visibility (ignored for local symbols) */
	(*(*symbol)(__ccgo_ptr(bp))).Flnumber = fline
	(*(*symbol)(__ccgo_ptr(bp))).Fnumrefers = int32(1)
	(*(*symbol)(__ccgo_ptr(bp))).Frefer = refer
	(*(*symbol)(__ccgo_ptr(bp))).Fparent = libc.UintptrFromInt32(0)
	(*(*symbol)(__ccgo_ptr(bp))).Ffieldtag = 0
	(*(*symbol)(__ccgo_ptr(bp))).Fdocumentation = libc.UintptrFromInt32(0)
	/* then insert it in the list */
	if vclass == sGLOBAL {
		return add_symbol(tls, uintptr(unsafe.Pointer(&glbtab)), bp, int32(TRUE))
	}
	return add_symbol(tls, uintptr(unsafe.Pointer(&loctab)), bp, FALSE)
}

var __func__86 = [7]int8{'a', 'd', 'd', 's', 'y', 'm'}

func addvariable(tls *libc.TLS, name uintptr, addr cell, ident int32, vclass int32, tag int32, dim uintptr, numdim int32, idxtag uintptr) (r uintptr) {
	var level int32
	var parent, sym, top, v1 uintptr
	var v2, v3 bool
	_, _, _, _, _, _, _ = level, parent, sym, top, v1, v2, v3
	/* global variables may only be defined once
	 * One complication is that functions returning arrays declare an array
	 * with the same name as the function, so the assertion must allow for
	 * this special case. Another complication is that variables may be
	 * "redeclared" if they are local to an automaton (and findglb() will find
	 * the symbol without states if no symbol with states exists).
	 */
	if v2 = vclass != sGLOBAL; !v2 {
		v1 = findglb(tls, name)
		sym = v1
	}
	if v3 = v2 || v1 == libc.UintptrFromInt32(0) || int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uDEFINE) == 0 || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN) && (sym == curfunc || int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uNATIVE) != 0); !v3 {
		libc.X__assert_fail(tls, __ccgo_ts+9790, __ccgo_ts+7881, int32(2893), uintptr(unsafe.Pointer(&__func__87)))
	}
	_ = v3 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if ident == int32(iARRAY) || ident == int32(iREFARRAY) {
		parent = libc.UintptrFromInt32(0)
		sym = libc.UintptrFromInt32(0) /* to avoid a compiler warning */
		level = 0
		for {
			if !(level < numdim) {
				break
			}
			top = addsym(tls, name, addr, ident, vclass, tag, int32(uDEFINE))
			(*(*struct {
				Flength cell
				Flevel  int16
			})(unsafe.Pointer(top + 120))).Flength = *(*int32)(__ccgo_ptr(dim + uintptr(level)*4))
			(*(*struct {
				Flength cell
				Flevel  int16
			})(unsafe.Pointer(top + 120))).Flevel = int16(numdim - level - libc.Int32FromInt32(1))
			*(*int32)(unsafe.Pointer(&(*symbol)(unsafe.Pointer(top)).Fx)) = *(*int32)(__ccgo_ptr(idxtag + uintptr(level)*4))
			(*symbol)(unsafe.Pointer(top)).Fparent = parent
			parent = top
			if level == 0 {
				sym = top
			}
			goto _4
		_4:
			;
			level = level + 1
		} /* for */
	} else {
		sym = addsym(tls, name, addr, ident, vclass, tag, int32(uDEFINE))
	} /* if */
	return sym
}

var __func__87 = [12]int8{'a', 'd', 'd', 'v', 'a', 'r', 'i', 'a', 'b', 'l', 'e'}

// C documentation
//
//	/*  getlabel
//	 *
//	 *  Returns te next internal label number. The global variable sc_labnum is
//	 *  initialized to zero.
//	 */
func getlabel(tls *libc.TLS) (r int32) {
	var v1 int32
	_ = v1
	v1 = sc_labnum
	sc_labnum = sc_labnum + 1
	return v1
}

// C documentation
//
//	/*  itoh
//	 *
//	 *  Converts a number to a hexadecimal string and returns a pointer to that
//	 *  string. This function is NOT re-entrant.
//	 */
func itoh(tls *libc.TLS, val ucell) (r uintptr) {
	var i, max int32
	var nibble [16]int32
	var ptr, v2 uintptr
	_, _, _, _, _ = i, max, nibble, ptr, v2
	max = int32(8)
	ptr = uintptr(unsafe.Pointer(&itohstr))
	i = 0
	for {
		if !(i < max) {
			break
		}
		nibble[i] = libc.Int32FromUint32(val & libc.Uint32FromInt32(0x0f)) /* nibble 0 is lowest nibble */
		val = val >> uint32(4)
		goto _1
	_1:
		;
		i = i + int32(1)
	} /* endfor */
	i = max - int32(1)
	for nibble[i] == 0 && i > 0 { /* search for highest non-zero nibble */
		i = i - int32(1)
	}
	for i >= 0 {
		if nibble[i] >= int32(10) {
			v2 = ptr
			ptr = ptr + 1
			*(*int8)(__ccgo_ptr(v2)) = int8(libc.Int32FromUint8('a') + (nibble[i] - libc.Int32FromInt32(10)))
		} else {
			v2 = ptr
			ptr = ptr + 1
			*(*int8)(__ccgo_ptr(v2)) = int8(libc.Int32FromUint8('0') + nibble[i])
		}
		i = i - int32(1)
	} /* while */
	*(*int8)(__ccgo_ptr(ptr)) = int8('\000') /* and a zero-terminator */
	return uintptr(unsafe.Pointer(&itohstr))
}

var itohstr [30]int8

const DIRSEP_CHAR1 = '/'
const FIXEDTAG2 = 1073741824
const PUBLICTAG2 = 2147483648
const PUBLIC_CHAR1 = '@'
const flgDEPRECATED2 = 1
const sENDREORDER2 = 2
const sEXPRSTART2 = 128
const sSTARTREORDER2 = 1
const uCONST2 = 8
const uENUMFIELD1 = 0x40
const uENUMROOT1 = 0x20
const uPREDEF1 = 0x08
const uRETVALUE2 = 4
const uVISITED2 = 0x100

var lastsymbol [64]int8     /* name of last function/variable */
var bitwise_opercount int32 /* count of bitwise operators in an expression */
var decl_heap = int32(0)

// C documentation
//
//	/* Function addresses of binary operators for signed operations */
var op1 = [17]uintptr{}

func init() {
	p := unsafe.Pointer(&op1)
	*(*uintptr)(unsafe.Add(p, 0)) = __ccgo_fp(os_mult)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(os_div)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(os_mod)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(ob_add)
	*(*uintptr)(unsafe.Add(p, 32)) = __ccgo_fp(ob_sub)
	*(*uintptr)(unsafe.Add(p, 40)) = __ccgo_fp(ob_sal)
	*(*uintptr)(unsafe.Add(p, 48)) = __ccgo_fp(os_sar)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(ou_sar)
	*(*uintptr)(unsafe.Add(p, 64)) = __ccgo_fp(ob_and)
	*(*uintptr)(unsafe.Add(p, 72)) = __ccgo_fp(ob_xor)
	*(*uintptr)(unsafe.Add(p, 80)) = __ccgo_fp(ob_or)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(os_le)
	*(*uintptr)(unsafe.Add(p, 96)) = __ccgo_fp(os_ge)
	*(*uintptr)(unsafe.Add(p, 104)) = __ccgo_fp(os_lt)
	*(*uintptr)(unsafe.Add(p, 112)) = __ccgo_fp(os_gt)
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(ob_eq)
	*(*uintptr)(unsafe.Add(p, 128)) = __ccgo_fp(ob_ne)
}

// C documentation
//
//	/* These two functions are defined because the functions inc() and dec() in
//	 * SC4.C have a different prototype than the other code generation functions.
//	 * The arrays for user-defined functions use the function pointers for
//	 * identifying what kind of operation is requested; these functions must all
//	 * have the same prototype. As inc() and dec() are special cases already, it
//	 * is simplest to add two "do-nothing" functions.
//	 */
func user_inc(tls *libc.TLS) {
}

func user_dec(tls *libc.TLS) {
}

// C documentation
//
//	/*
//	 *  Searches for a binary operator a list of operators. The list is stored in
//	 *  the array "list". The last entry in the list should be set to 0.
//	 *
//	 *  The index of an operator in "list" (if found) is returned in "opidx". If
//	 *  no operator is found, nextop() returns 0.
//	 *
//	 *  If an operator is found in the expression, it cannot be used in a function
//	 *  call with omitted parantheses. Mark this...
//	 *
//	 *  Global references: sc_allowproccall   (modified)
//	 */
func nextop(tls *libc.TLS, opidx unsafe.Pointer, list uintptr) (r int32) {
	*(*int32)(opidx) = 0
	for *(*int32)(__ccgo_ptr(list)) != 0 {
		if matchtoken(tls, *(*int32)(__ccgo_ptr(list))) != 0 {
			sc_allowproccall = FALSE
			return int32(TRUE) /* found! */
		} else {
			list = list + uintptr(1)*4
			*(*int32)(opidx) += int32(1)
		} /* if */
	} /* while */
	return FALSE /* entire list scanned, nothing found */
}

type __ccgo_fp__Xcheck_userop_0 = func(*libc.TLS)

func check_userop__ccgo_gp(tls *libc.TLS, __ccgo_fp_oper uintptr, tag1 int32, tag2 int32, numparam int32, lval uintptr, resulttag unsafe.Pointer) (r int32) {
	bp := tls.Alloc(240)
	defer tls.Free(240)
	var i, paramspassed, savealt, savepri, swapparams, v2 int32
	var sym uintptr
	var v1 bool
	var _ /* opername at bp+0 */ [4]int8
	var _ /* symbolname at bp+4 */ [64]int8
	var _ /* symname at bp+68 */ [142]int8
	_, _, _, _, _, _, _, _ = i, paramspassed, savealt, savepri, swapparams, sym, v1, v2
	*(*[4]int8)(__ccgo_ptr(bp)) = [4]int8{}
	/* since user-defined operators on untagged operands are forbidden, we have
	 * a quick exit.
	 */
	if v1 = numparam == int32(1) || numparam == int32(2); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9952, __ccgo_ts+9979, int32(132), uintptr(unsafe.Pointer(&__func__88)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if tag1 == 0 && (numparam == int32(1) || tag2 == 0) {
		return FALSE
	}
	v2 = libc.Int32FromInt32(FALSE)
	savealt = v2
	savepri = v2
	/* find the name with the operator */
	if numparam == int32(2) {
		if __ccgo_fp_oper == libc.UintptrFromInt32(0) {
			/* assignment operator: a special case */
			libc.Xstrcpy(tls, bp, __ccgo_ts+9985)
			if lval != libc.UintptrFromInt32(0) && (int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAYCELL) || int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAYCHAR)) {
				savealt = int32(TRUE)
			}
		} else {
			if v1 = libc.Bool(libc.Uint64FromInt64(136)/libc.Uint64FromInt64(8) == libc.Uint64FromInt64(136)/libc.Uint64FromInt64(8)); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+9987, __ccgo_ts+9979, int32(145), uintptr(unsafe.Pointer(&__func__88)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			i = 0
			for {
				if !(libc.Uint64FromInt32(i) < libc.Uint64FromInt64(136)/libc.Uint64FromInt64(8)) {
					break
				}
				if __ccgo_fp_oper == op1[i] {
					libc.Xstrcpy(tls, bp, binoperstr[i])
					savepri = binoper_savepri[i]
					break
				} /* if */
				goto _4
			_4:
				;
				i = i + 1
			} /* for */
		} /* if */
	} else {
		if v1 = __ccgo_fp_oper != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+10062, __ccgo_ts+9979, int32(155), uintptr(unsafe.Pointer(&__func__88)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if v1 = numparam == int32(1); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+10073, __ccgo_ts+9979, int32(156), uintptr(unsafe.Pointer(&__func__88)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		/* try a select group of unary operators */
		if v1 = libc.Bool(libc.Uint64FromInt64(32)/libc.Uint64FromInt64(8) == libc.Uint64FromInt64(32)/libc.Uint64FromInt64(8)); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+10085, __ccgo_ts+9979, int32(158), uintptr(unsafe.Pointer(&__func__88)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if int32((*(*[4]int8)(__ccgo_ptr(bp)))[0]) == int32('\000') {
			i = 0
			for {
				if !(libc.Uint64FromInt32(i) < libc.Uint64FromInt64(32)/libc.Uint64FromInt64(8)) {
					break
				}
				if __ccgo_fp_oper == unopers[i] {
					libc.Xstrcpy(tls, bp, unoperstr[i])
					break
				} /* if */
				goto _8
			_8:
				;
				i = i + 1
			} /* for */
		} /* if */
	} /* if */
	/* if not found, quit */
	if int32((*(*[4]int8)(__ccgo_ptr(bp)))[0]) == int32('\000') {
		return FALSE
	}
	/* create a symbol name from the tags and the operator name */
	if v1 = numparam == int32(1) || numparam == int32(2); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9952, __ccgo_ts+9979, int32(173), uintptr(unsafe.Pointer(&__func__88)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	operator_symname(tls, bp+4, bp, tag1, tag2, numparam, tag2)
	swapparams = FALSE
	sym = findglb(tls, bp+4)
	if sym == libc.UintptrFromInt32(0) { /* ??? should not check uDEFINE; first pass clears these bits */
		/* check for commutative operators */
		if tag1 == tag2 || __ccgo_fp_oper == libc.UintptrFromInt32(0) || !(commutative(tls, __ccgo_fp_oper) != 0) {
			return FALSE
		} /* not commutative, cannot swap operands */
		/* if arrived here, the operator is commutative and the tags are different,
		 * swap tags and try again
		 */
		if v1 = numparam == int32(2); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+10166, __ccgo_ts+9979, int32(184), uintptr(unsafe.Pointer(&__func__88)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* commutative operator must be a binary operator */
		operator_symname(tls, bp+4, bp, tag2, tag1, numparam, tag1)
		swapparams = int32(TRUE)
		sym = findglb(tls, bp+4)
		if sym == libc.UintptrFromInt32(0) {
			return FALSE
		}
	} /* if */
	/* check existance and the proper declaration of this function */
	if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uMISSING1) != 0 || int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uPROTOTYPED) == 0 { /* allow space for user defined operators */
		funcdisplayname(tls, bp+68, sym+16)
		if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uMISSING1) != 0 {
			error1(tls, int32(4), libc.VaList(bp+224, bp+68))
		} /* function not defined */
		if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uPROTOTYPED) == 0 {
			error1(tls, int32(71), libc.VaList(bp+224, bp+68))
		} /* operator must be declared before use */
	} /* if */
	/* we don't want to use the redefined operator in the function that
	 * redefines the operator itself, otherwise the snippet below gives
	 * an unexpected recursion:
	 *    fixed:operator+(fixed:a, fixed:b)
	 *        return a + b
	 */
	if sym == curfunc {
		return FALSE
	}
	/* for increment and decrement operators, the symbol must first be loaded
	 * (and stored back afterwards)
	 */
	if __ccgo_fp_oper == __ccgo_fp(user_inc) || __ccgo_fp_oper == __ccgo_fp(user_dec) {
		if v1 = !(savepri != 0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+10178, __ccgo_ts+9979, int32(215), uintptr(unsafe.Pointer(&__func__88)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if v1 = lval != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+10187, __ccgo_ts+9979, int32(216), uintptr(unsafe.Pointer(&__func__88)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAYCELL) || int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAYCHAR) {
			pushreg(tls, int32(sPRI))
		} /* save current address in PRI */
		rvalue(tls, lval) /* get the symbol's value in PRI */
	} /* if */
	if v1 = !(savepri != 0) || !(savealt != 0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+10198, __ccgo_ts+9979, int32(222), uintptr(unsafe.Pointer(&__func__88)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* either one MAY be set, but not both */
	if savepri != 0 {
		/* the chained comparison operators require that the ALT register is
		 * unmodified, so we save it here; actually, we save PRI because the normal
		 * instruction sequence (without user operator) swaps PRI and ALT
		 */
		pushreg(tls, int32(sPRI)) /* right-hand operand is in PRI */
	} else {
		if savealt != 0 {
			/* for the assignment operator, ALT may contain an address at which the
			 * result must be stored; this address must be preserved accross the
			 * call
			 */
			if v1 = lval != libc.UintptrFromInt32(0); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+10187, __ccgo_ts+9979, int32(234), uintptr(unsafe.Pointer(&__func__88)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* this was checked earlier */
			if v1 = int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAYCELL) || int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAYCHAR); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+10219, __ccgo_ts+9979, int32(235), uintptr(unsafe.Pointer(&__func__88)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* checked earlier */
			pushreg(tls, int32(sALT))
		}
	} /* if */
	/* push parameters, call the function */
	if __ccgo_fp_oper == libc.UintptrFromInt32(0) {
		v2 = int32(1)
	} else {
		v2 = numparam
	}
	paramspassed = v2
	switch paramspassed {
	case int32(1):
		pushreg(tls, int32(sPRI))
	case int32(2):
		/* note that 1) a function expects that the parameters are pushed
		 * in reversed order, and 2) the left operand is in the secondary register
		 * and the right operand is in the primary register */
		if swapparams != 0 {
			pushreg(tls, int32(sALT))
			pushreg(tls, int32(sPRI))
		} else {
			pushreg(tls, int32(sPRI))
			pushreg(tls, int32(sALT))
		} /* if */
	default:
		if v1 = libc.Bool(0 != 0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+8933, __ccgo_ts+9979, int32(258), uintptr(unsafe.Pointer(&__func__88)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	} /* switch */
	markexpr(tls, int32(sPARM), libc.UintptrFromInt32(0), 0) /* mark the end of a sub-expression */
	pushval(tls, libc.Int32FromUint64(libc.Uint64FromInt32(paramspassed)*uint64(4)))
	if v1 = int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+6744, __ccgo_ts+9979, int32(262), uintptr(unsafe.Pointer(&__func__88)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	ffcall(tls, sym, libc.UintptrFromInt32(0), paramspassed)
	if sc_status != int32(statSKIP) {
		markusage(tls, sym, int32(uREAD))
	} /* do not mark as "used" when this call itself is skipped */
	if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uNATIVE) != 0 && *(*uintptr)(unsafe.Pointer(sym + 112)) != libc.UintptrFromInt32(0) {
		*(*cell)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 112)) + 72)) += int32(1)
	} /* increment "usage count" of the library */
	sideeffect = int32(TRUE) /* assume functions carry out a side-effect */
	if v1 = resulttag != nil; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+10270, __ccgo_ts+9979, int32(269), uintptr(unsafe.Pointer(&__func__88)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	*(*int32)(resulttag) = (*symbol)(unsafe.Pointer(sym)).Ftag /* save tag of the called function */
	if savepri != 0 || savealt != 0 {
		popreg(tls, int32(sALT))
	} /* restore the saved PRI/ALT that into ALT */
	if __ccgo_fp_oper == __ccgo_fp(user_inc) || __ccgo_fp_oper == __ccgo_fp(user_dec) {
		if v1 = lval != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+10187, __ccgo_ts+9979, int32(275), uintptr(unsafe.Pointer(&__func__88)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAYCELL) || int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAYCHAR) {
			popreg(tls, int32(sALT))
		} /* restore address (in ALT) */
		store(tls, lval) /* store PRI in the symbol */
		moveto1(tls)     /* make sure PRI is restored on exit */
	} /* if */
	return int32(TRUE)
}

var __func__88 = [13]int8{'c', 'h', 'e', 'c', 'k', '_', 'u', 's', 'e', 'r', 'o', 'p'}

var binoperstr = [17]uintptr{
	0:  __ccgo_ts + 9938,
	1:  __ccgo_ts + 9940,
	2:  __ccgo_ts + 9942,
	3:  __ccgo_ts + 9944,
	4:  __ccgo_ts + 8768,
	5:  __ccgo_ts + 648,
	6:  __ccgo_ts + 648,
	7:  __ccgo_ts + 648,
	8:  __ccgo_ts + 648,
	9:  __ccgo_ts + 648,
	10: __ccgo_ts + 648,
	11: __ccgo_ts + 4374,
	12: __ccgo_ts + 4377,
	13: __ccgo_ts + 9946,
	14: __ccgo_ts + 9948,
	15: __ccgo_ts + 4368,
	16: __ccgo_ts + 4371,
}

var binoper_savepri = [17]int32{
	11: int32(TRUE),
	12: int32(TRUE),
	13: int32(TRUE),
	14: int32(TRUE),
}

var unoperstr = [4]uintptr{
	0: __ccgo_ts + 9950,
	1: __ccgo_ts + 8768,
	2: __ccgo_ts + 4362,
	3: __ccgo_ts + 4365,
}

var unopers = [4]uintptr{}

func init() {
	p := unsafe.Pointer(&unopers)
	*(*uintptr)(unsafe.Add(p, 0)) = __ccgo_fp(lneg)
	*(*uintptr)(unsafe.Add(p, 8)) = __ccgo_fp(neg)
	*(*uintptr)(unsafe.Add(p, 16)) = __ccgo_fp(user_inc)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(user_dec)
}

func check_userop(tls *libc.TLS, __ccgo_fp_oper uintptr, tag1 int32, tag2 int32, numparam int32, lval uintptr, resulttag uintptr) int32 {
	return check_userop__ccgo_gp(tls, __ccgo_fp_oper, tag1, tag2, numparam, lval, unsafe.Pointer(resulttag))
}

func matchtag(tls *libc.TLS, formaltag int32, actualtag int32, allowcoerce int32) (r int32) {
	if formaltag != actualtag && formaltag != pc_anytag && actualtag != pc_anytag {
		/* if the formal tag is zero and the actual tag is not "fixed", the actual
		 * tag is "coerced" to zero
		 */
		if !(allowcoerce != 0) || formaltag != 0 || libc.Uint64FromInt32(actualtag)&uint64(0x40000000) != uint64(0) {
			return FALSE
		}
	} /* if */
	return int32(TRUE)
}

/*
 *  The AMX pseudo-processor has no direct support for logical (boolean)
 *  operations. These have to be done via comparing and jumping. Since we are
 *  already jumping through the code, we might as well implement an "early
 *  drop-out" evaluation (also called "short-circuit"). This conforms to
 *  standard C:
 *
 *  expr1 || expr2           expr2 will only be evaluated if expr1 is false.
 *  expr1 && expr2           expr2 will only be evaluated if expr1 is true.
 *
 *  expr1 || expr2 && expr3  expr2 will only be evaluated if expr1 is false
 *                           and expr3 will only be evaluated if expr1 is
 *                           false and expr2 is true.
 *
 *  Code generation for the last example proceeds thus:
 *
 *      evaluate expr1
 *      operator || found
 *      jump to "l1" if result of expr1 not equal to 0
 *      evaluate expr2
 *      ->  operator && found; skip to higher level in hierarchy diagram
 *          jump to "l2" if result of expr2 equal to 0
 *          evaluate expr3
 *          jump to "l2" if result of expr3 equal to 0
 *          set expression result to 1 (true)
 *          jump to "l3"
 *      l2: set expression result to 0 (false)
 *      l3:
 *      <-  drop back to previous hierarchy level
 *      jump to "l1" if result of expr2 && expr3 not equal to 0
 *      set expression result to 0 (false)
 *      jump to "l4"
 *  l1: set expression result to 1 (true)
 *  l4:
 *
 */

// C documentation
//
//	/*  Skim over terms adjoining || and && operators
//	 *  dropval   The value of the expression after "dropping out". An "or" drops
//	 *            out when the left hand is TRUE, so dropval must be 1 on "or"
//	 *            expressions.
//	 *  endval    The value of the expression when no expression drops out. In an
//	 *            "or" expression, this happens when both the left hand and the
//	 *            right hand are FALSE, so endval must be 0 for "or" expressions.
//	 */
func skim(tls *libc.TLS, opstr uintptr, __ccgo_fp_testfunc uintptr, dropval int32, endval int32, __ccgo_fp_hier uintptr, lval uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var allconst, droplab, endlab, hits, lvalue, opidx, v4 int32
	var constval cell
	var v2 uintptr
	var _ /* cidx at bp+4 */ cell
	var _ /* index at bp+0 */ int32
	_, _, _, _, _, _, _, _, _ = allconst, constval, droplab, endlab, hits, lvalue, opidx, v2, v4
	stgget(tls, bp, bp+4)  /* mark position in code generator */
	hits = FALSE           /* no logical operators "hit" yet */
	allconst = int32(TRUE) /* assume all values "const" */
	constval = 0
	droplab = 0 /* to avoid a compiler warning */
	for {
		lvalue = plnge1(tls, __ccgo_fp_hier, lval) /* evaluate left expression */
		allconst = libc.BoolInt32(allconst != 0 && int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iCONSTEXPR))
		if allconst != 0 {
			if hits != 0 {
				/* one operator was already found */
				if __ccgo_fp_testfunc == __ccgo_fp(jmp_ne0) {
					(*value)(unsafe.Pointer(lval)).Fconstval = libc.BoolInt32((*value)(unsafe.Pointer(lval)).Fconstval != 0 || constval != 0)
				} else {
					(*value)(unsafe.Pointer(lval)).Fconstval = libc.BoolInt32((*value)(unsafe.Pointer(lval)).Fconstval != 0 && constval != 0)
				}
			} /* if */
			constval = (*value)(unsafe.Pointer(lval)).Fconstval /* save result accumulated so far */
		} /* if */
		if nextop(tls, unsafe.Pointer(&opidx), opstr) != 0 {
			if !(hits != 0) {
				/* this is the first operator in the list */
				hits = int32(TRUE)
				droplab = getlabel(tls)
			} /* if */
			dropout(tls, lvalue, __ccgo_fp_testfunc, droplab, lval)
			if !(lvalue != 0) && sc_intest != 0 && (int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAY) || int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iREFARRAY)) {
				if (*value)(unsafe.Pointer(lval)).Fsym != 0 {
					v2 = (*value)(unsafe.Pointer(lval)).Fsym + 16
				} else {
					v2 = __ccgo_ts + 6607
				}
				error1(tls, int32(33), libc.VaList(bp+16, v2)) /* array was not indexed in an expression */
			}
		} else {
			if hits != 0 { /* no (more) identical operators */
				if !(lvalue != 0) && sc_intest != 0 && (int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAY) || int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iREFARRAY)) {
					if (*value)(unsafe.Pointer(lval)).Fsym != 0 {
						v2 = (*value)(unsafe.Pointer(lval)).Fsym + 16
					} else {
						v2 = __ccgo_ts + 6607
					}
					error1(tls, int32(33), libc.VaList(bp+16, v2)) /* array was not indexed in an expression */
				}
				dropout(tls, lvalue, __ccgo_fp_testfunc, droplab, lval) /* found at least one operator! */
				ldconst(tls, endval, int32(sPRI))
				v4 = getlabel(tls)
				endlab = v4
				jumplabel(tls, v4)
				setlabel(tls, droplab)
				ldconst(tls, dropval, int32(sPRI))
				setlabel(tls, endlab)
				(*value)(unsafe.Pointer(lval)).Fsym = libc.UintptrFromInt32(0)
				(*value)(unsafe.Pointer(lval)).Ftag = pc_addtag(tls, __ccgo_ts+2894) /* force tag to be "bool" */
				if allconst != 0 {
					(*value)(unsafe.Pointer(lval)).Fident = int8(iCONSTEXPR)
					(*value)(unsafe.Pointer(lval)).Fconstval = constval
					stgdel(tls, *(*int32)(__ccgo_ptr(bp)), *(*cell)(__ccgo_ptr(bp + 4))) /* scratch generated code and calculate */
				} else {
					(*value)(unsafe.Pointer(lval)).Fident = int8(iEXPRESSION)
					(*value)(unsafe.Pointer(lval)).Fconstval = 0
				} /* if */
				return FALSE
			} else {
				return lvalue /* none of the operators in "opstr" were found */
			}
		} /* if */
		goto _1
	_1:
	} /* while */
}

// C documentation
//
//	/*
//	 *  Reads into the primary register the variable pointed to by lval if
//	 *  plunging through the hierarchy levels detected an lvalue. Otherwise
//	 *  if a constant was detected, it is loaded. If there is no constant and
//	 *  no lvalue, the primary register must already contain the expression
//	 *  result.
//	 *
//	 *  After that, the compare routines "jmp_ne0" or "jmp_eq0" are called, which
//	 *  compare the primary register against 0, and jump to the "early drop-out"
//	 *  label "exit1" if the condition is true.
//	 */
func dropout(tls *libc.TLS, lvalue int32, __ccgo_fp_testfunc uintptr, exit1 int32, lval uintptr) {
	if lvalue != 0 {
		rvalue(tls, lval)
	} else {
		if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iCONSTEXPR) {
			ldconst(tls, (*value)(unsafe.Pointer(lval)).Fconstval, int32(sPRI))
		}
	}
	(*(*func(*libc.TLS, int32))(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_testfunc})))(tls, exit1)
}

func checkfunction(tls *libc.TLS, lval unsafe.Pointer) {
	bp := tls.Alloc(160)
	defer tls.Free(160)
	var sym, v1 uintptr
	var _ /* symname at bp+0 */ [142]int8
	_, _ = sym, v1
	sym = *(*uintptr)(lval)
	if sym == libc.UintptrFromInt32(0) || int32((*symbol)(unsafe.Pointer(sym)).Fident) != int32(iFUNCTN) && int32((*symbol)(unsafe.Pointer(sym)).Fident) != int32(iREFFUNC) {
		return
	} /* no known symbol, or not a function result */
	if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uDEFINE) != 0 {
		/* function is defined, can now check the return value (but make an
		 * exception for directly recursive functions)
		 */
		if sym != curfunc && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uRETVALUE2) == 0 { /* allow space for user defined operators */
			funcdisplayname(tls, bp, sym+16)
			error1(tls, int32(209), libc.VaList(bp+152, bp)) /* function should return a value */
		} /* if */
	} else {
		/* function not yet defined, set */
		v1 = sym + 94
		*(*int16)(unsafe.Pointer(v1)) = int16(int32(*(*int16)(unsafe.Pointer(v1))) | libc.Int32FromInt32(uRETVALUE2)) /* make sure that a future implementation of
		 * the function uses "return <value>" */
	} /* if */
}

// C documentation
//
//	/*
//	 *  Plunge to a lower level
//	 */
func plnge(tls *libc.TLS, opstr uintptr, opoff int32, __ccgo_fp_hier uintptr, lval uintptr, forcetag uintptr, chkbitwise int32) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var count, lvalue, opidx, v1 int32
	var v2 bool
	var _ /* lval2 at bp+0 */ value
	_, _, _, _, _ = count, lvalue, opidx, v1, v2
	*(*value)(__ccgo_ptr(bp)) = value{}
	lvalue = plnge1(tls, __ccgo_fp_hier, lval)
	if nextop(tls, unsafe.Pointer(&opidx), opstr) == 0 {
		return lvalue
	} /* no operator in "opstr" found */
	if lvalue != 0 {
		rvalue(tls, lval)
	}
	count = 0
	for cond := true; cond; cond = nextop(tls, unsafe.Pointer(&opidx), opstr) != 0 {
		if v2 = chkbitwise != 0; v2 {
			v1 = count
			count = count + 1
		}
		if v2 && v1 > 0 && bitwise_opercount != 0 {
			error1(tls, int32(212), 0)
		}
		opidx = opidx + opoff /* add offset to index returned by nextop() */
		plnge2(tls, op1[opidx], __ccgo_fp_hier, lval, bp)
		if op1[opidx] == __ccgo_fp(ob_and) || op1[opidx] == __ccgo_fp(ob_or) {
			bitwise_opercount = bitwise_opercount + 1
		}
		if forcetag != libc.UintptrFromInt32(0) {
			(*value)(unsafe.Pointer(lval)).Ftag = pc_addtag(tls, forcetag)
		}
	} /* do */
	return FALSE /* result of expression is not an lvalue */
}

// C documentation
//
//	/*  plnge_rel
//	 *
//	 *  Binary plunge to lower level; this is very simular to plnge, but
//	 *  it has special code generation sequences for chained operations.
//	 */
func plnge_rel(tls *libc.TLS, opstr uintptr, opoff int32, __ccgo_fp_hier uintptr, lval uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var boolresult int8
	var count, lvalue, opidx, v2 int32
	var v1 bool
	var _ /* lval2 at bp+0 */ value
	_, _, _, _, _, _ = boolresult, count, lvalue, opidx, v1, v2
	*(*value)(__ccgo_ptr(bp)) = value{}
	/* this function should only be called for relational operators */
	if v1 = op1[opoff] == __ccgo_fp(os_le); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+10286, __ccgo_ts+9979, int32(493), uintptr(unsafe.Pointer(&__func__89)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	lvalue = plnge1(tls, __ccgo_fp_hier, lval)
	if nextop(tls, unsafe.Pointer(&opidx), opstr) == 0 {
		return lvalue
	} /* no operator in "opstr" found */
	if lvalue != 0 {
		rvalue(tls, lval)
	}
	count = 0
	(*value)(unsafe.Pointer(lval)).Fboolresult = int8(TRUE)
	for cond := true; cond; cond = nextop(tls, unsafe.Pointer(&opidx), opstr) != 0 {
		/* same check as in plnge(), but "chkbitwise" is always TRUE */
		if count > 0 && bitwise_opercount != 0 {
			error1(tls, int32(212), 0)
		}
		if count > 0 {
			relop_prefix(tls)
			boolresult = (*value)(unsafe.Pointer(lval)).Fboolresult
			*(*value)(__ccgo_ptr(lval)) = *(*value)(__ccgo_ptr(bp)) /* copy right hand expression of the previous iteration */
			(*value)(unsafe.Pointer(lval)).Fboolresult = boolresult
		} /* if */
		opidx = opidx + opoff
		plnge2(tls, op1[opidx], __ccgo_fp_hier, lval, bp)
		v2 = count
		count = count + 1
		if v2 > 0 {
			relop_suffix(tls)
		}
	} /* enddo */
	(*value)(unsafe.Pointer(lval)).Fconstval = int32((*value)(unsafe.Pointer(lval)).Fboolresult)
	(*value)(unsafe.Pointer(lval)).Ftag = pc_addtag(tls, __ccgo_ts+2894) /* force tag to be "bool" */
	return FALSE                                                         /* result of expression is not an lvalue */
}

var __func__89 = [10]int8{'p', 'l', 'n', 'g', 'e', '_', 'r', 'e', 'l'}

// C documentation
//
//	/*  plnge1
//	 *
//	 *  Unary plunge to lower level
//	 *  Called by: skim(), plnge(), plnge2(), plnge_rel(), hier14() and hier13()
//	 */
func plnge1(tls *libc.TLS, __ccgo_fp_hier uintptr, lval uintptr) (r int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var lvalue int32
	var _ /* cidx at bp+4 */ cell
	var _ /* index at bp+0 */ int32
	_ = lvalue
	stgget(tls, bp, bp+4) /* mark position in code generator */
	lvalue = (*(*func(*libc.TLS, uintptr) int32)(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_hier})))(tls, lval)
	if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iCONSTEXPR) {
		stgdel(tls, *(*int32)(__ccgo_ptr(bp)), *(*cell)(__ccgo_ptr(bp + 4)))
	} /* load constant later */
	return lvalue
}

// C documentation
//
//	/*  plnge2
//	 *
//	 *  Binary plunge to lower level
//	 *  Called by: plnge(), plnge_rel(), hier14() and hier1()
//	 */
func plnge2(tls *libc.TLS, __ccgo_fp_oper uintptr, __ccgo_fp_hier uintptr, lval1 uintptr, lval2 uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var lvaltmp value
	var ptr, ptr1, v1 uintptr
	var _ /* cidx at bp+4 */ cell
	var _ /* index at bp+0 */ int32
	_, _, _, _ = lvaltmp, ptr, ptr1, v1
	stgget(tls, bp, bp+4)                                                   /* mark position in code generator */
	if int32((*value)(unsafe.Pointer(lval1)).Fident) == int32(iCONSTEXPR) { /* constant on left side; it is not yet loaded */
		if plnge1(tls, __ccgo_fp_hier, lval2) != 0 {
			rvalue(tls, lval2)
		} else {
			if int32((*value)(unsafe.Pointer(lval2)).Fident) == int32(iCONSTEXPR) {
				ldconst(tls, (*value)(unsafe.Pointer(lval2)).Fconstval<<dbltest(tls, __ccgo_fp_oper, lval2, lval1), int32(sPRI))
			}
		}
		ldconst(tls, (*value)(unsafe.Pointer(lval1)).Fconstval<<dbltest(tls, __ccgo_fp_oper, lval2, lval1), int32(sALT))
		/* ^ doubling of constants operating on integer addresses */
		/*   is restricted to "add" and "subtract" operators */
	} else { /* non-constant on left side */
		pushreg(tls, int32(sPRI))
		if plnge1(tls, __ccgo_fp_hier, lval2) != 0 {
			rvalue(tls, lval2)
		}
		if int32((*value)(unsafe.Pointer(lval2)).Fident) == int32(iCONSTEXPR) { /* constant on right side */
			if commutative(tls, __ccgo_fp_oper) != 0 { /* test for commutative operators */
				lvaltmp = value{}
				stgdel(tls, *(*int32)(__ccgo_ptr(bp)), *(*cell)(__ccgo_ptr(bp + 4))) /* scratch pushreg() and constant fetch (then
				 * fetch the constant again */
				ldconst(tls, (*value)(unsafe.Pointer(lval2)).Fconstval<<dbltest(tls, __ccgo_fp_oper, lval1, lval2), int32(sALT))
				/* now, the primary register has the left operand and the secondary
				 * register the right operand; swap the "lval" variables so that lval1
				 * is associated with the secondary register and lval2 with the
				 * primary register, as is the "normal" case.
				 */
				lvaltmp = *(*value)(__ccgo_ptr(lval1))
				*(*value)(__ccgo_ptr(lval1)) = *(*value)(__ccgo_ptr(lval2))
				*(*value)(__ccgo_ptr(lval2)) = lvaltmp
			} else {
				ldconst(tls, (*value)(unsafe.Pointer(lval2)).Fconstval<<dbltest(tls, __ccgo_fp_oper, lval1, lval2), int32(sPRI))
				popreg(tls, int32(sALT)) /* pop result of left operand into secondary register */
			} /* if */
		} else { /* non-constants on both sides */
			popreg(tls, int32(sALT))
			if dbltest(tls, __ccgo_fp_oper, lval1, lval2) != 0 {
				cell2addr(tls)
			} /* double primary register */
			if dbltest(tls, __ccgo_fp_oper, lval2, lval1) != 0 {
				cell2addr_alt(tls)
			} /* double secondary register */
		} /* if */
	} /* if */
	if __ccgo_fp_oper != 0 {
		/* If used in an expression, a function should return a value.
		 * If the function has been defined, we can check this. If the
		 * function was not defined, we can set this requirement (so that
		 * a future function definition can check this bit.
		 */
		checkfunction(tls, unsafe.Pointer(lval1))
		checkfunction(tls, unsafe.Pointer(lval2))
		if int32((*value)(unsafe.Pointer(lval1)).Fident) == int32(iARRAY) || int32((*value)(unsafe.Pointer(lval1)).Fident) == int32(iREFARRAY) {
			if (*value)(unsafe.Pointer(lval1)).Fsym != libc.UintptrFromInt32(0) {
				v1 = (*value)(unsafe.Pointer(lval1)).Fsym + 16
			} else {
				v1 = __ccgo_ts + 6607
			}
			ptr = v1
			error1(tls, int32(33), libc.VaList(bp+16, ptr)) /* array must be indexed */
		} else {
			if int32((*value)(unsafe.Pointer(lval2)).Fident) == int32(iARRAY) || int32((*value)(unsafe.Pointer(lval2)).Fident) == int32(iREFARRAY) {
				if (*value)(unsafe.Pointer(lval2)).Fsym != libc.UintptrFromInt32(0) {
					v1 = (*value)(unsafe.Pointer(lval2)).Fsym + 16
				} else {
					v1 = __ccgo_ts + 6607
				}
				ptr1 = v1
				error1(tls, int32(33), libc.VaList(bp+16, ptr1)) /* array must be indexed */
			}
		} /* if */
		/* ??? ^^^ should do same kind of error checking with functions */
		/* check whether an "operator" function is defined for the tag names
		 * (a constant expression cannot be optimized in that case)
		 */
		if check_userop__ccgo_gp(tls, __ccgo_fp_oper, (*value)(unsafe.Pointer(lval1)).Ftag, (*value)(unsafe.Pointer(lval2)).Ftag, int32(2), libc.UintptrFromInt32(0), unsafe.Pointer(lval1+12)) != 0 {
			(*value)(unsafe.Pointer(lval1)).Fident = int8(iEXPRESSION)
			(*value)(unsafe.Pointer(lval1)).Fconstval = 0
		} else {
			if int32((*value)(unsafe.Pointer(lval1)).Fident) == int32(iCONSTEXPR) && int32((*value)(unsafe.Pointer(lval2)).Fident) == int32(iCONSTEXPR) {
				/* only constant expression if both constant */
				stgdel(tls, *(*int32)(__ccgo_ptr(bp)), *(*cell)(__ccgo_ptr(bp + 4))) /* scratch generated code and calculate */
				if !(matchtag(tls, (*value)(unsafe.Pointer(lval1)).Ftag, (*value)(unsafe.Pointer(lval2)).Ftag, FALSE) != 0) {
					error1(tls, int32(213), 0)
				} /* tagname mismatch */
				(*value)(unsafe.Pointer(lval1)).Fconstval = calc(tls, (*value)(unsafe.Pointer(lval1)).Fconstval, __ccgo_fp_oper, (*value)(unsafe.Pointer(lval2)).Fconstval, lval1+18)
			} else {
				if !(matchtag(tls, (*value)(unsafe.Pointer(lval1)).Ftag, (*value)(unsafe.Pointer(lval2)).Ftag, FALSE) != 0) {
					error1(tls, int32(213), 0)
				} /* tagname mismatch */
				(*(*func(*libc.TLS))(unsafe.Pointer(&struct{ uintptr }{__ccgo_fp_oper})))(tls) /* do the (signed) operation */
				(*value)(unsafe.Pointer(lval1)).Fident = int8(iEXPRESSION)
			}
		} /* if */
	} /* if */
}

func truemodulus(tls *libc.TLS, a cell, b cell) (r cell) {
	return (a%b + b) % b
}

func calc(tls *libc.TLS, left cell, __ccgo_fp_oper uintptr, right cell, boolresult uintptr) (r cell) {
	var v1 uintptr
	_ = v1
	if __ccgo_fp_oper == __ccgo_fp(ob_or) {
		return left | right
	} else {
		if __ccgo_fp_oper == __ccgo_fp(ob_xor) {
			return left ^ right
		} else {
			if __ccgo_fp_oper == __ccgo_fp(ob_and) {
				return left & right
			} else {
				if __ccgo_fp_oper == __ccgo_fp(ob_eq) {
					return libc.BoolInt32(left == right)
				} else {
					if __ccgo_fp_oper == __ccgo_fp(ob_ne) {
						return libc.BoolInt32(left != right)
					} else {
						if __ccgo_fp_oper == __ccgo_fp(os_le) {
							v1 = boolresult
							*(*int8)(unsafe.Pointer(v1)) = int8(int32(*(*int8)(unsafe.Pointer(v1))) & int32(libc.BoolInt8(left <= right)))
							return right
						} else {
							if __ccgo_fp_oper == __ccgo_fp(os_ge) {
								v1 = boolresult
								*(*int8)(unsafe.Pointer(v1)) = int8(int32(*(*int8)(unsafe.Pointer(v1))) & int32(libc.BoolInt8(left >= right)))
								return right
							} else {
								if __ccgo_fp_oper == __ccgo_fp(os_lt) {
									v1 = boolresult
									*(*int8)(unsafe.Pointer(v1)) = int8(int32(*(*int8)(unsafe.Pointer(v1))) & int32(libc.BoolInt8(left < right)))
									return right
								} else {
									if __ccgo_fp_oper == __ccgo_fp(os_gt) {
										v1 = boolresult
										*(*int8)(unsafe.Pointer(v1)) = int8(int32(*(*int8)(unsafe.Pointer(v1))) & int32(libc.BoolInt8(left > right)))
										return right
									} else {
										if __ccgo_fp_oper == __ccgo_fp(os_sar) {
											return left >> right
										} else {
											if __ccgo_fp_oper == __ccgo_fp(ou_sar) {
												return libc.Int32FromUint32(libc.Uint32FromInt32(left) >> libc.Uint32FromInt32(right))
											} else {
												if __ccgo_fp_oper == __ccgo_fp(ob_sal) {
													return libc.Int32FromUint32(libc.Uint32FromInt32(left) << right)
												} else {
													if __ccgo_fp_oper == __ccgo_fp(ob_add) {
														return left + right
													} else {
														if __ccgo_fp_oper == __ccgo_fp(ob_sub) {
															return left - right
														} else {
															if __ccgo_fp_oper == __ccgo_fp(os_mult) {
																return left * right
															} else {
																if __ccgo_fp_oper == __ccgo_fp(os_div) {
																	return (left - truemodulus(tls, left, right)) / right
																} else {
																	if __ccgo_fp_oper == __ccgo_fp(os_mod) {
																		return truemodulus(tls, left, right)
																	} else {
																		error1(tls, int32(29), 0)
																	}
																}
															}
														}
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
			}
		}
	} /* invalid expression, assumed 0 (this should never occur) */
	return 0
}

func expression__ccgo_gp(tls *libc.TLS, val unsafe.Pointer, tag unsafe.Pointer, symptr uintptr, chkfuncresult int32) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var locheap int32
	var v1 bool
	var _ /* lval at bp+0 */ value
	_, _ = locheap, v1
	locheap = decl_heap
	*(*value)(__ccgo_ptr(bp)) = value{}
	if hier14(tls, bp) != 0 {
		rvalue(tls, bp)
	}
	/* scrap any arrays left on the heap */
	if v1 = decl_heap >= locheap; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+10304, __ccgo_ts+9979, int32(681), uintptr(unsafe.Pointer(&__func__90)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	modheap(tls, libc.Int32FromUint64(libc.Uint64FromInt32(locheap-decl_heap)*uint64(4))) /* remove heap space, so negative delta */
	decl_heap = locheap
	if int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iCONSTEXPR) && val != nil { /* constant expression */
		*(*cell)(val) = (*(*value)(__ccgo_ptr(bp))).Fconstval
	}
	if tag != nil {
		*(*int32)(tag) = (*(*value)(__ccgo_ptr(bp))).Ftag
	}
	if symptr != libc.UintptrFromInt32(0) {
		*(*uintptr)(__ccgo_ptr(symptr)) = (*(*value)(__ccgo_ptr(bp))).Fsym
	}
	if chkfuncresult != 0 {
		checkfunction(tls, __ccgo_ptr(bp))
	}
	return int32((*(*value)(__ccgo_ptr(bp))).Fident)
}

var __func__90 = [11]int8{'e', 'x', 'p', 'r', 'e', 's', 's', 'i', 'o', 'n'}

func expression(tls *libc.TLS, val uintptr, tag uintptr, symptr uintptr, chkfuncresult int32) int32 {
	return expression__ccgo_gp(tls, unsafe.Pointer(val), unsafe.Pointer(tag), symptr, chkfuncresult)
}

func array_totalsize(tls *libc.TLS, sym uintptr) (r cell) {
	var length, sublength cell
	var v1 bool
	_, _, _ = length, sublength, v1
	if v1 = sym != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+9979, int32(700), uintptr(unsafe.Pointer(&__func__91)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iARRAY) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFARRAY); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+6491, __ccgo_ts+9979, int32(701), uintptr(unsafe.Pointer(&__func__91)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	length = (*(*struct {
		Flength cell
		Flevel  int16
	})(unsafe.Pointer(sym + 120))).Flength
	if int32((*(*struct {
		Flength cell
		Flevel  int16
	})(unsafe.Pointer(sym + 120))).Flevel) > 0 {
		sublength = array_totalsize(tls, finddepend(tls, sym))
		if sublength > 0 {
			length = length + length*sublength
		} else {
			length = 0
		}
	} /* if */
	return length
}

var __func__91 = [16]int8{'a', 'r', 'r', 'a', 'y', '_', 't', 'o', 't', 'a', 'l', 's', 'i', 'z', 'e'}

func array_levelsize(tls *libc.TLS, sym uintptr, level int32) (r cell) {
	var v1 bool
	var v4 int32
	_, _ = v1, v4
	if v1 = sym != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+9979, int32(715), uintptr(unsafe.Pointer(&__func__92)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iARRAY) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFARRAY); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+6491, __ccgo_ts+9979, int32(716), uintptr(unsafe.Pointer(&__func__92)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = level <= int32((*(*struct {
		Flength cell
		Flevel  int16
	})(unsafe.Pointer(sym + 120))).Flevel); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+10323, __ccgo_ts+9979, int32(717), uintptr(unsafe.Pointer(&__func__92)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	for {
		v4 = level
		level = level - 1
		if !(v4 > 0) {
			break
		}
		sym = finddepend(tls, sym)
		if v1 = sym != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+9979, int32(720), uintptr(unsafe.Pointer(&__func__92)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	} /* if */
	return (*(*struct {
		Flength cell
		Flevel  int16
	})(unsafe.Pointer(sym + 120))).Flength
}

var __func__92 = [16]int8{'a', 'r', 'r', 'a', 'y', '_', 'l', 'e', 'v', 'e', 'l', 's', 'i', 'z', 'e'}

// C documentation
//
//	/*  hier14
//	 *
//	 *  Lowest hierarchy level (except for the , operator).
//	 *
//	 *  Global references: sc_intest        (reffered to only)
//	 *                     sc_allowproccall (modified)
//	 */
func hier14(tls *libc.TLS, lval1 uintptr) (r int32) {
	bp := tls.Alloc(128)
	defer tls.Free(128)
	var bwcount, exactmatch, i, i1, idxtag, leftarray, level, ltlength, lvalue, same, tok int32
	var oper, org_arrayidx, sym1, sym2, v8 uintptr
	var v3 bool
	var v2 cell
	var _ /* arrayidx1 at bp+80 */ [4]cell
	var _ /* arrayidx2 at bp+96 */ [4]cell
	var _ /* lval2 at bp+0 */ value
	var _ /* lval3 at bp+32 */ value
	var _ /* st at bp+72 */ uintptr
	var _ /* val at bp+64 */ cell
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = bwcount, exactmatch, i, i1, idxtag, leftarray, level, ltlength, lvalue, oper, org_arrayidx, same, sym1, sym2, tok, v2, v3, v8
	*(*value)(__ccgo_ptr(bp)) = value{}
	*(*value)(__ccgo_ptr(bp + 32)) = value{}
	bwcount = bitwise_opercount
	bitwise_opercount = 0
	/* initialize the index arrays with unlikely constant indices; note that
	 * these indices will only be changed when the array is indexed with a
	 * constant, and that negative array indices are invalid (so actually, any
	 * negative value would do).
	 */
	i = 0
	for {
		if !(i < int32(sDIMEN_MAX)) {
			break
		}
		v2 = libc.Int32FromUint64(-libc.Uint64FromUint64(1) << (libc.Uint64FromInt64(4)*libc.Uint64FromInt32(8) - libc.Uint64FromInt32(1)))
		(*(*[4]cell)(__ccgo_ptr(bp + 96)))[i] = v2
		(*(*[4]cell)(__ccgo_ptr(bp + 80)))[i] = v2
		goto _1
	_1:
		;
		i = i + 1
	}
	org_arrayidx = (*value)(unsafe.Pointer(lval1)).Farrayidx /* save current pointer, to reset later */
	if (*value)(unsafe.Pointer(lval1)).Farrayidx == libc.UintptrFromInt32(0) {
		(*value)(unsafe.Pointer(lval1)).Farrayidx = bp + 80
	}
	lvalue = plnge1(tls, __ccgo_fp(hier13), lval1)
	if int32((*value)(unsafe.Pointer(lval1)).Fident) != int32(iARRAYCELL) && int32((*value)(unsafe.Pointer(lval1)).Fident) != int32(iARRAYCHAR) {
		(*value)(unsafe.Pointer(lval1)).Farrayidx = libc.UintptrFromInt32(0)
	}
	if int32((*value)(unsafe.Pointer(lval1)).Fident) == int32(iCONSTEXPR) { /* load constant here */
		ldconst(tls, (*value)(unsafe.Pointer(lval1)).Fconstval, int32(sPRI))
	}
	tok = lex(tls, bp+64, bp+72)
	switch tok {
	case int32(taOR):
		oper = __ccgo_fp(ob_or)
	case int32(taXOR):
		oper = __ccgo_fp(ob_xor)
	case int32(taAND):
		oper = __ccgo_fp(ob_and)
	case int32(taADD):
		oper = __ccgo_fp(ob_add)
	case int32(taSUB):
		oper = __ccgo_fp(ob_sub)
	case int32(taMULT):
		oper = __ccgo_fp(os_mult)
	case int32(taDIV):
		oper = __ccgo_fp(os_div)
	case int32(taMOD):
		oper = __ccgo_fp(os_mod)
	case int32(taSHRU):
		oper = __ccgo_fp(ou_sar)
	case int32(taSHR):
		oper = __ccgo_fp(os_sar)
	case int32(taSHL):
		oper = __ccgo_fp(ob_sal)
	case int32('='): /* simple assignment */
		oper = libc.UintptrFromInt32(0)
		if sc_intest != 0 {
			error1(tls, int32(211), 0)
		} /* possibly unintended assignment */
	default:
		lexpush(tls)
		bitwise_opercount = bwcount
		(*value)(unsafe.Pointer(lval1)).Farrayidx = org_arrayidx /* restore array index pointer */
		return lvalue
	} /* switch */
	/* if we get here, it was an assignment; first check a few special cases
	 * and then the general */
	if int32((*value)(unsafe.Pointer(lval1)).Fident) == int32(iARRAYCHAR) {
		/* special case, assignment to packed character in a cell is permitted */
		lvalue = int32(TRUE)
	} else {
		if int32((*value)(unsafe.Pointer(lval1)).Fident) == int32(iARRAY) || int32((*value)(unsafe.Pointer(lval1)).Fident) == int32(iREFARRAY) {
			/* array assignment is permitted too (with restrictions) */
			if oper != 0 {
				return error1(tls, int32(23), 0)
			} /* array assignment must be simple assigment */
			if v3 = (*value)(unsafe.Pointer(lval1)).Fsym != libc.UintptrFromInt32(0); !v3 {
				libc.X__assert_fail(tls, __ccgo_ts+10353, __ccgo_ts+9979, int32(817), uintptr(unsafe.Pointer(&__func__93)))
			}
			_ = v3 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if array_totalsize(tls, (*value)(unsafe.Pointer(lval1)).Fsym) == 0 {
				return error1(tls, int32(46), libc.VaList(bp+120, (*value)(unsafe.Pointer(lval1)).Fsym+16))
			} /* unknown array size */
			lvalue = int32(TRUE)
		}
	} /* if */
	/* operand on left side of assignment must be lvalue */
	if !(lvalue != 0) {
		return error1(tls, int32(22), 0)
	} /* must be lvalue */
	/* may not change "constant" parameters */
	if v3 = (*value)(unsafe.Pointer(lval1)).Fsym != libc.UintptrFromInt32(0); !v3 {
		libc.X__assert_fail(tls, __ccgo_ts+10353, __ccgo_ts+9979, int32(827), uintptr(unsafe.Pointer(&__func__93)))
	}
	_ = v3 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if int32((*symbol)(unsafe.Pointer((*value)(unsafe.Pointer(lval1)).Fsym)).Fusage)&int32(uCONST2) != 0 {
		return error1(tls, int32(22), 0)
	} /* assignment to const argument */
	sc_allowproccall = FALSE                                      /* may no longer use "procedure call" syntax */
	*(*value)(__ccgo_ptr(bp + 32)) = *(*value)(__ccgo_ptr(lval1)) /* save symbol to enable storage of expresion result */
	(*value)(unsafe.Pointer(lval1)).Farrayidx = org_arrayidx      /* restore array index pointer */
	if int32((*value)(unsafe.Pointer(lval1)).Fident) == int32(iARRAYCELL) || int32((*value)(unsafe.Pointer(lval1)).Fident) == int32(iARRAYCHAR) || int32((*value)(unsafe.Pointer(lval1)).Fident) == int32(iARRAY) || int32((*value)(unsafe.Pointer(lval1)).Fident) == int32(iREFARRAY) {
		/* if indirect fetch: save PRI (cell address) */
		if oper != 0 {
			pushreg(tls, int32(sPRI))
			rvalue(tls, lval1)
		} /* if */
		(*(*value)(__ccgo_ptr(bp))).Farrayidx = bp + 96
		plnge2(tls, oper, __ccgo_fp(hier14), lval1, bp)
		if int32((*(*value)(__ccgo_ptr(bp))).Fident) != int32(iARRAYCELL) && int32((*(*value)(__ccgo_ptr(bp))).Fident) != int32(iARRAYCHAR) {
			(*(*value)(__ccgo_ptr(bp))).Farrayidx = libc.UintptrFromInt32(0)
		}
		if oper != 0 {
			popreg(tls, int32(sALT))
		}
		if !(oper != 0) && (*(*value)(__ccgo_ptr(bp + 32))).Farrayidx != libc.UintptrFromInt32(0) && (*(*value)(__ccgo_ptr(bp))).Farrayidx != libc.UintptrFromInt32(0) && int32((*(*value)(__ccgo_ptr(bp + 32))).Fident) == int32((*(*value)(__ccgo_ptr(bp))).Fident) && (*(*value)(__ccgo_ptr(bp + 32))).Fsym == (*(*value)(__ccgo_ptr(bp))).Fsym {
			same = int32(TRUE)
			if v3 = (*(*value)(__ccgo_ptr(bp))).Farrayidx == bp+96; !v3 {
				libc.X__assert_fail(tls, __ccgo_ts+10370, __ccgo_ts+9979, int32(852), uintptr(unsafe.Pointer(&__func__93)))
			}
			_ = v3 || libc.Bool(libc.Int32FromInt32(0) != 0)
			i = 0
			for {
				if !(i < int32(sDIMEN_MAX)) {
					break
				}
				same = libc.BoolInt32(same != 0 && *(*cell)(__ccgo_ptr((*(*value)(__ccgo_ptr(bp + 32))).Farrayidx + uintptr(i)*4)) == *(*cell)(__ccgo_ptr((*(*value)(__ccgo_ptr(bp))).Farrayidx + uintptr(i)*4)))
				goto _6
			_6:
				;
				i = i + 1
			}
			if same != 0 {
				error1(tls, int32(226), libc.VaList(bp+120, (*(*value)(__ccgo_ptr(bp + 32))).Fsym+16))
			} /* self-assignment */
		} /* if */
	} else {
		if oper != 0 {
			rvalue(tls, lval1)
			plnge2(tls, oper, __ccgo_fp(hier14), lval1, bp)
		} else {
			/* if direct fetch and simple assignment: no "push"
			 * and "pop" needed -> call hier14() directly, */
			if hier14(tls, bp) != 0 {
				rvalue(tls, bp)
			} else {
				if int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iVARIABLE) {
					(*(*value)(__ccgo_ptr(bp))).Fident = int8(iEXPRESSION)
				}
			} /* mark as "rvalue" if it is not an "lvalue" */
			checkfunction(tls, __ccgo_ptr(bp))
			/* check whether lval2 and lval3 (old lval1) refer to the same variable */
			if int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iVARIABLE) && int32((*(*value)(__ccgo_ptr(bp + 32))).Fident) == int32((*(*value)(__ccgo_ptr(bp))).Fident) && (*(*value)(__ccgo_ptr(bp + 32))).Fsym == (*(*value)(__ccgo_ptr(bp))).Fsym {
				if v3 = (*(*value)(__ccgo_ptr(bp + 32))).Fsym != libc.UintptrFromInt32(0); !v3 {
					libc.X__assert_fail(tls, __ccgo_ts+10396, __ccgo_ts+9979, int32(872), uintptr(unsafe.Pointer(&__func__93)))
				}
				_ = v3 || libc.Bool(libc.Int32FromInt32(0) != 0)
				error1(tls, int32(226), libc.VaList(bp+120, (*(*value)(__ccgo_ptr(bp + 32))).Fsym+16)) /* self-assignment */
			} /* if */
		} /* if */
	} /* if */
	/* Array elements are sometimes considered as sub-arrays --when the
	 * array index is an enumeration field and the enumeration size is greater
	 * than 1. If the expression on the right side of the assignment is a cell,
	 * or if an operation is in effect, this does not apply.
	 */
	leftarray = libc.BoolInt32(int32((*(*value)(__ccgo_ptr(bp + 32))).Fident) == int32(iARRAY) || int32((*(*value)(__ccgo_ptr(bp + 32))).Fident) == int32(iREFARRAY) || (int32((*(*value)(__ccgo_ptr(bp + 32))).Fident) == int32(iARRAYCELL) || int32((*(*value)(__ccgo_ptr(bp + 32))).Fident) == int32(iARRAYCHAR)) && (*(*value)(__ccgo_ptr(bp + 32))).Fconstval > int32(1) && int32((*(*struct {
		Flength cell
		Flevel  int16
	})(unsafe.Pointer((*(*value)(__ccgo_ptr(bp + 32))).Fsym + 120))).Flevel) == 0 && !(oper != 0) && (int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iARRAY) || int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iREFARRAY)))
	if leftarray != 0 {
		/* Left operand is an array, right operand should be an array variable
		 * of the same size and the same dimension, an array literal (of the
		 * same size) or a literal string. For single-dimensional arrays without
		 * tag for the index, it is permitted to assign a smaller array into a
		 * larger one (without warning). This is to make it easier to work with
		 * strings.
		 */
		exactmatch = int32(TRUE)
		idxtag = 0
		ltlength = (*(*struct {
			Flength cell
			Flevel  int16
		})(unsafe.Pointer((*(*value)(__ccgo_ptr(bp + 32))).Fsym + 120))).Flength
		if (int32((*(*value)(__ccgo_ptr(bp + 32))).Fident) == int32(iARRAYCELL) || int32((*(*value)(__ccgo_ptr(bp + 32))).Fident) == int32(iARRAYCHAR)) && (*(*value)(__ccgo_ptr(bp + 32))).Fconstval > 0 && int32((*(*struct {
			Flength cell
			Flevel  int16
		})(unsafe.Pointer((*(*value)(__ccgo_ptr(bp + 32))).Fsym + 120))).Flevel) == 0 {
			ltlength = (*(*value)(__ccgo_ptr(bp + 32))).Fconstval
		} /* if */
		if int32((*(*value)(__ccgo_ptr(bp))).Fident) != int32(iARRAY) && int32((*(*value)(__ccgo_ptr(bp))).Fident) != int32(iREFARRAY) && ((*(*value)(__ccgo_ptr(bp))).Fsym == libc.UintptrFromInt32(0) || (*(*value)(__ccgo_ptr(bp))).Fconstval <= 0) {
			error1(tls, int32(33), libc.VaList(bp+120, (*(*value)(__ccgo_ptr(bp + 32))).Fsym+16))
		} /* array must be indexed */
		if (*(*value)(__ccgo_ptr(bp))).Fsym != libc.UintptrFromInt32(0) {
			if (*(*value)(__ccgo_ptr(bp))).Fconstval == 0 {
				*(*cell)(__ccgo_ptr(bp + 64)) = (*(*struct {
					Flength cell
					Flevel  int16
				})(unsafe.Pointer((*(*value)(__ccgo_ptr(bp))).Fsym + 120))).Flength /* array variable */
			} else {
				*(*cell)(__ccgo_ptr(bp + 64)) = (*(*value)(__ccgo_ptr(bp))).Fconstval
				if int32((*(*struct {
					Flength cell
					Flevel  int16
				})(unsafe.Pointer((*(*value)(__ccgo_ptr(bp))).Fsym + 120))).Flevel) != 0 {
					error1(tls, int32(28), libc.VaList(bp+120, (*(*value)(__ccgo_ptr(bp))).Fsym+16))
				}
			} /* if */
			level = int32((*(*struct {
				Flength cell
				Flevel  int16
			})(unsafe.Pointer((*(*value)(__ccgo_ptr(bp))).Fsym + 120))).Flevel)
			idxtag = *(*int32)(unsafe.Pointer(&(*symbol)(unsafe.Pointer((*(*value)(__ccgo_ptr(bp))).Fsym)).Fx))
			if level == 0 && idxtag == 0 && *(*int32)(unsafe.Pointer(&(*symbol)(unsafe.Pointer((*(*value)(__ccgo_ptr(bp + 32))).Fsym)).Fx)) == 0 {
				exactmatch = FALSE
			}
		} else {
			*(*cell)(__ccgo_ptr(bp + 64)) = (*(*value)(__ccgo_ptr(bp))).Fconstval /* literal array */
			level = 0
			/* If val is negative, it means that lval2 is a literal string.
			 * The string array size may be smaller than the destination
			 * array, provided that the destination array does not have an
			 * index tag.
			 */
			if *(*cell)(__ccgo_ptr(bp + 64)) < 0 {
				*(*cell)(__ccgo_ptr(bp + 64)) = -*(*cell)(__ccgo_ptr(bp + 64))
				if *(*int32)(unsafe.Pointer(&(*symbol)(unsafe.Pointer((*(*value)(__ccgo_ptr(bp + 32))).Fsym)).Fx)) == 0 {
					exactmatch = FALSE
				}
			} /* if */
		} /* if */
		if int32((*(*struct {
			Flength cell
			Flevel  int16
		})(unsafe.Pointer((*(*value)(__ccgo_ptr(bp + 32))).Fsym + 120))).Flevel) != level {
			return error1(tls, int32(48), 0)
		} else {
			if ltlength < *(*cell)(__ccgo_ptr(bp + 64)) || exactmatch != 0 && ltlength > *(*cell)(__ccgo_ptr(bp + 64)) || *(*cell)(__ccgo_ptr(bp + 64)) == 0 {
				return error1(tls, int32(47), 0)
			} else {
				if int32((*(*value)(__ccgo_ptr(bp + 32))).Fident) != int32(iARRAYCELL) && !(matchtag(tls, *(*int32)(unsafe.Pointer(&(*symbol)(unsafe.Pointer((*(*value)(__ccgo_ptr(bp + 32))).Fsym)).Fx)), idxtag, int32(TRUE)) != 0) {
					if (*(*value)(__ccgo_ptr(bp))).Fsym != libc.UintptrFromInt32(0) {
						v8 = (*(*value)(__ccgo_ptr(bp))).Fsym + 16
					} else {
						v8 = (*(*value)(__ccgo_ptr(bp + 32))).Fsym + 16
					}
					error1(tls, int32(229), libc.VaList(bp+120, v8))
				}
			}
		} /* index tag mismatch */
		if level > 0 {
			/* check the sizes of all sublevels too */
			sym1 = (*(*value)(__ccgo_ptr(bp + 32))).Fsym
			sym2 = (*(*value)(__ccgo_ptr(bp))).Fsym
			if v3 = sym1 != libc.UintptrFromInt32(0) && sym2 != libc.UintptrFromInt32(0); !v3 {
				libc.X__assert_fail(tls, __ccgo_ts+10412, __ccgo_ts+9979, int32(942), uintptr(unsafe.Pointer(&__func__93)))
			}
			_ = v3 || libc.Bool(libc.Int32FromInt32(0) != 0)
			/* ^^^ sym2 must be valid, because only variables can be
			 *     multi-dimensional (there are no multi-dimensional literals),
			 *     sym1 must be valid because it must be an lvalue
			 */
			if v3 = exactmatch != 0; !v3 {
				libc.X__assert_fail(tls, __ccgo_ts+10437, __ccgo_ts+9979, int32(947), uintptr(unsafe.Pointer(&__func__93)))
			}
			_ = v3 || libc.Bool(libc.Int32FromInt32(0) != 0)
			i1 = 0
			for {
				if !(i1 < level) {
					break
				}
				sym1 = finddepend(tls, sym1)
				sym2 = finddepend(tls, sym2)
				if v3 = sym1 != libc.UintptrFromInt32(0) && sym2 != libc.UintptrFromInt32(0); !v3 {
					libc.X__assert_fail(tls, __ccgo_ts+10412, __ccgo_ts+9979, int32(951), uintptr(unsafe.Pointer(&__func__93)))
				}
				_ = v3 || libc.Bool(libc.Int32FromInt32(0) != 0)
				/* ^^^ both arrays have the same dimensions (this was checked
				 *     earlier) so the dependend should always be found
				 */
				if (*(*struct {
					Flength cell
					Flevel  int16
				})(unsafe.Pointer(sym1 + 120))).Flength != (*(*struct {
					Flength cell
					Flevel  int16
				})(unsafe.Pointer(sym2 + 120))).Flength {
					error1(tls, int32(47), 0)
				} else {
					if !(matchtag(tls, *(*int32)(unsafe.Pointer(&(*symbol)(unsafe.Pointer(sym1)).Fx)), *(*int32)(unsafe.Pointer(&(*symbol)(unsafe.Pointer(sym2)).Fx)), int32(TRUE)) != 0) {
						error1(tls, int32(229), libc.VaList(bp+120, sym2+16))
					}
				} /* index tag mismatch */
				goto _11
			_11:
				;
				i1 = i1 + 1
			} /* for */
			/* get the total size in cells of the multi-dimensional array */
			*(*cell)(__ccgo_ptr(bp + 64)) = array_totalsize(tls, (*(*value)(__ccgo_ptr(bp + 32))).Fsym)
			if v3 = *(*cell)(__ccgo_ptr(bp + 64)) > 0; !v3 {
				libc.X__assert_fail(tls, __ccgo_ts+10448, __ccgo_ts+9979, int32(962), uintptr(unsafe.Pointer(&__func__93)))
			}
			_ = v3 || libc.Bool(libc.Int32FromInt32(0) != 0) /* already checked */
		} /* if */
	} else {
		/* left operand is not an array, right operand should then not be either */
		if int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iARRAY) || int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iREFARRAY) {
			error1(tls, int32(6), 0)
		} /* must be assigned to an array */
	} /* if */
	if leftarray != 0 {
		memcopy(tls, libc.Int32FromUint64(libc.Uint64FromInt32(*(*cell)(__ccgo_ptr(bp + 64)))*uint64(4)))
	} else {
		check_userop__ccgo_gp(tls, libc.UintptrFromInt32(0), (*(*value)(__ccgo_ptr(bp))).Ftag, (*(*value)(__ccgo_ptr(bp + 32))).Ftag, int32(2), bp+32, __ccgo_ptr(bp+12))
		store(tls, bp+32) /* now, store the expression result */
	} /* if */
	if !(oper != 0) { /* tagname mismatch (if "oper", warning already given in plunge2()) */
		/* If the left value is a tagged symbol, assume that it is not an "enum struct." For
		   example, for "enum X { A, B }; new Float:array[X]" we assume that `A` and `B`
		   are not tagged and the array is an array of floats.
		*/
		if (*(*value)(__ccgo_ptr(bp + 32))).Fsym != 0 && (*symbol)(unsafe.Pointer((*(*value)(__ccgo_ptr(bp + 32))).Fsym)).Ftag != 0 {
			if !(matchtag(tls, (*symbol)(unsafe.Pointer((*(*value)(__ccgo_ptr(bp + 32))).Fsym)).Ftag, (*(*value)(__ccgo_ptr(bp))).Ftag, int32(TRUE)) != 0) {
				error1(tls, int32(213), 0)
			}
		} else {
			if (*(*value)(__ccgo_ptr(bp + 32))).Ftag != 0 && !((*(*value)(__ccgo_ptr(bp))).Ftag != 0) && (*(*value)(__ccgo_ptr(bp))).Fforceuntag != 0 {
				/* Because of the above fix included in AMXX 1.60, a regression has been introduced
				   as well, where any tagged members of an enum is ignored when a tag check is required.
				   E.g.: enum X {Float:A, SomeTag:B }; new array[X];
				         array[A] = 1.0;
				   With the original fix, tag of array is checked instead of tag of A. Result: tag mismatch.
				   To bypass the issue, plugin has to untag the value like _:1.0.
				   To fix this and to avoid old plugins suddenly getting spammed by warnings, we track
				   when a value is untagged, and if the related enum member is tagged and the value is forced
				   to be untagged, we assume this matches.
				*/
			} else {
				if !(matchtag(tls, (*(*value)(__ccgo_ptr(bp + 32))).Ftag, (*(*value)(__ccgo_ptr(bp))).Ftag, int32(TRUE)) != 0) {
					error1(tls, int32(213), 0)
				}
			}
		}
	}
	if (*(*value)(__ccgo_ptr(bp + 32))).Fsym != 0 {
		markusage(tls, (*(*value)(__ccgo_ptr(bp + 32))).Fsym, int32(uWRITTEN))
	}
	sideeffect = int32(TRUE)
	bitwise_opercount = bwcount
	(*value)(unsafe.Pointer(lval1)).Fident = int8(iEXPRESSION)
	return FALSE /* expression result is never an lvalue */
}

var __func__93 = [7]int8{'h', 'i', 'e', 'r', '1', '4'}

func hier13(tls *libc.TLS, lval uintptr) (r int32) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	var array1, array2, flab1, flab2, locheap, lvalue, max, result, v1 int32
	var heaplist_node, ptr, ptr1, v5 uintptr
	var s_ stkitem
	var v2 bool
	var v7 int64
	var _ /* heap1 at bp+8 */ int64
	var _ /* heap2 at bp+16 */ int64
	var _ /* lval2 at bp+24 */ value
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = array1, array2, flab1, flab2, heaplist_node, locheap, lvalue, max, ptr, ptr1, result, s_, v1, v2, v5, v7
	lvalue = plnge1(tls, __ccgo_fp(hier12), lval)
	if matchtoken(tls, int32('?')) != 0 {
		locheap = decl_heap
		flab1 = getlabel(tls)
		flab2 = getlabel(tls)
		*(*value)(__ccgo_ptr(bp + 24)) = value{}
		if lvalue != 0 {
			rvalue(tls, lval)
		} else {
			if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iCONSTEXPR) {
				ldconst(tls, (*value)(unsafe.Pointer(lval)).Fconstval, int32(sPRI))
				if (*value)(unsafe.Pointer(lval)).Fconstval != 0 {
					v1 = int32(206)
				} else {
					v1 = int32(205)
				}
				error1(tls, v1, 0) /* redundant test */
			}
		} /* if */
		if sc_status == int32(statFIRST) {
			/* We should push a new node right now otherwise we will pop it in the
			 * wrong order on the write stage.
			 */
			heaplist_node = push_heaplist(tls, 0, 0) /* save the pointer to write the actual data later */
		} else {
			if sc_status == int32(statWRITE) || sc_status == int32(statSKIP) {
				result = popfront_heaplist(tls, bp+8, bp+16)
				if v2 = result != 0; !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+10454, __ccgo_ts+9979, int32(1037), uintptr(unsafe.Pointer(&__func__94)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0) /* pop off equally many items than were pushed */
			}
		} /* if */
		jmp_eq0(tls, flab1) /* go to second expression if primary register==0 */
		*(*int32)(unsafe.Pointer(&s_)) = int32(sc_allowtags)
		pushstk(tls, s_)
		sc_allowtags = FALSE /* do not allow tagnames here (colon is a special token) */
		if sc_status == int32(statWRITE) {
			modheap(tls, libc.Int32FromUint64(libc.Uint64FromInt64(*(*int64)(__ccgo_ptr(bp + 8)))*uint64(4)))
			decl_heap = int32(int64(decl_heap) + *(*int64)(__ccgo_ptr(bp + 8))) /* equilibrate the heap (see comment below) */
		} /* if */
		if hier13(tls, lval) != 0 {
			rvalue(tls, lval)
		}
		if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iCONSTEXPR) { /* load constant here */
			ldconst(tls, (*value)(unsafe.Pointer(lval)).Fconstval, int32(sPRI))
		}
		*(*stkitem)(unsafe.Pointer(bp)) = popstk(tls)
		sc_allowtags = int16(*(*int32)(unsafe.Pointer(bp)))        /* restore */
		*(*int64)(__ccgo_ptr(bp + 8)) = int64(decl_heap - locheap) /* save heap space used in "true" branch */
		if v2 = *(*int64)(__ccgo_ptr(bp + 8)) >= 0; !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+10461, __ccgo_ts+9979, int32(1052), uintptr(unsafe.Pointer(&__func__94)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		decl_heap = locheap /* restore heap delta */
		jumplabel(tls, flab2)
		setlabel(tls, flab1)
		needtoken(tls, int32(':'))
		if sc_status == int32(statWRITE) {
			modheap(tls, libc.Int32FromUint64(libc.Uint64FromInt64(*(*int64)(__ccgo_ptr(bp + 16)))*uint64(4)))
			decl_heap = int32(int64(decl_heap) + *(*int64)(__ccgo_ptr(bp + 16))) /* equilibrate the heap (see comment below) */
		} /* if */
		if hier13(tls, bp+24) != 0 {
			rvalue(tls, bp+24)
		}
		if int32((*(*value)(__ccgo_ptr(bp + 24))).Fident) == int32(iCONSTEXPR) { /* load constant here */
			ldconst(tls, (*(*value)(__ccgo_ptr(bp + 24))).Fconstval, int32(sPRI))
		}
		*(*int64)(__ccgo_ptr(bp + 16)) = int64(decl_heap - locheap) /* save heap space used in "false" branch */
		if v2 = *(*int64)(__ccgo_ptr(bp + 16)) >= 0; !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+10470, __ccgo_ts+9979, int32(1066), uintptr(unsafe.Pointer(&__func__94)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		array1 = libc.BoolInt32(int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAY) || int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iREFARRAY))
		array2 = libc.BoolInt32(int32((*(*value)(__ccgo_ptr(bp + 24))).Fident) == int32(iARRAY) || int32((*(*value)(__ccgo_ptr(bp + 24))).Fident) == int32(iREFARRAY))
		if array1 != 0 && !(array2 != 0) {
			if (*value)(unsafe.Pointer(lval)).Fsym != libc.UintptrFromInt32(0) {
				v5 = (*value)(unsafe.Pointer(lval)).Fsym + 16
			} else {
				v5 = __ccgo_ts + 6607
			}
			ptr = v5
			error1(tls, int32(33), libc.VaList(bp+64, ptr)) /* array must be indexed */
		} else {
			if !(array1 != 0) && array2 != 0 {
				if (*(*value)(__ccgo_ptr(bp + 24))).Fsym != libc.UintptrFromInt32(0) {
					v5 = (*(*value)(__ccgo_ptr(bp + 24))).Fsym + 16
				} else {
					v5 = __ccgo_ts + 6607
				}
				ptr1 = v5
				error1(tls, int32(33), libc.VaList(bp+64, ptr1)) /* array must be indexed */
			}
		} /* if */
		/* ??? if both are arrays, should check dimensions */
		if !(matchtag(tls, (*value)(unsafe.Pointer(lval)).Ftag, (*(*value)(__ccgo_ptr(bp + 24))).Ftag, FALSE) != 0) {
			error1(tls, int32(213), 0)
		} /* tagname mismatch ('true' and 'false' expressions) */
		setlabel(tls, flab2)
		if sc_status == int32(statFIRST) {
			if *(*int64)(__ccgo_ptr(bp + 8)) > *(*int64)(__ccgo_ptr(bp + 16)) {
				v7 = *(*int64)(__ccgo_ptr(bp + 8))
			} else {
				v7 = *(*int64)(__ccgo_ptr(bp + 16))
			}
			/* Calculate the max. heap space used by either branch and save values of
			 * max - heap1 and max - heap2. On the second pass, we use these values
			 * to equilibrate the heap space used by either branch. This is needed
			 * because we don't know (at compile time) which branch will be taken,
			 * but the heap cannot be restored inside each branch because the result
			 * on the heap may needed by the remaining expression.
			 */
			max = int32(v7)
			(*valuepair)(unsafe.Pointer(heaplist_node)).Ffirst = int64(max) - *(*int64)(__ccgo_ptr(bp + 8))
			(*valuepair)(unsafe.Pointer(heaplist_node)).Fsecond = int64(max) - *(*int64)(__ccgo_ptr(bp + 16))
			decl_heap = locheap + max /* otherwise it will contain locheap+heap2 and the
			 * max. heap usage will be wrong for the upper
			 * expression */
		} /* if */
		if v2 = sc_status != int32(statWRITE) || *(*int64)(__ccgo_ptr(bp + 8)) == *(*int64)(__ccgo_ptr(bp + 16)); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+10479, __ccgo_ts+9979, int32(1095), uintptr(unsafe.Pointer(&__func__94)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAY) {
			(*value)(unsafe.Pointer(lval)).Fident = int8(iREFARRAY)
		} else {
			if int32((*value)(unsafe.Pointer(lval)).Fident) != int32(iREFARRAY) {
				(*value)(unsafe.Pointer(lval)).Fident = int8(iEXPRESSION)
			}
		} /* iREFARRAY stays iREFARRAY, rest becomes iEXPRESSION */
		return FALSE /* conditional expression is no lvalue */
	} else {
		return lvalue
	} /* if */
}

var __func__94 = [7]int8{'h', 'i', 'e', 'r', '1', '3'}

// C documentation
//
//	/* the order of the operators in these lists is important and must be
//	 * the same as the order of the operators in the array "op1"
//	 */
var list3 = [4]int32{
	0: int32('*'),
	1: int32('/'),
	2: int32('%'),
}
var list4 = [3]int32{
	0: int32('+'),
	1: int32('-'),
}
var list5 = [4]int32{
	0: int32(tSHL),
	1: int32(tSHR),
	2: int32(tSHRU),
}
var list6 = [2]int32{
	0: int32('&'),
}
var list7 = [2]int32{
	0: int32('^'),
}
var list8 = [2]int32{
	0: int32('|'),
}
var list9 = [5]int32{
	0: int32(tlLE),
	1: int32(tlGE),
	2: int32('<'),
	3: int32('>'),
}
var list10 = [3]int32{
	0: int32(tlEQ),
	1: int32(tlNE),
}
var list11 = [2]int32{
	0: int32(tlAND),
}
var list12 = [2]int32{
	0: int32(tlOR),
}

func hier12(tls *libc.TLS, lval uintptr) (r int32) {
	return skim(tls, uintptr(unsafe.Pointer(&list12)), __ccgo_fp(jmp_ne0), int32(1), 0, __ccgo_fp(hier11), lval)
}

func hier11(tls *libc.TLS, lval uintptr) (r int32) {
	return skim(tls, uintptr(unsafe.Pointer(&list11)), __ccgo_fp(jmp_eq0), 0, int32(1), __ccgo_fp(hier10), lval)
}

func hier10(tls *libc.TLS, lval uintptr) (r int32) {
	/* ==, != */
	return plnge(tls, uintptr(unsafe.Pointer(&list10)), int32(15), __ccgo_fp(hier9), lval, __ccgo_ts+2894, int32(TRUE))
}

/* ^ this variable is the starting index in the op1[]
 *   array of the operators of this hierarchy level */

func hier9(tls *libc.TLS, lval uintptr) (r int32) {
	/* <=, >=, <, > */
	return plnge_rel(tls, uintptr(unsafe.Pointer(&list9)), int32(11), __ccgo_fp(hier8), lval)
}

func hier8(tls *libc.TLS, lval uintptr) (r int32) {
	/* | */
	return plnge(tls, uintptr(unsafe.Pointer(&list8)), int32(10), __ccgo_fp(hier7), lval, libc.UintptrFromInt32(0), FALSE)
}

func hier7(tls *libc.TLS, lval uintptr) (r int32) {
	/* ^ */
	return plnge(tls, uintptr(unsafe.Pointer(&list7)), int32(9), __ccgo_fp(hier6), lval, libc.UintptrFromInt32(0), FALSE)
}

func hier6(tls *libc.TLS, lval uintptr) (r int32) {
	/* & */
	return plnge(tls, uintptr(unsafe.Pointer(&list6)), int32(8), __ccgo_fp(hier5), lval, libc.UintptrFromInt32(0), FALSE)
}

func hier5(tls *libc.TLS, lval uintptr) (r int32) {
	/* <<, >>, >>> */
	return plnge(tls, uintptr(unsafe.Pointer(&list5)), int32(5), __ccgo_fp(hier4), lval, libc.UintptrFromInt32(0), FALSE)
}

func hier4(tls *libc.TLS, lval uintptr) (r int32) {
	/* +, - */
	return plnge(tls, uintptr(unsafe.Pointer(&list4)), int32(3), __ccgo_fp(hier3), lval, libc.UintptrFromInt32(0), FALSE)
}

func hier3(tls *libc.TLS, lval uintptr) (r int32) {
	/* *, /, % */
	return plnge(tls, uintptr(unsafe.Pointer(&list3)), 0, __ccgo_fp(hier2), lval, libc.UintptrFromInt32(0), FALSE)
}

func hier2(tls *libc.TLS, lval uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var f, idxsym, idxsym1, sym, tagsym, v5 uintptr
	var level, level1, lvalue, paranthese, saveresult, tag, tok, v3 int32
	var v1 bool
	var _ /* idxname at bp+16 */ uintptr
	var _ /* idxname at bp+24 */ uintptr
	var _ /* st at bp+8 */ uintptr
	var _ /* val at bp+0 */ cell
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = f, idxsym, idxsym1, level, level1, lvalue, paranthese, saveresult, sym, tag, tagsym, tok, v1, v3, v5
	{
		sym = libc.UintptrFromInt32(0)
		sym = libc.UintptrFromInt32(0)
		tok = lex(tls, bp, bp+8)
		switch tok {
		case int32(tINC): /* ++lval */
			if !(hier2(tls, lval) != 0) {
				r = error1(tls, int32(22), 0)
				goto _1
			} /* must be lvalue */
			if v1 = (*value)(unsafe.Pointer(lval)).Fsym != libc.UintptrFromInt32(0); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+10516, __ccgo_ts+9979, int32(1186), uintptr(unsafe.Pointer(&__func__95)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if int32((*symbol)(unsafe.Pointer((*value)(unsafe.Pointer(lval)).Fsym)).Fusage)&int32(uCONST2) != 0 {
				r = error1(tls, int32(22), 0)
				goto _1
			} /* assignment to const argument */
			if !(check_userop__ccgo_gp(tls, __ccgo_fp(user_inc), (*value)(unsafe.Pointer(lval)).Ftag, 0, int32(1), lval, unsafe.Pointer(lval+12)) != 0) {
				inc(tls, lval)
			} /* increase variable first */
			rvalue(tls, lval) /* and read the result into PRI */
			(*value)(unsafe.Pointer(lval)).Fident = int8(iEXPRESSION)
			sideeffect = int32(TRUE)
			r = FALSE
			goto _1 /* result is no longer lvalue */
		case int32(tDEC): /* --lval */
			if !(hier2(tls, lval) != 0) {
				r = error1(tls, int32(22), 0)
				goto _1
			} /* must be lvalue */
			if v1 = (*value)(unsafe.Pointer(lval)).Fsym != libc.UintptrFromInt32(0); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+10516, __ccgo_ts+9979, int32(1198), uintptr(unsafe.Pointer(&__func__95)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if int32((*symbol)(unsafe.Pointer((*value)(unsafe.Pointer(lval)).Fsym)).Fusage)&int32(uCONST2) != 0 {
				r = error1(tls, int32(22), 0)
				goto _1
			} /* assignment to const argument */
			if !(check_userop__ccgo_gp(tls, __ccgo_fp(user_dec), (*value)(unsafe.Pointer(lval)).Ftag, 0, int32(1), lval, unsafe.Pointer(lval+12)) != 0) {
				dec(tls, lval)
			} /* decrease variable first */
			rvalue(tls, lval) /* and read the result into PRI */
			(*value)(unsafe.Pointer(lval)).Fident = int8(iEXPRESSION)
			sideeffect = int32(TRUE)
			r = FALSE
			goto _1 /* result is no longer lvalue */
		case int32('~'): /* ~ (one's complement) */
			if hier2(tls, lval) != 0 {
				rvalue(tls, lval)
			}
			invert(tls) /* bitwise NOT */
			(*value)(unsafe.Pointer(lval)).Fconstval = ^(*value)(unsafe.Pointer(lval)).Fconstval
			r = FALSE
			goto _1
		case int32('!'): /* ! (logical negate) */
			if hier2(tls, lval) != 0 {
				rvalue(tls, lval)
			}
			if check_userop__ccgo_gp(tls, __ccgo_fp(lneg), (*value)(unsafe.Pointer(lval)).Ftag, 0, int32(1), libc.UintptrFromInt32(0), unsafe.Pointer(lval+12)) != 0 {
				(*value)(unsafe.Pointer(lval)).Fident = int8(iEXPRESSION)
				(*value)(unsafe.Pointer(lval)).Fconstval = 0
			} else {
				lneg(tls) /* 0 -> 1,  !0 -> 0 */
				(*value)(unsafe.Pointer(lval)).Fconstval = libc.BoolInt32(!((*value)(unsafe.Pointer(lval)).Fconstval != 0))
				(*value)(unsafe.Pointer(lval)).Ftag = pc_addtag(tls, __ccgo_ts+2894)
			} /* if */
			r = FALSE
			goto _1
		case int32('-'): /* unary - (two's complement) */
			if hier2(tls, lval) != 0 {
				rvalue(tls, lval)
			}
			/* make a special check for a constant expression with the tag of a
			 * rational number, so that we can simple swap the sign of that constant.
			 */
			if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iCONSTEXPR) && (*value)(unsafe.Pointer(lval)).Ftag == sc_rationaltag && sc_rationaltag != 0 {
				if rational_digits == 0 {
					f = lval + 8
					*(*float32)(__ccgo_ptr(f)) = -*(*float32)(__ccgo_ptr(f)) /* this modifies lval->constval */
				} else {
					/* the negation of a fixed point number is just an integer negation */
					(*value)(unsafe.Pointer(lval)).Fconstval = -(*value)(unsafe.Pointer(lval)).Fconstval
				} /* if */
			} else {
				if check_userop__ccgo_gp(tls, __ccgo_fp(neg), (*value)(unsafe.Pointer(lval)).Ftag, 0, int32(1), libc.UintptrFromInt32(0), unsafe.Pointer(lval+12)) != 0 {
					(*value)(unsafe.Pointer(lval)).Fident = int8(iEXPRESSION)
					(*value)(unsafe.Pointer(lval)).Fconstval = 0
				} else {
					neg(tls) /* arithmic negation */
					(*value)(unsafe.Pointer(lval)).Fconstval = -(*value)(unsafe.Pointer(lval)).Fconstval
				}
			} /* if */
			r = FALSE
			goto _1
		case int32(tLABEL): /* tagname override */
			tag = pc_addtag(tls, *(*uintptr)(__ccgo_ptr(bp + 8)))
			lvalue = hier2(tls, lval)
			(*value)(unsafe.Pointer(lval)).Ftag = tag
			(*value)(unsafe.Pointer(lval)).Fforceuntag = libc.BoolInt8(!(tag != 0)) /* forced to be untagged with _: */
			r = lvalue
			goto _1
		case int32(tDEFINED):
			paranthese = 0
			for matchtoken(tls, int32('(')) != 0 {
				paranthese = paranthese + 1
			}
			tok = lex(tls, bp, bp+8)
			if tok != int32(tSYMBOL) {
				r = error1(tls, int32(20), libc.VaList(bp+40, *(*uintptr)(__ccgo_ptr(bp + 8))))
				goto _1
			} /* illegal symbol name */
			sym = findloc(tls, *(*uintptr)(__ccgo_ptr(bp + 8)))
			if sym == libc.UintptrFromInt32(0) {
				sym = findglb(tls, *(*uintptr)(__ccgo_ptr(bp + 8)))
			}
			if sym != libc.UintptrFromInt32(0) && int32((*symbol)(unsafe.Pointer(sym)).Fident) != int32(iFUNCTN) && int32((*symbol)(unsafe.Pointer(sym)).Fident) != int32(iREFFUNC) && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uDEFINE) == 0 {
				sym = libc.UintptrFromInt32(0)
			} /* symbol is not a function, it is in the table, but not "defined" */
			*(*cell)(__ccgo_ptr(bp)) = libc.BoolInt32(sym != libc.UintptrFromInt32(0))
			if !(*(*cell)(__ccgo_ptr(bp)) != 0) && find_subst(tls, *(*uintptr)(__ccgo_ptr(bp + 8)), libc.Int32FromUint64(libc.Xstrlen(tls, *(*uintptr)(__ccgo_ptr(bp + 8))))) != libc.UintptrFromInt32(0) {
				*(*cell)(__ccgo_ptr(bp)) = int32(1)
			}
			clear_value(tls, lval)
			(*value)(unsafe.Pointer(lval)).Fident = int8(iCONSTEXPR)
			(*value)(unsafe.Pointer(lval)).Fconstval = *(*cell)(__ccgo_ptr(bp))
			(*value)(unsafe.Pointer(lval)).Ftag = pc_addtag(tls, __ccgo_ts+2894)
			ldconst(tls, (*value)(unsafe.Pointer(lval)).Fconstval, int32(sPRI))
			for {
				v3 = paranthese
				paranthese = paranthese - 1
				if !(v3 != 0) {
					break
				}
				needtoken(tls, int32(')'))
			}
			r = FALSE
			goto _1
		case int32(tSIZEOF):
			paranthese = 0
			for matchtoken(tls, int32('(')) != 0 {
				paranthese = paranthese + 1
			}
			tok = lex(tls, bp, bp+8)
			if tok != int32(tSYMBOL) {
				r = error1(tls, int32(20), libc.VaList(bp+40, *(*uintptr)(__ccgo_ptr(bp + 8))))
				goto _1
			} /* illegal symbol name */
			sym = findloc(tls, *(*uintptr)(__ccgo_ptr(bp + 8)))
			if sym == libc.UintptrFromInt32(0) {
				sym = findglb(tls, *(*uintptr)(__ccgo_ptr(bp + 8)))
			}
			if sym == libc.UintptrFromInt32(0) {
				r = error1(tls, int32(17), libc.VaList(bp+40, *(*uintptr)(__ccgo_ptr(bp + 8))))
				goto _1
			} /* undefined symbol */
			if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iCONSTEXPR) {
				error1(tls, int32(39), 0)
			} else {
				if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFFUNC) {
					error1(tls, int32(72), 0)
				} else {
					if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uDEFINE) == 0 {
						r = error1(tls, int32(17), libc.VaList(bp+40, *(*uintptr)(__ccgo_ptr(bp + 8))))
						goto _1
					}
				}
			} /* undefined symbol (symbol is in the table, but it is "used" only) */
			clear_value(tls, lval)
			(*value)(unsafe.Pointer(lval)).Fident = int8(iCONSTEXPR)
			(*value)(unsafe.Pointer(lval)).Fconstval = int32(1) /* preset */
			if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iARRAY) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFARRAY) {
				idxsym = libc.UintptrFromInt32(0)
				level = 0
				for {
					if !(matchtoken(tls, int32('[')) != 0) {
						break
					}
					idxsym = libc.UintptrFromInt32(0)
					if level == int32((*(*struct {
						Flength cell
						Flevel  int16
					})(unsafe.Pointer(sym + 120))).Flevel) && matchtoken(tls, int32(tSYMBOL)) != 0 {
						tokeninfo(tls, bp, bp+16)
						v5 = findconst(tls, *(*uintptr)(__ccgo_ptr(bp + 16)))
						idxsym = v5
						if v5 == libc.UintptrFromInt32(0) {
							error1(tls, int32(80), libc.VaList(bp+40, *(*uintptr)(__ccgo_ptr(bp + 16))))
						} /* unknown symbol, or non-constant */
					} /* if */
					needtoken(tls, int32(']'))
					goto _5
				_5:
					;
					level = level + 1
				} /* for */
				if level > int32((*(*struct {
					Flength cell
					Flevel  int16
				})(unsafe.Pointer(sym + 120))).Flevel)+int32(1) {
					error1(tls, int32(28), libc.VaList(bp+40, sym+16))
				} else {
					if level == int32((*(*struct {
						Flength cell
						Flevel  int16
					})(unsafe.Pointer(sym + 120))).Flevel)+int32(1) {
						if idxsym != libc.UintptrFromInt32(0) && (*(*struct {
							Flength cell
							Flevel  int16
						})(unsafe.Pointer(idxsym + 120))).Flength > 0 {
							v3 = (*(*struct {
								Flength cell
								Flevel  int16
							})(unsafe.Pointer(idxsym + 120))).Flength
						} else {
							v3 = int32(1)
						}
						(*value)(unsafe.Pointer(lval)).Fconstval = v3
					} else {
						(*value)(unsafe.Pointer(lval)).Fconstval = array_levelsize(tls, sym, level)
					}
				}
				if (*value)(unsafe.Pointer(lval)).Fconstval == 0 && libc.Xstrchr(tls, lptr, int32('\x7f')) == libc.UintptrFromInt32(0) {
					error1(tls, int32(224), libc.VaList(bp+40, *(*uintptr)(__ccgo_ptr(bp + 8))))
				} /* indeterminate array size in "sizeof" expression */
			} /* if */
			ldconst(tls, (*value)(unsafe.Pointer(lval)).Fconstval, int32(sPRI))
			for {
				v3 = paranthese
				paranthese = paranthese - 1
				if !(v3 != 0) {
					break
				}
				needtoken(tls, int32(')'))
			}
			r = FALSE
			goto _1
		case int32(tTAGOF):
			paranthese = 0
			for matchtoken(tls, int32('(')) != 0 {
				paranthese = paranthese + 1
			}
			tok = lex(tls, bp, bp+8)
			if tok != int32(tSYMBOL) && tok != int32(tLABEL) {
				r = error1(tls, int32(20), libc.VaList(bp+40, *(*uintptr)(__ccgo_ptr(bp + 8))))
				goto _1
			} /* illegal symbol name */
			if tok == int32(tLABEL) {
				tagsym = find_constval(tls, uintptr(unsafe.Pointer(&tagname_tab)), *(*uintptr)(__ccgo_ptr(bp + 8)), 0)
				if tagsym != libc.UintptrFromInt32(0) {
					v3 = (*constvalue)(unsafe.Pointer(tagsym)).Fvalue
				} else {
					v3 = 0
				}
				tag = v3
			} else {
				sym = findloc(tls, *(*uintptr)(__ccgo_ptr(bp + 8)))
				if sym == libc.UintptrFromInt32(0) {
					sym = findglb(tls, *(*uintptr)(__ccgo_ptr(bp + 8)))
				}
				if sym == libc.UintptrFromInt32(0) {
					r = error1(tls, int32(17), libc.VaList(bp+40, *(*uintptr)(__ccgo_ptr(bp + 8))))
					goto _1
				} /* undefined symbol */
				if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uDEFINE) == 0 {
					r = error1(tls, int32(17), libc.VaList(bp+40, *(*uintptr)(__ccgo_ptr(bp + 8))))
					goto _1
				} /* undefined symbol (symbol is in the table, but it is "used" only) */
				tag = (*symbol)(unsafe.Pointer(sym)).Ftag
			} /* if */
			if sym != libc.UintptrFromInt32(0) && (int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iARRAY) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFARRAY)) {
				idxsym1 = libc.UintptrFromInt32(0)
				level1 = 0
				for {
					if !(matchtoken(tls, int32('[')) != 0) {
						break
					}
					idxsym1 = libc.UintptrFromInt32(0)
					if level1 == int32((*(*struct {
						Flength cell
						Flevel  int16
					})(unsafe.Pointer(sym + 120))).Flevel) && matchtoken(tls, int32(tSYMBOL)) != 0 {
						tokeninfo(tls, bp, bp+24)
						v5 = findconst(tls, *(*uintptr)(__ccgo_ptr(bp + 24)))
						idxsym1 = v5
						if v5 == libc.UintptrFromInt32(0) {
							error1(tls, int32(80), libc.VaList(bp+40, *(*uintptr)(__ccgo_ptr(bp + 24))))
						} /* unknown symbol, or non-constant */
					} /* if */
					needtoken(tls, int32(']'))
					goto _10
				_10:
					;
					level1 = level1 + 1
				} /* for */
				if level1 > int32((*(*struct {
					Flength cell
					Flevel  int16
				})(unsafe.Pointer(sym + 120))).Flevel)+int32(1) {
					error1(tls, int32(28), libc.VaList(bp+40, sym+16))
				} else {
					if level1 == int32((*(*struct {
						Flength cell
						Flevel  int16
					})(unsafe.Pointer(sym + 120))).Flevel)+int32(1) && idxsym1 != libc.UintptrFromInt32(0) {
						tag = *(*int32)(unsafe.Pointer(&(*symbol)(unsafe.Pointer(idxsym1)).Fx))
					}
				}
			} /* if */
			exporttag(tls, tag)
			clear_value(tls, lval)
			(*value)(unsafe.Pointer(lval)).Fident = int8(iCONSTEXPR)
			(*value)(unsafe.Pointer(lval)).Fconstval = libc.Int32FromUint64(libc.Uint64FromInt32(tag) | uint64(0x80000000))
			ldconst(tls, (*value)(unsafe.Pointer(lval)).Fconstval, int32(sPRI))
			for {
				v3 = paranthese
				paranthese = paranthese - 1
				if !(v3 != 0) {
					break
				}
				needtoken(tls, int32(')'))
			}
			r = FALSE
			goto _1
		default:
			lexpush(tls)
			lvalue = hier1(tls, lval)
			/* check for postfix operators */
			if matchtoken(tls, int32(';')) != 0 {
				/* Found a ';', do not look further for postfix operators */
				lexpush(tls) /* push ';' back after successful match */
				r = lvalue
				goto _1
			} else {
				if matchtoken(tls, int32(tTERM)) != 0 {
					/* Found a newline that ends a statement (this is the case when
					 * semicolons are optional). Note that an explicit semicolon was
					 * handled above. This case is similar, except that the token must
					 * not be pushed back.
					 */
					r = lvalue
					goto _1
				} else {
					tok = lex(tls, bp, bp+8)
					switch tok {
					case int32(tINC): /* lval++ */
						if !(lvalue != 0) {
							r = error1(tls, int32(22), 0)
							goto _1
						} /* must be lvalue */
						if v1 = (*value)(unsafe.Pointer(lval)).Fsym != libc.UintptrFromInt32(0); !v1 {
							libc.X__assert_fail(tls, __ccgo_ts+10516, __ccgo_ts+9979, int32(1396), uintptr(unsafe.Pointer(&__func__95)))
						}
						_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
						if int32((*symbol)(unsafe.Pointer((*value)(unsafe.Pointer(lval)).Fsym)).Fusage)&int32(uCONST2) != 0 {
							r = error1(tls, int32(22), 0)
							goto _1
						} /* assignment to const argument */
						/* on incrementing array cells, the address in PRI must be saved for
						 * incremening the value, whereas the current value must be in PRI
						 * on exit.
						 */
						saveresult = libc.BoolInt32(int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAYCELL) || int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAYCHAR))
						if saveresult != 0 {
							pushreg(tls, int32(sPRI))
						} /* save address in PRI */
						rvalue(tls, lval) /* read current value into PRI */
						if saveresult != 0 {
							swap1(tls)
						} /* save PRI on the stack, restore address in PRI */
						if !(check_userop__ccgo_gp(tls, __ccgo_fp(user_inc), (*value)(unsafe.Pointer(lval)).Ftag, 0, int32(1), lval, unsafe.Pointer(lval+12)) != 0) {
							inc(tls, lval)
						} /* increase variable afterwards */
						if saveresult != 0 {
							popreg(tls, int32(sPRI))
						} /* restore PRI (result of rvalue()) */
						(*value)(unsafe.Pointer(lval)).Fident = int8(iEXPRESSION)
						sideeffect = int32(TRUE)
						r = FALSE
						goto _1 /* result is no longer lvalue */
					case int32(tDEC): /* lval-- */
						if !(lvalue != 0) {
							r = error1(tls, int32(22), 0)
							goto _1
						} /* must be lvalue */
						if v1 = (*value)(unsafe.Pointer(lval)).Fsym != libc.UintptrFromInt32(0); !v1 {
							libc.X__assert_fail(tls, __ccgo_ts+10516, __ccgo_ts+9979, int32(1419), uintptr(unsafe.Pointer(&__func__95)))
						}
						_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
						if int32((*symbol)(unsafe.Pointer((*value)(unsafe.Pointer(lval)).Fsym)).Fusage)&int32(uCONST2) != 0 {
							r = error1(tls, int32(22), 0)
							goto _1
						} /* assignment to const argument */
						saveresult = libc.BoolInt32(int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAYCELL) || int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAYCHAR))
						if saveresult != 0 {
							pushreg(tls, int32(sPRI))
						} /* save address in PRI */
						rvalue(tls, lval) /* read current value into PRI */
						if saveresult != 0 {
							swap1(tls)
						} /* save PRI on the stack, restore address in PRI */
						if !(check_userop__ccgo_gp(tls, __ccgo_fp(user_dec), (*value)(unsafe.Pointer(lval)).Ftag, 0, int32(1), lval, unsafe.Pointer(lval+12)) != 0) {
							dec(tls, lval)
						} /* decrease variable afterwards */
						if saveresult != 0 {
							popreg(tls, int32(sPRI))
						} /* restore PRI (result of rvalue()) */
						(*value)(unsafe.Pointer(lval)).Fident = int8(iEXPRESSION)
						sideeffect = int32(TRUE)
						r = FALSE
						goto _1
					case int32(tCHAR): /* char (compute required # of cells */
						if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iCONSTEXPR) {
							*(*cell)(__ccgo_ptr(lval + 8)) *= libc.Int32FromInt32(sCHARBITS) / libc.Int32FromInt32(8) /* from char to bytes */
							(*value)(unsafe.Pointer(lval)).Fconstval = libc.Int32FromUint64((libc.Uint64FromInt32((*value)(unsafe.Pointer(lval)).Fconstval) + uint64(4) - uint64(1)) / uint64(4))
						} else {
							if lvalue != 0 {
								rvalue(tls, lval)
							} /* fetch value if not already in PRI */
							char2addr(tls)                                                                       /* from characters to bytes */
							addconst(tls, libc.Int32FromUint64(libc.Uint64FromInt64(4)-libc.Uint64FromInt32(1))) /* make sure the value is rounded up */
							addr2cell(tls)                                                                       /* truncate to number of cells */
						} /* if */
						r = FALSE
						goto _1
					default:
						lexpush(tls)
						r = lvalue
						goto _1
					} /* switch */
				}
			} /* if */
		} /* switch */
	}
_1:
	return r
}

var __func__95 = [6]int8{'h', 'i', 'e', 'r', '2'}

// C documentation
//
//	/*  hier1
//	 *
//	 *  The highest hierarchy level: it looks for pointer and array indices
//	 *  and function calls.
//	 *  Generates code to fetch a pointer value if it is indexed and code to
//	 *  add to the pointer value or the array address (the address is already
//	 *  read at primary()). It also generates code to fetch a function address
//	 *  if that hasn't already been done at primary() (check lval[4]) and calls
//	 *  callfunction() to call the function.
//	 */
func hier1(tls *libc.TLS, lval1 uintptr) (r int32) {
	bp := tls.Alloc(384)
	defer tls.Free(384)
	var close1 int8
	var cursym, sym uintptr
	var lvalue, symtok, tok, v1 int32
	var v2 bool
	var _ /* cidx at bp+8 */ cell
	var _ /* dummysymbol at bp+56 */ symbol
	var _ /* index at bp+0 */ int32
	var _ /* lval2 at bp+16 */ value
	var _ /* st at bp+48 */ uintptr
	var _ /* symname at bp+224 */ [142]int8
	var _ /* val at bp+4 */ cell
	_, _, _, _, _, _, _, _ = close1, cursym, lvalue, sym, symtok, tok, v1, v2
	*(*value)(__ccgo_ptr(bp + 16)) = value{} /* for changing the index tags in case of enumerated pseudo-arrays */
	lvalue = primary(tls, lval1)
	symtok = tokeninfo(tls, bp+4, bp+48) /* get token read by primary() */
	cursym = (*value)(unsafe.Pointer(lval1)).Fsym
	goto restart
restart:
	;
	sym = cursym
	if matchtoken(tls, int32('[')) != 0 || matchtoken(tls, int32('{')) != 0 || matchtoken(tls, int32('(')) != 0 {
		tok = tokeninfo(tls, bp+4, bp+48) /* get token read by matchtoken() */
		if sym == libc.UintptrFromInt32(0) && symtok != int32(tSYMBOL) {
			/* we do not have a valid symbol and we appear not to have read a valid
			 * symbol name (so it is unlikely that we would have read a name of an
			 * undefined symbol) */
			error1(tls, int32(29), 0) /* expression error, assumed 0 */
			lexpush(tls)              /* analyse '(', '{' or '[' again later */
			return FALSE
		} /* if */
		if tok == int32('[') || tok == int32('{') { /* subscript */
			if tok == int32('[') {
				v1 = int32(']')
			} else {
				v1 = int32('}')
			}
			close1 = int8(v1)
			if sym == libc.UintptrFromInt32(0) { /* sym==NULL if lval is a constant or a literal */
				error1(tls, int32(28), libc.VaList(bp+376, __ccgo_ts+10532)) /* cannot subscript */
				needtoken(tls, int32(close1))
				return FALSE
			} else {
				if int32((*symbol)(unsafe.Pointer(sym)).Fident) != int32(iARRAY) && int32((*symbol)(unsafe.Pointer(sym)).Fident) != int32(iREFARRAY) {
					error1(tls, int32(28), libc.VaList(bp+376, sym+16)) /* cannot subscript, variable is not an array */
					needtoken(tls, int32(close1))
					return FALSE
				} else {
					if int32((*(*struct {
						Flength cell
						Flevel  int16
					})(unsafe.Pointer(sym + 120))).Flevel) > 0 && int32(close1) != int32(']') {
						error1(tls, int32(51), 0) /* invalid subscript, must use [ ] */
						needtoken(tls, int32(close1))
						return FALSE
					}
				}
			} /* if */
			stgget(tls, bp, bp+8)        /* mark position in code generator */
			pushreg(tls, int32(sPRI))    /* save base address of the array */
			if hier14(tls, bp+16) != 0 { /* create expression for the array index */
				rvalue(tls, bp+16)
			}
			if int32((*(*value)(__ccgo_ptr(bp + 16))).Fident) == int32(iARRAY) || int32((*(*value)(__ccgo_ptr(bp + 16))).Fident) == int32(iREFARRAY) {
				error1(tls, int32(33), libc.VaList(bp+376, (*(*value)(__ccgo_ptr(bp + 16))).Fsym+16))
			} /* array must be indexed */
			needtoken(tls, int32(close1))
			if !(matchtag(tls, *(*int32)(unsafe.Pointer(&(*symbol)(unsafe.Pointer(sym)).Fx)), (*(*value)(__ccgo_ptr(bp + 16))).Ftag, int32(TRUE)) != 0) {
				error1(tls, int32(213), 0)
			}
			if int32((*(*value)(__ccgo_ptr(bp + 16))).Fident) == int32(iCONSTEXPR) { /* constant expression */
				stgdel(tls, *(*int32)(__ccgo_ptr(bp)), *(*cell)(__ccgo_ptr(bp + 8)))       /* scratch generated code */
				if (*value)(unsafe.Pointer(lval1)).Farrayidx != libc.UintptrFromInt32(0) { /* keep constant index, for checking */
					if v2 = int32((*(*struct {
						Flength cell
						Flevel  int16
					})(unsafe.Pointer(sym + 120))).Flevel) >= 0 && int32((*(*struct {
						Flength cell
						Flevel  int16
					})(unsafe.Pointer(sym + 120))).Flevel) < int32(sDIMEN_MAX); !v2 {
						libc.X__assert_fail(tls, __ccgo_ts+10546, __ccgo_ts+9979, int32(1517), uintptr(unsafe.Pointer(&__func__96)))
					}
					_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
					*(*cell)(__ccgo_ptr((*value)(unsafe.Pointer(lval1)).Farrayidx + uintptr((*(*struct {
						Flength cell
						Flevel  int16
					})(unsafe.Pointer(sym + 120))).Flevel)*4)) = (*(*value)(__ccgo_ptr(bp + 16))).Fconstval
				} /* if */
				if int32(close1) == int32(']') {
					/* normal array index */
					if (*(*value)(__ccgo_ptr(bp + 16))).Fconstval < 0 || (*(*struct {
						Flength cell
						Flevel  int16
					})(unsafe.Pointer(sym + 120))).Flength != 0 && (*(*struct {
						Flength cell
						Flevel  int16
					})(unsafe.Pointer(sym + 120))).Flength <= (*(*value)(__ccgo_ptr(bp + 16))).Fconstval {
						error1(tls, int32(32), libc.VaList(bp+376, sym+16))
					} /* array index out of bounds */
					if (*(*value)(__ccgo_ptr(bp + 16))).Fconstval != 0 {
						/* don't add offsets for zero subscripts */
						ldconst(tls, (*(*value)(__ccgo_ptr(bp + 16))).Fconstval<<int32(2), int32(sALT))
						ob_add(tls)
					} /* if */
				} else {
					/* character index */
					if (*(*value)(__ccgo_ptr(bp + 16))).Fconstval < 0 || (*(*struct {
						Flength cell
						Flevel  int16
					})(unsafe.Pointer(sym + 120))).Flength != 0 && libc.Uint64FromInt32((*(*struct {
						Flength cell
						Flevel  int16
					})(unsafe.Pointer(sym + 120))).Flength)*(libc.Uint64FromInt32(8)*libc.Uint64FromInt64(4)/libc.Uint64FromInt32(sCHARBITS)) <= uint64(libc.Uint32FromInt32((*(*value)(__ccgo_ptr(bp + 16))).Fconstval)) {
						error1(tls, int32(32), libc.VaList(bp+376, sym+16))
					} /* array index out of bounds */
					if (*(*value)(__ccgo_ptr(bp + 16))).Fconstval != 0 {
						/* don't add offsets for zero subscripts */
						ldconst(tls, (*(*value)(__ccgo_ptr(bp + 16))).Fconstval, int32(sALT)) /* 8-bit character */
						ob_add(tls)
					} /* if */
					charalign(tls) /* align character index into array */
				} /* if */
				/* if the array index is a field from an enumeration, get the tag name
				 * from the field and save the size of the field too.
				 */
				if v2 = (*(*value)(__ccgo_ptr(bp + 16))).Fsym == libc.UintptrFromInt32(0) || int32((*(*struct {
					Flength cell
					Flevel  int16
				})(unsafe.Pointer((*(*value)(__ccgo_ptr(bp + 16))).Fsym + 120))).Flevel) == 0; !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+10605, __ccgo_ts+9979, int32(1556), uintptr(unsafe.Pointer(&__func__96)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if (*(*value)(__ccgo_ptr(bp + 16))).Fsym != libc.UintptrFromInt32(0) && (*(*struct {
					Flength cell
					Flevel  int16
				})(unsafe.Pointer((*(*value)(__ccgo_ptr(bp + 16))).Fsym + 120))).Flength > 0 && int32((*(*struct {
					Flength cell
					Flevel  int16
				})(unsafe.Pointer(sym + 120))).Flevel) == 0 {
					(*value)(unsafe.Pointer(lval1)).Ftag = *(*int32)(unsafe.Pointer(&(*symbol)(unsafe.Pointer((*(*value)(__ccgo_ptr(bp + 16))).Fsym)).Fx))
					(*value)(unsafe.Pointer(lval1)).Fconstval = (*(*struct {
						Flength cell
						Flevel  int16
					})(unsafe.Pointer((*(*value)(__ccgo_ptr(bp + 16))).Fsym + 120))).Flength
				} /* if */
			} else {
				/* array index is not constant */
				(*value)(unsafe.Pointer(lval1)).Farrayidx = libc.UintptrFromInt32(0) /* reset, so won't be checked */
				if int32(close1) == int32(']') {
					if (*(*struct {
						Flength cell
						Flevel  int16
					})(unsafe.Pointer(sym + 120))).Flength != 0 {
						ffbounds(tls, (*(*struct {
							Flength cell
							Flevel  int16
						})(unsafe.Pointer(sym + 120))).Flength-int32(1))
					} /* run time check for array bounds */
					cell2addr(tls) /* normal array index */
				} else {
					if (*(*struct {
						Flength cell
						Flevel  int16
					})(unsafe.Pointer(sym + 120))).Flength != 0 {
						ffbounds(tls, (*(*struct {
							Flength cell
							Flevel  int16
						})(unsafe.Pointer(sym + 120))).Flength*(libc.Int32FromInt32(32)/libc.Int32FromInt32(sCHARBITS))-int32(1))
					}
					char2addr(tls) /* character array index */
				} /* if */
				popreg(tls, int32(sALT))
				ob_add(tls) /* base address was popped into secondary register */
				if int32(close1) != int32(']') {
					charalign(tls)
				} /* align character index into array */
			} /* if */
			/* the indexed item may be another array (multi-dimensional arrays) */
			if v2 = cursym == sym && sym != libc.UintptrFromInt32(0); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+10654, __ccgo_ts+9979, int32(1579), uintptr(unsafe.Pointer(&__func__96)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0) /* should still be set */
			if int32((*(*struct {
				Flength cell
				Flevel  int16
			})(unsafe.Pointer(sym + 120))).Flevel) > 0 {
				if v2 = int32(close1) == int32(']'); !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+10679, __ccgo_ts+9979, int32(1581), uintptr(unsafe.Pointer(&__func__96)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0) /* checked earlier */
				if v2 = cursym == (*value)(unsafe.Pointer(lval1)).Fsym; !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+10690, __ccgo_ts+9979, int32(1582), uintptr(unsafe.Pointer(&__func__96)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				/* read the offset to the subarray and add it to the current address */
				(*value)(unsafe.Pointer(lval1)).Fident = int8(iARRAYCELL)
				pushreg(tls, int32(sPRI)) /* the optimizer makes this to a MOVE.alt */
				rvalue(tls, lval1)
				popreg(tls, int32(sALT))
				ob_add(tls)
				/* adjust the "value" structure and find the referenced array */
				(*value)(unsafe.Pointer(lval1)).Fident = int8(iREFARRAY)
				(*value)(unsafe.Pointer(lval1)).Fsym = finddepend(tls, sym)
				if v2 = (*value)(unsafe.Pointer(lval1)).Fsym != libc.UintptrFromInt32(0); !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+10353, __ccgo_ts+9979, int32(1592), uintptr(unsafe.Pointer(&__func__96)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if v2 = int32((*(*struct {
					Flength cell
					Flevel  int16
				})(unsafe.Pointer((*value)(unsafe.Pointer(lval1)).Fsym + 120))).Flevel) == int32((*(*struct {
					Flength cell
					Flevel  int16
				})(unsafe.Pointer(sym + 120))).Flevel)-int32(1); !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+10709, __ccgo_ts+9979, int32(1593), uintptr(unsafe.Pointer(&__func__96)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				cursym = (*value)(unsafe.Pointer(lval1)).Fsym
				/* try to parse subsequent array indices */
				lvalue = FALSE /* for now, a iREFARRAY is no lvalue */
				goto restart
			} /* if */
			if v2 = int32((*(*struct {
				Flength cell
				Flevel  int16
			})(unsafe.Pointer(sym + 120))).Flevel) == 0; !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+10761, __ccgo_ts+9979, int32(1599), uintptr(unsafe.Pointer(&__func__96)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			/* set type to fetch... INDIRECTLY */
			if int32(close1) == int32(']') {
				v1 = int32(iARRAYCELL)
			} else {
				v1 = int32(iARRAYCHAR)
			}
			(*value)(unsafe.Pointer(lval1)).Fident = int8(v1)
			/* if the array index is a field from an enumeration, get the tag name
			 * from the field and save the size of the field too. Otherwise, the
			 * tag is the one from the array symbol.
			 */
			if int32((*(*value)(__ccgo_ptr(bp + 16))).Fident) == int32(iCONSTEXPR) && (*(*value)(__ccgo_ptr(bp + 16))).Fsym != libc.UintptrFromInt32(0) && (*(*struct {
				Flength cell
				Flevel  int16
			})(unsafe.Pointer((*(*value)(__ccgo_ptr(bp + 16))).Fsym + 120))).Flength > 0 && int32((*(*struct {
				Flength cell
				Flevel  int16
			})(unsafe.Pointer(sym + 120))).Flevel) == 0 {
				(*value)(unsafe.Pointer(lval1)).Ftag = *(*int32)(unsafe.Pointer(&(*symbol)(unsafe.Pointer((*(*value)(__ccgo_ptr(bp + 16))).Fsym)).Fx))
				(*value)(unsafe.Pointer(lval1)).Fconstval = (*(*struct {
					Flength cell
					Flevel  int16
				})(unsafe.Pointer((*(*value)(__ccgo_ptr(bp + 16))).Fsym + 120))).Flength
				if (*(*value)(__ccgo_ptr(bp + 16))).Ftag == *(*int32)(unsafe.Pointer(&(*symbol)(unsafe.Pointer(sym)).Fx)) && (*value)(unsafe.Pointer(lval1)).Fconstval > int32(1) && matchtoken(tls, int32('[')) != 0 {
					/* an array indexed with an enumeration field may be considered a sub-array */
					lexpush(tls)
					lvalue = FALSE /* for now, a iREFARRAY is no lvalue */
					(*value)(unsafe.Pointer(lval1)).Fident = int8(iREFARRAY)
					/* initialize a dummy symbol, which is a copy of the current symbol,
					 * but with an adjusted index tag
					 */
					if v2 = sym != libc.UintptrFromInt32(0); !v2 {
						libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+9979, int32(1619), uintptr(unsafe.Pointer(&__func__96)))
					}
					_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
					*(*symbol)(__ccgo_ptr(bp + 56)) = *(*symbol)(__ccgo_ptr(sym))
					/* get the tag of the root of the enumeration */
					if v2 = (*(*value)(__ccgo_ptr(bp + 16))).Fsym != libc.UintptrFromInt32(0); !v2 {
						libc.X__assert_fail(tls, __ccgo_ts+10785, __ccgo_ts+9979, int32(1622), uintptr(unsafe.Pointer(&__func__96)))
					}
					_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
					*(*int32)(unsafe.Add(unsafe.Pointer(&(*(*symbol)(__ccgo_ptr(bp + 56))).Fx), 0)) = (*symbol)(unsafe.Pointer((*(*value)(__ccgo_ptr(bp + 16))).Fsym)).Ffieldtag
					*(*cell)(unsafe.Add(unsafe.Pointer(&(*(*symbol)(__ccgo_ptr(bp + 56))).Fdim), 0)) = (*(*struct {
						Flength cell
						Flevel  int16
					})(unsafe.Pointer((*(*value)(__ccgo_ptr(bp + 16))).Fsym + 120))).Flength
					cursym = bp + 56
					/* recurse */
					goto restart
				} /* if */
			} else {
				if v2 = sym != libc.UintptrFromInt32(0); !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+9979, int32(1630), uintptr(unsafe.Pointer(&__func__96)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if cursym != bp+56 {
					(*value)(unsafe.Pointer(lval1)).Ftag = (*symbol)(unsafe.Pointer(sym)).Ftag
				}
				(*value)(unsafe.Pointer(lval1)).Fconstval = 0
			} /* if */
			/* a cell in an array is an lvalue, a character in an array is not
			 * always a *valid* lvalue */
			return int32(TRUE)
		} else { /* tok=='(' -> function(...) */
			if v2 = tok == int32('('); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+10801, __ccgo_ts+9979, int32(1639), uintptr(unsafe.Pointer(&__func__96)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if sym == libc.UintptrFromInt32(0) || int32((*symbol)(unsafe.Pointer(sym)).Fident) != int32(iFUNCTN) && int32((*symbol)(unsafe.Pointer(sym)).Fident) != int32(iREFFUNC) {
				if sym == libc.UintptrFromInt32(0) && sc_status == int32(statFIRST) {
					/* could be a "use before declaration"; in that case, create a stub
					 * function so that the usage can be marked.
					 */
					sym = fetchfunc(tls, uintptr(unsafe.Pointer(&lastsymbol)), 0)
					if sym == libc.UintptrFromInt32(0) {
						error1(tls, int32(103), 0)
					} /* insufficient memory */
					markusage(tls, sym, int32(uREAD))
				} else {
					return error1(tls, int32(12), 0) /* invalid function call */
				} /* if */
			} else {
				if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uMISSING1) != 0 { /* allow space for user defined operators */
					funcdisplayname(tls, bp+224, sym+16)
					error1(tls, int32(4), libc.VaList(bp+376, bp+224)) /* function not defined */
				}
			} /* if */
			callfunction(tls, sym, lval1, int32(TRUE))
			return FALSE /* result of function call is no lvalue */
		} /* if */
	} /* if */
	if sym != libc.UintptrFromInt32(0) && int32((*value)(unsafe.Pointer(lval1)).Fident) == int32(iFUNCTN) {
		if v2 = int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+6744, __ccgo_ts+9979, int32(1664), uintptr(unsafe.Pointer(&__func__96)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if sc_allowproccall != 0 {
			callfunction(tls, sym, lval1, FALSE)
		} else {
			(*value)(unsafe.Pointer(lval1)).Fsym = libc.UintptrFromInt32(0)
			(*value)(unsafe.Pointer(lval1)).Fident = int8(iEXPRESSION)
			(*value)(unsafe.Pointer(lval1)).Fconstval = 0
			(*value)(unsafe.Pointer(lval1)).Ftag = 0
			error1(tls, int32(76), 0) /* invalid function call, or syntax error */
		} /* if */
		return FALSE
	}
	return lvalue
}

var __func__96 = [6]int8{'h', 'i', 'e', 'r', '1'}

// C documentation
//
//	/*  primary
//	 *
//	 *  Returns 1 if the operand is an lvalue (everything except arrays, functions
//	 *  constants and -of course- errors).
//	 *  Generates code to fetch the address of arrays. Code for constants is
//	 *  already generated by constant().
//	 *  This routine first clears the entire lval array (all fields are set to 0).
//	 *
//	 *  Global references: sc_intest  (may be altered, but restored upon termination)
//	 */
func primary(tls *libc.TLS, lval uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var lvalue, tok int32
	var s_, s_1 stkitem
	var sym, v2 uintptr
	var v1 bool
	var _ /* st at bp+16 */ uintptr
	var _ /* val at bp+24 */ cell
	_, _, _, _, _, _, _ = lvalue, s_, s_1, sym, tok, v1, v2
	if matchtoken(tls, int32('(')) != 0 { /* sub-expression - (expression,...) */
		*(*int32)(unsafe.Pointer(&s_)) = int32(sc_intest)
		pushstk(tls, s_)
		*(*int32)(unsafe.Pointer(&s_1)) = int32(sc_allowtags)
		pushstk(tls, s_1)
		sc_intest = FALSE          /* no longer in "test" expression */
		sc_allowtags = int16(TRUE) /* allow tagnames to be used in parenthesized expressions */
		sc_allowproccall = FALSE
		for cond := true; cond; cond = matchtoken(tls, int32(',')) != 0 {
			lvalue = hier14(tls, lval)
		}
		needtoken(tls, int32(')'))
		lexclr(tls, FALSE) /* clear lex() push-back, it should have been
		 * cleared already by needtoken() */
		*(*stkitem)(unsafe.Pointer(bp)) = popstk(tls)
		sc_allowtags = int16(*(*int32)(unsafe.Pointer(bp)))
		*(*stkitem)(unsafe.Pointer(bp + 8)) = popstk(tls)
		sc_intest = int16(*(*int32)(unsafe.Pointer(bp + 8)))
		return lvalue
	} /* if */
	clear_value(tls, lval) /* clear lval */
	tok = lex(tls, bp+24, bp+16)
	if tok == int32(tSYMBOL) {
		/* lastsymbol is char[sNAMEMAX+1], lex() should have truncated any symbol
		 * to sNAMEMAX significant characters */
		if v1 = libc.Xstrlen(tls, *(*uintptr)(__ccgo_ptr(bp + 16))) < uint64(64); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+10810, __ccgo_ts+9979, int32(1719), uintptr(unsafe.Pointer(&__func__97)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		libc.Xstrcpy(tls, uintptr(unsafe.Pointer(&lastsymbol)), *(*uintptr)(__ccgo_ptr(bp + 16)))
	} /* if */
	if tok == int32(tSYMBOL) && !(findconst(tls, *(*uintptr)(__ccgo_ptr(bp + 16))) != 0) {
		/* first look for a local variable */
		v2 = findloc(tls, *(*uintptr)(__ccgo_ptr(bp + 16)))
		sym = v2
		if v2 != uintptr(0) {
			if int32((*symbol)(unsafe.Pointer(sym)).Fident) == iLABEL {
				error1(tls, int32(29), 0)    /* expression error, assumed 0 */
				ldconst(tls, 0, int32(sPRI)) /* load 0 */
				return FALSE                 /* return 0 for labels (expression error) */
			} /* if */
			(*value)(unsafe.Pointer(lval)).Fsym = sym
			(*value)(unsafe.Pointer(lval)).Fident = (*symbol)(unsafe.Pointer(sym)).Fident
			(*value)(unsafe.Pointer(lval)).Ftag = (*symbol)(unsafe.Pointer(sym)).Ftag
			if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iARRAY) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFARRAY) {
				address(tls, sym, int32(sPRI)) /* get starting address in primary register */
				return FALSE                   /* return 0 for array (not lvalue) */
			} else {
				return int32(TRUE) /* return 1 if lvalue (not label or array) */
			} /* if */
		} /* if */
		/* now try a global variable */
		v2 = findglb(tls, *(*uintptr)(__ccgo_ptr(bp + 16)))
		sym = v2
		if v2 != uintptr(0) {
			if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFFUNC) {
				/* if the function is only in the table because it was inserted as a
				 * stub in the first pass (i.e. it was "used" but never declared or
				 * implemented, issue an error
				 */
				if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uPROTOTYPED) == 0 {
					error1(tls, int32(17), libc.VaList(bp+40, *(*uintptr)(__ccgo_ptr(bp + 16))))
				}
			} else {
				if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uDEFINE) == 0 {
					error1(tls, int32(17), libc.VaList(bp+40, *(*uintptr)(__ccgo_ptr(bp + 16))))
				}
				(*value)(unsafe.Pointer(lval)).Fsym = sym
				(*value)(unsafe.Pointer(lval)).Fident = (*symbol)(unsafe.Pointer(sym)).Fident
				(*value)(unsafe.Pointer(lval)).Ftag = (*symbol)(unsafe.Pointer(sym)).Ftag
				if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iARRAY) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFARRAY) {
					address(tls, sym, int32(sPRI)) /* get starting address in primary register */
					return FALSE                   /* return 0 for array (not lvalue) */
				} else {
					return int32(TRUE) /* return 1 if lvalue (not function or array) */
				} /* if */
			} /* if */
		} else {
			if !(sc_allowproccall != 0) {
				return error1(tls, int32(17), libc.VaList(bp+40, *(*uintptr)(__ccgo_ptr(bp + 16))))
			} /* undefined symbol */
			/* an unknown symbol, but used in a way compatible with the "procedure
			 * call" syntax. So assume that the symbol refers to a function.
			 */
			if v1 = sc_status == int32(statFIRST); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+10839, __ccgo_ts+9979, int32(1768), uintptr(unsafe.Pointer(&__func__97)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			sym = fetchfunc(tls, *(*uintptr)(__ccgo_ptr(bp + 16)), 0)
			if sym == libc.UintptrFromInt32(0) {
				error1(tls, int32(103), 0)
			} /* insufficient memory */
		} /* if */
		if v1 = sym != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+9979, int32(1773), uintptr(unsafe.Pointer(&__func__97)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if v1 = int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFFUNC); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+10860, __ccgo_ts+9979, int32(1774), uintptr(unsafe.Pointer(&__func__97)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		(*value)(unsafe.Pointer(lval)).Fsym = sym
		(*value)(unsafe.Pointer(lval)).Fident = (*symbol)(unsafe.Pointer(sym)).Fident
		(*value)(unsafe.Pointer(lval)).Ftag = (*symbol)(unsafe.Pointer(sym)).Ftag
		return FALSE /* return 0 for function (not an lvalue) */
	} /* if */
	lexpush(tls) /* push the token, it is analyzed by constant() */
	if constant(tls, lval) == 0 {
		error1(tls, int32(29), 0)    /* expression error, assumed 0 */
		ldconst(tls, 0, int32(sPRI)) /* load 0 */
	} /* if */
	return FALSE /* return 0 for constants (or errors) */
}

var __func__97 = [8]int8{'p', 'r', 'i', 'm', 'a', 'r', 'y'}

func clear_value(tls *libc.TLS, lval uintptr) {
	(*value)(unsafe.Pointer(lval)).Fsym = libc.UintptrFromInt32(0)
	(*value)(unsafe.Pointer(lval)).Fconstval = 0
	(*value)(unsafe.Pointer(lval)).Ftag = 0
	(*value)(unsafe.Pointer(lval)).Fident = 0
	(*value)(unsafe.Pointer(lval)).Fboolresult = FALSE
	/* do not clear lval->arrayidx, it is preset in hier14() */
}

func setdefarray(tls *libc.TLS, string1 uintptr, size cell, array_sz cell, dataaddr uintptr, fconst int32) {
	var i int32
	var v1 bool
	var v3 uintptr
	_, _, _ = i, v1, v3
	/* The routine must copy the default array data onto the heap, as to avoid
	 * that a function can change the default value. An optimization is that
	 * the default array data is "dumped" into the data segment only once (on the
	 * first use).
	 */
	/* check whether to dump the default array */
	if v1 = dataaddr != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+10904, __ccgo_ts+9979, int32(1806), uintptr(unsafe.Pointer(&__func__98)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if sc_status == int32(statWRITE) && *(*cell)(__ccgo_ptr(dataaddr)) < 0 {
		*(*cell)(__ccgo_ptr(dataaddr)) = libc.Int32FromUint64(libc.Uint64FromInt32(litidx+glb_declared) * uint64(4))
		i = 0
		for {
			if !(i < size) {
				break
			}
			v3 = string1
			string1 += 4
			litadd(tls, *(*cell)(__ccgo_ptr(v3)))
			goto _2
		_2:
			;
			i = i + 1
		}
	} /* if */
	/* if the function is known not to modify the array (meaning that it also
	 * does not modify the default value), directly pass the address of the
	 * array in the data segment.
	 */
	if fconst != 0 || !(string1 != 0) {
		ldconst(tls, *(*cell)(__ccgo_ptr(dataaddr)), int32(sPRI))
	} else {
		/* Generate the code:
		 *  CONST.pri dataaddr                ;address of the default array data
		 *  HEAP      array_sz*sizeof(cell)   ;heap address in ALT
		 *  MOVS      size*sizeof(cell)       ;copy data from PRI to ALT
		 *  MOVE.PRI                          ;PRI = address on the heap
		 */
		ldconst(tls, *(*cell)(__ccgo_ptr(dataaddr)), int32(sPRI))
		/* "array_sz" is the size of the argument (the value between the brackets
		 * in the declaration), "size" is the size of the default array data.
		 */
		if v1 = array_sz >= size; !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+10919, __ccgo_ts+9979, int32(1831), uintptr(unsafe.Pointer(&__func__98)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		modheap(tls, libc.Int32FromUint64(libc.Uint64FromInt32(array_sz)*uint64(4)))
		/* ??? should perhaps fill with zeros first */
		memcopy(tls, libc.Int32FromUint64(libc.Uint64FromInt32(size)*uint64(4)))
		moveto1(tls)
	} /* if */
}

var __func__98 = [12]int8{'s', 'e', 't', 'd', 'e', 'f', 'a', 'r', 'r', 'a', 'y'}

func findnamedarg(tls *libc.TLS, arg uintptr, name uintptr) (r int32) {
	var i int32
	_ = i
	i = 0
	for {
		if !(int32((*(*arginfo)(__ccgo_ptr(arg + uintptr(i)*160))).Fident) != 0 && int32((*(*arginfo)(__ccgo_ptr(arg + uintptr(i)*160))).Fident) != int32(iVARARGS)) {
			break
		}
		if libc.Xstrcmp(tls, arg+uintptr(i)*160, name) == 0 {
			return i
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return -int32(1)
}

func checktag(tls *libc.TLS, tags uintptr, numtags int32, exprtag int32) (r int32) {
	var i int32
	var v1 bool
	_, _ = i, v1
	if v1 = tags != uintptr(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+10934, __ccgo_ts+9979, int32(1853), uintptr(unsafe.Pointer(&__func__99)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = numtags > 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+4949, __ccgo_ts+9979, int32(1854), uintptr(unsafe.Pointer(&__func__99)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	i = 0
	for {
		if !(i < numtags) {
			break
		}
		if matchtag(tls, *(*int32)(__ccgo_ptr(tags + uintptr(i)*4)), exprtag, int32(TRUE)) != 0 {
			return int32(TRUE)
		}
		goto _3
	_3:
		;
		i = i + 1
	} /* matching tag */
	return FALSE /* no tag matched */
}

var __func__99 = [9]int8{'c', 'h', 'e', 'c', 'k', 't', 'a', 'g'}

const ARG_UNHANDLED = 0
const ARG_IGNORED = 1
const ARG_DONE = 2

// C documentation
//
//	/*  callfunction
//	 *
//	 *  Generates code to call a function. This routine handles default arguments
//	 *  and positional as well as named parameters.
//	 */
func callfunction(tls *libc.TLS, sym uintptr, lval_result uintptr, matchparanthesis int32) {
	bp := tls.Alloc(368)
	defer tls.Free(368)
	var arg, asz, ptr, sym1, symret, v6 uintptr
	var argidx, argpos, close1, dummytag, heapalloc, locheap, lvalue, namedparams, nargs, retsize int32
	var array_sz, array_sz1 cell
	var level, level1 int16
	var totalsize int64
	var v1 bool
	var _ /* arglist at bp+32 */ [127]int8
	var _ /* arrayszlst at bp+160 */ constvalue
	var _ /* lexstr at bp+328 */ uintptr
	var _ /* lexval at bp+320 */ cell
	var _ /* lval at bp+0 */ value
	var _ /* taglst at bp+240 */ constvalue
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = arg, argidx, argpos, array_sz, array_sz1, asz, close1, dummytag, heapalloc, level, level1, locheap, lvalue, namedparams, nargs, ptr, retsize, sym1, symret, totalsize, v1, v6
	argidx = 0 /* index in "arginfo" list */
	nargs = 0  /* number of arguments */
	heapalloc = 0
	namedparams = FALSE
	*(*value)(__ccgo_ptr(bp)) = value{}
	*(*constvalue)(__ccgo_ptr(bp + 160)) = constvalue{
		Fname: [64]int8{},
	} /* array size list starts empty */
	*(*constvalue)(__ccgo_ptr(bp + 240)) = constvalue{
		Fname: [64]int8{},
	}
	if v1 = sym != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+9979, int32(1892), uintptr(unsafe.Pointer(&__func__100)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	(*value)(unsafe.Pointer(lval_result)).Fident = int8(iEXPRESSION) /* preset, may be changed later */
	(*value)(unsafe.Pointer(lval_result)).Fconstval = 0
	(*value)(unsafe.Pointer(lval_result)).Ftag = (*symbol)(unsafe.Pointer(sym)).Ftag
	/* check whether this is a function that returns an array */
	symret = finddepend(tls, sym)
	if v1 = symret == libc.UintptrFromInt32(0) || int32((*symbol)(unsafe.Pointer(symret)).Fident) == int32(iREFARRAY); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+10942, __ccgo_ts+9979, int32(1898), uintptr(unsafe.Pointer(&__func__100)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if symret != libc.UintptrFromInt32(0) {
		/* allocate space on the heap for the array, and pass the pointer to the
		 * reserved memory block as a hidden parameter
		 */
		retsize = array_totalsize(tls, symret)
		if v1 = retsize > 0; !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+10983, __ccgo_ts+9979, int32(1905), uintptr(unsafe.Pointer(&__func__100)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		modheap(tls, libc.Int32FromUint64(libc.Uint64FromInt32(retsize)*uint64(4))) /* address is in ALT */
		pushreg(tls, int32(sALT))                                                   /* pass ALT as the last (hidden) parameter */
		decl_heap = decl_heap + retsize
		/* also mark the ident of the result as "array" */
		(*value)(unsafe.Pointer(lval_result)).Fident = int8(iREFARRAY)
		(*value)(unsafe.Pointer(lval_result)).Fsym = symret
	} /* if */
	locheap = decl_heap
	nesting = nesting + 1
	if v1 = nest_stkusage >= 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+10993, __ccgo_ts+9979, int32(1916), uintptr(unsafe.Pointer(&__func__100)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if nesting == int32(1) {
		if v1 = nest_stkusage == 0; !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+11010, __ccgo_ts+9979, int32(1919), uintptr(unsafe.Pointer(&__func__100)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	}
	if int32((*symbol)(unsafe.Pointer(sym)).Fflags)&int32(flgDEPRECATED2) != 0 {
		if (*symbol)(unsafe.Pointer(sym)).Fdocumentation != libc.UintptrFromInt32(0) {
			v6 = (*symbol)(unsafe.Pointer(sym)).Fdocumentation
		} else {
			v6 = __ccgo_ts + 648
		}
		ptr = v6
		error1(tls, int32(233), libc.VaList(bp+344, sym+16, ptr)) /* deprecated (probably a native function) */
	} /* if */
	/* run through the arguments */
	arg = *(*uintptr)(unsafe.Pointer(sym + 120))
	if v1 = arg != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+11027, __ccgo_ts+9979, int32(1929), uintptr(unsafe.Pointer(&__func__100)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	stgmark(tls, int8(sSTARTREORDER2))
	libc.Xmemset(tls, bp+32, int32(ARG_UNHANDLED), uint64(127))
	if matchparanthesis != 0 {
		/* Opening brace was already parsed, if closing brace follows, this
		 * call passes no parameters.
		 */
		close1 = matchtoken(tls, int32(')'))
	} else {
		/* When we find an end of line here, it may be a function call passing
		 * no parameters, or it may be that the first parameter is on a line
		 * below. But as a parameter can be anything, this is difficult to check.
		 * The only simple check that we have is the use of "named parameters".
		 */
		close1 = matchtoken(tls, int32(tTERM))
		if close1 != 0 {
			close1 = libc.BoolInt32(!(matchtoken(tls, int32('.')) != 0))
			if !(close1 != 0) {
				lexpush(tls)
			} /* reset the '.' */
		} /* if */
	} /* if */
	if !(close1 != 0) {
		for cond := true; cond; cond = !(close1 != 0) && freading != 0 && !(matchtoken(tls, int32(tENDEXPR)) != 0) {
			if matchtoken(tls, int32('.')) != 0 {
				namedparams = int32(TRUE)
				if needtoken(tls, int32(tSYMBOL)) != 0 {
					tokeninfo(tls, bp+320, bp+328)
				} else {
					*(*uintptr)(__ccgo_ptr(bp + 328)) = __ccgo_ts + 648
				}
				argpos = findnamedarg(tls, arg, *(*uintptr)(__ccgo_ptr(bp + 328)))
				if argpos < 0 {
					error1(tls, int32(17), libc.VaList(bp+344, *(*uintptr)(__ccgo_ptr(bp + 328)))) /* undefined symbol */
					break                                                                          /* exit loop, argpos is invalid */
				} /* if */
				needtoken(tls, int32('='))
				argidx = argpos
			} else {
				if namedparams != 0 {
					error1(tls, int32(44), 0)
				} /* positional parameters must precede named parameters */
				argpos = nargs
			} /* if */
			/* the number of arguments this was already checked at the declaration
			 * of the function; check it again for functions with a variable
			 * argument list
			 */
			if argpos >= int32(sMAXARGS) {
				error1(tls, int32(45), 0)
			} /* too many function arguments */
			stgmark(tls, int8(libc.Int32FromInt32(sEXPRSTART2)+argpos)) /* mark beginning of new expression in stage */
			if int32((*(*[127]int8)(__ccgo_ptr(bp + 32)))[argpos]) != int32(ARG_UNHANDLED) {
				error1(tls, int32(58), 0)
			} /* argument already set */
			if matchtoken(tls, int32('_')) != 0 {
				(*(*[127]int8)(__ccgo_ptr(bp + 32)))[argpos] = int8(ARG_IGNORED) /* flag argument as "present, but ignored" */
				if int32((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fident) == 0 || int32((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fident) == int32(iVARARGS) {
					error1(tls, int32(88), 0) /* argument count mismatch */
				} else {
					if !((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fhasdefault != 0) {
						error1(tls, int32(34), libc.VaList(bp+344, nargs+int32(1))) /* argument has no default value */
					}
				} /* if */
				if int32((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fident) != 0 && int32((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fident) != int32(iVARARGS) {
					argidx = argidx + 1
				}
				/* The rest of the code to handle default values is at the bottom
				 * of this routine where default values for unspecified parameters
				 * are (also) handled. Note that above, the argument is flagged as
				 * ARG_IGNORED.
				 */
			} else {
				(*(*[127]int8)(__ccgo_ptr(bp + 32)))[argpos] = int8(ARG_DONE) /* flag argument as "present" */
				lvalue = hier14(tls, bp)
				switch int32((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fident) {
				case 0:
					error1(tls, int32(88), 0) /* argument count mismatch */
				case int32(iVARARGS):
					/* always pass by reference */
					if int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iVARIABLE) || int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iREFERENCE) {
						if v1 = (*(*value)(__ccgo_ptr(bp))).Fsym != libc.UintptrFromInt32(0); !v1 {
							libc.X__assert_fail(tls, __ccgo_ts+11037, __ccgo_ts+9979, int32(2003), uintptr(unsafe.Pointer(&__func__100)))
						}
						_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
						if int32((*symbol)(unsafe.Pointer((*(*value)(__ccgo_ptr(bp))).Fsym)).Fusage)&int32(uCONST2) != 0 && int32((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fusage)&int32(uCONST2) == 0 {
							/* treat a "const" variable passed to a function with a non-const
							 * "variable argument flist" as a constant here */
							if v1 = lvalue != 0; !v1 {
								libc.X__assert_fail(tls, __ccgo_ts+11052, __ccgo_ts+9979, int32(2007), uintptr(unsafe.Pointer(&__func__100)))
							}
							_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
							rvalue(tls, bp)  /* get value in PRI */
							setheap_pri(tls) /* address of the value on the heap in PRI */
							heapalloc = heapalloc + 1
							nest_stkusage = nest_stkusage + 1
						} else {
							if lvalue != 0 {
								address(tls, (*(*value)(__ccgo_ptr(bp))).Fsym, int32(sPRI))
							} else {
								setheap_pri(tls) /* address of the value on the heap in PRI */
								heapalloc = heapalloc + 1
								nest_stkusage = nest_stkusage + 1
							}
						} /* if */
					} else {
						if int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iCONSTEXPR) || int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iEXPRESSION) || int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iARRAYCHAR) {
							/* fetch value if needed */
							if int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iARRAYCHAR) {
								rvalue(tls, bp)
							}
							/* allocate a cell on the heap and store the
							 * value (already in PRI) there */
							setheap_pri(tls) /* address of the value on the heap in PRI */
							heapalloc = heapalloc + 1
							nest_stkusage = nest_stkusage + 1
						}
					} /* if */
					/* ??? handle const array passed by reference */
					/* otherwise, the address is already in PRI */
					if (*(*value)(__ccgo_ptr(bp))).Fsym != libc.UintptrFromInt32(0) {
						markusage(tls, (*(*value)(__ccgo_ptr(bp))).Fsym, int32(uWRITTEN))
					}
					if !(checktag(tls, (*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Ftags, (*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fnumtags, (*(*value)(__ccgo_ptr(bp))).Ftag) != 0) {
						error1(tls, int32(213), 0)
					}
					if (*(*value)(__ccgo_ptr(bp))).Ftag != 0 {
						append_constval(tls, bp+240, arg+uintptr(argidx)*160, (*(*value)(__ccgo_ptr(bp))).Ftag, 0)
					}
				case int32(iVARIABLE):
					if int32((*(*value)(__ccgo_ptr(bp))).Fident) == iLABEL || int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iFUNCTN) || int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iREFFUNC) || int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iARRAY) || int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iREFARRAY) {
						error1(tls, int32(35), libc.VaList(bp+344, argidx+int32(1)))
					} /* argument type mismatch */
					if lvalue != 0 {
						rvalue(tls, bp)
					} /* get value (direct or indirect) */
					/* otherwise, the expression result is already in PRI */
					if v1 = (*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fnumtags > 0; !v1 {
						libc.X__assert_fail(tls, __ccgo_ts+11059, __ccgo_ts+9979, int32(2047), uintptr(unsafe.Pointer(&__func__100)))
					}
					_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
					check_userop__ccgo_gp(tls, libc.UintptrFromInt32(0), (*(*value)(__ccgo_ptr(bp))).Ftag, *(*int32)(__ccgo_ptr((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Ftags)), int32(2), libc.UintptrFromInt32(0), __ccgo_ptr(bp+12))
					if !(checktag(tls, (*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Ftags, (*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fnumtags, (*(*value)(__ccgo_ptr(bp))).Ftag) != 0) {
						error1(tls, int32(213), 0)
					}
					if (*(*value)(__ccgo_ptr(bp))).Ftag != 0 {
						append_constval(tls, bp+240, arg+uintptr(argidx)*160, (*(*value)(__ccgo_ptr(bp))).Ftag, 0)
					}
					argidx = argidx + 1 /* argument done */
				case int32(iREFERENCE):
					if !(lvalue != 0) || int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iARRAYCHAR) {
						error1(tls, int32(35), libc.VaList(bp+344, argidx+int32(1)))
					} /* argument type mismatch */
					if (*(*value)(__ccgo_ptr(bp))).Fsym != libc.UintptrFromInt32(0) && int32((*symbol)(unsafe.Pointer((*(*value)(__ccgo_ptr(bp))).Fsym)).Fusage)&int32(uCONST2) != 0 && int32((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fusage)&int32(uCONST2) == 0 {
						error1(tls, int32(35), libc.VaList(bp+344, argidx+int32(1)))
					} /* argument type mismatch */
					if int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iVARIABLE) || int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iREFERENCE) {
						if lvalue != 0 {
							if v1 = (*(*value)(__ccgo_ptr(bp))).Fsym != libc.UintptrFromInt32(0); !v1 {
								libc.X__assert_fail(tls, __ccgo_ts+11037, __ccgo_ts+9979, int32(2062), uintptr(unsafe.Pointer(&__func__100)))
							}
							_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
							address(tls, (*(*value)(__ccgo_ptr(bp))).Fsym, int32(sPRI))
						} else {
							setheap_pri(tls) /* address of the value on the heap in PRI */
							heapalloc = heapalloc + 1
							nest_stkusage = nest_stkusage + 1
						} /* if */
					} /* if */
					/* otherwise, the address is already in PRI */
					if !(checktag(tls, (*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Ftags, (*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fnumtags, (*(*value)(__ccgo_ptr(bp))).Ftag) != 0) {
						error1(tls, int32(213), 0)
					}
					if (*(*value)(__ccgo_ptr(bp))).Ftag != 0 {
						append_constval(tls, bp+240, arg+uintptr(argidx)*160, (*(*value)(__ccgo_ptr(bp))).Ftag, 0)
					}
					argidx = argidx + 1 /* argument done */
					if (*(*value)(__ccgo_ptr(bp))).Fsym != libc.UintptrFromInt32(0) {
						markusage(tls, (*(*value)(__ccgo_ptr(bp))).Fsym, int32(uWRITTEN))
					}
				case int32(iREFARRAY):
					if int32((*(*value)(__ccgo_ptr(bp))).Fident) != int32(iARRAY) && int32((*(*value)(__ccgo_ptr(bp))).Fident) != int32(iREFARRAY) && int32((*(*value)(__ccgo_ptr(bp))).Fident) != int32(iARRAYCELL) {
						error1(tls, int32(35), libc.VaList(bp+344, argidx+int32(1))) /* argument type mismatch */
						break
					} /* if */
					if (*(*value)(__ccgo_ptr(bp))).Fsym != libc.UintptrFromInt32(0) && int32((*symbol)(unsafe.Pointer((*(*value)(__ccgo_ptr(bp))).Fsym)).Fusage)&int32(uCONST2) != 0 && int32((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fusage)&int32(uCONST2) == 0 {
						error1(tls, int32(35), libc.VaList(bp+344, argidx+int32(1)))
					} /* argument type mismatch */
					/* Verify that the dimensions match with those in arg[argidx].
					 * A literal array always has a single dimension.
					 * An iARRAYCELL parameter is also assumed to have a single dimension,
					 * but its size may be >1 in case of an enumeration pseudo-array.
					 */
					if (*(*value)(__ccgo_ptr(bp))).Fsym == libc.UintptrFromInt32(0) || int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iARRAYCELL) {
						if (*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fnumdim != int32(1) {
							error1(tls, int32(48), 0) /* array dimensions must match */
						} else {
							if *(*int32)(__ccgo_ptr(arg + uintptr(argidx)*160 + 84)) != 0 {
								if v1 = *(*int32)(__ccgo_ptr(arg + uintptr(argidx)*160 + 84)) > 0; !v1 {
									libc.X__assert_fail(tls, __ccgo_ts+11081, __ccgo_ts+9979, int32(2097), uintptr(unsafe.Pointer(&__func__100)))
								}
								_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
								if int32((*(*value)(__ccgo_ptr(bp))).Fident) == int32(iARRAYCELL) {
									if (*(*value)(__ccgo_ptr(bp))).Fconstval == 0 || *(*int32)(__ccgo_ptr(arg + uintptr(argidx)*160 + 84)) != (*(*value)(__ccgo_ptr(bp))).Fconstval {
										error1(tls, int32(47), 0)
									} /* array sizes must match */
								} else {
									if v1 = (*(*value)(__ccgo_ptr(bp))).Fconstval != 0; !v1 {
										libc.X__assert_fail(tls, __ccgo_ts+11102, __ccgo_ts+9979, int32(2102), uintptr(unsafe.Pointer(&__func__100)))
									}
									_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* literal array must have a size */
									/* A literal array must have exactly the same size as the
									 * function argument; a literal string may be smaller than
									 * the function argument.
									 */
									if (*(*value)(__ccgo_ptr(bp))).Fconstval > 0 && *(*int32)(__ccgo_ptr(arg + uintptr(argidx)*160 + 84)) != (*(*value)(__ccgo_ptr(bp))).Fconstval || (*(*value)(__ccgo_ptr(bp))).Fconstval < 0 && *(*int32)(__ccgo_ptr(arg + uintptr(argidx)*160 + 84)) < -(*(*value)(__ccgo_ptr(bp))).Fconstval {
										error1(tls, int32(47), 0)
									} /* array sizes must match */
								} /* if */
							}
						} /* if */
						if int32((*(*value)(__ccgo_ptr(bp))).Fident) != int32(iARRAYCELL) || (*(*value)(__ccgo_ptr(bp))).Fconstval > 0 {
							/* save array size, for default values with uSIZEOF flag */
							array_sz = (*(*value)(__ccgo_ptr(bp))).Fconstval
							if v1 = array_sz != 0; !v1 {
								libc.X__assert_fail(tls, __ccgo_ts+11119, __ccgo_ts+9979, int32(2115), uintptr(unsafe.Pointer(&__func__100)))
							}
							_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* literal array must have a size */
							if array_sz < 0 {
								array_sz = -array_sz
							}
							append_constval(tls, bp+160, arg+uintptr(argidx)*160, array_sz, 0)
						} /* if */
					} else {
						sym1 = (*(*value)(__ccgo_ptr(bp))).Fsym
						level = 0
						if v1 = sym1 != libc.UintptrFromInt32(0); !v1 {
							libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+9979, int32(2123), uintptr(unsafe.Pointer(&__func__100)))
						}
						_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
						if int32((*(*struct {
							Flength cell
							Flevel  int16
						})(unsafe.Pointer(sym1 + 120))).Flevel)+int32(1) != (*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fnumdim {
							error1(tls, int32(48), 0)
						} /* array dimensions must match */
						/* the lengths for all dimensions must match, unless the dimension
						 * length was defined at zero (which means "undefined")
						 */
						for int32((*(*struct {
							Flength cell
							Flevel  int16
						})(unsafe.Pointer(sym1 + 120))).Flevel) > 0 {
							if v1 = int32(level) < int32(sDIMEN_MAX); !v1 {
								libc.X__assert_fail(tls, __ccgo_ts+11131, __ccgo_ts+9979, int32(2130), uintptr(unsafe.Pointer(&__func__100)))
							}
							_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
							if *(*int32)(__ccgo_ptr(arg + uintptr(argidx)*160 + 84 + uintptr(level)*4)) != 0 && (*(*struct {
								Flength cell
								Flevel  int16
							})(unsafe.Pointer(sym1 + 120))).Flength != *(*int32)(__ccgo_ptr(arg + uintptr(argidx)*160 + 84 + uintptr(level)*4)) {
								error1(tls, int32(47), 0)
							} else {
								if !(matchtag(tls, *(*int32)(__ccgo_ptr(arg + uintptr(argidx)*160 + 100 + uintptr(level)*4)), *(*int32)(unsafe.Pointer(&(*symbol)(unsafe.Pointer(sym1)).Fx)), int32(TRUE)) != 0) {
									error1(tls, int32(229), libc.VaList(bp+344, sym1+16))
								}
							} /* index tag mismatch */
							append_constval(tls, bp+160, arg+uintptr(argidx)*160, (*(*struct {
								Flength cell
								Flevel  int16
							})(unsafe.Pointer(sym1 + 120))).Flength, level)
							sym1 = finddepend(tls, sym1)
							if v1 = sym1 != libc.UintptrFromInt32(0); !v1 {
								libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+9979, int32(2137), uintptr(unsafe.Pointer(&__func__100)))
							}
							_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
							level = level + 1
						} /* if */
						/* the last dimension is checked too, again, unless it is zero */
						if v1 = int32(level) < int32(sDIMEN_MAX); !v1 {
							libc.X__assert_fail(tls, __ccgo_ts+11131, __ccgo_ts+9979, int32(2141), uintptr(unsafe.Pointer(&__func__100)))
						}
						_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
						if v1 = sym1 != libc.UintptrFromInt32(0); !v1 {
							libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+9979, int32(2142), uintptr(unsafe.Pointer(&__func__100)))
						}
						_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
						if *(*int32)(__ccgo_ptr(arg + uintptr(argidx)*160 + 84 + uintptr(level)*4)) != 0 && (*(*struct {
							Flength cell
							Flevel  int16
						})(unsafe.Pointer(sym1 + 120))).Flength != *(*int32)(__ccgo_ptr(arg + uintptr(argidx)*160 + 84 + uintptr(level)*4)) {
							error1(tls, int32(47), 0)
						} else {
							if !(matchtag(tls, *(*int32)(__ccgo_ptr(arg + uintptr(argidx)*160 + 100 + uintptr(level)*4)), *(*int32)(unsafe.Pointer(&(*symbol)(unsafe.Pointer(sym1)).Fx)), int32(TRUE)) != 0) {
								error1(tls, int32(229), libc.VaList(bp+344, sym1+16))
							}
						} /* index tag mismatch */
						append_constval(tls, bp+160, arg+uintptr(argidx)*160, (*(*struct {
							Flength cell
							Flevel  int16
						})(unsafe.Pointer(sym1 + 120))).Flength, level)
					} /* if */
					/* address already in PRI */
					if !(checktag(tls, (*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Ftags, (*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fnumtags, (*(*value)(__ccgo_ptr(bp))).Ftag) != 0) {
						error1(tls, int32(213), 0)
					}
					if (*(*value)(__ccgo_ptr(bp))).Ftag != 0 {
						append_constval(tls, bp+240, arg+uintptr(argidx)*160, (*(*value)(__ccgo_ptr(bp))).Ftag, 0)
					}
					// ??? set uWRITTEN?
					argidx = argidx + 1 /* argument done */
					break
				} /* switch */
				pushreg(tls, int32(sPRI))                                /* store the function argument on the stack */
				markexpr(tls, int32(sPARM), libc.UintptrFromInt32(0), 0) /* mark the end of a sub-expression */
				nest_stkusage = nest_stkusage + 1
			} /* if */
			if v1 = int32((*(*[127]int8)(__ccgo_ptr(bp + 32)))[argpos]) != int32(ARG_UNHANDLED); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+11148, __ccgo_ts+9979, int32(2162), uintptr(unsafe.Pointer(&__func__100)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			nargs = nargs + 1
			if matchparanthesis != 0 {
				close1 = matchtoken(tls, int32(')'))
				if !(close1 != 0) { /* if not paranthese... */
					if !(needtoken(tls, int32(',')) != 0) { /* ...should be comma... */
						break
					}
				} /* ...but abort loop if neither */
			} else {
				close1 = libc.BoolInt32(!(matchtoken(tls, int32(',')) != 0))
				if close1 != 0 { /* if not comma... */
					if needtoken(tls, int32(tTERM)) == int32(1) { /* ...must be end of statement */
						lexpush(tls)
					} /* push again, because end of statement is analised later */
				} /* if */
			} /* if */
		} /* do */
	} /* if */
	/* check remaining function arguments (they may have default values) */
	argidx = 0
	for {
		if !(int32((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fident) != 0 && int32((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fident) != int32(iVARARGS)) {
			break
		}
		if int32((*(*[127]int8)(__ccgo_ptr(bp + 32)))[argidx]) == int32(ARG_DONE) {
			goto _21
		} /* already seen and handled this argument */
		/* in this first stage, we also skip the arguments with uSIZEOF and uTAGOF;
		 * these are handled last
		 */
		if libc.Int32FromUint8((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fhasdefault)&int32(uSIZEOF) != 0 || libc.Int32FromUint8((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fhasdefault)&int32(uTAGOF) != 0 {
			if v1 = int32((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fident) == int32(iVARIABLE); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+11179, __ccgo_ts+9979, int32(2186), uintptr(unsafe.Pointer(&__func__100)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			goto _21
		} /* if */
		stgmark(tls, int8(libc.Int32FromInt32(sEXPRSTART2)+argidx)) /* mark beginning of new expression in stage */
		if (*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fhasdefault != 0 {
			if int32((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fident) == int32(iREFARRAY) {
				setdefarray(tls, *(*uintptr)(unsafe.Pointer(arg + uintptr(argidx)*160 + 128)), *(*int32)(unsafe.Pointer(arg + uintptr(argidx)*160 + 128 + 8)), *(*int32)(unsafe.Pointer(arg + uintptr(argidx)*160 + 128 + 12)), arg+uintptr(argidx)*160+128+16, libc.BoolInt32(int32((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fusage)&int32(uCONST2) != 0))
				if *(*uintptr)(unsafe.Pointer(arg + uintptr(argidx)*160 + 128)) != libc.UintptrFromInt32(0) {
					if int32((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fusage)&int32(uCONST2) == 0 {
						heapalloc = heapalloc + *(*int32)(unsafe.Pointer(arg + uintptr(argidx)*160 + 128 + 12))
						nest_stkusage = nest_stkusage + int64(*(*int32)(unsafe.Pointer(arg + uintptr(argidx)*160 + 128 + 12)))
					} /* if */
					/* keep the lengths of all dimensions of a multi-dimensional default array */
					if v1 = (*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fnumdim > 0; !v1 {
						libc.X__assert_fail(tls, __ccgo_ts+11208, __ccgo_ts+9979, int32(2204), uintptr(unsafe.Pointer(&__func__100)))
					}
					_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
					if (*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fnumdim == int32(1) {
						append_constval(tls, bp+160, arg+uintptr(argidx)*160, *(*int32)(unsafe.Pointer(arg + uintptr(argidx)*160 + 128 + 12)), 0)
					} else {
						level1 = 0
						for {
							if !(int32(level1) < (*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fnumdim) {
								break
							}
							if v1 = int32(level1) < int32(sDIMEN_MAX); !v1 {
								libc.X__assert_fail(tls, __ccgo_ts+11131, __ccgo_ts+9979, int32(2209), uintptr(unsafe.Pointer(&__func__100)))
							}
							_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
							append_constval(tls, bp+160, arg+uintptr(argidx)*160, *(*int32)(__ccgo_ptr(arg + uintptr(argidx)*160 + 84 + uintptr(level1)*4)), level1)
							goto _24
						_24:
							;
							level1 = level1 + 1
						} /* for */
					} /* if */
				}
			} else {
				if int32((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fident) == int32(iREFERENCE) {
					setheap(tls, *(*cell)(unsafe.Pointer(arg + uintptr(argidx)*160 + 128)))
					/* address of the value on the heap in PRI */
					heapalloc = heapalloc + 1
					nest_stkusage = nest_stkusage + 1
				} else {
					dummytag = *(*int32)(__ccgo_ptr((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Ftags))
					ldconst(tls, *(*cell)(unsafe.Pointer(arg + uintptr(argidx)*160 + 128)), int32(sPRI))
					if v1 = (*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fnumtags > 0; !v1 {
						libc.X__assert_fail(tls, __ccgo_ts+11059, __ccgo_ts+9979, int32(2222), uintptr(unsafe.Pointer(&__func__100)))
					}
					_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
					check_userop__ccgo_gp(tls, libc.UintptrFromInt32(0), (*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fdefvalue_tag, *(*int32)(__ccgo_ptr((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Ftags)), int32(2), libc.UintptrFromInt32(0), unsafe.Pointer(&dummytag))
					if v1 = dummytag == *(*int32)(__ccgo_ptr((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Ftags)); !v1 {
						libc.X__assert_fail(tls, __ccgo_ts+11229, __ccgo_ts+9979, int32(2224), uintptr(unsafe.Pointer(&__func__100)))
					}
					_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				}
			} /* if */
			pushreg(tls, int32(sPRI))                                /* store the function argument on the stack */
			markexpr(tls, int32(sPARM), libc.UintptrFromInt32(0), 0) /* mark the end of a sub-expression */
			nest_stkusage = nest_stkusage + 1
		} else {
			error1(tls, int32(88), libc.VaList(bp+344, argidx)) /* argument count mismatch */
		} /* if */
		if int32((*(*[127]int8)(__ccgo_ptr(bp + 32)))[argidx]) == int32(ARG_UNHANDLED) {
			nargs = nargs + 1
		}
		(*(*[127]int8)(__ccgo_ptr(bp + 32)))[argidx] = int8(ARG_DONE)
		goto _21
	_21:
		;
		argidx = argidx + 1
	} /* for */
	/* now a second loop to catch the arguments with default values that are
	 * the "sizeof" or "tagof" of other arguments
	 */
	argidx = 0
	for {
		if !(int32((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fident) != 0 && int32((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fident) != int32(iVARARGS)) {
			break
		}
		if int32((*(*[127]int8)(__ccgo_ptr(bp + 32)))[argidx]) == int32(ARG_DONE) {
			goto _28
		} /* already seen and handled this argument */
		stgmark(tls, int8(libc.Int32FromInt32(sEXPRSTART2)+argidx)) /* mark beginning of new expression in stage */
		if v1 = int32((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fident) == int32(iVARIABLE); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+11179, __ccgo_ts+9979, int32(2245), uintptr(unsafe.Pointer(&__func__100)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* if "sizeof", must be single cell */
		/* if unseen, must be "sizeof" or "tagof" */
		if v1 = libc.Int32FromUint8((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fhasdefault)&int32(uSIZEOF) != 0 || libc.Int32FromUint8((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fhasdefault)&int32(uTAGOF) != 0; !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+11259, __ccgo_ts+9979, int32(2247), uintptr(unsafe.Pointer(&__func__100)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if libc.Int32FromUint8((*(*arginfo)(__ccgo_ptr(arg + uintptr(argidx)*160))).Fhasdefault)&int32(uSIZEOF) != 0 {
			/* find the argument; if it isn't found, the argument's default value
			 * was a "sizeof" of a non-array (a warning for this was already given
			 * when declaring the function)
			 */
			asz = find_constval(tls, bp+160, *(*uintptr)(unsafe.Pointer(arg + uintptr(argidx)*160 + 128)), *(*int16)(unsafe.Pointer(arg + uintptr(argidx)*160 + 128 + 8)))
			if asz != libc.UintptrFromInt32(0) {
				array_sz1 = (*constvalue)(unsafe.Pointer(asz)).Fvalue
				if array_sz1 == 0 {
					error1(tls, int32(224), libc.VaList(bp+344, arg+uintptr(argidx)*160))
				} /* indeterminate array size in "sizeof" expression */
			} else {
				array_sz1 = int32(1)
			} /* if */
		} else {
			asz = find_constval(tls, bp+240, *(*uintptr)(unsafe.Pointer(arg + uintptr(argidx)*160 + 128)), *(*int16)(unsafe.Pointer(arg + uintptr(argidx)*160 + 128 + 8)))
			if asz != libc.UintptrFromInt32(0) {
				exporttag(tls, (*constvalue)(unsafe.Pointer(asz)).Fvalue)
				array_sz1 = libc.Int32FromUint64(libc.Uint64FromInt32((*constvalue)(unsafe.Pointer(asz)).Fvalue) | uint64(0x80000000)) /* must be set, because it just was exported */
			} else {
				array_sz1 = 0
			} /* if */
		} /* if */
		ldconst(tls, array_sz1, int32(sPRI))
		pushreg(tls, int32(sPRI)) /* store the function argument on the stack */
		markexpr(tls, int32(sPARM), libc.UintptrFromInt32(0), 0)
		nest_stkusage = nest_stkusage + 1
		if int32((*(*[127]int8)(__ccgo_ptr(bp + 32)))[argidx]) == int32(ARG_UNHANDLED) {
			nargs = nargs + 1
		}
		(*(*[127]int8)(__ccgo_ptr(bp + 32)))[argidx] = int8(ARG_DONE)
		goto _28
	_28:
		;
		argidx = argidx + 1
	} /* for */
	stgmark(tls, int8(sENDREORDER2)) /* mark end of reversed evaluation */
	pushval(tls, libc.Int32FromUint64(libc.Uint64FromInt32(nargs)*uint64(4)))
	nest_stkusage = nest_stkusage + 1
	ffcall(tls, sym, libc.UintptrFromInt32(0), nargs)
	if sc_status != int32(statSKIP) {
		markusage(tls, sym, int32(uREAD))
	} /* do not mark as "used" when this call itself is skipped */
	if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uNATIVE) != 0 && *(*uintptr)(unsafe.Pointer(sym + 112)) != libc.UintptrFromInt32(0) {
		*(*cell)(__ccgo_ptr(*(*uintptr)(unsafe.Pointer(sym + 112)) + 72)) += int32(1)
	} /* increment "usage count" of the library */
	modheap(tls, libc.Int32FromUint64(libc.Uint64FromInt32(-heapalloc)*uint64(4)))
	if symret != libc.UintptrFromInt32(0) {
		popreg(tls, int32(sPRI))
	} /* pop hidden parameter as function result */
	sideeffect = int32(TRUE) /* assume functions carry out a side-effect */
	sc_allowproccall = FALSE
	delete_consttable(tls, bp+160) /* clear list of array sizes */
	delete_consttable(tls, bp+240) /* clear list of parameter tags */
	/* maintain max. amount of memory used */
	totalsize = int64(declared + decl_heap + int32(1)) /* local variables & return value size,
	 * +1 for PROC opcode */
	if int32((*value)(unsafe.Pointer(lval_result)).Fident) == int32(iREFARRAY) {
		totalsize = totalsize + 1
	} /* add hidden parameter (on the stack) */
	if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uNATIVE) == 0 {
		totalsize = totalsize + 1
	} /* add "call" opcode */
	totalsize = totalsize + nest_stkusage
	if !(curfunc != 0) { /* if we got here, the function is invalid! */
		return
	}
	if *(*int64)(unsafe.Pointer(curfunc + 112)) < totalsize {
		*(*int64)(unsafe.Pointer(curfunc + 112)) = totalsize
	}
	nest_stkusage = nest_stkusage - int64(nargs+heapalloc+int32(1)) /* stack/heap space, +1 for argcount param */
	/* if there is a syntax error in the script, the stack calculation is
	 * probably incorrect; but we may not allow it to drop below zero
	 */
	if nest_stkusage < 0 {
		nest_stkusage = 0
	}
	/* scrap any arrays left on the heap, with the exception of the array that
	 * this function has as a result (in other words, scrap all arrays on the
	 * heap that caused by expressions in the function arguments)
	 */
	if v1 = decl_heap >= locheap; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+10304, __ccgo_ts+9979, int32(2322), uintptr(unsafe.Pointer(&__func__100)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	modheap(tls, libc.Int32FromUint64(libc.Uint64FromInt32(locheap-decl_heap)*uint64(4))) /* remove heap space, so negative delta */
	decl_heap = locheap
	nesting = nesting - 1
}

var __func__100 = [13]int8{'c', 'a', 'l', 'l', 'f', 'u', 'n', 'c', 't', 'i', 'o', 'n'}

var nest_stkusage int64

var nesting int32 /* index in the output stream (argpos==nargs if positional parameters) */

// C documentation
//
//	/*  dbltest
//	 *
//	 *  Returns a non-zero value if lval1 an array and lval2 is not an array and
//	 *  the operation is addition or subtraction.
//	 *
//	 *  Returns the "shift" count (1 for 16-bit, 2 for 32-bit) to align a cell
//	 *  to an array offset.
//	 */
func dbltest(tls *libc.TLS, __ccgo_fp_oper uintptr, lval1 uintptr, lval2 uintptr) (r int32) {
	if __ccgo_fp_oper != __ccgo_fp(ob_add) && __ccgo_fp_oper != __ccgo_fp(ob_sub) {
		return 0
	}
	if int32((*value)(unsafe.Pointer(lval1)).Fident) != int32(iARRAY) {
		return 0
	}
	if int32((*value)(unsafe.Pointer(lval2)).Fident) == int32(iARRAY) {
		return 0
	}
	return libc.Int32FromUint64(libc.Uint64FromInt64(4) / libc.Uint64FromInt32(2)) /* 1 for 16-bit, 2 for 32-bit */
}

// C documentation
//
//	/*  commutative
//	 *
//	 *  Test whether an operator is commutative, i.e. x oper y == y oper x.
//	 *  Commutative operators are: +  (addition)
//	 *                             *  (multiplication)
//	 *                             == (equality)
//	 *                             != (inequality)
//	 *                             &  (bitwise and)
//	 *                             ^  (bitwise xor)
//	 *                             |  (bitwise or)
//	 *
//	 *  If in an expression, code for the left operand has been generated and
//	 *  the right operand is a constant and the operator is commutative, the
//	 *  precautionary "push" of the primary register is scrapped and the constant
//	 *  is read into the secondary register immediately.
//	 */
func commutative(tls *libc.TLS, __ccgo_fp_oper uintptr) (r int32) {
	return libc.BoolInt32(__ccgo_fp_oper == __ccgo_fp(ob_add) || __ccgo_fp_oper == __ccgo_fp(os_mult) || __ccgo_fp_oper == __ccgo_fp(ob_eq) || __ccgo_fp_oper == __ccgo_fp(ob_ne) || __ccgo_fp_oper == __ccgo_fp(ob_and) || __ccgo_fp_oper == __ccgo_fp(ob_xor) || __ccgo_fp_oper == __ccgo_fp(ob_or))
}

// C documentation
//
//	/*  constant
//	 *
//	 *  Generates code to fetch a number, a literal character (which is returned
//	 *  by lex() as a number as well) or a literal string (lex() stores the
//	 *  strings in the literal queue). If the operand was a number, it is stored
//	 *  in lval->constval.
//	 *
//	 *  The function returns 1 if the token was a constant or a string, 0
//	 *  otherwise.
//	 */
func constant(tls *libc.TLS, lval uintptr) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var ident, lasttag, tag, tok int32
	var item cell
	var sym, v1 uintptr
	var v2 bool
	var _ /* cidx at bp+8 */ cell
	var _ /* index at bp+0 */ int32
	var _ /* st at bp+16 */ uintptr
	var _ /* val at bp+4 */ cell
	_, _, _, _, _, _, _, _ = ident, item, lasttag, sym, tag, tok, v1, v2
	tok = lex(tls, bp+4, bp+16)
	if v2 = tok == int32(tSYMBOL); v2 {
		v1 = findconst(tls, *(*uintptr)(__ccgo_ptr(bp + 16)))
		sym = v1
	}
	if v2 && v1 != uintptr(0) {
		(*value)(unsafe.Pointer(lval)).Fconstval = (*symbol)(unsafe.Pointer(sym)).Faddr
		ldconst(tls, (*value)(unsafe.Pointer(lval)).Fconstval, int32(sPRI))
		(*value)(unsafe.Pointer(lval)).Fident = int8(iCONSTEXPR)
		(*value)(unsafe.Pointer(lval)).Ftag = (*symbol)(unsafe.Pointer(sym)).Ftag
		(*value)(unsafe.Pointer(lval)).Fsym = sym
		markusage(tls, sym, int32(uREAD))
	} else {
		if tok == int32(tNUMBER) {
			(*value)(unsafe.Pointer(lval)).Fconstval = *(*cell)(__ccgo_ptr(bp + 4))
			ldconst(tls, (*value)(unsafe.Pointer(lval)).Fconstval, int32(sPRI))
			(*value)(unsafe.Pointer(lval)).Fident = int8(iCONSTEXPR)
		} else {
			if tok == int32(tRATIONAL) {
				(*value)(unsafe.Pointer(lval)).Fconstval = *(*cell)(__ccgo_ptr(bp + 4))
				ldconst(tls, (*value)(unsafe.Pointer(lval)).Fconstval, int32(sPRI))
				(*value)(unsafe.Pointer(lval)).Fident = int8(iCONSTEXPR)
				(*value)(unsafe.Pointer(lval)).Ftag = sc_rationaltag
			} else {
				if tok == int32(tSTRING) {
					/* lex() stores starting index of string in the literal table in 'val' */
					ldconst(tls, libc.Int32FromUint64(libc.Uint64FromInt32(*(*cell)(__ccgo_ptr(bp + 4))+glb_declared)*uint64(4)), int32(sPRI))
					(*value)(unsafe.Pointer(lval)).Fident = int8(iARRAY)                             /* pretend this is a global array */
					(*value)(unsafe.Pointer(lval)).Fconstval = *(*cell)(__ccgo_ptr(bp + 4)) - litidx /* constval == the negative value of the
					 * size of the literal array; using a negative
					 * value distinguishes between literal arrays
					 * and literal strings (this was done for
					 * array assignment). */
				} else {
					if tok == int32('{') {
						lasttag = -int32(1)
						*(*cell)(__ccgo_ptr(bp + 4)) = litidx
						for cond := true; cond; cond = matchtoken(tls, int32(',')) != 0 {
							/* cannot call constexpr() here, because "staging" is already turned
							 * on at this point */
							if v2 = staging != 0; !v2 {
								libc.X__assert_fail(tls, __ccgo_ts+3444, __ccgo_ts+9979, int32(2419), uintptr(unsafe.Pointer(&__func__101)))
							}
							_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
							stgget(tls, bp, bp+8) /* mark position in code generator */
							ident = expression__ccgo_gp(tls, unsafe.Pointer(&item), unsafe.Pointer(&tag), libc.UintptrFromInt32(0), FALSE)
							stgdel(tls, *(*int32)(__ccgo_ptr(bp)), *(*cell)(__ccgo_ptr(bp + 8))) /* scratch generated code */
							if ident != int32(iCONSTEXPR) {
								error1(tls, int32(8), 0)
							} /* must be constant expression */
							if lasttag < 0 {
								lasttag = tag
							} else {
								if !(matchtag(tls, lasttag, tag, FALSE) != 0) {
									error1(tls, int32(213), 0)
								}
							} /* tagname mismatch */
							litadd(tls, item) /* store expression result in literal table */
						}
						if !(needtoken(tls, int32('}')) != 0) {
							lexclr(tls, FALSE)
						}
						ldconst(tls, libc.Int32FromUint64(libc.Uint64FromInt32(*(*cell)(__ccgo_ptr(bp + 4))+glb_declared)*uint64(4)), int32(sPRI))
						(*value)(unsafe.Pointer(lval)).Fident = int8(iARRAY)                             /* pretend this is a global array */
						(*value)(unsafe.Pointer(lval)).Fconstval = litidx - *(*cell)(__ccgo_ptr(bp + 4)) /* constval == the size of the literal array */
					} else {
						return FALSE /* no, it cannot be interpreted as a constant */
					}
				}
			}
		}
	} /* if */
	return int32(TRUE) /* yes, it was a constant value */
}

var __func__101 = [9]int8{'c', 'o', 'n', 's', 't', 'a', 'n', 't'}

const FIXEDTAG3 = "0x40000000Lu"
const PREPROC_TERM2 = '\x7f'
const PUBLICTAG3 = "0x80000000Lu"
const flgDEPRECATED3 = 0x01
const sENDREORDER3 = 0x02
const sEXPRSTART3 = 0x80
const sSTARTREORDER3 = 0x01
const uCONST3 = 0x08
const uDEFINE1 = 0x01
const uMISSING2 = 0x80
const uPROTOTYPED1 = 0x08
const uRETVALUE3 = 0x04
const uSIZEOF1 = 0x80
const uTAGOF1 = 0x40

// C documentation
//
//	/* When a subroutine returns to address 0, the AMX must halt. In earlier
//	 * releases, the RET and RETN opcodes checked for the special case 0 address.
//	 * Today, the compiler simply generates a HALT instruction at address 0. So
//	 * a subroutine can savely return to 0, and then encounter a HALT.
//	 */
func writeleader(tls *libc.TLS, root uintptr) {
	bp := tls.Alloc(96)
	defer tls.Free(96)
	var fsa, state, stlist, sym uintptr
	var fsa_id, lbl_nostate, lbl_table, listid, statecount int32
	var v1 bool
	var _ /* lbl_default at bp+0 */ [64]int8
	_, _, _, _, _, _, _, _, _, _ = fsa, fsa_id, lbl_nostate, lbl_table, listid, state, statecount, stlist, sym, v1
	if v1 = code_idx == 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+11337, __ccgo_ts+11349, int32(46), uintptr(unsafe.Pointer(&__func__102)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	begcseg(tls)
	stgwrite(tls, __ccgo_ts+11355)
	stgwrite(tls, __ccgo_ts+11376)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))) /* calculate code length */
	/* check whether there are any functions that have states */
	sym = (*symbol)(unsafe.Pointer(root)).Fnext
	for {
		if !(sym != libc.UintptrFromInt32(0)) {
			break
		}
		if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN) && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uREAD) != 0 && (*symbol)(unsafe.Pointer(sym)).Fstates != libc.UintptrFromInt32(0) {
			break
		}
		goto _2
	_2:
		;
		sym = (*symbol)(unsafe.Pointer(sym)).Fnext
	}
	if sym == libc.UintptrFromInt32(0) {
		return
	} /* no function has states, nothing to do next */
	/* generate an error function that is called for an undefined state */
	stgwrite(tls, __ccgo_ts+11385)
	lbl_nostate = getlabel(tls)
	setlabel(tls, lbl_nostate)
	stgwrite(tls, __ccgo_ts+11441)
	outval(tls, int32(AMX_ERR_INVSTATE), int32(TRUE))
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))) /* calculate code length */
	/* write the "state-selectors" table with all automatons (update the
	 * automatons structure too, as we are now assigning the address to
	 * each automaton state-selector variable)
	 */
	if v1 = glb_declared == 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+11448, __ccgo_ts+11349, int32(72), uintptr(unsafe.Pointer(&__func__102)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	begdseg(tls)
	fsa = sc_automaton_tab.Fnext
	for {
		if !(fsa != libc.UintptrFromInt32(0)) {
			break
		}
		defstorage(tls)
		stgwrite(tls, __ccgo_ts+11464)
		if libc.Xstrlen(tls, fsa+8) == uint64(0) {
			stgwrite(tls, __ccgo_ts+6162)
		} else {
			stgwrite(tls, fsa+8)
		}
		stgwrite(tls, __ccgo_ts+134)
		(*constvalue)(unsafe.Pointer(fsa)).Fvalue = libc.Int32FromUint64(libc.Uint64FromInt32(glb_declared) * uint64(4))
		glb_declared = glb_declared + 1
		goto _4
	_4:
		;
		fsa = (*constvalue)(unsafe.Pointer(fsa)).Fnext
	} /* for */
	/* write stubs and jump tables for all state functions */
	begcseg(tls)
	sym = (*symbol)(unsafe.Pointer(root)).Fnext
	for {
		if !(sym != libc.UintptrFromInt32(0)) {
			break
		}
		if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN) && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uREAD) != 0 && (*symbol)(unsafe.Pointer(sym)).Fstates != libc.UintptrFromInt32(0) {
			stlist = (*constvalue)(unsafe.Pointer((*symbol)(unsafe.Pointer(sym)).Fstates)).Fnext
			if v1 = stlist != libc.UintptrFromInt32(0); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+6144, __ccgo_ts+11349, int32(91), uintptr(unsafe.Pointer(&__func__102)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* there should be at least one state item */
			listid = int32((*constvalue)(unsafe.Pointer(stlist)).Findex)
			if v1 = listid == -int32(1) || listid > 0; !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+11479, __ccgo_ts+11349, int32(93), uintptr(unsafe.Pointer(&__func__102)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if listid == -int32(1) && (*constvalue)(unsafe.Pointer(stlist)).Fnext != libc.UintptrFromInt32(0) {
				/* first index is the "fallback", take the next one (if available) */
				stlist = (*constvalue)(unsafe.Pointer(stlist)).Fnext
				listid = int32((*constvalue)(unsafe.Pointer(stlist)).Findex)
			} /* if */
			if listid == -int32(1) {
				/* first index is the fallback, there is no second... */
				libc.Xstrcpy(tls, stlist+8, __ccgo_ts+8933) /* insert dummy label number */
				/* this is an error, but we postpone adding the error message until the
				 * function definition
				 */
				goto _5
			} /* if */
			/* generate label numbers for all statelist ids */
			stlist = (*constvalue)(unsafe.Pointer((*symbol)(unsafe.Pointer(sym)).Fstates)).Fnext
			for {
				if !(stlist != libc.UintptrFromInt32(0)) {
					break
				}
				if v1 = libc.Xstrlen(tls, stlist+8) == uint64(0); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+11502, __ccgo_ts+11349, int32(109), uintptr(unsafe.Pointer(&__func__102)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				libc.Xstrcpy(tls, stlist+8, itoh(tls, libc.Uint32FromInt32(getlabel(tls))))
				goto _8
			_8:
				;
				stlist = (*constvalue)(unsafe.Pointer(stlist)).Fnext
			} /* for */
			if libc.Xstrcmp(tls, sym+16, __ccgo_ts+4692) == 0 {
				goto _5
			} /* do not generate stubs for this special function */
			(*symbol)(unsafe.Pointer(sym)).Faddr = code_idx /* fix the function address now */
			/* get automaton id for this function */
			if v1 = listid > 0; !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+11526, __ccgo_ts+11349, int32(116), uintptr(unsafe.Pointer(&__func__102)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			fsa_id = state_getfsa(tls, listid)
			if v1 = fsa_id >= 0; !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+11535, __ccgo_ts+11349, int32(118), uintptr(unsafe.Pointer(&__func__102)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* automaton 0 exists */
			fsa = automaton_findid(tls, fsa_id)
			/* count the number of states actually used; at the sane time, check
			 * whether there is a default state function
			 */
			statecount = 0
			libc.Xstrcpy(tls, bp, itoh(tls, libc.Uint32FromInt32(lbl_nostate)))
			stlist = (*constvalue)(unsafe.Pointer((*symbol)(unsafe.Pointer(sym)).Fstates)).Fnext
			for {
				if !(stlist != libc.UintptrFromInt32(0)) {
					break
				}
				if int32((*constvalue)(unsafe.Pointer(stlist)).Findex) == -int32(1) {
					if v1 = libc.Xstrlen(tls, stlist+8) < uint64(64); !v1 {
						libc.X__assert_fail(tls, __ccgo_ts+11545, __ccgo_ts+11349, int32(127), uintptr(unsafe.Pointer(&__func__102)))
					}
					_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
					libc.Xstrcpy(tls, bp, stlist+8)
				} else {
					statecount = statecount + state_count(tls, int32((*constvalue)(unsafe.Pointer(stlist)).Findex))
				} /* if */
				goto _12
			_12:
				;
				stlist = (*constvalue)(unsafe.Pointer(stlist)).Fnext
			} /* for */
			/* generate a stub entry for the functions */
			stgwrite(tls, __ccgo_ts+11585)
			outval(tls, (*constvalue)(unsafe.Pointer(fsa)).Fvalue, FALSE)
			stgwrite(tls, __ccgo_ts+11596)
			stgwrite(tls, sym+16)
			stgwrite(tls, __ccgo_ts+134)
			code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))) /* calculate code length */
			lbl_table = getlabel(tls)
			ffswitch(tls, lbl_table)
			/* generate the jump table */
			setlabel(tls, lbl_table)
			ffcase(tls, statecount, bp, int32(TRUE))
			state = sc_state_tab.Fnext
			for {
				if !(state != libc.UintptrFromInt32(0)) {
					break
				}
				if int32((*constvalue)(unsafe.Pointer(state)).Findex) == fsa_id {
					/* find the label for this list id */
					stlist = (*constvalue)(unsafe.Pointer((*symbol)(unsafe.Pointer(sym)).Fstates)).Fnext
					for {
						if !(stlist != libc.UintptrFromInt32(0)) {
							break
						}
						if int32((*constvalue)(unsafe.Pointer(stlist)).Findex) != -int32(1) && state_inlist(tls, int32((*constvalue)(unsafe.Pointer(stlist)).Findex), (*constvalue)(unsafe.Pointer(state)).Fvalue) != 0 {
							ffcase(tls, (*constvalue)(unsafe.Pointer(state)).Fvalue, stlist+8, FALSE)
							break
						} /* if */
						goto _15
					_15:
						;
						stlist = (*constvalue)(unsafe.Pointer(stlist)).Fnext
					} /* for */
					if stlist == libc.UintptrFromInt32(0) && libc.Xstrtol(tls, bp, libc.UintptrFromInt32(0), int32(16)) == int64(lbl_nostate) {
						error1(tls, int32(230), libc.VaList(bp+72, state+8, sym+16))
					} /* unimplemented state, no fallback */
				} /* if (state belongs to automaton of function) */
				goto _14
			_14:
				;
				state = (*constvalue)(unsafe.Pointer(state)).Fnext
			} /* for (state) */
			stgwrite(tls, __ccgo_ts+134)
		} /* if (is function, used & having states) */
		goto _5
	_5:
		;
		sym = (*symbol)(unsafe.Pointer(sym)).Fnext
	} /* for (sym) */
}

var __func__102 = [12]int8{'w', 'r', 'i', 't', 'e', 'l', 'e', 'a', 'd', 'e', 'r'}

// C documentation
//
//	/*  writetrailer
//	 *  Not much left of this once important function.
//	 *
//	 *  Global references: sc_stksize       (referred to only)
//	 *                     sc_dataalign     (referred to only)
//	 *                     code_idx         (altered)
//	 *                     glb_declared     (altered)
//	 */
func writetrailer(tls *libc.TLS) {
	var v1 bool
	_ = v1
	if v1 = libc.Uint64FromInt32(sc_dataalign)%(libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)) == uint64(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+11600, __ccgo_ts+11349, int32(173), uintptr(unsafe.Pointer(&__func__103)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* alignment must be a multiple of
	 * the opcode size */
	if v1 = sc_dataalign != 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+11631, __ccgo_ts+11349, int32(175), uintptr(unsafe.Pointer(&__func__103)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	/* pad code to align data segment */
	if code_idx%sc_dataalign != 0 {
		begcseg(tls)
		for code_idx%sc_dataalign != 0 {
			nooperation(tls)
		}
	} /* if */
	/* pad data segment to align the stack and the heap */
	if v1 = litidx == 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3326, __ccgo_ts+11349, int32(185), uintptr(unsafe.Pointer(&__func__103)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* literal queue should have been emptied */
	if v1 = libc.Uint64FromInt32(sc_dataalign)%uint64(4) == uint64(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+11647, __ccgo_ts+11349, int32(186), uintptr(unsafe.Pointer(&__func__103)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if libc.Uint64FromInt32(glb_declared)*uint64(4)%libc.Uint64FromInt32(sc_dataalign) != uint64(0) {
		begdseg(tls)
		defstorage(tls)
		for libc.Uint64FromInt32(glb_declared)*uint64(4)%libc.Uint64FromInt32(sc_dataalign) != uint64(0) {
			stgwrite(tls, __ccgo_ts+11680)
			glb_declared = glb_declared + 1
		} /* while */
	} /* if */
	stgwrite(tls, __ccgo_ts+11683) /* write stack size (align stack top) */
	outval(tls, sc_stksize-sc_stksize%sc_dataalign, int32(TRUE))
}

var __func__103 = [13]int8{'w', 'r', 'i', 't', 'e', 't', 'r', 'a', 'i', 'l', 'e', 'r'}

// C documentation
//
//	/*
//	 *  Start (or restart) the CODE segment.
//	 *
//	 *  In fact, the code and data segment specifiers are purely informational;
//	 *  the "DUMP" instruction itself already specifies that the following values
//	 *  should go to the data segment. All otherinstructions go to the code
//	 *  segment.
//	 *
//	 *  Global references: curseg
//	 */
func begcseg(tls *libc.TLS) {
	if curseg != int32(sIN_CSEG) {
		stgwrite(tls, __ccgo_ts+134)
		stgwrite(tls, __ccgo_ts+11693)
		outval(tls, code_idx, int32(TRUE))
		curseg = int32(sIN_CSEG)
	} /* endif */
}

// C documentation
//
//	/*
//	 *  Start (or restart) the DATA segment.
//	 *
//	 *  Global references: curseg
//	 */
func begdseg(tls *libc.TLS) {
	if curseg != int32(sIN_DSEG) {
		stgwrite(tls, __ccgo_ts+134)
		stgwrite(tls, __ccgo_ts+11701)
		outval(tls, glb_declared-litidx, int32(TRUE))
		curseg = int32(sIN_DSEG)
	} /* if */
}

func setline(tls *libc.TLS, chkbounds int32) {
	if sc_debug&int32(sSYMBOLIC) != 0 || chkbounds != 0 && sc_debug&int32(sCHKBOUNDS) != 0 {
		/* generate a "break" (start statement) opcode rather than a "line" opcode
		 * because earlier versions of Small/Pawn have an incompatible version of the
		 * line opcode
		 */
		stgwrite(tls, __ccgo_ts+11709)
		outval(tls, code_idx, int32(TRUE))
		code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
	} /* if */
}

func setfiledirect(tls *libc.TLS, name uintptr) {
	var v1 bool
	_ = v1
	if sc_status == int32(statFIRST) && sc_listing != 0 {
		if v1 = name != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+4351, __ccgo_ts+11349, int32(251), uintptr(unsafe.Pointer(&__func__104)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		pc_writeasm(tls, outf, __ccgo_ts+127)
		pc_writeasm(tls, outf, name)
		pc_writeasm(tls, outf, __ccgo_ts+134)
	} /* if */
}

var __func__104 = [14]int8{'s', 'e', 't', 'f', 'i', 'l', 'e', 'd', 'i', 'r', 'e', 'c', 't'}

func setlinedirect(tls *libc.TLS, line int32) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var _ /* string at bp+0 */ [40]int8
	if sc_status == int32(statFIRST) && sc_listing != 0 {
		libc.Xsprintf(tls, bp, __ccgo_ts+11719, libc.VaList(bp+48, line))
		pc_writeasm(tls, outf, bp)
	} /* if */
}

// C documentation
//
//	/*  setlabel
//	 *
//	 *  Post a code label (specified as a number), on a new line.
//	 */
func setlabel(tls *libc.TLS, number int32) {
	var v1 bool
	_ = v1
	if v1 = number >= 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+11729, __ccgo_ts+11349, int32(273), uintptr(unsafe.Pointer(&__func__105)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	stgwrite(tls, __ccgo_ts+11739)
	stgwrite(tls, itoh(tls, libc.Uint32FromInt32(number)))
	/* To assist verification of the assembled code, put the address of the
	 * label as a comment. However, labels that occur inside an expression
	 * may move (through optimization or through re-ordering). So write the
	 * address only if it is known to accurate.
	 */
	if !(staging != 0) {
		stgwrite(tls, __ccgo_ts+11742)
		outval(tls, code_idx, FALSE)
	} /* if */
	stgwrite(tls, __ccgo_ts+134)
}

var __func__105 = [9]int8{'s', 'e', 't', 'l', 'a', 'b', 'e', 'l'}

// C documentation
//
//	/* Write a token that signifies the start or end of an expression or special
//	 * statement. This allows several simple optimizations by the peephole
//	 * optimizer.
//	 */
func markexpr(tls *libc.TLS, type1 optmark, name uintptr, offset cell) {
	var v1 bool
	_ = v1
	switch type1 {
	case int32(sEXPR):
		stgwrite(tls, __ccgo_ts+11747)
	case int32(sPARM):
		stgwrite(tls, __ccgo_ts+11755)
	case int32(sLDECL):
		if v1 = name != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+4351, __ccgo_ts+11349, int32(302), uintptr(unsafe.Pointer(&__func__106)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		stgwrite(tls, __ccgo_ts+11763)
		stgwrite(tls, name)
		stgwrite(tls, __ccgo_ts+3077)
		outval(tls, offset, int32(TRUE))
	default:
		if v1 = libc.Bool(0 != 0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+8933, __ccgo_ts+11349, int32(309), uintptr(unsafe.Pointer(&__func__106)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	} /* switch */
}

var __func__106 = [9]int8{'m', 'a', 'r', 'k', 'e', 'x', 'p', 'r'}

// C documentation
//
//	/*  startfunc   - declare a CODE entry point (function start)
//	 *
//	 *  Global references: funcstatus  (referred to only)
//	 */
func startfunc(tls *libc.TLS, fname uintptr) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var _ /* symname at bp+0 */ [142]int8
	stgwrite(tls, __ccgo_ts+11771)
	if sc_asmfile != 0 {
		funcdisplayname(tls, bp, fname)
		stgwrite(tls, __ccgo_ts+11596)
		stgwrite(tls, bp)
	} /* if */
	stgwrite(tls, __ccgo_ts+134)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*  endfunc
//	 *
//	 *  Declare a CODE ending point (function end)
//	 */
func endfunc(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+134) /* skip a line */
}

// C documentation
//
//	/*  alignframe
//	 *
//	 *  Aligns the frame (and the stack) of the current function to a multiple
//	 *  of the specified byte count. Two caveats: the alignment ("numbytes") should
//	 *  be a power of 2, and this alignment must be done right after the frame
//	 *  is set up (before the first variable is declared)
//	 */
func alignframe(tls *libc.TLS, numbytes int32) {
	var count, i int32
	var v2 bool
	_, _, _ = count, i, v2
	count = 0
	i = 0
	for {
		if !(libc.Uint64FromInt32(i) < libc.Uint64FromInt64(4)*libc.Uint64FromInt32(8)) {
			break
		}
		if numbytes&(int32(1)<<i) != 0 {
			count = count + 1
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	if v2 = count == int32(1); !v2 {
		libc.X__assert_fail(tls, __ccgo_ts+11777, __ccgo_ts+11349, int32(354), uintptr(unsafe.Pointer(&__func__107)))
	}
	_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
	stgwrite(tls, __ccgo_ts+11786) /* get STK in PRI */
	stgwrite(tls, __ccgo_ts+11796) /* get ~(numbytes-1) in ALT */
	outval(tls, ^(numbytes - libc.Int32FromInt32(1)), int32(TRUE))
	stgwrite(tls, __ccgo_ts+11808) /* PRI = STK "and" ~(numbytes-1) */
	stgwrite(tls, __ccgo_ts+11814) /* set the new value of STK ... */
	stgwrite(tls, __ccgo_ts+11824) /* ... and FRM */
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(5))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4)))
}

var __func__107 = [11]int8{'a', 'l', 'i', 'g', 'n', 'f', 'r', 'a', 'm', 'e'}

func load_i(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+11834)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*  rvalue
//	 *
//	 *  Generate code to get the value of a symbol into "primary".
//	 */
func rvalue(tls *libc.TLS, lval uintptr) {
	var sym uintptr
	var v1 bool
	_, _ = sym, v1
	sym = (*value)(unsafe.Pointer(lval)).Fsym
	if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAYCELL) {
		/* indirect fetch, address already in PRI */
		load_i(tls)
	} else {
		if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAYCHAR) {
			/* indirect fetch of a character from a pack, address already in PRI */
			stgwrite(tls, __ccgo_ts+11843)
			outval(tls, libc.Int32FromInt32(sCHARBITS)/libc.Int32FromInt32(8), int32(TRUE)) /* read one or two bytes */
			code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
		} else {
			if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iREFERENCE) {
				/* indirect fetch, but address not yet in PRI */
				if v1 = sym != libc.UintptrFromInt32(0); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+11349, int32(391), uintptr(unsafe.Pointer(&__func__108)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if v1 = int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == int32(sLOCAL); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+4331, __ccgo_ts+11349, int32(392), uintptr(unsafe.Pointer(&__func__108)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* global references don't exist in Pawn */
				if int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == int32(sLOCAL) {
					stgwrite(tls, __ccgo_ts+11852)
				} else {
					stgwrite(tls, __ccgo_ts+11865)
				}
				outval(tls, (*symbol)(unsafe.Pointer(sym)).Faddr, int32(TRUE))
				markusage(tls, sym, int32(uREAD))
				code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
			} else {
				/* direct or stack relative fetch */
				if v1 = sym != libc.UintptrFromInt32(0); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+11349, int32(402), uintptr(unsafe.Pointer(&__func__108)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == int32(sLOCAL) {
					stgwrite(tls, __ccgo_ts+11876)
				} else {
					stgwrite(tls, __ccgo_ts+11585)
				}
				outval(tls, (*symbol)(unsafe.Pointer(sym)).Faddr, int32(TRUE))
				markusage(tls, sym, int32(uREAD))
				code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
			}
		}
	} /* if */
}

var __func__108 = [7]int8{'r', 'v', 'a', 'l', 'u', 'e'}

// C documentation
//
//	/* Get the address of a symbol into the primary or alternate register (used
//	 * for arrays, and for passing arguments by reference).
//	 */
func address(tls *libc.TLS, sym uintptr, reg regid) {
	var v1 bool
	_ = v1
	if v1 = sym != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+11349, int32(418), uintptr(unsafe.Pointer(&__func__109)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = reg == int32(sPRI) || reg == int32(sALT); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+11889, __ccgo_ts+11349, int32(419), uintptr(unsafe.Pointer(&__func__109)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	/* the symbol can be a local array, a global array, or an array
	 * that is passed by reference.
	 */
	if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFARRAY) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFERENCE) {
		/* reference to a variable or to an array; currently this is
		 * always a local variable */
		switch reg {
		case int32(sPRI):
			stgwrite(tls, __ccgo_ts+11876)
		case int32(sALT):
			stgwrite(tls, __ccgo_ts+11912)
			break
		} /* switch */
	} else {
		/* a local array or local variable */
		switch reg {
		case int32(sPRI):
			if int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == int32(sLOCAL) {
				stgwrite(tls, __ccgo_ts+11925)
			} else {
				stgwrite(tls, __ccgo_ts+11936)
			}
		case int32(sALT):
			if int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == int32(sLOCAL) {
				stgwrite(tls, __ccgo_ts+11948)
			} else {
				stgwrite(tls, __ccgo_ts+11796)
			}
			break
		} /* switch */
	} /* if */
	outval(tls, (*symbol)(unsafe.Pointer(sym)).Faddr, int32(TRUE))
	markusage(tls, sym, int32(uREAD))
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
}

var __func__109 = [8]int8{'a', 'd', 'd', 'r', 'e', 's', 's'}

func addr_reg(tls *libc.TLS, val int32, reg regid) {
	if reg == int32(sPRI) {
		stgwrite(tls, __ccgo_ts+11925)
	} else {
		stgwrite(tls, __ccgo_ts+11948)
	}
	outval(tls, val, int32(TRUE))
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
}

// C documentation
//
//	// Load the number of arguments into PRI. Frame layout:
//	//   base + 0*sizeof(cell) == previous "base"
//	//   base + 1*sizeof(cell) == function return address
//	//   base + 2*sizeof(cell) == number of arguments
//	//   base + 3*sizeof(cell) == first argument of the function
func load_argcount(tls *libc.TLS, reg regid) {
	if reg == int32(sPRI) {
		stgwrite(tls, __ccgo_ts+11876)
	} else {
		stgwrite(tls, __ccgo_ts+11912)
	}
	outval(tls, libc.Int32FromUint64(libc.Uint64FromInt32(2)*libc.Uint64FromInt64(4)), int32(TRUE))
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
}

// C documentation
//
//	// Load the hidden array argument into ALT.
func load_hidden_arg(tls *libc.TLS) {
	pushreg(tls, int32(sPRI))
	// Compute an address to the first argument, then add the argument count
	// to find the address after the final argument:
	//    addr.alt   0xc   ; Compute &first_arg
	//    load.s.alt 0x8   ; Load arg count in bytes
	//    add              ; Compute (&first_arg) + argcount
	//    load.i           ; Load *(&first_arg + argcount)
	//    move.alt         ; Move result into ALT.
	addr_reg(tls, int32(0xc), int32(sALT))
	load_argcount(tls, int32(sPRI))
	ob_add(tls)
	load_i(tls)
	move_alt(tls)
	popreg(tls, int32(sPRI))
}

// C documentation
//
//	/*  store
//	 *
//	 *  Saves the contents of "primary" into a memory cell, either directly
//	 *  or indirectly (at the address given in the alternate register).
//	 */
func store(tls *libc.TLS, lval uintptr) {
	var sym uintptr
	var v1 bool
	_, _ = sym, v1
	sym = (*value)(unsafe.Pointer(lval)).Fsym
	if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAYCELL) {
		/* store at address in ALT */
		stgwrite(tls, __ccgo_ts+11959)
		code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
	} else {
		if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAYCHAR) {
			/* store at address in ALT */
			stgwrite(tls, __ccgo_ts+11968)
			outval(tls, libc.Int32FromInt32(sCHARBITS)/libc.Int32FromInt32(8), int32(TRUE)) /* write one or two bytes */
			code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
		} else {
			if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iREFERENCE) {
				if v1 = sym != libc.UintptrFromInt32(0); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+11349, int32(522), uintptr(unsafe.Pointer(&__func__111)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == int32(sLOCAL) {
					stgwrite(tls, __ccgo_ts+11977)
				} else {
					stgwrite(tls, __ccgo_ts+11990)
				}
				outval(tls, (*symbol)(unsafe.Pointer(sym)).Faddr, int32(TRUE))
				code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
			} else {
				if v1 = sym != libc.UintptrFromInt32(0); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+11349, int32(530), uintptr(unsafe.Pointer(&__func__111)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				markusage(tls, sym, int32(uWRITTEN))
				if int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == int32(sLOCAL) {
					stgwrite(tls, __ccgo_ts+12001)
				} else {
					stgwrite(tls, __ccgo_ts+12014)
				}
				outval(tls, (*symbol)(unsafe.Pointer(sym)).Faddr, int32(TRUE))
				code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
			}
		}
	} /* if */
}

var __func__111 = [6]int8{'s', 't', 'o', 'r', 'e'}

func storereg(tls *libc.TLS, address cell, reg regid) {
	var v1 bool
	_ = v1
	if v1 = reg == int32(sPRI) || reg == int32(sALT); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+11889, __ccgo_ts+11349, int32(543), uintptr(unsafe.Pointer(&__func__112)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if reg == int32(sPRI) {
		stgwrite(tls, __ccgo_ts+12014)
	} else {
		stgwrite(tls, __ccgo_ts+12025)
	}
	outval(tls, address, int32(TRUE))
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
}

var __func__112 = [9]int8{'s', 't', 'o', 'r', 'e', 'r', 'e', 'g'}

// C documentation
//
//	/* source must in PRI, destination address in ALT. The "size"
//	 * parameter is in bytes, not cells.
//	 */
func memcopy(tls *libc.TLS, size cell) {
	stgwrite(tls, __ccgo_ts+12036)
	outval(tls, size, int32(TRUE))
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
}

// C documentation
//
//	/* Address of the source must already have been loaded in PRI
//	 * "size" is the size in bytes (not cells).
//	 */
func copyarray(tls *libc.TLS, sym uintptr, size cell) {
	var v1 bool
	_ = v1
	if v1 = sym != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+11349, int32(568), uintptr(unsafe.Pointer(&__func__113)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	/* the symbol can be a local array, a global array, or an array
	 * that is passed by reference.
	 */
	if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFARRAY) {
		/* reference to an array; currently this is always a local variable */
		if v1 = int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == int32(sLOCAL); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+4331, __ccgo_ts+11349, int32(574), uintptr(unsafe.Pointer(&__func__113)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* symbol must be stack relative */
		stgwrite(tls, __ccgo_ts+11912)
	} else {
		/* a local or global array */
		if int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == int32(sLOCAL) {
			stgwrite(tls, __ccgo_ts+11948)
		} else {
			stgwrite(tls, __ccgo_ts+11796)
		}
	} /* if */
	outval(tls, (*symbol)(unsafe.Pointer(sym)).Faddr, int32(TRUE))
	markusage(tls, sym, int32(uWRITTEN))
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
	memcopy(tls, size)
}

var __func__113 = [10]int8{'c', 'o', 'p', 'y', 'a', 'r', 'r', 'a', 'y'}

func fillarray(tls *libc.TLS, sym uintptr, size cell, value cell) {
	var v1 bool
	_ = v1
	ldconst(tls, value, int32(sPRI)) /* load value in PRI */
	if v1 = sym != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+11349, int32(594), uintptr(unsafe.Pointer(&__func__114)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	/* the symbol can be a local array, a global array, or an array
	 * that is passed by reference.
	 */
	if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFARRAY) {
		/* reference to an array; currently this is always a local variable */
		if v1 = int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == int32(sLOCAL); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+4331, __ccgo_ts+11349, int32(600), uintptr(unsafe.Pointer(&__func__114)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* symbol must be stack relative */
		stgwrite(tls, __ccgo_ts+11912)
	} else {
		/* a local or global array */
		if int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == int32(sLOCAL) {
			stgwrite(tls, __ccgo_ts+11948)
		} else {
			stgwrite(tls, __ccgo_ts+11796)
		}
	} /* if */
	outval(tls, (*symbol)(unsafe.Pointer(sym)).Faddr, int32(TRUE))
	markusage(tls, sym, int32(uWRITTEN))
	if v1 = size > 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+12043, __ccgo_ts+11349, int32(612), uintptr(unsafe.Pointer(&__func__114)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	stgwrite(tls, __ccgo_ts+12050)
	outval(tls, size, int32(TRUE))
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4)))
}

var __func__114 = [10]int8{'f', 'i', 'l', 'l', 'a', 'r', 'r', 'a', 'y'}

// C documentation
//
//	/* Instruction to get an immediate value into the primary or the alternate
//	 * register
//	 */
func ldconst(tls *libc.TLS, val cell, reg regid) {
	var v1 bool
	_ = v1
	if v1 = reg == int32(sPRI) || reg == int32(sALT); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+11889, __ccgo_ts+11349, int32(624), uintptr(unsafe.Pointer(&__func__115)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	switch reg {
	case int32(sPRI):
		if val == 0 {
			stgwrite(tls, __ccgo_ts+12057)
			code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
		} else {
			stgwrite(tls, __ccgo_ts+11936)
			outval(tls, val, int32(TRUE))
			code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
		} /* if */
	case int32(sALT):
		if val == 0 {
			stgwrite(tls, __ccgo_ts+12068)
			code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
		} else {
			stgwrite(tls, __ccgo_ts+11796)
			outval(tls, val, int32(TRUE))
			code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
		} /* if */
		break
	} /* switch */
}

var __func__115 = [8]int8{'l', 'd', 'c', 'o', 'n', 's', 't'}

// C documentation
//
//	/* Copy value in alternate register to the primary register */
func moveto1(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12079)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4)))
}

func move_alt(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12090)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4)))
}

// C documentation
//
//	/* Push primary or the alternate register onto the stack
//	 */
func pushreg(tls *libc.TLS, reg regid) {
	var v1 bool
	_ = v1
	if v1 = reg == int32(sPRI) || reg == int32(sALT); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+11889, __ccgo_ts+11349, int32(666), uintptr(unsafe.Pointer(&__func__116)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	switch reg {
	case int32(sPRI):
		stgwrite(tls, __ccgo_ts+12101)
	case int32(sALT):
		stgwrite(tls, __ccgo_ts+12112)
		break
	} /* switch */
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

var __func__116 = [8]int8{'p', 'u', 's', 'h', 'r', 'e', 'g'}

// C documentation
//
//	/*
//	 *  Push a constant value onto the stack
//	 */
func pushval(tls *libc.TLS, val cell) {
	stgwrite(tls, __ccgo_ts+12123)
	outval(tls, val, int32(TRUE))
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
}

// C documentation
//
//	/* Pop stack into the primary or the alternate register
//	 */
func popreg(tls *libc.TLS, reg regid) {
	var v1 bool
	_ = v1
	if v1 = reg == int32(sPRI) || reg == int32(sALT); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+11889, __ccgo_ts+11349, int32(692), uintptr(unsafe.Pointer(&__func__117)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	switch reg {
	case int32(sPRI):
		stgwrite(tls, __ccgo_ts+12132)
	case int32(sALT):
		stgwrite(tls, __ccgo_ts+12142)
		break
	} /* switch */
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

var __func__117 = [7]int8{'p', 'o', 'p', 'r', 'e', 'g'}

// C documentation
//
//	/*
//	 *  swap the top-of-stack with the value in primary register
//	 */
func swap1(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12152)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/* Switch statements
//	 * The "switch" statement generates a "case" table using the "CASE" opcode.
//	 * The case table contains a list of records, each record holds a comparison
//	 * value and a label to branch to on a match. The very first record is an
//	 * exception: it holds the size of the table (excluding the first record) and
//	 * the label to branch to when none of the values in the case table match.
//	 * The case table is sorted on the comparison value. This allows more advanced
//	 * abstract machines to sift the case table with a binary search.
//	 */
func ffswitch(tls *libc.TLS, label int32) {
	stgwrite(tls, __ccgo_ts+12163)
	outval(tls, label, int32(TRUE)) /* the label is the address of the case table */
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
}

func ffcase(tls *libc.TLS, value cell, labelname uintptr, newtable int32) {
	if newtable != 0 {
		stgwrite(tls, __ccgo_ts+12172)
		code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
	} /* if */
	stgwrite(tls, __ccgo_ts+12182)
	outval(tls, value, FALSE)
	stgwrite(tls, __ccgo_ts+3077)
	stgwrite(tls, labelname)
	stgwrite(tls, __ccgo_ts+134)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4)))
}

// C documentation
//
//	/*
//	 *  Call specified function
//	 */
func ffcall(tls *libc.TLS, sym uintptr, label uintptr, numargs int32) {
	bp := tls.Alloc(144)
	defer tls.Free(144)
	var v1 bool
	var v4 int32
	var _ /* symname at bp+0 */ [142]int8
	_, _ = v1, v4
	if v1 = sym != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+11349, int32(750), uintptr(unsafe.Pointer(&__func__118)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+6744, __ccgo_ts+11349, int32(751), uintptr(unsafe.Pointer(&__func__118)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if sc_asmfile != 0 {
		funcdisplayname(tls, bp, sym+16)
	}
	if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uNATIVE) != 0 {
		/* reserve a SYSREQ id if called for the first time */
		if v1 = label == libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+12189, __ccgo_ts+11349, int32(756), uintptr(unsafe.Pointer(&__func__118)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if sc_status == int32(statWRITE) && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uREAD) == 0 && (*symbol)(unsafe.Pointer(sym)).Faddr >= 0 {
			v4 = ntv_funcid
			ntv_funcid = ntv_funcid + 1
			(*symbol)(unsafe.Pointer(sym)).Faddr = v4
		}
		stgwrite(tls, __ccgo_ts+12201)
		outval(tls, (*symbol)(unsafe.Pointer(sym)).Faddr, FALSE)
		if sc_asmfile != 0 {
			stgwrite(tls, __ccgo_ts+11596)
			stgwrite(tls, bp)
		} /* if */
		stgwrite(tls, __ccgo_ts+12212)
		outval(tls, libc.Int32FromUint64(libc.Uint64FromInt32(numargs+libc.Int32FromInt32(1))*uint64(4)), int32(TRUE))
		code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4)))
	} else {
		/* normal function */
		stgwrite(tls, __ccgo_ts+12221)
		if label != libc.UintptrFromInt32(0) {
			stgwrite(tls, __ccgo_ts+11739)
			stgwrite(tls, label)
		} else {
			stgwrite(tls, sym+16)
		} /* if */
		if sc_asmfile != 0 && (label != libc.UintptrFromInt32(0) || !(libc.BoolInt32(libc.Uint32FromInt8(*(*int8)(__ccgo_ptr(sym + 16)))|libc.Uint32FromInt32(32)-libc.Uint32FromUint8('a') < libc.Uint32FromInt32(26)) != 0) && int32(*(*int8)(__ccgo_ptr(sym + 16))) != int32('_') && int32(*(*int8)(__ccgo_ptr(sym + 16))) != int32(sc_ctrlchar)) {
			stgwrite(tls, __ccgo_ts+11596)
			stgwrite(tls, bp)
		} /* if */
		stgwrite(tls, __ccgo_ts+134)
		code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
	} /* if */
}

var __func__118 = [7]int8{'f', 'f', 'c', 'a', 'l', 'l'}

// C documentation
//
//	/*  Return from function
//	 *
//	 *  Global references: funcstatus  (referred to only)
//	 */
func ffret(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12228)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

func ffabort(tls *libc.TLS, reason int32) {
	stgwrite(tls, __ccgo_ts+11441)
	outval(tls, reason, int32(TRUE))
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
}

func ffbounds(tls *libc.TLS, size cell) {
	if sc_debug&int32(sCHKBOUNDS) != 0 {
		stgwrite(tls, __ccgo_ts+12235)
		outval(tls, size, int32(TRUE))
		code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
	} /* if */
}

// C documentation
//
//	/*
//	 *  Jump to local label number (the number is converted to a name)
//	 */
func jumplabel(tls *libc.TLS, number int32) {
	stgwrite(tls, __ccgo_ts+12244)
	outval(tls, number, int32(TRUE))
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
}

// C documentation
//
//	/*
//	 *   Define storage (global and static variables)
//	 */
func defstorage(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12251)
}

// C documentation
//
//	/**
//	 *  Inclrement/decrement stack pointer. Note that this routine does
//	 *  nothing if the delta is zero.
//	 */
func modstk(tls *libc.TLS, delta int32) {
	if delta != 0 {
		stgwrite(tls, __ccgo_ts+12257)
		outval(tls, delta, int32(TRUE))
		code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
	} /* if */
}

// C documentation
//
//	/* set the stack to a hard offset from the frame */
func setstk(tls *libc.TLS, value cell) {
	var v1 bool
	_ = v1
	stgwrite(tls, __ccgo_ts+12265) /* get FRM in PRI */
	if v1 = value <= 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+12275, __ccgo_ts+11349, int32(849), uintptr(unsafe.Pointer(&__func__119)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* STK should always become <= FRM */
	if value < 0 {
		stgwrite(tls, __ccgo_ts+12284)
		outval(tls, value, int32(TRUE)) /* add (negative) offset */
		code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
		// ??? write zeros in the space between STK and the value in PRI (the new stk)
		//     get value of STK in ALT
		//     zero PRI
		//     need new FILL opcode that takes a variable size
	} /* if */
	stgwrite(tls, __ccgo_ts+11814) /* store in STK */
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4)))
}

var __func__119 = [7]int8{'s', 'e', 't', 's', 't', 'k'}

func modheap(tls *libc.TLS, delta int32) {
	if delta != 0 {
		stgwrite(tls, __ccgo_ts+12292)
		outval(tls, delta, int32(TRUE))
		code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
	} /* if */
}

func setheap_pri(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12292) /* ALT = HEA++ */
	outval(tls, int32(4), int32(TRUE))
	stgwrite(tls, __ccgo_ts+11959) /* store PRI (default value) at address ALT */
	stgwrite(tls, __ccgo_ts+12079) /* move ALT to PRI: PRI contains the address */
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
}

func setheap(tls *libc.TLS, value cell) {
	stgwrite(tls, __ccgo_ts+11936) /* load default value in PRI */
	outval(tls, value, int32(TRUE))
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
	setheap_pri(tls)
}

// C documentation
//
//	/*
//	 *  Convert a cell number to a "byte" address; i.e. double or quadruple
//	 *  the primary register.
//	 */
func cell2addr(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12299)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
}

// C documentation
//
//	/*
//	 *  Double or quadruple the alternate register.
//	 */
func cell2addr_alt(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12313)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
}

// C documentation
//
//	/*
//	 *  Convert "distance of addresses" to "number of cells" in between.
//	 *  Or convert a number of packed characters to the number of cells (with
//	 *  truncation).
//	 */
func addr2cell(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12327)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
}

// C documentation
//
//	/* Convert from character index to byte address. This routine does
//	 * nothing if a character has the size of a byte.
//	 */
func char2addr(tls *libc.TLS) {
}

// C documentation
//
//	/* Align PRI (which should hold a character index) to an address.
//	 * The first character in a "pack" occupies the highest bits of
//	 * the cell. This is at the lower memory address on Big Endian
//	 * computers and on the higher address on Little Endian computers.
//	 * The ALIGN.pri/alt instructions must solve this machine dependence;
//	 * that is, on Big Endian computers, ALIGN.pri/alt shuold do nothing
//	 * and on Little Endian computers they should toggle the address.
//	 */
func charalign(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12341)
	outval(tls, libc.Int32FromInt32(sCHARBITS)/libc.Int32FromInt32(8), int32(TRUE))
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
}

// C documentation
//
//	/*
//	 *  Add a constant to the primary register.
//	 */
func addconst(tls *libc.TLS, value cell) {
	if value != 0 {
		stgwrite(tls, __ccgo_ts+12284)
		outval(tls, value, int32(TRUE))
		code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
	} /* if */
}

// C documentation
//
//	/*
//	 *  signed multiply of primary and secundairy registers (result in primary)
//	 */
func os_mult(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12353)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*
//	 *  signed divide of alternate register by primary register (quotient in
//	 *  primary; remainder in alternate)
//	 */
func os_div(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12360)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*
//	 *  modulus of (alternate % primary), result in primary (signed)
//	 */
func os_mod(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12360)
	stgwrite(tls, __ccgo_ts+12079) /* move ALT to PRI */
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*
//	 *  Add primary and alternate registers (result in primary).
//	 */
func ob_add(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12371)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*
//	 *  subtract primary register from alternate register (result in primary)
//	 */
func ob_sub(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12377)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*
//	 *  arithmic shift left alternate register the number of bits
//	 *  given in the primary register (result in primary).
//	 *  There is no need for a "logical shift left" routine, since
//	 *  logical shift left is identical to arithmic shift left.
//	 */
func ob_sal(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12387)
	stgwrite(tls, __ccgo_ts+12394)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*
//	 *  arithmic shift right alternate register the number of bits
//	 *  given in the primary register (result in primary).
//	 */
func os_sar(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12387)
	stgwrite(tls, __ccgo_ts+12400)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*
//	 *  logical (unsigned) shift right of the alternate register by the
//	 *  number of bits given in the primary register (result in primary).
//	 */
func ou_sar(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12387)
	stgwrite(tls, __ccgo_ts+12407)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*
//	 *  inclusive "or" of primary and alternate registers (result in primary)
//	 */
func ob_or(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12413)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*
//	 *  "exclusive or" of primary and alternate registers (result in primary)
//	 */
func ob_xor(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12418)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*
//	 *  "and" of primary and secundairy registers (result in primary)
//	 */
func ob_and(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+11808)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*
//	 *  test ALT==PRI; result in primary register (1 or 0).
//	 */
func ob_eq(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12424)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*
//	 *  test ALT!=PRI
//	 */
func ob_ne(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12429)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

/* The abstract machine defines the relational instructions so that PRI is
 * on the left side and ALT on the right side of the operator. For example,
 * SLESS sets PRI to either 1 or 0 depending on whether the expression
 * "PRI < ALT" is true.
 *
 * The compiler generates comparisons with ALT on the left side of the
 * relational operator and PRI on the right side. The XCHG instruction
 * prefixing the relational operators resets this. We leave it to the
 * peephole optimizer to choose more compact instructions where possible.
 */

// C documentation
//
//	/* Relational operator prefix for chained relational expressions. The
//	 * "suffix" code restores the stack.
//	 * For chained relational operators, the goal is to keep the comparison
//	 * result "so far" in PRI and the value of the most recent operand in
//	 * ALT, ready for a next comparison.
//	 * The "prefix" instruction pushed the comparison result (PRI) onto the
//	 * stack and moves the value of ALT into PRI. If there is a next comparison,
//	 * PRI can now serve as the "left" operand of the relational operator.
//	 */
func relop_prefix(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12101)
	stgwrite(tls, __ccgo_ts+12079)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))
}

func relop_suffix(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12435)
	stgwrite(tls, __ccgo_ts+11808)
	stgwrite(tls, __ccgo_ts+12142)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*
//	 *  test ALT<PRI (signed)
//	 */
func os_lt(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12387)
	stgwrite(tls, __ccgo_ts+12446)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*
//	 *  test ALT<=PRI (signed)
//	 */
func os_le(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12387)
	stgwrite(tls, __ccgo_ts+12454)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*
//	 *  test ALT>PRI (signed)
//	 */
func os_gt(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12387)
	stgwrite(tls, __ccgo_ts+12461)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*
//	 *  test ALT>=PRI (signed)
//	 */
func os_ge(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12387)
	stgwrite(tls, __ccgo_ts+12469)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*
//	 *  logical negation of primary register
//	 */
func lneg(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12476)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*
//	 *  two's complement primary register
//	 */
func neg(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12482)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*
//	 *  one's complement of primary register
//	 */
func invert(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12488)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*
//	 *  nop
//	 */
func nooperation(tls *libc.TLS) {
	stgwrite(tls, __ccgo_ts+12497)
	code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

// C documentation
//
//	/*  increment symbol
//	 */
func inc(tls *libc.TLS, lval uintptr) {
	var sym uintptr
	var v1 bool
	_, _ = sym, v1
	sym = (*value)(unsafe.Pointer(lval)).Fsym
	if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAYCELL) {
		/* indirect increment, address already in PRI */
		stgwrite(tls, __ccgo_ts+12503)
		code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
	} else {
		if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAYCHAR) {
			/* indirect increment of single character, address already in PRI */
			stgwrite(tls, __ccgo_ts+12101)
			stgwrite(tls, __ccgo_ts+12112)
			stgwrite(tls, __ccgo_ts+12090)                                                  /* copy address */
			stgwrite(tls, __ccgo_ts+11843)                                                  /* read from PRI into PRI */
			outval(tls, libc.Int32FromInt32(sCHARBITS)/libc.Int32FromInt32(8), int32(TRUE)) /* read one or two bytes */
			stgwrite(tls, __ccgo_ts+12511)
			stgwrite(tls, __ccgo_ts+11968)                                                  /* write PRI to ALT */
			outval(tls, libc.Int32FromInt32(sCHARBITS)/libc.Int32FromInt32(8), int32(TRUE)) /* write one or two bytes */
			stgwrite(tls, __ccgo_ts+12142)
			stgwrite(tls, __ccgo_ts+12132)
			code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(8))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4)))
		} else {
			if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iREFERENCE) {
				if v1 = sym != libc.UintptrFromInt32(0); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+11349, int32(1245), uintptr(unsafe.Pointer(&__func__120)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				stgwrite(tls, __ccgo_ts+12101)
				/* load dereferenced value */
				if v1 = int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == int32(sLOCAL); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+4331, __ccgo_ts+11349, int32(1248), uintptr(unsafe.Pointer(&__func__120)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* global references don't exist in Pawn */
				if int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == int32(sLOCAL) {
					stgwrite(tls, __ccgo_ts+11852)
				} else {
					stgwrite(tls, __ccgo_ts+11865)
				}
				outval(tls, (*symbol)(unsafe.Pointer(sym)).Faddr, int32(TRUE))
				/* increment */
				stgwrite(tls, __ccgo_ts+12511)
				/* store dereferenced value */
				if int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == int32(sLOCAL) {
					stgwrite(tls, __ccgo_ts+11977)
				} else {
					stgwrite(tls, __ccgo_ts+11990)
				}
				outval(tls, (*symbol)(unsafe.Pointer(sym)).Faddr, int32(TRUE))
				stgwrite(tls, __ccgo_ts+12132)
				code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(5))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4)))
			} else {
				/* local or global variable */
				if v1 = sym != libc.UintptrFromInt32(0); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+11349, int32(1266), uintptr(unsafe.Pointer(&__func__120)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == int32(sLOCAL) {
					stgwrite(tls, __ccgo_ts+12521)
				} else {
					stgwrite(tls, __ccgo_ts+12529)
				}
				outval(tls, (*symbol)(unsafe.Pointer(sym)).Faddr, int32(TRUE))
				code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
			}
		}
	} /* if */
}

var __func__120 = [4]int8{'i', 'n', 'c'}

// C documentation
//
//	/*  decrement symbol
//	 *
//	 *  in case of an integer pointer, the symbol must be incremented by 2.
//	 */
func dec(tls *libc.TLS, lval uintptr) {
	var sym uintptr
	var v1 bool
	_, _ = sym, v1
	sym = (*value)(unsafe.Pointer(lval)).Fsym
	if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAYCELL) {
		/* indirect decrement, address already in PRI */
		stgwrite(tls, __ccgo_ts+12535)
		code_idx = libc.Int32FromUint64(uint64(code_idx) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
	} else {
		if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iARRAYCHAR) {
			/* indirect decrement of single character, address already in PRI */
			stgwrite(tls, __ccgo_ts+12101)
			stgwrite(tls, __ccgo_ts+12112)
			stgwrite(tls, __ccgo_ts+12090)                                                  /* copy address */
			stgwrite(tls, __ccgo_ts+11843)                                                  /* read from PRI into PRI */
			outval(tls, libc.Int32FromInt32(sCHARBITS)/libc.Int32FromInt32(8), int32(TRUE)) /* read one or two bytes */
			stgwrite(tls, __ccgo_ts+12543)
			stgwrite(tls, __ccgo_ts+11968)                                                  /* write PRI to ALT */
			outval(tls, libc.Int32FromInt32(sCHARBITS)/libc.Int32FromInt32(8), int32(TRUE)) /* write one or two bytes */
			stgwrite(tls, __ccgo_ts+12142)
			stgwrite(tls, __ccgo_ts+12132)
			code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(8))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4)))
		} else {
			if int32((*value)(unsafe.Pointer(lval)).Fident) == int32(iREFERENCE) {
				if v1 = sym != libc.UintptrFromInt32(0); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+11349, int32(1303), uintptr(unsafe.Pointer(&__func__121)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				stgwrite(tls, __ccgo_ts+12101)
				/* load dereferenced value */
				if v1 = int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == int32(sLOCAL); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+4331, __ccgo_ts+11349, int32(1306), uintptr(unsafe.Pointer(&__func__121)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* global references don't exist in Pawn */
				if int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == int32(sLOCAL) {
					stgwrite(tls, __ccgo_ts+11852)
				} else {
					stgwrite(tls, __ccgo_ts+11865)
				}
				outval(tls, (*symbol)(unsafe.Pointer(sym)).Faddr, int32(TRUE))
				/* decrement */
				stgwrite(tls, __ccgo_ts+12543)
				/* store dereferenced value */
				if int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == int32(sLOCAL) {
					stgwrite(tls, __ccgo_ts+11977)
				} else {
					stgwrite(tls, __ccgo_ts+11990)
				}
				outval(tls, (*symbol)(unsafe.Pointer(sym)).Faddr, int32(TRUE))
				stgwrite(tls, __ccgo_ts+12132)
				code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(5))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4)))
			} else {
				/* local or global variable */
				if v1 = sym != libc.UintptrFromInt32(0); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+11349, int32(1324), uintptr(unsafe.Pointer(&__func__121)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == int32(sLOCAL) {
					stgwrite(tls, __ccgo_ts+12553)
				} else {
					stgwrite(tls, __ccgo_ts+12561)
				}
				outval(tls, (*symbol)(unsafe.Pointer(sym)).Faddr, int32(TRUE))
				code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
			}
		}
	} /* if */
}

var __func__121 = [4]int8{'d', 'e', 'c'}

// C documentation
//
//	/*
//	 *  Jumps to "label" if PRI != 0
//	 */
func jmp_ne0(tls *libc.TLS, number int32) {
	stgwrite(tls, __ccgo_ts+12567)
	outval(tls, number, int32(TRUE))
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
}

// C documentation
//
//	/*
//	 *  Jumps to "label" if PRI == 0
//	 */
func jmp_eq0(tls *libc.TLS, number int32) {
	stgwrite(tls, __ccgo_ts+12573)
	outval(tls, number, int32(TRUE))
	code_idx = libc.Int32FromUint64(uint64(code_idx) + (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4)))
}

// C documentation
//
//	/* write a value in hexadecimal; optionally adds a newline */
func outval(tls *libc.TLS, val cell, newline int32) {
	stgwrite(tls, itoh(tls, libc.Uint32FromInt32(val)))
	if newline != 0 {
		stgwrite(tls, __ccgo_ts+134)
	}
}

const uNATIVE1 = 0x20
const uREAD1 = 0x02
const uWRITTEN1 = 0x04

/*  Pawn compiler - Error message strings (plain and compressed formats)
 *
 *  Copyright (c) ITB CompuPhase, 2000-2005
 *
 *  This software is provided "as-is", without any express or implied warranty.
 *  In no event will the authors be held liable for any damages arising from
 *  the use of this software.
 *
 *  Permission is granted to anyone to use this software for any purpose,
 *  including commercial applications, and to alter it and redistribute it
 *  freely, subject to the following restrictions:
 *
 *  1.  The origin of this software must not be misrepresented; you must not
 *      claim that you wrote the original software. If you use this software in
 *      a product, an acknowledgment in the product documentation would be
 *      appreciated but is not required.
 *  2.  Altered source versions must be plainly marked as such, and must not be
 *      misrepresented as being the original software.
 *  3.  This notice may not be removed or altered from any source distribution.
 */

var errmsg = [88]uintptr{
	0:  __ccgo_ts + 12580,
	1:  __ccgo_ts + 12618,
	2:  __ccgo_ts + 12682,
	3:  __ccgo_ts + 12747,
	4:  __ccgo_ts + 12781,
	5:  __ccgo_ts + 12814,
	6:  __ccgo_ts + 12844,
	7:  __ccgo_ts + 12874,
	8:  __ccgo_ts + 12919,
	9:  __ccgo_ts + 12958,
	10: __ccgo_ts + 12991,
	11: __ccgo_ts + 13018,
	12: __ccgo_ts + 13062,
	13: __ccgo_ts + 13100,
	14: __ccgo_ts + 13134,
	15: __ccgo_ts + 13192,
	16: __ccgo_ts + 13223,
	17: __ccgo_ts + 13246,
	18: __ccgo_ts + 13289,
	19: __ccgo_ts + 13308,
	20: __ccgo_ts + 13334,
	21: __ccgo_ts + 13364,
	22: __ccgo_ts + 13395,
	23: __ccgo_ts + 13439,
	24: __ccgo_ts + 13480,
	25: __ccgo_ts + 13521,
	26: __ccgo_ts + 13543,
	27: __ccgo_ts + 13571,
	28: __ccgo_ts + 13634,
	29: __ccgo_ts + 13668,
	30: __ccgo_ts + 13718,
	31: __ccgo_ts + 13737,
	32: __ccgo_ts + 13780,
	33: __ccgo_ts + 13819,
	34: __ccgo_ts + 13873,
	35: __ccgo_ts + 13911,
	36: __ccgo_ts + 13928,
	37: __ccgo_ts + 13977,
	38: __ccgo_ts + 14003,
	39: __ccgo_ts + 14032,
	40: __ccgo_ts + 14067,
	41: __ccgo_ts + 14110,
	42: __ccgo_ts + 14151,
	43: __ccgo_ts + 14203,
	44: __ccgo_ts + 14260,
	45: __ccgo_ts + 14289,
	46: __ccgo_ts + 14325,
	47: __ccgo_ts + 14386,
	48: __ccgo_ts + 14417,
	49: __ccgo_ts + 14444,
	50: __ccgo_ts + 14459,
	51: __ccgo_ts + 14519,
	52: __ccgo_ts + 14571,
	53: __ccgo_ts + 14611,
	54: __ccgo_ts + 14636,
	55: __ccgo_ts + 14684,
	56: __ccgo_ts + 14765,
	57: __ccgo_ts + 14814,
	58: __ccgo_ts + 14865,
	59: __ccgo_ts + 14929,
	60: __ccgo_ts + 14983,
	61: __ccgo_ts + 15033,
	62: __ccgo_ts + 15079,
	63: __ccgo_ts + 15130,
	64: __ccgo_ts + 15166,
	65: __ccgo_ts + 15226,
	66: __ccgo_ts + 15305,
	67: __ccgo_ts + 15371,
	68: __ccgo_ts + 15417,
	69: __ccgo_ts + 15457,
	70: __ccgo_ts + 15498,
	71: __ccgo_ts + 15565,
	72: __ccgo_ts + 15617,
	73: __ccgo_ts + 15669,
	74: __ccgo_ts + 15726,
	75: __ccgo_ts + 15769,
	76: __ccgo_ts + 15827,
	77: __ccgo_ts + 15876,
	78: __ccgo_ts + 15926,
	79: __ccgo_ts + 15973,
	80: __ccgo_ts + 16029,
	81: __ccgo_ts + 16112,
	82: __ccgo_ts + 16177,
	83: __ccgo_ts + 16241,
	84: __ccgo_ts + 16336,
	85: __ccgo_ts + 16377,
	86: __ccgo_ts + 16401,
	87: __ccgo_ts + 16440,
}

var fatalmsg = [13]uintptr{
	0:  __ccgo_ts + 16487,
	1:  __ccgo_ts + 16516,
	2:  __ccgo_ts + 16544,
	3:  __ccgo_ts + 16566,
	4:  __ccgo_ts + 16587,
	5:  __ccgo_ts + 16623,
	6:  __ccgo_ts + 16661,
	7:  __ccgo_ts + 16722,
	8:  __ccgo_ts + 16759,
	9:  __ccgo_ts + 16792,
	10: __ccgo_ts + 16812,
	11: __ccgo_ts + 16834,
	12: __ccgo_ts + 16850,
}

var warnmsg = [35]uintptr{
	0:  __ccgo_ts + 16908,
	1:  __ccgo_ts + 16951,
	2:  __ccgo_ts + 16440,
	3:  __ccgo_ts + 16997,
	4:  __ccgo_ts + 17025,
	5:  __ccgo_ts + 17078,
	6:  __ccgo_ts + 17123,
	7:  __ccgo_ts + 17172,
	8:  __ccgo_ts + 17189,
	9:  __ccgo_ts + 17255,
	10: __ccgo_ts + 17292,
	11: __ccgo_ts + 17344,
	12: __ccgo_ts + 17376,
	13: __ccgo_ts + 17415,
	14: __ccgo_ts + 17429,
	15: __ccgo_ts + 17483,
	16: __ccgo_ts + 17509,
	17: __ccgo_ts + 17525,
	18: __ccgo_ts + 17544,
	19: __ccgo_ts + 17597,
	20: __ccgo_ts + 17658,
	21: __ccgo_ts + 17720,
	22: __ccgo_ts + 17754,
	23: __ccgo_ts + 17806,
	24: __ccgo_ts + 17867,
	25: __ccgo_ts + 17930,
	26: __ccgo_ts + 17948,
	27: __ccgo_ts + 17996,
	28: __ccgo_ts + 18031,
	29: __ccgo_ts + 18084,
	30: __ccgo_ts + 18118,
	31: __ccgo_ts + 18182,
	32: __ccgo_ts + 18237,
	33: __ccgo_ts + 18297,
	34: __ccgo_ts + 18338,
}

var warndisable [5]uint8 /* 8 flags in a char */

var errflag int32
var errfile int32
var errstart int32 /* line number at which the instruction started */
var errline int32  /* forced line number for the error message */

// C documentation
//
//	/*  error
//	 *
//	 *  Outputs an error message (note: msg is passed optionally).
//	 *  If an error is found, the variable "errflag" is set and subsequent
//	 *  errors are ignored until lex() finds a semicolumn or a keyword
//	 *  (lex() resets "errflag" in that case).
//	 *
//	 *  Global references: inpfname   (reffered to only)
//	 *                     fline      (reffered to only)
//	 *                     fcurrent   (reffered to only)
//	 *                     errflag    (altered)
//	 */
func error1(tls *libc.TLS, number int32, va uintptr) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var argptr va_list
	var filename, fp, msg, pre uintptr
	var index, is_warning, mask, start, v2 int32
	var v1 bool
	_, _, _, _, _, _, _, _, _, _, _ = argptr, filename, fp, index, is_warning, mask, msg, pre, start, v1, v2
	is_warning = libc.BoolInt32(number >= int32(200) && !(sc_warnings_are_errors != 0))
	/* errflag is reset on each semicolon.
	 * In a two-pass compiler, an error should not be reported twice. Therefore
	 * the error reporting is enabled only in the second pass (and only when
	 * actually producing output). Fatal errors may never be ignored.
	 */
	if (errflag != 0 || sc_status != int32(statWRITE)) && (number < int32(100) || number >= int32(200)) {
		return 0
	}
	/* also check for disabled warnings */
	if number >= int32(200) {
		index = (number - int32(200)) / int32(8)
		mask = int32(1) << ((number - int32(200)) % int32(8))
		if libc.Int32FromUint8(warndisable[index])&mask != 0 {
			return 0
		}
	} /* if */
	if number < int32(100) {
		msg = errmsg[number-int32(1)]
		pre = prefix[0]
		errflag = int32(TRUE) /* set errflag (skip rest of erroneous expression) */
		errnum = errnum + 1
	} else {
		if number < int32(200) {
			msg = fatalmsg[number-int32(100)]
			pre = prefix[int32(1)]
			errnum = errnum + 1 /* a fatal error also counts as an error */
		} else {
			msg = warnmsg[number-int32(200)]
			if sc_warnings_are_errors != 0 {
				pre = prefix[0]
				errnum = errnum + 1
			} else {
				pre = prefix[int32(2)]
				warnnum = warnnum + 1
			}
		}
	} /* if */
	if errline > 0 {
		errstart = errline
	} else {
		errline = fline
	} /* normal error, errstart may (or may not) have been marked, endpoint is current line */
	if errstart > errline {
		errstart = errline
	} /* special case: error found at end of included file */
	if errfile >= 0 {
		filename = get_inputfile(tls, errfile)
	} else {
		filename = inpfname
	} /* current file */
	if v1 = filename != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+767, __ccgo_ts+18389, int32(127), uintptr(unsafe.Pointer(&__func__122)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	argptr = va
	if libc.Xstrlen(tls, uintptr(unsafe.Pointer(&errfname))) == uint64(0) {
		if errstart == errline {
			v2 = -int32(1)
		} else {
			v2 = errstart
		}
		start = v2
		if pc_error(tls, number, msg, filename, start, errline, argptr) != 0 {
			if outf != libc.UintptrFromInt32(0) {
				pc_closeasm(tls, outf, int32(TRUE))
				outf = libc.UintptrFromInt32(0)
			} /* if */
			jump(uintptr(unsafe.Pointer(&errbuf)), libc.Int32FromInt32(3)) /* user abort */
		} /* if */
	} else {
		fp = libc.Xfopen(tls, uintptr(unsafe.Pointer(&errfname)), __ccgo_ts+18395)
		if fp != libc.UintptrFromInt32(0) {
			if errstart >= 0 && errstart != errline {
				libc.Xfprintf(tls, fp, __ccgo_ts+18397, libc.VaList(bp+8, filename, errstart, errline, pre, number))
			} else {
				libc.Xfprintf(tls, fp, __ccgo_ts+18422, libc.VaList(bp+8, filename, errline, pre, number))
			}
			libc.Xvfprintf(tls, fp, msg, argptr)
			libc.Xfclose(tls, fp)
		} /* if */
	} /* if */
	_ = argptr
	if number >= int32(100) && number < int32(200) || errnum > int32(25) {
		if libc.Xstrlen(tls, uintptr(unsafe.Pointer(&errfname))) == uint64(0) {
			argptr = va
			pc_error(tls, 0, __ccgo_ts+18441, libc.UintptrFromInt32(0), 0, 0, argptr)
			_ = argptr
		} /* if */
		if outf != libc.UintptrFromInt32(0) {
			pc_closeasm(tls, outf, int32(TRUE))
			outf = libc.UintptrFromInt32(0)
		} /* if */
		jump(uintptr(unsafe.Pointer(&errbuf)), libc.Int32FromInt32(2)) /* fatal error, quit */
	} /* if */
	errline = -int32(1)
	errfile = -int32(1)
	/* check whether we are seeing many errors on the same line */
	if errstart < 0 && lastline != fline || lastline < errstart || lastline > fline || int32(fcurrent) != int32(lastfile) {
		errorcount = 0
	}
	lastline = fline
	lastfile = fcurrent
	if !(is_warning != 0) {
		errorcount = errorcount + 1
	}
	if errorcount >= int32(3) {
		error1(tls, int32(107), 0)
	} /* too many error/warning messages on one line */
	return 0
}

var __func__122 = [6]int8{'e', 'r', 'r', 'o', 'r'}

var prefix = [3]uintptr{
	0: __ccgo_ts + 18363,
	1: __ccgo_ts + 18369,
	2: __ccgo_ts + 18381,
}

var lastline int32

var errorcount int32

var lastfile int16

func errorset(tls *libc.TLS, code int32, line int32) {
	switch code {
	case sRESET:
		errflag = FALSE /* start reporting errors */
	case int32(sFORCESET):
		errflag = int32(TRUE) /* stop reporting errors */
	case int32(sEXPRMARK):
		errstart = fline /* save start line number */
	case int32(sEXPRRELEASE):
		errstart = -int32(1) /* forget start line number */
		errline = -int32(1)
		errfile = -int32(1)
	case int32(sSETLINE):
		errstart = -int32(1) /* force error line number, forget start line */
		errline = line
	case int32(sSETFILE):
		errfile = line
		break
	} /* switch */
}

// C documentation
//
//	/* sc_enablewarning()
//	 * Enables or disables a warning (errors cannot be disabled).
//	 * Initially all warnings are enabled. The compiler does this by setting bits
//	 * for the *disabled* warnings and relying on the array to be zero-initialized.
//	 *
//	 * Parameter enable can be:
//	 *  o  0 for disable
//	 *  o  1 for enable
//	 *  o  2 for toggle
//	 */
func pc_enablewarning(tls *libc.TLS, number int32, enable int32) (r int32) {
	var index int32
	var mask uint8
	var v1 uintptr
	_, _, _ = index, mask, v1
	if number < int32(200) {
		return FALSE
	} /* errors and fatal errors cannot be disabled */
	number = number - int32(200)
	if libc.Uint64FromInt32(number) >= libc.Uint64FromInt64(280)/libc.Uint64FromInt64(8) {
		return FALSE
	}
	index = number / int32(8)
	mask = libc.Uint8FromInt32(libc.Int32FromInt32(1) << (number % libc.Int32FromInt32(8)))
	switch enable {
	case 0:
		v1 = uintptr(unsafe.Pointer(&warndisable)) + uintptr(index)
		*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(*(*uint8)(unsafe.Pointer(v1))) | libc.Int32FromUint8(mask))
	case int32(1):
		v1 = uintptr(unsafe.Pointer(&warndisable)) + uintptr(index)
		*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(*(*uint8)(unsafe.Pointer(v1))) & libc.Int32FromUint8(libc.Uint8FromInt32(^libc.Int32FromUint8(mask))))
	case int32(2):
		v1 = uintptr(unsafe.Pointer(&warndisable)) + uintptr(index)
		*(*uint8)(unsafe.Pointer(v1)) = uint8(int32(*(*uint8)(unsafe.Pointer(v1))) ^ libc.Int32FromUint8(mask))
		break
	} /* switch */
	return int32(TRUE)
}

const AMX_DBG_MAGIC = 61935
const AMX_FLAG_COMPACT1 = 4
const AMX_FLAG_NOCHECKS1 = 16
const AMX_MAGIC1 = 61920
const ENC_MASK = 15
const ENC_MAX = 5
const MAX_INSTR_LEN = 30
const PUBLICTAG4 = 2147483648
const uDEFINE2 = 1
const uNATIVE2 = 32
const uPUBLIC2 = 16
const uREAD2 = 2
const uWRITTEN2 = 4

type AMX_DBG_HDR = struct {
	Fsize         int32_t
	Fmagic        uint16_t
	Ffile_version int8
	Famx_version  int8
	Fflags        int16_t
	Ffiles        int16_t
	Flines        int16_t
	Fsymbols      int16_t
	Ftags         int16_t
	Fautomatons   int16_t
	Fstates       int16_t
}

type tagAMX_DBG_HDR = AMX_DBG_HDR

type AMX_DBG_FILE = struct {
	Faddress ucell
	Fname    [1]int8
}

type tagAMX_DBG_FILE = AMX_DBG_FILE

type AMX_DBG_LINE = struct {
	Faddress ucell
	Fline    int32_t
}

type tagAMX_DBG_LINE = AMX_DBG_LINE

type AMX_DBG_SYMBOL = struct {
	Faddress   ucell
	Ftag       int16_t
	Fcodestart ucell
	Fcodeend   ucell
	Fident     int8
	Fvclass    int8
	Fdim       int16_t
	Fname      [1]int8
}

type tagAMX_DBG_SYMBOL = AMX_DBG_SYMBOL

type AMX_DBG_SYMDIM = struct {
	Ftag  int16_t
	Fsize ucell
}

type tagAMX_DBG_SYMDIM = AMX_DBG_SYMDIM

type AMX_DBG_TAG = struct {
	Ftag  int16_t
	Fname [1]int8
}

type tagAMX_DBG_TAG = AMX_DBG_TAG

type AMX_DBG_MACHINE = struct {
	Fautomaton int16_t
	Faddress   ucell
	Fname      [1]int8
}

type tagAMX_DBG_MACHINE = AMX_DBG_MACHINE

type AMX_DBG_STATE = struct {
	Fstate     int16_t
	Fautomaton int16_t
	Fname      [1]int8
}

type tagAMX_DBG_STATE = AMX_DBG_STATE

type AMX_DBG = struct {
	Fhdr          uintptr
	Ffiletbl      uintptr
	Flinetbl      uintptr
	Fsymboltbl    uintptr
	Ftagtbl       uintptr
	Fautomatontbl uintptr
	Fstatetbl     uintptr
}

type tagAMX_DBG = AMX_DBG

type OPCODE_PROC = uintptr

type OPCODE = struct {
	Fopcode  cell
	Fname    uintptr
	Fsegment int32
	Ffunc1   OPCODE_PROC
}

var codeindex cell /* similar to "code_idx" */
var lbltab uintptr /* label table */
var writeerror int32
var bytes_in int32
var bytes_out int32
var compact_err jmp_buf

// C documentation
//
//	/* apparently, strtol() does not work correctly on very large (unsigned)
//	 * hexadecimal values */
func hex2long(tls *libc.TLS, s uintptr, n unsafe.Pointer) (r ucell) {
	var digit, negate int32
	var result ucell
	var v1 bool
	_, _, _, _ = digit, negate, result, v1
	result = uint32(0)
	negate = FALSE
	/* ignore leading whitespace */
	for int32(*(*int8)(__ccgo_ptr(s))) == int32(' ') || int32(*(*int8)(__ccgo_ptr(s))) == int32('\t') {
		s = s + 1
	}
	/* allow a negation sign to create the two's complement of numbers */
	if int32(*(*int8)(__ccgo_ptr(s))) == int32('-') {
		negate = int32(TRUE)
		s = s + 1
	} /* if */
	if v1 = int32(*(*int8)(__ccgo_ptr(s))) >= int32('0') && int32(*(*int8)(__ccgo_ptr(s))) <= int32('9') || int32(*(*int8)(__ccgo_ptr(s))) >= int32('a') && int32(*(*int8)(__ccgo_ptr(s))) <= int32('f') || int32(*(*int8)(__ccgo_ptr(s))) >= int32('A') && int32(*(*int8)(__ccgo_ptr(s))) <= int32('F'); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+18463, __ccgo_ts+18532, int32(73), uintptr(unsafe.Pointer(&__func__123)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	for {
		if int32(*(*int8)(__ccgo_ptr(s))) >= int32('0') && int32(*(*int8)(__ccgo_ptr(s))) <= int32('9') {
			digit = int32(*(*int8)(__ccgo_ptr(s))) - int32('0')
		} else {
			if int32(*(*int8)(__ccgo_ptr(s))) >= int32('a') && int32(*(*int8)(__ccgo_ptr(s))) <= int32('f') {
				digit = int32(*(*int8)(__ccgo_ptr(s))) - int32('a') + int32(10)
			} else {
				if int32(*(*int8)(__ccgo_ptr(s))) >= int32('A') && int32(*(*int8)(__ccgo_ptr(s))) <= int32('F') {
					digit = int32(*(*int8)(__ccgo_ptr(s))) - int32('A') + int32(10)
				} else {
					break
				}
			}
		} /* probably whitespace */
		result = result<<libc.Int32FromInt32(4) | libc.Uint32FromInt32(digit)
		s = s + 1
		goto _2
	_2:
	} /* for */
	if n != nil {
		*(*uintptr)(n) = s
	}
	if negate != 0 {
		result = ^result + uint32(1)
	} /* take two's complement of the result */
	return result
}

var __func__123 = [9]int8{'h', 'e', 'x', '2', 'l', 'o', 'n', 'g'}

func getparam(tls *libc.TLS, s uintptr, n unsafe.Pointer) (r ucell) {
	var result ucell
	_ = result
	result = uint32(0)
	for {
		result = result + hex2long(tls, s, unsafe.Pointer(&s))
		if int32(*(*int8)(__ccgo_ptr(s))) != int32('+') {
			break
		}
		s = s + 1
		goto _1
	_1:
	} /* for */
	if n != nil {
		*(*uintptr)(n) = s
	}
	return result
}

func skipwhitespace(tls *libc.TLS, str uintptr) (r uintptr) {
	var v1, v2 int32
	_, _ = v1, v2
	for {
		v1 = int32(*(*int8)(__ccgo_ptr(str)))
		v2 = libc.BoolInt32(v1 == int32(' ') || libc.Uint32FromInt32(v1)-uint32('\t') < uint32(5))
		goto _3
	_3:
		if !(v2 != 0) {
			break
		}
		str = str + 1
	}
	return str
}

func stripcomment(tls *libc.TLS, str uintptr) (r uintptr) {
	var ptr, v1 uintptr
	_, _ = ptr, v1
	ptr = libc.Xstrchr(tls, str, int32(';'))
	if ptr != libc.UintptrFromInt32(0) {
		v1 = ptr
		ptr = ptr + 1
		*(*int8)(__ccgo_ptr(v1)) = int8('\n') /* terminate the line, but leave the '\n' */
		*(*int8)(__ccgo_ptr(ptr)) = int8('\000')
	} /* if */
	return str
}

func write_encoded(tls *libc.TLS, fbin uintptr, c uintptr, num int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var index, v2, v5 int32
	var p ucell
	var t [5]uint8
	var v1 bool
	var _ /* code at bp+0 */ uint8
	_, _, _, _, _, _ = index, p, t, v1, v2, v5
	if v1 = fbin != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+18538, __ccgo_ts+18532, int32(205), uintptr(unsafe.Pointer(&__func__124)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	for {
		v2 = num
		num = num - 1
		if !(v2 > 0) {
			break
		}
		if sc_compress != 0 {
			p = *(*ucell)(__ccgo_ptr(c))
			index = 0
			for {
				if !(index < int32(ENC_MAX)) {
					break
				}
				t[index] = uint8(p & libc.Uint32FromInt32(0x7f)) /* store 7 bits */
				p = p >> uint32(7)
				goto _3
			_3:
				;
				index = index + 1
			} /* for */
			/* skip leading zeros */
			for index > int32(1) && libc.Int32FromUint8(t[index-int32(1)]) == 0 && libc.Int32FromUint8(t[index-int32(2)])&int32(0x40) == 0 {
				index = index - 1
			}
			/* skip leading -1s */
			if index == int32(ENC_MAX) && libc.Int32FromUint8(t[index-int32(1)]) == int32(ENC_MASK) && libc.Int32FromUint8(t[index-int32(2)])&int32(0x40) != 0 {
				index = index - 1
			}
			for index > int32(1) && libc.Int32FromUint8(t[index-int32(1)]) == int32(0x7f) && libc.Int32FromUint8(t[index-int32(2)])&int32(0x40) != 0 {
				index = index - 1
			}
			/* write high byte first, write continuation bits */
			if v1 = index > 0; !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+18549, __ccgo_ts+18532, int32(225), uintptr(unsafe.Pointer(&__func__124)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			for {
				v2 = index
				index = index - 1
				if !(v2 > 0) {
					break
				}
				if index == 0 {
					v5 = libc.Int32FromUint8(t[index])
				} else {
					v5 = libc.Int32FromUint8(t[index]) | int32(0x80)
				}
				*(*uint8)(__ccgo_ptr(bp)) = libc.Uint8FromInt32(v5)
				writeerror = writeerror | libc.BoolInt32(!(pc_writebin(tls, fbin, bp, int32(1)) != 0))
				bytes_out = bytes_out + 1
			} /* while */
			bytes_in = libc.Int32FromUint64(uint64(bytes_in) + libc.Uint64FromInt64(4))
			if v1 = libc.Bool(int32(AMX_COMPACTMARGIN) > int32(2)); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+18557, __ccgo_ts+18532, int32(232), uintptr(unsafe.Pointer(&__func__124)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if bytes_out-bytes_in >= libc.Int32FromInt32(AMX_COMPACTMARGIN)-libc.Int32FromInt32(2) {
				jump(uintptr(unsafe.Pointer(&compact_err)), libc.Int32FromInt32(1))
			}
		} else {
			if v1 = libc.Uint64FromInt64(pc_lengthbin(tls, fbin))%uint64(4) == uint64(0); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+18577, __ccgo_ts+18532, int32(236), uintptr(unsafe.Pointer(&__func__124)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			writeerror = writeerror | libc.BoolInt32(!(pc_writebin(tls, fbin, c, int32(4)) != 0))
		} /* if */
		c += 4
	} /* while */
}

var __func__124 = [14]int8{'w', 'r', 'i', 't', 'e', '_', 'e', 'n', 'c', 'o', 'd', 'e', 'd'}

func noop(tls *libc.TLS, fbin uintptr, params uintptr, opcode cell) (r cell) {
	return 0
}

func parm0(tls *libc.TLS, fbin uintptr, params uintptr, _opcode cell) (r cell) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*cell)(unsafe.Pointer(bp)) = _opcode
	if fbin != libc.UintptrFromInt32(0) {
		write_encoded(tls, fbin, bp, int32(1))
	}
	return libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(1)) * libc.Uint64FromInt64(4))
}

func parm1(tls *libc.TLS, fbin uintptr, params uintptr, _opcode cell) (r cell) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*cell)(unsafe.Pointer(bp)) = _opcode
	var _ /* p at bp+4 */ ucell
	*(*ucell)(__ccgo_ptr(bp + 4)) = getparam(tls, params, nil)
	if fbin != libc.UintptrFromInt32(0) {
		write_encoded(tls, fbin, bp, int32(1))
		write_encoded(tls, fbin, bp+4, int32(1))
	} /* if */
	return libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

func do_dump(tls *libc.TLS, fbin uintptr, params uintptr, opcode cell) (r cell) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var num, v1, v2 int32
	var _ /* p at bp+0 */ ucell
	_, _, _ = num, v1, v2
	num = 0
	for int32(*(*int8)(__ccgo_ptr(params))) != int32('\000') {
		*(*ucell)(__ccgo_ptr(bp)) = getparam(tls, params, unsafe.Pointer(&params))
		if fbin != libc.UintptrFromInt32(0) {
			write_encoded(tls, fbin, bp, int32(1))
		}
		num = num + 1
		for {
			v1 = int32(*(*int8)(__ccgo_ptr(params)))
			v2 = libc.BoolInt32(v1 == int32(' ') || libc.Uint32FromInt32(v1)-uint32('\t') < uint32(5))
			goto _3
		_3:
			if !(v2 != 0) {
				break
			}
			params = params + 1
		}
	} /* while */
	return libc.Int32FromUint64(libc.Uint64FromInt32(num) * uint64(4))
}

func do_call(tls *libc.TLS, fbin uintptr, params uintptr, _opcode cell) (r cell) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	*(*cell)(unsafe.Pointer(bp)) = _opcode
	var i, v2, v3 int32
	var sym uintptr
	var v5 bool
	var _ /* name at bp+4 */ [64]int8
	var _ /* p at bp+68 */ ucell
	_, _, _, _, _ = i, sym, v2, v3, v5
	i = 0
	for {
		v2 = int32(*(*int8)(__ccgo_ptr(params)))
		v3 = libc.BoolInt32(v2 == int32(' ') || libc.Uint32FromInt32(v2)-uint32('\t') < uint32(5))
		goto _4
	_4:
		if !!(v3 != 0) {
			break
		}
		if v5 = int32(*(*int8)(__ccgo_ptr(params))) != int32('\000'); !v5 {
			libc.X__assert_fail(tls, __ccgo_ts+18618, __ccgo_ts+18532, int32(298), uintptr(unsafe.Pointer(&__func__125)))
		}
		_ = v5 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if v5 = i < int32(sNAMEMAX); !v5 {
			libc.X__assert_fail(tls, __ccgo_ts+18632, __ccgo_ts+18532, int32(299), uintptr(unsafe.Pointer(&__func__125)))
		}
		_ = v5 || libc.Bool(libc.Int32FromInt32(0) != 0)
		(*(*[64]int8)(__ccgo_ptr(bp + 4)))[i] = *(*int8)(__ccgo_ptr(params))
		goto _1
	_1:
		;
		i = i + 1
		params = params + 1
	} /* for */
	(*(*[64]int8)(__ccgo_ptr(bp + 4)))[i] = int8('\000')
	if int32((*(*[64]int8)(__ccgo_ptr(bp + 4)))[0]) == int32('l') && int32((*(*[64]int8)(__ccgo_ptr(bp + 4)))[int32(1)]) == int32('.') {
		/* this is a label, not a function symbol */
		i = libc.Int32FromUint32(hex2long(tls, bp+4+uintptr(2), nil))
		if v5 = i >= 0 && i < sc_labnum; !v5 {
			libc.X__assert_fail(tls, __ccgo_ts+18643, __ccgo_ts+18532, int32(307), uintptr(unsafe.Pointer(&__func__125)))
		}
		_ = v5 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if fbin != libc.UintptrFromInt32(0) {
			if v5 = lbltab != libc.UintptrFromInt32(0); !v5 {
				libc.X__assert_fail(tls, __ccgo_ts+18663, __ccgo_ts+18532, int32(309), uintptr(unsafe.Pointer(&__func__125)))
			}
			_ = v5 || libc.Bool(libc.Int32FromInt32(0) != 0)
			*(*ucell)(__ccgo_ptr(bp + 68)) = libc.Uint32FromInt32(*(*cell)(__ccgo_ptr(lbltab + uintptr(i)*4)))
		} /* if */
	} else {
		/* look up the function address; note that the correct file number must
		 * already have been set (in order for static globals to be found).
		 */
		sym = findglb(tls, bp+4)
		if v5 = sym != libc.UintptrFromInt32(0); !v5 {
			libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+18532, int32(317), uintptr(unsafe.Pointer(&__func__125)))
		}
		_ = v5 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if v5 = int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFFUNC); !v5 {
			libc.X__assert_fail(tls, __ccgo_ts+10860, __ccgo_ts+18532, int32(318), uintptr(unsafe.Pointer(&__func__125)))
		}
		_ = v5 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if v5 = int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == sGLOBAL; !v5 {
			libc.X__assert_fail(tls, __ccgo_ts+4291, __ccgo_ts+18532, int32(319), uintptr(unsafe.Pointer(&__func__125)))
		}
		_ = v5 || libc.Bool(libc.Int32FromInt32(0) != 0)
		*(*ucell)(__ccgo_ptr(bp + 68)) = libc.Uint32FromInt32((*symbol)(unsafe.Pointer(sym)).Faddr)
	} /* if */
	if fbin != libc.UintptrFromInt32(0) {
		write_encoded(tls, fbin, bp, int32(1))
		write_encoded(tls, fbin, bp+68, int32(1))
	} /* if */
	return libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

var __func__125 = [8]int8{'d', 'o', '_', 'c', 'a', 'l', 'l'}

func do_jump(tls *libc.TLS, fbin uintptr, params uintptr, _opcode cell) (r cell) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*cell)(unsafe.Pointer(bp)) = _opcode
	var i int32
	var v1 bool
	var _ /* p at bp+4 */ ucell
	_, _ = i, v1
	i = libc.Int32FromUint32(hex2long(tls, params, nil))
	if v1 = i >= 0 && i < sc_labnum; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+18643, __ccgo_ts+18532, int32(336), uintptr(unsafe.Pointer(&__func__126)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if fbin != libc.UintptrFromInt32(0) {
		if v1 = lbltab != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+18663, __ccgo_ts+18532, int32(339), uintptr(unsafe.Pointer(&__func__126)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		*(*ucell)(__ccgo_ptr(bp + 4)) = libc.Uint32FromInt32(*(*cell)(__ccgo_ptr(lbltab + uintptr(i)*4)))
		write_encoded(tls, fbin, bp, int32(1))
		write_encoded(tls, fbin, bp+4, int32(1))
	} /* if */
	return libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

var __func__126 = [8]int8{'d', 'o', '_', 'j', 'u', 'm', 'p'}

func do_switch(tls *libc.TLS, fbin uintptr, params uintptr, _opcode cell) (r cell) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	*(*cell)(unsafe.Pointer(bp)) = _opcode
	var i int32
	var v1 bool
	var _ /* p at bp+4 */ ucell
	_, _ = i, v1
	i = libc.Int32FromUint32(hex2long(tls, params, nil))
	if v1 = i >= 0 && i < sc_labnum; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+18643, __ccgo_ts+18532, int32(353), uintptr(unsafe.Pointer(&__func__127)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if fbin != libc.UintptrFromInt32(0) {
		if v1 = lbltab != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+18663, __ccgo_ts+18532, int32(356), uintptr(unsafe.Pointer(&__func__127)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		*(*ucell)(__ccgo_ptr(bp + 4)) = libc.Uint32FromInt32(*(*cell)(__ccgo_ptr(lbltab + uintptr(i)*4)))
		write_encoded(tls, fbin, bp, int32(1))
		write_encoded(tls, fbin, bp+4, int32(1))
	} /* if */
	return libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))
}

var __func__127 = [10]int8{'d', 'o', '_', 's', 'w', 'i', 't', 'c', 'h'}

func do_case(tls *libc.TLS, fbin uintptr, params uintptr, opcode cell) (r cell) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var i int32
	var v1 bool
	var _ /* p at bp+0 */ ucell
	var _ /* v at bp+4 */ ucell
	_, _ = i, v1
	*(*ucell)(__ccgo_ptr(bp + 4)) = hex2long(tls, params, unsafe.Pointer(&params))
	i = libc.Int32FromUint32(hex2long(tls, params, nil))
	if v1 = i >= 0 && i < sc_labnum; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+18643, __ccgo_ts+18532, int32(374), uintptr(unsafe.Pointer(&__func__128)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if fbin != libc.UintptrFromInt32(0) {
		if v1 = lbltab != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+18663, __ccgo_ts+18532, int32(377), uintptr(unsafe.Pointer(&__func__128)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		*(*ucell)(__ccgo_ptr(bp)) = libc.Uint32FromInt32(*(*cell)(__ccgo_ptr(lbltab + uintptr(i)*4)))
		write_encoded(tls, fbin, bp+4, int32(1))
		write_encoded(tls, fbin, bp, int32(1))
	} /* if */
	return libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))
}

var __func__128 = [8]int8{'d', 'o', '_', 'c', 'a', 's', 'e'}

var opcodelist = [138]OPCODE{
	0: {},
	1: {
		Fopcode:  int32(78),
		Fname:    __ccgo_ts + 18676,
		Fsegment: int32(sIN_CSEG),
	},
	2: {
		Fopcode:  int32(87),
		Fname:    __ccgo_ts + 18680,
		Fsegment: int32(sIN_CSEG),
	},
	3: {
		Fopcode:  int32(14),
		Fname:    __ccgo_ts + 18686,
		Fsegment: int32(sIN_CSEG),
	},
	4: {
		Fopcode:  int32(13),
		Fname:    __ccgo_ts + 18695,
		Fsegment: int32(sIN_CSEG),
	},
	5: {
		Fopcode:  int32(30),
		Fname:    __ccgo_ts + 18704,
		Fsegment: int32(sIN_CSEG),
	},
	6: {
		Fopcode:  int32(29),
		Fname:    __ccgo_ts + 18714,
		Fsegment: int32(sIN_CSEG),
	},
	7: {
		Fopcode:  int32(81),
		Fname:    __ccgo_ts + 18724,
		Fsegment: int32(sIN_CSEG),
	},
	8: {
		Fopcode:  int32(121),
		Fname:    __ccgo_ts + 18728,
		Fsegment: int32(sIN_CSEG),
	},
	9: {
		Fopcode:  int32(137),
		Fname:    __ccgo_ts + 7527,
		Fsegment: int32(sIN_CSEG),
	},
	10: {
		Fopcode:  int32(49),
		Fname:    __ccgo_ts + 18735,
		Fsegment: int32(sIN_CSEG),
	},
	11: {
		Fopcode:  int32(50),
		Fname:    __ccgo_ts + 18740,
		Fsegment: int32(sIN_CSEG),
	},
	12: {
		Fname:    __ccgo_ts + 7533,
		Fsegment: int32(sIN_CSEG),
	},
	13: {
		Fopcode:  int32(130),
		Fname:    __ccgo_ts + 18749,
		Fsegment: int32(sIN_CSEG),
	},
	14: {
		Fopcode:  int32(118),
		Fname:    __ccgo_ts + 18757,
		Fsegment: int32(sIN_CSEG),
	},
	15: {
		Fname: __ccgo_ts + 18762,
	},
	16: {
		Fopcode:  int32(12),
		Fname:    __ccgo_ts + 18767,
		Fsegment: int32(sIN_CSEG),
	},
	17: {
		Fopcode:  int32(11),
		Fname:    __ccgo_ts + 18777,
		Fsegment: int32(sIN_CSEG),
	},
	18: {
		Fname: __ccgo_ts + 18787,
	},
	19: {
		Fopcode:  int32(114),
		Fname:    __ccgo_ts + 18792,
		Fsegment: int32(sIN_CSEG),
	},
	20: {
		Fopcode:  int32(113),
		Fname:    __ccgo_ts + 18796,
		Fsegment: int32(sIN_CSEG),
	},
	21: {
		Fopcode:  int32(116),
		Fname:    __ccgo_ts + 18804,
		Fsegment: int32(sIN_CSEG),
	},
	22: {
		Fopcode:  int32(112),
		Fname:    __ccgo_ts + 18810,
		Fsegment: int32(sIN_CSEG),
	},
	23: {
		Fopcode:  int32(115),
		Fname:    __ccgo_ts + 18818,
		Fsegment: int32(sIN_CSEG),
	},
	24: {
		Fname:    __ccgo_ts + 18824,
		Fsegment: int32(sIN_DSEG),
	},
	25: {
		Fopcode:  int32(95),
		Fname:    __ccgo_ts + 18829,
		Fsegment: int32(sIN_CSEG),
	},
	26: {
		Fopcode:  int32(106),
		Fname:    __ccgo_ts + 18832,
		Fsegment: int32(sIN_CSEG),
	},
	27: {
		Fopcode:  int32(105),
		Fname:    __ccgo_ts + 18841,
		Fsegment: int32(sIN_CSEG),
	},
	28: {
		Fopcode:  int32(119),
		Fname:    __ccgo_ts + 18850,
		Fsegment: int32(sIN_CSEG),
	},
	29: {
		Fopcode:  int32(100),
		Fname:    __ccgo_ts + 18855,
		Fsegment: int32(sIN_CSEG),
	},
	30: {
		Fopcode:  int32(99),
		Fname:    __ccgo_ts + 18859,
		Fsegment: int32(sIN_CSEG),
	},
	31: {
		Fopcode:  int32(120),
		Fname:    __ccgo_ts + 18864,
		Fsegment: int32(sIN_CSEG),
	},
	32: {
		Fopcode:  int32(45),
		Fname:    __ccgo_ts + 18869,
		Fsegment: int32(sIN_CSEG),
	},
	33: {
		Fopcode:  int32(27),
		Fname:    __ccgo_ts + 18874,
		Fsegment: int32(sIN_CSEG),
	},
	34: {
		Fopcode:  int32(28),
		Fname:    __ccgo_ts + 18882,
		Fsegment: int32(sIN_CSEG),
	},
	35: {
		Fopcode:  int32(109),
		Fname:    __ccgo_ts + 18892,
		Fsegment: int32(sIN_CSEG),
	},
	36: {
		Fopcode:  int32(108),
		Fname:    __ccgo_ts + 18896,
		Fsegment: int32(sIN_CSEG),
	},
	37: {
		Fopcode:  int32(111),
		Fname:    __ccgo_ts + 18904,
		Fsegment: int32(sIN_CSEG),
	},
	38: {
		Fopcode:  int32(107),
		Fname:    __ccgo_ts + 18910,
		Fsegment: int32(sIN_CSEG),
	},
	39: {
		Fopcode:  int32(110),
		Fname:    __ccgo_ts + 18918,
		Fsegment: int32(sIN_CSEG),
	},
	40: {
		Fopcode:  int32(86),
		Fname:    __ccgo_ts + 18924,
		Fsegment: int32(sIN_CSEG),
	},
	41: {
		Fopcode:  int32(55),
		Fname:    __ccgo_ts + 18931,
		Fsegment: int32(sIN_CSEG),
	},
	42: {
		Fopcode:  int32(60),
		Fname:    __ccgo_ts + 18935,
		Fsegment: int32(sIN_CSEG),
	},
	43: {
		Fopcode:  int32(59),
		Fname:    __ccgo_ts + 18940,
		Fsegment: int32(sIN_CSEG),
	},
	44: {
		Fopcode:  int32(58),
		Fname:    __ccgo_ts + 18946,
		Fsegment: int32(sIN_CSEG),
	},
	45: {
		Fopcode:  int32(57),
		Fname:    __ccgo_ts + 18951,
		Fsegment: int32(sIN_CSEG),
	},
	46: {
		Fopcode:  int32(56),
		Fname:    __ccgo_ts + 18957,
		Fsegment: int32(sIN_CSEG),
	},
	47: {
		Fopcode:  int32(54),
		Fname:    __ccgo_ts + 18962,
		Fsegment: int32(sIN_CSEG),
	},
	48: {
		Fopcode:  int32(52),
		Fname:    __ccgo_ts + 18966,
		Fsegment: int32(sIN_CSEG),
	},
	49: {
		Fopcode:  int32(64),
		Fname:    __ccgo_ts + 18971,
		Fsegment: int32(sIN_CSEG),
	},
	50: {
		Fopcode:  int32(63),
		Fname:    __ccgo_ts + 18977,
		Fsegment: int32(sIN_CSEG),
	},
	51: {
		Fopcode:  int32(62),
		Fname:    __ccgo_ts + 18984,
		Fsegment: int32(sIN_CSEG),
	},
	52: {
		Fopcode:  int32(61),
		Fname:    __ccgo_ts + 18990,
		Fsegment: int32(sIN_CSEG),
	},
	53: {
		Fopcode:  int32(51),
		Fname:    __ccgo_ts + 18997,
		Fsegment: int32(sIN_CSEG),
	},
	54: {
		Fopcode:  int32(128),
		Fname:    __ccgo_ts + 19002,
		Fsegment: int32(sIN_CSEG),
	},
	55: {
		Fopcode:  int32(53),
		Fname:    __ccgo_ts + 19011,
		Fsegment: int32(sIN_CSEG),
	},
	56: {
		Fopcode:  int32(31),
		Fname:    __ccgo_ts + 19016,
		Fsegment: int32(sIN_CSEG),
	},
	57: {
		Fopcode:  int32(98),
		Fname:    __ccgo_ts + 19022,
		Fsegment: int32(sIN_CSEG),
	},
	58: {
		Fopcode:  int32(97),
		Fname:    __ccgo_ts + 19026,
		Fsegment: int32(sIN_CSEG),
	},
	59: {
		Fopcode:  int32(25),
		Fname:    __ccgo_ts + 19031,
		Fsegment: int32(sIN_CSEG),
	},
	60: {
		Fopcode:  int32(26),
		Fname:    __ccgo_ts + 19036,
		Fsegment: int32(sIN_CSEG),
	},
	61: {
		Fopcode:  int32(2),
		Fname:    __ccgo_ts + 19043,
		Fsegment: int32(sIN_CSEG),
	},
	62: {
		Fopcode:  int32(9),
		Fname:    __ccgo_ts + 19052,
		Fsegment: int32(sIN_CSEG),
	},
	63: {
		Fopcode:  int32(1),
		Fname:    __ccgo_ts + 19059,
		Fsegment: int32(sIN_CSEG),
	},
	64: {
		Fopcode:  int32(4),
		Fname:    __ccgo_ts + 19068,
		Fsegment: int32(sIN_CSEG),
	},
	65: {
		Fopcode:  int32(3),
		Fname:    __ccgo_ts + 19079,
		Fsegment: int32(sIN_CSEG),
	},
	66: {
		Fopcode:  int32(10),
		Fname:    __ccgo_ts + 19090,
		Fsegment: int32(sIN_CSEG),
	},
	67: {
		Fopcode:  int32(6),
		Fname:    __ccgo_ts + 19097,
		Fsegment: int32(sIN_CSEG),
	},
	68: {
		Fopcode:  int32(5),
		Fname:    __ccgo_ts + 19106,
		Fsegment: int32(sIN_CSEG),
	},
	69: {
		Fopcode:  int32(8),
		Fname:    __ccgo_ts + 19115,
		Fsegment: int32(sIN_CSEG),
	},
	70: {
		Fopcode:  int32(7),
		Fname:    __ccgo_ts + 19126,
		Fsegment: int32(sIN_CSEG),
	},
	71: {
		Fopcode:  int32(34),
		Fname:    __ccgo_ts + 19137,
		Fsegment: int32(sIN_CSEG),
	},
	72: {
		Fopcode:  int32(33),
		Fname:    __ccgo_ts + 19146,
		Fsegment: int32(sIN_CSEG),
	},
	73: {
		Fopcode:  int32(117),
		Fname:    __ccgo_ts + 19155,
		Fsegment: int32(sIN_CSEG),
	},
	74: {
		Fopcode:  int32(85),
		Fname:    __ccgo_ts + 19160,
		Fsegment: int32(sIN_CSEG),
	},
	75: {
		Fopcode:  int32(96),
		Fname:    __ccgo_ts + 19164,
		Fsegment: int32(sIN_CSEG),
	},
	76: {
		Fopcode:  int32(134),
		Fname:    __ccgo_ts + 19168,
		Fsegment: int32(sIN_CSEG),
	},
	77: {
		Fopcode:  int32(84),
		Fname:    __ccgo_ts + 19172,
		Fsegment: int32(sIN_CSEG),
	},
	78: {
		Fopcode:  int32(82),
		Fname:    __ccgo_ts + 19176,
		Fsegment: int32(sIN_CSEG),
	},
	79: {
		Fopcode:  int32(43),
		Fname:    __ccgo_ts + 19179,
		Fsegment: int32(sIN_CSEG),
	},
	80: {
		Fopcode:  int32(42),
		Fname:    __ccgo_ts + 19187,
		Fsegment: int32(sIN_CSEG),
	},
	81: {
		Fopcode:  int32(46),
		Fname:    __ccgo_ts + 19195,
		Fsegment: int32(sIN_CSEG),
	},
	82: {
		Fopcode:  int32(40),
		Fname:    __ccgo_ts + 19200,
		Fsegment: int32(sIN_CSEG),
	},
	83: {
		Fopcode:  int32(37),
		Fname:    __ccgo_ts + 19205,
		Fsegment: int32(sIN_CSEG),
	},
	84: {
		Fopcode:  int32(39),
		Fname:    __ccgo_ts + 19214,
		Fsegment: int32(sIN_CSEG),
	},
	85: {
		Fopcode:  int32(36),
		Fname:    __ccgo_ts + 19221,
		Fsegment: int32(sIN_CSEG),
	},
	86: {
		Fopcode:  int32(38),
		Fname:    __ccgo_ts + 19230,
		Fsegment: int32(sIN_CSEG),
	},
	87: {
		Fopcode:  int32(41),
		Fname:    __ccgo_ts + 19237,
		Fsegment: int32(sIN_CSEG),
	},
	88: {
		Fopcode:  int32(133),
		Fname:    __ccgo_ts + 19244,
		Fsegment: int32(sIN_CSEG),
	},
	89: {
		Fopcode:  int32(47),
		Fname:    __ccgo_ts + 19253,
		Fsegment: int32(sIN_CSEG),
	},
	90: {
		Fopcode:  int32(48),
		Fname:    __ccgo_ts + 19257,
		Fsegment: int32(sIN_CSEG),
	},
	91: {
		Fopcode:  int32(32),
		Fname:    __ccgo_ts + 19262,
		Fsegment: int32(sIN_CSEG),
	},
	92: {
		Fopcode:  int32(73),
		Fname:    __ccgo_ts + 19268,
		Fsegment: int32(sIN_CSEG),
	},
	93: {
		Fopcode:  int32(74),
		Fname:    __ccgo_ts + 19273,
		Fsegment: int32(sIN_CSEG),
	},
	94: {
		Fopcode:  int32(104),
		Fname:    __ccgo_ts + 19282,
		Fsegment: int32(sIN_CSEG),
	},
	95: {
		Fopcode:  int32(103),
		Fname:    __ccgo_ts + 19287,
		Fsegment: int32(sIN_CSEG),
	},
	96: {
		Fopcode:  int32(65),
		Fname:    __ccgo_ts + 19293,
		Fsegment: int32(sIN_CSEG),
	},
	97: {
		Fopcode:  int32(69),
		Fname:    __ccgo_ts + 19297,
		Fsegment: int32(sIN_CSEG),
	},
	98: {
		Fopcode:  int32(68),
		Fname:    __ccgo_ts + 19307,
		Fsegment: int32(sIN_CSEG),
	},
	99: {
		Fopcode:  int32(66),
		Fname:    __ccgo_ts + 19317,
		Fsegment: int32(sIN_CSEG),
	},
	100: {
		Fopcode:  int32(71),
		Fname:    __ccgo_ts + 19321,
		Fsegment: int32(sIN_CSEG),
	},
	101: {
		Fopcode:  int32(70),
		Fname:    __ccgo_ts + 19331,
		Fsegment: int32(sIN_CSEG),
	},
	102: {
		Fopcode:  int32(94),
		Fname:    __ccgo_ts + 19341,
		Fsegment: int32(sIN_CSEG),
	},
	103: {
		Fopcode:  int32(93),
		Fname:    __ccgo_ts + 19350,
		Fsegment: int32(sIN_CSEG),
	},
	104: {
		Fopcode:  int32(102),
		Fname:    __ccgo_ts + 19359,
		Fsegment: int32(sIN_CSEG),
	},
	105: {
		Fopcode:  int32(101),
		Fname:    __ccgo_ts + 19364,
		Fsegment: int32(sIN_CSEG),
	},
	106: {
		Fopcode:  int32(72),
		Fname:    __ccgo_ts + 19370,
		Fsegment: int32(sIN_CSEG),
	},
	107: {
		Fopcode:  int32(88),
		Fname:    __ccgo_ts + 19375,
		Fsegment: int32(sIN_CSEG),
	},
	108: {
		Fopcode:  int32(20),
		Fname:    __ccgo_ts + 19382,
		Fsegment: int32(sIN_CSEG),
	},
	109: {
		Fopcode:  int32(19),
		Fname:    __ccgo_ts + 19391,
		Fsegment: int32(sIN_CSEG),
	},
	110: {
		Fopcode:  int32(22),
		Fname:    __ccgo_ts + 19400,
		Fsegment: int32(sIN_CSEG),
	},
	111: {
		Fopcode:  int32(21),
		Fname:    __ccgo_ts + 19411,
		Fsegment: int32(sIN_CSEG),
	},
	112: {
		Fopcode:  int32(67),
		Fname:    __ccgo_ts + 19422,
		Fsegment: int32(sIN_CSEG),
	},
	113: {
		Fopcode:  int32(44),
		Fname:    __ccgo_ts + 19427,
		Fsegment: int32(sIN_CSEG),
	},
	114: {
		Fname: __ccgo_ts + 19433,
	},
	115: {
		Fopcode:  int32(16),
		Fname:    __ccgo_ts + 19441,
		Fsegment: int32(sIN_CSEG),
	},
	116: {
		Fopcode:  int32(23),
		Fname:    __ccgo_ts + 19450,
		Fsegment: int32(sIN_CSEG),
	},
	117: {
		Fopcode:  int32(15),
		Fname:    __ccgo_ts + 19457,
		Fsegment: int32(sIN_CSEG),
	},
	118: {
		Fopcode:  int32(18),
		Fname:    __ccgo_ts + 19466,
		Fsegment: int32(sIN_CSEG),
	},
	119: {
		Fopcode:  int32(17),
		Fname:    __ccgo_ts + 19477,
		Fsegment: int32(sIN_CSEG),
	},
	120: {
		Fopcode:  int32(24),
		Fname:    __ccgo_ts + 19488,
		Fsegment: int32(sIN_CSEG),
	},
	121: {
		Fopcode:  int32(79),
		Fname:    __ccgo_ts + 19495,
		Fsegment: int32(sIN_CSEG),
	},
	122: {
		Fopcode:  int32(80),
		Fname:    __ccgo_ts + 19499,
		Fsegment: int32(sIN_CSEG),
	},
	123: {
		Fopcode:  int32(132),
		Fname:    __ccgo_ts + 19507,
		Fsegment: int32(sIN_CSEG),
	},
	124: {
		Fopcode:  int32(131),
		Fname:    __ccgo_ts + 19516,
		Fsegment: int32(sIN_CSEG),
	},
	125: {
		Fopcode:  int32(129),
		Fname:    __ccgo_ts + 7672,
		Fsegment: int32(sIN_CSEG),
	},
	126: {
		Fopcode:  int32(123),
		Fname:    __ccgo_ts + 19525,
		Fsegment: int32(sIN_CSEG),
	},
	127: {
		Fopcode:  int32(135),
		Fname:    __ccgo_ts + 19534,
		Fsegment: int32(sIN_CSEG),
	},
	128: {
		Fopcode:  int32(122),
		Fname:    __ccgo_ts + 19543,
		Fsegment: int32(sIN_CSEG),
	},
	129: {
		Fopcode:  int32(76),
		Fname:    __ccgo_ts + 19554,
		Fsegment: int32(sIN_CSEG),
	},
	130: {
		Fopcode:  int32(77),
		Fname:    __ccgo_ts + 19559,
		Fsegment: int32(sIN_CSEG),
	},
	131: {
		Fopcode:  int32(75),
		Fname:    __ccgo_ts + 19568,
		Fsegment: int32(sIN_CSEG),
	},
	132: {
		Fopcode:  int32(35),
		Fname:    __ccgo_ts + 19573,
		Fsegment: int32(sIN_CSEG),
	},
	133: {
		Fopcode:  int32(83),
		Fname:    __ccgo_ts + 19578,
		Fsegment: int32(sIN_CSEG),
	},
	134: {
		Fopcode:  int32(91),
		Fname:    __ccgo_ts + 19582,
		Fsegment: int32(sIN_CSEG),
	},
	135: {
		Fopcode:  int32(90),
		Fname:    __ccgo_ts + 19587,
		Fsegment: int32(sIN_CSEG),
	},
	136: {
		Fopcode:  int32(89),
		Fname:    __ccgo_ts + 19596,
		Fsegment: int32(sIN_CSEG),
	},
	137: {
		Fopcode:  int32(92),
		Fname:    __ccgo_ts + 19605,
		Fsegment: int32(sIN_CSEG),
	},
}

func init() {
	p := unsafe.Pointer(&opcodelist)
	*(*uintptr)(unsafe.Add(p, 24)) = __ccgo_fp(noop)
	*(*uintptr)(unsafe.Add(p, 56)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 88)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 120)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 152)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 184)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 216)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 248)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 280)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 312)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 344)) = __ccgo_fp(do_call)
	*(*uintptr)(unsafe.Add(p, 376)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 408)) = __ccgo_fp(do_case)
	*(*uintptr)(unsafe.Add(p, 440)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 472)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 504)) = __ccgo_fp(noop)
	*(*uintptr)(unsafe.Add(p, 536)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 568)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 600)) = __ccgo_fp(noop)
	*(*uintptr)(unsafe.Add(p, 632)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 664)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 696)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 728)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 760)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 792)) = __ccgo_fp(do_dump)
	*(*uintptr)(unsafe.Add(p, 824)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 856)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 888)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 920)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 952)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 984)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 1016)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 1048)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 1080)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 1112)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 1144)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 1176)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 1208)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 1240)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 1272)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 1304)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 1336)) = __ccgo_fp(do_jump)
	*(*uintptr)(unsafe.Add(p, 1368)) = __ccgo_fp(do_jump)
	*(*uintptr)(unsafe.Add(p, 1400)) = __ccgo_fp(do_jump)
	*(*uintptr)(unsafe.Add(p, 1432)) = __ccgo_fp(do_jump)
	*(*uintptr)(unsafe.Add(p, 1464)) = __ccgo_fp(do_jump)
	*(*uintptr)(unsafe.Add(p, 1496)) = __ccgo_fp(do_jump)
	*(*uintptr)(unsafe.Add(p, 1528)) = __ccgo_fp(do_jump)
	*(*uintptr)(unsafe.Add(p, 1560)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 1592)) = __ccgo_fp(do_jump)
	*(*uintptr)(unsafe.Add(p, 1624)) = __ccgo_fp(do_jump)
	*(*uintptr)(unsafe.Add(p, 1656)) = __ccgo_fp(do_jump)
	*(*uintptr)(unsafe.Add(p, 1688)) = __ccgo_fp(do_jump)
	*(*uintptr)(unsafe.Add(p, 1720)) = __ccgo_fp(do_jump)
	*(*uintptr)(unsafe.Add(p, 1752)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 1784)) = __ccgo_fp(do_jump)
	*(*uintptr)(unsafe.Add(p, 1816)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 1848)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 1880)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 1912)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 1944)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 1976)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 2008)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 2040)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 2072)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 2104)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 2136)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 2168)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 2200)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 2232)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 2264)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 2296)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 2328)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 2360)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 2392)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 2424)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 2456)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 2488)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 2520)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 2552)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 2584)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 2616)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 2648)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 2680)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 2712)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 2744)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 2776)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 2808)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 2840)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 2872)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 2904)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 2936)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 2968)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 3000)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 3032)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 3064)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 3096)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 3128)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 3160)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 3192)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 3224)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 3256)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 3288)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 3320)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 3352)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 3384)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 3416)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 3448)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 3480)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 3512)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 3544)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 3576)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 3608)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 3640)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 3672)) = __ccgo_fp(noop)
	*(*uintptr)(unsafe.Add(p, 3704)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 3736)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 3768)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 3800)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 3832)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 3864)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 3896)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 3928)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 3960)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 3992)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 4024)) = __ccgo_fp(do_switch)
	*(*uintptr)(unsafe.Add(p, 4056)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 4088)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 4120)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 4152)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 4184)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 4216)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 4248)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 4280)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 4312)) = __ccgo_fp(parm1)
	*(*uintptr)(unsafe.Add(p, 4344)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 4376)) = __ccgo_fp(parm0)
	*(*uintptr)(unsafe.Add(p, 4408)) = __ccgo_fp(parm1)
}

func findopcode(tls *libc.TLS, instr uintptr, maxlen int32) (r int32) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var cmp, high, low, mid int32
	var v1 bool
	var _ /* str at bp+0 */ [30]int8
	_, _, _, _, _ = cmp, high, low, mid, v1
	if maxlen >= int32(MAX_INSTR_LEN) {
		return 0
	}
	libc.Xstrncpy(tls, bp, instr, libc.Uint64FromInt32(maxlen))
	(*(*[30]int8)(__ccgo_ptr(bp)))[maxlen] = int8('\000') /* make sure the string is zero terminated */
	/* look up the instruction with a binary search
	 * the assembler is case insensitive to instructions (but case sensitive
	 * to symbols)
	 */
	low = int32(1) /* entry 0 is reserved (for "not found") */
	high = libc.Int32FromUint64(libc.Uint64FromInt64(4416)/libc.Uint64FromInt64(32) - libc.Uint64FromInt32(1))
	for low < high {
		mid = (low + high) / int32(2)
		if v1 = opcodelist[mid].Fname != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+19612, __ccgo_ts+18532, int32(551), uintptr(unsafe.Pointer(&__func__129)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		cmp = libc.Xstrcasecmp(tls, bp, opcodelist[mid].Fname)
		if cmp > 0 {
			low = mid + int32(1)
		} else {
			high = mid
		}
	} /* while */
	if v1 = low == high; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+19639, __ccgo_ts+18532, int32(559), uintptr(unsafe.Pointer(&__func__129)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if libc.Xstrcasecmp(tls, bp, opcodelist[low].Fname) == 0 {
		return low
	} /* found */
	return 0 /* not found, return special index */
}

var __func__129 = [11]int8{'f', 'i', 'n', 'd', 'o', 'p', 'c', 'o', 'd', 'e'}

func assembleImage(tls *libc.TLS, fout uintptr, fin uintptr) (r int32) {
	bp := tls.Alloc(480)
	defer tls.Free(480)
	var constptr, instr, nativelist, params, sym, v1, v20 uintptr
	var i, lindex, match, numlibraries, numnatives, numpublics, numpubvars, numtags, padding, pass, size, v8, v9 int32
	var mainaddr cell
	var nameofs, nametablesize int64
	var v2 bool
	var _ /* alias at bp+322 */ [64]int8
	var _ /* alias at bp+386 */ [64]int8
	var _ /* count at bp+320 */ int16_t
	var _ /* func at bp+56 */ AMX_FUNCSTUBNT
	var _ /* hdr at bp+0 */ AMX_HEADER
	var _ /* line at bp+64 */ [256]int8
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = constptr, i, instr, lindex, mainaddr, match, nameofs, nametablesize, nativelist, numlibraries, numnatives, numpublics, numpubvars, numtags, padding, params, pass, size, sym, v1, v2, v20, v8, v9
	fcurrent = int16(-int32(1))
	/* verify that the opcode list is sorted (skip entry 1; it is reserved
	 * for a non-existant opcode)
	 */
	if v2 = opcodelist[int32(1)].Fname != libc.UintptrFromInt32(0); !v2 {
		libc.X__assert_fail(tls, __ccgo_ts+19661, __ccgo_ts+18532, int32(597), uintptr(unsafe.Pointer(&__func__130)))
	}
	_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
	i = int32(2)
	for {
		if !(libc.Uint64FromInt32(i) < libc.Uint64FromInt64(4416)/libc.Uint64FromInt64(32)) {
			break
		}
		if v2 = opcodelist[i].Fname != libc.UintptrFromInt32(0); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+19686, __ccgo_ts+18532, int32(599), uintptr(unsafe.Pointer(&__func__130)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if v2 = libc.Xstrcasecmp(tls, opcodelist[i].Fname, opcodelist[i-int32(1)].Fname) > 0; !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+19711, __ccgo_ts+18532, int32(600), uintptr(unsafe.Pointer(&__func__130)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		goto _3
	_3:
		;
		i = i + 1
	} /* for */
	writeerror = FALSE
	nametablesize = int64(2)
	numpublics = 0
	numnatives = 0
	numpubvars = 0
	mainaddr = -int32(1)
	/* count number of public and native functions and public variables */
	sym = glbtab.Fnext
	for {
		if !(sym != libc.UintptrFromInt32(0)) {
			break
		}
		match = 0
		if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN) {
			if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uNATIVE2) != 0 && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uREAD2) != 0 && (*symbol)(unsafe.Pointer(sym)).Faddr >= 0 {
				numnatives = numnatives + 1
				v8 = numnatives
				match = v8
			}
			if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uPUBLIC2) != 0 && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uDEFINE2) != 0 {
				numpublics = numpublics + 1
				v8 = numpublics
				match = v8
			}
			if libc.Xstrcmp(tls, sym+16, __ccgo_ts+4687) == 0 {
				if v2 = int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == sGLOBAL; !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+4291, __ccgo_ts+18532, int32(619), uintptr(unsafe.Pointer(&__func__130)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				mainaddr = (*symbol)(unsafe.Pointer(sym)).Faddr
			} /* if */
		} else {
			if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iVARIABLE) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iARRAY) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFARRAY) {
				if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uPUBLIC2) != 0 && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&(libc.Int32FromInt32(uREAD2)|libc.Int32FromInt32(uWRITTEN2)) != 0 {
					numpubvars = numpubvars + 1
					v8 = numpubvars
					match = v8
				}
			}
		} /* if */
		if match != 0 {
			if v2 = sym != libc.UintptrFromInt32(0); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+18532, int32(628), uintptr(unsafe.Pointer(&__func__130)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uNATIVE2) == 0 || !(lookup_alias(tls, bp+322, sym+16) != 0) {
				if v2 = libc.Xstrlen(tls, sym+16) <= uint64(sNAMEMAX); !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+19762, __ccgo_ts+18532, int32(630), uintptr(unsafe.Pointer(&__func__130)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				libc.Xstrcpy(tls, bp+322, sym+16)
			} /* if */
			nametablesize = libc.Int64FromUint64(uint64(nametablesize) + (libc.Xstrlen(tls, bp+322) + libc.Uint64FromInt32(1)))
		} /* if */
		goto _6
	_6:
		;
		sym = (*symbol)(unsafe.Pointer(sym)).Fnext
	} /* for */
	if v2 = numnatives == ntv_funcid; !v2 {
		libc.X__assert_fail(tls, __ccgo_ts+19790, __ccgo_ts+18532, int32(636), uintptr(unsafe.Pointer(&__func__130)))
	}
	_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
	/* count number of libraries */
	numlibraries = 0
	if pc_addlibtable != 0 {
		constptr = libname_tab.Fnext
		for {
			if !(constptr != libc.UintptrFromInt32(0)) {
				break
			}
			if (*constvalue)(unsafe.Pointer(constptr)).Fvalue > 0 {
				if v2 = libc.Xstrlen(tls, constptr+8) > uint64(0); !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+19813, __ccgo_ts+18532, int32(643), uintptr(unsafe.Pointer(&__func__130)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				numlibraries = numlibraries + 1
				nametablesize = libc.Int64FromUint64(uint64(nametablesize) + (libc.Xstrlen(tls, constptr+8) + libc.Uint64FromInt32(1)))
			} /* if */
			goto _14
		_14:
			;
			constptr = (*constvalue)(unsafe.Pointer(constptr)).Fnext
		} /* for */
	} /* if */
	/* count number of public tags */
	numtags = 0
	constptr = tagname_tab.Fnext
	for {
		if !(constptr != libc.UintptrFromInt32(0)) {
			break
		}
		if libc.Uint64FromInt32((*constvalue)(unsafe.Pointer(constptr)).Fvalue)&uint64(0x80000000) != uint64(0) {
			if v2 = libc.Xstrlen(tls, constptr+8) > uint64(0); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+19813, __ccgo_ts+18532, int32(654), uintptr(unsafe.Pointer(&__func__130)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			numtags = numtags + 1
			nametablesize = libc.Int64FromUint64(uint64(nametablesize) + (libc.Xstrlen(tls, constptr+8) + libc.Uint64FromInt32(1)))
		} /* if */
		goto _16
	_16:
		;
		constptr = (*constvalue)(unsafe.Pointer(constptr)).Fnext
	} /* for */
	/* pad the header to sc_dataalign
	 * => thereby the code segment is aligned
	 * => since the code segment is padded to a sc_dataalign boundary, the data segment is aligned
	 * => and thereby the stack top is aligned too
	 */
	if v2 = sc_dataalign != 0; !v2 {
		libc.X__assert_fail(tls, __ccgo_ts+11631, __ccgo_ts+18532, int32(665), uintptr(unsafe.Pointer(&__func__130)))
	}
	_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
	padding = libc.Int32FromUint64(libc.Uint64FromInt32(sc_dataalign) - (libc.Uint64FromInt64(56)+libc.Uint64FromInt64(nametablesize))%libc.Uint64FromInt32(sc_dataalign))
	if padding == sc_dataalign {
		padding = 0
	}
	/* write the abstract machine header */
	libc.Xmemset(tls, bp, 0, uint64(56))
	(*(*AMX_HEADER)(__ccgo_ptr(bp))).Fmagic = libc.Uint16FromInt32(AMX_MAGIC1)
	(*(*AMX_HEADER)(__ccgo_ptr(bp))).Ffile_version = int8(CUR_FILE_VERSION)
	(*(*AMX_HEADER)(__ccgo_ptr(bp))).Famx_version = int8(MIN_AMX_VERSION)
	(*(*AMX_HEADER)(__ccgo_ptr(bp))).Fflags = int16(sc_debug & libc.Int32FromInt32(sSYMBOLIC))
	if sc_compress != 0 {
		v20 = bp + 8
		*(*int16_t)(unsafe.Pointer(v20)) = int16_t(int32(*(*int16_t)(unsafe.Pointer(v20))) | libc.Int32FromInt32(AMX_FLAG_COMPACT1))
	}
	if sc_debug == 0 {
		v20 = bp + 8
		*(*int16_t)(unsafe.Pointer(v20)) = int16_t(int32(*(*int16_t)(unsafe.Pointer(v20))) | libc.Int32FromInt32(AMX_FLAG_NOCHECKS1))
	}
	(*(*AMX_HEADER)(__ccgo_ptr(bp))).Fdefsize = int16(8)
	(*(*AMX_HEADER)(__ccgo_ptr(bp))).Fpublics = int32(56) /* public table starts right after the header */
	(*(*AMX_HEADER)(__ccgo_ptr(bp))).Fnatives = libc.Int32FromUint64(libc.Uint64FromInt32((*(*AMX_HEADER)(__ccgo_ptr(bp))).Fpublics) + libc.Uint64FromInt32(numpublics)*uint64(8))
	(*(*AMX_HEADER)(__ccgo_ptr(bp))).Flibraries = libc.Int32FromUint64(libc.Uint64FromInt32((*(*AMX_HEADER)(__ccgo_ptr(bp))).Fnatives) + libc.Uint64FromInt32(numnatives)*uint64(8))
	(*(*AMX_HEADER)(__ccgo_ptr(bp))).Fpubvars = libc.Int32FromUint64(libc.Uint64FromInt32((*(*AMX_HEADER)(__ccgo_ptr(bp))).Flibraries) + libc.Uint64FromInt32(numlibraries)*uint64(8))
	(*(*AMX_HEADER)(__ccgo_ptr(bp))).Ftags = libc.Int32FromUint64(libc.Uint64FromInt32((*(*AMX_HEADER)(__ccgo_ptr(bp))).Fpubvars) + libc.Uint64FromInt32(numpubvars)*uint64(8))
	(*(*AMX_HEADER)(__ccgo_ptr(bp))).Fnametable = libc.Int32FromUint64(libc.Uint64FromInt32((*(*AMX_HEADER)(__ccgo_ptr(bp))).Ftags) + libc.Uint64FromInt32(numtags)*uint64(8))
	(*(*AMX_HEADER)(__ccgo_ptr(bp))).Fcod = int32(int64((*(*AMX_HEADER)(__ccgo_ptr(bp))).Fnametable) + nametablesize + int64(padding))
	(*(*AMX_HEADER)(__ccgo_ptr(bp))).Fdat = (*(*AMX_HEADER)(__ccgo_ptr(bp))).Fcod + code_idx
	(*(*AMX_HEADER)(__ccgo_ptr(bp))).Fhea = libc.Int32FromUint64(libc.Uint64FromInt32((*(*AMX_HEADER)(__ccgo_ptr(bp))).Fdat) + libc.Uint64FromInt32(glb_declared)*uint64(4))
	(*(*AMX_HEADER)(__ccgo_ptr(bp))).Fstp = libc.Int32FromUint64(libc.Uint64FromInt32((*(*AMX_HEADER)(__ccgo_ptr(bp))).Fhea) + libc.Uint64FromInt32(sc_stksize)*uint64(4))
	(*(*AMX_HEADER)(__ccgo_ptr(bp))).Fcip = mainaddr
	(*(*AMX_HEADER)(__ccgo_ptr(bp))).Fsize = (*(*AMX_HEADER)(__ccgo_ptr(bp))).Fhea /* preset, this is incorrect in case of compressed output */
	pc_writebin(tls, fout, bp, int32(56))
	/* dump zeros up to the rest of the header, so that we can easily "seek" */
	nameofs = int64(56)
	for {
		if !(nameofs < int64((*(*AMX_HEADER)(__ccgo_ptr(bp))).Fcod)) {
			break
		}
		libc.Xputc(tls, 0, fout)
		goto _21
	_21:
		;
		nameofs = nameofs + 1
	}
	nameofs = libc.Int64FromUint64(libc.Uint64FromInt32((*(*AMX_HEADER)(__ccgo_ptr(bp))).Fnametable) + uint64(2))
	/* write the public functions table */
	*(*int16_t)(__ccgo_ptr(bp + 320)) = 0
	sym = glbtab.Fnext
	for {
		if !(sym != libc.UintptrFromInt32(0)) {
			break
		}
		if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN) && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uPUBLIC2) != 0 && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uDEFINE2) != 0 {
			if v2 = int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == sGLOBAL; !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+4291, __ccgo_ts+18532, int32(706), uintptr(unsafe.Pointer(&__func__130)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			(*(*AMX_FUNCSTUBNT)(__ccgo_ptr(bp + 56))).Faddress = libc.Uint32FromInt32((*symbol)(unsafe.Pointer(sym)).Faddr)
			(*(*AMX_FUNCSTUBNT)(__ccgo_ptr(bp + 56))).Fnameofs = libc.Uint32FromInt64(nameofs)
			pc_resetbin(tls, fout, libc.Int64FromUint64(libc.Uint64FromInt32((*(*AMX_HEADER)(__ccgo_ptr(bp))).Fpublics)+libc.Uint64FromInt16(*(*int16_t)(__ccgo_ptr(bp + 320)))*uint64(8)))
			pc_writebin(tls, fout, bp+56, int32(8))
			pc_resetbin(tls, fout, nameofs)
			pc_writebin(tls, fout, sym+16, libc.Int32FromUint64(libc.Xstrlen(tls, sym+16)+uint64(1)))
			nameofs = libc.Int64FromUint64(uint64(nameofs) + (libc.Xstrlen(tls, sym+16) + libc.Uint64FromInt32(1)))
			*(*int16_t)(__ccgo_ptr(bp + 320)) = *(*int16_t)(__ccgo_ptr(bp + 320)) + 1
		} /* if */
		goto _22
	_22:
		;
		sym = (*symbol)(unsafe.Pointer(sym)).Fnext
	} /* for */
	/* write the natives table */
	/* The native functions must be written in sorted order. (They are
	 * sorted on their "id", not on their name). A nested loop to find
	 * each successive function would be an O(n^2) operation. But we
	 * do not really need to sort, because the native function id's
	 * are sequential and there are no duplicates. So we first walk
	 * through the complete symbol list and store a pointer to every
	 * native function of interest in a temporary table, where its id
	 * serves as the index in the table. Now we can walk the table and
	 * have all native functions in sorted order.
	 */
	if numnatives > 0 {
		nativelist = libc.Xmalloc(tls, libc.Uint64FromInt32(numnatives)*uint64(8))
		if nativelist == libc.UintptrFromInt32(0) {
			error1(tls, int32(103), 0)
		} /* insufficient memory */
		libc.Xmemset(tls, nativelist, 0, libc.Uint64FromInt32(numnatives)*uint64(8)) /* for NULL checking */
		sym = glbtab.Fnext
		for {
			if !(sym != libc.UintptrFromInt32(0)) {
				break
			}
			if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN) && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uNATIVE2) != 0 && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uREAD2) != 0 && (*symbol)(unsafe.Pointer(sym)).Faddr >= 0 {
				if v2 = (*symbol)(unsafe.Pointer(sym)).Faddr < numnatives; !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+19838, __ccgo_ts+18532, int32(742), uintptr(unsafe.Pointer(&__func__130)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				*(*uintptr)(__ccgo_ptr(nativelist + uintptr((*symbol)(unsafe.Pointer(sym)).Faddr)*8)) = sym
			} /* if */
			goto _24
		_24:
			;
			sym = (*symbol)(unsafe.Pointer(sym)).Fnext
		} /* for */
		*(*int16_t)(__ccgo_ptr(bp + 320)) = 0
		i = 0
		for {
			if !(i < numnatives) {
				break
			}
			sym = *(*uintptr)(__ccgo_ptr(nativelist + uintptr(i)*8))
			if v2 = sym != libc.UintptrFromInt32(0); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+3434, __ccgo_ts+18532, int32(750), uintptr(unsafe.Pointer(&__func__130)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if !(lookup_alias(tls, bp+386, sym+16) != 0) {
				if v2 = libc.Xstrlen(tls, sym+16) <= uint64(sNAMEMAX); !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+19762, __ccgo_ts+18532, int32(752), uintptr(unsafe.Pointer(&__func__130)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				libc.Xstrcpy(tls, bp+386, sym+16)
			} /* if */
			if v2 = int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == sGLOBAL; !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+4291, __ccgo_ts+18532, int32(755), uintptr(unsafe.Pointer(&__func__130)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			(*(*AMX_FUNCSTUBNT)(__ccgo_ptr(bp + 56))).Faddress = uint32(0)
			(*(*AMX_FUNCSTUBNT)(__ccgo_ptr(bp + 56))).Fnameofs = libc.Uint32FromInt64(nameofs)
			pc_resetbin(tls, fout, libc.Int64FromUint64(libc.Uint64FromInt32((*(*AMX_HEADER)(__ccgo_ptr(bp))).Fnatives)+libc.Uint64FromInt16(*(*int16_t)(__ccgo_ptr(bp + 320)))*uint64(8)))
			pc_writebin(tls, fout, bp+56, int32(8))
			pc_resetbin(tls, fout, nameofs)
			pc_writebin(tls, fout, bp+386, libc.Int32FromUint64(libc.Xstrlen(tls, bp+386)+uint64(1)))
			nameofs = libc.Int64FromUint64(uint64(nameofs) + (libc.Xstrlen(tls, bp+386) + libc.Uint64FromInt32(1)))
			*(*int16_t)(__ccgo_ptr(bp + 320)) = *(*int16_t)(__ccgo_ptr(bp + 320)) + 1
			goto _26
		_26:
			;
			i = i + 1
		} /* for */
		libc.Xfree(tls, nativelist)
	} /* if */
	/* write the libraries table */
	if pc_addlibtable != 0 {
		*(*int16_t)(__ccgo_ptr(bp + 320)) = 0
		constptr = libname_tab.Fnext
		for {
			if !(constptr != libc.UintptrFromInt32(0)) {
				break
			}
			if (*constvalue)(unsafe.Pointer(constptr)).Fvalue > 0 {
				if v2 = libc.Xstrlen(tls, constptr+8) > uint64(0); !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+19813, __ccgo_ts+18532, int32(777), uintptr(unsafe.Pointer(&__func__130)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				(*(*AMX_FUNCSTUBNT)(__ccgo_ptr(bp + 56))).Faddress = uint32(0)
				(*(*AMX_FUNCSTUBNT)(__ccgo_ptr(bp + 56))).Fnameofs = libc.Uint32FromInt64(nameofs)
				pc_resetbin(tls, fout, libc.Int64FromUint64(libc.Uint64FromInt32((*(*AMX_HEADER)(__ccgo_ptr(bp))).Flibraries)+libc.Uint64FromInt16(*(*int16_t)(__ccgo_ptr(bp + 320)))*uint64(8)))
				pc_writebin(tls, fout, bp+56, int32(8))
				pc_resetbin(tls, fout, nameofs)
				pc_writebin(tls, fout, constptr+8, libc.Int32FromUint64(libc.Xstrlen(tls, constptr+8)+uint64(1)))
				nameofs = libc.Int64FromUint64(uint64(nameofs) + (libc.Xstrlen(tls, constptr+8) + libc.Uint64FromInt32(1)))
				*(*int16_t)(__ccgo_ptr(bp + 320)) = *(*int16_t)(__ccgo_ptr(bp + 320)) + 1
			} /* if */
			goto _30
		_30:
			;
			constptr = (*constvalue)(unsafe.Pointer(constptr)).Fnext
		} /* for */
	} /* if */
	/* write the public variables table */
	*(*int16_t)(__ccgo_ptr(bp + 320)) = 0
	sym = glbtab.Fnext
	for {
		if !(sym != libc.UintptrFromInt32(0)) {
			break
		}
		if (int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iVARIABLE) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iARRAY) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFARRAY)) && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uPUBLIC2) != 0 && int32((*symbol)(unsafe.Pointer(sym)).Fusage)&(libc.Int32FromInt32(uREAD2)|libc.Int32FromInt32(uWRITTEN2)) != 0 {
			if v2 = int32((*symbol)(unsafe.Pointer(sym)).Fusage)&int32(uDEFINE2) != 0; !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+19861, __ccgo_ts+18532, int32(799), uintptr(unsafe.Pointer(&__func__130)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if v2 = int32((*symbol)(unsafe.Pointer(sym)).Fvclass) == sGLOBAL; !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+4291, __ccgo_ts+18532, int32(800), uintptr(unsafe.Pointer(&__func__130)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			(*(*AMX_FUNCSTUBNT)(__ccgo_ptr(bp + 56))).Faddress = libc.Uint32FromInt32((*symbol)(unsafe.Pointer(sym)).Faddr)
			(*(*AMX_FUNCSTUBNT)(__ccgo_ptr(bp + 56))).Fnameofs = libc.Uint32FromInt64(nameofs)
			pc_resetbin(tls, fout, libc.Int64FromUint64(libc.Uint64FromInt32((*(*AMX_HEADER)(__ccgo_ptr(bp))).Fpubvars)+libc.Uint64FromInt16(*(*int16_t)(__ccgo_ptr(bp + 320)))*uint64(8)))
			pc_writebin(tls, fout, bp+56, int32(8))
			pc_resetbin(tls, fout, nameofs)
			pc_writebin(tls, fout, sym+16, libc.Int32FromUint64(libc.Xstrlen(tls, sym+16)+uint64(1)))
			nameofs = libc.Int64FromUint64(uint64(nameofs) + (libc.Xstrlen(tls, sym+16) + libc.Uint64FromInt32(1)))
			*(*int16_t)(__ccgo_ptr(bp + 320)) = *(*int16_t)(__ccgo_ptr(bp + 320)) + 1
		} /* if */
		goto _32
	_32:
		;
		sym = (*symbol)(unsafe.Pointer(sym)).Fnext
	} /* for */
	/* write the public tagnames table */
	*(*int16_t)(__ccgo_ptr(bp + 320)) = 0
	constptr = tagname_tab.Fnext
	for {
		if !(constptr != libc.UintptrFromInt32(0)) {
			break
		}
		if libc.Uint64FromInt32((*constvalue)(unsafe.Pointer(constptr)).Fvalue)&uint64(0x80000000) != uint64(0) {
			if v2 = libc.Xstrlen(tls, constptr+8) > uint64(0); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+19813, __ccgo_ts+18532, int32(820), uintptr(unsafe.Pointer(&__func__130)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			(*(*AMX_FUNCSTUBNT)(__ccgo_ptr(bp + 56))).Faddress = uint32(libc.Uint64FromInt32((*constvalue)(unsafe.Pointer(constptr)).Fvalue) & ^libc.Uint64FromUint64(0x80000000))
			(*(*AMX_FUNCSTUBNT)(__ccgo_ptr(bp + 56))).Fnameofs = libc.Uint32FromInt64(nameofs)
			pc_resetbin(tls, fout, libc.Int64FromUint64(libc.Uint64FromInt32((*(*AMX_HEADER)(__ccgo_ptr(bp))).Ftags)+libc.Uint64FromInt16(*(*int16_t)(__ccgo_ptr(bp + 320)))*uint64(8)))
			pc_writebin(tls, fout, bp+56, int32(8))
			pc_resetbin(tls, fout, nameofs)
			pc_writebin(tls, fout, constptr+8, libc.Int32FromUint64(libc.Xstrlen(tls, constptr+8)+uint64(1)))
			nameofs = libc.Int64FromUint64(uint64(nameofs) + (libc.Xstrlen(tls, constptr+8) + libc.Uint64FromInt32(1)))
			*(*int16_t)(__ccgo_ptr(bp + 320)) = *(*int16_t)(__ccgo_ptr(bp + 320)) + 1
		} /* if */
		goto _35
	_35:
		;
		constptr = (*constvalue)(unsafe.Pointer(constptr)).Fnext
	} /* for */
	/* write the "maximum name length" field in the name table */
	if v2 = nameofs == int64((*(*AMX_HEADER)(__ccgo_ptr(bp))).Fnametable)+nametablesize; !v2 {
		libc.X__assert_fail(tls, __ccgo_ts+19887, __ccgo_ts+18532, int32(837), uintptr(unsafe.Pointer(&__func__130)))
	}
	_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
	pc_resetbin(tls, fout, int64((*(*AMX_HEADER)(__ccgo_ptr(bp))).Fnametable))
	*(*int16_t)(__ccgo_ptr(bp + 320)) = int16(sNAMEMAX)
	pc_writebin(tls, fout, bp+320, int32(2))
	pc_resetbin(tls, fout, int64((*(*AMX_HEADER)(__ccgo_ptr(bp))).Fcod))
	/* First pass: relocate all labels */
	/* This pass is necessary because the code addresses of labels is only known
	 * after the peephole optimization flag. Labels can occur inside expressions
	 * (e.g. the conditional operator), which are optimized.
	 */
	lbltab = libc.UintptrFromInt32(0)
	if sc_labnum > 0 {
		/* only very short programs have zero labels; no first pass is needed
		 * if there are no labels */
		lbltab = libc.Xmalloc(tls, libc.Uint64FromInt32(sc_labnum)*uint64(4))
		if lbltab == libc.UintptrFromInt32(0) {
			error1(tls, int32(103), 0)
		} /* insufficient memory */
		codeindex = 0
		pc_resetasm(tls, fin)
		for pc_readasm(tls, fin, bp+64, int32(256)) != libc.UintptrFromInt32(0) {
			stripcomment(tls, bp+64)
			instr = skipwhitespace(tls, bp+64)
			/* ignore empty lines */
			if int32(*(*int8)(__ccgo_ptr(instr))) == int32('\000') {
				continue
			}
			if libc.Xtolower(tls, int32(*(*int8)(__ccgo_ptr(instr)))) == int32('l') && int32(*(*int8)(__ccgo_ptr(instr + libc.UintptrFromInt32(1)))) == int32('.') {
				lindex = libc.Int32FromUint32(hex2long(tls, instr+uintptr(2), nil))
				if v2 = lindex >= 0 && lindex < sc_labnum; !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+19924, __ccgo_ts+18532, int32(868), uintptr(unsafe.Pointer(&__func__130)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				*(*cell)(__ccgo_ptr(lbltab + uintptr(lindex)*4)) = codeindex
			} else {
				/* get to the end of the instruction (make use of the '\n' that fgets()
				 * added at the end of the line; this way we will *always* drop on a
				 * whitespace character) */
				params = instr
				for {
					if v2 = int32(*(*int8)(__ccgo_ptr(params))) != int32('\000'); v2 {
						v8 = int32(*(*int8)(__ccgo_ptr(params)))
						v9 = libc.BoolInt32(v8 == int32(' ') || libc.Uint32FromInt32(v8)-uint32('\t') < uint32(5))
						goto _42
					_42:
					}
					if !(v2 && !(v9 != 0)) {
						break
					}
					/* nothing */
					goto _39
				_39:
					;
					params = params + 1
				}
				if v2 = params > instr; !v2 {
					libc.X__assert_fail(tls, __ccgo_ts+19954, __ccgo_ts+18532, int32(876), uintptr(unsafe.Pointer(&__func__130)))
				}
				_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
				i = findopcode(tls, instr, int32(int64(params)-int64(instr)))
				if opcodelist[i].Fname == libc.UintptrFromInt32(0) {
					*(*int8)(__ccgo_ptr(params)) = int8('\000')
					error1(tls, int32(104), libc.VaList(bp+464, instr)) /* invalid assembler instruction */
				} /* if */
				if opcodelist[i].Fsegment == int32(sIN_CSEG) {
					codeindex = codeindex + (*(*func(*libc.TLS, uintptr, uintptr, cell) cell)(unsafe.Pointer(&struct{ uintptr }{opcodelist[i].Ffunc1})))(tls, libc.UintptrFromInt32(0), skipwhitespace(tls, params), opcodelist[i].Fopcode)
				}
			} /* if */
		} /* while */
	} /* if */
	/* Second pass (actually 2 more passes, one for all code and one for all data) */
	bytes_in = 0
	bytes_out = 0
	pass = int32(sIN_CSEG)
	for {
		if !(pass <= int32(sIN_DSEG)) {
			break
		}
		pc_resetasm(tls, fin)
		for pc_readasm(tls, fin, bp+64, int32(256)) != libc.UintptrFromInt32(0) {
			stripcomment(tls, bp+64)
			instr = skipwhitespace(tls, bp+64)
			/* ignore empty lines and labels (labels have a special syntax, so these
			 * must be parsed separately) */
			if int32(*(*int8)(__ccgo_ptr(instr))) == int32('\000') || libc.Xtolower(tls, int32(*(*int8)(__ccgo_ptr(instr)))) == int32('l') && int32(*(*int8)(__ccgo_ptr(instr + libc.UintptrFromInt32(1)))) == int32('.') {
				continue
			}
			/* get to the end of the instruction (make use of the '\n' that fgets()
			 * added at the end of the line; this way we will *always* drop on a
			 * whitespace character) */
			params = instr
			for {
				if v2 = int32(*(*int8)(__ccgo_ptr(params))) != int32('\000'); v2 {
					v8 = int32(*(*int8)(__ccgo_ptr(params)))
					v9 = libc.BoolInt32(v8 == int32(' ') || libc.Uint32FromInt32(v8)-uint32('\t') < uint32(5))
					goto _49
				_49:
				}
				if !(v2 && !(v9 != 0)) {
					break
				}
				/* nothing */
				goto _46
			_46:
				;
				params = params + 1
			}
			if v2 = params > instr; !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+19954, __ccgo_ts+18532, int32(905), uintptr(unsafe.Pointer(&__func__130)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			i = findopcode(tls, instr, int32(int64(params)-int64(instr)))
			if v2 = opcodelist[i].Fname != libc.UintptrFromInt32(0); !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+19686, __ccgo_ts+18532, int32(907), uintptr(unsafe.Pointer(&__func__130)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if opcodelist[i].Fsegment == pass {
				(*(*func(*libc.TLS, uintptr, uintptr, cell) cell)(unsafe.Pointer(&struct{ uintptr }{opcodelist[i].Ffunc1})))(tls, fout, skipwhitespace(tls, params), opcodelist[i].Fopcode)
			}
		} /* while */
		goto _45
	_45:
		;
		pass = pass + 1
	} /* for */
	if bytes_out-bytes_in > 0 {
		error1(tls, int32(106), 0)
	} /* compression buffer overflow */
	if lbltab != libc.UintptrFromInt32(0) {
		libc.Xfree(tls, lbltab)
		lbltab = libc.UintptrFromInt32(0)
	} /* if */
	if sc_compress != 0 {
		(*(*AMX_HEADER)(__ccgo_ptr(bp))).Fsize = int32(pc_lengthbin(tls, fout))
	} /* get this value before appending debug info */
	if !(writeerror != 0) && sc_debug&int32(sSYMBOLIC) != 0 {
		appendDebugInfo(tls, fout)
	} /* optionally append debug file */
	if writeerror != 0 {
		error1(tls, int32(101), libc.VaList(bp+464, __ccgo_ts+19967))
	}
	/* adjust the header */
	size = (*(*AMX_HEADER)(__ccgo_ptr(bp))).Fcod /* save, the value in the header may be swapped */
	pc_resetbin(tls, fout, 0)
	pc_writebin(tls, fout, bp, int32(56))
	/* return the size of the header (including name tables, but excluding code
	 * or data sections)
	 */
	return size
}

var __func__130 = [9]int8{'a', 's', 's', 'e', 'm', 'b', 'l', 'e'}

var __func__131 = [15]int8{'a', 'p', 'p', 'e', 'n', 'd', '_', 'd', 'b', 'g', 'i', 'n', 'f', 'o'}

const AMX_FLAG_COMPACT2 = 0x04
const AMX_FLAG_NOCHECKS2 = 0x10
const AMX_MAGIC2 = 0xf1e0
const MAX_ALIAS = "sNAMEMAX"
const MAX_OPT_CAT = 4
const MAX_OPT_VARS = 4
const PUBLICTAG5 = "0x80000000Lu"
const SCPACK_TERMINATOR = ","
const sENDREORDER4 = 2
const sEXPRSTART4 = 128
const sSTARTREORDER4 = 1
const sSTG_GROW = 512
const sSTG_MAX = 20480
const uDEFINE3 = 0x01
const uNATIVE3 = 0x20
const uPUBLIC3 = 0x10
const uREAD3 = 0x02
const uWRITTEN3 = 0x04

/* generate a cross-reference report */

/*  Pawn compiler - Peephole optimizer "sequences" strings (plain
 *                   and compressed formats)
 *
 *  Copyright (c) ITB CompuPhase, 2000-2005
 *
 *  This software is provided "as-is", without any express or implied warranty.
 *  In no event will the authors be held liable for any damages arising from
 *  the use of this software.
 *
 *  Permission is granted to anyone to use this software for any purpose,
 *  including commercial applications, and to alter it and redistribute it
 *  freely, subject to the following restrictions:
 *
 *  1.  The origin of this software must not be misrepresented; you must not
 *      claim that you wrote the original software. If you use this software in
 *      a product, an acknowledgment in the product documentation would be
 *      appreciated but is not required.
 *  2.  Altered source versions must be plainly marked as such, and must not be
 *      misrepresented as being the original software.
 *  3.  This notice may not be removed or altered from any source distribution.
 */

type SEQUENCE = struct {
	Ffind     uintptr
	Freplace  uintptr
	Fsavesize int32
}

var sequences_cmp = [119]SEQUENCE{
	0: {
		Ffind:     __ccgo_ts + 20147,
		Freplace:  __ccgo_ts + 20193,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	1: {
		Ffind:     __ccgo_ts + 20222,
		Freplace:  __ccgo_ts + 20266,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	2: {
		Ffind:     __ccgo_ts + 20293,
		Freplace:  __ccgo_ts + 20337,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	3: {
		Ffind:     __ccgo_ts + 20364,
		Freplace:  __ccgo_ts + 20406,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	4: {
		Ffind:     __ccgo_ts + 20431,
		Freplace:  __ccgo_ts + 20475,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	5: {
		Ffind:     __ccgo_ts + 20502,
		Freplace:  __ccgo_ts + 20544,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	6: {
		Ffind:     __ccgo_ts + 20569,
		Freplace:  __ccgo_ts + 20614,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	7: {
		Ffind:     __ccgo_ts + 20642,
		Freplace:  __ccgo_ts + 20685,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	8: {
		Ffind:     __ccgo_ts + 20711,
		Freplace:  __ccgo_ts + 20756,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	9: {
		Ffind:     __ccgo_ts + 20784,
		Freplace:  __ccgo_ts + 20827,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	10: {
		Ffind:     __ccgo_ts + 20853,
		Freplace:  __ccgo_ts + 20896,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	11: {
		Ffind:     __ccgo_ts + 20922,
		Freplace:  __ccgo_ts + 20961,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	12: {
		Ffind:     __ccgo_ts + 20983,
		Freplace:  __ccgo_ts + 21024,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	13: {
		Ffind:     __ccgo_ts + 21039,
		Freplace:  __ccgo_ts + 21078,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	14: {
		Ffind:     __ccgo_ts + 21091,
		Freplace:  __ccgo_ts + 21131,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	15: {
		Ffind:     __ccgo_ts + 21145,
		Freplace:  __ccgo_ts + 21184,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(5))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4))),
	},
	16: {
		Ffind:     __ccgo_ts + 21209,
		Freplace:  __ccgo_ts + 21248,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(5))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4))),
	},
	17: {
		Ffind:     __ccgo_ts + 21273,
		Freplace:  __ccgo_ts + 21311,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(5))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4))),
	},
	18: {
		Ffind:     __ccgo_ts + 21335,
		Freplace:  __ccgo_ts + 21373,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(5))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4))),
	},
	19: {
		Ffind:     __ccgo_ts + 21397,
		Freplace:  __ccgo_ts + 21438,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(5))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4))),
	},
	20: {
		Ffind:     __ccgo_ts + 21465,
		Freplace:  __ccgo_ts + 21506,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(5))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4))),
	},
	21: {
		Ffind:     __ccgo_ts + 21533,
		Freplace:  __ccgo_ts + 21573,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(5))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4))),
	},
	22: {
		Ffind:     __ccgo_ts + 21599,
		Freplace:  __ccgo_ts + 21639,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(5))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4))),
	},
	23: {
		Ffind:     __ccgo_ts + 21665,
		Freplace:  __ccgo_ts + 21691,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	24: {
		Ffind:     __ccgo_ts + 21707,
		Freplace:  __ccgo_ts + 21733,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	25: {
		Ffind:     __ccgo_ts + 21749,
		Freplace:  __ccgo_ts + 21774,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	26: {
		Ffind:     __ccgo_ts + 21791,
		Freplace:  __ccgo_ts + 21816,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	27: {
		Ffind:     __ccgo_ts + 21833,
		Freplace:  __ccgo_ts + 21851,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4))),
	},
	28: {
		Ffind:     __ccgo_ts + 21864,
		Freplace:  __ccgo_ts + 21882,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4))),
	},
	29: {
		Ffind:     __ccgo_ts + 21895,
		Freplace:  __ccgo_ts + 21912,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4))),
	},
	30: {
		Ffind:     __ccgo_ts + 21924,
		Freplace:  __ccgo_ts + 21941,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4))),
	},
	31: {
		Ffind:     __ccgo_ts + 21953,
		Freplace:  __ccgo_ts + 20193,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	32: {
		Ffind:     __ccgo_ts + 21987,
		Freplace:  __ccgo_ts + 20337,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	33: {
		Ffind:     __ccgo_ts + 22019,
		Freplace:  __ccgo_ts + 20756,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	34: {
		Ffind:     __ccgo_ts + 22052,
		Freplace:  __ccgo_ts + 20266,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	35: {
		Ffind:     __ccgo_ts + 22084,
		Freplace:  __ccgo_ts + 20406,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	36: {
		Ffind:     __ccgo_ts + 22114,
		Freplace:  __ccgo_ts + 20827,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	37: {
		Ffind:     __ccgo_ts + 22145,
		Freplace:  __ccgo_ts + 20614,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	38: {
		Ffind:     __ccgo_ts + 22178,
		Freplace:  __ccgo_ts + 20685,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	39: {
		Ffind:     __ccgo_ts + 22209,
		Freplace:  __ccgo_ts + 22286,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(8))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4))),
	},
	40: {
		Ffind:     __ccgo_ts + 22328,
		Freplace:  __ccgo_ts + 22406,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(8))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4))),
	},
	41: {
		Ffind:     __ccgo_ts + 22449,
		Freplace:  __ccgo_ts + 22516,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(7))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	42: {
		Ffind:     __ccgo_ts + 22548,
		Freplace:  __ccgo_ts + 22616,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(7))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	43: {
		Ffind:     __ccgo_ts + 22649,
		Freplace:  __ccgo_ts + 22727,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(8))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4))),
	},
	44: {
		Ffind:     __ccgo_ts + 22774,
		Freplace:  __ccgo_ts + 22853,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(8))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4))),
	},
	45: {
		Ffind:     __ccgo_ts + 22901,
		Freplace:  __ccgo_ts + 22969,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(7))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4))),
	},
	46: {
		Ffind:     __ccgo_ts + 23006,
		Freplace:  __ccgo_ts + 23075,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(7))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4))),
	},
	47: {
		Ffind:     __ccgo_ts + 23113,
		Freplace:  __ccgo_ts + 23183,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(7))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4))),
	},
	48: {
		Ffind:     __ccgo_ts + 23228,
		Freplace:  __ccgo_ts + 23299,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(7))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4))),
	},
	49: {
		Ffind:     __ccgo_ts + 23345,
		Freplace:  __ccgo_ts + 23405,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(6))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	50: {
		Ffind:     __ccgo_ts + 23440,
		Freplace:  __ccgo_ts + 23501,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(6))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	51: {
		Ffind:     __ccgo_ts + 23537,
		Freplace:  __ccgo_ts + 23608,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(7))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4))),
	},
	52: {
		Ffind:     __ccgo_ts + 23658,
		Freplace:  __ccgo_ts + 23730,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(7))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4))),
	},
	53: {
		Ffind:     __ccgo_ts + 23781,
		Freplace:  __ccgo_ts + 23842,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(6))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4))),
	},
	54: {
		Ffind:     __ccgo_ts + 23882,
		Freplace:  __ccgo_ts + 23944,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(6))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4))),
	},
	55: {
		Ffind:     __ccgo_ts + 23985,
		Freplace:  __ccgo_ts + 24016,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4))),
	},
	56: {
		Ffind:     __ccgo_ts + 24030,
		Freplace:  __ccgo_ts + 24055,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4))),
	},
	57: {
		Ffind:     __ccgo_ts + 24072,
		Freplace:  __ccgo_ts + 24104,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	58: {
		Ffind:     __ccgo_ts + 24123,
		Freplace:  __ccgo_ts + 24149,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	59: {
		Ffind:     __ccgo_ts + 24171,
		Freplace:  __ccgo_ts + 24225,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(5))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4))),
	},
	60: {
		Ffind:     __ccgo_ts + 24262,
		Freplace:  __ccgo_ts + 24317,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(5))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4))),
	},
	61: {
		Ffind:     __ccgo_ts + 24355,
		Freplace:  __ccgo_ts + 24410,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	62: {
		Ffind:     __ccgo_ts + 24439,
		Freplace:  __ccgo_ts + 24490,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	63: {
		Ffind:     __ccgo_ts + 24518,
		Freplace:  __ccgo_ts + 24550,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	64: {
		Ffind:     __ccgo_ts + 24574,
		Freplace:  __ccgo_ts + 24604,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	65: {
		Ffind:     __ccgo_ts + 24626,
		Freplace:  __ccgo_ts + 24657,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	66: {
		Ffind:     __ccgo_ts + 24680,
		Freplace:  __ccgo_ts + 24707,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4))),
	},
	67: {
		Ffind:     __ccgo_ts + 24726,
		Freplace:  __ccgo_ts + 24751,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4))),
	},
	68: {
		Ffind:     __ccgo_ts + 24768,
		Freplace:  __ccgo_ts + 24786,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4))),
	},
	69: {
		Ffind:     __ccgo_ts + 24796,
		Freplace:  __ccgo_ts + 24841,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	70: {
		Ffind:     __ccgo_ts + 24862,
		Freplace:  __ccgo_ts + 24907,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	71: {
		Ffind:     __ccgo_ts + 24928,
		Freplace:  __ccgo_ts + 24972,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	72: {
		Ffind:     __ccgo_ts + 24991,
		Freplace:  __ccgo_ts + 25035,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	73: {
		Ffind:     __ccgo_ts + 25054,
		Freplace:  __ccgo_ts + 25098,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	74: {
		Ffind:     __ccgo_ts + 25117,
		Freplace:  __ccgo_ts + 25161,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	75: {
		Ffind:     __ccgo_ts + 25180,
		Freplace:  __ccgo_ts + 25223,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	76: {
		Ffind:     __ccgo_ts + 25240,
		Freplace:  __ccgo_ts + 25283,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(4))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	77: {
		Ffind:     __ccgo_ts + 25300,
		Freplace:  __ccgo_ts + 25330,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	78: {
		Ffind:     __ccgo_ts + 25347,
		Freplace:  __ccgo_ts + 25375,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	79: {
		Ffind:     __ccgo_ts + 25390,
		Freplace:  __ccgo_ts + 25419,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	80: {
		Ffind:    __ccgo_ts + 25436,
		Freplace: __ccgo_ts + 25461,
	},
	81: {
		Ffind:     __ccgo_ts + 25477,
		Freplace:  __ccgo_ts + 25505,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	82: {
		Ffind:     __ccgo_ts + 25524,
		Freplace:  __ccgo_ts + 25543,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4))),
	},
	83: {
		Ffind:     __ccgo_ts + 25553,
		Freplace:  __ccgo_ts + 25571,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	84: {
		Ffind:     __ccgo_ts + 25581,
		Freplace:  __ccgo_ts + 25599,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	85: {
		Ffind:     __ccgo_ts + 25610,
		Freplace:  __ccgo_ts + 25629,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	86: {
		Ffind:     __ccgo_ts + 25640,
		Freplace:  __ccgo_ts + 25657,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	87: {
		Ffind:     __ccgo_ts + 25670,
		Freplace:  __ccgo_ts + 25706,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	88: {
		Ffind:     __ccgo_ts + 25731,
		Freplace:  __ccgo_ts + 25765,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(3))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4))),
	},
	89: {
		Ffind:     __ccgo_ts + 25788,
		Freplace:  __ccgo_ts + 25807,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	90: {
		Ffind:     __ccgo_ts + 25820,
		Freplace:  __ccgo_ts + 25832,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	91: {
		Ffind:     __ccgo_ts + 25841,
		Freplace:  __ccgo_ts + 25852,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	92: {
		Ffind:     __ccgo_ts + 25860,
		Freplace:  __ccgo_ts + 25852,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	93: {
		Ffind:     __ccgo_ts + 25873,
		Freplace:  __ccgo_ts + 25832,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	94: {
		Ffind:     __ccgo_ts + 25885,
		Freplace:  __ccgo_ts + 25899,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	95: {
		Ffind:     __ccgo_ts + 25908,
		Freplace:  __ccgo_ts + 25921,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	96: {
		Ffind:     __ccgo_ts + 25931,
		Freplace:  __ccgo_ts + 25945,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	97: {
		Ffind:     __ccgo_ts + 25954,
		Freplace:  __ccgo_ts + 25967,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	98: {
		Ffind:     __ccgo_ts + 25977,
		Freplace:  __ccgo_ts + 25992,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	99: {
		Ffind:     __ccgo_ts + 26002,
		Freplace:  __ccgo_ts + 26016,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	100: {
		Ffind:     __ccgo_ts + 26027,
		Freplace:  __ccgo_ts + 26042,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	101: {
		Ffind:     __ccgo_ts + 26052,
		Freplace:  __ccgo_ts + 26066,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	102: {
		Ffind:     __ccgo_ts + 26077,
		Freplace:  __ccgo_ts + 26094,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	103: {
		Ffind:     __ccgo_ts + 26103,
		Freplace:  __ccgo_ts + 26121,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	104: {
		Ffind:     __ccgo_ts + 26129,
		Freplace:  __ccgo_ts + 26155,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	105: {
		Ffind:     __ccgo_ts + 26169,
		Freplace:  __ccgo_ts + 26155,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	106: {
		Ffind:     __ccgo_ts + 26195,
		Freplace:  __ccgo_ts + 26225,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	107: {
		Ffind:     __ccgo_ts + 26241,
		Freplace:  __ccgo_ts + 26225,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	108: {
		Ffind:     __ccgo_ts + 26271,
		Freplace:  __ccgo_ts + 26297,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	109: {
		Ffind:     __ccgo_ts + 26311,
		Freplace:  __ccgo_ts + 26297,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	110: {
		Ffind:     __ccgo_ts + 26337,
		Freplace:  __ccgo_ts + 26367,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	111: {
		Ffind:     __ccgo_ts + 26383,
		Freplace:  __ccgo_ts + 26367,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	112: {
		Ffind:     __ccgo_ts + 26413,
		Freplace:  __ccgo_ts + 26444,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	113: {
		Ffind:     __ccgo_ts + 26459,
		Freplace:  __ccgo_ts + 26492,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	114: {
		Ffind:     __ccgo_ts + 26509,
		Freplace:  __ccgo_ts + 26444,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	115: {
		Ffind:     __ccgo_ts + 26537,
		Freplace:  __ccgo_ts + 26492,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(2))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))),
	},
	116: {
		Ffind:     __ccgo_ts + 26567,
		Freplace:  __ccgo_ts + 26580,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4))),
	},
	117: {
		Ffind:     __ccgo_ts + 26590,
		Freplace:  __ccgo_ts + 26603,
		Fsavesize: libc.Int32FromUint64(libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) - (libc.Uint64FromInt32(libc.Int32FromInt32(1))*libc.Uint64FromInt64(4) + libc.Uint64FromInt32(libc.Int32FromInt32(0))*libc.Uint64FromInt64(4))),
	},
	118: {},
}

var stgbuf = libc.UintptrFromInt32(0)
var stgmax = int32(0) /* current size of the staging buffer */

func grow_stgbuffer(tls *libc.TLS, requiredsize int32) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var clear int32
	var p uintptr
	var v1 bool
	_, _, _ = clear, p, v1
	clear = libc.BoolInt32(stgbuf == libc.UintptrFromInt32(0)) /* if previously none, empty buffer explicitly */
	if v1 = stgmax < requiredsize; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+26613, __ccgo_ts+26633, int32(77), uintptr(unsafe.Pointer(&__func__132)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	/* if the staging buffer (holding intermediate code for one line) grows
	 * over a few kBytes, there is probably a run-away expression
	 */
	if requiredsize > int32(sSTG_MAX) {
		error1(tls, int32(102), libc.VaList(bp+8, __ccgo_ts+26639))
	} /* staging buffer overflow (fatal error) */
	stgmax = requiredsize + int32(sSTG_GROW)
	if stgbuf != libc.UintptrFromInt32(0) {
		p = libc.Xrealloc(tls, stgbuf, libc.Uint64FromInt32(stgmax)*uint64(1))
	} else {
		p = libc.Xmalloc(tls, libc.Uint64FromInt32(stgmax)*uint64(1))
	}
	if p == libc.UintptrFromInt32(0) {
		error1(tls, int32(102), libc.VaList(bp+8, __ccgo_ts+26639))
	} /* staging buffer overflow (fatal error) */
	stgbuf = p
	if clear != 0 {
		*(*int8)(__ccgo_ptr(stgbuf)) = int8('\000')
	}
}

var __func__132 = [15]int8{'g', 'r', 'o', 'w', '_', 's', 't', 'g', 'b', 'u', 'f', 'f', 'e', 'r'}

func stgbuffer_cleanup(tls *libc.TLS) {
	if stgbuf != libc.UintptrFromInt32(0) {
		libc.Xfree(tls, stgbuf)
		stgbuf = libc.UintptrFromInt32(0)
		stgmax = 0
	} /* if */
}

/* the variables "stgidx" and "staging" are declared in "scvars.c" */

// C documentation
//
//	/*  stgmark
//	 *
//	 *  Copies a mark into the staging buffer. At this moment there are three
//	 *  possible marks:
//	 *     sSTARTREORDER    identifies the beginning of a series of expression
//	 *                      strings that must be written to the output file in
//	 *                      reordered order
//	 *    sENDREORDER       identifies the end of 'reverse evaluation'
//	 *    sEXPRSTART + idx  only valid within a block that is evaluated in
//	 *                      reordered order, it identifies the start of an
//	 *                      expression; the "idx" value is the argument position
//	 *
//	 *  Global references: stgidx  (altered)
//	 *                     stgbuf  (altered)
//	 *                     staging (referred to only)
//	 */
func stgmark(tls *libc.TLS, mark int8) {
	var v1 int32
	_ = v1
	if staging != 0 {
		if stgidx >= stgmax {
			grow_stgbuffer(tls, stgidx+int32(1))
		}
		v1 = stgidx
		stgidx = stgidx + 1
		*(*int8)(__ccgo_ptr(stgbuf + uintptr(v1))) = mark
	} /* if */
}

func filewrite(tls *libc.TLS, str uintptr) (r int32) {
	if sc_status == int32(statWRITE) {
		return pc_writeasm(tls, outf, str)
	}
	return int32(TRUE)
}

// C documentation
//
//	/*  stgwrite
//	 *
//	 *  Writes the string "st" to the staging buffer or to the output file. In the
//	 *  case of writing to the staging buffer, the terminating byte of zero is
//	 *  copied too, but... the optimizer can only work on complete lines (not on
//	 *  fractions of it. Therefore if the string is staged, if the last character
//	 *  written to the buffer is a '\0' and the previous-to-last is not a '\n',
//	 *  the string is concatenated to the last string in the buffer (the '\0' is
//	 *  overwritten). This also means an '\n' used in the middle of a string isn't
//	 *  recognized and could give wrong results with the optimizer.
//	 *  Even when writing to the output file directly, all strings are buffered
//	 *  until a whole line is complete.
//	 *
//	 *  Global references: stgidx  (altered)
//	 *                     stgbuf  (altered)
//	 *                     staging (referred to only)
//	 */
func stgwrite(tls *libc.TLS, st uintptr) {
	var len1, v1 int32
	var v2 uintptr
	_, _, _ = len1, v1, v2
	if libc.Int32FromInt32(0) >= stgmax {
		grow_stgbuffer(tls, libc.Int32FromInt32(0)+libc.Int32FromInt32(1))
	}
	if staging != 0 {
		if stgidx >= int32(2) && int32(*(*int8)(__ccgo_ptr(stgbuf + uintptr(stgidx-int32(1))))) == int32('\000') && int32(*(*int8)(__ccgo_ptr(stgbuf + uintptr(stgidx-int32(2))))) != int32('\n') {
			stgidx = stgidx - int32(1)
		} /* overwrite last '\0' */
		for int32(*(*int8)(__ccgo_ptr(st))) != int32('\000') { /* copy to staging buffer */
			if stgidx >= stgmax {
				grow_stgbuffer(tls, stgidx+int32(1))
			}
			v1 = stgidx
			stgidx = stgidx + 1
			v2 = st
			st = st + 1
			*(*int8)(__ccgo_ptr(stgbuf + uintptr(v1))) = *(*int8)(__ccgo_ptr(v2))
		} /* while */
		if stgidx >= stgmax {
			grow_stgbuffer(tls, stgidx+int32(1))
		}
		v1 = stgidx
		stgidx = stgidx + 1
		*(*int8)(__ccgo_ptr(stgbuf + uintptr(v1))) = int8('\000')
	} else {
		if libc.Int32FromUint64(libc.Xstrlen(tls, stgbuf)+libc.Xstrlen(tls, st)+libc.Uint64FromInt32(1)) >= stgmax {
			grow_stgbuffer(tls, libc.Int32FromUint64(libc.Xstrlen(tls, stgbuf)+libc.Xstrlen(tls, st)+uint64(1)+uint64(1)))
		}
		libc.Xstrcat(tls, stgbuf, st)
		len1 = libc.Int32FromUint64(libc.Xstrlen(tls, stgbuf))
		if len1 > 0 && int32(*(*int8)(__ccgo_ptr(stgbuf + uintptr(len1-int32(1))))) == int32('\n') {
			filewrite(tls, stgbuf)
			*(*int8)(__ccgo_ptr(stgbuf)) = int8('\000')
		} /* if */
	} /* if */
}

// C documentation
//
//	/*  stgout
//	 *
//	 *  Writes the staging buffer to the output file via stgstring() (for
//	 *  reversing expressions in the buffer) and stgopt() (for optimizing). It
//	 *  resets "stgidx".
//	 *
//	 *  Global references: stgidx  (altered)
//	 *                     stgbuf  (referred to only)
//	 *                     staging (referred to only)
//	 */
func stgout(tls *libc.TLS, index int32) {
	if !(staging != 0) {
		return
	}
	stgstring(tls, stgbuf+uintptr(index), stgbuf+uintptr(stgidx))
	stgidx = index
}

type argstack = struct {
	Fstart uintptr
	Fend   uintptr
}

// C documentation
//
//	/*  stgstring
//	 *
//	 *  Analyses whether code strings should be output to the file as they appear
//	 *  in the staging buffer or whether portions of it should be re-ordered.
//	 *  Re-ordering takes place in function argument lists; Pawn passes arguments
//	 *  to functions from right to left. When arguments are "named" rather than
//	 *  positional, the order in the source stream is indeterminate.
//	 *  This function calls itself recursively in case it needs to re-order code
//	 *  strings, and it uses a private stack (or list) to mark the start and the
//	 *  end of expressions in their correct (reversed) order.
//	 *  In any case, stgstring() sends a block as large as possible to the
//	 *  optimizer stgopt().
//	 *
//	 *  In "reorder" mode, each set of code strings must start with the token
//	 *  sEXPRSTART, even the first. If the token sSTARTREORDER is represented
//	 *  by '[', sENDREORDER by ']' and sEXPRSTART by '|' the following applies:
//	 *     '[]...'     valid, but useless; no output
//	 *     '[|...]     valid, but useless; only one string
//	 *     '[|...|...] valid and usefull
//	 *     '[...|...]  invalid, first string doesn't start with '|'
//	 *     '[|...|]    invalid
//	 */
func stgstring(tls *libc.TLS, start uintptr, end uintptr) {
	var arg, argc, nest int32
	var ptr, stack uintptr
	_, _, _, _, _ = arg, argc, nest, ptr, stack
	for start < end {
		if int32(*(*int8)(__ccgo_ptr(start))) == int32(sSTARTREORDER4) {
			start = start + uintptr(1) /* skip token */
			/* allocate a argstack with sMAXARGS items */
			stack = libc.Xmalloc(tls, libc.Uint64FromInt32(sMAXARGS)*libc.Uint64FromInt64(16))
			if stack == libc.UintptrFromInt32(0) {
				error1(tls, int32(103), 0)
			} /* insufficient memory */
			nest = int32(1) /* nesting counter */
			argc = 0        /* argument counter */
			arg = -int32(1) /* argument index; no valid argument yet */
			for cond := true; cond; cond = nest != 0 {
				switch int32(*(*int8)(__ccgo_ptr(start))) {
				case int32(sSTARTREORDER4):
					nest = nest + 1
					start = start + 1
				case int32(sENDREORDER4):
					nest = nest - 1
					start = start + 1
				default:
					if int32(*(*int8)(__ccgo_ptr(start)))&int32(sEXPRSTART4) == int32(sEXPRSTART4) {
						if nest == int32(1) {
							if arg >= 0 {
								(*(*argstack)(__ccgo_ptr(stack + uintptr(arg)*16))).Fend = start - uintptr(1)
							} /* finish previous argument */
							arg = libc.Int32FromUint8(libc.Uint8FromInt8(*(*int8)(__ccgo_ptr(start)))) - int32(sEXPRSTART4)
							(*(*argstack)(__ccgo_ptr(stack + uintptr(arg)*16))).Fstart = start + uintptr(1)
							if arg >= argc {
								argc = arg + int32(1)
							}
						} /* if */
						start = start + 1
					} else {
						start = start + uintptr(libc.Xstrlen(tls, start)+uint64(1))
					} /* if */
				} /* switch */
			} /* enddo */
			if arg >= 0 {
				(*(*argstack)(__ccgo_ptr(stack + uintptr(arg)*16))).Fend = start - uintptr(1)
			} /* finish previous argument */
			for argc > 0 {
				argc = argc - 1
				stgstring(tls, (*(*argstack)(__ccgo_ptr(stack + uintptr(argc)*16))).Fstart, (*(*argstack)(__ccgo_ptr(stack + uintptr(argc)*16))).Fend)
			} /* while */
			libc.Xfree(tls, stack)
		} else {
			ptr = start
			for ptr < end && int32(*(*int8)(__ccgo_ptr(ptr))) != int32(sSTARTREORDER4) {
				ptr = ptr + uintptr(libc.Xstrlen(tls, ptr)+uint64(1))
			}
			stgopt(tls, start, ptr)
			start = ptr
		} /* if */
	} /* while */
}

// C documentation
//
//	/*  stgdel
//	 *
//	 *  Scraps code from the staging buffer by resetting "stgidx" to "index".
//	 *
//	 *  Global references: stgidx (altered)
//	 *                     staging (reffered to only)
//	 */
func stgdel(tls *libc.TLS, index int32, code_index cell) {
	if staging != 0 {
		stgidx = index
		code_idx = code_index
	} /* if */
}

func stgget(tls *libc.TLS, index uintptr, code_index uintptr) (r int32) {
	if staging != 0 {
		*(*int32)(__ccgo_ptr(index)) = stgidx
		*(*cell)(__ccgo_ptr(code_index)) = code_idx
	} /* if */
	return staging
}

// C documentation
//
//	/*  stgset
//	 *
//	 *  Sets staging on or off. If it's turned off, the staging buffer must be
//	 *  initialized to an empty string. If it's turned on, the routine makes sure
//	 *  the index ("stgidx") is set to 0 (it should already be 0).
//	 *
//	 *  Global references: staging  (altered)
//	 *                     stgidx   (altered)
//	 *                     stgbuf   (contents altered)
//	 */
func stgset(tls *libc.TLS, onoff int32) {
	var v1 bool
	_ = v1
	staging = onoff
	if staging != 0 {
		if v1 = stgidx == 0; !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+3380, __ccgo_ts+26633, int32(320), uintptr(unsafe.Pointer(&__func__133)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		stgidx = 0
		if stgidx >= stgmax {
			grow_stgbuffer(tls, stgidx+int32(1))
		}
		/* write any contents that may be put in the buffer by stgwrite()
		 * when "staging" was 0
		 */
		if libc.Xstrlen(tls, stgbuf) > uint64(0) {
			filewrite(tls, stgbuf)
		}
	} /* if */
	*(*int8)(__ccgo_ptr(stgbuf)) = int8('\000')
}

var __func__133 = [7]int8{'s', 't', 'g', 's', 'e', 't'}

// C documentation
//
//	/* phopt_init
//	 * Initialize all sequence strings of the peehole optimizer. The strings
//	 * are embedded in the .EXE file in compressed format, here we expand
//	 * them (and allocate memory for the sequences).
//	 */
var sequences = uintptr(unsafe.Pointer(&sequences_cmp))

func phopt_init(tls *libc.TLS) (r int32) {
	return int32(TRUE)
}

func phopt_cleanup(tls *libc.TLS) (r int32) {
	return FALSE
}

func matchsequence(tls *libc.TLS, start uintptr, end uintptr, _pattern uintptr, symbols uintptr, match_length unsafe.Pointer) (r int32) {
	bp := tls.Alloc(80)
	defer tls.Free(80)
	*(*uintptr)(unsafe.Pointer(bp)) = _pattern
	var i, var1 int32
	var ptr, start_org uintptr
	var value cell
	var v8 bool
	var _ /* str at bp+8 */ [64]int8
	_, _, _, _, _, _ = i, ptr, start_org, value, var1, v8
	start_org = start
	*(*int32)(match_length) = 0
	var1 = 0
	for {
		if !(var1 < int32(MAX_OPT_VARS)) {
			break
		}
		*(*int8)(__ccgo_ptr(symbols + uintptr(var1)*64)) = int8('\000')
		goto _1
	_1:
		;
		var1 = var1 + 1
	}
	for int32(*(*int8)(__ccgo_ptr(start))) == int32('\t') || int32(*(*int8)(__ccgo_ptr(start))) == int32(' ') {
		start = start + 1
	}
	for *(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp)))) != 0 {
		if start >= end {
			return FALSE
		}
		switch int32(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp))))) {
		case int32('%'):
			goto _2
		case int32('-'):
			goto _3
		case int32(' '):
			goto _4
		case int32('!'):
			goto _5
		default:
			goto _6
		}
	_2:
		; /* new "symbol" */
		*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(__ccgo_ptr(bp)) + 1
		if v8 = libc.BoolInt32(libc.Uint32FromInt8(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp)))))-uint32('0') < uint32(10)) != 0; !v8 {
			libc.X__assert_fail(tls, __ccgo_ts+26654, __ccgo_ts+26633, int32(379), uintptr(unsafe.Pointer(&__func__134)))
		}
		_ = v8 || libc.Bool(libc.Int32FromInt32(0) != 0)
		var1 = libc.Xatoi(tls, *(*uintptr)(__ccgo_ptr(bp))) - int32(1)
		if v8 = var1 >= 0 && var1 < int32(MAX_OPT_VARS); !v8 {
			libc.X__assert_fail(tls, __ccgo_ts+26672, __ccgo_ts+26633, int32(381), uintptr(unsafe.Pointer(&__func__134)))
		}
		_ = v8 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if v8 = int32(*(*int8)(__ccgo_ptr(start))) == int32('-') || alphanum(tls, *(*int8)(__ccgo_ptr(start))) != 0; !v8 {
			libc.X__assert_fail(tls, __ccgo_ts+26699, __ccgo_ts+26633, int32(382), uintptr(unsafe.Pointer(&__func__134)))
		}
		_ = v8 || libc.Bool(libc.Int32FromInt32(0) != 0)
		i = 0
		for {
			if !(start < end && (int32(*(*int8)(__ccgo_ptr(start))) == int32('-') || int32(*(*int8)(__ccgo_ptr(start))) == int32('+') || alphanum(tls, *(*int8)(__ccgo_ptr(start))) != 0)) {
				break
			}
			if v8 = i <= int32(sNAMEMAX); !v8 {
				libc.X__assert_fail(tls, __ccgo_ts+26731, __ccgo_ts+26633, int32(384), uintptr(unsafe.Pointer(&__func__134)))
			}
			_ = v8 || libc.Bool(libc.Int32FromInt32(0) != 0)
			(*(*[64]int8)(__ccgo_ptr(bp + 8)))[i] = *(*int8)(__ccgo_ptr(start))
			goto _11
		_11:
			;
			i = i + 1
			start = start + 1
		} /* for */
		(*(*[64]int8)(__ccgo_ptr(bp + 8)))[i] = int8('\000')
		if int32(*(*int8)(__ccgo_ptr(symbols + uintptr(var1)*64))) != int32('\000') {
			if libc.Xstrcmp(tls, symbols+uintptr(var1)*64, bp+8) != 0 {
				return FALSE
			} /* symbols should be identical */
		} else {
			libc.Xstrcpy(tls, symbols+uintptr(var1)*64, bp+8)
		} /* if */
		goto _7
	_3:
		;
		value = int32(-libc.Xstrtol(tls, *(*uintptr)(__ccgo_ptr(bp))+uintptr(1), bp, int32(16)))
		ptr = itoh(tls, libc.Uint32FromInt32(value))
		for int32(*(*int8)(__ccgo_ptr(ptr))) != int32('\000') {
			if libc.Xtolower(tls, int32(*(*int8)(__ccgo_ptr(start)))) != libc.Xtolower(tls, int32(*(*int8)(__ccgo_ptr(ptr)))) {
				return FALSE
			}
			start = start + 1
			ptr = ptr + 1
		} /* while */
		*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(__ccgo_ptr(bp)) - 1 /* there is an increment following at the end of the loop */
		goto _7
	_4:
		;
		if int32(*(*int8)(__ccgo_ptr(start))) != int32('\t') && int32(*(*int8)(__ccgo_ptr(start))) != int32(' ') {
			return FALSE
		}
		for start < end && int32(*(*int8)(__ccgo_ptr(start))) == int32('\t') || int32(*(*int8)(__ccgo_ptr(start))) == int32(' ') {
			start = start + 1
		}
		goto _7
	_5:
		;
	_14:
		;
		if !(start < end && int32(*(*int8)(__ccgo_ptr(start))) == int32('\t') || int32(*(*int8)(__ccgo_ptr(start))) == int32(' ')) {
			goto _13
		}
		start = start + 1
		goto _14
	_13:
		; /* skip trailing white space */
		if int32(*(*int8)(__ccgo_ptr(start))) != int32('\n') {
			return FALSE
		}
		if v8 = int32(*(*int8)(__ccgo_ptr(start + libc.UintptrFromInt32(1)))) == int32('\000'); !v8 {
			libc.X__assert_fail(tls, __ccgo_ts+26744, __ccgo_ts+26633, int32(417), uintptr(unsafe.Pointer(&__func__134)))
		}
		_ = v8 || libc.Bool(libc.Int32FromInt32(0) != 0)
		start = start + uintptr(2) /* skip '\n' and '\0' */
		if int32(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp)) + libc.UintptrFromInt32(1)))) != int32('\000') {
			for start < end && int32(*(*int8)(__ccgo_ptr(start))) == int32('\t') || int32(*(*int8)(__ccgo_ptr(start))) == int32(' ') {
				start = start + 1
			}
		} /* skip leading white space of next instruction */
		goto _7
	_6:
		;
		if libc.Xtolower(tls, int32(*(*int8)(__ccgo_ptr(start)))) != libc.Xtolower(tls, int32(*(*int8)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(bp)))))) {
			return FALSE
		}
		start = start + 1
	_7:
		; /* switch */
		*(*uintptr)(__ccgo_ptr(bp)) = *(*uintptr)(__ccgo_ptr(bp)) + 1
	} /* while */
	*(*int32)(match_length) = int32(int64(start) - int64(start_org))
	return int32(TRUE)
}

var __func__134 = [14]int8{'m', 'a', 't', 'c', 'h', 's', 'e', 'q', 'u', 'e', 'n', 'c', 'e'}

func replacesequence(tls *libc.TLS, pattern uintptr, symbols uintptr, repl_length unsafe.Pointer) (r uintptr) {
	var buffer, lptr, ptr, v6 uintptr
	var var1 int32
	var v1 bool
	var v5 unsafe.Pointer
	_, _, _, _, _, _, _ = buffer, lptr, ptr, var1, v1, v5, v6
	/* calculate the length of the new buffer
	 * this is the length of the pattern plus the length of all symbols (note
	 * that the same symbol may occur multiple times in the pattern) plus
	 * line endings and startings ('\t' to start a line and '\n\0' to end one)
	 */
	if v1 = repl_length != nil; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+26761, __ccgo_ts+26633, int32(446), uintptr(unsafe.Pointer(&__func__135)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	*(*int32)(repl_length) = 0
	lptr = pattern
	for *(*int8)(__ccgo_ptr(lptr)) != 0 {
		switch int32(*(*int8)(__ccgo_ptr(lptr))) {
		case int32('%'):
			lptr = lptr + 1 /* skip '%' */
			if v1 = libc.BoolInt32(libc.Uint32FromInt8(*(*int8)(__ccgo_ptr(lptr)))-uint32('0') < uint32(10)) != 0; !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+26779, __ccgo_ts+26633, int32(453), uintptr(unsafe.Pointer(&__func__135)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			var1 = libc.Xatoi(tls, lptr) - int32(1)
			if v1 = var1 >= 0 && var1 < int32(MAX_OPT_VARS); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+26672, __ccgo_ts+26633, int32(455), uintptr(unsafe.Pointer(&__func__135)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if v1 = int32(*(*int8)(__ccgo_ptr(symbols + uintptr(var1)*64))) != int32('\000'); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+26794, __ccgo_ts+26633, int32(456), uintptr(unsafe.Pointer(&__func__135)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* variable should be defined */
			v5 = repl_length
			*(*int32)(v5) = int32(uint64(*(*int32)(v5)) + libc.Xstrlen(tls, symbols+uintptr(var1)*64))
		case int32('!'):
			*(*int32)(repl_length) += int32(3) /* '\t', '\n' & '\0' */
		default:
			*(*int32)(repl_length) += int32(1)
		} /* switch */
		lptr = lptr + 1
	} /* while */
	/* allocate a buffer to replace the sequence in */
	v6 = libc.Xmalloc(tls, libc.Uint64FromInt32(*(*int32)(repl_length)))
	buffer = v6
	if v6 == libc.UintptrFromInt32(0) {
		return uintptr(error1(tls, int32(103), 0))
	}
	/* replace the pattern into this temporary buffer */
	ptr = buffer
	v6 = ptr
	ptr = ptr + 1
	*(*int8)(__ccgo_ptr(v6)) = int8('\t') /* the "replace" patterns do not have tabs */
	for *(*int8)(__ccgo_ptr(pattern)) != 0 {
		if v1 = int32(int64(ptr)-int64(buffer)) < *(*int32)(repl_length); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+26816, __ccgo_ts+26633, int32(476), uintptr(unsafe.Pointer(&__func__135)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		switch int32(*(*int8)(__ccgo_ptr(pattern))) {
		case int32('%'):
			/* write out the symbol */
			pattern = pattern + 1
			if v1 = libc.BoolInt32(libc.Uint32FromInt8(*(*int8)(__ccgo_ptr(pattern)))-uint32('0') < uint32(10)) != 0; !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+26654, __ccgo_ts+26633, int32(481), uintptr(unsafe.Pointer(&__func__135)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			var1 = libc.Xatoi(tls, pattern) - int32(1)
			if v1 = var1 >= 0 && var1 < int32(MAX_OPT_VARS); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+26672, __ccgo_ts+26633, int32(483), uintptr(unsafe.Pointer(&__func__135)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if v1 = int32(*(*int8)(__ccgo_ptr(symbols + uintptr(var1)*64))) != int32('\000'); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+26794, __ccgo_ts+26633, int32(484), uintptr(unsafe.Pointer(&__func__135)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* variable should be defined */
			libc.Xstrcpy(tls, ptr, symbols+uintptr(var1)*64)
			ptr = ptr + uintptr(libc.Xstrlen(tls, symbols+uintptr(var1)*64))
		case int32('!'):
			/* finish the line, optionally start the next line with an indent */
			v6 = ptr
			ptr = ptr + 1
			*(*int8)(__ccgo_ptr(v6)) = int8('\n')
			v6 = ptr
			ptr = ptr + 1
			*(*int8)(__ccgo_ptr(v6)) = int8('\000')
			if int32(*(*int8)(__ccgo_ptr(pattern + libc.UintptrFromInt32(1)))) != int32('\000') {
				v6 = ptr
				ptr = ptr + 1
				*(*int8)(__ccgo_ptr(v6)) = int8('\t')
			}
		default:
			v6 = ptr
			ptr = ptr + 1
			*(*int8)(__ccgo_ptr(v6)) = *(*int8)(__ccgo_ptr(pattern))
		} /* switch */
		pattern = pattern + 1
	} /* while */
	if v1 = int32(int64(ptr)-int64(buffer)) == *(*int32)(repl_length); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+26847, __ccgo_ts+26633, int32(501), uintptr(unsafe.Pointer(&__func__135)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	return buffer
}

var __func__135 = [16]int8{'r', 'e', 'p', 'l', 'a', 'c', 'e', 's', 'e', 'q', 'u', 'e', 'n', 'c', 'e'}

func strreplace(tls *libc.TLS, dest uintptr, replace uintptr, sub_length int32, repl_length int32, dest_length int32) {
	var offset int32
	_ = offset
	offset = sub_length - repl_length
	if offset > 0 { /* delete a section */
		libc.Xmemmove(tls, dest, dest+uintptr(offset), libc.Uint64FromInt32(dest_length-offset))
		libc.Xmemset(tls, dest+uintptr(dest_length)-uintptr(offset), int32(0xcc), libc.Uint64FromInt32(offset)) /* not needed, but for cleanlyness */
	} else {
		if offset < 0 { /* insert a section */
			libc.Xmemmove(tls, dest-uintptr(offset), dest, libc.Uint64FromInt32(dest_length))
		}
	} /* if */
	libc.Xmemcpy(tls, dest, replace, libc.Uint64FromInt32(repl_length))
}

/*  stgopt
 *
 *  Optimizes the staging buffer by checking for series of instructions that
 *  can be coded more compact. The routine expects the lines in the staging
 *  buffer to be separated with '\n' and '\0' characters.
 *
 *  The longest sequences should probably be checked first.
 */

func stgopt(tls *libc.TLS, start uintptr, end uintptr) {
	bp := tls.Alloc(256)
	defer tls.Free(256)
	var debut, replace uintptr
	var match_length, matches, repl_length, seq int32
	var v1 bool
	var _ /* symbols at bp+0 */ [4][64]int8
	_, _, _, _, _, _, _ = debut, match_length, matches, repl_length, replace, seq, v1
	debut = start
	if v1 = sequences != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+26879, __ccgo_ts+26633, int32(533), uintptr(unsafe.Pointer(&__func__136)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	/* do not match anything if debug-level is maximum */
	if sc_debug&int32(sNOOPTIMIZE) == 0 && sc_status == int32(statWRITE) {
		for cond := true; cond; cond = matches > 0 {
			matches = 0
			start = debut
			for start < end {
				seq = 0
				for (*(*SEQUENCE)(__ccgo_ptr(sequences + uintptr(seq)*24))).Ffind != libc.UintptrFromInt32(0) {
					if v1 = seq >= 0; !v1 {
						libc.X__assert_fail(tls, __ccgo_ts+26895, __ccgo_ts+26633, int32(542), uintptr(unsafe.Pointer(&__func__136)))
					}
					_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
					if matchsequence(tls, start, end, (*(*SEQUENCE)(__ccgo_ptr(sequences + uintptr(seq)*24))).Ffind, bp, unsafe.Pointer(&match_length)) != 0 {
						replace = replacesequence(tls, (*(*SEQUENCE)(__ccgo_ptr(sequences + uintptr(seq)*24))).Freplace, bp, unsafe.Pointer(&repl_length))
						/* If the replacement is bigger than the original section, we may need
						 * to "grow" the staging buffer. This is quite complex, due to the
						 * re-ordering of expressions that can also happen in the staging
						 * buffer. In addition, it should not happen: the peephole optimizer
						 * must replace sequences with *shorter* sequences, not longer ones.
						 * So, I simply forbid sequences that are longer than the ones they
						 * are meant to replace.
						 */
						if v1 = match_length >= repl_length; !v1 {
							libc.X__assert_fail(tls, __ccgo_ts+26902, __ccgo_ts+26633, int32(553), uintptr(unsafe.Pointer(&__func__136)))
						}
						_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
						if match_length >= repl_length {
							strreplace(tls, start, replace, match_length, repl_length, int32(int64(end)-int64(start)))
							end = end - uintptr(match_length-repl_length)
							libc.Xfree(tls, replace)
							code_idx = code_idx - (*(*SEQUENCE)(__ccgo_ptr(sequences + uintptr(seq)*24))).Fsavesize
							seq = 0 /* restart search for matches */
							matches = matches + 1
						} else {
							/* actually, we should never get here (match_length<repl_length) */
							if v1 = libc.Bool(0 != 0); !v1 {
								libc.X__assert_fail(tls, __ccgo_ts+8933, __ccgo_ts+26633, int32(563), uintptr(unsafe.Pointer(&__func__136)))
							}
							_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
							seq = seq + 1
						} /* if */
					} else {
						seq = seq + 1
					} /* if */
				} /* while */
				if v1 = (*(*SEQUENCE)(__ccgo_ptr(sequences + uintptr(seq)*24))).Ffind == libc.UintptrFromInt32(0); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+26928, __ccgo_ts+26633, int32(570), uintptr(unsafe.Pointer(&__func__136)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				start = start + uintptr(libc.Xstrlen(tls, start)+uint64(1)) /* to next string */
			} /* while (start<end) */
		}
	} /* if ((sc_debug & sNOOPTIMIZE)==0 && sc_status==statWRITE) */
	start = debut
	for {
		if !(start < end) {
			break
		}
		filewrite(tls, start)
		goto _6
	_6:
		;
		start = start + uintptr(libc.Xstrlen(tls, start)+uint64(1))
	}
}

var __func__136 = [7]int8{'s', 't', 'g', 'o', 'p', 't'}

const CTRL_CHAR2 = 94
const sENDREORDER5 = 0x02
const sEXPRSTART5 = 0x80
const sSTARTREORDER5 = 0x01
const BUFFERSIZE = "512u"
const CTRL_CHAR3 = '^'

type memfile_t = struct {
	Fname     uintptr
	Fbase     uintptr
	Foffs     int64
	Fusedoffs int64
	Fsize     size_t
	F_static  int32
}

type memfile_s = memfile_t

// C documentation
//
//	/* For every block, except the first:
//	 *   buffer points to a block that is BUFFERSIZE long that holds the data
//	 *   bufpos is the "used size" of the block
//	 * For the first block:
//	 *   buffer points to the "file name"
//	 *   bufpos is the current "file pointer"
//	 */
type MEMFILE1 = struct {
	Fname     uintptr
	Fbase     uintptr
	Foffs     int64
	Fusedoffs int64
	Fsize     size_t
	F_static  int32
}

var __func__137 = [7]int8{'m', 'f', 'd', 'u', 'm', 'p'}

var __func__138 = [7]int8{'m', 'f', 's', 'e', 'e', 'k'}

var __func__139 = [7]int8{'m', 'f', 'g', 'e', 't', 's'}

var __func__140 = [7]int8{'m', 'f', 'p', 'u', 't', 's'}

const SHRT_MAX2 = 32767

type MEMFILE2 = uint8

/* generate a cross-reference report */

/*
 * Things needed to compile under linux.
 *
 * Should be reworked totally to use GNU's 'configure'
 */

type statelist = struct {
	Fnext      uintptr
	Fstates    uintptr
	Fnumstates int32
	Ffsa       int32
	Flistid    int32
}

/* generate a cross-reference report */

/*
 * Things needed to compile under linux.
 *
 * Should be reworked totally to use GNU's 'configure'
 */

type s_statelist = statelist

var statelist_tab = statelist{} /* state combinations table */

func find_automaton(tls *libc.TLS, name uintptr, last unsafe.Pointer) (r uintptr) {
	var ptr uintptr
	var v1 bool
	_, _ = ptr, v1
	if v1 = last != nil; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27003, __ccgo_ts+27014, int32(76), uintptr(unsafe.Pointer(&__func__141)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	*(*int32)(last) = 0
	ptr = sc_automaton_tab.Fnext
	for ptr != libc.UintptrFromInt32(0) {
		if libc.Xstrcmp(tls, name, ptr+8) == 0 {
			return ptr
		}
		if int32((*constvalue)(unsafe.Pointer(ptr)).Findex) > *(*int32)(last) {
			*(*int32)(last) = int32((*constvalue)(unsafe.Pointer(ptr)).Findex)
		}
		ptr = (*constvalue)(unsafe.Pointer(ptr)).Fnext
	} /* while */
	return libc.UintptrFromInt32(0)
}

var __func__141 = [15]int8{'f', 'i', 'n', 'd', '_', 'a', 'u', 't', 'o', 'm', 'a', 't', 'o', 'n'}

func automaton_add(tls *libc.TLS, name uintptr) (r uintptr) {
	var last int32
	var ptr uintptr
	var v1 bool
	_, _, _ = last, ptr, v1
	if v1 = libc.Xstrlen(tls, name) < uint64(64); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27024, __ccgo_ts+27014, int32(94), uintptr(unsafe.Pointer(&__func__142)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	ptr = find_automaton(tls, name, unsafe.Pointer(&last))
	if ptr == libc.UintptrFromInt32(0) {
		if v1 = last+int32(1) <= int32(SHRT_MAX2); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+27055, __ccgo_ts+27014, int32(97), uintptr(unsafe.Pointer(&__func__142)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		ptr = append_constval(tls, uintptr(unsafe.Pointer(&sc_automaton_tab)), name, libc.Int32FromInt32(0), int16(last+libc.Int32FromInt32(1)))
		/* for every new automaton, create an anonymous (invalid) state */
		state_add(tls, __ccgo_ts+648, last+int32(1))
	} /* if */
	return ptr
}

var __func__142 = [14]int8{'a', 'u', 't', 'o', 'm', 'a', 't', 'o', 'n', '_', 'a', 'd', 'd'}

func automaton_find(tls *libc.TLS, name uintptr) (r uintptr) {
	var last int32
	_ = last
	return find_automaton(tls, name, unsafe.Pointer(&last))
}

func automaton_findid(tls *libc.TLS, id int32) (r uintptr) {
	var ptr uintptr
	_ = ptr
	ptr = sc_automaton_tab.Fnext
	for {
		if !(ptr != libc.UintptrFromInt32(0) && int32((*constvalue)(unsafe.Pointer(ptr)).Findex) != id) {
			break
		}
		/* nothing */
		goto _1
	_1:
		;
		ptr = (*constvalue)(unsafe.Pointer(ptr)).Fnext
	}
	return ptr
}

func find_state(tls *libc.TLS, name uintptr, fsa int32, last unsafe.Pointer) (r uintptr) {
	var ptr uintptr
	var v1 bool
	_, _ = ptr, v1
	if v1 = last != nil; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27003, __ccgo_ts+27014, int32(124), uintptr(unsafe.Pointer(&__func__143)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	*(*int32)(last) = 0
	ptr = sc_state_tab.Fnext
	for ptr != libc.UintptrFromInt32(0) {
		if int32((*constvalue)(unsafe.Pointer(ptr)).Findex) == fsa {
			if libc.Xstrcmp(tls, name, ptr+8) == 0 {
				return ptr
			}
			if (*constvalue)(unsafe.Pointer(ptr)).Fvalue > *(*int32)(last) {
				*(*int32)(last) = (*constvalue)(unsafe.Pointer(ptr)).Fvalue
			}
		} /* if */
		ptr = (*constvalue)(unsafe.Pointer(ptr)).Fnext
	} /* while */
	return libc.UintptrFromInt32(0)
}

var __func__143 = [11]int8{'f', 'i', 'n', 'd', '_', 's', 't', 'a', 't', 'e'}

func state_add(tls *libc.TLS, name uintptr, fsa int32) (r uintptr) {
	var last int32
	var ptr uintptr
	var v1 bool
	_, _, _ = last, ptr, v1
	if v1 = libc.Xstrlen(tls, name) < uint64(64); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27024, __ccgo_ts+27014, int32(144), uintptr(unsafe.Pointer(&__func__144)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	ptr = find_state(tls, name, fsa, unsafe.Pointer(&last))
	if ptr == libc.UintptrFromInt32(0) {
		if v1 = fsa <= int32(SHRT_MAX2); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+27074, __ccgo_ts+27014, int32(147), uintptr(unsafe.Pointer(&__func__144)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		ptr = append_constval(tls, uintptr(unsafe.Pointer(&sc_state_tab)), name, last+libc.Int32FromInt32(1), int16(fsa))
	} /* if */
	return ptr
}

var __func__144 = [10]int8{'s', 't', 'a', 't', 'e', '_', 'a', 'd', 'd'}

func state_find(tls *libc.TLS, name uintptr, fsa_id int32) (r uintptr) {
	var last int32
	_ = last /* dummy */
	return find_state(tls, name, fsa_id, unsafe.Pointer(&last))
}

func state_findid(tls *libc.TLS, id int32) (r uintptr) {
	var ptr uintptr
	_ = ptr
	ptr = sc_state_tab.Fnext
	for {
		if !(ptr != libc.UintptrFromInt32(0) && (*constvalue)(unsafe.Pointer(ptr)).Fvalue != id) {
			break
		}
		/* nothing */
		goto _1
	_1:
		;
		ptr = (*constvalue)(unsafe.Pointer(ptr)).Fnext
	}
	return ptr
}

func state_buildlist(tls *libc.TLS, list uintptr, listsize uintptr, count uintptr, stateid int32) {
	var idx int32
	var v1 bool
	_, _ = idx, v1
	if v1 = list != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27090, __ccgo_ts+27014, int32(171), uintptr(unsafe.Pointer(&__func__145)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = listsize != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27101, __ccgo_ts+27014, int32(172), uintptr(unsafe.Pointer(&__func__145)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = *(*int32)(__ccgo_ptr(listsize)) >= 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27116, __ccgo_ts+27014, int32(173), uintptr(unsafe.Pointer(&__func__145)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = count != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27129, __ccgo_ts+27014, int32(174), uintptr(unsafe.Pointer(&__func__145)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = *(*int32)(__ccgo_ptr(count)) >= 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27141, __ccgo_ts+27014, int32(175), uintptr(unsafe.Pointer(&__func__145)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = *(*int32)(__ccgo_ptr(count)) <= *(*int32)(__ccgo_ptr(listsize)); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27151, __ccgo_ts+27014, int32(176), uintptr(unsafe.Pointer(&__func__145)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if *(*int32)(__ccgo_ptr(count)) == *(*int32)(__ccgo_ptr(listsize)) {
		/* To avoid constantly calling malloc(), the list is grown by 4 states at
		 * a time.
		 */
		*(*int32)(__ccgo_ptr(listsize)) += int32(4)
		*(*uintptr)(__ccgo_ptr(list)) = libc.Xrealloc(tls, *(*uintptr)(__ccgo_ptr(list)), libc.Uint64FromInt32(*(*int32)(__ccgo_ptr(listsize)))*uint64(4))
		if *(*uintptr)(__ccgo_ptr(list)) == libc.UintptrFromInt32(0) {
			error1(tls, int32(103), 0)
		} /* insufficient memory */
	} /* if */
	/* find the insertion point (the list has to stay sorted) */
	idx = 0
	for {
		if !(idx < *(*int32)(__ccgo_ptr(count)) && *(*int32)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(list + uintptr(idx)*8)))) < stateid) {
			break
		}
		/* nothing */
		goto _7
	_7:
		;
		idx = idx + 1
	}
	if idx < *(*int32)(__ccgo_ptr(count)) {
		libc.Xmemmove(tls, *(*uintptr)(__ccgo_ptr(list))+uintptr(idx+int32(1))*4, *(*uintptr)(__ccgo_ptr(list))+uintptr(idx)*4, libc.Uint64FromInt32(libc.Int32FromUint64(libc.Uint64FromInt32(*(*int32)(__ccgo_ptr(count))-idx+libc.Int32FromInt32(1))*libc.Uint64FromInt64(4))))
	}
	*(*int32)(__ccgo_ptr(*(*uintptr)(__ccgo_ptr(list)) + uintptr(idx)*4)) = stateid
	*(*int32)(__ccgo_ptr(count)) += int32(1)
}

var __func__145 = [16]int8{'s', 't', 'a', 't', 'e', '_', 'b', 'u', 'i', 'l', 'd', 'l', 'i', 's', 't'}

func state_findlist(tls *libc.TLS, list uintptr, count int32, fsa int32, last unsafe.Pointer) (r uintptr) {
	var i int32
	var ptr uintptr
	var v1 bool
	_, _, _ = i, ptr, v1
	if v1 = count > 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27169, __ccgo_ts+27014, int32(202), uintptr(unsafe.Pointer(&__func__146)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = last != nil; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27003, __ccgo_ts+27014, int32(203), uintptr(unsafe.Pointer(&__func__146)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	*(*int32)(last) = 0
	ptr = statelist_tab.Fnext
	for ptr != libc.UintptrFromInt32(0) {
		if (*statelist)(unsafe.Pointer(ptr)).Flistid > *(*int32)(last) {
			*(*int32)(last) = (*statelist)(unsafe.Pointer(ptr)).Flistid
		}
		if (*statelist)(unsafe.Pointer(ptr)).Ffsa == fsa && (*statelist)(unsafe.Pointer(ptr)).Fnumstates == count {
			/* compare all states */
			i = 0
			for {
				if !(i < count && *(*int32)(__ccgo_ptr((*statelist)(unsafe.Pointer(ptr)).Fstates + uintptr(i)*4)) == *(*int32)(__ccgo_ptr(list + uintptr(i)*4))) {
					break
				}
				/* nothing */
				goto _3
			_3:
				;
				i = i + 1
			}
			if i == count {
				return ptr
			}
		} /* if */
		ptr = (*statelist)(unsafe.Pointer(ptr)).Fnext
	} /* while */
	return libc.UintptrFromInt32(0)
}

var __func__146 = [15]int8{'s', 't', 'a', 't', 'e', '_', 'f', 'i', 'n', 'd', 'l', 'i', 's', 't'}

func state_getlist_ptr(tls *libc.TLS, listid int32) (r uintptr) {
	var ptr uintptr
	var v1 bool
	_, _ = ptr, v1
	if v1 = listid > 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+11526, __ccgo_ts+27014, int32(225), uintptr(unsafe.Pointer(&__func__147)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	ptr = statelist_tab.Fnext
	for {
		if !(ptr != libc.UintptrFromInt32(0) && (*statelist)(unsafe.Pointer(ptr)).Flistid != listid) {
			break
		}
		/* nothing */
		goto _2
	_2:
		;
		ptr = (*statelist)(unsafe.Pointer(ptr)).Fnext
	}
	return ptr
}

var __func__147 = [18]int8{'s', 't', 'a', 't', 'e', '_', 'g', 'e', 't', 'l', 'i', 's', 't', '_', 'p', 't', 'r'}

func state_addlist(tls *libc.TLS, list uintptr, count int32, fsa int32) (r int32) {
	var last int32
	var ptr, v3 uintptr
	var v1 bool
	_, _, _, _ = last, ptr, v1, v3
	if v1 = list != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27090, __ccgo_ts+27014, int32(236), uintptr(unsafe.Pointer(&__func__148)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = count > 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27169, __ccgo_ts+27014, int32(237), uintptr(unsafe.Pointer(&__func__148)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	ptr = state_findlist(tls, list, count, fsa, unsafe.Pointer(&last))
	if ptr == libc.UintptrFromInt32(0) {
		v3 = libc.Xmalloc(tls, uint64(32))
		ptr = v3
		if v3 == libc.UintptrFromInt32(0) {
			error1(tls, int32(103), 0)
		} /* insufficient memory */
		v3 = libc.Xmalloc(tls, libc.Uint64FromInt32(count)*uint64(4))
		(*statelist)(unsafe.Pointer(ptr)).Fstates = v3
		if v3 == libc.UintptrFromInt32(0) {
			libc.Xfree(tls, ptr)
			error1(tls, int32(103), 0) /* insufficient memory */
		} /* if */
		libc.Xmemcpy(tls, (*statelist)(unsafe.Pointer(ptr)).Fstates, list, libc.Uint64FromInt32(count)*uint64(4))
		(*statelist)(unsafe.Pointer(ptr)).Fnumstates = count
		(*statelist)(unsafe.Pointer(ptr)).Ffsa = fsa
		(*statelist)(unsafe.Pointer(ptr)).Flistid = last + int32(1)
		(*statelist)(unsafe.Pointer(ptr)).Fnext = statelist_tab.Fnext
		statelist_tab.Fnext = ptr
	} /* if */
	if v1 = ptr != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+4796, __ccgo_ts+27014, int32(253), uintptr(unsafe.Pointer(&__func__148)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	return (*statelist)(unsafe.Pointer(ptr)).Flistid
}

var __func__148 = [14]int8{'s', 't', 'a', 't', 'e', '_', 'a', 'd', 'd', 'l', 'i', 's', 't'}

func state_deletetable(tls *libc.TLS) {
	var ptr uintptr
	var v1 bool
	_, _ = ptr, v1
	for statelist_tab.Fnext != libc.UintptrFromInt32(0) {
		ptr = statelist_tab.Fnext
		/* unlink first */
		statelist_tab.Fnext = (*statelist)(unsafe.Pointer(ptr)).Fnext
		/* then delete */
		if v1 = (*statelist)(unsafe.Pointer(ptr)).Fstates != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+27177, __ccgo_ts+27014, int32(266), uintptr(unsafe.Pointer(&__func__149)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		libc.Xfree(tls, (*statelist)(unsafe.Pointer(ptr)).Fstates)
		libc.Xfree(tls, ptr)
	} /* while */
}

var __func__149 = [18]int8{'s', 't', 'a', 't', 'e', '_', 'd', 'e', 'l', 'e', 't', 'e', 't', 'a', 'b', 'l', 'e'}

func state_getfsa(tls *libc.TLS, listid int32) (r int32) {
	var ptr uintptr
	var v1 int32
	_, _ = ptr, v1
	ptr = state_getlist_ptr(tls, listid)
	if ptr != libc.UintptrFromInt32(0) {
		v1 = (*statelist)(unsafe.Pointer(ptr)).Ffsa
	} else {
		v1 = -int32(1)
	}
	return v1 /* fsa 0 exists */
}

func state_count(tls *libc.TLS, listid int32) (r int32) {
	var ptr uintptr
	_ = ptr
	ptr = state_getlist_ptr(tls, listid)
	if ptr == libc.UintptrFromInt32(0) {
		return 0
	} /* unknown list, no states in it */
	return (*statelist)(unsafe.Pointer(ptr)).Fnumstates
}

func state_inlist(tls *libc.TLS, listid int32, state int32) (r int32) {
	var i int32
	var ptr uintptr
	_, _ = i, ptr
	ptr = state_getlist_ptr(tls, listid)
	if ptr == libc.UintptrFromInt32(0) {
		return FALSE
	} /* unknown list, state not in it */
	i = 0
	for {
		if !(i < (*statelist)(unsafe.Pointer(ptr)).Fnumstates) {
			break
		}
		if *(*int32)(__ccgo_ptr((*statelist)(unsafe.Pointer(ptr)).Fstates + uintptr(i)*4)) == state {
			return int32(TRUE)
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	return FALSE
}

func state_listitem(tls *libc.TLS, listid int32, index int32) (r int32) {
	var ptr uintptr
	var v1 bool
	_, _ = ptr, v1
	ptr = state_getlist_ptr(tls, listid)
	if v1 = ptr != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+4796, __ccgo_ts+27014, int32(305), uintptr(unsafe.Pointer(&__func__150)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = index >= 0 && index < (*statelist)(unsafe.Pointer(ptr)).Fnumstates; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27195, __ccgo_ts+27014, int32(306), uintptr(unsafe.Pointer(&__func__150)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	return *(*int32)(__ccgo_ptr((*statelist)(unsafe.Pointer(ptr)).Fstates + uintptr(index)*4))
}

var __func__150 = [15]int8{'s', 't', 'a', 't', 'e', '_', 'l', 'i', 's', 't', 'i', 't', 'e', 'm'}

// C documentation
//
//	/* This function searches whether one of the states in the list of statelist id's
//	 * of a symbol exists in any other statelist id's of the same function; it also
//	 * verifies that all definitions of the symbol are in the same automaton.
//	 */
func state_conflict(tls *libc.TLS, root uintptr) {
	bp := tls.Alloc(16)
	defer tls.Free(16)
	var psrc, ptgt, srcptr, sym, tgtptr uintptr
	var s, t int32
	var v1 bool
	_, _, _, _, _, _, _, _ = psrc, ptgt, s, srcptr, sym, t, tgtptr, v1
	if v1 = root != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9353, __ccgo_ts+27014, int32(321), uintptr(unsafe.Pointer(&__func__151)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	sym = (*symbol)(unsafe.Pointer(root)).Fnext
	for {
		if !(sym != libc.UintptrFromInt32(0)) {
			break
		}
		if (*symbol)(unsafe.Pointer(sym)).Fparent != libc.UintptrFromInt32(0) || int32((*symbol)(unsafe.Pointer(sym)).Fident) != int32(iFUNCTN) {
			goto _2
		} /* hierarchical data type or no function */
		if (*symbol)(unsafe.Pointer(sym)).Fstates == libc.UintptrFromInt32(0) {
			goto _2
		} /* this function has no states */
		srcptr = (*constvalue)(unsafe.Pointer((*symbol)(unsafe.Pointer(sym)).Fstates)).Fnext
		for {
			if !(srcptr != libc.UintptrFromInt32(0)) {
				break
			}
			if int32((*constvalue)(unsafe.Pointer(srcptr)).Findex) == -int32(1) {
				goto _3
			} /* state list id -1 is a special case */
			psrc = state_getlist_ptr(tls, int32((*constvalue)(unsafe.Pointer(srcptr)).Findex))
			if v1 = psrc != libc.UintptrFromInt32(0); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+27228, __ccgo_ts+27014, int32(331), uintptr(unsafe.Pointer(&__func__151)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			tgtptr = (*constvalue)(unsafe.Pointer(srcptr)).Fnext
			for {
				if !(tgtptr != libc.UintptrFromInt32(0)) {
					break
				}
				if int32((*constvalue)(unsafe.Pointer(tgtptr)).Findex) == -int32(1) {
					goto _5
				} /* state list id -1 is a special case */
				ptgt = state_getlist_ptr(tls, int32((*constvalue)(unsafe.Pointer(tgtptr)).Findex))
				if v1 = ptgt != libc.UintptrFromInt32(0); !v1 {
					libc.X__assert_fail(tls, __ccgo_ts+27239, __ccgo_ts+27014, int32(336), uintptr(unsafe.Pointer(&__func__151)))
				}
				_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
				if (*statelist)(unsafe.Pointer(psrc)).Ffsa != (*statelist)(unsafe.Pointer(ptgt)).Ffsa && libc.Xstrcmp(tls, sym+16, __ccgo_ts+4692) != 0 {
					error1(tls, int32(83), libc.VaList(bp+8, sym+16))
				} /* this function is part of another machine */
				s = 0
				for {
					if !(s < (*statelist)(unsafe.Pointer(psrc)).Fnumstates) {
						break
					}
					t = 0
					for {
						if !(t < (*statelist)(unsafe.Pointer(ptgt)).Fnumstates) {
							break
						}
						if *(*int32)(__ccgo_ptr((*statelist)(unsafe.Pointer(psrc)).Fstates + uintptr(s)*4)) == *(*int32)(__ccgo_ptr((*statelist)(unsafe.Pointer(ptgt)).Fstates + uintptr(t)*4)) {
							error1(tls, int32(84), libc.VaList(bp+8, sym+16))
						}
						goto _8
					_8:
						;
						t = t + 1
					}
					goto _7
				_7:
					;
					s = s + 1
				} /* state conflict */
				goto _5
			_5:
				;
				tgtptr = (*constvalue)(unsafe.Pointer(tgtptr)).Fnext
			} /* for (tgtptr) */
			goto _3
		_3:
			;
			srcptr = (*constvalue)(unsafe.Pointer(srcptr)).Fnext
		} /* for (srcptr) */
		goto _2
	_2:
		;
		sym = (*symbol)(unsafe.Pointer(sym)).Fnext
	} /* for (sym) */
}

var __func__151 = [15]int8{'s', 't', 'a', 't', 'e', '_', 'c', 'o', 'n', 'f', 'l', 'i', 'c', 't'}

const LONGCAST = "cell"
const PUBLIC_CHAR2 = 64
const SHRT_MAX3 = 0x7fff
const flgDEPRECATED4 = 1

// C documentation
//
//	/* a "private" implementation of strdup(), so that porting
//	 * to other memory allocators becomes easier.
//	 * By Søren Hannibal.
//	 */
func duplicatestring(tls *libc.TLS, sourcestring uintptr) (r uintptr) {
	var result uintptr
	_ = result
	result = libc.Xmalloc(tls, libc.Xstrlen(tls, sourcestring)+uint64(1))
	libc.Xstrcpy(tls, result, sourcestring)
	return result
}

func insert_stringpair(tls *libc.TLS, root uintptr, first uintptr, second uintptr, matchlength int32) (r uintptr) {
	var cur, pred, v4 uintptr
	var v1 bool
	_, _, _, _ = cur, pred, v1, v4
	if v1 = root != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9353, __ccgo_ts+27250, int32(51), uintptr(unsafe.Pointer(&__func__152)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = first != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27259, __ccgo_ts+27250, int32(52), uintptr(unsafe.Pointer(&__func__152)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = second != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27271, __ccgo_ts+27250, int32(53), uintptr(unsafe.Pointer(&__func__152)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	/* create a new node, and check whether all is okay */
	v4 = libc.Xmalloc(tls, uint64(40))
	cur = v4
	if v4 == libc.UintptrFromInt32(0) {
		return libc.UintptrFromInt32(0)
	}
	(*stringpair)(unsafe.Pointer(cur)).Ffirst = duplicatestring(tls, first)
	(*stringpair)(unsafe.Pointer(cur)).Fsecond = duplicatestring(tls, second)
	(*stringpair)(unsafe.Pointer(cur)).Fmatchlength = matchlength
	if (*stringpair)(unsafe.Pointer(cur)).Ffirst == libc.UintptrFromInt32(0) || (*stringpair)(unsafe.Pointer(cur)).Fsecond == libc.UintptrFromInt32(0) {
		if (*stringpair)(unsafe.Pointer(cur)).Ffirst != libc.UintptrFromInt32(0) {
			libc.Xfree(tls, (*stringpair)(unsafe.Pointer(cur)).Ffirst)
		}
		if (*stringpair)(unsafe.Pointer(cur)).Fsecond != libc.UintptrFromInt32(0) {
			libc.Xfree(tls, (*stringpair)(unsafe.Pointer(cur)).Fsecond)
		}
		libc.Xfree(tls, cur)
		return libc.UintptrFromInt32(0)
	} /* if */
	/* link the node to the tree, find the position */
	pred = root
	for {
		if !((*stringpair)(unsafe.Pointer(pred)).Fnext != libc.UintptrFromInt32(0) && libc.Xstrcmp(tls, (*s_stringpair)(unsafe.Pointer((*stringpair)(unsafe.Pointer(pred)).Fnext)).Ffirst, first) < 0) {
			break
		}
		/* nothing */
		goto _5
	_5:
		;
		pred = (*stringpair)(unsafe.Pointer(pred)).Fnext
	}
	(*stringpair)(unsafe.Pointer(cur)).Fnext = (*stringpair)(unsafe.Pointer(pred)).Fnext
	(*stringpair)(unsafe.Pointer(pred)).Fnext = cur
	return cur
}

var __func__152 = [18]int8{'i', 'n', 's', 'e', 'r', 't', '_', 's', 't', 'r', 'i', 'n', 'g', 'p', 'a', 'i', 'r'}

func delete_stringpairtable(tls *libc.TLS, root uintptr) {
	var cur, next uintptr
	var v1 bool
	_, _, _ = cur, next, v1
	if v1 = root != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9353, __ccgo_ts+27250, int32(80), uintptr(unsafe.Pointer(&__func__153)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	cur = (*stringpair)(unsafe.Pointer(root)).Fnext
	for cur != libc.UintptrFromInt32(0) {
		next = (*stringpair)(unsafe.Pointer(cur)).Fnext
		if v1 = (*stringpair)(unsafe.Pointer(cur)).Ffirst != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+27284, __ccgo_ts+27250, int32(84), uintptr(unsafe.Pointer(&__func__153)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if v1 = (*stringpair)(unsafe.Pointer(cur)).Fsecond != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+27301, __ccgo_ts+27250, int32(85), uintptr(unsafe.Pointer(&__func__153)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		libc.Xfree(tls, (*stringpair)(unsafe.Pointer(cur)).Ffirst)
		libc.Xfree(tls, (*stringpair)(unsafe.Pointer(cur)).Fsecond)
		libc.Xfree(tls, cur)
		cur = next
	} /* while */
	libc.Xmemset(tls, root, 0, uint64(40))
}

var __func__153 = [23]int8{'d', 'e', 'l', 'e', 't', 'e', '_', 's', 't', 'r', 'i', 'n', 'g', 'p', 'a', 'i', 'r', 't', 'a', 'b', 'l', 'e'}

func find_stringpair(tls *libc.TLS, cur uintptr, first uintptr, matchlength int32) (r uintptr) {
	var result int32
	var v1 bool
	_, _ = result, v1
	result = 0
	if v1 = matchlength > 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27319, __ccgo_ts+27250, int32(98), uintptr(unsafe.Pointer(&__func__154)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0) /* the function cannot handle zero-length comparison */
	if v1 = first != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27259, __ccgo_ts+27250, int32(99), uintptr(unsafe.Pointer(&__func__154)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	for cur != libc.UintptrFromInt32(0) && result <= 0 {
		result = int32(*(*int8)(__ccgo_ptr((*stringpair)(unsafe.Pointer(cur)).Ffirst))) - int32(*(*int8)(__ccgo_ptr(first)))
		if result == 0 && matchlength == (*stringpair)(unsafe.Pointer(cur)).Fmatchlength {
			result = libc.Xstrncmp(tls, (*stringpair)(unsafe.Pointer(cur)).Ffirst, first, libc.Uint64FromInt32(matchlength))
			if result == 0 {
				return cur
			}
		} /* if */
		cur = (*stringpair)(unsafe.Pointer(cur)).Fnext
	} /* while */
	return libc.UintptrFromInt32(0)
}

var __func__154 = [16]int8{'f', 'i', 'n', 'd', '_', 's', 't', 'r', 'i', 'n', 'g', 'p', 'a', 'i', 'r'}

func delete_stringpair(tls *libc.TLS, root uintptr, item uintptr) (r int32) {
	var cur uintptr
	var v1 bool
	_, _ = cur, v1
	if v1 = root != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9353, __ccgo_ts+27250, int32(116), uintptr(unsafe.Pointer(&__func__155)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	cur = root
	for (*stringpair)(unsafe.Pointer(cur)).Fnext != libc.UintptrFromInt32(0) {
		if (*stringpair)(unsafe.Pointer(cur)).Fnext == item {
			(*stringpair)(unsafe.Pointer(cur)).Fnext = (*stringpair)(unsafe.Pointer(item)).Fnext /* unlink from list */
			if v1 = (*stringpair)(unsafe.Pointer(item)).Ffirst != libc.UintptrFromInt32(0); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+27333, __ccgo_ts+27250, int32(121), uintptr(unsafe.Pointer(&__func__155)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if v1 = (*stringpair)(unsafe.Pointer(item)).Fsecond != libc.UintptrFromInt32(0); !v1 {
				libc.X__assert_fail(tls, __ccgo_ts+27351, __ccgo_ts+27250, int32(122), uintptr(unsafe.Pointer(&__func__155)))
			}
			_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
			libc.Xfree(tls, (*stringpair)(unsafe.Pointer(item)).Ffirst)
			libc.Xfree(tls, (*stringpair)(unsafe.Pointer(item)).Fsecond)
			libc.Xfree(tls, item)
			return int32(TRUE)
		} /* if */
		cur = (*stringpair)(unsafe.Pointer(cur)).Fnext
	} /* while */
	return FALSE
}

var __func__155 = [18]int8{'d', 'e', 'l', 'e', 't', 'e', '_', 's', 't', 'r', 'i', 'n', 'g', 'p', 'a', 'i', 'r'}

// C documentation
//
//	/* ----- string list functions ----------------------------------- */
func insert_string(tls *libc.TLS, root uintptr, string1 uintptr) (r uintptr) {
	var cur, v2 uintptr
	var v1 bool
	_, _, _ = cur, v1, v2
	if v1 = string1 != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27370, __ccgo_ts+27250, int32(138), uintptr(unsafe.Pointer(&__func__156)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	v2 = libc.Xmalloc(tls, uint64(16))
	cur = v2
	if v2 == libc.UintptrFromInt32(0) {
		error1(tls, int32(103), 0)
	} /* insufficient memory (fatal error) */
	v2 = duplicatestring(tls, string1)
	(*stringlist)(unsafe.Pointer(cur)).Fline = v2
	if v2 == libc.UintptrFromInt32(0) {
		error1(tls, int32(103), 0)
	} /* insufficient memory (fatal error) */
	/* insert as "last" */
	if v1 = root != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9353, __ccgo_ts+27250, int32(144), uintptr(unsafe.Pointer(&__func__156)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	for (*stringlist)(unsafe.Pointer(root)).Fnext != libc.UintptrFromInt32(0) {
		root = (*stringlist)(unsafe.Pointer(root)).Fnext
	}
	(*stringlist)(unsafe.Pointer(cur)).Fnext = (*stringlist)(unsafe.Pointer(root)).Fnext
	(*stringlist)(unsafe.Pointer(root)).Fnext = cur
	return cur
}

var __func__156 = [14]int8{'i', 'n', 's', 'e', 'r', 't', '_', 's', 't', 'r', 'i', 'n', 'g'}

func get_string(tls *libc.TLS, root uintptr, index int32) (r uintptr) {
	var cur uintptr
	var v1 bool
	var v2 int32
	_, _, _ = cur, v1, v2
	if v1 = root != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9353, __ccgo_ts+27250, int32(156), uintptr(unsafe.Pointer(&__func__157)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	cur = (*stringlist)(unsafe.Pointer(root)).Fnext
	for {
		if v1 = cur != libc.UintptrFromInt32(0); v1 {
			v2 = index
			index = index - 1
		}
		if !(v1 && v2 > 0) {
			break
		}
		cur = (*stringlist)(unsafe.Pointer(cur)).Fnext
	}
	if cur != libc.UintptrFromInt32(0) {
		if v1 = (*stringlist)(unsafe.Pointer(cur)).Fline != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+27383, __ccgo_ts+27250, int32(161), uintptr(unsafe.Pointer(&__func__157)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		return (*stringlist)(unsafe.Pointer(cur)).Fline
	} /* if */
	return libc.UintptrFromInt32(0)
}

var __func__157 = [11]int8{'g', 'e', 't', '_', 's', 't', 'r', 'i', 'n', 'g'}

func delete_string(tls *libc.TLS, root uintptr, index int32) (r int32) {
	var cur, item uintptr
	var v1 bool
	_, _, _ = cur, item, v1
	if v1 = root != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9353, __ccgo_ts+27250, int32(171), uintptr(unsafe.Pointer(&__func__158)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	cur = root
	for {
		if !((*stringlist)(unsafe.Pointer(cur)).Fnext != libc.UintptrFromInt32(0) && index > 0) {
			break
		}
		/* nothing */
		goto _2
	_2:
		;
		cur = (*stringlist)(unsafe.Pointer(cur)).Fnext
		index = index - 1
	}
	if (*stringlist)(unsafe.Pointer(cur)).Fnext != libc.UintptrFromInt32(0) {
		item = (*stringlist)(unsafe.Pointer(cur)).Fnext
		(*stringlist)(unsafe.Pointer(cur)).Fnext = (*stringlist)(unsafe.Pointer(item)).Fnext /* unlink from list */
		if v1 = (*stringlist)(unsafe.Pointer(item)).Fline != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+27399, __ccgo_ts+27250, int32(177), uintptr(unsafe.Pointer(&__func__158)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		libc.Xfree(tls, (*stringlist)(unsafe.Pointer(item)).Fline)
		libc.Xfree(tls, item)
		return int32(TRUE)
	} /* if */
	return FALSE
}

var __func__158 = [14]int8{'d', 'e', 'l', 'e', 't', 'e', '_', 's', 't', 'r', 'i', 'n', 'g'}

func delete_stringtable(tls *libc.TLS, root uintptr) {
	var cur, next uintptr
	var v1 bool
	_, _, _ = cur, next, v1
	if v1 = root != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+9353, __ccgo_ts+27250, int32(189), uintptr(unsafe.Pointer(&__func__159)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	cur = (*stringlist)(unsafe.Pointer(root)).Fnext
	for cur != libc.UintptrFromInt32(0) {
		next = (*stringlist)(unsafe.Pointer(cur)).Fnext
		if v1 = (*stringlist)(unsafe.Pointer(cur)).Fline != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+27383, __ccgo_ts+27250, int32(193), uintptr(unsafe.Pointer(&__func__159)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		libc.Xfree(tls, (*stringlist)(unsafe.Pointer(cur)).Fline)
		libc.Xfree(tls, cur)
		cur = next
	} /* while */
	libc.Xmemset(tls, root, 0, uint64(16))
}

var __func__159 = [19]int8{'d', 'e', 'l', 'e', 't', 'e', '_', 's', 't', 'r', 'i', 'n', 'g', 't', 'a', 'b', 'l', 'e'}

// C documentation
//
//	/* ----- alias table --------------------------------------------- */
var alias_tab = stringpair{} /* alias table */
func insert_alias(tls *libc.TLS, name uintptr, alias uintptr) (r uintptr) {
	var cur, v5 uintptr
	var v1 bool
	_, _, _ = cur, v1, v5
	if v1 = name != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+4351, __ccgo_ts+27250, int32(209), uintptr(unsafe.Pointer(&__func__160)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = libc.Xstrlen(tls, name) <= uint64(sNAMEMAX); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+6559, __ccgo_ts+27250, int32(210), uintptr(unsafe.Pointer(&__func__160)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = alias != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27416, __ccgo_ts+27250, int32(211), uintptr(unsafe.Pointer(&__func__160)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = libc.Xstrlen(tls, alias) <= uint64(sNAMEMAX); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27428, __ccgo_ts+27250, int32(212), uintptr(unsafe.Pointer(&__func__160)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	v5 = insert_stringpair(tls, uintptr(unsafe.Pointer(&alias_tab)), name, alias, libc.Int32FromUint64(libc.Xstrlen(tls, name)))
	cur = v5
	if v5 == libc.UintptrFromInt32(0) {
		error1(tls, int32(103), 0)
	} /* insufficient memory (fatal error) */
	return cur
}

var __func__160 = [13]int8{'i', 'n', 's', 'e', 'r', 't', '_', 'a', 'l', 'i', 'a', 's'}

func lookup_alias(tls *libc.TLS, target uintptr, name uintptr) (r int32) {
	var cur uintptr
	var v1 bool
	_, _ = cur, v1
	cur = find_stringpair(tls, alias_tab.Fnext, name, libc.Int32FromUint64(libc.Xstrlen(tls, name)))
	if cur != libc.UintptrFromInt32(0) {
		if v1 = libc.Xstrlen(tls, (*stringpair)(unsafe.Pointer(cur)).Fsecond) <= uint64(sNAMEMAX); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+27452, __ccgo_ts+27250, int32(222), uintptr(unsafe.Pointer(&__func__161)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		libc.Xstrcpy(tls, target, (*stringpair)(unsafe.Pointer(cur)).Fsecond)
	} /* if */
	return libc.BoolInt32(cur != libc.UintptrFromInt32(0))
}

var __func__161 = [13]int8{'l', 'o', 'o', 'k', 'u', 'p', '_', 'a', 'l', 'i', 'a', 's'}

func delete_aliastable(tls *libc.TLS) {
	delete_stringpairtable(tls, uintptr(unsafe.Pointer(&alias_tab)))
}

// C documentation
//
//	/* ----- include paths list -------------------------------------- */
var includepaths = stringlist{} /* directory list for include files */
func insert_path(tls *libc.TLS, path uintptr) (r uintptr) {
	return insert_string(tls, uintptr(unsafe.Pointer(&includepaths)), path)
}

func get_path(tls *libc.TLS, index int32) (r uintptr) {
	return get_string(tls, uintptr(unsafe.Pointer(&includepaths)), index)
}

func delete_pathtable(tls *libc.TLS) {
	var v1 bool
	_ = v1
	delete_stringtable(tls, uintptr(unsafe.Pointer(&includepaths)))
	if v1 = includepaths.Fnext == libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27482, __ccgo_ts+27250, int32(249), uintptr(unsafe.Pointer(&__func__162)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
}

var __func__162 = [17]int8{'d', 'e', 'l', 'e', 't', 'e', '_', 'p', 'a', 't', 'h', 't', 'a', 'b', 'l', 'e'}

/* ----- text substitution patterns ------------------------------ */

var substpair = stringpair{} /* list of substitution pairs */

var substindex [59]uintptr /* quick index to first character */
func adjustindex(tls *libc.TLS, c int8) {
	var cur uintptr
	var v1 bool
	_, _ = cur, v1
	if v1 = int32(c) >= int32('A') && int32(c) <= int32('Z') || int32(c) >= int32('a') && int32(c) <= int32('z') || int32(c) == int32('_') || int32(c) == int32('@'); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27506, __ccgo_ts+27250, int32(262), uintptr(unsafe.Pointer(&__func__163)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = libc.Bool(libc.Bool(libc.Bool(int32('@') < int32('A')) && libc.Bool(int32('A') < int32('_'))) && libc.Bool(int32('_') < int32('z'))); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27571, __ccgo_ts+27250, int32(263), uintptr(unsafe.Pointer(&__func__163)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	cur = substpair.Fnext
	for {
		if !(cur != libc.UintptrFromInt32(0) && int32(*(*int8)(__ccgo_ptr((*stringpair)(unsafe.Pointer(cur)).Ffirst))) != int32(c)) {
			break
		}
		/* nothing */
		goto _3
	_3:
		;
		cur = (*stringpair)(unsafe.Pointer(cur)).Fnext
	}
	substindex[int32(c)-int32('@')] = cur
}

var __func__163 = [12]int8{'a', 'd', 'j', 'u', 's', 't', 'i', 'n', 'd', 'e', 'x'}

func insert_subst(tls *libc.TLS, pattern uintptr, substitution uintptr, prefixlen int32) (r uintptr) {
	var cur, v3 uintptr
	var v1 bool
	_, _, _ = cur, v1, v3
	if v1 = pattern != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27609, __ccgo_ts+27250, int32(274), uintptr(unsafe.Pointer(&__func__164)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = substitution != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27623, __ccgo_ts+27250, int32(275), uintptr(unsafe.Pointer(&__func__164)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	v3 = insert_stringpair(tls, uintptr(unsafe.Pointer(&substpair)), pattern, substitution, prefixlen)
	cur = v3
	if v3 == libc.UintptrFromInt32(0) {
		error1(tls, int32(103), 0)
	} /* insufficient memory (fatal error) */
	adjustindex(tls, *(*int8)(__ccgo_ptr(pattern)))
	if pc_deprecate != libc.UintptrFromInt32(0) {
		if v1 = cur != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+27642, __ccgo_ts+27250, int32(281), uintptr(unsafe.Pointer(&__func__164)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		v3 = cur + 28
		*(*int8)(unsafe.Pointer(v3)) = int8(int32(*(*int8)(unsafe.Pointer(v3))) | libc.Int32FromInt32(flgDEPRECATED4))
		if sc_status == int32(statWRITE) {
			if (*stringpair)(unsafe.Pointer(cur)).Fdocumentation != libc.UintptrFromInt32(0) {
				libc.Xfree(tls, (*stringpair)(unsafe.Pointer(cur)).Fdocumentation)
				(*stringpair)(unsafe.Pointer(cur)).Fdocumentation = libc.UintptrFromInt32(0)
			} /* if */
			(*stringpair)(unsafe.Pointer(cur)).Fdocumentation = pc_deprecate
		} else {
			libc.Xfree(tls, pc_deprecate)
		} /* if */
		pc_deprecate = libc.UintptrFromInt32(0)
	} else {
		(*stringpair)(unsafe.Pointer(cur)).Fflags = 0
		(*stringpair)(unsafe.Pointer(cur)).Fdocumentation = libc.UintptrFromInt32(0)
	} /* if */
	return cur
}

var __func__164 = [13]int8{'i', 'n', 's', 'e', 'r', 't', '_', 's', 'u', 'b', 's', 't'}

func find_subst(tls *libc.TLS, name uintptr, length int32) (r uintptr) {
	bp := tls.Alloc(32)
	defer tls.Free(32)
	var item, msg, rem, v4 uintptr
	var v1 bool
	_, _, _, _, _ = item, msg, rem, v1, v4
	if v1 = name != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+4351, __ccgo_ts+27250, int32(305), uintptr(unsafe.Pointer(&__func__165)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = length > 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27654, __ccgo_ts+27250, int32(306), uintptr(unsafe.Pointer(&__func__165)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = int32(*(*int8)(__ccgo_ptr(name))) >= int32('A') && int32(*(*int8)(__ccgo_ptr(name))) <= int32('Z') || int32(*(*int8)(__ccgo_ptr(name))) >= int32('a') && int32(*(*int8)(__ccgo_ptr(name))) <= int32('z') || int32(*(*int8)(__ccgo_ptr(name))) == int32('_') || int32(*(*int8)(__ccgo_ptr(name))) == int32('@'); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27663, __ccgo_ts+27250, int32(307), uintptr(unsafe.Pointer(&__func__165)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	item = substindex[int32(*(*int8)(__ccgo_ptr(name)))-int32('@')]
	if item != libc.UintptrFromInt32(0) {
		item = find_stringpair(tls, item, name, length)
	}
	if item != 0 && int32((*stringpair)(unsafe.Pointer(item)).Fflags)&int32(flgDEPRECATED4) != 0 {
		if (*stringpair)(unsafe.Pointer(item)).Fdocumentation != libc.UintptrFromInt32(0) {
			v4 = (*stringpair)(unsafe.Pointer(item)).Fdocumentation
		} else {
			v4 = __ccgo_ts + 648
		}
		msg = v4
		libc.Xstrncpy(tls, uintptr(unsafe.Pointer(&macro)), (*stringpair)(unsafe.Pointer(item)).Ffirst, uint64(128))
		macro[libc.Uint64FromInt64(128)-libc.Uint64FromInt32(1)] = int8('\000')
		/* If macro contains an opening parentheses and a percent sign, then assume that
		 * it takes arguments and remove them from the warning message.
		 */
		v4 = libc.Xstrchr(tls, uintptr(unsafe.Pointer(&macro)), int32('('))
		rem = v4
		if v4 != libc.UintptrFromInt32(0) && libc.Xstrchr(tls, uintptr(unsafe.Pointer(&macro)), int32('%')) > rem {
			*(*int8)(__ccgo_ptr(rem)) = int8('\000')
		}
		error1(tls, int32(233), libc.VaList(bp+8, uintptr(unsafe.Pointer(&macro)), msg)) /* deprecated (macro/constant) */
	}
	return item
}

var __func__165 = [11]int8{'f', 'i', 'n', 'd', '_', 's', 'u', 'b', 's', 't'}

var macro [128]int8

func delete_subst(tls *libc.TLS, name uintptr, length int32) (r int32) {
	var item uintptr
	var v1 bool
	_, _ = item, v1
	if v1 = name != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+4351, __ccgo_ts+27250, int32(333), uintptr(unsafe.Pointer(&__func__166)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = length > 0; !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27654, __ccgo_ts+27250, int32(334), uintptr(unsafe.Pointer(&__func__166)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if v1 = int32(*(*int8)(__ccgo_ptr(name))) >= int32('A') && int32(*(*int8)(__ccgo_ptr(name))) <= int32('Z') || int32(*(*int8)(__ccgo_ptr(name))) >= int32('a') && int32(*(*int8)(__ccgo_ptr(name))) <= int32('z') || int32(*(*int8)(__ccgo_ptr(name))) == int32('_') || int32(*(*int8)(__ccgo_ptr(name))) == int32('@'); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27663, __ccgo_ts+27250, int32(335), uintptr(unsafe.Pointer(&__func__166)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	item = substindex[int32(*(*int8)(__ccgo_ptr(name)))-int32('@')]
	if item != libc.UintptrFromInt32(0) {
		item = find_stringpair(tls, item, name, length)
	}
	if item == libc.UintptrFromInt32(0) {
		return FALSE
	}
	delete_stringpair(tls, uintptr(unsafe.Pointer(&substpair)), item)
	adjustindex(tls, *(*int8)(__ccgo_ptr(name)))
	return int32(TRUE)
}

var __func__166 = [13]int8{'d', 'e', 'l', 'e', 't', 'e', '_', 's', 'u', 'b', 's', 't'}

func delete_substtable(tls *libc.TLS) {
	var i int32
	_ = i
	delete_stringpairtable(tls, uintptr(unsafe.Pointer(&substpair)))
	i = 0
	for {
		if !(libc.Uint64FromInt32(i) < libc.Uint64FromInt64(472)/libc.Uint64FromInt64(8)) {
			break
		}
		substindex[i] = libc.UintptrFromInt32(0)
		goto _1
	_1:
		;
		i = i + 1
	}
}

// C documentation
//
//	/* ----- input file list (explicit files)------------------------- */
var sourcefiles = stringlist{}

func insert_sourcefile(tls *libc.TLS, string1 uintptr) (r uintptr) {
	return insert_string(tls, uintptr(unsafe.Pointer(&sourcefiles)), string1)
}

func get_sourcefile(tls *libc.TLS, index int32) (r uintptr) {
	return get_string(tls, uintptr(unsafe.Pointer(&sourcefiles)), index)
}

func delete_sourcefiletable(tls *libc.TLS) {
	var v1 bool
	_ = v1
	delete_stringtable(tls, uintptr(unsafe.Pointer(&sourcefiles)))
	if v1 = sourcefiles.Fnext == libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27752, __ccgo_ts+27250, int32(373), uintptr(unsafe.Pointer(&__func__167)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
}

var __func__167 = [23]int8{'d', 'e', 'l', 'e', 't', 'e', '_', 's', 'o', 'u', 'r', 'c', 'e', 'f', 'i', 'l', 'e', 't', 'a', 'b', 'l', 'e'}

// C documentation
//
//	/* ----- parsed file list (explicit + included files) ------------ */
var inputfiles = stringlist{}

func insert_inputfile(tls *libc.TLS, string1 uintptr) (r uintptr) {
	if sc_status != int32(statFIRST) {
		return insert_string(tls, uintptr(unsafe.Pointer(&inputfiles)), string1)
	}
	return libc.UintptrFromInt32(0)
}

func get_inputfile(tls *libc.TLS, index int32) (r uintptr) {
	return get_string(tls, uintptr(unsafe.Pointer(&inputfiles)), index)
}

func delete_inputfiletable(tls *libc.TLS) {
	var v1 bool
	_ = v1
	delete_stringtable(tls, uintptr(unsafe.Pointer(&inputfiles)))
	if v1 = inputfiles.Fnext == libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27775, __ccgo_ts+27250, int32(395), uintptr(unsafe.Pointer(&__func__168)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
}

var __func__168 = [22]int8{'d', 'e', 'l', 'e', 't', 'e', '_', 'i', 'n', 'p', 'u', 't', 'f', 'i', 'l', 'e', 't', 'a', 'b', 'l', 'e'}

// C documentation
//
//	/* ----- documentation tags -------------------------------------- */
var docstrings = stringlist{}

func insert_docstring(tls *libc.TLS, string1 uintptr) (r uintptr) {
	return insert_string(tls, uintptr(unsafe.Pointer(&docstrings)), string1)
}

func get_docstring(tls *libc.TLS, index int32) (r uintptr) {
	return get_string(tls, uintptr(unsafe.Pointer(&docstrings)), index)
}

func delete_docstring(tls *libc.TLS, index int32) {
	delete_string(tls, uintptr(unsafe.Pointer(&docstrings)), index)
}

func delete_docstringtable(tls *libc.TLS) {
	var v1 bool
	_ = v1
	delete_stringtable(tls, uintptr(unsafe.Pointer(&docstrings)))
	if v1 = docstrings.Fnext == libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27797, __ccgo_ts+27250, int32(421), uintptr(unsafe.Pointer(&__func__169)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
}

var __func__169 = [22]int8{'d', 'e', 'l', 'e', 't', 'e', '_', 'd', 'o', 'c', 's', 't', 'r', 'i', 'n', 'g', 't', 'a', 'b', 'l', 'e'}

// C documentation
//
//	/* ----- autolisting --------------------------------------------- */
var autolist = stringlist{}

func insert_autolist(tls *libc.TLS, string1 uintptr) (r uintptr) {
	return insert_string(tls, uintptr(unsafe.Pointer(&autolist)), string1)
}

func get_autolist(tls *libc.TLS, index int32) (r uintptr) {
	return get_string(tls, uintptr(unsafe.Pointer(&autolist)), index)
}

func delete_autolisttable(tls *libc.TLS) {
	var v1 bool
	_ = v1
	delete_stringtable(tls, uintptr(unsafe.Pointer(&autolist)))
	if v1 = autolist.Fnext == libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27819, __ccgo_ts+27250, int32(442), uintptr(unsafe.Pointer(&__func__170)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
}

var __func__170 = [21]int8{'d', 'e', 'l', 'e', 't', 'e', '_', 'a', 'u', 't', 'o', 'l', 'i', 's', 't', 't', 'a', 'b', 'l', 'e'}

// C documentation
//
//	/* ----- value pair list ----------------------------------------- */
var heaplist = valuepair{}

func push_heaplist(tls *libc.TLS, first int64, second int64) (r uintptr) {
	var cur, last, v1 uintptr
	_, _, _ = cur, last, v1
	v1 = libc.Xmalloc(tls, uint64(24))
	cur = v1
	if v1 == libc.UintptrFromInt32(0) {
		error1(tls, int32(103), 0)
	} /* insufficient memory (fatal error) */
	(*valuepair)(unsafe.Pointer(cur)).Ffirst = first
	(*valuepair)(unsafe.Pointer(cur)).Fsecond = second
	(*valuepair)(unsafe.Pointer(cur)).Fnext = libc.UintptrFromInt32(0)
	last = uintptr(unsafe.Pointer(&heaplist))
	for {
		if !((*valuepair)(unsafe.Pointer(last)).Fnext != libc.UintptrFromInt32(0)) {
			break
		}
		/* nothing */
		goto _2
	_2:
		;
		last = (*valuepair)(unsafe.Pointer(last)).Fnext
	}
	(*valuepair)(unsafe.Pointer(last)).Fnext = cur
	return cur
}

func popfront_heaplist(tls *libc.TLS, first uintptr, second uintptr) (r int32) {
	var front uintptr
	_ = front
	front = heaplist.Fnext
	if front == libc.UintptrFromInt32(0) {
		return 0
	}
	/* copy fields */
	*(*int64)(__ccgo_ptr(first)) = (*valuepair)(unsafe.Pointer(front)).Ffirst
	*(*int64)(__ccgo_ptr(second)) = (*valuepair)(unsafe.Pointer(front)).Fsecond
	/* unlink and free */
	heaplist.Fnext = (*valuepair)(unsafe.Pointer(front)).Fnext
	libc.Xfree(tls, front)
	return int32(1)
}

func delete_heaplisttable(tls *libc.TLS) {
	var cur uintptr
	_ = cur
	for heaplist.Fnext != libc.UintptrFromInt32(0) {
		cur = heaplist.Fnext
		heaplist.Fnext = (*valuepair)(unsafe.Pointer(cur)).Fnext
		libc.Xfree(tls, cur)
	} /* while */
}

/* ----- debug information --------------------------------------- */

var dbgstrings = stringlist{}

func insert_dbgfile(tls *libc.TLS, filename uintptr) (r uintptr) {
	bp := tls.Alloc(4160)
	defer tls.Free(4160)
	var v1 bool
	var _ /* string at bp+0 */ [4136]int8
	_ = v1
	if sc_status == int32(statWRITE) && sc_debug&int32(sSYMBOLIC) != 0 {
		if v1 = filename != libc.UintptrFromInt32(0); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+767, __ccgo_ts+27250, int32(501), uintptr(unsafe.Pointer(&__func__171)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if v1 = libc.Xstrlen(tls, filename)+uint64(40) < uint64(4136); !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+27839, __ccgo_ts+27250, int32(502), uintptr(unsafe.Pointer(&__func__171)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		libc.Xsprintf(tls, bp, __ccgo_ts+27873, libc.VaList(bp+4144, int64(code_idx), filename))
		return insert_string(tls, uintptr(unsafe.Pointer(&dbgstrings)), bp)
	} /* if */
	return libc.UintptrFromInt32(0)
}

var __func__171 = [15]int8{'i', 'n', 's', 'e', 'r', 't', '_', 'd', 'b', 'g', 'f', 'i', 'l', 'e'}

func insert_dbgline(tls *libc.TLS, linenr int32) (r uintptr) {
	bp := tls.Alloc(64)
	defer tls.Free(64)
	var _ /* string at bp+0 */ [40]int8
	if sc_status == int32(statWRITE) && sc_debug&int32(sSYMBOLIC) != 0 {
		if linenr > 0 {
			linenr = linenr - 1
		} /* line numbers are zero-based in the debug information */
		libc.Xsprintf(tls, bp, __ccgo_ts+27884, libc.VaList(bp+48, int64(code_idx), linenr))
		return insert_string(tls, uintptr(unsafe.Pointer(&dbgstrings)), bp)
	} /* if */
	return libc.UintptrFromInt32(0)
}

func insert_dbgsymbol(tls *libc.TLS, sym uintptr) (r uintptr) {
	bp := tls.Alloc(464)
	defer tls.Free(464)
	var count, v2 int32
	var sub uintptr
	var v3 bool
	var _ /* string at bp+0 */ [254]int8
	var _ /* symname at bp+254 */ [142]int8
	_, _, _, _ = count, sub, v2, v3
	if sc_status == int32(statWRITE) && sc_debug&int32(sSYMBOLIC) != 0 {
		count = 0
		funcdisplayname(tls, bp+254, sym+16)
		/* address tag:name codestart codeend ident vclass [tag:dim ...] */
		if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iFUNCTN) {
			libc.Xsprintf(tls, bp, __ccgo_ts+27897, libc.VaList(bp+408, (*symbol)(unsafe.Pointer(sym)).Faddr, (*symbol)(unsafe.Pointer(sym)).Ftag, bp+254, (*symbol)(unsafe.Pointer(sym)).Faddr, (*symbol)(unsafe.Pointer(sym)).Fcodeaddr, int32((*symbol)(unsafe.Pointer(sym)).Fident), int32((*symbol)(unsafe.Pointer(sym)).Fvclass)))
		} else {
			libc.Xsprintf(tls, bp, __ccgo_ts+27897, libc.VaList(bp+408, (*symbol)(unsafe.Pointer(sym)).Faddr, (*symbol)(unsafe.Pointer(sym)).Ftag, bp+254, (*symbol)(unsafe.Pointer(sym)).Fcodeaddr, code_idx, int32((*symbol)(unsafe.Pointer(sym)).Fident), int32((*symbol)(unsafe.Pointer(sym)).Fvclass)))
		}
		if int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iARRAY) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iREFARRAY) {
			count = int32((*(*struct {
				Flength cell
				Flevel  int16
			})(unsafe.Pointer(sym + 120))).Flevel)
			libc.Xstrcat(tls, bp, __ccgo_ts+27926)
			sub = sym
			for {
				if !(sub != libc.UintptrFromInt32(0)) {
					break
				}
				v2 = count
				count = count - 1
				if v3 = int32((*(*struct {
					Flength cell
					Flevel  int16
				})(unsafe.Pointer(sub + 120))).Flevel) == v2; !v3 {
					libc.X__assert_fail(tls, __ccgo_ts+27930, __ccgo_ts+27250, int32(562), uintptr(unsafe.Pointer(&__func__172)))
				}
				_ = v3 || libc.Bool(libc.Int32FromInt32(0) != 0)
				libc.Xsprintf(tls, bp+uintptr(libc.Xstrlen(tls, bp)), __ccgo_ts+27960, libc.VaList(bp+408, *(*int32)(unsafe.Pointer(&(*symbol)(unsafe.Pointer(sub)).Fx)), (*(*struct {
					Flength cell
					Flevel  int16
				})(unsafe.Pointer(sub + 120))).Flength))
				goto _1
			_1:
				;
				sub = finddepend(tls, sub)
			} /* for */
			libc.Xstrcat(tls, bp, __ccgo_ts+27967)
		} /* if */
		return insert_string(tls, uintptr(unsafe.Pointer(&dbgstrings)), bp)
	} /* if */
	return libc.UintptrFromInt32(0)
}

var __func__172 = [17]int8{'i', 'n', 's', 'e', 'r', 't', '_', 'd', 'b', 'g', 's', 'y', 'm', 'b', 'o', 'l'}

func get_dbgstring(tls *libc.TLS, index int32) (r uintptr) {
	return get_string(tls, uintptr(unsafe.Pointer(&dbgstrings)), index)
}

func delete_dbgstringtable(tls *libc.TLS) {
	var v1 bool
	_ = v1
	delete_stringtable(tls, uintptr(unsafe.Pointer(&dbgstrings)))
	if v1 = dbgstrings.Fnext == libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27969, __ccgo_ts+27250, int32(582), uintptr(unsafe.Pointer(&__func__173)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
}

var __func__173 = [22]int8{'d', 'e', 'l', 'e', 't', 'e', '_', 'd', 'b', 'g', 's', 't', 'r', 'i', 'n', 'g', 't', 'a', 'b', 'l', 'e'}

const DIRSEP_CHAR2 = 47
const INVALID = 65535
const LEADBYTE = 65534
const PUBLIC_CHAR3 = '@'
const flgDEPRECATED5 = 0x01

type max_align_t = struct {
	F__ll int64
	F__ld float64
}

type ptrdiff_t = int64

/* generate a cross-reference report */

type wordpair = struct {
	Findex uint16
	Fcode  wchar_t
}

var cprootpath = [4096]int8{
	0: int8('/'),
}
var bytetable [256]wchar_t
var wordtable = libc.UintptrFromInt32(0)
var wordtablesize = uint32(0)
var wordtabletop = uint32(0)

// C documentation
//
//	/* read in a line delimited by '\r' or '\n'; do NOT store the '\r' or '\n' into
//	 * the string and ignore empty lines
//	 * returns 1 for success and 0 for failure
//	 */
func cp_readline(tls *libc.TLS, fp uintptr, string1 unsafe.Pointer, size size_t) (r int32) {
	var c, v2 int32
	var count, v3 size_t
	var v1 bool
	_, _, _, _, _ = c, count, v1, v2, v3
	count = uint64(0)
	if v1 = size > uint64(1); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+27991, __ccgo_ts+27998, int32(89), uintptr(unsafe.Pointer(&__func__174)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	for {
		v2 = libc.Xfgetc(tls, fp)
		c = v2
		if !(v2 != -int32(1) && count < size-uint64(1)) {
			break
		}
		if c == int32('\r') || c == int32('\n') {
			if count > uint64(0) { /* '\r' or '\n' ends a string */
				break
			}
			/* if count==0, the line started with a '\r' or '\n', or perhaps line
			 * ends in the file are '\r\n' and we read and stopped on the '\r' of
			 * the preceding line
			 */
		} else {
			v3 = count
			count = count + 1
			*(*int8)(unsafe.Add(string1, uintptr(v3))) = int8(c)
		} /* if */
	} /* while */
	*(*int8)(unsafe.Add(string1, uintptr(count))) = int8('\000')
	return libc.BoolInt32(count > uint64(0))
}

var __func__174 = [12]int8{'c', 'p', '_', 'r', 'e', 'a', 'd', 'l', 'i', 'n', 'e'}

// C documentation
//
//	/* cp_path() sets the directory where all codepage files must be found (if
//	 * the parameter to cp_set() specifies a full path, that is used instead).
//	 * The path is specified into two parts: root and directory; the full path
//	 * for the codepage direcory is just the concatenation of the two, with a
//	 * directory separator in between. The directory is given in two parts,
//	 * because often a program already retrieves its "home" directory and the
//	 * codepages are most conveniently stored in a subdirectory of this home
//	 * directory.
//	 */
func cp_path(tls *libc.TLS, root uintptr, directory uintptr) (r int32) {
	var add_slash1, add_slash2 int32
	var len1, len2 size_t
	var v1 uint64
	var v3 bool
	_, _, _, _, _, _ = add_slash1, add_slash2, len1, len2, v1, v3
	if root != libc.UintptrFromInt32(0) {
		v1 = libc.Xstrlen(tls, root)
	} else {
		v1 = uint64(0)
	}
	len1 = v1
	add_slash1 = libc.BoolInt32(len1 == uint64(0) || int32(*(*int8)(__ccgo_ptr(root + uintptr(len1-uint64(1))))) != int32('/'))
	if directory != libc.UintptrFromInt32(0) {
		v1 = libc.Xstrlen(tls, directory)
	} else {
		v1 = uint64(0)
	}
	len2 = v1
	add_slash2 = libc.BoolInt32(len2 > uint64(0) && int32(*(*int8)(__ccgo_ptr(root + uintptr(len2-uint64(1))))) != int32('/'))
	if len1+libc.Uint64FromInt32(add_slash1)+len2+libc.Uint64FromInt32(add_slash2) >= libc.Uint64FromInt32(libc.Int32FromInt32(PATH_MAX)-libc.Int32FromInt32(MAXCODEPAGE)) {
		return FALSE
	} /* full filename may not fit */
	if root != libc.UintptrFromInt32(0) {
		libc.Xstrcpy(tls, uintptr(unsafe.Pointer(&cprootpath)), root)
	}
	if add_slash1 != 0 {
		if v3 = len1 == uint64(0) || int32(cprootpath[len1]) == int32('\000'); !v3 {
			libc.X__assert_fail(tls, __ccgo_ts+28007, __ccgo_ts+27998, int32(129), uintptr(unsafe.Pointer(&__func__175)))
		}
		_ = v3 || libc.Bool(libc.Int32FromInt32(0) != 0)
		cprootpath[len1] = int8('/')
		cprootpath[len1+uint64(1)] = int8('\000')
	} /* if */
	if directory != libc.UintptrFromInt32(0) {
		libc.Xstrcat(tls, uintptr(unsafe.Pointer(&cprootpath)), directory)
	}
	if add_slash2 != 0 {
		if v3 = int32(cprootpath[len1+libc.Uint64FromInt32(add_slash1)+len2]) == int32('\000'); !v3 {
			libc.X__assert_fail(tls, __ccgo_ts+28041, __ccgo_ts+27998, int32(136), uintptr(unsafe.Pointer(&__func__175)))
		}
		_ = v3 || libc.Bool(libc.Int32FromInt32(0) != 0)
		cprootpath[len1+libc.Uint64FromInt32(add_slash1)+len2] = int8('/')
		cprootpath[len1+libc.Uint64FromInt32(add_slash1)+len2+uint64(1)] = int8('\000')
	} /* if */
	cp_set(tls, libc.UintptrFromInt32(0)) /* start with a "linear" table (no translation) */
	return int32(TRUE)
}

var __func__175 = [8]int8{'c', 'p', '_', 'p', 'a', 't', 'h'}

// C documentation
//
//	/* cp_set() loads a codepage from a file. The name parameter may be a
//	 * filename (including a full path) or it may be a partial codepage name.
//	 * If the name parameter is NULL, the codepage is cleared to be a "linear"
//	 * table (no translation).
//	 * The following files are attempted to open (where <name> specifies the
//	 * value of the parameter):
//	 *    <name>
//	 *    <cprootpath>/<name>
//	 *    <cprootpath>/<name>.txt
//	 *    <cprootpath>/cp<name>
//	 *    <cprootpath>/cp<name>.txt
//	 */
func cp_set(tls *libc.TLS, name uintptr) (r int32) {
	bp := tls.Alloc(4128)
	defer tls.Free(4128)
	var fp, newblock, ptr, v8 uintptr
	var newsize, num, pos int32
	var v10 uint32
	var v2 bool
	var _ /* code at bp+4100 */ uint32
	var _ /* filename at bp+0 */ [4096]int8
	var _ /* index at bp+4096 */ uint32
	_, _, _, _, _, _, _, _, _ = fp, newblock, newsize, num, pos, ptr, v10, v2, v8
	fp = libc.UintptrFromInt32(0)
	/* for name==NULL, set up an identity table */
	if name == libc.UintptrFromInt32(0) || int32(*(*int8)(__ccgo_ptr(name))) == int32('\000') {
		if wordtable != libc.UintptrFromInt32(0) {
			libc.Xfree(tls, wordtable)
			wordtable = libc.UintptrFromInt32(0)
			wordtablesize = uint32(0)
			wordtabletop = uint32(0)
		} /* if */
		*(*uint32)(__ccgo_ptr(bp + 4096)) = uint32(0)
		for {
			if !(uint64(*(*uint32)(__ccgo_ptr(bp + 4096))) < libc.Uint64FromInt64(1024)/libc.Uint64FromInt64(4)) {
				break
			}
			bytetable[*(*uint32)(__ccgo_ptr(bp + 4096))] = libc.Int32FromUint32(*(*uint32)(__ccgo_ptr(bp + 4096)))
			goto _1
		_1:
			;
			*(*uint32)(__ccgo_ptr(bp + 4096)) = *(*uint32)(__ccgo_ptr(bp + 4096)) + 1
		}
		return int32(TRUE)
	} /* if */
	/* try to open the file as-is */
	if libc.Xstrchr(tls, name, int32('/')) != libc.UintptrFromInt32(0) {
		fp = libc.Xfopen(tls, name, __ccgo_ts+28080)
	}
	if fp == libc.UintptrFromInt32(0) {
		/* try opening the file in the "root path" for codepages */
		if libc.Xstrlen(tls, name) > uint64(MAXCODEPAGE) {
			return 0
		}
		if v2 = libc.Xstrlen(tls, name)+libc.Xstrlen(tls, uintptr(unsafe.Pointer(&cprootpath))) < uint64(PATH_MAX); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+28083, __ccgo_ts+27998, int32(182), uintptr(unsafe.Pointer(&__func__176)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		libc.Xstrcpy(tls, bp, uintptr(unsafe.Pointer(&cprootpath)))
		libc.Xstrcat(tls, bp, name)
		fp = libc.Xfopen(tls, bp, __ccgo_ts+28080)
	} /* if */
	if fp == libc.UintptrFromInt32(0) {
		/* try opening the file in the "root path" for codepages, with a ".txt" extension */
		if libc.Xstrlen(tls, name)+uint64(4) >= uint64(MAXCODEPAGE) {
			return 0
		}
		if v2 = libc.Xstrlen(tls, bp)+uint64(4) < uint64(PATH_MAX); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+28125, __ccgo_ts+27998, int32(191), uintptr(unsafe.Pointer(&__func__176)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		libc.Xstrcat(tls, bp, __ccgo_ts+28154)
		fp = libc.Xfopen(tls, bp, __ccgo_ts+28080)
	} /* if */
	if fp == libc.UintptrFromInt32(0) {
		/* try opening the file in the "root path" for codepages, with "cp" prefixed before the name */
		if libc.Xstrlen(tls, name)+uint64(2) > uint64(MAXCODEPAGE) {
			return 0
		}
		if v2 = uint64(2)+libc.Xstrlen(tls, name)+libc.Xstrlen(tls, uintptr(unsafe.Pointer(&cprootpath))) < uint64(PATH_MAX); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+28159, __ccgo_ts+27998, int32(199), uintptr(unsafe.Pointer(&__func__176)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		libc.Xstrcpy(tls, bp, uintptr(unsafe.Pointer(&cprootpath)))
		libc.Xstrcat(tls, bp, __ccgo_ts+28203)
		libc.Xstrcat(tls, bp, name)
		fp = libc.Xfopen(tls, bp, __ccgo_ts+28080)
	} /* if */
	if fp == libc.UintptrFromInt32(0) {
		/* try opening the file in the "root path" for codepages, with "cp" prefixed an ".txt" appended */
		if libc.Xstrlen(tls, name)+uint64(2)+uint64(4) > uint64(MAXCODEPAGE) {
			return 0
		}
		if v2 = libc.Xstrlen(tls, bp)+uint64(4) < uint64(PATH_MAX); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+28125, __ccgo_ts+27998, int32(209), uintptr(unsafe.Pointer(&__func__176)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		libc.Xstrcat(tls, bp, __ccgo_ts+28154)
		fp = libc.Xfopen(tls, bp, __ccgo_ts+28080)
	} /* if */
	if fp == libc.UintptrFromInt32(0) {
		return FALSE
	} /* all failed */
	/* clear the tables */
	*(*uint32)(__ccgo_ptr(bp + 4096)) = uint32(0)
	for {
		if !(uint64(*(*uint32)(__ccgo_ptr(bp + 4096))) < libc.Uint64FromInt64(1024)/libc.Uint64FromInt64(4)) {
			break
		}
		bytetable[*(*uint32)(__ccgo_ptr(bp + 4096))] = libc.Int32FromUint32(0xffff)
		goto _6
	_6:
		;
		*(*uint32)(__ccgo_ptr(bp + 4096)) = *(*uint32)(__ccgo_ptr(bp + 4096)) + 1
	} /* special code meaning "not found" */
	if v2 = wordtablesize == uint32(0) && wordtabletop == uint32(0) && wordtable == libc.UintptrFromInt32(0) || wordtablesize > uint32(0) && wordtable != libc.UintptrFromInt32(0); !v2 {
		libc.X__assert_fail(tls, __ccgo_ts+28206, __ccgo_ts+27998, int32(219), uintptr(unsafe.Pointer(&__func__176)))
	}
	_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
	if wordtable != libc.UintptrFromInt32(0) {
		libc.Xfree(tls, wordtable)
		wordtable = libc.UintptrFromInt32(0)
		wordtablesize = uint32(0)
		wordtabletop = uint32(0)
	} /* if */
	/* read in the table */
	for cp_readline(tls, fp, __ccgo_ptr(bp), uint64(4096)) != 0 {
		v8 = libc.Xstrchr(tls, bp, int32('#'))
		ptr = v8
		if v8 != libc.UintptrFromInt32(0) {
			*(*int8)(__ccgo_ptr(ptr)) = int8('\000')
		} /* strip of comment */
		ptr = bp
		for {
			if !(int32(*(*int8)(__ccgo_ptr(ptr))) > 0 && int32(*(*int8)(__ccgo_ptr(ptr))) < int32(' ')) {
				break
			}
			/* nothing */
			goto _9
		_9:
			;
			ptr = ptr + 1
		} /* skip leading whitespace */
		if int32(*(*int8)(__ccgo_ptr(ptr))) != int32('\000') {
			/* content on line */
			*(*uint32)(__ccgo_ptr(bp + 4100)) = uint32(0xfffe)
			num = libc.Xsscanf(tls, ptr, __ccgo_ts+28299, libc.VaList(bp+4112, bp+4096, bp+4100))
			/* if sscanf() returns 1 and the index is in range 0..255, then the
			 * code is a DBCS lead byte; if sscanf() returns 2 and index>=256, this
			 * is a double byte pair (lead byte + follower)
			 */
			if num >= int32(1) && *(*uint32)(__ccgo_ptr(bp + 4096)) < uint32(256) {
				bytetable[*(*uint32)(__ccgo_ptr(bp + 4096))] = libc.Int32FromUint32(*(*uint32)(__ccgo_ptr(bp + 4100)))
			} else {
				if num == int32(2) && *(*uint32)(__ccgo_ptr(bp + 4096)) >= uint32(256) && *(*uint32)(__ccgo_ptr(bp + 4096)) < uint32(0xfffe) {
					/* store the DBCS character in wordtable */
					if wordtabletop >= wordtablesize {
						if wordtablesize == uint32(0) {
							v10 = uint32(128)
						} else {
							v10 = uint32(2) * wordtablesize
						}
						newsize = libc.Int32FromUint32(v10)
						newblock = libc.Xmalloc(tls, libc.Uint64FromInt32(newsize)*uint64(8))
						if newblock != libc.UintptrFromInt32(0) {
							libc.Xmemcpy(tls, newblock, wordtable, uint64(wordtabletop)*uint64(8))
							libc.Xfree(tls, wordtable)
							wordtable = newblock
							wordtablesize = libc.Uint32FromInt32(newsize)
						} /* if */
					} /* if */
					if wordtabletop < wordtablesize {
						/* insert at sorted position */
						pos = libc.Int32FromUint32(wordtabletop)
						if v2 = wordtable != libc.UintptrFromInt32(0); !v2 {
							libc.X__assert_fail(tls, __ccgo_ts+28305, __ccgo_ts+27998, int32(263), uintptr(unsafe.Pointer(&__func__176)))
						}
						_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
						for pos > 0 && uint32((*(*wordpair)(__ccgo_ptr(wordtable + uintptr(pos-int32(1))*8))).Findex) > *(*uint32)(__ccgo_ptr(bp + 4096)) {
							*(*wordpair)(__ccgo_ptr(wordtable + uintptr(pos)*8)) = *(*wordpair)(__ccgo_ptr(wordtable + uintptr(pos-int32(1))*8))
							pos = pos - 1
						} /* while */
						(*(*wordpair)(__ccgo_ptr(wordtable + uintptr(pos)*8))).Findex = uint16(*(*uint32)(__ccgo_ptr(bp + 4096)))
						(*(*wordpair)(__ccgo_ptr(wordtable + uintptr(pos)*8))).Fcode = libc.Int32FromUint32(*(*uint32)(__ccgo_ptr(bp + 4100)))
					} /* if */
				}
			} /* if */
		} /* if */
	} /* while */
	libc.Xfclose(tls, fp)
	return int32(TRUE)
}

var __func__176 = [7]int8{'c', 'p', '_', 's', 'e', 't'}

func cp_translate(tls *libc.TLS, string1 uintptr, endptr uintptr) (r cell) {
	var high, low, mid int32
	var index uint16
	var result wchar_t
	var v1 uintptr
	var v2 bool
	_, _, _, _, _, _, _ = high, index, low, mid, result, v1, v2
	v1 = string1
	string1 = string1 + 1
	result = bytetable[*(*uint8)(__ccgo_ptr(v1))]
	/* check whether this is a leader code */
	if libc.Uint32FromInt32(result) == uint32(0xfffe) && wordtable != libc.UintptrFromInt32(0) {
		index = libc.Uint16FromInt32(libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1 - libc.UintptrFromInt32(1))))<<libc.Int32FromInt32(8) | libc.Int32FromUint8(*(*uint8)(__ccgo_ptr(string1))))
		string1 = string1 + 1
		if v2 = wordtabletop > uint32(0); !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+28321, __ccgo_ts+27998, int32(290), uintptr(unsafe.Pointer(&__func__177)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		low = 0
		high = libc.Int32FromUint32(wordtabletop - uint32(1))
		for low < high {
			mid = (low + high) / int32(2)
			if v2 = low <= mid && mid < high; !v2 {
				libc.X__assert_fail(tls, __ccgo_ts+28336, __ccgo_ts+27998, int32(295), uintptr(unsafe.Pointer(&__func__177)))
			}
			_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
			if libc.Int32FromUint16(index) > libc.Int32FromUint16((*(*wordpair)(__ccgo_ptr(wordtable + uintptr(mid)*8))).Findex) {
				low = mid + int32(1)
			} else {
				high = mid
			}
		} /* while */
		if v2 = low == high; !v2 {
			libc.X__assert_fail(tls, __ccgo_ts+19639, __ccgo_ts+27998, int32(301), uintptr(unsafe.Pointer(&__func__177)))
		}
		_ = v2 || libc.Bool(libc.Int32FromInt32(0) != 0)
		if libc.Int32FromUint16((*(*wordpair)(__ccgo_ptr(wordtable + uintptr(low)*8))).Findex) == libc.Int32FromUint16(index) {
			result = (*(*wordpair)(__ccgo_ptr(wordtable + uintptr(low)*8))).Fcode
		}
	} /* if */
	if endptr != libc.UintptrFromInt32(0) {
		*(*uintptr)(__ccgo_ptr(endptr)) = string1
	}
	return result
}

var __func__177 = [13]int8{'c', 'p', '_', 't', 'r', 'a', 'n', 's', 'l', 'a', 't', 'e'}

const DIRSEP_CHAR3 = '/'
const STATX_ALL = 0xfff
const STATX_ATIME = 0x20
const STATX_BASIC_STATS = 0x7ff
const STATX_BLOCKS = 0x400
const STATX_BTIME = 0x800
const STATX_CTIME = 0x80
const STATX_GID = 0x10
const STATX_INO = 0x100
const STATX_MODE = 2
const STATX_MTIME = 0x40
const STATX_NLINK = 4
const STATX_SIZE = 0x200
const STATX_TYPE = 1
const STATX_UID = 8
const S_IEXEC = "S_IXUSR"
const S_IFBLK = 0060000
const S_IFCHR = 0020000
const S_IFDIR = 16384
const S_IFIFO = 0010000
const S_IFLNK = 0120000
const S_IFMT = 61440
const S_IFREG = 0100000
const S_IFSOCK = 0140000
const S_IREAD = "S_IRUSR"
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
const S_IWRITE = "S_IWUSR"
const S_IWUSR = 0200
const S_IXGRP = 0010
const S_IXOTH = 0001
const S_IXUSR = 0100
const UTIME_NOW = 0x3fffffff
const UTIME_OMIT = 0x3ffffffe

type stat1 = struct {
	Fst_dev     dev_t
	Fst_ino     ino_t
	Fst_nlink   nlink_t
	Fst_mode    mode_t
	Fst_uid     uid_t
	Fst_gid     gid_t
	F__pad0     uint32
	Fst_rdev    dev_t
	Fst_size    off_t
	Fst_blksize blksize_t
	Fst_blocks  blkcnt_t
	Fst_atim    timespec
	Fst_mtim    timespec
	Fst_ctim    timespec
	F__unused   [3]int64
}

type statx_timestamp = struct {
	Ftv_sec  int64_t
	Ftv_nsec uint32_t
	F__pad   uint32_t
}

type statx1 = struct {
	Fstx_mask            uint32_t
	Fstx_blksize         uint32_t
	Fstx_attributes      uint64_t
	Fstx_nlink           uint32_t
	Fstx_uid             uint32_t
	Fstx_gid             uint32_t
	Fstx_mode            uint16_t
	F__pad0              [1]uint16_t
	Fstx_ino             uint64_t
	Fstx_size            uint64_t
	Fstx_blocks          uint64_t
	Fstx_attributes_mask uint64_t
	Fstx_atime           statx_timestamp
	Fstx_btime           statx_timestamp
	Fstx_ctime           statx_timestamp
	Fstx_mtime           statx_timestamp
	Fstx_rdev_major      uint32_t
	Fstx_rdev_minor      uint32_t
	Fstx_dev_major       uint32_t
	Fstx_dev_minor       uint32_t
	F__pad1              [14]uint64_t
}

// C documentation
//
//	/* pc_printf()
//	 * Called for general purpose "console" output. This function prints general
//	 * purpose messages; errors go through pc_error(). The function is modelled
//	 * after printf().
//	 */
func pc_printf(tls *libc.TLS, message uintptr, va uintptr) (r int32) {
	var argptr va_list
	var ret int32
	_, _ = argptr, ret
	argptr = va
	ret = libc.Xvprintf(tls, message, argptr)
	_ = argptr
	return ret
}

// C documentation
//
//	/* pc_error()
//	 * Called for producing error output.
//	 *    number      the error number (as documented in the manual)
//	 *    message     a string describing the error with embedded %d and %s tokens
//	 *    filename    the name of the file currently being parsed
//	 *    firstline   the line number at which the expression started on which
//	 *                the error was found, or -1 if there is no "starting line"
//	 *    lastline    the line number at which the error was detected
//	 *    argptr      a pointer to the first of a series of arguments (for macro
//	 *                "va_arg")
//	 * Return:
//	 *    If the function returns 0, the parser attempts to continue compilation.
//	 *    On a non-zero return value, the parser aborts.
//	 */
func pc_error(tls *libc.TLS, number int32, message uintptr, filename uintptr, firstline int32, lastline int32, argptr va_list) (r int32) {
	bp := tls.Alloc(48)
	defer tls.Free(48)
	var idx int32
	var pre uintptr
	_, _ = idx, pre
	if number != 0 {
		if number < int32(100) || number >= int32(200) && sc_warnings_are_errors != 0 {
			idx = 0
		} else {
			if number < int32(200) {
				idx = int32(1)
			} else {
				idx = int32(2)
			}
		}
		pre = prefix1[idx]
		if firstline >= 0 {
			pc_printf(tls, __ccgo_ts+18397, libc.VaList(bp+8, filename, firstline, lastline, pre, number))
		} else {
			pc_printf(tls, __ccgo_ts+18422, libc.VaList(bp+8, filename, lastline, pre, number))
		}
	} /* if */
	libc.Xvprintf(tls, message, argptr)
	return 0
}

var prefix1 = [3]uintptr{
	0: __ccgo_ts + 18363,
	1: __ccgo_ts + 18369,
	2: __ccgo_ts + 18381,
}

type src_file_t = struct {
	Ffp        uintptr
	Fbuffer    uintptr
	Fpos       uintptr
	Fend       uintptr
	Fmaxlength size_t
}

type src_file_s = src_file_t

// C documentation
//
//	/* pc_opensrc()
//	 * Opens a source file (or include file) for reading. The "file" does not have
//	 * to be a physical file, one might compile from memory.
//	 *    filename    the name of the "file" to read from
//	 * Return:
//	 *    The function must return a pointer, which is used as a "magic cookie" to
//	 *    all I/O functions. When failing to open the file for reading, the
//	 *    function must return NULL.
//	 * Note:
//	 *    Several "source files" may be open at the same time. Specifically, one
//	 *    file can be open for reading and another for writing.
//	 */
//
// C documentation
//
//	/* pc_createsrc()
//	 * Creates/overwrites a source file for writing. The "file" does not have
//	 * to be a physical file, one might compile from memory.
//	 *    filename    the name of the "file" to create
//	 * Return:
//	 *    The function must return a pointer, which is used as a "magic cookie" to
//	 *    all I/O functions. When failing to open the file for reading, the
//	 *    function must return NULL.
//	 * Note:
//	 *    Several "source files" may be open at the same time. Specifically, one
//	 *    file can be open for reading and another for writing.
//	 */
//
// C documentation
//
//	/* pc_closesrc()
//	 * Closes a source file (or include file). The "handle" parameter has the
//	 * value that pc_opensrc() returned in an earlier call.
//	 */
//
// C documentation
//
//	/* pc_resetsrc()
//	 * "position" may only hold a pointer that was previously obtained from
//	 * pc_getpossrc()
//	 */
var __func__178 = [12]int8{'p', 'c', '_', 'r', 'e', 's', 'e', 't', 's', 'r', 'c'}

// C documentation
//
//	/* pc_readsrc()
//	 * Reads a single line from the source file (or up to a maximum number of
//	 * characters if the line in the input file is too long).
//	 */
var __func__179 = [11]int8{'p', 'c', '_', 'r', 'e', 'a', 'd', 's', 'r', 'c'}

// C documentation
//
//	/* pc_writesrc()
//	 * Writes to to the source file. There is no automatic line ending; to end a
//	 * line, write a "\n".
//	 */
var __func__180 = [12]int8{'p', 'c', '_', 'w', 'r', 'i', 't', 'e', 's', 'r', 'c'}

var __func__181 = [13]int8{'p', 'c', '_', 'g', 'e', 't', 'p', 'o', 's', 's', 'r', 'c'}

var __func__182 = [10]int8{'p', 'c', '_', 'e', 'o', 'f', 's', 'r', 'c'}

// C documentation
//
//	/* should return a pointer, which is used as a "magic cookie" to all I/O
//	 * functions; return NULL for failure
//	 */
var __func__183 = [12]int8{'p', 'c', '_', 'r', 'e', 's', 'e', 't', 'a', 's', 'm'}

// C documentation
//
//	/* Should return a pointer, which is used as a "magic cookie" to all I/O
//	 * functions; return NULL for failure.
//	 */
func pc_openbin(tls *libc.TLS, filename uintptr) (r uintptr) {
	return libc.Xfopen(tls, filename, __ccgo_ts+240)
}

func pc_closebin(tls *libc.TLS, handle uintptr, deletefile int32) {
	libc.Xfclose(tls, handle)
	if deletefile != 0 {
		libc.Xremove(tls, uintptr(unsafe.Pointer(&binfname)))
	}
}

// C documentation
//
//	/* pc_resetbin()
//	 * Can seek to any location in the file.
//	 * The offset is always from the start of the file.
//	 */
func pc_resetbin(tls *libc.TLS, handle uintptr, offset int64) {
	libc.Xfflush(tls, handle)
	libc.Xfseek(tls, handle, offset, 0)
}

func pc_writebin(tls *libc.TLS, handle uintptr, buffer uintptr, size int32) (r int32) {
	return libc.BoolInt32(libc.Int32FromUint64(libc.Xfwrite(tls, buffer, uint64(1), libc.Uint64FromInt32(size), handle)) == size)
}

func pc_lengthbin(tls *libc.TLS, handle uintptr) (r int64) {
	return libc.Xftell(tls, handle)
}

/* still undefined, try a common alternative name */
/* no _MAX_PATH and no MAX_PATH, perhaps it is in limits.h */

/* Support signed or unsigned plain-char */

/* Implementation choices... */

/* Arbitrary numbers... */

/* POSIX/SUS requirements follow. These numbers come directly
 * from SUS and have nothing to do with the host system. */

const INT_MAX2 = 2147483647

func NameHash(tls *libc.TLS, str uintptr) (r uint32_t) {
	var data uintptr
	var hash, tmp uint32_t
	var len1 size_t
	var rem int32
	_, _, _, _, _ = data, hash, len1, rem, tmp
	len1 = libc.Xstrlen(tls, str)
	data = str
	hash = uint32(len1)
	if len1 <= uint64(0) || data == libc.UintptrFromInt32(0) {
		return uint32(0)
	}
	rem = libc.Int32FromUint64(len1 & uint64(3))
	len1 = len1 >> uint64(2)
	/* Main loop */
	for {
		if !(len1 > uint64(0)) {
			break
		}
		hash = hash + (uint32(*(*uint8_t)(__ccgo_ptr(data + 1)))<<libc.Int32FromInt32(8) + uint32(*(*uint8_t)(__ccgo_ptr(data))))
		tmp = (uint32(*(*uint8_t)(__ccgo_ptr(data + libc.UintptrFromInt32(2) + 1)))<<libc.Int32FromInt32(8)+uint32(*(*uint8_t)(__ccgo_ptr(data + libc.UintptrFromInt32(2)))))<<int32(11) ^ hash
		hash = hash<<libc.Int32FromInt32(16) ^ tmp
		data = data + uintptr(libc.Uint64FromInt32(2)*libc.Uint64FromInt64(2))
		hash = hash + hash>>int32(11)
		goto _1
	_1:
		;
		len1 = len1 - 1
	}
	/* Handle end cases */
	switch rem {
	case int32(3):
		hash = hash + (uint32(*(*uint8_t)(__ccgo_ptr(data + 1)))<<libc.Int32FromInt32(8) + uint32(*(*uint8_t)(__ccgo_ptr(data))))
		hash = hash ^ hash<<int32(16)
		hash = hash ^ libc.Uint32FromInt32(libc.Int32FromUint8(*(*uint8_t)(__ccgo_ptr(data + uintptr(2))))<<int32(18))
		hash = hash + hash>>int32(11)
	case int32(2):
		hash = hash + (uint32(*(*uint8_t)(__ccgo_ptr(data + 1)))<<libc.Int32FromInt32(8) + uint32(*(*uint8_t)(__ccgo_ptr(data))))
		hash = hash ^ hash<<int32(11)
		hash = hash + hash>>int32(17)
	case int32(1):
		hash = hash + uint32(*(*uint8_t)(__ccgo_ptr(data)))
		hash = hash ^ hash<<int32(10)
		hash = hash + hash>>int32(1)
	}
	/* Force "avalanching" of final 127 bits */
	hash = hash ^ hash<<int32(3)
	hash = hash + hash>>int32(5)
	hash = hash ^ hash<<int32(4)
	hash = hash + hash>>int32(17)
	hash = hash ^ hash<<int32(25)
	hash = hash + hash>>int32(6)
	return hash
}

func NewHashTable(tls *libc.TLS) (r uintptr) {
	var ht uintptr
	_ = ht
	ht = libc.Xmalloc(tls, uint64(24))
	if !(ht != 0) {
		return ht
	}
	(*HashTable)(unsafe.Pointer(ht)).Fbuckets = libc.Xcalloc(tls, uint64(32), uint64(8))
	if !((*HashTable)(unsafe.Pointer(ht)).Fbuckets != 0) {
		libc.Xfree(tls, ht)
		return libc.UintptrFromInt32(0)
	}
	(*HashTable)(unsafe.Pointer(ht)).Fnbuckets = uint32(32)
	(*HashTable)(unsafe.Pointer(ht)).Fnused = uint32(0)
	(*HashTable)(unsafe.Pointer(ht)).Fbucketmask = libc.Uint32FromInt32(libc.Int32FromInt32(32) - libc.Int32FromInt32(1))
	return ht
}

func DestroyHashTable(tls *libc.TLS, ht uintptr) {
	var he, next uintptr
	var i uint32_t
	_, _, _ = he, i, next
	if !(ht != 0) {
		return
	}
	i = uint32(0)
	for {
		if !(i < (*HashTable)(unsafe.Pointer(ht)).Fnbuckets) {
			break
		}
		he = *(*uintptr)(__ccgo_ptr((*HashTable)(unsafe.Pointer(ht)).Fbuckets + uintptr(i)*8))
		for he != libc.UintptrFromInt32(0) {
			next = (*HashEntry)(unsafe.Pointer(he)).Fnext
			libc.Xfree(tls, he)
			he = next
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	libc.Xfree(tls, (*HashTable)(unsafe.Pointer(ht)).Fbuckets)
	libc.Xfree(tls, ht)
}

func FindTaggedInHashTable(tls *libc.TLS, ht uintptr, name uintptr, fnumber int32, cmptag uintptr) (r uintptr) {
	var bucket, hash uint32_t
	var count int32
	var firstmatch, he, sym uintptr
	var v1 bool
	_, _, _, _, _, _, _ = bucket, count, firstmatch, hash, he, sym, v1
	count = 0
	firstmatch = libc.UintptrFromInt32(0)
	hash = NameHash(tls, name)
	bucket = hash & (*HashTable)(unsafe.Pointer(ht)).Fbucketmask
	he = *(*uintptr)(__ccgo_ptr((*HashTable)(unsafe.Pointer(ht)).Fbuckets + uintptr(bucket)*8))
	if v1 = cmptag != libc.UintptrFromInt32(0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+28464, __ccgo_ts+28477, int32(112), uintptr(unsafe.Pointer(&__func__184)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
	for he != libc.UintptrFromInt32(0) {
		sym = (*HashEntry)(unsafe.Pointer(he)).Fsym
		if ((*symbol)(unsafe.Pointer(sym)).Fparent == libc.UintptrFromInt32(0) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iCONSTEXPR)) && ((*symbol)(unsafe.Pointer(sym)).Ffnumber < 0 || (*symbol)(unsafe.Pointer(sym)).Ffnumber == fnumber) && libc.Xstrcmp(tls, sym+16, name) == 0 {
			/* return closest match or first match; count number of matches */
			if firstmatch == libc.UintptrFromInt32(0) {
				firstmatch = sym
			}
			if *(*int32)(__ccgo_ptr(cmptag)) == 0 {
				count = count + 1
			}
			if *(*int32)(__ccgo_ptr(cmptag)) == (*symbol)(unsafe.Pointer(sym)).Ftag {
				*(*int32)(__ccgo_ptr(cmptag)) = int32(1) /* good match found, set number of matches to 1 */
				return sym
			}
		}
		he = (*HashEntry)(unsafe.Pointer(he)).Fnext
	}
	if firstmatch != libc.UintptrFromInt32(0) {
		*(*int32)(__ccgo_ptr(cmptag)) = count
	}
	return firstmatch
}

var __func__184 = [22]int8{'F', 'i', 'n', 'd', 'T', 'a', 'g', 'g', 'e', 'd', 'I', 'n', 'H', 'a', 's', 'h', 'T', 'a', 'b', 'l', 'e'}

func FindInHashTable(tls *libc.TLS, ht uintptr, name uintptr, fnumber int32) (r uintptr) {
	var bucket, hash uint32_t
	var he, sym uintptr
	_, _, _, _ = bucket, hash, he, sym
	hash = NameHash(tls, name)
	bucket = hash & (*HashTable)(unsafe.Pointer(ht)).Fbucketmask
	he = *(*uintptr)(__ccgo_ptr((*HashTable)(unsafe.Pointer(ht)).Fbuckets + uintptr(bucket)*8))
	for he != libc.UintptrFromInt32(0) {
		sym = (*HashEntry)(unsafe.Pointer(he)).Fsym
		if ((*symbol)(unsafe.Pointer(sym)).Fparent == libc.UintptrFromInt32(0) || int32((*symbol)(unsafe.Pointer(sym)).Fident) == int32(iCONSTEXPR)) && ((*symbol)(unsafe.Pointer(sym)).Ffnumber < 0 || (*symbol)(unsafe.Pointer(sym)).Ffnumber == fnumber) && libc.Xstrcmp(tls, sym+16, name) == 0 {
			return sym
		}
		he = (*HashEntry)(unsafe.Pointer(he)).Fnext
	}
	return libc.UintptrFromInt32(0)
}

func ResizeHashTable(tls *libc.TLS, ht uintptr) {
	var bucket, i, xbucketmask, xnbuckets uint32_t
	var he, next, xbuckets uintptr
	_, _, _, _, _, _, _ = bucket, he, i, next, xbucketmask, xbuckets, xnbuckets
	xnbuckets = (*HashTable)(unsafe.Pointer(ht)).Fnbuckets * uint32(2)
	xbucketmask = xnbuckets - uint32(1)
	xbuckets = libc.Xcalloc(tls, uint64(xnbuckets), uint64(8))
	if !(xbuckets != 0) {
		return
	}
	i = uint32(0)
	for {
		if !(i < (*HashTable)(unsafe.Pointer(ht)).Fnbuckets) {
			break
		}
		he = *(*uintptr)(__ccgo_ptr((*HashTable)(unsafe.Pointer(ht)).Fbuckets + uintptr(i)*8))
		for he != libc.UintptrFromInt32(0) {
			next = (*HashEntry)(unsafe.Pointer(he)).Fnext
			bucket = (*symbol)(unsafe.Pointer((*HashEntry)(unsafe.Pointer(he)).Fsym)).Fhash & xbucketmask
			(*HashEntry)(unsafe.Pointer(he)).Fnext = *(*uintptr)(__ccgo_ptr(xbuckets + uintptr(bucket)*8))
			*(*uintptr)(__ccgo_ptr(xbuckets + uintptr(bucket)*8)) = he
			he = next
		}
		goto _1
	_1:
		;
		i = i + 1
	}
	libc.Xfree(tls, (*HashTable)(unsafe.Pointer(ht)).Fbuckets)
	(*HashTable)(unsafe.Pointer(ht)).Fbuckets = xbuckets
	(*HashTable)(unsafe.Pointer(ht)).Fnbuckets = xnbuckets
	(*HashTable)(unsafe.Pointer(ht)).Fbucketmask = xbucketmask
}

func AddToHashTable(tls *libc.TLS, ht uintptr, sym uintptr) {
	var bucket uint32_t
	var he, hep uintptr
	var v1 bool
	_, _, _, _ = bucket, he, hep, v1
	bucket = (*symbol)(unsafe.Pointer(sym)).Fhash & (*HashTable)(unsafe.Pointer(ht)).Fbucketmask
	hep = (*HashTable)(unsafe.Pointer(ht)).Fbuckets + uintptr(bucket)*8
	for *(*uintptr)(__ccgo_ptr(hep)) != 0 {
		if v1 = (*HashEntry)(unsafe.Pointer(*(*uintptr)(__ccgo_ptr(hep)))).Fsym != sym; !v1 {
			libc.X__assert_fail(tls, __ccgo_ts+28490, __ccgo_ts+28477, int32(193), uintptr(unsafe.Pointer(&__func__185)))
		}
		_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
		hep = *(*uintptr)(__ccgo_ptr(hep)) + 8
	}
	he = libc.Xmalloc(tls, uint64(16))
	if !(he != 0) {
		error1(tls, int32(163), 0)
	}
	(*HashEntry)(unsafe.Pointer(he)).Fsym = sym
	(*HashEntry)(unsafe.Pointer(he)).Fnext = libc.UintptrFromInt32(0)
	*(*uintptr)(__ccgo_ptr(hep)) = he
	(*HashTable)(unsafe.Pointer(ht)).Fnused = (*HashTable)(unsafe.Pointer(ht)).Fnused + 1
	if (*HashTable)(unsafe.Pointer(ht)).Fnused > (*HashTable)(unsafe.Pointer(ht)).Fnbuckets && (*HashTable)(unsafe.Pointer(ht)).Fnbuckets <= libc.Uint32FromInt32(libc.Int32FromInt32(INT_MAX2)/libc.Int32FromInt32(2)) {
		ResizeHashTable(tls, ht)
	}
}

var __func__185 = [15]int8{'A', 'd', 'd', 'T', 'o', 'H', 'a', 's', 'h', 'T', 'a', 'b', 'l', 'e'}

func RemoveFromHashTable(tls *libc.TLS, ht uintptr, sym uintptr) {
	var bucket uint32_t
	var he, hep uintptr
	var v1 bool
	_, _, _, _ = bucket, he, hep, v1
	bucket = (*symbol)(unsafe.Pointer(sym)).Fhash & (*HashTable)(unsafe.Pointer(ht)).Fbucketmask
	hep = (*HashTable)(unsafe.Pointer(ht)).Fbuckets + uintptr(bucket)*8
	he = *(*uintptr)(__ccgo_ptr(hep))
	for he != libc.UintptrFromInt32(0) {
		if (*HashEntry)(unsafe.Pointer(he)).Fsym == sym {
			*(*uintptr)(__ccgo_ptr(hep)) = (*HashEntry)(unsafe.Pointer(he)).Fnext
			libc.Xfree(tls, he)
			(*HashTable)(unsafe.Pointer(ht)).Fnused = (*HashTable)(unsafe.Pointer(ht)).Fnused - 1
			return
		}
		hep = he + 8
		he = *(*uintptr)(__ccgo_ptr(hep))
	}
	if v1 = libc.Bool(0 != 0); !v1 {
		libc.X__assert_fail(tls, __ccgo_ts+8933, __ccgo_ts+28477, int32(227), uintptr(unsafe.Pointer(&__func__186)))
	}
	_ = v1 || libc.Bool(libc.Int32FromInt32(0) != 0)
}

var __func__186 = [20]int8{'R', 'e', 'm', 'o', 'v', 'e', 'F', 'r', 'o', 'm', 'H', 'a', 's', 'h', 'T', 'a', 'b', 'l', 'e'}

func __ccgo_fp(f interface{}) uintptr {
	type iface [2]uintptr
	return (*iface)(unsafe.Pointer(&f))[1]
}

func __ccgo_ptr(p uintptr) unsafe.Pointer {
	return unsafe.Pointer(p)
}

var binfname [4096]int8

var code_idx cell

var curfunc uintptr

var curlibrary uintptr

var curseg int32

var declared cell

var errbuf jmp_buf

var errfname [4096]int8

var errnum int32

var fcurrent int16

var fline int32

var fnumber int16

var freading int32

var glb_declared cell

var glbtab symbol

var indent_nowarn int32

var inpf uintptr

var inpf_org uintptr

var inpfname uintptr

var libname_tab = constvalue{
	Fname: [64]int8{},
}

// C documentation
//
//	/* the default control character */
var litidx int32

var litmax = int32(sDEF_LITMAX)

var litq uintptr

// C documentation
//
//	/*  global variables
//	 *
//	 *  All global variables that are shared amongst the compiler files are
//	 *  declared here.
//	 */
var loctab symbol

var lptr uintptr

var ntv_funcid int32

var outf uintptr

var outfname [4096]int8

var pc_addlibtable = int32(TRUE)

var pc_anytag int32

var pc_deprecate uintptr

var pc_docexpr int32

var pline [4096]uint8

var rational_digits int32

var sLiteralQueueDisabled int8

// C documentation
//
//	/* data alignment value */
var sc_alignnext int32

var sc_allowproccall int32

var sc_allowtags = int16(TRUE)

// C documentation
//
//	/* default stack size */
var sc_amxlimit cell

var sc_asmfile int32

var sc_automaton_tab = constvalue{
	Fname: [64]int8{},
}

var sc_compress = int32(TRUE)

var sc_ctrlchar = int8('^')

var sc_ctrlchar_org = int8('^')

// C documentation
//
//	/* semicolon required to terminate expressions? */
var sc_dataalign = int32(4)

var sc_debug = int32(sCHKBOUNDS)

var sc_intest int16

var sc_labnum int32

var sc_listing int32

var sc_makereport int32

var sc_needsemicolon = int32(TRUE)

var sc_packstr int32

var sc_rationaltag int32

// C documentation
//
//	/* if non-null, mark next declaration as deprecated */
var sc_showincludes int32

var sc_state_tab = constvalue{
	Fname: [64]int8{},
}

var sc_status int32

var sc_stksize = int32(sDEF_AMXSTACK)

var sc_stkusageinfo int32

// C documentation
//
//	/* skip warning "217 loose indentation" */
var sc_tabsize = int32(8)

var sc_tokens = [78]uintptr{
	0:  __ccgo_ts + 7461,
	1:  __ccgo_ts + 7464,
	2:  __ccgo_ts + 7467,
	3:  __ccgo_ts + 7470,
	4:  __ccgo_ts + 7473,
	5:  __ccgo_ts + 7476,
	6:  __ccgo_ts + 7480,
	7:  __ccgo_ts + 7485,
	8:  __ccgo_ts + 7489,
	9:  __ccgo_ts + 7492,
	10: __ccgo_ts + 7495,
	11: __ccgo_ts + 7498,
	12: __ccgo_ts + 7501,
	13: __ccgo_ts + 4368,
	14: __ccgo_ts + 4371,
	15: __ccgo_ts + 4374,
	16: __ccgo_ts + 4377,
	17: __ccgo_ts + 7504,
	18: __ccgo_ts + 7507,
	19: __ccgo_ts + 7511,
	20: __ccgo_ts + 4362,
	21: __ccgo_ts + 4365,
	22: __ccgo_ts + 6045,
	23: __ccgo_ts + 7514,
	24: __ccgo_ts + 7517,
	25: __ccgo_ts + 7520,
	26: __ccgo_ts + 7527,
	27: __ccgo_ts + 7533,
	28: __ccgo_ts + 7538,
	29: __ccgo_ts + 4757,
	30: __ccgo_ts + 7543,
	31: __ccgo_ts + 7552,
	32: __ccgo_ts + 7560,
	33: __ccgo_ts + 7568,
	34: __ccgo_ts + 7571,
	35: __ccgo_ts + 7576,
	36: __ccgo_ts + 7581,
	37: __ccgo_ts + 7586,
	38: __ccgo_ts + 7590,
	39: __ccgo_ts + 7598,
	40: __ccgo_ts + 7603,
	41: __ccgo_ts + 7606,
	42: __ccgo_ts + 7613,
	43: __ccgo_ts + 7617,
	44: __ccgo_ts + 7626,
	45: __ccgo_ts + 7633,
	46: __ccgo_ts + 7640,
	47: __ccgo_ts + 7647,
	48: __ccgo_ts + 7653,
	49: __ccgo_ts + 7659,
	50: __ccgo_ts + 7666,
	51: __ccgo_ts + 7672,
	52: __ccgo_ts + 7679,
	53: __ccgo_ts + 7685,
	54: __ccgo_ts + 7691,
	55: __ccgo_ts + 7699,
	56: __ccgo_ts + 7707,
	57: __ccgo_ts + 7713,
	58: __ccgo_ts + 7721,
	59: __ccgo_ts + 7727,
	60: __ccgo_ts + 7734,
	61: __ccgo_ts + 7744,
	62: __ccgo_ts + 7755,
	63: __ccgo_ts + 7762,
	64: __ccgo_ts + 7768,
	65: __ccgo_ts + 7772,
	66: __ccgo_ts + 7781,
	67: __ccgo_ts + 7787,
	68: __ccgo_ts + 7795,
	69: __ccgo_ts + 7807,
	70: __ccgo_ts + 7814,
	71: __ccgo_ts + 7814,
	72: __ccgo_ts + 7816,
	73: __ccgo_ts + 7832,
	74: __ccgo_ts + 4742,
	75: __ccgo_ts + 7849,
	76: __ccgo_ts + 7857,
	77: __ccgo_ts + 7857,
}

var sc_warnings_are_errors int32

var sideeffect int32

var sp_Globals uintptr

var staging int32

var stgidx int32

var stmtindent int32

var tagname_tab = constvalue{
	Fname: [64]int8{},
}

var warnnum int32

var __ccgo_ts = (*reflect.StringHeader)(unsafe.Pointer(&__ccgo_ts1)).Data

var __ccgo_ts1 = "\"%m/%d/%Y\"\x00\"%H:%M:%S\"\x00__DATE__\x00__TIME__\x00\"%s\"\x00__FILE__\x00__BINARY__\x00.lst\x00.asm\x00.amx\x00get_sourcefile(0)!=NULL\x00sc1.c\x00/tmp/pawn.XXXXXX\x00#file \x00\n\x00true\x00false\x00#pragma ctrlchar 0x%02x\n#pragma pack %s\n#pragma semicolon %s\n#pragma tabsize %d\n\x00default.inc\x00wb\x00binf!=NULL\x00Note: estimated max. usage: unknown, due to recursion\n\x00Note: estimated max. stack usage is %ld cells %ld bytes, limit %ld bytes\n\x00Header size:       %8ld bytes\n\x00Code size:         %8ld bytes\n\x00Data size:         %8ld bytes\n\x00Stack/heap size:   %8ld bytes\x00 | estimated max. usage\x00: unknown, due to recursion\n\x00=%ld cells (%ld bytes)\n\x00Total requirements:%8ld bytes\n\x00jmpcode!=0 || loctab.next==NULL\x00s\x00\x00\n%d Error%s.\n\x00\n%d Warning%s.\n\x00\nDone.\n\x00strchr(name,':')==NULL\x00extension!=NULL && (*extension=='\\0' || *extension=='.')\x00filename!=NULL\x00.xml\x00strlen(rname)==0\x00strlen(name)<_MAX_PATH\x00strlen(ptr)<_MAX_PATH\x00.p\x00r\x00size<INT_MAX\x00 \t\r\n\x00option table\x00pawn.cfg\x00include\x00codepage\x00Usage:   pawncc <filename> [filename...] [options]\n\n\x00Options:\n\x00         -A<num>   alignment in bytes of the data segment and the stack\n\x00         -a        output assembler code\n\x00         -C[+/-]   compact encoding for output file (default=%c)\n\x00         -c<name>  codepage name or number; e.g. 1252 for Windows Latin-1\n\x00         -d0       no symbolic information, no run-time checks\n\x00         -d1       [default] run-time checks, no symbolic information\n\x00         -d2       full debug information and dynamic checking\n\x00         -d3       full debug information, dynamic checking, no optimization\n\x00         -e<name>  set name of error file (quiet compile)\n\x00         -i<name>  path for include files\n\x00         -l        create list file (preprocess only)\n\x00         -o<name>  set base name of (P-code) output file\n\x00         -p<name>  set name of \"prefix\" file\n\x00         -r[name]  write cross reference report to console or to specified file\n\x00         -S<num>   stack/heap size in cells (default=%d)\n\x00         -s<num>   skip lines from the input file\n\x00         -sui[+/-] show stack usage info\n\x00         -t<num>   TAB indent size (in character positions, default=%d)\n\x00         -v<num>   verbosity level; 0=quiet, 1=normal, 2=verbose (default=%d)\n\x00         -w<num>   disable a specific warning by its number\n\x00         -E        treat warnings as errors\n\x00         -X<num>   abstract machine size limit in bytes\n\x00         -\\        use '\\' for escape characters\n\x00         -^        use '^' for escape characters\n\x00         -;[+/-]   require a semicolon to end each statement (default=%c)\n\x00         -([+/-]   require parantheses for function invocation (default=%c)\n\x00         sym=val   define constant \"sym\" with value \"val\"\n\x00         sym=      define constant \"sym\" with value 0\n\x00\nOptions with a value may optionally separate the value from the option letter\n\x00with a colon (\":\") or an equal sign (\"=\"). That is, the options \"-d0\", \"-d=0\"\n\x00and \"-d:0\" are all equivalent.\n\x00sc_status==statIDLE\x00_\x00bool\x00EOS\x00cellbits\x00cellmax\x00cellmin\x00charbits\x00charmin\x00charmax\x00ucharmax\x00__Pawn\x00__LINE__\x00any\x00debug\x00fconst!=NULL\x00fstock!=NULL\x00fstatic!=NULL\x00fpublic!=NULL\x00!fpublic\x00!fstatic\x00fstock\x00curseg==2\x00 \x00numbytes % sizeof(cell) == 0\x00numbytes!=0\x00sym==NULL || sym->documentation==NULL || sym->states!=NULL\x00length>strlen(sc_documentation)\x00<p/>\x00*str==sDOCSEP\x00sym->documentation==NULL\x00strlen(str)<=sNAMEMAX\x00!fpublic || !fstatic\x00strlen(firstname)<=sNAMEMAX\x00litidx==0\x00size>=litidx\x00glb_declared==glbdecl\x00!staging\x00stgidx==0\x00curfunc!=NULL\x00(curfunc->usage & uNATIVE)==0\x00sym!=NULL\x00staging\x00cur_lit>=0 && cur_lit<=litidx && litidx<=litmax\x00size>0 && size>=sym->dim.array.length\x00numdim>1 || size==sym->dim.array.length\x00cur>=0 && cur<=numdim\x00startlit==-1 || startlit>=0 && startlit<=litidx\x00dim[cur+1]==0\x00lastdim!=NULL\x00skipdim!=NULL\x00ld!=NULL\x00strtol(ld->name,NULL,16)==d\x00ident!=iARRAY || numdim>0\x00numdim>0 && numdim<=sDIMEN_MAX\x00*size==1\x00numdim>0\x00strtol(ld->name,NULL,16)==0\x00cur>=0 && cur<numdim\x00startlit>=0\x00cur+2<=numdim\x00errorfound!=NULL && *errorfound==FALSE\x00counteddim!=NULL\x00ident==iARRAY || ident==iREFARRAY\x00symfield!=NULL\x00fieldlit<litidx\x00tag!=NULL\x00*enumroot==NULL\x00sym==NULL || sym->ident==iCONSTEXPR\x00sym->dim.enumlist!=NULL\x00(enumsym->usage & uENUMROOT)!=0\x00enumroot!=NULL\x00strlen(str)<sizeof fsaname\x00strlen(str)<sizeof statename\x00strlen(fsaname)<sizeof statename\x00automaton!=NULL\x00fsa>=0\x00state_id>0\x00sym->states!=NULL\x00state_id<=SHRT_MAX\x00sym->vclass==sGLOBAL\x00sym->ident!=iLABEL\x00sym->vclass==sLOCAL\x00name!=NULL\x00++\x00--\x00==\x00!=\x00<=\x00>=\x00sym!=NULL && sym->ident==iFUNCTN && sym->dim.arglist!=NULL\x00strlen(opername)>0\x00opername!=NULL && strlen(opername)>0\x00bool:\x00_:\x00tag>=0\x000%x\x00numtags>=1 && numtags<=2\x00%s%s%s\x00%s%s\x00!unary || *tag1==0\x00*ptr!='\\0'\x00tagsym[1]!=NULL\x00operator%s(%s:)\x00tagsym[0]!=NULL\x00%s:operator%s(%s:)\x00operator%s(%s:,%s:)\x00loctab.next==NULL\x00main\x00entry\x00sc_status!=statWRITE || strlen(ptr->name)>0\x00-identifier-\x00&\x00const\x00-tagname-\x00sym->dim.arglist!=NULL\x00ptr!=NULL\x00arglist[idx].defvalue.size.symname!=NULL\x00arglist[altidx].ident!=iVARARGS\x00arglist[altidx].ident==iVARIABLE || arglist[altidx].ident==iREFERENCE\x00numtags>0\x00size >= litidx\x00ident==iVARIABLE || ident==iREFERENCE\x00source!=NULL\x00xmltag!=NULL\x00outer_start!=NULL\x00outer_length!=NULL\x00inner_start!=NULL\x00inner_length!=NULL\x00xmlvalue!=NULL && xmlparam!=NULL || xmlvalue==NULL && xmlparam==NULL\x00xmlvalue!=NULL\x00*inner_start!=NULL\x00*outer_start!=NULL\x00&lt;\x00&gt;\x00&amp;\x00<?xml version=\"1.0\" encoding=\"ISO-8859-1\"?>\n\x00<?xml-stylesheet href=\"pawndoc.xsl\" type=\"text/xsl\"?>\n\x00<doc source=\"%s\">\n\x00\t<assembly>\n\t\t<name>%s</name>\n\t</assembly>\n\x00\n\t<!-- general -->\n\x00\t<general>\n\t\t\x00\n\t</general>\n\n\x00\t<members>\n\x00\n\t\t<!-- enumerations -->\n\x00sym->ident==iCONSTEXPR || sym->ident==iVARIABLE || sym->ident==iARRAY || sym->ident==iFUNCTN\x00\t\t<member name=\"T:%s\" value=\"%ld\">\n\x00tagsym!=NULL\x00\t\t\t<tagname value=\"%s\"/>\n\x00\t\t\t<member name=\"C:%s\" value=\"%ld\">\n\x00\t\t\t\t<tagname value=\"%s\"/>\n\x00\t\t\t\t<size value=\"%ld\"/>\n\x00\t\t\t</member>\n\x00sym->refer!=NULL\x00\t\t\t<referrer name=\"%s\"/>\n\x00\t\t\t%s\n\x00\t\t</member>\n\x00\n\t\t<!-- constants -->\n\x00\t\t<member name=\"C:%s\" value=\"%ld\">\n\x00\n\t\t<!-- variables -->\n\x00\t\t<member name=\"F:%s\">\n\x00\t\t\t<attribute name=\"public\"/>\n\x00\n\t\t<!-- functions -->\n\x00\t\t<member name=\"M:%s\" syntax=\"%s(\x00, \x00%s\x00&amp;%s\x00[]\x00...\x00)\">\n\x00\t\t\t<attribute name=\"native\"/>\n\x00\t\t\t<attribute name=\"entry\"/>\n\x00\t\t\t<stacksize value=\"%ld\"/>\n\x00stlist!=NULL\x00i>=0\x00(anonymous)\x00\t\t\t<automaton name=\"%s\"/>\n\x00\t\t\t<dependency name=\"%s\"/>\n\x00\t\t\t<param name=\"...\">\n\x00\t\t\t<param name=\"%s\">\n\x00sym->dim.arglist[arg].numtags>0\x00sym->dim.arglist[arg].tags!=NULL\x00\t\t\t\t<paraminfo>\x00paraminfo\x00 {\x00,\x00}\x00 &amp;\x00[%d]\x00 </paraminfo>\n\x00param\x00name\x00\t\t\t\t%.*s\n\x00\t\t\t</param>\n\x00\n\t</members>\n\x00</doc>\n\x00ref->refer!=NULL\x00ref->refer[i]==sym\x00sym->ident==iARRAY || sym->ident==iREFARRAY\x00~\x00opsym->ident==iFUNCTN\x00strlen(name)<=sNAMEMAX\x00p>pline\x00*p=='{'\x00*p!='\\0'\x00-unknown-\x00index==0\x00nestlevel>=save_nestlevel\x00csp!=NULL\x00csp->next==cse\x00cse->value <= cse->next->value\x00swdefault==FALSE || swdefault==TRUE\x00sym->ident==iFUNCTN\x00sub==NULL || sub->ident==iREFARRAY\x00sub->ident==iREFARRAY\x00sym!=NULL && sub!=NULL\x00sub!=NULL\x00curfunc->dim.arglist!=NULL\x00strlen(str)<sizeof name\x00<main>\x00strlen(stlist->name)!=0\x00stlist==NULL || state_inlist(stlist->index,state->value)\x00<transition target=\"%s\"\x00state!=NULL\x00 source=\"%s\"\x00 condition=\"\x00\"\x00/>\n\x00loop table\x00sourcesym != NULL\x00sym != NULL\x00sym->ident == iFUNCTN\x00(sym->usage & uNATIVE) == 0\x00recursion != NULL\x00sym->refer[i]->ident == iFUNCTN\x00(sym->refer[i]->usage & uNATIVE) == 0\x00arg != 0\x00pubfuncparams != 0\x00root != NULL\x00sym->compound == 0\x00symstack[1] == NULL\x00recursion detected: function %s directly calls itself\n\x00recursion detected: function %s indirectly calls itself:\n\x00%s \x00<- %s \x00<- %s\n\x00size >= 0\x00*=\x00/=\x00%=\x00+=\x00-=\x00<<=\x00>>>=\x00>>=\x00&=\x00^=\x00|=\x00||\x00&&\x00<<\x00>>>\x00>>\x00..\x00::\x00assert\x00break\x00case\x00char\x00continue\x00default\x00defined\x00do\x00else\x00enum\x00exit\x00for\x00forward\x00goto\x00if\x00native\x00new\x00operator\x00public\x00return\x00sizeof\x00sleep\x00state\x00static\x00stock\x00switch\x00tagof\x00while\x00#assert\x00#define\x00#else\x00#elseif\x00#emit\x00#endif\x00#endinput\x00#endscript\x00#error\x00#file\x00#if\x00#include\x00#line\x00#pragma\x00#tryinclude\x00#undef\x00;\x00-integer value-\x00-rational value-\x00-label-\x00-string-\x00stkidx<=stktop\x00sc2.c\x00newsize>stktop\x00parser stack\x00stkidx<stktop\x00stack!=NULL\x00stack!=NULL || stktop==0\x00stktop==0\x00.inc\x00.pawn\x00Note: including file: %s\n\x00!SKIPPING\x00skiplevel==iflevel\x00sc_status == statFIRST || strcmp(get_inputfile(fcurrent), inpfname) == 0\x00i>=0 && i<sizeof name\x00iflevel>=0\x00-end of file-\x00*/\x00sc_status==statFIRST || strcmp(get_inputfile(fcurrent),inpfname)==0\x00*(ptr+1)=='\\0'\x00commentidx<COMMENT_LIMIT+COMMENT_MARGIN\x00ishex(*ptr)\x00rational_digits>=0 && rational_digits<9\x00*(uint32_t*)&test1==0x00000000L\x00((*(uint32_t*)&test2) ^ (*(uint32_t*)&test3)) == (bit << (PAWN_CELL_SIZE-1))\x00*(uint32_t*)&test2==0x42480000L\x00(lptr-pline)<(int)strlen((char*)pline)\x00strlen((char*)pline)<sLINEMAX\x00term!=NULL\x00dest!=NULL && line!=NULL\x00Conditional compilation stack\x00iflevel>0\x00amxlimit\x00compress\x00ctrlchar\x00deprecated\x00dynamic\x00library\x00reqlib\x00reqclass\x00loadlib\x00explib\x00expclass\x00defclasslib\x00?rl_\x00?rc_\x00?f_\x00?el_\x00?ec_\x00?d_\x00exp\x00def\x00-\x00pack\x00rational\x00semicolon\x00tabsize\x00align\x00unused\x00showstackusageinfo\x00inpf!=NULL\x00\t\x00%c\x00lptr<end\x00*lptr!='\\0'\x00prefixlen>0\x00strlen(pattern)>0\x00endquote=='\"' || endquote=='\\''\x000\x00srclen<=strlen(src)\x00strncmp((char*)line,pattern,prefixlen)==0\x00arg>=0 && arg<=9\x00({[\x00*e=='\\0' || *e=='\\n'\x00(char*)p>pattern\x00p>(unsigned char*)pattern\x00stringize == 0 || stringize == 1\x00lptr!=term_expr\x00*lptr=='\\\"'\x00cat!=NULL\x00freading && lptr!=term_expr\x00freading && lptr[0]=='+'\x00_pushed==FALSE\x00lptr!=NULL\x00!_pushed\x00_pushed\x00literal table\x00!sLiteralQueueDisabled\x00litidx<litmax\x00pos>=0 && pos<=litidx\x00c>=0\x00arg->tags!=NULL\x00root!=sym\x00root!=NULL\x00parent_sym->ident==iREFARRAY\x00parent_sym==NULL || (parent_sym->ident==iFUNCTN && parent_sym->parent==NULL)\x00sym->parent==NULL\x00bywhom!=NULL\x00entry!=NULL\x00entry->refer!=NULL\x00entry->refer[count]==bywhom\x00count <= entry->numrefers\x00newsize>0\x00entry->refer[count]==NULL\x00sym->parent==NULL || (sym->usage & uENUMFIELD)!=0\x00!(ident==iFUNCTN || ident==iCONSTEXPR) || vclass!=sGLOBAL || findglb(name)==NULL\x00ident!=iLABEL || findloc(name)==NULL\x00vclass!=sGLOBAL || (sym=findglb(name))==NULL || (sym->usage & uDEFINE)==0 || (sym->ident==iFUNCTN && (sym==curfunc || (sym->usage & uNATIVE) != 0))\x00*\x00/\x00%\x00+\x00<\x00>\x00!\x00numparam==1 || numparam==2\x00sc3.c\x00=\x00(sizeof binoperstr / sizeof binoperstr[0]) == (sizeof op1 / sizeof op1[0])\x00oper!=NULL\x00numparam==1\x00(sizeof unoperstr / sizeof unoperstr[0]) == (sizeof unopers / sizeof unopers[0])\x00numparam==2\x00!savepri\x00lval!=NULL\x00!savepri || !savealt\x00lval->ident==iARRAYCELL || lval->ident==iARRAYCHAR\x00resulttag!=NULL\x00op1[opoff]==os_le\x00decl_heap>=locheap\x00level <= sym->dim.array.level\x00lval1->sym!=NULL\x00lval2.arrayidx==arrayidx2\x00lval3.sym!=NULL\x00sym1!=NULL && sym2!=NULL\x00exactmatch\x00val>0\x00result\x00heap1>=0\x00heap2>=0\x00sc_status!=statWRITE || heap1==heap2\x00lval->sym!=NULL\x00<no variable>\x00sym->dim.array.level>=0 && sym->dim.array.level<sDIMEN_MAX\x00lval2.sym==NULL || lval2.sym->dim.array.level==0\x00cursym==sym && sym!=NULL\x00close==']'\x00cursym==lval1->sym\x00lval1->sym->dim.array.level==sym->dim.array.level-1\x00sym->dim.array.level==0\x00lval2.sym!=NULL\x00tok=='('\x00strlen(st)<sizeof lastsymbol\x00sc_status==statFIRST\x00sym->ident==iFUNCTN || sym->ident==iREFFUNC\x00dataaddr!=NULL\x00array_sz>=size\x00tags!=0\x00symret==NULL || symret->ident==iREFARRAY\x00retsize>0\x00nest_stkusage>=0\x00nest_stkusage==0\x00arg!=NULL\x00lval.sym!=NULL\x00lvalue\x00arg[argidx].numtags>0\x00arg[argidx].dim[0]>0\x00lval.constval!=0\x00array_sz!=0\x00level<sDIMEN_MAX\x00arglist[argpos]!=ARG_UNHANDLED\x00arg[argidx].ident==iVARIABLE\x00arg[argidx].numdim>0\x00dummytag==arg[argidx].tags[0]\x00(arg[argidx].hasdefault & uSIZEOF)!=0 || (arg[argidx].hasdefault & uTAGOF)!=0\x00code_idx==0\x00sc4.c\x00;program exit point\n\x00\thalt 0\n\x00\n;exit point for functions called from the wrong state\n\x00\thalt \x00glb_declared==0\x000\t; automaton \x00listid==-1 || listid>0\x00strlen(stlist->name)==0\x00listid>0\x00fsa_id>=0\x00strlen(stlist->name)<sizeof lbl_default\x00\tload.pri \x00\t; \x00sc_dataalign % opcodes(1) == 0\x00sc_dataalign!=0\x00sc_dataalign % sizeof(cell) == 0\x000 \x00\nSTKSIZE \x00CODE\t; \x00DATA\t; \x00\tbreak\t; \x00#line %d\n\x00number>=0\x00l.\x00\t\t; \x00\t;$exp\n\x00\t;$par\n\x00\t;$lcl \x00\tproc\x00count==1\x00\tlctrl 4\n\x00\tconst.alt \x00\tand\n\x00\tsctrl 4\n\x00\tsctrl 5\n\x00\tload.i\n\x00\tlodb.i \x00\tlref.s.pri \x00\tlref.pri \x00\tload.s.pri \x00reg==sPRI || reg==sALT\x00\tload.s.alt \x00\taddr.pri \x00\tconst.pri \x00\taddr.alt \x00\tstor.i\n\x00\tstrb.i \x00\tsref.s.pri \x00\tsref.pri \x00\tstor.s.pri \x00\tstor.pri \x00\tstor.alt \x00\tmovs \x00size>0\x00\tfill \x00\tzero.pri\n\x00\tzero.alt\n\x00\tmove.pri\n\x00\tmove.alt\n\x00\tpush.pri\n\x00\tpush.alt\n\x00\tpush.c \x00\tpop.pri\n\x00\tpop.alt\n\x00\tswap.pri\n\x00\tswitch \x00\tcasetbl\n\x00\tcase \x00label==NULL\x00\tsysreq.c \x00\n\tstack \x00\tcall \x00\tretn\n\x00\tbounds \x00\tjump \x00dump \x00\tstack \x00\tlctrl 5\n\x00value<=0\x00\tadd.c \x00\theap \x00\tshl.c.pri 2\n\x00\tshl.c.alt 2\n\x00\tshr.c.pri 2\n\x00\talign.pri \x00\tsmul\n\x00\tsdiv.alt\n\x00\tadd\n\x00\tsub.alt\n\x00\txchg\n\x00\tshl\n\x00\tsshr\n\x00\tshr\n\x00\tor\n\x00\txor\n\x00\teq\n\x00\tneq\n\x00\tswap.alt\n\x00\tsless\n\x00\tsleq\n\x00\tsgrtr\n\x00\tsgeq\n\x00\tnot\n\x00\tneg\n\x00\tinvert\n\x00\tnop\n\x00\tinc.i\n\x00\tinc.pri\n\x00\tinc.s \x00\tinc \x00\tdec.i\n\x00\tdec.pri\n\x00\tdec.s \x00\tdec \x00\tjnz \x00\tjzer \x00expected token: \"%s\", but found \"%s\"\n\x00only a single statement (or expression) can follow each \"case\"\n\x00declaration of a local variable must appear in a compound block\n\x00function \"%s\" is not implemented\n\x00function may not have arguments\n\x00must be assigned to an array\n\x00operator cannot be redefined\n\x00must be a constant expression; assumed zero\n\x00invalid array size (negative or zero)\n\x00invalid function or declaration\n\x00invalid outside functions\n\x00invalid function call, not a valid address\n\x00no entry point (no public functions)\n\x00invalid statement; not in switch\n\x00\"default\" case must be the last case in switch statement\n\x00multiple defaults in \"switch\"\n\x00undefined symbol \"%s\"\n\x00initialization data exceeds declared size\n\x00not a label: \"%s\"\n\x00invalid symbol name \"%s\"\n\x00symbol already defined: \"%s\"\n\x00must be lvalue (non-constant)\n\x00array assignment must be simple assignment\n\x00\"break\" or \"continue\" is out of context\n\x00function heading differs from prototype\n\x00no matching \"#if...\"\n\x00invalid character constant\n\x00invalid subscript (not an array or too many subscripts): \"%s\"\n\x00invalid expression, assumed zero\n\x00compound statement not closed at the end of file\n\x00unknown directive\n\x00array index out of bounds (variable \"%s\")\n\x00array must be indexed (variable \"%s\")\n\x00argument does not have a default value (argument %d)\n\x00argument type mismatch (argument %d)\n\x00empty statement\n\x00invalid string (possibly non-terminated string)\n\x00extra characters on line\n\x00constant symbol has no size\n\x00duplicate \"case\" label (value %d)\n\x00invalid ellipsis, array size is not known\n\x00invalid combination of class specifiers\n\x00character constant exceeds range for packed string\n\x00positional parameters must precede all named parameters\n\x00too many function arguments\n\x00unknown array size (variable \"%s\")\n\x00array sizes do not match, or destination array is too small\n\x00array dimensions do not match\n\x00invalid line continuation\n\x00invalid range\n\x00invalid subscript, use \"[ ]\" operators on major dimensions\n\x00multi-dimensional arrays must be fully initialized\n\x00exceeding maximum number of dimensions\n\x00unmatched closing brace\n\x00start of function body without function header\n\x00arrays, local variables and function arguments cannot be public (variable \"%s\")\n\x00unfinished expression before compiler directive\n\x00duplicate argument; same argument is passed twice\n\x00function argument may not have a default value (variable \"%s\")\n\x00multiple \"#else\" directives between \"#if ... #endif\"\n\x00\"#elseif\" directive follows an \"#else\" directive\n\x00number of operands does not fit the operator\n\x00function result tag of operator \"%s\" must be \"%s\"\n\x00cannot change predefined operators\n\x00function argument may only have a single tag (argument %d)\n\x00function argument may not be a reference argument or an array (argument \"%s\")\n\x00variable cannot be both a reference and an array (variable \"%s\")\n\x00invalid rational number precision in #pragma\n\x00rational number format already defined\n\x00rational number support was not enabled\n\x00user-defined operator must be declared before use (function \"%s\")\n\x00\"sizeof\" operator is invalid on \"function\" symbols\n\x00function argument must be an array (argument \"%s\")\n\x00#define pattern must start with an alphabetic character\n\x00input line too long (after substitutions)\n\x00syntax error in the expression, or invalid function call\n\x00malformed UTF-8 encoding, or corrupted file: %s\n\x00function uses both \"return\" and \"return <value>\"\n\x00inconsistent return types (array & non-array)\n\x00unknown symbol, or not a constant symbol (symbol \"%s\")\n\x00cannot take a tag as a default value for an indexed array parameter (symbol \"%s\")\n\x00user-defined operators and native functions may not have states\n\x00a function may only belong to a single automaton (symbol \"%s\")\n\x00state conflict: one of the states is already assigned to another implementation (symbol \"%s\")\n\x00no states are defined for function \"%s\"\n\x00unknown automaton \"%s\"\n\x00unknown state \"%s\" for automaton \"%s\"\n\x00number of arguments does not match definition\n\x00cannot read from file: \"%s\"\n\x00cannot write to file: \"%s\"\n\x00table overflow: \"%s\"\n\x00insufficient memory\n\x00invalid assembler instruction \"%s\"\n\x00numeric overflow, exceeding capacity\n\x00compiled script exceeds the maximum memory size (%ld bytes)\n\x00too many error messages on one line\n\x00codepage mapping file not found\n\x00invalid path: \"%s\"\n\x00assertion failed: %s\n\x00user error: %s\n\x00specify either all dimensions or only the last dimension\n\x00symbol \"%s\" is truncated to %d characters\n\x00redefinition of constant/macro (symbol \"%s\")\n\x00symbol is never used: \"%s\"\n\x00symbol is assigned a value that is never used: \"%s\"\n\x00redundant code: constant expression is zero\n\x00redundant test: constant expression is non-zero\n\x00unknown #pragma\n\x00function with tag result used before definition, forcing reparse\n\x00function \"%s\" should return a value\n\x00possible use of symbol before initialization: \"%s\"\n\x00possibly unintended assignment\n\x00possibly unintended bitwise operation\n\x00tag mismatch\n\x00possibly a \"const\" array argument was intended: \"%s\"\n\x00expression has no effect\n\x00nested comment\n\x00loose indentation\n\x00old style prototypes used with optional semicolumns\n\x00local variable \"%s\" shadows a variable at a preceding level\n\x00expression with tag override must appear between parentheses\n\x00label name \"%s\" shadows tag name\n\x00number of digits exceeds rational number precision\n\x00redundant \"sizeof\": argument size is always 1 (symbol \"%s\")\n\x00indeterminate array size in \"sizeof\" expression (symbol \"%s\")\n\x00unreachable code\n\x00a variable is assigned to itself (symbol \"%s\")\n\x00more initiallers than enum fields\n\x00length of initialler exceeds size of the enum field\n\x00index tag mismatch (symbol \"%s\")\n\x00no implementation for state \"%s\" / function \"%s\", no fall-back\n\x00state specification on forward declaration is ignored\n\x00output file is written, but with compact encoding disabled\n\x00symbol \"%s\" is marked as deprecated: %s\n\x00recursive function \"%s\"\n\x00error\x00fatal error\x00warning\x00sc5.c\x00a\x00%s(%d -- %d) : %s %03d: \x00%s(%d) : %s %03d: \x00\nCompilation aborted.\x00(*s>='0' && *s<='9') || (*s>='a' && *s<='f') || (*s>='A' && *s<='F')\x00sc6.c\x00fbin!=NULL\x00index>0\x00AMX_COMPACTMARGIN>2\x00(pc_lengthbin(fbin) % sizeof(cell)) == 0\x00*params!='\\0'\x00i<sNAMEMAX\x00i>=0 && i<sc_labnum\x00lbltab!=NULL\x00add\x00add.c\x00addr.alt\x00addr.pri\x00align.alt\x00align.pri\x00and\x00bounds\x00call\x00call.pri\x00casetbl\x00cmps\x00code\x00const.alt\x00const.pri\x00data\x00dec\x00dec.alt\x00dec.i\x00dec.pri\x00dec.s\x00dump\x00eq\x00eq.c.alt\x00eq.c.pri\x00fill\x00geq\x00grtr\x00halt\x00heap\x00idxaddr\x00idxaddr.b\x00inc\x00inc.alt\x00inc.i\x00inc.pri\x00inc.s\x00invert\x00jeq\x00jgeq\x00jgrtr\x00jleq\x00jless\x00jneq\x00jnz\x00jrel\x00jsgeq\x00jsgrtr\x00jsleq\x00jsless\x00jump\x00jump.pri\x00jzer\x00lctrl\x00leq\x00less\x00lidx\x00lidx.b\x00load.alt\x00load.i\x00load.pri\x00load.s.alt\x00load.s.pri\x00lodb.i\x00lref.alt\x00lref.pri\x00lref.s.alt\x00lref.s.pri\x00move.alt\x00move.pri\x00movs\x00neg\x00neq\x00nop\x00not\x00or\x00pop.alt\x00pop.pri\x00proc\x00push\x00push.alt\x00push.c\x00push.pri\x00push.r\x00push.s\x00pushaddr\x00ret\x00retn\x00sctrl\x00sdiv\x00sdiv.alt\x00sgeq\x00sgrtr\x00shl\x00shl.c.alt\x00shl.c.pri\x00shr\x00shr.c.alt\x00shr.c.pri\x00sign.alt\x00sign.pri\x00sleq\x00sless\x00smul\x00smul.c\x00sref.alt\x00sref.pri\x00sref.s.alt\x00sref.s.pri\x00sshr\x00stack\x00stksize\x00stor.alt\x00stor.i\x00stor.pri\x00stor.s.alt\x00stor.s.pri\x00strb.i\x00sub\x00sub.alt\x00swap.alt\x00swap.pri\x00sysreq.c\x00sysreq.d\x00sysreq.pri\x00udiv\x00udiv.alt\x00umul\x00xchg\x00xor\x00zero\x00zero.alt\x00zero.pri\x00zero.s\x00opcodelist[mid].name!=NULL\x00low==high\x00sc_compress\x00opcodelist[1].name!=NULL\x00opcodelist[i].name!=NULL\x00stricmp(opcodelist[i].name,opcodelist[i-1].name)>0\x00strlen(sym->name)<=sNAMEMAX\x00numnatives==ntv_funcid\x00strlen(constptr->name)>0\x00sym->addr < numnatives\x00(sym->usage & uDEFINE)!=0\x00nameofs==hdr.nametable+nametablesize\x00lindex>=0 && lindex<sc_labnum\x00params>instr\x00disk full\x00str!=NULL\x00str[0]!='\\0' && str[1]==':'\x00prevname!=NULL\x00constptr->index==0 && strlen(constptr->name)==0 || strlen(constptr->name)>0\x00*str==':'\x00(int)(str-name)<sizeof symname\x00load.s.pri %1!push.pri!load.s.pri %2!pop.alt!\x00load.s.pri %2!load.s.alt %1!\x00load.pri %1!push.pri!load.s.pri %2!pop.alt!\x00load.s.pri %2!load.alt %1!\x00load.s.pri %1!push.pri!load.pri %2!pop.alt!\x00load.pri %2!load.s.alt %1!\x00load.pri %1!push.pri!load.pri %2!pop.alt!\x00load.pri %2!load.alt %1!\x00addr.pri %1!push.pri!load.s.pri %2!pop.alt!\x00addr.alt %1!load.s.pri %2!\x00addr.pri %1!push.pri!load.pri %2!pop.alt!\x00addr.alt %1!load.pri %2!\x00const.pri %1!push.pri!load.s.pri %2!pop.alt!\x00load.s.pri %2!const.alt %1!\x00const.pri %1!push.pri!load.pri %2!pop.alt!\x00load.pri %2!const.alt %1!\x00load.s.pri %1!push.pri!const.pri %2!pop.alt!\x00const.pri %2!load.s.alt %1!\x00load.pri %1!push.pri!const.pri %2!pop.alt!\x00const.pri %2!load.alt %1!\x00addr.pri %1!push.pri!const.pri %2!pop.alt!\x00addr.alt %1!const.pri %2!\x00addr.pri %1!push.pri!zero.pri!pop.alt!\x00addr.alt %1!zero.pri!\x00move.pri!push.pri!load.s.pri %1!pop.alt!\x00load.s.pri %1!\x00move.pri!push.pri!load.pri %1!pop.alt!\x00load.pri %1!\x00move.pri!push.pri!const.pri %1!pop.alt!\x00const.pri %1!\x00xchg!sgrtr!swap.alt!and!pop.alt!;$exp!\x00sless!pop.alt!and!;$exp!\x00xchg!sless!swap.alt!and!pop.alt!;$exp!\x00sgrtr!pop.alt!and!;$exp!\x00xchg!sgeq!swap.alt!and!pop.alt!;$exp!\x00sleq!pop.alt!and!;$exp!\x00xchg!sleq!swap.alt!and!pop.alt!;$exp!\x00sgeq!pop.alt!and!;$exp!\x00xchg!sgrtr!swap.alt!and!pop.alt!jzer %1!\x00sless!pop.alt!and!jzer %1!\x00xchg!sless!swap.alt!and!pop.alt!jzer %1!\x00sgrtr!pop.alt!and!jzer %1!\x00xchg!sgeq!swap.alt!and!pop.alt!jzer %1!\x00sleq!pop.alt!and!jzer %1!\x00xchg!sleq!swap.alt!and!pop.alt!jzer %1!\x00sgeq!pop.alt!and!jzer %1!\x00xchg!sgrtr!jzer %1!;$exp!\x00jsgeq %1!;$exp!\x00xchg!sless!jzer %1!;$exp!\x00jsleq %1!;$exp!\x00xchg!sgeq!jzer %1!;$exp!\x00jsgrtr %1!;$exp!\x00xchg!sleq!jzer %1!;$exp!\x00jsless %1!;$exp!\x00xchg!sgrtr!;$exp!\x00sless!;$exp!\x00xchg!sless!;$exp!\x00sgrtr!;$exp!\x00xchg!sgeq!;$exp!\x00sleq!;$exp!\x00xchg!sleq!;$exp!\x00sgeq!;$exp!\x00load.s.pri %1!load.s.alt %2!xchg!\x00load.s.pri %1!load.alt %2!xchg!\x00load.s.pri %1!const.alt %2!xchg!\x00load.pri %1!load.s.alt %2!xchg!\x00load.pri %1!load.alt %2!xchg!\x00load.pri %1!const.alt %2!xchg!\x00const.pri %1!load.s.alt %2!xchg!\x00const.pri %1!load.alt %2!xchg!\x00addr.pri %1!push.pri!load.s.pri %2!bounds %3!shl.c.pri 2!pop.alt!add!load.i!\x00addr.alt %1!load.s.pri %2!bounds %3!lidx!\x00const.pri %1!push.pri!load.s.pri %2!bounds %3!shl.c.pri 2!pop.alt!add!load.i!\x00const.alt %1!load.s.pri %2!bounds %3!lidx!\x00addr.pri %1!push.pri!load.s.pri %2!shl.c.pri 2!pop.alt!add!load.i!\x00addr.alt %1!load.s.pri %2!lidx!\x00const.pri %1!push.pri!load.s.pri %2!shl.c.pri 2!pop.alt!add!load.i!\x00const.alt %1!load.s.pri %2!lidx!\x00addr.pri %1!push.pri!load.s.pri %2!bounds %3!shl.c.pri %4!pop.alt!add!load.i!\x00addr.alt %1!load.s.pri %2!bounds %3!lidx.b %4!\x00const.pri %1!push.pri!load.s.pri %2!bounds %3!shl.c.pri %4!pop.alt!add!load.i!\x00const.alt %1!load.s.pri %2!bounds %3!lidx.b %4!\x00addr.pri %1!push.pri!load.s.pri %2!shl.c.pri %3!pop.alt!add!load.i!\x00addr.alt %1!load.s.pri %2!lidx.b %3!\x00const.pri %1!push.pri!load.s.pri %2!shl.c.pri %3!pop.alt!add!load.i!\x00const.alt %1!load.s.pri %2!lidx.b %3!\x00addr.pri %1!push.pri!load.s.pri %2!bounds %3!shl.c.pri 2!pop.alt!add!\x00addr.alt %1!load.s.pri %2!bounds %3!idxaddr!\x00const.pri %1!push.pri!load.s.pri %2!bounds %3!shl.c.pri 2!pop.alt!add!\x00const.alt %1!load.s.pri %2!bounds %3!idxaddr!\x00addr.pri %1!push.pri!load.s.pri %2!shl.c.pri 2!pop.alt!add!\x00addr.alt %1!load.s.pri %2!idxaddr!\x00const.pri %1!push.pri!load.s.pri %2!shl.c.pri 2!pop.alt!add!\x00const.alt %1!load.s.pri %2!idxaddr!\x00addr.pri %1!push.pri!load.s.pri %2!bounds %3!shl.c.pri %4!pop.alt!add!\x00addr.alt %1!load.s.pri %2!bounds %3!idxaddr.b %4!\x00const.pri %1!push.pri!load.s.pri %2!bounds %3!shl.c.pri %4!pop.alt!add!\x00const.alt %1!load.s.pri %2!bounds %3!idxaddr.b %4!\x00addr.pri %1!push.pri!load.s.pri %2!shl.c.pri %3!pop.alt!add!\x00addr.alt %1!load.s.pri %2!idxaddr.b %3!\x00const.pri %1!push.pri!load.s.pri %2!shl.c.pri %3!pop.alt!add!\x00const.alt %1!load.s.pri %2!idxaddr.b %3!\x00shl.c.pri 2!pop.alt!add!loadi!\x00pop.alt!lidx!\x00shl.c.pri 2!pop.alt!add!\x00pop.alt!idxaddr!\x00shl.c.pri %1!pop.alt!add!loadi!\x00pop.alt!lidx.b %1!\x00shl.c.pri %1!pop.alt!add!\x00pop.alt!idxaddr.b %1!\x00addr.pri %1!push.pri!load.s.pri %2!bounds %3!pop.alt!\x00addr.alt %1!load.s.pri %2!bounds %3!\x00const.pri %1!push.pri!load.s.pri %2!bounds %3!pop.alt!\x00const.alt %1!load.s.pri %2!bounds %3!\x00;$lcl %1 %2!stack -4!const.pri %3!stor.s.pri %2!;$exp!\x00;$lcl %1 %2!push.c %3!;$exp!\x00;$lcl %1 %2!stack -4!zero.pri!stor.s.pri %2!;$exp!\x00;$lcl %1 %2!push.c 0!;$exp!\x00push.pri!load.s.pri %1!pop.alt!\x00move.alt!load.s.pri %1!\x00push.pri!load.pri %1!pop.alt!\x00move.alt!load.pri %1!\x00push.pri!const.pri %1!pop.alt!\x00move.alt!const.pri %1!\x00push.pri!zero.pri!pop.alt!\x00move.alt!zero.pri!\x00push.pri!load.i!pop.alt!\x00move.alt!load.i!\x00push.pri!pop.alt!\x00move.alt!\x00const.pri %1!const.alt %2!push.pri!push.alt!\x00push.c %1!push.c %2!\x00const.pri %1!const.alt %2!push.alt!push.pri!\x00push.c %2!push.c %1!\x00const.pri %1!load.alt %2!push.pri!push.alt!\x00push.c %1!push %2!\x00const.pri %1!load.alt %2!push.alt!push.pri!\x00push %2!push.c %1!\x00load.pri %1!const.alt %2!push.pri!push.alt!\x00push %1!push.c %2!\x00load.pri %1!const.alt %2!push.alt!push.pri!\x00push.c %2!push %1!\x00load.pri %1!load.alt %2!push.pri!push.alt!\x00push %1!push %2!\x00load.pri %1!load.alt %2!push.alt!push.pri!\x00push %2!push %1!\x00load.s.pri %1!push.pri!;$par!\x00push.s %1!;$par!\x00load.pri %1!push.pri!;$par!\x00push %1!;$par!\x00const.pri %1!push.pri!;$par!\x00push.c %1!;$par!\x00zero.pri!push.pri!;$par!\x00push.c 0!;$par!\x00addr.pri %1!push.pri!;$par!\x00pushaddr %1!;$par!\x00move.pri!push.pri!\x00push.alt!\x00const.alt %1!add!\x00add.c %1!\x00const.alt %1!sub!\x00add.c -%1!\x00const.alt %1!smul!\x00smul.c %1!\x00const.alt %1!eq!\x00eq.c.pri %1!\x00const.pri %1!load.s.alt %2!sub.alt!\x00load.s.pri %2!add.c -%1!\x00const.pri %1!load.alt %2!sub.alt!\x00load.pri %2!add.c -%1!\x00add.c %1!add.c %2!\x00add.c %1+%2!\x00eq!jzer %1!\x00jneq %1!\x00eq!jnz %1!\x00jeq %1!\x00neq!jzer %1!\x00neq!jnz %1!\x00less!jzer %1!\x00jgeq %1!\x00leq!jzer %1!\x00jgrtr %1!\x00grtr!jzer %1!\x00jleq %1!\x00geq!jzer %1!\x00jless %1!\x00sless!jzer %1!\x00jsgeq %1!\x00sleq!jzer %1!\x00jsgrtr %1!\x00sgrtr!jzer %1!\x00jsleq %1!\x00sgeq!jzer %1!\x00jsless %1!\x00zero.alt!jeq %1!\x00jzer %1!\x00zero.alt!jneq %1!\x00jnz %1!\x00inc %1!load.pri %1!;$exp!\x00inc %1!;$exp!\x00load.pri %1!inc %1!;$exp!\x00inc.s %1!load.s.pri %1!;$exp!\x00inc.s %1!;$exp!\x00load.s.pri %1!inc.s %1!;$exp!\x00dec %1!load.pri %1!;$exp!\x00dec %1!;$exp!\x00load.pri %1!dec %1!;$exp!\x00dec.s %1!load.s.pri %1!;$exp!\x00dec.s %1!;$exp!\x00load.s.pri %1!dec.s %1!;$exp!\x00const.pri 0!stor.pri %1!;$exp!\x00zero %1!;$exp!\x00const.pri 0!stor.s.pri %1!;$exp!\x00zero.s %1!;$exp!\x00zero.pri!stor.pri %1!;$exp!\x00zero.pri!stor.s.pri %1!;$exp!\x00const.pri 0!\x00zero.pri!\x00const.alt 0!\x00zero.alt!\x00stgmax<requiredsize\x00sc7.c\x00staging buffer\x00isdigit(*pattern)\x00var>=0 && var<MAX_OPT_VARS\x00*start=='-' || alphanum(*start)\x00i<=MAX_ALIAS\x00*(start+1)=='\\0'\x00repl_length!=NULL\x00isdigit(*lptr)\x00symbols[var][0]!='\\0'\x00(int)(ptr-buffer)<*repl_length\x00(int)(ptr-buffer)==*repl_length\x00sequences!=NULL\x00seq>=0\x00match_length>=repl_length\x00sequences[seq].find==NULL\x00mf!=NULL\x00scmemfil.c\x00offset<=0\x00read<=size\x00seek<=0\x00last!=NULL\x00scstate.c\x00strlen(name)<sizeof(ptr->name)\x00last+1 <= SHRT_MAX\x00fsa <= SHRT_MAX\x00list!=NULL\x00listsize!=NULL\x00*listsize>=0\x00count!=NULL\x00*count>=0\x00*count<=*listsize\x00count>0\x00ptr->states!=NULL\x00index>=0 && index<ptr->numstates\x00psrc!=NULL\x00ptgt!=NULL\x00sclist.c\x00first!=NULL\x00second!=NULL\x00cur->first!=NULL\x00cur->second!=NULL\x00matchlength>0\x00item->first!=NULL\x00item->second!=NULL\x00string!=NULL\x00cur->line!=NULL\x00item->line!=NULL\x00alias!=NULL\x00strlen(alias)<=sNAMEMAX\x00strlen(cur->second)<=sNAMEMAX\x00includepaths.next==NULL\x00c>='A' && c<='Z' || c>='a' && c<='z' || c=='_' || c==PUBLIC_CHAR\x00PUBLIC_CHAR<'A' && 'A'<'_' && '_'<'z'\x00pattern!=NULL\x00substitution!=NULL\x00cur != NULL\x00length>0\x00*name>='A' && *name<='Z' || *name>='a' && *name<='z' || *name=='_' || *name==PUBLIC_CHAR\x00sourcefiles.next==NULL\x00inputfiles.next==NULL\x00docstrings.next==NULL\x00autolist.next==NULL\x00strlen(filename)+40<sizeof string\x00F:%08lx %s\x00L:%08lx %04x\x00S:%08x %x:%s %08x %08x %x %x\x00 [ \x00sub->dim.array.level==count--\x00%x:%x \x00]\x00dbgstrings.next==NULL\x00size>1\x00sci18n.c\x00len1==0 || cprootpath[len1]=='\\0'\x00cprootpath[len1+add_slash1+len2]=='\\0'\x00rt\x00strlen(name)+strlen(cprootpath)<_MAX_PATH\x00strlen(filename)+4<_MAX_PATH\x00.txt\x002+strlen(name)+strlen(cprootpath)<_MAX_PATH\x00cp\x00wordtablesize==0 && wordtabletop==0 && wordtable==NULL || wordtablesize>0 && wordtable!=NULL\x00%i %i\x00wordtable!=NULL\x00wordtabletop>0\x00low<=mid && mid<high\x00rb\x00wt\x00!src->fp\x00libpawnc.c\x00pos >= 0 && src->buffer + pos <= src->end\x00src->fp && src->maxlength\x00handle!=NULL\x00cmptag!=NULL\x00sp_symhash.c\x00(*hep)->sym != sym\x00"
