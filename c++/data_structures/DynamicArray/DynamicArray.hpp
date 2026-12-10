#pragma once

#include <cstddef>
#include <initializer_list>
#include <iostream>
#include <memory>
#include <sstream>
#include <stdexcept>

#include "binIO.hpp"
// #include <utility>

using std::size_t;

template <typename T>
class DynamicArray {
  using Alloc = std::allocator<T>;
  using Traits = std::allocator_traits<Alloc>;

  Alloc alloc_{};
  T* array_{nullptr};
  size_t size_{0};
  size_t capacity_{0};

  static constexpr size_t growth_multiplier{2};

  // нужна для планового увеличения вместимости
  void grow() { reserve(capacity_ ? capacity_ * growth_multiplier : 1); }

  // конструирует объект в слоте index (память уже выделена)
  template <typename... Args>
  void construct_at(size_t index, Args&&... args) {
    Traits::construct(alloc_, array_ + index, std::forward<Args>(args)...);
  }

  // разрушает объект в слоте index
  void destroy_at(size_t index) noexcept {
    Traits::destroy(alloc_, array_ + index);
  }

  // разрушает все живые элементы [0, size_)
  void destroy_all() noexcept {
    for (size_t i = 0; i < size_; ++i) destroy_at(i);
    size_ = 0;
  }

  // выделяет сырой блок под new_cap элементов
  T* allocate_block(size_t new_cap) {
    return Traits::allocate(alloc_, new_cap);
  }

  // освобождает сырой блок
  void deallocate_block(T* p, size_t n) noexcept {
    Traits::deallocate(alloc_, p, n);
  }

 public:
  DynamicArray() = default;

  // нужен для создания пустого массива нужной емкости
  explicit DynamicArray(size_t capacity) {
    if (capacity == 0) return;
    array_ = allocate_block(capacity);
    capacity_ = capacity;
  }

  // копирующий конструктор
  DynamicArray(const DynamicArray& other) {
    if (other.size_ == 0) return;
    array_ = allocate_block(other.size_);
    capacity_ = other.size_;

    size_t constructed = 0;
    try {
      for (; constructed < other.size_; ++constructed)
        construct_at(constructed, other.array_[constructed]);
    } catch (...) {
      for (size_t i = 0; i < constructed; ++i) destroy_at(i);
      deallocate_block(array_, capacity_);
      array_ = nullptr;
      capacity_ = 0;
      throw;
    }
    size_ = constructed;
  }

  // нужна для полного копирования данных, с проверкой емкости и ее расширением
  DynamicArray& operator=(const DynamicArray& other) {
    if (this == &other) return *this;
    DynamicArray tmp(other);
    swap(tmp);
    return *this;
  }

  DynamicArray(std::initializer_list<T> init) {
    if (init.size() == 0) return;
    array_ = allocate_block(init.size());
    capacity_ = init.size();
    size_t constructed = 0;
    try {
      for (const T& item : init) construct_at(constructed++, item);
    } catch (...) {
      for (size_t i = 0; i < constructed; ++i) destroy_at(i);
      deallocate_block(array_, capacity_);
      array_ = nullptr;
      capacity_ = 0;
      throw;
    }
    size_ = constructed;
  }

  ~DynamicArray() {
    destroy_all();
    deallocate_block(array_, capacity_);
  }

  // element access
  // нужна для контролируемого доступа по индексу
  T& at(size_t index) {
    if (index >= size_) throw std::out_of_range("DynamicArray::at");
    return array_[index];
  }
  const T& at(size_t index) const {
    if (index >= size_) throw std::out_of_range("DynamicArray::at");
    return array_[index];
  }
  // нужны для неконтролируемого доступа по индексу
  T& operator[](size_t index) { return array_[index]; }
  const T& operator[](size_t index) const { return array_[index]; }
  T& front() { return array_[0]; }
  const T& front() const { return array_[0]; }
  T& back() { return array_[size_ - 1]; }
  const T& back() const { return array_[size_ - 1]; }

