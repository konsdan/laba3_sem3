# 1. Обычная сборка (без линтера)
cmake -S . -B build -DCMAKE_EXPORT_COMPILE_COMMANDS=ON
cmake --build build
ctest --test-dir build

# 2. Покрытие
cmake --build build --target coverage

# 3. Линт
cmake --build build --target lint

# 4. Бенчмарки (отдельная сборка с оптимизацией)
cmake -S . -B build-rel -DCMAKE_BUILD_TYPE=Release
cmake --build build-rel --target ds_benchmarks -j$(nproc)
./build-rel/benchmarks/ds_benchmarks --benchmark_repetitions=5 --benchmark_report_aggregates_only=true