#pragma once

#include <cstring>

namespace bin {

inline void write_u64(std::string& out, uint64_t v) {
  out.append(reinterpret_cast<const char*>(&v), sizeof(v));
}
inline uint64_t read_u64(const std::string& s, size_t& pos) {
  if (pos + sizeof(uint64_t) > s.size()) throw std::runtime_error("bin: eof");
  uint64_t v = 0;
  memcpy(&v, s.data() + pos, sizeof(v));
  pos += sizeof(v);
  return v;
}

template <typename T>
T read_value(const std::string& s, size_t& pos) {
  if constexpr (std::is_arithmetic_v<T>) {
    if (pos + sizeof(T) > s.size()) throw std::runtime_error("bin: eof");
    T v{};
    memcpy(&v, s.data() + pos, sizeof(T));
    pos += sizeof(T);
    return v;
  } else if constexpr (std::is_same_v<T, std::string>) {
    uint64_t n = read_u64(s, pos);
    if (pos + n > s.size()) throw std::runtime_error("bin: eof");
    std::string v(s.data() + pos, n);
    pos += n;
    return v;
  } else {
    static_assert(std::is_arithmetic_v<T> || std::is_same_v<T, std::string>,
                  "bin::read_value: unsupported T");
  }
}

template <typename T>
void write_value(std::string& out, const T& v) {
  if constexpr (std::is_arithmetic_v<T>) {
    out.append(reinterpret_cast<const char*>(&v), sizeof(T));
  } else if constexpr (std::is_same_v<T, std::string>) {
    write_u64(out, v.size());
    out.append(v);
  } else {
    static_assert(std::is_arithmetic_v<T> || std::is_same_v<T, std::string>,
                  "bin::write_value: unsupported T");
  }
}

}  // namespace bin