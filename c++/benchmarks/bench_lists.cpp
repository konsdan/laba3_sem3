#include <benchmark/benchmark.h>

#include "DoublyLinkedList.hpp"
#include "Queue.hpp"
#include "SinglyLinkedList.hpp"
#include "Stack.hpp"

static void BM_SinglyLinkedList_PushBack(benchmark::State& state) {
  const auto n = state.range(0);
  for (auto _ : state) {
    SinglyLinkedList<int> l;
    for (int i = 0; i < n; ++i) l.push_back(i);
    benchmark::DoNotOptimize(l);
  }
  state.SetItemsProcessed(state.iterations() * n);
}
BENCHMARK(BM_SinglyLinkedList_PushBack)->Arg(1000)->Arg(10000);

static void BM_SinglyLinkedList_PushFront(benchmark::State& state) {
  const auto n = state.range(0);
  for (auto _ : state) {
    SinglyLinkedList<int> l;
    for (int i = 0; i < n; ++i) l.push_front(i);
    benchmark::DoNotOptimize(l);
  }
  state.SetItemsProcessed(state.iterations() * n);
}
BENCHMARK(BM_SinglyLinkedList_PushFront)->Arg(1000)->Arg(10000);

static void BM_SinglyLinkedList_Find(benchmark::State& state) {
  const auto n = state.range(0);
  SinglyLinkedList<int> l;
  for (int i = 0; i < n; ++i) l.push_back(i);
  for (auto _ : state) {
    auto idx = l.find(n - 1);  // худший случай
    benchmark::DoNotOptimize(idx);
  }
}
BENCHMARK(BM_SinglyLinkedList_Find)->Arg(1000)->Arg(10000);

static void BM_DoublyLinkedList_IndexMiddle(benchmark::State& state) {
  const auto n = state.range(0);
  DoublyLinkedList<int> l;
  for (int i = 0; i < n; ++i) l.push_back(i);
  for (auto _ : state) {
    auto v = l[n / 2];  // оператор[] умеет ходить с обеих сторон
    benchmark::DoNotOptimize(v);
  }
}
BENCHMARK(BM_DoublyLinkedList_IndexMiddle)->Arg(1000)->Arg(10000);

static void BM_Queue_PushPop(benchmark::State& state) {
  const auto n = state.range(0);
  for (auto _ : state) {
    Queue<int> q;
    for (int i = 0; i < n; ++i) q.push(i);
    for (int i = 0; i < n; ++i) q.pop();
    benchmark::DoNotOptimize(q);
  }
  state.SetItemsProcessed(state.iterations() * n * 2);
}
BENCHMARK(BM_Queue_PushPop)->Arg(1000)->Arg(10000);

static void BM_Stack_PushPop(benchmark::State& state) {
  const auto n = state.range(0);
  for (auto _ : state) {
    Stack<int> s;
    for (int i = 0; i < n; ++i) s.push(i);
    for (int i = 0; i < n; ++i) s.pop();
    benchmark::DoNotOptimize(s);
  }
  state.SetItemsProcessed(state.iterations() * n * 2);
}
BENCHMARK(BM_Stack_PushPop)->Arg(1000)->Arg(10000);

// Сравнение с std-контейнерами — полезно для отчёта
static void BM_StdVector_PushBack(benchmark::State& state) {
  const auto n = state.range(0);
  for (auto _ : state) {
    std::vector<int> v;
    for (int i = 0; i < n; ++i) v.push_back(i);
    benchmark::DoNotOptimize(v);
  }
  state.SetItemsProcessed(state.iterations() * n);
}
BENCHMARK(BM_StdVector_PushBack)->Arg(1000)->Arg(10000);