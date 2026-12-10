#include <gtest/gtest.h>
#include "Stack.hpp"
#include "Queue.hpp"

TEST(Stack, Basic) {
    Stack<int> s;
    EXPECT_TRUE(s.empty());
    EXPECT_THROW(s.top(), std::out_of_range);
    EXPECT_THROW(s.pop(), std::out_of_range);
    s.push(1);
    s.push(std::move(2));
    s.emplace(3);
    EXPECT_EQ(s.size(), 3u);
    EXPECT_EQ(s.top(), 3);
    s.pop();
    EXPECT_EQ(s.top(), 2);
    const auto& cs = s;
    EXPECT_EQ(cs.top(), 2);
    s.clear();
    EXPECT_TRUE(s.empty());
}

TEST(Stack, CopyMoveSwapSerialize) {
    Stack<int> a;
    a.push(1); a.push(2);
    Stack<int> b(a);
    EXPECT_EQ(b.size(), 2u);
    Stack<int> c;
    c = a;
    Stack<int> d(std::move(a));
    Stack<int> e;
    e = std::move(d);
    e.swap(c);
    EXPECT_EQ(c.size(), 2u);
    auto rt = Stack<int>::deserialize_text(b.serialize_text());
    EXPECT_EQ(rt.size(), 2u);
    auto rb = Stack<int>::deserialize_binary(b.serialize_binary());
    EXPECT_EQ(rb.top(), 2);
}

TEST(Queue, Basic) {
    Queue<int> q;
    EXPECT_TRUE(q.empty());
    EXPECT_THROW(q.pop(), std::out_of_range);
    EXPECT_THROW(q.front(), std::out_of_range);
    EXPECT_THROW(q.back(), std::out_of_range);
    q.push(1);
    q.push(std::move(2));
    q.emplace(3);
    EXPECT_EQ(q.front(), 1);
    EXPECT_EQ(q.back(), 3);
    const auto& cq = q;
    EXPECT_EQ(cq.front(), 1);
    EXPECT_EQ(cq.back(), 3);
    q.pop();
    EXPECT_EQ(q.front(), 2);
    q.clear();
    EXPECT_TRUE(q.empty());
}

TEST(Queue, CopyMoveSwapSerialize) {
    Queue<int> a;
    a.push(1); a.push(2);
    Queue<int> b(a);
    Queue<int> c;
    c = a;
    Queue<int> d(std::move(a));
    Queue<int> e;
    e = std::move(d);
    e.swap(c);
    EXPECT_EQ(c.size(), 2u);
    auto rt = Queue<int>::deserialize_text(b.serialize_text());
    EXPECT_EQ(rt.size(), 2u);
    auto rb = Queue<int>::deserialize_binary(b.serialize_binary());
    EXPECT_EQ(rb.front(), 1);
}