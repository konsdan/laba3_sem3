#pragma once

#include <cstddef>
#include <iostream>
#include <memory>
#include <sstream>
#include <stdexcept>
#include <string>
#include <utility>

#include "DynamicArray.hpp"
#include "binIO.hpp"

using std::size_t;

template <typename T>
class RBtree {
  enum class Color : uint8_t { RED, BLACK };

  struct node {
    T data;
    Color color = Color::RED;
    node* left = nullptr;
    node* right = nullptr;
    node* parent = nullptr;

    node() = default;
    node(const T& val, Color c, node* l, node* r, node* p)
        : data(val), color(c), left(l), right(r), parent(p) {}
  };
  using Alloc = std::allocator<T>;
  using NodeAlloc =
      typename std::allocator_traits<Alloc>::template rebind_alloc<node>;
  using NodeTraits = std::allocator_traits<NodeAlloc>;

  NodeAlloc alloc_{};
  node* nil_{nullptr};
  node* root_{nullptr};
  size_t count_{0};

  // выделение/освобождение узлов
  template <typename... Args>
  node* make_node(Args&&... args) {
    node* p = NodeTraits::allocate(alloc_, 1);
    try {
      NodeTraits::construct(alloc_, p, std::forward<Args>(args)...);
    } catch (...) {
      NodeTraits::deallocate(alloc_, p, 1);
      throw;
    }
    return p;
  }
  void destroy_node(node* p) noexcept {
    NodeTraits::destroy(alloc_, p);
    NodeTraits::deallocate(alloc_, p, 1);
  }

  // инициализация nil узла
  void init_nil() {
    nil_ = make_node();
    nil_->color = Color::BLACK;
    nil_->left = nil_->right = nil_->parent = nil_;
    root_ = nil_;
  }

  // повороты
  void left_rotate(node* x) {
    node* y = x->right;
    x->right = y->left;
    if (y->left != nil_) y->left->parent = x;
    y->parent = x->parent;
    if (x->parent == nil_)
      root_ = y;
    else if (x == x->parent->left)
      x->parent->left = y;
    else
      x->parent->right = y;
    y->left = x;
    x->parent = y;
  }
  void right_rotate(node* x) {
    node* y = x->left;
    x->left = y->right;
    if (y->right != nil_) y->right->parent = x;
    y->parent = x->parent;
    if (x->parent == nil_)
      root_ = y;
    else if (x == x->parent->right)
      x->parent->right = y;
    else
      x->parent->left = y;
    y->right = x;
    x->parent = y;
  }

  void insert_fixup(node* z) {
    while (z->parent->color == Color::RED) {
      if (z->parent == z->parent->parent->left) {
        node* y = z->parent->parent->right;
        if (y->color == Color::RED) {
          z->parent->color = Color::BLACK;
          y->color = Color::BLACK;
          z->parent->parent->color = Color::RED;
          z = z->parent->parent;
        } else {
          if (z == z->parent->right) {
            z = z->parent;
            left_rotate(z);
          }
          z->parent->color = Color::BLACK;
          z->parent->parent->color = Color::RED;
          right_rotate(z->parent->parent);
        }
      } else {
        node* y = z->parent->parent->left;
        if (y->color == Color::RED) {
          z->parent->color = Color::BLACK;
          y->color = Color::BLACK;
          z->parent->parent->color = Color::RED;
          z = z->parent->parent;
        } else {
          if (z == z->parent->left) {
            z = z->parent;
            right_rotate(z);
          }
          z->parent->color = Color::BLACK;
          z->parent->parent->color = Color::RED;
          left_rotate(z->parent->parent);
        }
      }
    }
    root_->color = Color::BLACK;
  }

  void transplant(node* u, node* v) {
    if (u->parent == nil_)
      root_ = v;
    else if (u == u->parent->left)
      u->parent->left = v;
    else
      u->parent->right = v;
    v->parent = u->parent;
  }

  node* tree_minimum(node* x) const {
    while (x->left != nil_) x = x->left;
    return x;
  }

  void delete_fixup(node* x) {
    while (x != root_ && x->color == Color::BLACK) {
      if (x == x->parent->left) {
        node* w = x->parent->right;
        if (w->color == Color::RED) {
          w->color = Color::BLACK;
          x->parent->color = Color::RED;
          left_rotate(x->parent);
          w = x->parent->right;
        }
        if (w->left->color == Color::BLACK && w->right->color == Color::BLACK) {
          w->color = Color::RED;
          x = x->parent;
        } else {
          if (w->right->color == Color::BLACK) {
            w->left->color = Color::BLACK;
            w->color = Color::RED;
            right_rotate(w);
            w = x->parent->right;
          }
          w->color = x->parent->color;
          x->parent->color = Color::BLACK;
          w->right->color = Color::BLACK;
          left_rotate(x->parent);
          x = root_;
        }
      } else {
        node* w = x->parent->left;
        if (w->color == Color::RED) {
          w->color = Color::BLACK;
          x->parent->color = Color::RED;
          right_rotate(x->parent);
          w = x->parent->left;
        }
        if (w->right->color == Color::BLACK && w->left->color == Color::BLACK) {
          w->color = Color::RED;
          x = x->parent;
        } else {
          if (w->left->color == Color::BLACK) {
            w->right->color = Color::BLACK;
            w->color = Color::RED;
            left_rotate(w);
            w = x->parent->left;
          }
          w->color = x->parent->color;
          x->parent->color = Color::BLACK;
          w->left->color = Color::BLACK;
          right_rotate(x->parent);
          x = root_;
        }
      }
    }
    x->color = Color::BLACK;
  }

