#include <gtest/gtest.h>
#include <sstream>
#include "../structures/avl_tree.h"

static std::string inorder(const AVLTree& tree) {
    std::ostringstream out;
    tree.printInorder(out);
    return out.str();
}

static std::string preorder(const AVLTree& tree) {
    std::ostringstream out;
    tree.printPreorder(out);
    return out.str();
}

TEST(AVLTree, NewTreeIsEmpty) {
    AVLTree tree;
    EXPECT_TRUE(tree.empty());
    EXPECT_EQ(tree.size(), 0);
    EXPECT_EQ(tree.height(), 0);
    EXPECT_EQ(inorder(tree), "[]");
}

TEST(AVLTree, InsertAndFind) {
    AVLTree tree;
    EXPECT_TRUE(tree.insert("5"));
    EXPECT_TRUE(tree.insert("3"));
    EXPECT_FALSE(tree.insert("5"));
    EXPECT_EQ(tree.size(), 2);
    EXPECT_TRUE(tree.find("3"));
    EXPECT_FALSE(tree.find("4"));
    EXPECT_FALSE(tree.find("9"));
}

// четыре случая поворотов: после каждого корень "2"
TEST(AVLTree, RotateRight) {
    AVLTree tree = {"3", "2", "1"};
    EXPECT_EQ(preorder(tree), "[2, 1, 3]");
    EXPECT_EQ(tree.height(), 2);
}

TEST(AVLTree, RotateLeft) {
    AVLTree tree = {"1", "2", "3"};
    EXPECT_EQ(preorder(tree), "[2, 1, 3]");
}

TEST(AVLTree, RotateLeftRight) {
    AVLTree tree = {"3", "1", "2"};
    EXPECT_EQ(preorder(tree), "[2, 1, 3]");
}

TEST(AVLTree, RotateRightLeft) {
    AVLTree tree = {"1", "3", "2"};
    EXPECT_EQ(preorder(tree), "[2, 1, 3]");
}

TEST(AVLTree, StaysBalanced) {
    AVLTree tree;
    for (int i = 1; i <= 100; ++i) {
        tree.insert(std::to_string(i));
    }
    EXPECT_EQ(tree.size(), 100);
    EXPECT_LE(tree.height(), 8);
}

TEST(AVLTree, NumbersCompareAsNumbers) {
    AVLTree tree = {"b", "10", "9", "a", "-5", "-0", "0", "007"};
    EXPECT_EQ(inorder(tree), "[-5, -0, 0, 007, 9, 10, a, b]");
}

TEST(AVLTree, NegativeNumbers) {
    AVLTree tree = {"-1", "-20", "3"};
    EXPECT_EQ(inorder(tree), "[-20, -1, 3]");
    EXPECT_FALSE(tree.find("-"));
    tree.insert("-");
    EXPECT_TRUE(tree.find("-"));
}

TEST(AVLTree, RemoveLeafAndOneChild) {
    AVLTree tree = {"2", "1", "3", "4"};
    EXPECT_TRUE(tree.remove("4"));
    EXPECT_TRUE(tree.remove("3"));
    EXPECT_EQ(inorder(tree), "[1, 2]");
    EXPECT_FALSE(tree.remove("9"));
    EXPECT_FALSE(tree.remove("0"));
    EXPECT_EQ(tree.size(), 2);
}

TEST(AVLTree, RemoveWithTwoChildren) {
    AVLTree tree = {"4", "2", "6", "1", "3", "5", "7"};
    EXPECT_TRUE(tree.remove("4"));
    EXPECT_FALSE(tree.find("4"));
    EXPECT_EQ(inorder(tree), "[1, 2, 3, 5, 6, 7]");
}

TEST(AVLTree, RemoveCausesRebalance) {
    AVLTree tree = {"2", "1", "3", "4"};
    tree.remove("1");
    EXPECT_EQ(preorder(tree), "[3, 2, 4]");
}

TEST(AVLTree, Traversals) {
    AVLTree tree = {"2", "1", "3"};
    std::ostringstream post;
    tree.printPostorder(post);
    EXPECT_EQ(post.str(), "[1, 3, 2]");

    std::ostringstream level;
    tree.printLevelOrder(level);
    EXPECT_EQ(level.str(), "[2, 1, 3]");

    AVLTree empty;
    std::ostringstream emptyLevel;
    empty.printLevelOrder(emptyLevel);
    EXPECT_EQ(emptyLevel.str(), "[]");
}

TEST(AVLTree, CopyAndAssign) {
    AVLTree tree = {"1", "2", "3"};
    AVLTree copy(tree);
    copy.insert("4");
    EXPECT_EQ(tree.size(), 3);

    AVLTree other = {"9"};
    other = tree;
    EXPECT_EQ(inorder(other), "[1, 2, 3]");

    AVLTree& same = other;
    other = same;
    EXPECT_EQ(other.size(), 3);
}

TEST(AVLTree, Clear) {
    AVLTree tree = {"1", "2"};
    tree.clear();
    EXPECT_TRUE(tree.empty());
}

TEST(AVLTree, TypeAndPrint) {
    AVLTree tree = {"2", "1"};
    EXPECT_EQ(tree.type(), 'T');
    std::ostringstream out;
    tree.print(out);
    EXPECT_EQ(out.str(), "[1, 2]");
}

TEST(AVLTree, SerializeAndDeserialize) {
    AVLTree tree = {"4", "2", "6", "1", "3"};
    AVLTree copy;
    copy.deserialize(tree.serialize());
    EXPECT_EQ(preorder(copy), preorder(tree));
    EXPECT_EQ(copy.size(), 5);
}

TEST(AVLTree, DeserializeUnbalancedRebuilds) {
    AVLTree tree;
    tree.deserialize("1 2 3");
    EXPECT_EQ(preorder(tree), "[2, 1, 3]");
}

TEST(AVLTree, DeserializeBrokenOrderRebuilds) {
    AVLTree tree;
    tree.deserialize("2 3 1");
    EXPECT_EQ(tree.size(), 3);
    EXPECT_EQ(inorder(tree), "[1, 2, 3]");
}
