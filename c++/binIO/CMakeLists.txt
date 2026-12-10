add_library(binIO INTERFACE)
target_sources(binIO
    INTERFACE
    FILE_SET heads
    TYPE HEADERS
    FILES binIO.hpp
)