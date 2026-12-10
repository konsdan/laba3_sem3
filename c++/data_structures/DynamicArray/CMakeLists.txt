add_library(DynamicArray INTERFACE)
target_sources(DynamicArray
    INTERFACE
    FILE_SET heads
    TYPE HEADERS
    FILES DynamicArray.hpp
)