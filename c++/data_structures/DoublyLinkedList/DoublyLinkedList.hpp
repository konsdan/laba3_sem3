#pragma once

#include <cstddef>
#include <memory>
#include <sstream>
#include <stdexcept>
#include <utility>

#include "binIO.hpp"

using std::size_t;

template <typename T>
class DoublyLinkedList {
  struct Node {
    T data;
    Node* prev;
    Node* next;
    template <typename... Args>
    explicit Node(Args&&... args)
        : data(std::forward<Args>(args)...), prev(nullptr), next(nullptr) {}
  };

  using Alloc = std::allocator<T>;
  using NodeAlloc =
      typename std::allocator_traits<Alloc>::template rebind_alloc<Node>;
  using NodeTraits = std::allocator_traits<NodeAlloc>;

  Node* head_{nullptr};
  Node* tail_{nullptr};
  size_t count_{0};
  NodeAlloc alloc_{};

  template <typename... Args>
  Node* make_node(Args&&... args) {
    Node* p = NodeTraits::allocate(alloc_, 1);
    try {
      NodeTraits::construct(alloc_, p, std::forward<Args>(args)...);
    } catch (...) {
      NodeTraits::deallocate(alloc_, p, 1);
      throw;
    }
    return p;
  }
  void destroy_node(Node* p) noexcept {
    NodeTraits::destroy(alloc_, p);
    NodeTraits::deallocate(alloc_, p, 1);
  }
  void clear_all() noexcept {
    while (head_) {
      Node* n = head_->next;
      destroy_node(head_);
      head_ = n;
    }
    tail_ = nullptr;
    count_ = 0;
  }
  void copy_from(const DoublyLinkedList& other) {
    for (Node* p = other.head_; p; p = p->next) push_back(p->data);
  }
  void link_before(Node* pos, Node* n) {
    n->next = pos;
    n->prev = pos ? pos->prev : tail_;
    if (pos) {
      if (pos->prev)
        pos->prev->next = n;
      else
        head_ = n;
      pos->prev = n;
    } else {
      if (tail_)
        tail_->next = n;
      else
        head_ = n;
      tail_ = n;
    }
    ++count_;
  }
  void unlink(Node* n) {
    if (n->prev)
      n->prev->next = n->next;
    else
      head_ = n->next;

    if (n->next)
      n->next->prev = n->prev;
    else
      tail_ = n->prev;
    destroy_node(n);
    --count_;
  }

 public:
  DoublyLinkedList() = default;
  DoublyLinkedList(const DoublyLinkedList& other) { copy_from(other); }
  DoublyLinkedList& operator=(const DoublyLinkedList& other) {
    if (this == &other) return *this;
    DoublyLinkedList tmp(other);
    swap(tmp);
    return *this;
  }
  DoublyLinkedList(DoublyLinkedList&& other) noexcept
      : head_(other.head_),
        tail_(other.tail_),
        count_(other.count_),
        alloc_(std::move(other.alloc_)) {
    other.head_ = other.tail_ = nullptr;
    other.count_ = 0;
  }
  DoublyLinkedList& operator=(DoublyLinkedList&& other) noexcept {
    if (this == &other) return *this;
    clear_all();
    head_ = other.head_;
    tail_ = other.tail_;
    count_ = other.count_;
    alloc_ = std::move(other.alloc_);
    other.head_ = other.tail_ = nullptr;
    other.count_ = 0;
    return *this;
  }
  ~DoublyLinkedList() { clear_all(); }

  void swap(DoublyLinkedList& other) noexcept {
    using std::swap;
    swap(head_, other.head_);
    swap(tail_, other.tail_);
    swap(count_, other.count_);
    swap(alloc_, other.alloc_);
  }

  // служебное
  size_t get_size() const { return count_; }
  bool empty() const { return count_ == 0; }
  size_t size() const { return count_; }

  // добавление
  void push_front(const T& value) { link_before(head_, make_node(value)); }
  void push_back(const T& value) { link_before(nullptr, make_node(value)); }
  template <typename... Args>
  void emplace_front(Args&&... args) {
    link_before(head_, make_node(std::forward<Args>(args)...));
  }
  template <typename... Args>
  void emplace_back(Args&&... args) {
    link_before(nullptr, make_node(std::forward<Args>(args)...));
  }
  bool push_after(const T& anchor, const T& value) {
    for (Node* p = head_; p; p = p->next)
      if (p->data == anchor) {
        link_before(p->next, make_node(value));
        return true;
      }
    return false;
  }
  bool push_before(const T& anchor, const T& value) {
    for (Node* p = head_; p; p = p->next)
      if (p->data == anchor) {
        link_before(p, make_node(value));
        return true;
      }
    return false;
  }

  // удаление
  void del_first() {
    if (head_) unlink(head_);
  }
  void del_last() {
    if (tail_) unlink(tail_);
  }
  bool del_after(const T& anchor, T& removed) {
    for (Node* p = head_; p && p->next; p = p->next)
      if (p->data == anchor) {
        removed = std::move(p->next->data);
        unlink(p->next);
        return true;
      }
    return false;
  }
  bool del_before(const T& anchor, T& removed) {
    for (Node* p = head_; p; p = p->next)
      if (p->data == anchor && p->prev) {
        removed = std::move(p->prev->data);
        unlink(p->prev);
        return true;
      }
    return false;
  }
  void del_value(const T& value) {
    for (Node* p = head_; p; p = p->next)
      if (p->data == value) {
        unlink(p);
        return;
      }
  }

  // доступ
  const T& get_first() const {
    if (!head_) throw std::out_of_range("DoublyLinkedList::get_first");
    return head_->data;
  }
  const T& get_last() const {
    if (!tail_) throw std::out_of_range("DoublyLinkedList::get_last");
    return tail_->data;
  }
  const T& get(size_t index) const { return (*this)[index]; }
  T& operator[](size_t index) {
    if (index < count_ / 2) {
      Node* p = head_;
      while (index--) p = p->next;
      return p->data;
    }
    Node* p = tail_;
    for (size_t i = count_ - 1; i > index; --i) p = p->prev;
    return p->data;
  }
  const T& operator[](size_t index) const {
    return const_cast<DoublyLinkedList*>(this)->operator[](index);
  }

  std::string serialize_text() const {
    std::ostringstream oss;
    oss << count_;
    for (const Node* p = head_; p; p = p->next) oss << ' ' << p->data;
    return oss.str();
  }
  static DoublyLinkedList deserialize_text(const std::string& s) {
    std::istringstream iss(s);
    size_t n = 0;
    iss >> n;
    DoublyLinkedList result;
    for (size_t i = 0; i < n; ++i) {
      T v{};
      iss >> v;
      result.push_back(std::move(v));
    }
    return result;
  }

  std::string serialize_binary() const {
    std::string out;
    uint64_t n = count_;
    out.append(reinterpret_cast<const char*>(&n), sizeof(n));
    for (const Node* p = head_; p; p = p->next) bin::write_value(out, p->data);
    return out;
  }

  static DoublyLinkedList deserialize_binary(const std::string& s) {
    size_t pos = 0;
    uint64_t n = bin::read_u64(s, pos);
    DoublyLinkedList result;
    for (uint64_t i = 0; i < n; ++i)
      result.push_back(bin::read_value<T>(s, pos));
    return result;
  }
};