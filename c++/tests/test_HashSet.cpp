#include <gtest/gtest.h>
#include "HashSet.hpp"
#include <string>

TEST(HashSet, Basic) {
    HashSet<int> s;
    EXPECT_TRUE(s.empty());
    EXPECT_EQ(s.size(), 0u);
    EXPECT_TRUE(s.insert(1));
    EXPECT_FALSE(s.insert(1));     
    EXPECT_TRUE(s.contains(1));
    EXPECT_FALSE(s.contains(2));
    EXPECT_EQ(s.size(), 1u);
    EXPECT_TRUE(s.erase(1));
    EXPECT_FALSE(s.erase(1));
    EXPECT_TRUE(s.empty());
}

TEST(HashSet, RehashGrows) {
    HashSet<int> s(8);
    for (int i = 0; i < 100; ++i) EXPECT_TRUE(s.insert(i));
    EXPECT_EQ(s.size(), 100u);
    EXPECT_GT(s.load_factor(), 0.0);
    for (int i = 0; i < 100; ++i) EXPECT_TRUE(s.contains(i));
}

TEST(HashSet, ZeroCapacityCtor) {
    HashSet<int> s(0);
    EXPECT_TRUE(s.insert(5));
    EXPECT_TRUE(s.contains(5));
}

TEST(HashSet, CopyMoveSwap) {
    HashSet<int> a;
    a.insert(1); a.insert(2);
    HashSet<int> b(a);
    EXPECT_EQ(b.size(), 2u);
    HashSet<int> c;
    c = a; c = c;
    HashSet<int> d(std::move(a));
    HashSet<int> e;
    e = std::move(d);
    e.swap(c);
    EXPECT_EQ(c.size(), 2u);
    HashSet<int> empty;
    EXPECT_EQ(empty.load_factor(), 0.0);
    EXPECT_FALSE(empty.contains(1));
    EXPECT_FALSE(empty.erase(1));
    empty.collect(*(new DynamicArray<int>)); // не падает
}

TEST(HashSet, Collect) {
    HashSet<int> s;
    for (int i = 0; i < 10; ++i) s.insert(i);
    DynamicArray<int> out;
    s.collect(out);
    EXPECT_EQ(out.size(), 10u);
}

TEST(HashSet, Serialize) {
    HashSet<int> s;
    for (int i = 0; i < 5; ++i) s.insert(i);
    auto st = HashSet<int>::deserialize_text(s.serialize_text());
    EXPECT_EQ(st.size(), 5u);
    auto sb = HashSet<int>::deserialize_binary(s.serialize_binary());
    EXPECT_EQ(sb.size(), 5u);
    for (int i = 0; i < 5; ++i) EXPECT_TRUE(sb.contains(i));
}

TEST(HashSet, StringKeys) {
    HashSet<std::string> s;
    EXPECT_TRUE(s.insert("a"));
    EXPECT_TRUE(s.insert("b"));
    EXPECT_FALSE(s.insert("a"));
    EXPECT_TRUE(s.contains("b"));
    EXPECT_TRUE(s.erase("a"));
}

TEST(Hash, HashVariants) {
    EXPECT_NE(hash::hash_key(std::string("abc")), 0u);
    EXPECT_EQ(hash::hash_key(0.0), hash::hash_key(-0.0));
    EXPECT_NE(hash::hash_key(1.0f), hash::hash_key(2.0f));
    (void)hash::hash_key(int32_t(1));
    (void)hash::hash_key(uint32_t(1));
    (void)hash::hash_key(int64_t(1));
    (void)hash::hash_key(uint64_t(1));
}