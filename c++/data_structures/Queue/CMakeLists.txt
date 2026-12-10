add_library(Queue INTERFACE)
target_sources(Queue
    INTERFACE
    FILE_SET heads
    TYPE HEADERS
    FILES Queue.hpp
)