  node* tree_search(node* x, const T& key) const {
    while (x != nil_ && key != x->data)
      x = (key < x->data) ? x->left : x->right;
    return x;
  }

  // разрушение итеративно
  void destroy_tree(node* x) noexcept {
    if (x == nil_) return;
    DynamicArray<node*> stack;
    stack.push_back(x);
    while (!stack.empty()) {
      node* cur = stack.back();
      stack.pop_back();
      if (cur->left != nil_) stack.push_back(cur->left);
      if (cur->right != nil_) stack.push_back(cur->right);
      destroy_node(cur);
    }
  }

  // обходы
  void print_in_order(node* x, std::ostream& os, bool& is_first) const {
    if (x == nil_) return;
    print_in_order(x->left, os, is_first);
    if (!is_first) os << ", ";
    os << x->data;
    is_first = false;
    print_in_order(x->right, os, is_first);
  }
  void collect_in_order_impl(node* x, DynamicArray<T>& out) const {
    if (x == nil_) return;
    collect_in_order_impl(x->left, out);
    out.push_back(x->data);
    collect_in_order_impl(x->right, out);
  }
  void collect_pre_order_impl(node* x, DynamicArray<T>& out) const {
    if (x == nil_) return;
    out.push_back(x->data);
    collect_pre_order_impl(x->left, out);
    collect_pre_order_impl(x->right, out);
  }

  // сериализация
  void serialize_node(node* x, std::ostringstream& out) const {
    if (x == nil_) {
      out << "(#)";
      return;
    }
    out << "(" << (x->color == Color::RED ? "R " : "B ") << x->data << " ";
    serialize_node(x->left, out);
    out << " ";
    serialize_node(x->right, out);
    out << ")";
  }
  static void skip_spaces(const std::string& s, size_t& pos) {
    while (pos < s.size() && s[pos] == ' ') ++pos;
  }
  node* deserialize_node(const std::string& s, size_t& pos) {
    skip_spaces(s, pos);
    if (pos >= s.size() || s[pos] != '(') return nil_;
    ++pos;
    skip_spaces(s, pos);
    if (pos < s.size() && s[pos] == '#') {
      ++pos;
      skip_spaces(s, pos);
      if (pos < s.size() && s[pos] == ')') ++pos;
      return nil_;
    }
    Color color = Color::BLACK;
    if (pos < s.size() && s[pos] == 'R') color = Color::RED;
    ++pos;
    skip_spaces(s, pos);
    size_t start = pos;
    while (pos < s.size() && s[pos] != ' ' && s[pos] != '(' && s[pos] != ')')
      ++pos;
    T value{};
    std::istringstream iss(s.substr(start, pos - start));
    iss >> value;
    node* left = deserialize_node(s, pos);
    node* right = deserialize_node(s, pos);
    skip_spaces(s, pos);
    if (pos < s.size() && s[pos] == ')') ++pos;
    node* n = make_node(value, color, left, right, nil_);
    if (left != nil_) left->parent = n;
    if (right != nil_) right->parent = n;
    ++count_;
    return n;
  }

  node* clone_tree(node* x, node* parent, node* nil_src, node* nil_dst) {
    if (x == nil_src) return nil_dst;
    node* n = make_node(x->data, x->color, nil_dst, nil_dst, parent);
    n->left = clone_tree(x->left, n, nil_src, nil_dst);
    n->right = clone_tree(x->right, n, nil_src, nil_dst);
    return n;
  }

 public:
  RBtree() { init_nil(); }

  RBtree(const RBtree& other) {
    init_nil();
    root_ = clone_tree(other.root_, nil_, other.nil_, nil_);
    count_ = other.count_;
  }
  RBtree& operator=(const RBtree& other) {
    if (this == &other) return *this;
    RBtree tmp(other);
    swap(tmp);
    return *this;
  }
  RBtree(RBtree&& other) noexcept
      : alloc_(std::move(other.alloc_)),
        nil_(other.nil_),
        root_(other.root_),
        count_(other.count_) {
    other.nil_ = other.root_ = nullptr;
    other.count_ = 0;
    other.init_nil();
  }
  RBtree& operator=(RBtree&& other) noexcept {
    if (this == &other) return *this;
    destroy_tree(root_);
    destroy_node(nil_);
    alloc_ = std::move(other.alloc_);
    nil_ = other.nil_;
    root_ = other.root_;
    count_ = other.count_;
    other.nil_ = other.root_ = nullptr;
    other.count_ = 0;
    other.init_nil();
    return *this;
  }
  ~RBtree() {
    destroy_tree(root_);
    if (nil_) destroy_node(nil_);
  }

