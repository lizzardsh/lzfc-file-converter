#pragma once

#include <windows.h>
#include <shobjidl.h>
#include <atomic>
#include <string>
#include <vector>

// {7D4B9E2A-3C1F-4B8A-9E6D-2A7F5C1B8E40}
inline constexpr GUID CLSID_LzfcExplorerCommand = {
    0x7d4b9e2a, 0x3c1f, 0x4b8a, {0x9e, 0x6d, 0x2a, 0x7f, 0x5c, 0x1b, 0x8e, 0x40}
};

extern HMODULE g_hModule;
extern std::atomic<long> g_dllRefCount;

enum class FileCategory {
    None,
    Image,
    Docs,
};

struct TargetSpec {
    const wchar_t* label;
    const wchar_t* format;
    FileCategory category;
    GUID canonicalGuid;
};

class LzfcTargetCommand final : public IExplorerCommand {
public:
    explicit LzfcTargetCommand(const TargetSpec& spec);
    ~LzfcTargetCommand();

    // IUnknown
    IFACEMETHODIMP QueryInterface(REFIID riid, void** ppv) override;
    IFACEMETHODIMP_(ULONG) AddRef() override;
    IFACEMETHODIMP_(ULONG) Release() override;

    // IExplorerCommand
    IFACEMETHODIMP GetTitle(IShellItemArray* psiItemArray, LPWSTR* ppszName) override;
    IFACEMETHODIMP GetIcon(IShellItemArray* psiItemArray, LPWSTR* ppszIcon) override;
    IFACEMETHODIMP GetToolTip(IShellItemArray* psiItemArray, LPWSTR* ppszInfotip) override;
    IFACEMETHODIMP GetCanonicalName(GUID* pguidCommandName) override;
    IFACEMETHODIMP GetState(IShellItemArray* psiItemArray, BOOL fOkToBeSlow, EXPCMDSTATE* pCmdState) override;
    IFACEMETHODIMP Invoke(IShellItemArray* psiItemArray, IBindCtx* pbc) override;
    IFACEMETHODIMP GetFlags(EXPCMDFLAGS* pFlags) override;
    IFACEMETHODIMP EnumSubCommands(IEnumExplorerCommand** ppEnum) override;

private:
    std::atomic<long> m_refCount{1};
    TargetSpec m_spec;
};

class LzfcEnumExplorerCommand final : public IEnumExplorerCommand {
public:
    LzfcEnumExplorerCommand();
    ~LzfcEnumExplorerCommand();

    // IUnknown
    IFACEMETHODIMP QueryInterface(REFIID riid, void** ppv) override;
    IFACEMETHODIMP_(ULONG) AddRef() override;
    IFACEMETHODIMP_(ULONG) Release() override;

    // IEnumExplorerCommand
    IFACEMETHODIMP Next(ULONG celt, IExplorerCommand** pUICommand, ULONG* pceltFetched) override;
    IFACEMETHODIMP Skip(ULONG celt) override;
    IFACEMETHODIMP Reset() override;
    IFACEMETHODIMP Clone(IEnumExplorerCommand** ppenum) override;

private:
    std::atomic<long> m_refCount{1};
    size_t m_index{0};
    std::vector<IExplorerCommand*> m_commands;
};

class LzfcRootCommand final : public IExplorerCommand, public IObjectWithSite {
public:
    LzfcRootCommand();
    ~LzfcRootCommand();

    // IUnknown
    IFACEMETHODIMP QueryInterface(REFIID riid, void** ppv) override;
    IFACEMETHODIMP_(ULONG) AddRef() override;
    IFACEMETHODIMP_(ULONG) Release() override;

    // IExplorerCommand
    IFACEMETHODIMP GetTitle(IShellItemArray* psiItemArray, LPWSTR* ppszName) override;
    IFACEMETHODIMP GetIcon(IShellItemArray* psiItemArray, LPWSTR* ppszIcon) override;
    IFACEMETHODIMP GetToolTip(IShellItemArray* psiItemArray, LPWSTR* ppszInfotip) override;
    IFACEMETHODIMP GetCanonicalName(GUID* pguidCommandName) override;
    IFACEMETHODIMP GetState(IShellItemArray* psiItemArray, BOOL fOkToBeSlow, EXPCMDSTATE* pCmdState) override;
    IFACEMETHODIMP Invoke(IShellItemArray* psiItemArray, IBindCtx* pbc) override;
    IFACEMETHODIMP GetFlags(EXPCMDFLAGS* pFlags) override;
    IFACEMETHODIMP EnumSubCommands(IEnumExplorerCommand** ppEnum) override;

    // IObjectWithSite
    IFACEMETHODIMP SetSite(IUnknown* pUnkSite) override;
    IFACEMETHODIMP GetSite(REFIID riid, void** ppvSite) override;

private:
    std::atomic<long> m_refCount{1};
    IUnknown* m_site{nullptr};
};

class LzfcClassFactory final : public IClassFactory {
public:
    LzfcClassFactory();
    ~LzfcClassFactory();

    // IUnknown
    IFACEMETHODIMP QueryInterface(REFIID riid, void** ppv) override;
    IFACEMETHODIMP_(ULONG) AddRef() override;
    IFACEMETHODIMP_(ULONG) Release() override;

    // IClassFactory
    IFACEMETHODIMP CreateInstance(IUnknown* pUnkOuter, REFIID riid, void** ppv) override;
    IFACEMETHODIMP LockServer(BOOL fLock) override;

private:
    std::atomic<long> m_refCount{1};
};
