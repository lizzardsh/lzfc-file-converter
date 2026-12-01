cmake_minimum_required(VERSION 3.20)
project(lzfc_shell LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

add_library(lzfc_shell SHARED
    dllmain.cpp
    ExplorerCommand.cpp
    lzfc_shell.def
)

target_compile_definitions(lzfc_shell PRIVATE UNICODE _UNICODE WIN32_LEAN_AND_MEAN NOMINMAX)
target_link_libraries(lzfc_shell PRIVATE ole32 shlwapi shell32 uuid)

if(MSVC)
    set_property(TARGET lzfc_shell PROPERTY MSVC_RUNTIME_LIBRARY "MultiThreaded")
    target_compile_options(lzfc_shell PRIVATE /W4 /O2)
elseif(MINGW)
    target_link_options(lzfc_shell PRIVATE -static -static-libgcc -static-libstdc++)
endif()
