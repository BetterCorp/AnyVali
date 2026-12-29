cmake_minimum_required(VERSION 3.14)
project(anyvali-cpp VERSION 0.0.1 LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 17)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)

# Respect a parent project's target or an installed compatible package.
if(NOT TARGET nlohmann_json::nlohmann_json)
    find_package(nlohmann_json 3.11.3 CONFIG QUIET)
endif()
if(NOT TARGET nlohmann_json::nlohmann_json)
    include(FetchContent)
    FetchContent_Declare(
        json
        GIT_REPOSITORY https://github.com/nlohmann/json.git
        GIT_TAG        v3.11.3
        GIT_SHALLOW    TRUE
    )
    FetchContent_MakeAvailable(json)
endif()

# Header-only library
add_library(anyvali INTERFACE)
target_include_directories(anyvali INTERFACE
    $<BUILD_INTERFACE:${CMAKE_CURRENT_SOURCE_DIR}/include>
    $<INSTALL_INTERFACE:include>
)
target_link_libraries(anyvali INTERFACE nlohmann_json::nlohmann_json)

# Optional: compile a translation unit for any non-inline implementations
add_library(anyvali_impl STATIC src/anyvali.cpp)
target_link_libraries(anyvali_impl PUBLIC anyvali)

# Tests
option(ANYVALI_BUILD_TESTS "Build tests" ON)
if(ANYVALI_BUILD_TESTS)
    enable_testing()
    get_target_property(consumer_links anyvali INTERFACE_LINK_LIBRARIES)
    if(NOT consumer_links STREQUAL "nlohmann_json::nlohmann_json")
        message(FATAL_ERROR "Review changes to AnyVali consumer dependencies: ${consumer_links}")
    endif()

    add_executable(anyvali_tests
        tests/main.cpp
        tests/test_schemas.cpp
        tests/test_coercion.cpp
        tests/test_format.cpp
        tests/test_interchange.cpp
        tests/test_conformance.cpp
        tests/test_defaults.cpp
        tests/test_sensitive.cpp
        tests/test_reference_depth.cpp
    )
    target_link_libraries(anyvali_tests PRIVATE anyvali)

    # Pass the path to the spec corpus for conformance tests
    target_compile_definitions(anyvali_tests PRIVATE
        ANYVALI_CORPUS_DIR="${CMAKE_CURRENT_SOURCE_DIR}/../../spec/corpus"
    )

    add_test(NAME anyvali_tests COMMAND anyvali_tests)

    # Exercise this change's import regressions without adding the unrelated
    # pre-existing security suite to the CI baseline.
    add_test(NAME anyvali_document_extension_tests COMMAND anyvali_tests
        "import: document extension criticality fails closed")
    add_test(NAME anyvali_nested_extension_tests COMMAND anyvali_tests
        "import: nested semantic extension fails closed")
endif()
