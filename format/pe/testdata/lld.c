// tables that MinGW doesn't write

typedef unsigned long long ptr;

__declspec(dllimport) int by_name(void);
__declspec(dllimport) int by_ordinal(void);
__declspec(dllimport) int delayed(void);

// used by the linker for delay loaded functions
void *__delayLoadHelper2(void *descriptor, void **address) { return 0; }

unsigned _tls_index;
static void callback(void *h, unsigned reason, void *reserved) {}
static const ptr callbacks[] = {(ptr)callback, 0};
static const char tls_data[4] = "tls";
struct { ptr start, end, index, callbacks; unsigned zero_fill, characteristics; } const _tls_used = {
    (ptr)tls_data, (ptr)(tls_data + 4), (ptr)&_tls_index, (ptr)callbacks, 0, 0x300000,
};

ptr __security_cookie = 0x2b992ddfa232;
struct {
    unsigned size, timestamp;
    unsigned short major, minor;
    unsigned flags_clear, flags_set, timeout;
    ptr free_block, total_free, lock_prefix, max_allocation, memory_threshold, affinity;
    unsigned heap_flags;
    unsigned short csd, load_flags;
    ptr edit_list, cookie;
} const _load_config_used = {
    .size = 96, .load_flags = 0x800, .cookie = (ptr)&__security_cookie,
};

int entry(void) { return by_name() + by_ordinal() + delayed(); }
