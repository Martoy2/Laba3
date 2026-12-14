#include <gtest/gtest.h>
#include <sstream>
#include "../structures/doubly_list.h"

static std::string text(const DoublyList& list) {
    std::ostringstream out;
    out << list;
    return out.str();
}

TEST(DoublyList, NewListIsEmpty) {
    DoublyList list;
    EXPECT_TRUE(list.empty());
    EXPECT_EQ(list.size(), 0);
    EXPECT_THROW(list.front(), std::out_of_range);
    EXPECT_THROW(list.back(), std::out_of_range);
}

TEST(DoublyList, PushFrontAndBack) {
    DoublyList list;
    list.pushFront("b");
    list.pushFront("a");
    list.pushBack("c");
    EXPECT_EQ(text(list), "[a, b, c]");
    EXPECT_EQ(list.front(), "a");
    EXPECT_EQ(list.back(), "c");

    DoublyList other;
    other.pushBack("x");
    EXPECT_EQ(other.front(), "x");
}

TEST(DoublyList, InsertBefore) {
    DoublyList list = {"b", "d"};
    list.insertBefore("b", "a");
    list.insertBefore("d", "c");
    EXPECT_EQ(text(list), "[a, b, c, d]");
    EXPECT_THROW(list.insertBefore("x", "y"), std::invalid_argument);
}

TEST(DoublyList, InsertAfter) {
    DoublyList list = {"a", "c"};
    list.insertAfter("a", "b");
    list.insertAfter("c", "d");
    EXPECT_EQ(text(list), "[a, b, c, d]");
    EXPECT_EQ(list.back(), "d");
    EXPECT_THROW(list.insertAfter("x", "y"), std::invalid_argument);
}

TEST(DoublyList, PopFrontAndBack) {
    DoublyList list = {"a", "b", "c"};
    list.popFront();
    list.popBack();
    EXPECT_EQ(text(list), "[b]");
    list.popBack();
    EXPECT_TRUE(list.empty());
    EXPECT_THROW(list.popFront(), std::out_of_range);
    EXPECT_THROW(list.popBack(), std::out_of_range);
}

TEST(DoublyList, RemoveBefore) {
    DoublyList list = {"a", "b", "c"};
    list.removeBefore("c");
    EXPECT_EQ(text(list), "[a, c]");
    EXPECT_THROW(list.removeBefore("a"), std::invalid_argument);
    EXPECT_THROW(list.removeBefore("x"), std::invalid_argument);
}

TEST(DoublyList, RemoveAfter) {
    DoublyList list = {"a", "b", "c"};
    list.removeAfter("a");
    EXPECT_EQ(text(list), "[a, c]");
    EXPECT_THROW(list.removeAfter("c"), std::invalid_argument);
    EXPECT_THROW(list.removeAfter("x"), std::invalid_argument);
}

TEST(DoublyList, RemoveValue) {
    DoublyList list = {"a", "b", "c"};
    list.removeValue("b");
    EXPECT_EQ(text(list), "[a, c]");
    list.removeValue("a");
    list.removeValue("c");
    EXPECT_TRUE(list.empty());
    EXPECT_THROW(list.removeValue("a"), std::invalid_argument);
}

TEST(DoublyList, Find) {
    DoublyList list = {"a", "b"};
    EXPECT_TRUE(list.find("a"));
    EXPECT_FALSE(list.find("x"));
}

TEST(DoublyList, CopyAndAssign) {
    DoublyList list = {"a", "b"};
    DoublyList copy(list);
    copy.pushBack("c");
    EXPECT_EQ(list.size(), 2);

    DoublyList other = {"x"};
    other = list;
    EXPECT_EQ(text(other), "[a, b]");

    DoublyList& same = other;
    other = same;
    EXPECT_EQ(other.size(), 2);
}

TEST(DoublyList, Clear) {
    DoublyList list = {"a", "b"};
    list.clear();
    EXPECT_TRUE(list.empty());
}

TEST(DoublyList, PrintAndReverse) {
    DoublyList list = {"a", "b", "c"};
    EXPECT_EQ(list.type(), 'L');

    std::ostringstream out;
    list.print(out);
    EXPECT_EQ(out.str(), "[a, b, c]");

    std::ostringstream reversed;
    list.printReverse(reversed);
    EXPECT_EQ(reversed.str(), "[c, b, a]");
}

TEST(DoublyList, SerializeAndDeserialize) {
    DoublyList list = {"a b", "c"};
    DoublyList copy = {"old"};
    copy.deserialize(list.serialize());
    EXPECT_EQ(copy.size(), 2);
    EXPECT_EQ(copy.front(), "a b");
    EXPECT_EQ(copy.back(), "c");
}
