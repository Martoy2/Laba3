#include <gtest/gtest.h>
#include <sstream>
#include "../structures/hash_set.h"

TEST(HashSet, NewSetIsEmpty) {
    HashSet set;
    EXPECT_TRUE(set.empty());
    EXPECT_EQ(set.size(), 0);
}

TEST(HashSet, AddAndContains) {
    HashSet set;
    EXPECT_TRUE(set.add("a"));
    EXPECT_FALSE(set.add("a"));
    EXPECT_TRUE(set.contains("a"));
    EXPECT_FALSE(set.contains("b"));
    EXPECT_EQ(set.size(), 1);
}

TEST(HashSet, Remove) {
    HashSet set = {"a", "b"};
    EXPECT_TRUE(set.remove("a"));
    EXPECT_FALSE(set.remove("a"));
    EXPECT_FALSE(set.contains("a"));
    EXPECT_EQ(set.size(), 1);
}

TEST(HashSet, Rehash) {
    HashSet set;
    for (int i = 0; i < 100; ++i) {
        set.add(std::to_string(i));
    }
    EXPECT_EQ(set.size(), 100);
    for (int i = 0; i < 100; ++i) {
        EXPECT_TRUE(set.contains(std::to_string(i)));
    }
}

TEST(HashSet, CopyAndAssign) {
    HashSet set = {"a", "b"};
    HashSet copy(set);
    copy.add("c");
    EXPECT_FALSE(set.contains("c"));

    HashSet other = {"x"};
    other = set;
    EXPECT_TRUE(other.contains("a"));
    EXPECT_FALSE(other.contains("x"));

    HashSet& same = other;
    other = same;
    EXPECT_EQ(other.size(), 2);
}

TEST(HashSet, Clear) {
    HashSet set = {"a", "b"};
    set.clear();
    EXPECT_TRUE(set.empty());
    EXPECT_FALSE(set.contains("a"));
}

TEST(HashSet, TypeAndPrint) {
    HashSet set = {"a"};
    EXPECT_EQ(set.type(), 'H');
    std::ostringstream out;
    set.print(out);
    EXPECT_EQ(out.str(), "{a}");

    HashSet two = {"a", "b"};
    std::ostringstream outTwo;
    outTwo << two;
    EXPECT_TRUE(outTwo.str() == "{a, b}" || outTwo.str() == "{b, a}");
}

TEST(HashSet, SerializeAndDeserialize) {
    HashSet set = {"a", "b c", "d"};
    HashSet copy = {"old"};
    copy.deserialize(set.serialize());
    EXPECT_EQ(copy.size(), 3);
    EXPECT_TRUE(copy.contains("b c"));
    EXPECT_FALSE(copy.contains("old"));
}
