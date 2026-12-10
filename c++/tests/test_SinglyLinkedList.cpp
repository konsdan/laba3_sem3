#include <gtest/gtest.h>
#include "SinglyLinkedList.hpp"

TEST(SinglyList, Empty) {
    SinglyLinkedList<int> l;
    EXPECT_TRUE(l.empty());
    EXPECT_EQ(l.size(), 0u);
    EXPECT_THROW(l.get_first(), std::out_of_range);
    EXPECT_THROW(l.get_last(), std::out_of_range);
}

TEST(SinglyList, PushFrontBack) {
    SinglyLinkedList<int> l;
    l.push_back(2);
    l.push_front(1);
    l.push_back(3);
    EXPECT_EQ(l.size(), 3u);
    EXPECT_EQ(l.get_first(), 1);
    EXPECT_EQ(l.get_last(), 3);
    EXPECT_EQ(l[1], 2);
}

TEST(SinglyList, Emplace) {
    SinglyLinkedList<std::string> l;
    l.emplace_back(2, 'a');
    l.emplace_front("z");
    EXPECT_EQ(l.get_first(), "z");
    EXPECT_EQ(l.get_last(), "aa");
}

TEST(SinglyList, PushAfterBefore) {
    SinglyLinkedList<int> l{};
    l.push_back(1); l.push_back(3);
    EXPECT_TRUE(l.push_after(2, 1));
    EXPECT_FALSE(l.push_after(9, 42));
    EXPECT_TRUE(l.push_before(0, 1));
    EXPECT_FALSE(l.push_before(9, 42));
    EXPECT_EQ(l[0], 0);
    EXPECT_EQ(l[1], 1);
    EXPECT_EQ(l[2], 2);
    EXPECT_EQ(l[3], 3);
}

TEST(SinglyList, DelFirstLast) {
    SinglyLinkedList<int> l;
    l.push_back(1);
    l.del_first();
    EXPECT_TRUE(l.empty());
    l.del_last();
    EXPECT_TRUE(l.empty());
    l.push_back(1); l.push_back(2); l.push_back(3);
    l.del_first();
    EXPECT_EQ(l.get_first(), 2);
    l.del_last();
    EXPECT_EQ(l.get_last(), 2);
}

TEST(SinglyList, DelAfterBefore) {
    SinglyLinkedList<int> l;
    for (int i = 1; i <= 3; ++i) l.push_back(i);
    int r = 0;
    EXPECT_TRUE(l.del_after(1, r));
    EXPECT_EQ(r, 2);
    EXPECT_FALSE(l.del_after(3, r));
    EXPECT_TRUE(l.del_before(3, r));
    EXPECT_EQ(r, 1);
    EXPECT_FALSE(l.del_before(3, r));  
}

TEST(SinglyList, DelValue) {
    SinglyLinkedList<int> l;
    for (int i = 1; i <= 3; ++i) l.push_back(i);
    l.del_value(2);
    EXPECT_EQ(l.size(), 2u);
    l.del_value(42);   // нет
    EXPECT_EQ(l.size(), 2u);
    l.del_value(1);
    l.del_value(3);
    EXPECT_TRUE(l.empty());
}

TEST(SinglyList, IndexOutOfRange) {
    SinglyLinkedList<int> l{};
    l.push_back(1);
    EXPECT_EQ(l[0], 1);
    EXPECT_THROW(l[5], std::out_of_range);
    const auto& cl = l;
    EXPECT_THROW(cl[5], std::out_of_range);
    EXPECT_EQ(cl.get(0), 1);
}

TEST(SinglyList, CopyMoveSwap) {
    SinglyLinkedList<int> a;
    a.push_back(1); a.push_back(2);
    SinglyLinkedList<int> b(a);
    EXPECT_EQ(b.size(), 2u);
    SinglyLinkedList<int> c;
    c = a;
    EXPECT_EQ(c.size(), 2u);
    c = c;
    SinglyLinkedList<int> d(std::move(a));
    EXPECT_EQ(d.size(), 2u);
    SinglyLinkedList<int> e;
    e = std::move(d);
    EXPECT_EQ(e.size(), 2u);
    SinglyLinkedList<int> f;
    f.push_back(9);
    e.swap(f);
    EXPECT_EQ(e.get_first(), 9);
}

TEST(SinglyList, SerializeTextBinary) {
    SinglyLinkedList<int> l;
    l.push_back(1); l.push_back(2);
    auto t = l.serialize_text();
    auto lt = SinglyLinkedList<int>::deserialize_text(t);
    EXPECT_EQ(lt.size(), 2u);
    auto b = l.serialize_binary();
    auto lb = SinglyLinkedList<int>::deserialize_binary(b);
    EXPECT_EQ(lb.size(), 2u);
    EXPECT_EQ(lb[1], 2);
}