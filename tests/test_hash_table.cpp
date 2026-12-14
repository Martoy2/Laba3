#include <gtest/gtest.h>
#include "../structures/hash_table.h"

TEST(HashTable, InsertAndFind) {
    HashTable<int> table;
    EXPECT_TRUE(table.insert("a", 1));
    EXPECT_TRUE(table.insert("b", 2));
    EXPECT_EQ(table.size(), 2);
    ASSERT_NE(table.find("a"), nullptr);
    EXPECT_EQ(*table.find("a"), 1);
    EXPECT_EQ(table.find("x"), nullptr);
}

TEST(HashTable, InsertSameKeyUpdates) {
    HashTable<int> table;
    table.insert("a", 1);
    EXPECT_FALSE(table.insert("a", 5));
    EXPECT_EQ(*table.find("a"), 5);
    EXPECT_EQ(table.size(), 1);
}

TEST(HashTable, Remove) {
    HashTable<int> table;
    table.insert("a", 1);
    EXPECT_TRUE(table.remove("a"));
    EXPECT_FALSE(table.remove("a"));
    EXPECT_EQ(table.find("a"), nullptr);
    EXPECT_EQ(table.size(), 0);
}

TEST(HashTable, DeletedCellIsReused) {
    HashTable<int> table(Probing::Linear);
    table.insert("a", 1);
    table.insert("b", 2);
    table.remove("a");
    EXPECT_EQ(*table.find("b"), 2);
    table.insert("a", 3);
    EXPECT_EQ(*table.find("a"), 3);
    EXPECT_EQ(table.size(), 2);
}

TEST(HashTable, GrowsWhenFull) {
    HashTable<int> table(Probing::Double, 11);
    EXPECT_EQ(table.capacity(), 11);
    for (int i = 0; i < 50; ++i) {
        table.insert("key" + std::to_string(i), i);
    }
    EXPECT_EQ(table.size(), 50);
    EXPECT_GT(table.capacity(), 50);
    EXPECT_LE(table.loadFactor(), 0.7);
    for (int i = 0; i < 50; ++i) {
        EXPECT_EQ(*table.find("key" + std::to_string(i)), i);
    }
}

TEST(HashTable, LinearProbing) {
    HashTable<int> table(Probing::Linear, 5);
    for (int i = 0; i < 20; ++i) {
        table.insert(std::to_string(i), i);
    }
    for (int i = 0; i < 20; ++i) {
        EXPECT_EQ(*table.find(std::to_string(i)), i);
    }
}

TEST(HashTable, CapacityIsPrime) {
    HashTable<int> small(Probing::Double, 1);
    EXPECT_EQ(small.capacity(), 3);

    HashTable<int> even(Probing::Double, 8);
    EXPECT_EQ(even.capacity(), 11);
}

TEST(HashTable, ProbesCounter) {
    HashTable<int> table;
    table.insert("a", 1);
    EXPECT_GT(table.probes(), 0);
    table.resetProbes();
    EXPECT_EQ(table.probes(), 0);
    table.find("a");
    EXPECT_EQ(table.probes(), 1);
}

TEST(HashTable, LoadFactor) {
    HashTable<int> table(Probing::Double, 11);
    EXPECT_DOUBLE_EQ(table.loadFactor(), 0.0);
    table.insert("a", 1);
    EXPECT_DOUBLE_EQ(table.loadFactor(), 1.0 / 11);
}

TEST(HashTable, FindInTableFullOfDeleted) {
    HashTable<int> table(Probing::Linear, 3, 1.0);
    table.insert("a", 1);
    table.insert("b", 2);
    table.remove("a");
    table.remove("b");
    table.insert("c", 3);
    table.remove("c");
    EXPECT_EQ(table.find("x"), nullptr);
}
