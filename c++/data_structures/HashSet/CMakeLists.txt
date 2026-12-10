add_library(HashSet INTERFACE)
target_sources(HashSet
    INTERFACE
    FILE_SET heads
    TYPE HEADERS
    FILES HashSet.hpp
)