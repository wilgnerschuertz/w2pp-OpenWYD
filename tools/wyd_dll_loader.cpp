#include <windows.h>
#include <cstdlib>
#include <cstring>
#include <iostream>
int main(int argc, char** argv) {
    if (argc != 3) return 2;
    DWORD pid = static_cast<DWORD>(strtoul(argv[1], nullptr, 10));
    HANDLE process = OpenProcess(PROCESS_CREATE_THREAD | PROCESS_QUERY_INFORMATION | PROCESS_VM_OPERATION | PROCESS_VM_WRITE | PROCESS_VM_READ, FALSE, pid);
    if (!process) { std::cerr << "OpenProcess=" << GetLastError() << "\n"; return 3; }
    int wideLen = MultiByteToWideChar(CP_UTF8, 0, argv[2], -1, nullptr, 0);
    SIZE_T bytes = wideLen * sizeof(wchar_t);
    void* remote = VirtualAllocEx(process, nullptr, bytes, MEM_COMMIT | MEM_RESERVE, PAGE_READWRITE);
    if (!remote) { std::cerr << "VirtualAllocEx=" << GetLastError() << "\n"; return 4; }
    wchar_t* buffer = new wchar_t[wideLen];
    MultiByteToWideChar(CP_UTF8, 0, argv[2], -1, buffer, wideLen);
    if (!WriteProcessMemory(process, remote, buffer, bytes, nullptr)) { std::cerr << "WriteProcessMemory=" << GetLastError() << "\n"; return 5; }
    auto load = reinterpret_cast<LPTHREAD_START_ROUTINE>(GetProcAddress(GetModuleHandleW(L"kernel32.dll"), "LoadLibraryW"));
    HANDLE thread = CreateRemoteThread(process, nullptr, 0, load, remote, 0, nullptr);
    if (!thread) { std::cerr << "CreateRemoteThread=" << GetLastError() << "\n"; return 6; }
    WaitForSingleObject(thread, 10000);
    DWORD code = 0; GetExitCodeThread(thread, &code);
    std::cout << "LoadLibraryW result=0x" << std::hex << code << "\n";
    if (!code) std::cerr << "LoadLibraryW failed; remote GetLastError unavailable\n";
    VirtualFreeEx(process, remote, 0, MEM_RELEASE); CloseHandle(thread); CloseHandle(process); delete[] buffer;
    return code ? 0 : 7;
}