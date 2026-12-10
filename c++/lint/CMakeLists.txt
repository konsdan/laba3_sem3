add_library(ds_lint STATIC lint.cpp)
target_link_libraries(ds_lint
    PRIVATE
    DynamicArray
    SinglyLinkedList
    DoublyLinkedList
    Stack
    Queue
    HashSet
    RBtree
    binIO
)