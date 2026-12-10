find_package(benchmark REQUIRED)

add_executable(ds_benchmarks
    bench_dynamic_array.cpp
    bench_lists.cpp
    bench_containers.cpp
    bench_rbtree.cpp
)

target_link_libraries(ds_benchmarks PRIVATE
    benchmark::benchmark
    benchmark::benchmark_main
    DynamicArray
    SinglyLinkedList
    DoublyLinkedList
    Stack
    Queue
    HashSet
    RBtree
    binIO
)

# для бенчмарка собираем с максимальной оптимизацией
# переопределение флагов только для этого таргета
target_compile_options(ds_benchmarks PRIVATE
    -O3 -DNDEBUG -fno-omit-frame-pointer -g
)