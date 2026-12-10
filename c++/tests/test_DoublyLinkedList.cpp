#include <gtest/gtest.h>
#include "DoublyLinkedList.hpp"

TEST(DoublyList, EmptyAndAccess) {
    DoublyLinkedList<int> l;
    EXPECT_TRUE(l.empty());
    EXPECT_EQ(l.get_size(), 0u);
    EXPECT_THROW(l.get_first(), std::out_of_range);
    EXPECT_THROW(l.get_last(), std::out_of_range);
}

TEST(DoublyList, PushAndIndex) {
    DoublyLinkedList<int> l;
    l.push_back(2); l.push_front(1); l.push_back(3);
    EXPECT_EQ(l.size(), 0u + l.size());
    EXPECT_EQ(l.get_first(), 1);
    EXPECT_EQ(l.get_last(), 3);
    EXPECT_EQ(l[0], 1);
    EXPECT_EQ(l[2], 3);
    const auto& cl = l;
    EXPECT_EQ(cl[1], 2);
    EXPECT_EQ(cl.get(1), 2);
}

TEST(DoublyList, EmplacePushAfterBefore) {
    DoublyLinkedList<std::string> l;
    l.emplace_back(2, 'x');
    l.emplace_front("a");
    EXPECT_TRUE(l.push_after("a", "b"));
    EXPECT_FALSE(l.push_after("zzz", "q"));
    EXPECT_TRUE(l.push_before("a", "0"));
    EXPECT_FALSE(l.push_before("zzz", "q"));
    EXPECT_EQ(l[0], "0");
    EXPECT_EQ(l[1], "a");
    EXPECT_EQ(l[2], "b");
    EXPECT_EQ(l[3], "xx");
}

TEST(DoublyList, DeleteOps) {
    DoublyLinkedList<int> l;
    l.del_first(); l.del_last();         
    for (int i = 1; i <= 3; ++i) l.push_back(i);
    int r = 0;
    EXPECT_TRUE(l.del_after(1, r));
    EXPECT_EQ(r, 2);
    EXPECT_FALSE(l.del_after(3, r));
    EXPECT_TRUE(l.del_before(3, r));
    EXPECT_EQ(r, 1);
    EXPECT_FALSE(l.del_before(3, r));
    l.del_value(3);
    EXPECT_TRUE(l.empty());
    l.del_value(42);
}

TEST(DoublyList, CopyMoveSwap) {
    DoublyLinkedList<int> a;
    a.push_back(1); a.push_back(2);
    DoublyLinkedList<int> b(a);
    EXPECT_EQ(b.get_size(), 2u);
    DoublyLinkedList<int> c;
    c = a; c = c;
    DoublyLinkedList<int> d(std::move(a));
    DoublyLinkedList<int> e;
    e = std::move(d);
    e.swap(c);
    EXPECT_EQ(c.get_size(), 2u);
}

TEST(DoublyList, Serialize) {
    DoublyLinkedList<int> l;
    l.push_back(5); l.push_back(6);
    auto lt = DoublyLinkedList<int>::deserialize_text(l.serialize_text());
    EXPECT_EQ(lt.get_size(), 2u);
    auto lb = DoublyLinkedList<int>::deserialize_binary(l.serialize_binary());
    EXPECT_EQ(lb.get_last(), 6);
}