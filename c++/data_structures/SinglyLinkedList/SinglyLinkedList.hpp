#pragma once

#include <cstddef>
#include <memory>
#include <stdexcept>
#include <utility>
#include "binIO.hpp"


using std::size_t;

template <typename T>
class SinglyLinkedList {
    struct Node {
        T data;
        Node* next;
        template <typename... Args>
        explicit Node(Args&&... args) : data(std::forward<Args>(args)...), next(nullptr) {}
    };

    using Alloc = std::allocator<T>;
    using NodeAlloc = typename std::allocator_traits<Alloc>::template rebind_alloc<Node>;
    using NodeTraits = std::allocator_traits<NodeAlloc>;

    Node* head_{nullptr};
    Node* tail_{nullptr};
    size_t count_{0};
    NodeAlloc alloc_{};

    template <typename... Args>
    Node* make_node(Args&&... args) {
        Node* p = NodeTraits::allocate(alloc_, 1);
        try { NodeTraits::construct(alloc_, p, std::forward<Args>(args)...); }
        catch (...) { NodeTraits::deallocate(alloc_, p, 1); throw; }
        return p;
    }

    void destroy_node(Node* p) noexcept {
        NodeTraits::destroy(alloc_, p);
        NodeTraits::deallocate(alloc_, p, 1);
    }

    void clear_all() noexcept {
        while (head_) { Node* n = head_->next; destroy_node(head_); head_ = n; }
        tail_ = nullptr;
        count_ = 0;
    }

    void copy_from(const SinglyLinkedList& other) {
        for (Node* p = other.head_; p; p = p->next) push_back(p->data);
    }

public:
    SinglyLinkedList() = default;

    SinglyLinkedList(const SinglyLinkedList& other) { copy_from(other); }
    SinglyLinkedList& operator=(const SinglyLinkedList& other) {
        if (this == &other) return *this;
        SinglyLinkedList tmp(other);
        swap(tmp);
        return *this;
    }

    SinglyLinkedList(SinglyLinkedList&& other) noexcept
        : head_(other.head_), tail_(other.tail_), count_(other.count_),
          alloc_(std::move(other.alloc_)) {
        other.head_ = other.tail_ = nullptr;
        other.count_ = 0;
    }
    SinglyLinkedList& operator=(SinglyLinkedList&& other) noexcept {
        if (this == &other) return *this;
        clear_all();
        head_ = other.head_; tail_ = other.tail_; count_ = other.count_;
        alloc_ = std::move(other.alloc_);
        other.head_ = other.tail_ = nullptr;
        other.count_ = 0;
        return *this;
    }

    ~SinglyLinkedList() { clear_all(); }

    void swap(SinglyLinkedList& other) noexcept {
        using std::swap;
        swap(head_, other.head_);
        swap(tail_, other.tail_);
        swap(count_, other.count_);
        swap(alloc_, other.alloc_);
    }

    // вставка
    void push_front(const T& data) {
        Node* n = make_node(data);
        n->next = head_;
        head_ = n;
        if (!tail_) tail_ = n;
        ++count_;
    }
    void push_back(const T& data) {
        Node* n = make_node(data);
        if (tail_) tail_->next = n; else head_ = n;
        tail_ = n;
        ++count_;
    }
    template <typename... Args>
    void emplace_front(Args&&... args) {
        Node* n = make_node(std::forward<Args>(args)...);
        n->next = head_;
        head_ = n;
        if (!tail_) tail_ = n;
        ++count_;
    }
    template <typename... Args>
    void emplace_back(Args&&... args) {
        Node* n = make_node(std::forward<Args>(args)...);
        if (tail_) tail_->next = n; else head_ = n;
        tail_ = n;
        ++count_;
    }
    bool push_after(const T& data, const T& anchor) {
        for (Node* p = head_; p; p = p->next) {
            if (p->data == anchor) {
                Node* n = make_node(data);
                n->next = p->next;
                p->next = n;
                if (p == tail_) tail_ = n;
                ++count_;
                return true;
            }
        }
        return false;
    }
    bool push_before(const T& data, const T& anchor) {
        Node* prev = nullptr;
        for (Node* p = head_; p; prev = p, p = p->next) {
            if (p->data == anchor) {
                Node* n = make_node(data);
                n->next = p;
                if (prev) prev->next = n; else head_ = n;
                ++count_;
                return true;
            }
        }
        return false;
    }