  void swap(RBtree& other) noexcept {
    using std::swap;
    swap(root_, other.root_);
    swap(count_, other.count_);
    swap(alloc_, other.alloc_);
    swap(nil_, other.nil_);
  }

  void insert(const T& value) {
    node* z = make_node(value, Color::RED, nil_, nil_, nil_);
    node* y = nil_;
    node* x = root_;
    while (x != nil_) {
      y = x;
      x = (z->data < x->data) ? x->left : x->right;
    }
    z->parent = y;
    if (y == nil_)
      root_ = z;
    else if (z->data < y->data)
      y->left = z;
    else
      y->right = z;
    insert_fixup(z);
    ++count_;
  }

  bool remove(const T& key) {
    node* z = tree_search(root_, key);
    if (z == nil_) return false;
    node* y = z;
    Color y_original_color = y->color;
    node* x = nullptr;
    if (z->left == nil_) {
      x = z->right;
      transplant(z, z->right);
    } else if (z->right == nil_) {
      x = z->left;
      transplant(z, z->left);
    } else {
      y = tree_minimum(z->right);
      y_original_color = y->color;
      x = y->right;
      if (y != z->right) {
        transplant(y, y->right);
        y->right = z->right;
        y->right->parent = y;
      } else {
        x->parent = y;
      }
      transplant(z, y);
      y->left = z->left;
      y->left->parent = y;
      y->color = z->color;
    }
    if (y_original_color == Color::BLACK) delete_fixup(x);
    destroy_node(z);
    --count_;
    return true;
  }

  bool contains(const T& key) const { return tree_search(root_, key) != nil_; }

  bool is_empty() const { return root_ == nil_; }
  size_t size() const { return count_; }

  void print() const {
    std::cout << "[";
    bool is_first = true;
    print_in_order(root_, std::cout, is_first);
    std::cout << "]\n";
  }

  void collect_in_order(DynamicArray<T>& out) const {
    collect_in_order_impl(root_, out);
  }
  void collect_pre_order(DynamicArray<T>& out) const {
    collect_pre_order_impl(root_, out);
  }

  bool load(const std::string& s) {
    destroy_tree(root_);
    root_ = nil_;
    count_ = 0;
    if (s.empty()) return true;
    size_t pos = 0;
    root_ = deserialize_node(s, pos);
    if (root_ != nil_) root_->parent = nil_;
    return true;
  }
  std::string serialize() const {
    std::ostringstream oss;
    serialize_node(root_, oss);
    return oss.str();
  }

  template <typename U>
  friend std::ostream& operator<<(std::ostream& os, const RBtree<U>& t);

  std::string serialize_text() const { return serialize(); }
  static RBtree deserialize_text(const std::string& s) {
    RBtree t;
    t.load(s);
    return t;
  }

  void serialize_binary_impl(node* x, std::string& out) const {
    if (x == nil_) {
      out.push_back(0);
      return;
    }
    out.push_back(x->color == Color::RED ? 1 : 2);
    bin::write_value(out, x->data);
    serialize_binary_impl(x->left, out);
    serialize_binary_impl(x->right, out);
  }
  std::string serialize_binary() const {
    std::string out;
    uint64_t n = count_;
    out.append(reinterpret_cast<const char*>(&n), sizeof(n));
    serialize_binary_impl(root_, out);
    return out;
  }

  node* deserialize_binary_impl(const std::string& s, size_t& pos) {
    if (pos >= s.size()) throw std::runtime_error("bad binary RBtree");
    unsigned char flag = static_cast<unsigned char>(s[pos++]);
    if (flag == 0) return nil_;
    T value = bin::read_value<T>(s, pos);
    node* n = make_node(value, flag == 1 ? Color::RED : Color::BLACK, nil_,
                        nil_, nil_);
    n->left = deserialize_binary_impl(s, pos);
    n->right = deserialize_binary_impl(s, pos);
    if (n->left != nil_) n->left->parent = n;
    if (n->right != nil_) n->right->parent = n;
    return n;
  }
  static RBtree deserialize_binary(const std::string& s) {
    if (s.size() < sizeof(uint64_t))
      throw std::runtime_error("bad binary RBtree");
    uint64_t n = 0;
    memcpy(&n, s.data(), sizeof(n));
    RBtree t;
    size_t pos = sizeof(uint64_t);
    t.root_ = t.deserialize_binary_impl(s, pos);
    if (t.root_ != t.nil_) t.root_->parent = t.nil_;
    t.count_ = n;
    return t;
  }
};

template <typename T>
std::ostream& operator<<(std::ostream& os, const RBtree<T>& t) {
  os << "[";
  bool is_first = true;
  t.print_in_order(t.root_, os, is_first);
  os << "]\n";
  return os;
}