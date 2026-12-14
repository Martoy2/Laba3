#include <gtest/gtest.h>
#include <sstream>
#include "../structures/stack.h"

TEST(Stack, NewStackIsEmpty) {
    Stack s;
    EXPECT_TRUE(s.empty());
    EXPECT_EQ(s.size(), 0);
}

TEST(Stack, PushAndTop) {
    Stack s;
    s.push("a");
    s.push("b");
    EXPECT_EQ(s.top(), "b");
    EXPECT_EQ(s.size(), 2);
}

TEST(Stack, PopReturnsLastPushed) {
    Stack s = {"a", "b", "c"};
    EXPECT_EQ(s.pop(), "c");
    EXPECT_EQ(s.pop(), "b");
    EXPECT_EQ(s.pop(), "a");
    EXPECT_TRUE(s.empty());
}

TEST(Stack, PopEmptyThrows) {
    Stack s;
    EXPECT_THROW(s.pop(), std::out_of_range);
}

TEST(Stack, TopEmptyThrows) {
    Stack s;
    EXPECT_THROW(s.top(), std::out_of_range);
}

TEST(Stack, Clear) {
    Stack s = {"a", "b"};
    s.clear();
    EXPECT_TRUE(s.empty());
}

TEST(Stack, Type) {
    Stack s;
    EXPECT_EQ(s.type(), 'S');
}

TEST(Stack, Print) {
    Stack s = {"a", "b"};
    std::ostringstream out;
    s.print(out);
    EXPECT_EQ(out.str(), "[b, a]");
}

TEST(Stack, SerializeAndDeserialize) {
    Stack s = {"a", "b", "c"};
    Stack copy;
    copy.deserialize(s.serialize());
    EXPECT_EQ(copy.size(), 3);
    EXPECT_EQ(copy.pop(), "c");
    EXPECT_EQ(copy.pop(), "b");
    EXPECT_EQ(copy.pop(), "a");
}
