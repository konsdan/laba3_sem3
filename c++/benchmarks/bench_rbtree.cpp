#include <benchmark/benchmark.h>

#include <random>
#include <set>

#include "RBtree.hpp"

static void BM_RBtree_Insert(benchmark::State& state) {
  const auto n = state.range(0);
  for (auto _ : state) {
    RBtree<int> t;
    for (int i = 0; i < n; ++i) t.insert(i);
    benchmark::DoNotOptimize(t);
  }
  state.SetItemsProcessed(state.iterations() * n);
}
BENCHMARK(BM_RBtree_Insert)->Arg(1000)->Arg(10000);

static void BM_RBtree_InsertRandom(benchmark::State& state) {
  const auto n = state.range(0);
  std::vector<int> keys(static_cast<size_t>(n));
  for (int i = 0; i < n; ++i) keys[i] = i;
  std::mt19937 rng(42);
  std::shuffle(keys.begin(), keys.end(), rng);

  for (auto _ : state) {
    RBtree<int> t;
    for (int k : keys) t.insert(k);
    benchmark::DoNotOptimize(t);
  }
  state.SetItemsProcessed(state.iterations() * n);
}
BENCHMARK(BM_RBtree_InsertRandom)->Arg(1000)->Arg(10000);

static void BM_RBtree_Contains(benchmark::State& state) {
  const auto n = state.range(0);
  RBtree<int> t;
  for (int i = 0; i < n; ++i) t.insert(i);
  for (auto _ : state) {
    for (int i = 0; i < n; ++i) benchmark::DoNotOptimize(t.contains(i));
  }
  state.SetItemsProcessed(state.iterations() * n);
}
BENCHMARK(BM_RBtree_Contains)->Arg(1000)->Arg(10000);

static void BM_RBtree_Remove(benchmark::State& state) {
  const auto n = state.range(0);
  for (auto _ : state) {
    RBtree<int> t;
    for (int i = 0; i < n; ++i) t.insert(i);
    for (int i = 0; i < n; ++i) t.remove(i);
    benchmark::DoNotOptimize(t);
  }
  state.SetItemsProcessed(state.iterations() * n * 2);
}
BENCHMARK(BM_RBtree_Remove)->Arg(1000);

static void BM_StdSet_Insert(benchmark::State& state) {
  const auto n = state.range(0);
  for (auto _ : state) {
    std::set<int> s;
    for (int i = 0; i < n; ++i) s.insert(i);
    benchmark::DoNotOptimize(s);
  }
  state.SetItemsProcessed(state.iterations() * n);
}
BENCHMARK(BM_StdSet_Insert)->Arg(1000)->Arg(10000);