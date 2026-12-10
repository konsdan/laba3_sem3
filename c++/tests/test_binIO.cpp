#include <gtest/gtest.h>
#include "binIO.hpp"
#include <string>

TEST(BinIO, Arith) {
    std::string out;
    bin::write_value(out, 42);
    bin::write_value(out, 3.14);
    size_t pos = 0;
    EXPECT_EQ(bin::read_value<int>(out, pos), 42);
    EXPECT_DOUBLE_EQ(bin::read_value<double>(out, pos), 3.14);
}

TEST(BinIO, String) {
    std::string out;
    bin::write_value(out, std::string("hello"));
    size_t pos = 0;
    EXPECT_EQ(bin::read_value<std::string>(out, pos), "hello");
}

TEST(BinIO, Eof) {
    std::string out;
    bin::write_u64(out, 5);
    size_t pos = 0;
    EXPECT_EQ(bin::read_u64(out, pos), 5u);
    EXPECT_THROW(bin::read_u64(out, pos), std::runtime_error);

    std::string s = "ab";
    size_t p = 0;
    bin::write_u64(s, 100);
    p = 0;
    EXPECT_THROW(bin::read_value<std::string>(s, p), std::runtime_error);

    std::string tiny;
    size_t q = 0;
    EXPECT_THROW(bin::read_value<int>(tiny, q), std::runtime_error);
}