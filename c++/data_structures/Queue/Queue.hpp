#pragma once

#include "SinglyLinkedList.hpp"
#include <cstddef>
#include <stdexcept>
#include <utility>
#include "binIO.hpp"


template <typename T>
class Queue {
    using Alloc = std::allocator<T>;
    SinglyLinkedList<T> list_;

public:
    Queue() = default;
    Queue(const Queue&) = default;
    Queue& operator=(const Queue&) = default;
    Queue(Queue&&) noexcept = default;
    Queue& operator=(Queue&&) noexcept = default;
    ~Queue() = default;

    void swap(Queue& other) noexcept { list_.swap(other.list_); }

    // добавление в хвост
    void push(const T& value) { list_.push_back(value); }
    void push(T&& value) { list_.emplace_back(std::move(value)); }
    template <typename... Args>
    void emplace(Args&&... args) { list_.emplace_back(std::forward<Args>(args)...); }

    // удаление из головы — O(1)
    void pop() {
        if (list_.empty()) throw std::out_of_range("Queue::pop");
        list_.del_first();
    }

    // доступ
    T& front() {
        if (list_.empty()) throw std::out_of_range("Queue::front");
        return list_.get_first();
    }
    const T& front() const {
        if (list_.empty()) throw std::out_of_range("Queue::front");
        return list_.get_first();
    }
    T& back() {
        if (list_.empty()) throw std::out_of_range("Queue::back");
        return list_.get_last();
    }
    const T& back() const {
        if (list_.empty()) throw std::out_of_range("Queue::back");
        return list_.get_last();
    }

    // Queue
    std::string serialize_text() const { return list_.serialize_text(); }
    static Queue deserialize_text(const std::string& s) {
        Queue r;
        r.list_ = SinglyLinkedList<T>::deserialize_text(s);
        return r;
    }
    std::string serialize_binary() const { return list_.serialize_binary(); }
    static Queue deserialize_binary(const std::string& s) {
        Queue r;
        r.list_ = SinglyLinkedList<T>::deserialize_binary(s);
        return r;
    }

    bool empty() const { return list_.empty(); }
    size_t size() const { return list_.size(); }
    void clear() { list_ = SinglyLinkedList<T>{}; }
};