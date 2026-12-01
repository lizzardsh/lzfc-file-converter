#include "ExplorerCommand.h"

#include <shlwapi.h>
#include <algorithm>
#include <cwctype>
#include <iterator>
#include <new>

namespace {

const TargetSpec kTargets[] = {
    {L"PNG",  L"png",  FileCategory::Image, {0x7d4b9e2a, 0x3c1f, 0x4b8a, {0x9e, 0x6d, 0x2a, 0x7f, 0x5c, 0x1b, 0x8e, 0x41}}},
    {L"JPG",  L"jpg",  FileCategory::Image, {0x7d4b9e2a, 0x3c1f, 0x4b8a, {0x9e, 0x6d, 0x2a, 0x7f, 0x5c, 0x1b, 0x8e, 0x42}}},
    {L"SVG",  L"svg",  FileCategory::Image, {0x7d4b9e2a, 0x3c1f, 0x4b8a, {0x9e, 0x6d, 0x2a, 0x7f, 0x5c, 0x1b, 0x8e, 0x43}}},
    {L"TXT",  L"txt",  FileCategory::Docs,  {0x7d4b9e2a, 0x3c1f, 0x4b8a, {0x9e, 0x6d, 0x2a, 0x7f, 0x5c, 0x1b, 0x8e, 0x44}}},
    {L"PDF",  L"pdf",  FileCategory::Docs,  {0x7d4b9e2a, 0x3c1f, 0x4b8a, {0x9e, 0x6d, 0x2a, 0x7f, 0x5c, 0x1b, 0x8e, 0x45}}},
    {L"DOCX", L"docx", FileCategory::Docs,  {0x7d4b9e2a, 0x3c1f, 0x4b8a, {0x9e, 0x6d, 0x2a, 0x7f, 0x5c, 0x1b, 0x8e, 0x46}}},
};

std::wstring ToLower(std::wstring s) {
    std::transform(s.begin(), s.end(), s.begin(), [](wchar_t ch) {
        return static_cast<wchar_t>(std::towlower(ch));
    });
    return s;
}

std::wstring NormalizeExtension(const std::wstring& path) {
    PCWSTR ext = PathFindExtensionW(path.c_str());
    if (!ext || *ext != L'.') {
        return L"";
    }
    std::wstring norm = ToLower(ext + 1);
    if (norm == L"jpeg") {
        return L"jpg";
    }
    return norm;
}

FileCategory CategoryOf(const std::wstring& fmt) {
    if (fmt == L"png" || fmt == L"jpg" || fmt == L"svg") {
        return FileCategory::Image;
    }
    if (fmt == L"txt" || fmt == L"pdf" || fmt == L"docx") {
        return FileCategory::Docs;
    }
    return FileCategory::None;
}

std::wstring GetModuleDirectory() {
    wchar_t buf[MAX_PATH] = {};
    DWORD len = GetModuleFileNameW(g_hModule, buf, MAX_PATH);
    if (len == 0 || len >= MAX_PATH) {
        return L"";
    }
    PathRemoveFileSpecW(buf);
    return std::wstring(buf);
}

bool CollectSelectedPaths(IShellItemArray* psiItemArray, std::vector<std::wstring>& outPaths) {
    if (!psiItemArray) {
        return false;
    }
    DWORD count = 0;
    if (FAILED(psiItemArray->GetCount(&count)) || count == 0) {
        return false;
    }
    outPaths.reserve(count);
    for (DWORD i = 0; i < count; ++i) {
        IShellItem* item = nullptr;
        if (FAILED(psiItemArray->GetItemAt(i, &item)) || !item) {
            return false;
        }
        SFGAOF attrs = 0;
        bool isFolder = SUCCEEDED(item->GetAttributes(SFGAO_FOLDER | SFGAO_STREAM, &attrs)) &&
                        ((attrs & SFGAO_FOLDER) != 0) && ((attrs & SFGAO_STREAM) == 0);
        PWSTR rawPath = nullptr;
        HRESULT hr = item->GetDisplayName(SIGDN_FILESYSPATH, &rawPath);
        item->Release();

        if (isFolder || FAILED(hr) || !rawPath) {
            if (rawPath) {
                CoTaskMemFree(rawPath);
            }
            return false;
        }
        outPaths.emplace_back(rawPath);
        CoTaskMemFree(rawPath);
    }
    return true;
}

bool IsTargetValidForSelection(IShellItemArray* psiItemArray, const TargetSpec& target) {
    std::vector<std::wstring> paths;
    if (!CollectSelectedPaths(psiItemArray, paths)) {
        return false;
    }
    for (const auto& p : paths) {
        std::wstring fmt = NormalizeExtension(p);
        if (CategoryOf(fmt) != target.category || fmt == target.format) {
            return false;
        }
    }
    return true;
}

bool HasAnyValidTarget(IShellItemArray* psiItemArray) {
    std::vector<std::wstring> paths;
    if (!CollectSelectedPaths(psiItemArray, paths)) {
        return false;
    }
    for (const auto& spec : kTargets) {
        bool validAll = true;
        for (const auto& p : paths) {
            std::wstring fmt = NormalizeExtension(p);
            if (CategoryOf(fmt) != spec.category || fmt == spec.format) {
                validAll = false;
                break;
            }
        }
        if (validAll) {
            return true;
        }
    }
    return false;
}

std::wstring QuoteArg(const std::wstring& arg) {
    std::wstring q = L"\"";
    size_t backslashes = 0;
    for (wchar_t ch : arg) {
        if (ch == L'\\') {
            ++backslashes;
        } else if (ch == L'"') {
            q.append(backslashes * 2 + 1, L'\\');
            q.push_back(L'"');
            backslashes = 0;
        } else {
            q.append(backslashes, L'\\');
            q.push_back(ch);
            backslashes = 0;
        }
    }
    q.append(backslashes * 2, L'\\');
    q.push_back(L'"');
    return q;
}

HRESULT LaunchConverterBatch(const std::wstring& exePath, const std::wstring& format, const std::vector<std::wstring>& paths) {
    const size_t kMaxCmdChars = 16000;
    size_t i = 0;
    while (i < paths.size()) {
        std::wstring cmd = QuoteArg(exePath) + L" convert --to " + format;
        size_t batchCount = 0;
        while (i < paths.size()) {
            std::wstring nextArg = L" " + QuoteArg(paths[i]);
            if (batchCount > 0 && cmd.size() + nextArg.size() > kMaxCmdChars) {
                break;
            }
            cmd += nextArg;
            ++batchCount;
            ++i;
        }

        STARTUPINFOW si = {};
        si.cb = sizeof(si);
        si.dwFlags = STARTF_USESHOWWINDOW;
        si.wShowWindow = SW_HIDE;
        PROCESS_INFORMATION pi = {};

        std::vector<wchar_t> mutableCmd(cmd.begin(), cmd.end());
        mutableCmd.push_back(L'\0');

        BOOL ok = CreateProcessW(
            exePath.c_str(),
            mutableCmd.data(),
            nullptr,
            nullptr,
            FALSE,
            CREATE_NO_WINDOW | DETACHED_PROCESS,
            nullptr,
            nullptr,
            &si,
            &pi
        );
        if (!ok) {
            return HRESULT_FROM_WIN32(GetLastError());
        }
        CloseHandle(pi.hThread);
        CloseHandle(pi.hProcess);
    }
    return S_OK;
}

}  // namespace

