#pragma once

#include <cstddef>
#include <cstdint>
#include <cstring>
#include <functional>
#include <stdexcept>
#include <string>
#include <type_traits>
#include <utility>

#include "DynamicArray.hpp"
#include "SinglyLinkedList.hpp"
#include "binIO.hpp"


using std::size_t;

namespace hash {

    inline uint64_t fmix64(uint64_t h) noexcept {
        h ^= h >> 33; h *= 0xff51afd7ed558ccdULL;
        h ^= h >> 33; h *= 0xc4ceb9fe1a85ec53ULL;
        h ^= h >> 33;
        return h;
    }

    inline uint64_t hash_bytes(const unsigned char* data, size_t len) noexcept {
        uint64_t h = 1469598103934665603ULL;        // FNV offset_basis
        const uint64_t prime = 1099511628211ULL;
        for (size_t i = 0; i < len; ++i) { h ^= data[i]; h *= prime; }
        return fmix64(h);
    }

    inline uint64_t hash_key(const std::string& s) {
        return hash_bytes(reinterpret_cast<const unsigned char*>(s.data()), s.size());
    }

    inline uint64_t hash_key(uint64_t v) {
        unsigned char buf[sizeof(v)];
        std::memcpy(buf, &v, sizeof(v));
        return hash_bytes(buf, sizeof(v));
    }

    inline uint64_t hash_key(int32_t v)        { return hash_key(static_cast<uint64_t>(v)); }
    inline uint64_t hash_key(uint32_t v)   { return hash_key(static_cast<uint64_t>(v)); }
    inline uint64_t hash_key(int64_t v)       { return hash_key(static_cast<uint64_t>(v)); }

    // Перегрузка для double: нормализация -0.0 -> +0.0, затем байты
    inline uint64_t hash_key(double v) {
        if (v == 0) v = 0;                       // -0.0 -> +0.0
        unsigned char buf[sizeof(v)];
        std::memcpy(buf, &v, sizeof(v));
        return hash_bytes(buf, sizeof(v));
    }
    inline uint64_t hash_key(float v)  { return hash_key(static_cast<double>(v)); }
} // namespace hash

template <typename T>
class HashSet {
    using Bucket = SinglyLinkedList<T>;

    DynamicArray<Bucket> table_;
    size_t count_{0};

    static constexpr double max_load_factor_{0.75};
    static constexpr size_t min_capacity_{8};

    size_t bucket_index(const T& value, size_t cap) const {
        return static_cast<size_t>(hash::hash_key(value) & (cap - 1));
    }

    // пересоздаём таблицу и переносим все элементы
    void rehash(size_t new_cap) {
        if (new_cap < min_capacity_) new_cap = min_capacity_;
        DynamicArray<Bucket> new_table(new_cap);
        new_table.resize(new_cap);
        for (size_t i = 0; i < table_.size(); ++i) {
            Bucket& b = table_[i];

            while (!b.empty()) {
                T value = b.get(0);
                b.del_first();
                size_t idx = bucket_index(value, new_cap);
                new_table[idx].push_front(std::move(value));
            }
        }
        table_.swap(new_table);
    }

public:
    explicit HashSet(size_t cap = 16) {
        size_t c = cap > 0 ? cap : min_capacity_;
        table_.resize(c);
    }

    HashSet(const HashSet& other) : table_(other.table_), count_(other.count_) {}
    HashSet& operator=(const HashSet& other) {
        if (this == &other) return *this;
        table_ = other.table_;
        count_ = other.count_;
        return *this;
    }

    HashSet(HashSet&& other) noexcept
        : table_(std::move(other.table_)), count_(other.count_) {
        other.count_ = 0;
    }
    HashSet& operator=(HashSet&& other) noexcept {
        if (this == &other) return *this;
        table_ = std::move(other.table_);
        count_ = other.count_;
        other.count_ = 0;
        return *this;
    }

    ~HashSet() = default;

    void swap(HashSet& other) noexcept {
        table_.swap(other.table_);
        std::swap(count_, other.count_);
    }

    // возвращает true, если элемент добавлен
    bool insert(const T& value) {
        if (static_cast<double>(count_ + 1) / table_.size() > max_load_factor_)
            rehash(table_.size() * 2);
        size_t idx = bucket_index(value, table_.size());
        Bucket& b = table_[idx];
        if (b.find(value) != b.size()) return false;   // дубликат
        b.push_front(value);
        ++count_;
        return true;
    }

    // возвращает true, если элемент был
    bool erase(const T& value) {
        if (table_.empty()) return false;
        size_t idx = bucket_index(value, table_.size());
        Bucket& b = table_[idx];
        if (b.find(value) == b.size()) return false;
        b.del_value(value);
        --count_;
        return true;
    }

    // проверка наличия
    bool contains(const T& value) const {
        if (table_.empty()) return false;
        size_t idx = bucket_index(value, table_.size());
        const Bucket& b = table_[idx];
        return b.find(value) != b.size();
    }

    size_t size() const { return count_; }
    bool empty() const { return count_ == 0; }

    double load_factor() const {
        return table_.empty() ? 0.0
                              : static_cast<double>(count_) / table_.size();
    }

    // сбор всех элементов в out
    void collect(DynamicArray<T>& out) const {
        for (size_t i = 0; i < table_.size(); ++i) {
            const Bucket& b = table_[i];
            for (size_t j = 0; j < b.size(); ++j)
                out.push_back(b.get(j));
        }
    }

    std::string serialize_text() const {
        std::ostringstream oss;
        oss << count_;
        for (size_t i = 0; i < table_.size(); ++i) {
            const Bucket& b = table_[i];
            for (size_t j = 0; j < b.size(); ++j) oss << ' ' << b.get(j);
        }
        return oss.str();
    }
    static HashSet deserialize_text(const std::string& s) {
        std::istringstream iss(s);
        size_t n = 0; iss >> n;
        HashSet result(n * 2);
        for (size_t i = 0; i < n; ++i) { T v{}; iss >> v; result.insert(std::move(v)); }
        return result;
    }

    std::string serialize_binary() const {
        std::string out;
        uint64_t n = count_;
        out.append(reinterpret_cast<const char*>(&n), sizeof(n));
        for (size_t i = 0; i < table_.size(); ++i) {
            const Bucket& b = table_[i];
            for (size_t j = 0; j < b.size(); ++j) bin::write_value(out, b.get(j));
        }
        return out;
    }
    static HashSet deserialize_binary(const std::string& s) {
        size_t pos = 0;
        uint64_t n = bin::read_u64(s, pos);
        HashSet result(static_cast<size_t>(n) * 2 + 8);
        for (uint64_t i = 0; i < n; ++i) result.insert(bin::read_value<T>(s, pos));
        return result;
    }
};

template <typename T>
void swap(HashSet<T>& a, HashSet<T>& b) noexcept { a.swap(b); }