#include <gtest/gtest.h>

#include <string>

#include "DynamicArray.hpp"

namespace {
struct Throwing {
  static int alive;
  int v;
  Throwing(int x = 0) : v(x) { ++alive; }
  Throwing(const Throwing& o) : v(o.v) {
    if (v == 7) throw std::runtime_error("x");
    ++alive;
  }
  Throwing(Throwing&& o) noexcept : v(o.v) { ++alive; }
  Throwing& operator=(const Throwing&) = default;
  ~Throwing() { --alive; }
};
int Throwing::alive = 0;
}  // namespace

TEST(DynamicArray, ExceptionSafetyResize) {
  Throwing::alive = 0;
  {
    DynamicArray<Throwing> a;
    a.emplace_back(1);
    a.emplace_back(7);
    EXPECT_GE(a.size(), 1u);
  }
  EXPECT_EQ(Throwing::alive, 0);
}

TEST(DynamicArray, DefaultEmpty) {
  DynamicArray<int> a;
  EXPECT_TRUE(a.empty());
  EXPECT_EQ(a.size(), 0u);
  EXPECT_EQ(a.capacity(), 0u);
}

TEST(DynamicArray, CapacityCtor) {
  DynamicArray<int> a(10);
  EXPECT_EQ(a.capacity(), 10u);
  EXPECT_EQ(a.size(), 0u);
  DynamicArray<int> z(0);
  EXPECT_EQ(z.capacity(), 0u);
}

TEST(DynamicArray, PushBackGrows) {
  DynamicArray<int> a;
  for (int i = 0; i < 100; ++i) a.push_back(i);
  ASSERT_EQ(a.size(), 100u);
  EXPECT_GE(a.capacity(), 100u);
  for (int i = 0; i < 100; ++i) EXPECT_EQ(a[i], i);
}

TEST(DynamicArray, EmplaceBack) {
  DynamicArray<std::string> a;
  a.emplace_back(3, 'x');
  EXPECT_EQ(a[0], "xxx");
  a.emplace_back("hi");
  EXPECT_EQ(a[1], "hi");
}

TEST(DynamicArray, AtThrows) {
  DynamicArray<int> a{1, 2, 3};
  EXPECT_EQ(a.at(1), 2);
  EXPECT_THROW(a.at(3), std::out_of_range);
  const auto& ca = a;
  EXPECT_THROW(ca.at(5), std::out_of_range);
}

TEST(DynamicArray, FrontBack) {
  DynamicArray<int> a{10, 20, 30};
  EXPECT_EQ(a.front(), 10);
  EXPECT_EQ(a.back(), 30);
  const auto& ca = a;
  EXPECT_EQ(ca.front(), 10);
  EXPECT_EQ(ca.back(), 30);
}

TEST(DynamicArray, PopBackAndClear) {
  DynamicArray<int> a{1, 2, 3};
  a.pop_back();
  EXPECT_EQ(a.size(), 2u);
  a.clear();
  EXPECT_TRUE(a.empty());
  a.pop_back();
  EXPECT_TRUE(a.empty());
}

TEST(DynamicArray, ResizeUpDown) {
  DynamicArray<int> a{1, 2, 3};
  a.resize(5);
  EXPECT_EQ(a.size(), 5u);
  EXPECT_EQ(a[3], 0);
  a.resize(2);
  EXPECT_EQ(a.size(), 2u);
  a.resize(0);
  EXPECT_TRUE(a.empty());
}

TEST(DynamicArray, ReserveShrink) {
  DynamicArray<int> a{1, 2, 3};
  auto c0 = a.capacity();
  a.reserve(c0);
  EXPECT_EQ(a.capacity(), c0);
  a.reserve(100);
  EXPECT_GE(a.capacity(), 100u);
  a.shrink_to_fit();
  EXPECT_EQ(a.capacity(), a.size());
  a.clear();
  a.shrink_to_fit();
  EXPECT_EQ(a.capacity(), 0u);
}

TEST(DynamicArray, CopyAndAssign) {
  DynamicArray<std::string> a{"a", "b", "c"};
  DynamicArray<std::string> b(a);
  EXPECT_EQ(b.size(), 3u);
  DynamicArray<std::string> c;
  c = a;
  EXPECT_EQ(c.size(), 3u);
  c = c;
  EXPECT_EQ(c.size(), 3u);
  a = DynamicArray<std::string>{};
  EXPECT_TRUE(a.empty());
}

TEST(DynamicArray, MoveSemantics) {
  DynamicArray<int> a{1, 2, 3};
  DynamicArray<int> b(std::move(a));
  EXPECT_EQ(b.size(), 3u);
  DynamicArray<int> c;
  c = std::move(b);
  EXPECT_EQ(c.size(), 3u);
}

TEST(DynamicArray, Swap) {
  DynamicArray<int> a{1, 2}, b{3, 4, 5};
  a.swap(b);
  EXPECT_EQ(a.size(), 3u);
  EXPECT_EQ(b.size(), 2u);
}

TEST(DynamicArray, SerializeText) {
  DynamicArray<int> a{1, 2, 3};
  auto s = a.serialize_text();
  auto b = DynamicArray<int>::deserialize_text(s);
  EXPECT_EQ(b.size(), 3u);
  EXPECT_EQ(b[2], 3);
  DynamicArray<int> e;
  auto be = DynamicArray<int>::deserialize_text(e.serialize_text());
  EXPECT_TRUE(be.empty());
}

TEST(DynamicArray, SerializeBinary) {
  DynamicArray<int> a{7, 8, 9};
  auto s = a.serialize_binary();
  auto b = DynamicArray<int>::deserialize_binary(s);
  ASSERT_EQ(b.size(), 3u);
  EXPECT_EQ(b[0], 7);
  EXPECT_THROW(DynamicArray<int>::deserialize_binary(std::string("\x00")),
               std::runtime_error);
}
