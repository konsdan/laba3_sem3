find_package(GTest REQUIRED)

add_executable(tests
    test_DynamicArray.cpp
    test_SinglyLinkedList.cpp
    test_DoublyLinkedList.cpp
    test_Stack_Queue.cpp
    test_HashSet.cpp
    test_RBtree.cpp
    test_binIO.cpp
)

target_link_libraries(tests PRIVATE
    GTest::gtest GTest::gtest_main pthread
    DynamicArray
    SinglyLinkedList
    DoublyLinkedList
    Stack
    Queue
    HashSet
    RBtree
    binIO
)

add_test(NAME all COMMAND tests)