// ============================================================================
// LzfcTargetCommand
// ============================================================================

LzfcTargetCommand::LzfcTargetCommand(const TargetSpec& spec) : m_spec(spec) {
    g_dllRefCount.fetch_add(1, std::memory_order_relaxed);
}

LzfcTargetCommand::~LzfcTargetCommand() {
    g_dllRefCount.fetch_sub(1, std::memory_order_relaxed);
}

IFACEMETHODIMP LzfcTargetCommand::QueryInterface(REFIID riid, void** ppv) {
    if (!ppv) return E_POINTER;
    *ppv = nullptr;
    if (riid == IID_IUnknown || riid == IID_IExplorerCommand) {
        *ppv = static_cast<IExplorerCommand*>(this);
        AddRef();
        return S_OK;
    }
    return E_NOINTERFACE;
}

IFACEMETHODIMP_(ULONG) LzfcTargetCommand::AddRef() {
    return static_cast<ULONG>(m_refCount.fetch_add(1, std::memory_order_relaxed) + 1);
}

IFACEMETHODIMP_(ULONG) LzfcTargetCommand::Release() {
    long count = m_refCount.fetch_sub(1, std::memory_order_acq_rel) - 1;
    if (count == 0) {
        delete this;
    }
    return static_cast<ULONG>(count);
}

