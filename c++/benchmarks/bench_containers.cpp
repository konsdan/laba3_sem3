#include <benchmark/benchmark.h>

#include <unordered_set>

#include "HashSet.hpp"

static void BM_HashSet_Insert(benchmark::State& state) {
  const auto n = state.range(0);
  for (auto _ : state) {
    HashSet<int> s;
    for (int i = 0; i < n; ++i) s.insert(i);
    benchmark::DoNotOptimize(s);
  }
  state.SetItemsProcessed(state.iterations() * n);
}
BENCHMARK(BM_HashSet_Insert)->Arg(1000)->Arg(10000);

static void BM_HashSet_Contains(benchmark::State& state) {
  const auto n = state.range(0);
  HashSet<int> s;
  for (int i = 0; i < n; ++i) s.insert(i);
  for (auto _ : state) {
    for (int i = 0; i < n; ++i) benchmark::DoNotOptimize(s.contains(i));
  }
  state.SetItemsProcessed(state.iterations() * n);
}
BENCHMARK(BM_HashSet_Contains)->Arg(1000)->Arg(10000);

static void BM_StdUnorderedSet_Insert(benchmark::State& state) {
  const auto n = state.range(0);
  for (auto _ : state) {
    std::unordered_set<int> s;
    for (int i = 0; i < n; ++i) s.insert(i);
    benchmark::DoNotOptimize(s);
  }
  state.SetItemsProcessed(state.iterations() * n);
}
BENCHMARK(BM_StdUnorderedSet_Insert)->Arg(1000)->Arg(10000);

static void BM_HashSet_SerializeBinary(benchmark::State& state) {
  HashSet<int> s;
  for (int i = 0; i < 10000; ++i) s.insert(i);
  for (auto _ : state) {
    auto out = s.serialize_binary();
    benchmark::DoNotOptimize(out);
  }
}
BENCHMARK(BM_HashSet_SerializeBinary);