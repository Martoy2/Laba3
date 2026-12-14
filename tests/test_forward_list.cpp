#include <gtest/gtest.h>
#include <sstream>
#include "../structures/forward_list.h"

static std::string text(const ForwardList& list) {
    std::ostringstream out;
    out << list;
    return out.str();
}

TEST(ForwardList, NewListIsEmpty) {
    ForwardList list;
    EXPECT_TRUE(list.empty());
    EXPECT_EQ(list.size(), 0);
    EXPECT_THROW(list.front(), std::out_of_range);
    EXPECT_THROW(list.back(), std::out_of_range);
}

TEST(ForwardList, PushFrontAndBack) {
    ForwardList list;
    list.pushFront("b");
    list.pushFront("a");
    list.pushBack("c");
    EXPECT_EQ(text(list), "[a, b, c]");
    EXPECT_EQ(list.front(), "a");
    EXPECT_EQ(list.back(), "c");
}

TEST(ForwardList, InsertBefore) {
    ForwardList list = {"b", "d"};
    list.insertBefore("b", "a");
    list.insertBefore("d", "c");
    EXPECT_EQ(text(list), "[a, b, c, d]");
    EXPECT_THROW(list.insertBefore("x", "y"), std::invalid_argument);

    ForwardList empty;
    EXPECT_THROW(empty.insertBefore("x", "y"), std::invalid_argument);
}

TEST(ForwardList, InsertAfter) {
    ForwardList list = {"a", "c"};
    list.insertAfter("a", "b");
    list.insertAfter("c", "d");
    EXPECT_EQ(text(list), "[a, b, c, d]");
    EXPECT_EQ(list.back(), "d");
    EXPECT_THROW(list.insertAfter("x", "y"), std::invalid_argument);
}

TEST(ForwardList, PopFront) {
    ForwardList list = {"a", "b"};
    list.popFront();
    EXPECT_EQ(list.front(), "b");
    list.popFront();
    EXPECT_TRUE(list.empty());
    EXPECT_THROW(list.popFront(), std::out_of_range);
}

TEST(ForwardList, PopBack) {
    ForwardList list = {"a", "b", "c"};
    list.popBack();
    EXPECT_EQ(list.back(), "b");
    list.popBack();
    list.popBack();
    EXPECT_TRUE(list.empty());
    EXPECT_THROW(list.popBack(), std::out_of_range);
}

TEST(ForwardList, RemoveBefore) {
    ForwardList list = {"a", "b", "c", "d"};
    list.removeBefore("b");
    EXPECT_EQ(text(list), "[b, c, d]");
    list.removeBefore("d");
    EXPECT_EQ(text(list), "[b, d]");
    EXPECT_THROW(list.removeBefore("b"), std::invalid_argument);
    EXPECT_THROW(list.removeBefore("x"), std::invalid_argument);

    ForwardList empty;
    EXPECT_THROW(empty.removeBefore("x"), std::invalid_argument);
}

TEST(ForwardList, RemoveAfter) {
    ForwardList list = {"a", "b", "c"};
    list.removeAfter("a");
    EXPECT_EQ(text(list), "[a, c]");
    list.removeAfter("a");
    EXPECT_EQ(list.back(), "a");
    EXPECT_THROW(list.removeAfter("a"), std::invalid_argument);
    EXPECT_THROW(list.removeAfter("x"), std::invalid_argument);
}

TEST(ForwardList, RemoveValue) {
    ForwardList list = {"a", "b", "c"};
    list.removeValue("a");
    list.removeValue("c");
    EXPECT_EQ(text(list), "[b]");
    EXPECT_EQ(list.back(), "b");
    EXPECT_THROW(list.removeValue("x"), std::invalid_argument);
    list.removeValue("b");
    EXPECT_THROW(list.removeValue("b"), std::invalid_argument);
}

TEST(ForwardList, RemoveValueInMiddle) {
    ForwardList list = {"a", "b", "c"};
    list.removeValue("b");
    EXPECT_EQ(text(list), "[a, c]");
}

TEST(ForwardList, Find) {
    ForwardList list = {"a", "b"};
    EXPECT_TRUE(list.find("b"));
    EXPECT_FALSE(list.find("x"));
}

TEST(ForwardList, CopyAndAssign) {
    ForwardList list = {"a", "b"};
    ForwardList copy(list);
    copy.pushBack("c");
    EXPECT_EQ(list.size(), 2);

    ForwardList other = {"x"};
    other = list;
    EXPECT_EQ(text(other), "[a, b]");

    ForwardList& same = other;
    other = same;
    EXPECT_EQ(other.size(), 2);
}

TEST(ForwardList, Clear) {
    ForwardList list = {"a", "b"};
    list.clear();
    EXPECT_TRUE(list.empty());
}

TEST(ForwardList, PrintAndReverse) {
    ForwardList list = {"a", "b", "c"};
    EXPECT_EQ(list.type(), 'F');

    std::ostringstream out;
    list.print(out);
    EXPECT_EQ(out.str(), "[a, b, c]");

    std::ostringstream reversed;
    list.printReverse(reversed);
    EXPECT_EQ(reversed.str(), "[c, b, a]");
}

TEST(ForwardList, SerializeAndDeserialize) {
    ForwardList list = {"a b", "c"};
    ForwardList copy = {"old"};
    copy.deserialize(list.serialize());
    EXPECT_EQ(copy.size(), 2);
    EXPECT_EQ(copy.front(), "a b");
}
