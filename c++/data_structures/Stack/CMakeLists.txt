add_library(Stack INTERFACE)
target_sources(Stack
    INTERFACE
    FILE_SET heads
    TYPE HEADERS
    FILES Stack.hpp
)