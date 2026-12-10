cmake_minimum_required(VERSION 4.2)
project(ds_tests CXX)

set(CMAKE_CXX_STANDARD 23)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_EXPORT_COMPILE_COMMANDS ON)
set(CMAKE_CXX_SCAN_FOR_MODULES OFF)

add_compile_options(--coverage -O0 -g)
add_link_options(--coverage)

find_package(GTest REQUIRED)
enable_testing()

add_subdirectory(data_structures)
add_subdirectory(binIO)
add_subdirectory(tests)
add_subdirectory(benchmarks)
add_subdirectory(lint)

# Coverage (gcovr)
find_program(GCOVR_EXECUTABLE gcovr)

if(GCOVR_EXECUTABLE)
    set(COV_DIR ${CMAKE_BINARY_DIR}/coverage)
    set(COV_XML ${COV_DIR}/coverage.xml)
    set(COV_HTML ${COV_DIR}/html)

    add_custom_target(coverage
        #Создаем директорию
        COMMAND ${CMAKE_COMMAND} -E make_directory ${COV_DIR}
        
        # Запускаем тесты (gcovr сам соберет данные .gcda во время выполнения)
        COMMAND ${CMAKE_CTEST_COMMAND} --output-on-failure --test-dir ${CMAKE_BINARY_DIR}
        
        # Генерируем HTML отчет
        COMMAND ${GCOVR_EXECUTABLE} 
                --root ${CMAKE_SOURCE_DIR}
                --html-details 
                --output ${COV_HTML}/index.html
                --exclude-directories '.*gtest.*'
                --exclude-directories '.*tests/.*'
                --exclude-directories '.*build.*'
                --exclude-directories '.*benchmarks/.*'
                --exclude-directories '.*lint/.*'
                --exclude ".*benchmarks/.*"
                --exclude ".*lint/.*"   
                --exclude-directories '/usr/.*'
                --gcov-ignore-parse-errors=suspicious_hits.warn
                --print-summary
        
        WORKING_DIRECTORY ${CMAKE_BINARY_DIR}
        COMMENT "Generating HTML coverage report with gcovr -> ${COV_HTML}/index.html"
        VERBATIM
    )
else()
    message(STATUS "gcovr not found - target 'coverage' disabled")
endif()

# set(CMAKE_PROGRAM_PATH )
find_program(RUN_CLANG_TIDY run-clang-tidy)
find_program(CLANG_TIDY_EXECUTABLE clang-tidy)
add_custom_target(lint
    COMMAND ${RUN_CLANG_TIDY}
        -clang-tidy-binary ${CLANG_TIDY_EXECUTABLE}
        -p ${CMAKE_SOURCE_DIR}/build
        # -header-filter="${CMAKE_SOURCE_DIR}/.*"
        "lint"
    WORKING_DIRECTORY ${CMAKE_SOURCE_DIR}
    COMMENT "Running clang-tidy"
    VERBATIM
)