    // удаление
    void del_first() {
        if (!head_) return;
        Node* n = head_;
        head_ = head_->next;
        if (!head_) tail_ = nullptr;
        destroy_node(n);
        --count_;
    }
    void del_last() {
        if (!head_) return;
        if (head_ == tail_) { destroy_node(head_); head_ = tail_ = nullptr; --count_; return; }
        Node* p = head_;
        while (p->next != tail_) p = p->next;
        destroy_node(tail_);
        p->next = nullptr;
        tail_ = p;
        --count_;
    }
    bool del_after(const T& anchor, T& removed) {
        for (Node* p = head_; p && p->next; p = p->next) {
            if (p->data == anchor) {
                Node* victim = p->next;
                removed = std::move(victim->data);
                p->next = victim->next;
                if (victim == tail_) tail_ = p;
                destroy_node(victim);
                --count_;
                return true;
            }
        }
        return false;
    }
    bool del_before(const T& anchor, T& removed) {
        Node* prev = nullptr;
        Node* cur = head_;
        while (cur && cur->data != anchor)
        {
            prev = cur;
            cur = cur->next;
        }

        if (!cur || !prev) return false;
        Node* preprev = nullptr;
        for (Node* p = head_; p != prev; preprev = p, p = p->next);
        if (preprev)
            preprev->next = cur;
        else
            head_ = cur;

        removed = std::move(prev->data);
        destroy_node(prev);
        --count_;
        return true;
    }
    void del_value(const T& data) {
        Node* prev = nullptr;
        for (Node* p = head_; p; prev = p, p = p->next) {
            if (p->data == data) {
                if (prev)
                    prev->next = p->next;
                else
                    head_ = p->next;

                if (p == tail_) tail_ = prev;
                destroy_node(p);
                --count_;
                return;
            }
        }
    }

    // получение
    const T& get_first() const {
        if (!head_) throw std::out_of_range("SinglyLinkedList::get_first");
        return head_->data;
    }
    const T& get_last() const {
        if (!tail_) throw std::out_of_range("SinglyLinkedList::get_last");
        return tail_->data;
    }
    T& get_first() {
        if (!head_) throw std::out_of_range("SinglyLinkedList::get_first");
        return head_->data;
    }
    T& get_last() {
        if (!tail_) throw std::out_of_range("SinglyLinkedList::get_last");
        return tail_->data;
    }
    const T& get(size_t index) const { return (*this)[index]; }
    T& operator[](size_t index) {
        Node* p = head_;
        while (p && index) { p = p->next; --index; }
        if (!p) throw std::out_of_range("SinglyLinkedList::operator[]");
        return p->data;
    }
    const T& operator[](size_t index) const {
        const Node* p = head_;
        while (p && index) { p = p->next; --index; }
        if (!p) throw std::out_of_range("SinglyLinkedList::operator[]");
        return p->data;
    }

    size_t find(const T& value) const {
        size_t i = 0;
        for (const Node* p = head_; p; p = p->next, ++i)
            if (p->data == value) return i;
    return count_;
    }


    std::string serialize_text() const {
        std::ostringstream oss;
        oss << count_;
        for (const Node* p = head_; p; p = p->next) oss << ' ' << p->data;
        return oss.str();
    }

    static SinglyLinkedList deserialize_text(const std::string& s) {
        std::istringstream iss(s);
        size_t n = 0; iss >> n;
        SinglyLinkedList result;
        for (size_t i = 0; i < n; ++i) {
            T v{}; iss >> v;
            result.push_back(std::move(v));
        }
        return result;
    }

    std::string serialize_binary() const {
        std::string out;
        uint64_t n = count_;
        out.append(reinterpret_cast<const char*>(&n), sizeof(n));
        for (const Node* p = head_; p; p = p->next)
            bin::write_value(out, p->data);
        return out;
    }

    static SinglyLinkedList deserialize_binary(const std::string& s) {
        size_t pos = 0;
        uint64_t n = bin::read_u64(s, pos);
        SinglyLinkedList result;
        for (uint64_t i = 0; i < n; ++i)
            result.push_back(bin::read_value<T>(s, pos));
        return result;
    }

    // служебное
    bool empty() const { return count_ == 0; }
    size_t size() const { return count_; }


};