IFACEMETHODIMP LzfcTargetCommand::GetTitle(IShellItemArray*, LPWSTR* ppszName) {
    if (!ppszName) return E_POINTER;
    return SHStrDupW(m_spec.label, ppszName);
}

IFACEMETHODIMP LzfcTargetCommand::GetIcon(IShellItemArray*, LPWSTR* ppszIcon) {
    if (ppszIcon) *ppszIcon = nullptr;
    return E_NOTIMPL;
}

IFACEMETHODIMP LzfcTargetCommand::GetToolTip(IShellItemArray*, LPWSTR* ppszInfotip) {
    if (ppszInfotip) *ppszInfotip = nullptr;
    return E_NOTIMPL;
}

IFACEMETHODIMP LzfcTargetCommand::GetCanonicalName(GUID* pguidCommandName) {
    if (!pguidCommandName) return E_POINTER;
    *pguidCommandName = m_spec.canonicalGuid;
    return S_OK;
}

IFACEMETHODIMP LzfcTargetCommand::GetState(IShellItemArray* psiItemArray, BOOL, EXPCMDSTATE* pCmdState) {
    if (!pCmdState) return E_POINTER;
    *pCmdState = IsTargetValidForSelection(psiItemArray, m_spec) ? ECS_ENABLED : ECS_HIDDEN;
    return S_OK;
}

IFACEMETHODIMP LzfcTargetCommand::Invoke(IShellItemArray* psiItemArray, IBindCtx*) {
    std::vector<std::wstring> paths;
    if (!CollectSelectedPaths(psiItemArray, paths)) {
        return E_INVALIDARG;
    }
    std::wstring dir = GetModuleDirectory();
    if (dir.empty()) {
        return E_FAIL;
    }
    std::wstring exePath = dir + L"\\lzfc.exe";
    return LaunchConverterBatch(exePath, m_spec.format, paths);
}

IFACEMETHODIMP LzfcTargetCommand::GetFlags(EXPCMDFLAGS* pFlags) {
    if (!pFlags) return E_POINTER;
    *pFlags = ECF_DEFAULT;
    return S_OK;
}

IFACEMETHODIMP LzfcTargetCommand::EnumSubCommands(IEnumExplorerCommand** ppEnum) {
    if (ppEnum) *ppEnum = nullptr;
    return E_NOTIMPL;
}

// ============================================================================
// LzfcEnumExplorerCommand
// ============================================================================

LzfcEnumExplorerCommand::LzfcEnumExplorerCommand() {
    g_dllRefCount.fetch_add(1, std::memory_order_relaxed);
    m_commands.reserve(std::size(kTargets));
    for (const auto& spec : kTargets) {
        auto* cmd = new (std::nothrow) LzfcTargetCommand(spec);
        if (cmd) {
            m_commands.push_back(cmd);
        }
    }
}

LzfcEnumExplorerCommand::~LzfcEnumExplorerCommand() {
    for (IExplorerCommand* cmd : m_commands) {
        if (cmd) cmd->Release();
    }
    g_dllRefCount.fetch_sub(1, std::memory_order_relaxed);
}

IFACEMETHODIMP LzfcEnumExplorerCommand::QueryInterface(REFIID riid, void** ppv) {
    if (!ppv) return E_POINTER;
    *ppv = nullptr;
    if (riid == IID_IUnknown || riid == IID_IEnumExplorerCommand) {
        *ppv = static_cast<IEnumExplorerCommand*>(this);
        AddRef();
        return S_OK;
    }
    return E_NOINTERFACE;
}

IFACEMETHODIMP_(ULONG) LzfcEnumExplorerCommand::AddRef() {
    return static_cast<ULONG>(m_refCount.fetch_add(1, std::memory_order_relaxed) + 1);
}

