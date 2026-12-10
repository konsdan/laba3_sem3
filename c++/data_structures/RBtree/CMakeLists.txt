add_library(RBtree INTERFACE)
target_sources(RBtree
    INTERFACE
    FILE_SET heads
    TYPE HEADERS
    FILES RBtree.hpp
)