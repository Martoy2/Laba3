#include <gtest/gtest.h>
#include <sstream>
#include "../structures/binary.h"
#include "../structures/array.h"
#include "../structures/forward_list.h"
#include "../structures/doubly_list.h"
#include "../structures/stack.h"
#include "../structures/queue.h"
#include "../structures/avl_tree.h"
#include "../structures/hash_set.h"

template <typename T>
static T roundTrip(const T& original) {
    std::stringstream buffer(std::ios::in | std::ios::out | std::ios::binary);
    saveBinary(buffer, original);
    T loaded;
    loadBinary(buffer, loaded);
    return loaded;
}

TEST(Binary, Format) {
    Array a = {"ab"};
    std::ostringstream out(std::ios::binary);
    saveBinary(out, a);
    std::string expected = std::string("M") + std::string("\x01\x00\x00\x00", 4)
                         + std::string("\x02\x00\x00\x00", 4) + "ab";
    EXPECT_EQ(out.str(), expected);
}

TEST(Binary, Array) {
    Array a = {"hello world", "", "x"};
    Array loaded = roundTrip(a);
    EXPECT_EQ(loaded.size(), 3);
    EXPECT_EQ(loaded.get(0), "hello world");
    EXPECT_EQ(loaded.get(1), "");
}

TEST(Binary, Lists) {
    ForwardList forward = {"a", "b c"};
    EXPECT_EQ(roundTrip(forward).back(), "b c");

    DoublyList doubly = {"a", "b"};
    EXPECT_EQ(roundTrip(doubly).size(), 2);
}

TEST(Binary, StackAndQueue) {
    Stack s = {"a", "b"};
    EXPECT_EQ(roundTrip(s).top(), "b");

    Queue q = {"a", "b"};
    EXPECT_EQ(roundTrip(q).front(), "a");
}

TEST(Binary, TreeAndSet) {
    AVLTree tree = {"4", "2", "6", "1"};
    AVLTree loadedTree = roundTrip(tree);
    std::ostringstream a, b;
    tree.printPreorder(a);
    loadedTree.printPreorder(b);
    EXPECT_EQ(a.str(), b.str());

    HashSet set = {"a", "b"};
    EXPECT_TRUE(roundTrip(set).contains("b"));
}

TEST(Binary, EmptyContainer) {
    Array empty;
    EXPECT_EQ(roundTrip(empty).size(), 0);
}

TEST(Binary, WrongTypeThrows) {
    std::stringstream buffer;
    saveBinary(buffer, Array{"a"});
    Stack s;
    EXPECT_THROW(loadBinary(buffer, s), std::runtime_error);

    std::stringstream empty;
    EXPECT_THROW(loadBinary(empty, s), std::runtime_error);
}

TEST(Binary, TruncatedThrows) {
    std::stringstream buffer;
    saveBinary(buffer, Array{"hello"});
    std::string data = buffer.str();

    std::stringstream noValue(data.substr(0, data.size() - 2));
    Array a;
    EXPECT_THROW(loadBinary(noValue, a), std::runtime_error);

    std::stringstream noCount(data.substr(0, 3));
    EXPECT_THROW(loadBinary(noCount, a), std::runtime_error);
}