IFACEMETHODIMP_(ULONG) LzfcEnumExplorerCommand::Release() {
    long count = m_refCount.fetch_sub(1, std::memory_order_acq_rel) - 1;
    if (count == 0) {
        delete this;
    }
    return static_cast<ULONG>(count);
}

IFACEMETHODIMP LzfcEnumExplorerCommand::Next(ULONG celt, IExplorerCommand** pUICommand, ULONG* pceltFetched) {
    if (pceltFetched) *pceltFetched = 0;
    if (celt == 0) return E_INVALIDARG;
    if (!pUICommand) return E_POINTER;

    ULONG fetched = 0;
    while (m_index < m_commands.size() && fetched < celt) {
        pUICommand[fetched] = m_commands[m_index];
        pUICommand[fetched]->AddRef();
        ++m_index;
        ++fetched;
    }
    if (pceltFetched) *pceltFetched = fetched;
    return (fetched == celt) ? S_OK : S_FALSE;
}

IFACEMETHODIMP LzfcEnumExplorerCommand::Skip(ULONG celt) {
    size_t next = m_index + celt;
    if (next > m_commands.size()) {
        m_index = m_commands.size();
        return S_FALSE;
    }
    m_index = next;
    return S_OK;
}

IFACEMETHODIMP LzfcEnumExplorerCommand::Reset() {
    m_index = 0;
    return S_OK;
}

IFACEMETHODIMP LzfcEnumExplorerCommand::Clone(IEnumExplorerCommand** ppenum) {
    if (!ppenum) return E_POINTER;
    *ppenum = nullptr;
    auto* clone = new (std::nothrow) LzfcEnumExplorerCommand();
    if (!clone) return E_OUTOFMEMORY;
    clone->m_index = m_index;
    *ppenum = clone;
    return S_OK;
}

// ============================================================================
// LzfcRootCommand
// ============================================================================

LzfcRootCommand::LzfcRootCommand() {
    g_dllRefCount.fetch_add(1, std::memory_order_relaxed);
}

LzfcRootCommand::~LzfcRootCommand() {
    if (m_site) {
        m_site->Release();
        m_site = nullptr;
    }
    g_dllRefCount.fetch_sub(1, std::memory_order_relaxed);
}

IFACEMETHODIMP LzfcRootCommand::QueryInterface(REFIID riid, void** ppv) {
    if (!ppv) return E_POINTER;
    *ppv = nullptr;
    if (riid == IID_IUnknown || riid == IID_IExplorerCommand) {
        *ppv = static_cast<IExplorerCommand*>(this);
    } else if (riid == IID_IObjectWithSite) {
        *ppv = static_cast<IObjectWithSite*>(this);
    } else {
        return E_NOINTERFACE;
    }
    AddRef();
    return S_OK;
}

IFACEMETHODIMP_(ULONG) LzfcRootCommand::AddRef() {
    return static_cast<ULONG>(m_refCount.fetch_add(1, std::memory_order_relaxed) + 1);
}

IFACEMETHODIMP_(ULONG) LzfcRootCommand::Release() {
    long count = m_refCount.fetch_sub(1, std::memory_order_acq_rel) - 1;
    if (count == 0) {
        delete this;
    }
    return static_cast<ULONG>(count);
}

IFACEMETHODIMP LzfcRootCommand::GetTitle(IShellItemArray*, LPWSTR* ppszName) {
    if (!ppszName) return E_POINTER;
    return SHStrDupW(L"File Convert", ppszName);
}

IFACEMETHODIMP LzfcRootCommand::GetIcon(IShellItemArray*, LPWSTR* ppszIcon) {
    if (!ppszIcon) return E_POINTER;
    *ppszIcon = nullptr;
    std::wstring dir = GetModuleDirectory();
    if (!dir.empty()) {
        std::wstring icoPath = dir + L"\\lzfc.ico";
        if (GetFileAttributesW(icoPath.c_str()) != INVALID_FILE_ATTRIBUTES) {
            std::wstring iconLoc = icoPath + L",0";
            return SHStrDupW(iconLoc.c_str(), ppszIcon);
        }
    }
    return E_NOTIMPL;
}

IFACEMETHODIMP LzfcRootCommand::GetToolTip(IShellItemArray*, LPWSTR* ppszInfotip) {
    if (ppszInfotip) *ppszInfotip = nullptr;
    return E_NOTIMPL;
}

