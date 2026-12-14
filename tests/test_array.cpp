#include <gtest/gtest.h>
#include <sstream>
#include "../structures/array.h"

TEST(Array, Constructors) {
    Array empty;
    EXPECT_EQ(empty.size(), 0);

    Array blank(3);
    EXPECT_EQ(blank.size(), 3);
    EXPECT_EQ(blank.get(0), "");

    Array filled(2, "x");
    EXPECT_EQ(filled.get(1), "x");

    Array list = {"a", "b"};
    EXPECT_EQ(list.size(), 2);
    EXPECT_EQ(list.get(0), "a");
}

TEST(Array, PushBackGrows) {
    Array a;
    for (int i = 0; i < 10; ++i) {
        a.pushBack(std::to_string(i));
    }
    EXPECT_EQ(a.size(), 10);
    EXPECT_EQ(a.get(9), "9");
}

TEST(Array, Insert) {
    Array a = {"a", "c"};
    a.insert(1, "b");
    a.insert(0, "start");
    a.insert(4, "end");
    std::ostringstream out;
    out << a;
    EXPECT_EQ(out.str(), "[start, a, b, c, end]");
}

TEST(Array, InsertIntoEmpty) {
    Array a;
    a.insert(0, "x");
    EXPECT_EQ(a.get(0), "x");
}

TEST(Array, InsertOutOfRangeThrows) {
    Array a = {"a"};
    EXPECT_THROW(a.insert(5, "x"), std::out_of_range);
}

TEST(Array, SetAndGet) {
    Array a = {"a", "b"};
    a.set(1, "z");
    EXPECT_EQ(a.get(1), "z");
    EXPECT_THROW(a.get(2), std::out_of_range);
    EXPECT_THROW(a.set(2, "x"), std::out_of_range);
}

TEST(Array, Remove) {
    Array a = {"a", "b", "c"};
    a.remove(1);
    EXPECT_EQ(a.size(), 2);
    EXPECT_EQ(a.get(1), "c");
    EXPECT_THROW(a.remove(5), std::out_of_range);
}

TEST(Array, CopyAndAssign) {
    Array a = {"a", "b"};
    Array copy(a);
    copy.set(0, "z");
    EXPECT_EQ(a.get(0), "a");

    Array other;
    other = a;
    EXPECT_EQ(other.size(), 2);

    Array& same = other;
    other = same;
    EXPECT_EQ(other.get(1), "b");

    Array empty;
    other = empty;
    EXPECT_EQ(other.size(), 0);
}

TEST(Array, TypeAndPrint) {
    Array a = {"a", "b"};
    EXPECT_EQ(a.type(), 'M');
    std::ostringstream out;
    a.print(out);
    EXPECT_EQ(out.str(), "[a, b]");
}

TEST(Array, SerializeAndDeserialize) {
    Array a = {"hello world", "", "x"};
    Array copy = {"old"};
    copy.deserialize(a.serialize());
    EXPECT_EQ(copy.size(), 3);
    EXPECT_EQ(copy.get(0), "hello world");
    EXPECT_EQ(copy.get(1), "");
    EXPECT_EQ(copy.get(2), "x");
}
