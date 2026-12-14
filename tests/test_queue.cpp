#include <gtest/gtest.h>
#include <sstream>
#include "../structures/queue.h"

TEST(Queue, NewQueueIsEmpty) {
    Queue q;
    EXPECT_TRUE(q.empty());
    EXPECT_EQ(q.size(), 0);
}

TEST(Queue, PushAndFront) {
    Queue q;
    q.push("a");
    q.push("b");
    EXPECT_EQ(q.front(), "a");
    EXPECT_EQ(q.size(), 2);
}

TEST(Queue, PopReturnsFirstPushed) {
    Queue q = {"a", "b", "c"};
    EXPECT_EQ(q.pop(), "a");
    EXPECT_EQ(q.pop(), "b");
    EXPECT_EQ(q.pop(), "c");
    EXPECT_TRUE(q.empty());
}

TEST(Queue, PopEmptyThrows) {
    Queue q;
    EXPECT_THROW(q.pop(), std::out_of_range);
}

TEST(Queue, FrontEmptyThrows) {
    Queue q;
    EXPECT_THROW(q.front(), std::out_of_range);
}

TEST(Queue, Clear) {
    Queue q = {"a", "b"};
    q.clear();
    EXPECT_TRUE(q.empty());
}

TEST(Queue, TypeAndPrint) {
    Queue q = {"a", "b"};
    EXPECT_EQ(q.type(), 'Q');
    std::ostringstream out;
    q.print(out);
    EXPECT_EQ(out.str(), "[a, b]");
}

TEST(Queue, SerializeAndDeserialize) {
    Queue q = {"a", "b", "c"};
    Queue copy;
    copy.deserialize(q.serialize());
    EXPECT_EQ(copy.pop(), "a");
    EXPECT_EQ(copy.pop(), "b");
    EXPECT_EQ(copy.pop(), "c");
}