IFACEMETHODIMP LzfcRootCommand::GetCanonicalName(GUID* pguidCommandName) {
    if (!pguidCommandName) return E_POINTER;
    *pguidCommandName = CLSID_LzfcExplorerCommand;
    return S_OK;
}

IFACEMETHODIMP LzfcRootCommand::GetState(IShellItemArray* psiItemArray, BOOL, EXPCMDSTATE* pCmdState) {
    if (!pCmdState) return E_POINTER;
    *pCmdState = HasAnyValidTarget(psiItemArray) ? ECS_ENABLED : ECS_HIDDEN;
    return S_OK;
}

IFACEMETHODIMP LzfcRootCommand::Invoke(IShellItemArray*, IBindCtx*) {
    return S_OK;
}

IFACEMETHODIMP LzfcRootCommand::GetFlags(EXPCMDFLAGS* pFlags) {
    if (!pFlags) return E_POINTER;
    *pFlags = ECF_HASSUBCOMMANDS;
    return S_OK;
}

IFACEMETHODIMP LzfcRootCommand::EnumSubCommands(IEnumExplorerCommand** ppEnum) {
    if (!ppEnum) return E_POINTER;
    *ppEnum = nullptr;
    auto* enumCmds = new (std::nothrow) LzfcEnumExplorerCommand();
    if (!enumCmds) return E_OUTOFMEMORY;
    *ppEnum = enumCmds;
    return S_OK;
}

IFACEMETHODIMP LzfcRootCommand::SetSite(IUnknown* pUnkSite) {
    if (m_site) {
        m_site->Release();
        m_site = nullptr;
    }
    if (pUnkSite) {
        m_site = pUnkSite;
        m_site->AddRef();
    }
    return S_OK;
}

IFACEMETHODIMP LzfcRootCommand::GetSite(REFIID riid, void** ppvSite) {
    if (!ppvSite) return E_POINTER;
    *ppvSite = nullptr;
    if (!m_site) return E_FAIL;
    return m_site->QueryInterface(riid, ppvSite);
}

// ============================================================================
// LzfcClassFactory
// ============================================================================

LzfcClassFactory::LzfcClassFactory() {
    g_dllRefCount.fetch_add(1, std::memory_order_relaxed);
}

LzfcClassFactory::~LzfcClassFactory() {
    g_dllRefCount.fetch_sub(1, std::memory_order_relaxed);
}

IFACEMETHODIMP LzfcClassFactory::QueryInterface(REFIID riid, void** ppv) {
    if (!ppv) return E_POINTER;
    *ppv = nullptr;
    if (riid == IID_IUnknown || riid == IID_IClassFactory) {
        *ppv = static_cast<IClassFactory*>(this);
        AddRef();
        return S_OK;
    }
    return E_NOINTERFACE;
}

IFACEMETHODIMP_(ULONG) LzfcClassFactory::AddRef() {
    return static_cast<ULONG>(m_refCount.fetch_add(1, std::memory_order_relaxed) + 1);
}

IFACEMETHODIMP_(ULONG) LzfcClassFactory::Release() {
    long count = m_refCount.fetch_sub(1, std::memory_order_acq_rel) - 1;
    if (count == 0) {
        delete this;
    }
    return static_cast<ULONG>(count);
}

IFACEMETHODIMP LzfcClassFactory::CreateInstance(IUnknown* pUnkOuter, REFIID riid, void** ppv) {
    if (!ppv) return E_POINTER;
    *ppv = nullptr;
    if (pUnkOuter != nullptr) {
        return CLASS_E_NOAGGREGATION;
    }
    auto* cmd = new (std::nothrow) LzfcRootCommand();
    if (!cmd) {
        return E_OUTOFMEMORY;
    }
    HRESULT hr = cmd->QueryInterface(riid, ppv);
    cmd->Release();
    return hr;
}

IFACEMETHODIMP LzfcClassFactory::LockServer(BOOL fLock) {
    if (fLock) {
        g_dllRefCount.fetch_add(1, std::memory_order_relaxed);
    } else {
        g_dllRefCount.fetch_sub(1, std::memory_order_relaxed);
    }
    return S_OK;
}
