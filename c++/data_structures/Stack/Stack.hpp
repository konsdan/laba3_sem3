#pragma once

#include "DynamicArray.hpp"
#include <cstddef>
#include <stdexcept>
#include <utility>
#include "binIO.hpp"


template <typename T>
class Stack {
    using Alloc = std::allocator<T>;
    DynamicArray<T> data_;

public:
    Stack() = default;
    Stack(const Stack&) = default;
    Stack& operator=(const Stack&) = default;
    Stack(Stack&&) noexcept = default;
    Stack& operator=(Stack&&) noexcept = default;
    ~Stack() = default;

    void swap(Stack& other) noexcept { data_.swap(other.data_); }

    // добавление на вершину
    void push(const T& value) { data_.push_back(value); }
    void push(T&& value) { data_.emplace_back(std::move(value)); }
    template <typename... Args>
    void emplace(Args&&... args) { data_.emplace_back(std::forward<Args>(args)...); }

    // удаление с вершины
    void pop() {
        if (data_.empty()) throw std::out_of_range("Stack::pop");
        data_.pop_back();
    }

    // доступ к вершине
    T& top() {
        if (data_.empty()) throw std::out_of_range("Stack::top");
        return data_.back();
    }
    const T& top() const {
        if (data_.empty()) throw std::out_of_range("Stack::top");
        return data_.back();
    }

    // Stack
    std::string serialize_text() const {return data_.serialize_text(); }
    static Stack deserialize_text(const std::string& s) {
        Stack r;
        r.data_ = DynamicArray<T>::deserialize_text(s);
        return r;
    }
    std::string serialize_binary() const { return data_.serialize_binary(); }
    static Stack deserialize_binary(const std::string& s) {
        Stack r;
        r.data_ = DynamicArray<T>::deserialize_binary(s);
        return r;
    }

    bool empty() const { return data_.empty(); }
    size_t size() const { return data_.size(); }
    void clear() { data_.clear(); }
};