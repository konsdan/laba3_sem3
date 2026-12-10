add_library(DoublyLinkedList INTERFACE)
target_sources(DoublyLinkedList
    INTERFACE
    FILE_SET heads
    TYPE HEADERS
    FILES DoublyLinkedList.hpp
)