#include <benchmark/benchmark.h>

#include "DynamicArray.hpp"

static void BM_DynamicArray_PushBack(benchmark::State& state) {
  const auto n = state.range(0);
  for (auto _ : state) {
    DynamicArray<int> a;
    a.reserve(static_cast<size_t>(n));
    for (int i = 0; i < n; ++i) a.push_back(i);
    benchmark::DoNotOptimize(a);
  }
  state.SetItemsProcessed(state.iterations() * n);
}
BENCHMARK(BM_DynamicArray_PushBack)->Arg(1000)->Arg(10000)->Arg(100000);

static void BM_DynamicArray_PushBack_NoReserve(benchmark::State& state) {
  const auto n = state.range(0);
  for (auto _ : state) {
    DynamicArray<int> a;
    for (int i = 0; i < n; ++i) a.push_back(i);
    benchmark::DoNotOptimize(a);
  }
  state.SetItemsProcessed(state.iterations() * n);
}
BENCHMARK(BM_DynamicArray_PushBack_NoReserve)->Arg(1000)->Arg(10000);

static void BM_DynamicArray_IndexAccess(benchmark::State& state) {
  const auto n = state.range(0);
  DynamicArray<int> a;
  a.resize(static_cast<size_t>(n));
  for (size_t i = 0; i < static_cast<size_t>(n); ++i)
    a[i] = static_cast<int>(i);

  for (auto _ : state) {
    long long sum = 0;
    for (size_t i = 0; i < a.size(); ++i) sum += a[i];
    benchmark::DoNotOptimize(sum);
  }
  state.SetItemsProcessed(state.iterations() * n);
}
BENCHMARK(BM_DynamicArray_IndexAccess)->Arg(10000)->Arg(1000000);

static void BM_DynamicArray_SerializeBinary(benchmark::State& state) {
  DynamicArray<int> a;
  a.resize(100000);
  for (auto _ : state) {
    auto s = a.serialize_binary();
    benchmark::DoNotOptimize(s);
  }
  state.SetBytesProcessed(state.iterations() * a.size() * sizeof(int));
}
BENCHMARK(BM_DynamicArray_SerializeBinary);

static void BM_DynamicArray_DeserializeBinary(benchmark::State& state) {
  DynamicArray<int> a;
  a.resize(100000);
  auto s = a.serialize_binary();
  for (auto _ : state) {
    auto b = DynamicArray<int>::deserialize_binary(s);
    benchmark::DoNotOptimize(b);
  }
  state.SetBytesProcessed(state.iterations() * a.size() * sizeof(int));
}
BENCHMARK(BM_DynamicArray_DeserializeBinary);