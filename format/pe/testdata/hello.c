// small program without a C runtime so that the files stay small
#include <windows.h>

#ifdef DLL

__declspec(dllexport) int answer(void) { return 42; }

BOOL WINAPI DllMain(HINSTANCE h, DWORD reason, LPVOID reserved) { return TRUE; }

#else

__declspec(dllimport) int answer(void);

static const char msg[] = "hello\n";

void entry(void) {
    DWORD n;
    WriteFile(GetStdHandle(STD_OUTPUT_HANDLE), msg, sizeof(msg) - 1, &n, NULL);
    MessageBoxA(NULL, msg, msg, MB_OK);
    ExitProcess(answer());
}

#endif