  // capacity
  // нужна для проверки на пустоту
  bool empty() const { return size_ == 0; }
  size_t size() const { return size_; }
  // нужна для внепланового увеличения емкости
  void reserve(size_t new_cap) {
    if (new_cap <= capacity_) return;
    T* new_block = allocate_block(new_cap);
    size_t moved = 0;
    try {
      for (; moved < size_; ++moved) {
        Traits::construct(alloc_, new_block + moved, std::move(array_[moved]));
        destroy_at(moved);
      }
    } catch (...) {
      for (size_t i = 0; i < moved; ++i) Traits::destroy(alloc_, new_block + i);
      deallocate_block(new_block, new_cap);
      throw;
    }
    deallocate_block(array_, capacity_);
    array_ = new_block;
    capacity_ = new_cap;
  }
  size_t capacity() const { return capacity_; }
  // нужна для освобождения неиспользуемой емкости
  void shrink_to_fit() {
    if (size_ == capacity_) return;
    if (size_ == 0) {
      deallocate_block(array_, capacity_);
      array_ = nullptr;
      capacity_ = 0;
      return;
    }
    T* new_block = allocate_block(size_);
    size_t moved = 0;
    try {
      for (; moved < size_; ++moved) {
        Traits::construct(alloc_, new_block + moved, std::move(array_[moved]));
        destroy_at(moved);
      }
    } catch (...) {
      for (size_t i = 0; i < moved; ++i) Traits::destroy(alloc_, new_block + i);
      deallocate_block(new_block, size_);
      throw;
    }
    deallocate_block(array_, capacity_);
    array_ = new_block;
    capacity_ = size_;
  }

  // modifiers
  void clear() { destroy_all(); }

  // нужна для добавления элемента в конец
  void push_back(const T& value) {
    if (size_ == capacity_) grow();
    construct_at(size_++, value);
  }

  template <typename... Args>
  void emplace_back(Args&&... args) {
    if (size_ == capacity_) grow();
    construct_at(size_++, std::forward<Args>(args)...);
  }

  // нужна для удаления последнего элемента (без возврата)
  void pop_back() {
    if (size_ == 0) return;
    destroy_at(--size_);
  }

  // нужна для изменения размера (расширение при нехватке емкости)
  void resize(size_t new_size) {
    if (new_size > capacity_) reserve(new_size);
    if (new_size < size_) {
      for (size_t i = new_size; i < size_; ++i) destroy_at(i);
    } else {
      size_t constructed = size_;
      try {
        for (; constructed < new_size; ++constructed) construct_at(constructed);
      } catch (...) {
        for (size_t i = size_; i < constructed; ++i) destroy_at(i);
        throw;
      }
    }
    size_ = new_size;
  }

  // нужна для обмена всеми данными между массивами
  // O(1)
  void swap(DynamicArray& other) noexcept {
    using std::swap;
    swap(alloc_, other.alloc_);
    swap(array_, other.array_);
    swap(size_, other.size_);
    swap(capacity_, other.capacity_);
  }

  // серелизация
  std::string serialize_text() const {
    std::ostringstream oss;
    oss << size_;
    for (size_t i = 0; i < size_; ++i) oss << ' ' << array_[i];
    return oss.str();
  }

  static DynamicArray deserialize_text(const std::string& s) {
    std::istringstream iss(s);
    size_t n = 0;
    iss >> n;
    DynamicArray result;
    result.reserve(n);
    for (size_t i = 0; i < n; ++i) {
      T v{};
      iss >> v;
      result.push_back(std::move(v));
    }
    return result;
  }

  std::string serialize_binary() const {
    std::string out;
    out.reserve(sizeof(uint64_t) + size_ * sizeof(T));
    uint64_t n = size_;
    out.append(reinterpret_cast<const char*>(&n), sizeof(n));
    out.append(reinterpret_cast<const char*>(array_), size_ * sizeof(T));
    return out;
  }

  static DynamicArray deserialize_binary(const std::string& s) {
    if (s.size() < sizeof(uint64_t)) throw std::runtime_error("bad binary");
    uint64_t n = 0;
    memcpy(&n, s.data(), sizeof(n));
    if (s.size() < sizeof(uint64_t) + n * sizeof(T))
      throw std::runtime_error("bad binary");
    DynamicArray result;
    result.reserve(n);
    const T* src = reinterpret_cast<const T*>(s.data() + sizeof(uint64_t));
    for (uint64_t i = 0; i < n; ++i) result.push_back(src[i]);
    return result;
  }
};