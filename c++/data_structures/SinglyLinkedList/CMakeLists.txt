add_library(SinglyLinkedList INTERFACE)
target_sources(SinglyLinkedList
    INTERFACE
    FILE_SET heads
    TYPE HEADERS
    FILES SinglyLinkedList.hpp
)