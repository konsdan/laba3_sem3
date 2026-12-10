#include <gtest/gtest.h>
#include "RBtree.hpp"
#include <sstream>

TEST(RBtree, Empty) {
    RBtree<int> t;
    EXPECT_TRUE(t.is_empty());
    EXPECT_EQ(t.size(), 0u);
    EXPECT_FALSE(t.contains(1));
    EXPECT_FALSE(t.remove(1));
}

TEST(RBtree, InsertContainsRemove) {
    RBtree<int> t;
    for (int i : {5,3,8,1,4,7,9,2,6}) t.insert(i);
    EXPECT_EQ(t.size(), 9u);
    for (int i = 1; i <= 9; ++i) EXPECT_TRUE(t.contains(i));
    EXPECT_FALSE(t.contains(100));
    EXPECT_TRUE(t.remove(5));
    EXPECT_FALSE(t.contains(5));
    EXPECT_EQ(t.size(), 8u);
    EXPECT_FALSE(t.remove(5));
}

TEST(RBtree, RemoveAllVariants) {
    RBtree<int> t;
    for (int i = 1; i <= 20; ++i) t.insert(i);
    for (int i = 1; i <= 20; ++i) EXPECT_TRUE(t.remove(i));
    EXPECT_TRUE(t.is_empty());
}

TEST(RBtree, Print) {
    RBtree<int> t;
    t.insert(2); t.insert(1); t.insert(3);
    std::ostringstream oss;
    t.print();            
    oss << t;             
    EXPECT_NE(oss.str().find('['), std::string::npos);
}

TEST(RBtree, CollectOrders) {
    RBtree<int> t;
    for (int i : {3,1,2}) t.insert(i);
    DynamicArray<int> in, pre;
    t.collect_in_order(in);
    t.collect_pre_order(pre);
    EXPECT_EQ(in.size(), 3u);
    EXPECT_EQ(in[0], 1); EXPECT_EQ(in[2], 3);
    EXPECT_EQ(pre.size(), 3u);
}

TEST(RBtree, CopyMoveSwap) {
    RBtree<int> a;
    a.insert(1); a.insert(2);
    RBtree<int> b(a);
    EXPECT_EQ(b.size(), 2u);
    RBtree<int> c;
    c = a; c = c;
    RBtree<int> d(std::move(a));
    RBtree<int> e;
    e = std::move(d);
    e.swap(c);
    EXPECT_EQ(c.size(), 2u);
}

TEST(RBtree, SerializeText) {
    RBtree<int> t;
    for (int i : {5,3,8,1}) t.insert(i);
    auto s = t.serialize_text();
    auto t2 = RBtree<int>::deserialize_text(s);
    EXPECT_EQ(t2.size(), 4u);
    for (int i : {5,3,8,1}) EXPECT_TRUE(t2.contains(i));
    RBtree<int> empty;
    auto e2 = RBtree<int>::deserialize_text(empty.serialize_text());
    EXPECT_TRUE(e2.is_empty());
    RBtree<int> e3;
    e3.load("");          
    EXPECT_TRUE(e3.is_empty());
}

TEST(RBtree, SerializeBinary) {
    RBtree<int> t;
    for (int i : {5,3,8,1,4}) t.insert(i);
    auto b = t.serialize_binary();
    auto t2 = RBtree<int>::deserialize_binary(b);
    EXPECT_EQ(t2.size(), 5u);
    for (int i : {5,3,8,1,4}) EXPECT_TRUE(t2.contains(i));
    EXPECT_THROW(RBtree<int>::deserialize_binary(std::string("\0")), std::runtime_error);
}