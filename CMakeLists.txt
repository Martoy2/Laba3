cmake_minimum_required(VERSION 4.0)
project(2C_Laba3)

set(CMAKE_CXX_STANDARD 20)
set(CMAKE_EXPORT_COMPILE_COMMANDS ON)

add_library(structures
        structures/container.h
        structures/serialization.h
        structures/serialization.cpp
        structures/array.h
        structures/array.cpp
        structures/node.h
        structures/forward_list.h
        structures/forward_list.cpp
        structures/doubly_list.h
        structures/doubly_list.cpp
        structures/stack.h
        structures/stack.cpp
        structures/queue.h
        structures/queue.cpp
        structures/avl_tree.h
        structures/avl_tree.cpp
        structures/hash_table.h
        structures/hash_set.h
        structures/hash_set.cpp
        structures/binary.h
        structures/binary.cpp)

add_executable(dbms main.cpp
        engine/storage.h
        engine/storage.cpp
        engine/query.h
        engine/query.cpp
        engine/executor.h
        engine/executor.cpp)
target_link_libraries(dbms structures)

set_target_properties(dbms PROPERTIES RUNTIME_OUTPUT_DIRECTORY ${CMAKE_SOURCE_DIR})

# Google Test скачивается в папку сборки
include(FetchContent)
FetchContent_Declare(googletest
        URL https://github.com/google/googletest/archive/refs/tags/v1.17.0.zip)
FetchContent_MakeAvailable(googletest)

add_executable(tests
        tests/test_array.cpp
        tests/test_forward_list.cpp
        tests/test_doubly_list.cpp
        tests/test_stack.cpp
        tests/test_queue.cpp
        tests/test_avl_tree.cpp
        tests/test_hash_table.cpp
        tests/test_hash_set.cpp
        tests/test_serialization.cpp
        tests/test_binary.cpp)
target_link_libraries(tests structures GTest::gtest_main)

# бенчмарки: Google Benchmark тоже скачивается в папку сборки
set(BENCHMARK_ENABLE_TESTING OFF CACHE BOOL "" FORCE)
set(BENCHMARK_ENABLE_GTEST_TESTS OFF CACHE BOOL "" FORCE)
FetchContent_Declare(benchmark
        URL https://github.com/google/benchmark/archive/refs/tags/v1.9.4.zip)
FetchContent_MakeAvailable(benchmark)

add_executable(bench bench/bench.cpp
        structures/binary.h)
target_link_libraries(bench structures benchmark::benchmark_main)

# покрытие: cmake -DCOVERAGE=ON
option(COVERAGE "Coverage" OFF)
if (COVERAGE)
    target_compile_options(structures PUBLIC -fprofile-instr-generate -fcoverage-mapping)
    target_link_options(structures PUBLIC -fprofile-instr-generate)
endif ()

# линтер: выбрать цель lint и нажать Build
find_program(CLANG_TIDY clang-tidy PATHS /opt/homebrew/opt/llvm/bin)
execute_process(COMMAND xcrun --show-sdk-path OUTPUT_VARIABLE MAC_SDK OUTPUT_STRIP_TRAILING_WHITESPACE)
file(GLOB STRUCTURES_SOURCES ${CMAKE_SOURCE_DIR}/structures/*.cpp)
add_custom_target(lint
        COMMAND ${CLANG_TIDY} -p ${CMAKE_BINARY_DIR} --quiet --extra-arg=-isysroot${MAC_SDK} ${STRUCTURES_SOURCES}
        WORKING_DIRECTORY ${CMAKE_SOURCE_DIR})
